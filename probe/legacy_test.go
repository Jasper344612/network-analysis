package probe

import (
	"bufio"
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Jasper344612/network-analysis/tlsinspect"
)

func legacyTestCertificate(t *testing.T) tls.Certificate {
	t.Helper()
	now := time.Now()
	ca, err := newCA(now)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := ca.leaf("probe.example", 2, now.Add(-time.Hour), now.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	return cert
}

func TestTLS12ValidAndRenegotiationProbes(t *testing.T) {
	cert := legacyTestCertificate(t)
	for _, name := range []string{"tls12_valid_handshake", "tls12_renegotiation_attempt"} {
		for _, suite := range []uint16{
			tls.TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256,
			tls.TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384,
			tls.TLS_ECDHE_ECDSA_WITH_CHACHA20_POLY1305_SHA256,
		} {
			t.Run(name+"/"+tls.CipherSuiteName(suite), func(t *testing.T) {
				r, err := exerciseServerCase(t, name, func(raw net.Conn) error {
					peer := tls.Server(raw, &tls.Config{
						Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12, MaxVersion: tls.VersionTLS12,
						CipherSuites: []uint16{suite}, CurvePreferences: []tls.CurveID{tls.CurveP256},
						GetConfigForClient: func(hello *tls.ClientHelloInfo) (*tls.Config, error) {
							if !slices.Equal(hello.SupportedVersions, []uint16{tls.VersionTLS12}) || hello.ServerName != "probe.example" {
								return nil, fmt.Errorf("incorrect legacy ClientHello: %+v", hello)
							}
							return nil, nil
						},
					})
					if err := peer.Handshake(); err != nil {
						return err
					}
					if name == "tls12_renegotiation_attempt" {
						_, err := peer.Read(make([]byte, 1))
						if err == nil || !strings.Contains(err.Error(), "clientHelloMsg") {
							return fmt.Errorf("peer did not authenticate a second ClientHello: %v", err)
						}
					}
					return nil
				})
				if err != nil {
					t.Fatal(err)
				}
				h := r.TLS12
				if !r.Applied || r.TLSVersion != tls.VersionTLS12 || h == nil || !h.HandshakeComplete || h.CipherSuite == nil ||
					*h.CipherSuite != suite || h.CipherOfferIndex == nil || h.OfferedCipherSuites[*h.CipherOfferIndex] != suite ||
					h.SelectedGroup == nil || *h.SelectedGroup != uint16(tls.CurveP256) {
					t.Fatalf("TLS 1.2 observation: %+v (result: close=%s error=%s)", h, r.Close, r.Error)
				}
				if name == "tls12_renegotiation_attempt" {
					if len(r.Alerts) != 1 || r.Alerts[0].Code != 10 || r.Alerts[0].Level != 2 || r.TCPEnd != "fin" {
						t.Fatalf("Go peer's post-handshake response: close=%s tcp=%s alerts=%+v", r.Close, r.TCPEnd, r.Alerts)
					}
				}
			})
		}
	}
}

func TestTLS12UnsupportedCurveProbe(t *testing.T) {
	r, err := exerciseServerCase(t, "tls12_unsupported_curve", func(raw net.Conn) error {
		wire, err := readProbeInput(raw, "tls12_unsupported_curve")
		if err != nil {
			return err
		}
		p := tlsinspect.Inspect(wire, nil, nil)
		if len(p.ClientToServer.Handshakes) != 1 {
			return fmt.Errorf("missing ClientHello")
		}
		h := p.ClientToServer.Handshakes[0].Hello
		if h == nil || !slices.Equal(h.SupportedVersions, []uint16{tls.VersionTLS12}) ||
			!slices.Equal(h.SupportedGroups, []uint16{0xffff}) || !slices.Equal(h.CipherSuites, tls12CipherSuites) {
			return fmt.Errorf("incorrect unsupported curve offer: %+v", h)
		}
		_, err = raw.Write([]byte{21, 3, 3, 0, 2, 2, 40})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if !r.Applied || r.TLS12 == nil || r.TLS12.HandshakeComplete || r.TCPEnd != "fin" ||
		len(r.Alerts) != 1 || r.Alerts[0].Description != "handshake_failure" {
		t.Fatalf("unexpected unsupported group response: close=%s alerts=%+v TLS12=%+v", r.Close, r.Alerts, r.TLS12)
	}
}

func TestHTTP1ServerProbes(t *testing.T) {
	cert := legacyTestCertificate(t)
	for _, tc := range []struct {
		name, request, status, alpn string
		code                        int
		keepAlive                   bool
		version                     uint16
	}{
		{"h1_valid_get", "GET / HTTP/1.1\r\nHost: probe.example\r\n\r\n", "HTTP/1.1 200 OK", "http/1.1", 200, true, tls.VersionTLS13},
		{"h1_missing_host", "GET / HTTP/1.1\r\n\r\n", "HTTP/1.1 400 Bad Request", "http/1.1", 400, false, tls.VersionTLS12},
		{"h1_malformed_request_line", "GET / HTTP/1.X\r\nHost: probe.example\r\n\r\n", "HTTP/1.1 400 Bad Request", "http/1.1", 400, false, tls.VersionTLS13},
		{"h1_http10_close", "GET / HTTP/1.0\r\nHost: probe.example\r\n\r\n", "HTTP/1.0 200 OK", "", 200, false, tls.VersionTLS12},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, err := exerciseServerCase(t, tc.name, func(raw net.Conn) error {
				peer := tls.Server(raw, &tls.Config{
					Certificates: []tls.Certificate{cert}, NextProtos: []string{"h2", "http/1.1"},
					MinVersion: tc.version, MaxVersion: tc.version, SessionTicketsDisabled: true,
					GetConfigForClient: func(hello *tls.ClientHelloInfo) (*tls.Config, error) {
						if tc.alpn == "" && len(hello.SupportedProtos) != 0 || tc.alpn != "" && !slices.Equal(hello.SupportedProtos, []string{tc.alpn}) {
							return nil, fmt.Errorf("ALPN offer %v, want %q", hello.SupportedProtos, tc.alpn)
						}
						return nil, nil
					},
				})
				want := make([]byte, len(tc.request))
				if _, err := io.ReadFull(peer, want); err != nil {
					return err
				}
				if string(want) != tc.request {
					return fmt.Errorf("request %q, want %q", want, tc.request)
				}
				reply := tc.status + "\r\nX-First: 1\r\nsErVeR: nginx/test\r\nContent-Length: 2\r\n"
				if tc.code == 400 {
					reply += "Connection: close\r\n"
				}
				if _, err := io.WriteString(peer, reply+"\r\nOK"); err != nil {
					return err
				}
				if tc.keepAlive {
					_, err := io.Copy(io.Discard, raw)
					return err
				}
				if tc.code == 400 {
					return peer.Close()
				}
				return nil // Close the underlying pipe without a TLS alert.
			})
			if err != nil {
				t.Fatal(err)
			}
			h := r.H1
			wantHeaders := []string{"X-First", "sErVeR", "Content-Length"}
			if tc.code == 400 {
				wantHeaders = append(wantHeaders, "Connection")
			}
			if !r.Applied || r.ALPN != tc.alpn || r.TLSVersion != tc.version || h == nil || h.StatusCode != tc.code ||
				h.StatusLine != tc.status || h.ResponseCompleteNS == nil || h.KeepAlive == nil || *h.KeepAlive != tc.keepAlive ||
				!slices.Equal(h.HeaderOrder, wantHeaders) || !slices.Equal(h.Server, []string{"nginx/test"}) {
				t.Fatalf("HTTP response: %+v (close=%s error=%s)", h, r.Close, r.Error)
			}
			if tc.keepAlive {
				if !r.ObservationTimeout || r.TCPEnd != "unobserved" {
					t.Errorf("persistent connection incorrectly classified: close=%s tcp=%s", r.Close, r.TCPEnd)
				}
			} else if r.TCPEnd != "fin" || h.ResponseToTCPEndNS == nil || (tc.code == 400 && r.Close != "close_notify") {
				t.Errorf("closure missing: tcp=%s close=%s alerts=%+v", r.TCPEnd, r.Close, r.Alerts)
			}
		})
	}
}

func TestHTTP1InterimAndChunkedResponse(t *testing.T) {
	wire := "HTTP/1.1 103 Early Hints\r\nLink: </test>\r\n\r\n" +
		"HTTP/1.1 200 OK\r\nTransfer-Encoding: chunked\r\nServer: example\r\nX-A: 1\r\nX-A: 2\r\n\r\n2\r\nOK\r\n0\r\n\r\n"
	h, r, _, err := readH1Response(bufio.NewReader(strings.NewReader(wire)))
	if err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(r.Body)
	if err != nil || string(data) != "OK" || h.StatusCode != 200 ||
		!slices.Equal(h.HeaderOrder, []string{"Transfer-Encoding", "Server", "X-A", "X-A"}) {
		t.Fatalf("final response framing lost: %+v, body %q, err %v", h, data, err)
	}
}
