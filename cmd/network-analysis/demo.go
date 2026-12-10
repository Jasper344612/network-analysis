package main

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"time"

	"github.com/Jasper344612/network-analysis/diff"
	"github.com/Jasper344612/network-analysis/h2inspect"
	"github.com/Jasper344612/network-analysis/tlsinspect"
	"github.com/Jasper344612/network-analysis/wiretap"

	utls "github.com/refraction-networking/utls"
	"golang.org/x/net/http2"
)

func demo(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("demo-baseline", flag.ContinueOnError)
	out := fs.String("out", "-", "output Markdown path or - for stdout")
	if err := parseFlags(fs, args, 0); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	upstream, err := loopbackListener()
	if err != nil {
		return err
	}
	server := &httptest.Server{
		Listener: upstream, Config: &http.Server{Handler: http.HandlerFunc(baselineHandler)}, EnableHTTP2: true,
		TLS: &tls.Config{
			MinVersion: tls.VersionTLS13, MaxVersion: tls.VersionTLS13,
			SessionTicketsDisabled: true,
		},
	}
	server.StartTLS()
	defer server.Close()
	roots := x509.NewCertPool()
	roots.AddCert(server.Certificate())
	target := server.Listener.Addr().String()

	standard, err := demoProfile(ctx, target, roots, false)
	if err != nil {
		return fmt.Errorf("Go client: %w", err)
	}
	chrome, err := demoProfile(ctx, target, roots, true)
	if err != nil {
		return fmt.Errorf("uTLS Chrome client: %w", err)
	}
	report, err := diff.Compare(standard, chrome, diff.Options{TimingToleranceMS: diff.DefaultTimingToleranceMS})
	if err != nil {
		return err
	}
	return writeOutput(*out, []byte(report.Markdown("Go crypto/tls + x/net/http2", "uTLS Chrome + x/net/http2")))
}

func loopbackListener() (*net.TCPListener, error) {
	return net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
}

func baselineHandler(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Date", "Thu, 01 Jan 1970 00:00:00 GMT")
	w.Header().Set("Content-Type", "text/plain")
	fmt.Fprintln(w, "ctls baseline")
}

type captureResult struct {
	trace wiretap.Trace
	err   error
}

func demoProfile(ctx context.Context, target string, roots *x509.CertPool, chrome bool) (diff.Profile, error) {
	listener, err := loopbackListener()
	if err != nil {
		return diff.Profile{}, err
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	captured := make(chan captureResult, 1)
	address := listener.Addr().String()
	go func() {
		trace, err := wiretap.Capture(ctx, listener, target)
		captured <- captureResult{trace, err}
	}()
	var keys bytes.Buffer
	var dialer net.Dialer
	raw, err := dialer.DialContext(ctx, "tcp", address)
	if err == nil {
		err = demoRequest(ctx, raw, roots, &keys, chrome)
	}
	if err != nil {
		cancel()
		<-captured
		return diff.Profile{}, err
	}
	result := <-captured
	if result.err != nil {
		return diff.Profile{}, result.err
	}
	log, err := tlsinspect.ParseKeyLog(&keys)
	if err != nil {
		return diff.Profile{}, err
	}
	profile := diff.Inspect(result.trace, log)
	if profile.TLS.NegotiatedVersion != tlsinspect.VersionTLS13 || profile.H2 == nil ||
		!profile.H2.ClientToServer.Preface || !hasHeaders(profile.H2.ClientToServer.Frames) ||
		!hasHeaders(profile.H2.ServerToClient.Frames) {
		return diff.Profile{}, fmt.Errorf("capture did not yield a TLS 1.3 handshake and decoded HTTP/2 request and response")
	}
	return profile, nil
}

func demoRequest(ctx context.Context, raw net.Conn, roots *x509.CertPool, keys io.Writer, chrome bool) error {
	defer raw.Close()
	if deadline, ok := ctx.Deadline(); ok {
		raw.SetDeadline(deadline)
	}
	const hostname = "example.com" // SAN of the httptest certificate.
	h2conn, err := newH2Client(ctx, raw, roots, keys, hostname, chrome)
	if err != nil {
		return err
	}
	defer h2conn.Close()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://"+hostname+"/baseline", nil)
	if err != nil {
		return err
	}
	response, err := h2conn.RoundTrip(request)
	if err != nil {
		return err
	}
	body, err := io.ReadAll(response.Body)
	if err := errors.Join(err, response.Body.Close()); err != nil {
		return err
	}
	if response.StatusCode != http.StatusOK || string(body) != "ctls baseline\n" {
		return fmt.Errorf("unexpected HTTP/2 response: %s %q", response.Status, body)
	}
	return nil
}

func newH2Client(ctx context.Context, raw net.Conn, roots *x509.CertPool, keys io.Writer, hostname string, chrome bool) (*http2.ClientConn, error) {
	var conn net.Conn
	if chrome {
		client := utls.UClient(raw, &utls.Config{ServerName: hostname, RootCAs: roots, KeyLogWriter: keys}, utls.HelloChrome_Auto)
		if err := client.HandshakeContext(ctx); err != nil {
			return nil, err
		}
		if client.ConnectionState().NegotiatedProtocol != "h2" {
			return nil, fmt.Errorf("uTLS ALPN did not negotiate h2")
		}
		conn = client
	} else {
		client := tls.Client(raw, &tls.Config{
			ServerName: hostname, RootCAs: roots, KeyLogWriter: keys, NextProtos: []string{"h2"},
			MinVersion: tls.VersionTLS13, MaxVersion: tls.VersionTLS13,
		})
		if err := client.HandshakeContext(ctx); err != nil {
			return nil, err
		}
		if client.ConnectionState().NegotiatedProtocol != "h2" {
			return nil, fmt.Errorf("Go TLS ALPN did not negotiate h2")
		}
		conn = client
	}
	return (&http2.Transport{}).NewClientConn(conn)
}

func hasHeaders(frames []h2inspect.Frame) bool {
	for _, frame := range frames {
		if frame.Type == "HEADERS" && len(frame.Headers) != 0 {
			return true
		}
	}
	return false
}
