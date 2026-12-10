package main

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"math/big"
	"net"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Jasper344612/network-analysis/diff"
	"github.com/Jasper344612/network-analysis/h2inspect"
	"github.com/Jasper344612/network-analysis/tlsinspect"
	"github.com/Jasper344612/network-analysis/wiretap"

	"golang.org/x/net/http2"
)

type recordingConn struct {
	net.Conn
	wire bytes.Buffer
}

func (c *recordingConn) Write(p []byte) (int, error) {
	n, err := c.Conn.Write(p)
	c.wire.Write(p[:n])
	return n, err
}

func TestBaselineClients(t *testing.T) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1), DNSNames: []string{"example.com"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		KeyUsage: x509.KeyUsageDigitalSignature,
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	leaf, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	roots := x509.NewCertPool()
	roots.AddCert(leaf)
	config := &tls.Config{
		MinVersion: tls.VersionTLS13, MaxVersion: tls.VersionTLS13,
		NextProtos: []string{"h2"}, SessionTicketsDisabled: true,
		Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: key}},
	}
	var profiles []diff.Profile
	for _, chrome := range []bool{false, true} {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		c, s := net.Pipe() // Works when the test runner cannot bind a TCP port.
		client, server := &recordingConn{Conn: c}, &recordingConn{Conn: s}
		done := make(chan error, 1)
		go func() {
			defer server.Close()
			deadline, _ := ctx.Deadline()
			server.SetDeadline(deadline)
			conn := tls.Server(server, config)
			if err := conn.HandshakeContext(ctx); err != nil {
				done <- err
				return
			}
			h2 := &http2.Server{}
			h2.ServeConn(conn, &http2.ServeConnOpts{Context: ctx, Handler: http.HandlerFunc(baselineHandler)})
			done <- nil
		}()
		var keys bytes.Buffer
		clientErr := demoRequest(ctx, client, roots, &keys, chrome)
		if serverErr := <-done; clientErr != nil || serverErr != nil {
			t.Fatalf("chrome=%v: client=%v, server=%v", chrome, clientErr, serverErr)
		}

		log, err := tlsinspect.ParseKeyLog(&keys)
		if err != nil {
			t.Fatal(err)
		}
		trace := wiretap.Trace{Version: 1, StartedAt: time.Now()}
		for _, side := range []struct {
			dir wiretap.Direction
			raw []byte
		}{
			{wiretap.ClientToServer, client.wire.Bytes()}, {wiretap.ServerToClient, server.wire.Bytes()},
		} {
			for len(side.raw) > 0 {
				n := min(17, len(side.raw))
				trace.Events = append(trace.Events, wiretap.Event{
					Direction: side.dir, Kind: "data", Data: side.raw[:n], TimeNS: int64(len(trace.Events)),
				})
				side.raw = side.raw[n:]
			}
		}
		path := filepath.Join(t.TempDir(), "trace.json")
		if err := trace.Save(path); err != nil {
			t.Fatal(err)
		}
		trace, err = wiretap.Load(path)
		if err != nil {
			t.Fatal(err)
		}
		profile := diff.Inspect(trace, log)
		if profile.TLS.NegotiatedVersion != tls.VersionTLS13 || profile.TLS.NegotiatedALPN != "h2" ||
			profile.H2 == nil || !profile.H2.ClientToServer.Preface ||
			!hasHeaders(profile.H2.ClientToServer.Frames) || !hasHeaders(profile.H2.ServerToClient.Frames) {
			t.Fatalf("chrome=%v: expected decryptable TLS 1.3 and HTTP/2 in both directions", chrome)
		}
		if profile.TLS.DecryptionStatus != tlsinspect.DecryptionFull || profile.TLS.JA3 == nil ||
			profile.TLS.JA4 == "" || profile.TLS.JA4S == "" || profile.H2.AkamaiFingerprint == "" {
			t.Fatalf("chrome=%v: missing decryption coverage or fingerprints", chrome)
		}
		for _, name := range []string{"client_hello", "client_finished", "first_app_data", "first_h2_preface", "first_h2_settings"} {
			if _, ok := profile.Timing.Directions[wiretap.ClientToServer].Milestones[name]; !ok {
				t.Fatalf("chrome=%v: missing milestone %s", chrome, name)
			}
		}
		for _, direction := range [][]h2inspect.Frame{profile.H2.ClientToServer.Frames, profile.H2.ServerToClient.Frames} {
			for _, frame := range direction {
				if frame.FirstSeenNS == nil || frame.CompleteNS == nil || *frame.FirstSeenNS > *frame.CompleteNS {
					t.Fatalf("chrome=%v: missing or reversed frame timing: %+v", chrome, frame)
				}
			}
		}
		for _, stream := range []tlsinspect.Direction{profile.TLS.ClientToServer, profile.TLS.ServerToClient} {
			for _, r := range stream.Records {
				if r.Error != "" || r.Incomplete {
					t.Fatalf("chrome=%v: unexpected record error %+v", chrome, r)
				}
			}
		}
		profiles = append(profiles, profile)
	}
	report, err := diff.Compare(profiles[0], profiles[1], diff.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if md := report.Markdown("Go", "uTLS Chrome"); len(report.Differences) == 0 ||
		!strings.Contains(md, "cipher_suites") || !strings.Contains(md, "HTTP/2 Frames") {
		t.Fatalf("expected TLS fingerprint differences and H2 coverage, got %s", md)
	}
}
