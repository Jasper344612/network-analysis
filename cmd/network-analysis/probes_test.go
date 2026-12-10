package main

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Jasper344612/network-analysis/diff"
	"github.com/Jasper344612/network-analysis/probe"
)

func TestProbeClientDrivers(t *testing.T) {
	for _, driver := range []string{"go-std", "utls-chrome"} {
		t.Run(driver, func(t *testing.T) {
			n := newMemoryNetwork()
			out := filepath.Join(t.TempDir(), "profile.json")
			if err := probeClientWithNetwork(t.Context(), []string{
				"-driver", driver, "-listen", "127.0.0.1:9000",
				"-cases", "invalid_server_hello,valid_server_tls13_h2,h2_server_rst_stream_protocol_error",
				"-parallel", "2", "-idle-timeout", "200ms", "-out", out,
			}, n.Listen, n.Dial, io.Discard); err != nil {
				t.Fatal(err)
			}
			p, err := diff.LoadProfile(out)
			if err != nil {
				t.Fatal(err)
			}
			if len(p.Probes) != 3 || p.Probes[0].CaseID != "invalid_server_hello" ||
				p.Probes[1].CaseID != "valid_server_tls13_h2" || p.Probes[2].CaseID != "h2_server_rst_stream_protocol_error" {
				t.Fatalf("case filtering or order lost: %+v", p.Probes)
			}
			baseline, reset := p.Probes[1], p.Probes[2]
			if baseline.Role != probe.RoleClient || baseline.ALPN != "h2" || baseline.TLSVersion != tls.VersionTLS13 ||
				!baseline.Applied || baseline.H2 == nil || !baseline.H2.PeerPreface || baseline.H2.PeerHeaders == 0 {
				t.Fatalf("driver did not reach HTTP/2: phase=%s h2=%+v err=%s", baseline.Phase, baseline.H2, baseline.Error)
			}
			if reset.H2 == nil || len(reset.H2.SentErrors) != 1 || reset.H2.SentErrors[0].Type != "RST_STREAM" {
				t.Fatalf("missing reset in driver profile: h2=%+v err=%s", reset.H2, reset.Error)
			}
		})
	}
}

func TestProbeClientExternal(t *testing.T) {
	n := newMemoryNetwork()
	out := filepath.Join(t.TempDir(), "profile.json")
	notices, noticeWriter := io.Pipe()
	defer notices.Close()
	done := make(chan error, 1)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	go func() {
		defer noticeWriter.Close()
		done <- probeClientWithNetwork(ctx, []string{
			"-driver", "external", "-cases", "valid_server_tls13_h2",
			"-listen", "127.0.0.1:9000", "-accept-timeout", "2s", "-out", out,
		}, n.Listen, n.Dial, noticeWriter)
	}()
	var buf bytes.Buffer
	if _, err := io.CopyN(&buf, notices, int64(len("Test CA: "))); err != nil || buf.String() != "Test CA: " {
		t.Fatalf("CA notice = %q (%v)", buf.String(), err)
	}
	buf.Reset()
	var newline [1]byte
	for {
		if _, err := io.ReadFull(notices, newline[:]); err != nil {
			t.Fatal(err)
		}
		if newline[0] == '\n' {
			break
		}
		buf.WriteByte(newline[0])
	}
	path := buf.String()
	defer os.RemoveAll(filepath.Dir(path))
	pem, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(pem) {
		t.Fatal("published CA does not parse")
	}
	want := "valid_server_tls13_h2  https://localhost:9000/\n"
	buf.Reset()
	if _, err := io.CopyN(&buf, notices, int64(len(want))); err != nil || buf.String() != want {
		t.Fatalf("access notice = %q (%v)", buf.String(), err)
	}
	raw, err := n.Dial(ctx, "tcp", "127.0.0.1:9000")
	if err != nil {
		t.Fatal(err)
	}
	if err := driveClient(ctx, raw, "go-std", "localhost", roots, false); err != nil {
		raw.Close()
		t.Fatal(err)
	}
	raw.Close()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	p, err := diff.LoadProfile(out)
	if err != nil || len(p.Probes) != 1 || !p.Probes[0].Applied {
		t.Fatalf("external profile: %+v, %v", p, err)
	}
}

func TestProbeClientExternalAcceptTimeout(t *testing.T) {
	n := newMemoryNetwork()
	out := filepath.Join(t.TempDir(), "profile.json")
	var notices bytes.Buffer
	err := probeClientWithNetwork(t.Context(), []string{
		"-driver", "external", "-cases", "server_silent_after_ch", "-accept-timeout", "20ms", "-out", out,
	}, n.Listen, n.Dial, &notices)
	if first, _, ok := strings.Cut(notices.String(), "\n"); ok {
		defer os.RemoveAll(filepath.Dir(strings.TrimPrefix(first, "Test CA: ")))
	}
	if err != nil {
		t.Fatal(err)
	}
	p, err := diff.LoadProfile(out)
	if err != nil || len(p.Probes) != 1 || p.Probes[0].Close != "accept_timeout" ||
		!p.Probes[0].ObservationTimeout || p.Probes[0].FirstByteNS != nil || p.Probes[0].Applied {
		t.Fatalf("timeout profile: %+v, %v", p, err)
	}
}

func TestAggregateCommand(t *testing.T) {
	dir := t.TempDir()
	left, right, out := filepath.Join(dir, "one.json"), filepath.Join(dir, "two.json"), filepath.Join(dir, "baseline.json")
	p := diff.Profile{Version: diff.ProfileVersion, Probes: []probe.Result{
		{Role: probe.RoleServer, CaseID: "idle_after_connect", Close: "timeout", ElapsedNS: 100},
	}}
	if err := writeJSON(left, p); err != nil {
		t.Fatal(err)
	}
	p.Probes[0].ElapsedNS = 300
	if err := writeJSON(right, p); err != nil {
		t.Fatal(err)
	}
	if err := run(t.Context(), []string{"aggregate", "-out", out, left, right}); err != nil {
		t.Fatal(err)
	}
	b, err := diff.LoadProfile(out)
	if err != nil || b.Baseline == nil || b.Baseline.Samples != 2 ||
		b.Baseline.Probes["server:idle_after_connect"].ElapsedNS.P50 != 200 {
		t.Fatalf("baseline: %+v, %v", b.Baseline, err)
	}
	if err := run(t.Context(), []string{"aggregate", "-out", left, left, right}); err == nil {
		t.Fatal("aggregate accepted overwriting an input")
	}
	report := filepath.Join(dir, "diff.json")
	if err := run(t.Context(), []string{"diff", "-format", "json", "-probe-timing", "-out", report, out, right}); err != nil {
		t.Fatal(err)
	}
	var data diff.Report
	raw, err := os.ReadFile(report)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &data); err != nil || len(data.Differences) != 0 || data.Left.BaselineSamples != 2 {
		t.Fatalf("baseline diff: %+v, %v", data, err)
	}
}

type memoryNetwork struct {
	mu        sync.Mutex
	listeners map[string]*memoryListener
	next      int
}

func newMemoryNetwork() *memoryNetwork {
	return &memoryNetwork{listeners: make(map[string]*memoryListener), next: 49000}
}

func (n *memoryNetwork) Listen(_ context.Context, _, address string) (net.Listener, error) {
	n.mu.Lock()
	defer n.mu.Unlock()
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return nil, err
	}
	if port == "0" {
		n.next++
		address = net.JoinHostPort(host, fmt.Sprint(n.next))
	}
	l := &memoryListener{addr: memoryAddr(address), pending: make(chan net.Conn, 1), closed: make(chan struct{})}
	n.listeners[address] = l
	return l, nil
}

func (n *memoryNetwork) Dial(ctx context.Context, _, address string) (net.Conn, error) {
	n.mu.Lock()
	l := n.listeners[address]
	n.mu.Unlock()
	if l == nil {
		return nil, fmt.Errorf("no in-memory listener at %s", address)
	}
	c, s := net.Pipe()
	select {
	case l.pending <- s:
		return c, nil
	case <-ctx.Done():
		c.Close()
		s.Close()
		return nil, ctx.Err()
	}
}

type memoryAddr string

func (a memoryAddr) Network() string { return "tcp" }
func (a memoryAddr) String() string  { return string(a) }

type memoryListener struct {
	addr    memoryAddr
	pending chan net.Conn
	closed  chan struct{}
	once    sync.Once
}

func (l *memoryListener) Accept() (net.Conn, error) {
	select {
	case <-l.closed:
		return nil, net.ErrClosed
	case conn := <-l.pending:
		return conn, nil
	}
}

func (l *memoryListener) Addr() net.Addr { return l.addr }

func (l *memoryListener) Close() error {
	l.once.Do(func() { close(l.closed) })
	return nil
}
