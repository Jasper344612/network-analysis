package probe

import (
	"bufio"
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"net"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Jasper344612/network-analysis/tlsinspect"

	"golang.org/x/net/http2"
)

func TestClientProbeTLSCases(t *testing.T) {
	suite := testClientSuite(t, "localhost")
	tests := []struct {
		name, clientError string
		alert             uint8
	}{
		{"bad_record_mac_alert", "bad record MAC", 0},
		{"invalid_server_hello", "error decoding message", 50},
		{"server_alpn_unsolicited", "unadvertised ALPN protocol", 120},
		{"cert_unknown_ca", "unknown authority", 42},
		{"cert_wrong_san", "localhost", 42},
		{"cert_expired", "expired", 42},
		{"server_silent_after_ch", "EOF", 0},
		{"corrupted_server_ciphertext", "bad record MAC", 20},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			r, err := exerciseClientCase(t, suite, test.name, func(ctx context.Context, conn *tls.Conn) error {
				if err := conn.HandshakeContext(ctx); err != nil {
					return err
				}
				var b [1]byte
				_, err := conn.Read(b[:])
				return err
			})
			if err == nil || !strings.Contains(err.Error(), test.clientError) {
				t.Errorf("client error %v, want %q", err, test.clientError)
			}
			assertResult(t, r, RoleClient, test.name)
			if r.FirstByteNS == nil || len(r.Records) == 0 || !r.Applied {
				t.Errorf("missing peer wire data or stimulus: %+v", r)
			}
			if test.name == "server_silent_after_ch" {
				if !r.ObservationTimeout || r.TCPEnd != "unobserved" || r.Close != "timeout" {
					t.Errorf("silence should be a local observation timeout: %+v", r)
				}
			} else if r.TCPEnd != "fin" || r.ObservationTimeout {
				t.Errorf("expected peer FIN, got %s, timeout=%v (%s)", r.TCPEnd, r.ObservationTimeout, r.Error)
			}
			if test.alert != 0 && !slices.ContainsFunc(r.Alerts, func(a tlsinspect.Alert) bool { return a.Code == test.alert }) {
				t.Errorf("expected peer Alert %d, got %+v", test.alert, r.Alerts)
			}
			if test.alert == 20 && !slices.ContainsFunc(r.Records, func(record tlsinspect.Record) bool {
				return record.Type == "application_data" && record.InnerType == "alert"
			}) {
				t.Errorf("corruption should produce an authenticated, encrypted alert")
			}
		})
	}
}

func TestClientProbeH2Cases(t *testing.T) {
	suite := testClientSuite(t, "localhost")
	for _, name := range []string{
		"valid_server_tls13_h2", "h2_server_invalid_settings", "h2_server_unsolicited_ping_ack",
		"h2_server_goaway_no_error", "h2_server_rst_stream_protocol_error", "h2_server_zero_window_update",
	} {
		t.Run(name, func(t *testing.T) {
			r, err := exerciseClientCase(t, suite, name, func(ctx context.Context, conn *tls.Conn) error {
				if err := conn.HandshakeContext(ctx); err != nil {
					return err
				}
				return inspectServerFrames(conn, name)
			})
			if err != nil {
				t.Fatal(err)
			}
			assertResult(t, r, RoleClient, name)
			if r.Phase != PhaseH2 || !r.Applied || r.TLSVersion != tls.VersionTLS13 || r.ALPN != "h2" ||
				r.H2 == nil || !r.H2.PeerPreface || r.H2.PeerHeaders != 1 {
				t.Fatalf("expected TLS 1.3, h2, and captured client request: %+v", r)
			}
			switch name {
			case "h2_server_goaway_no_error":
				if got := r.H2.SentErrors; len(got) != 1 || got[0].Type != "GOAWAY" || got[0].Code != 0 ||
					got[0].LastStreamID == nil || *got[0].LastStreamID != 0 {
					t.Errorf("expected sent GOAWAY NO_ERROR: %+v", got)
				}
			case "h2_server_rst_stream_protocol_error":
				if got := r.H2.SentErrors; len(got) != 1 || got[0].Type != "RST_STREAM" || got[0].Code != 1 || got[0].StreamID != 3 {
					t.Errorf("expected sent RST_STREAM on actual request stream 3: %+v", got)
				}
			case "h2_server_invalid_settings", "h2_server_zero_window_update":
				if got := r.H2.PeerErrors; len(got) != 1 || got[0].Type != "GOAWAY" || got[0].Code != 1 {
					t.Errorf("expected captured client GOAWAY: %+v", got)
				}
			}
		})
	}
}

func inspectServerFrames(conn *tls.Conn, name string) error {
	input := bufio.NewReader(conn)
	f := http2.NewFramer(conn, input)
	wire, err := frameBytes(http2.ClientPreface, settings, func(f *http2.Framer) error {
		return f.WriteHeaders(http2.HeadersFrameParam{StreamID: 3, EndHeaders: true, EndStream: true, BlockFragment: []byte{0x82}})
	})
	if err != nil {
		return err
	}
	if _, err := conn.Write(wire); err != nil {
		return err
	}
	first, err := f.ReadFrame()
	if err != nil {
		return err
	}
	initial, ok := first.(*http2.SettingsFrame)
	if !ok || initial.IsAck() {
		return errors.New("expected initial server SETTINGS")
	}
	if name == "h2_server_invalid_settings" {
		if value, ok := initial.Value(http2.SettingMaxFrameSize); !ok || value != defaultMaxFrameSize-1 {
			return errors.New("expected MAX_FRAME_SIZE one byte below its minimum")
		}
		return f.WriteGoAway(0, http2.ErrCodeProtocol, []byte("invalid SETTINGS"))
	}
	for {
		frame, err := f.ReadFrame()
		if name == "h2_server_zero_window_update" && err != nil {
			var connErr http2.ConnectionError
			if errors.As(err, &connErr) && http2.ErrCode(connErr) == http2.ErrCodeProtocol {
				return f.WriteGoAway(0, http2.ErrCodeProtocol, []byte("invalid WINDOW_UPDATE"))
			}
		}
		if err != nil {
			return err
		}
		switch frame := frame.(type) {
		case *http2.PingFrame:
			if name == "h2_server_unsolicited_ping_ack" && frame.IsAck() && frame.Data == probePing {
				return nil
			}
		case *http2.GoAwayFrame:
			if name == "h2_server_goaway_no_error" && frame.ErrCode == http2.ErrCodeNo {
				return nil
			}
		case *http2.RSTStreamFrame:
			if name == "h2_server_rst_stream_protocol_error" && frame.StreamID == 3 && frame.ErrCode == http2.ErrCodeProtocol {
				return nil
			}
		case *http2.HeadersFrame:
			if name == "valid_server_tls13_h2" && frame.StreamID == 3 && frame.StreamEnded() {
				return nil
			}
		}
	}
}

func testClientSuite(t *testing.T, name string) ClientSuite {
	t.Helper()
	suite, err := NewClientSuite(name)
	if err != nil {
		t.Fatal(err)
	}
	return suite
}

func exerciseClientCase(t *testing.T, suite ClientSuite, name string, client func(context.Context, *tls.Conn) error) (Result, error) {
	t.Helper()
	cases, err := SelectCases(suite.Cases, name)
	if err != nil {
		t.Fatal(err)
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(suite.CAPEM) {
		t.Fatal("invalid probe CA")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	server, raw := net.Pipe()
	defer raw.Close()
	raw.SetDeadline(time.Now().Add(3 * time.Second))
	results := make(chan Result, 1)
	var peer net.Conn = server
	if name == "server_hello_retry_request" {
		buffered := &bufferRetryFlight{bufferFirstTLSFlight: bufferFirstTLSFlight{Conn: server, done: make(chan struct{})}}
		peer = buffered
		defer func() {
			if buffered.started {
				<-buffered.done
			}
		}()
	} else if name == "server_alpn_unsolicited" || strings.HasPrefix(name, "cert_") {
		// A TCP send buffer lets the server finish a handshake flight even
		// when the client rejects the certificate or ALPN before reading all
		// of it. An unbuffered net.Pipe would otherwise deadlock on the alert.
		buffered := &bufferFirstTLSFlight{Conn: server, done: make(chan struct{})}
		peer = buffered
		defer func() {
			if buffered.started {
				<-buffered.done
			}
		}()
	}
	go func() { results <- RunClientWithTimeouts(ctx, peer, cases[0], 2*time.Second, testIdle) }()
	conn := tls.Client(raw, &tls.Config{
		ServerName: "localhost", RootCAs: roots, NextProtos: []string{"h2"}, MinVersion: tls.VersionTLS13,
	})
	err = client(ctx, conn)
	raw.Close()
	return <-results, err
}

func assertResult(t *testing.T, r Result, role, name string) {
	t.Helper()
	if r.Role != role || r.CaseID != name || r.Name != name || r.Phase == "" || r.Close == "" || r.ElapsedNS <= 0 || r.TCPEnd == "" {
		t.Fatalf("%s has incomplete metadata: %+v", name, r)
	}
	if r.FirstByteNS != nil && (*r.FirstByteNS < 0 || *r.FirstByteNS > r.ElapsedNS) {
		t.Errorf("first byte outside observation: %d vs %d", *r.FirstByteNS, r.ElapsedNS)
	}
}

type bufferFirstTLSFlight struct {
	net.Conn
	done    chan struct{}
	started bool
}

func (c *bufferFirstTLSFlight) Write(p []byte) (int, error) {
	if c.started {
		<-c.done
		return c.Conn.Write(p)
	}
	c.started = true
	data := bytes.Clone(p)
	go func() {
		defer close(c.done)
		c.Conn.Write(data)
	}()
	return len(p), nil
}

type bufferRetryFlight struct {
	bufferFirstTLSFlight
	hrr []byte
}

func (c *bufferRetryFlight) Write(p []byte) (int, error) {
	if c.hrr == nil {
		// The server sends HRR then CCS, while the client sends CCS then
		// its second Hello. Buffer the two writes as TCP would.
		c.hrr = bytes.Clone(p)
		return len(p), nil
	}
	if !c.started {
		_, err := c.bufferFirstTLSFlight.Write(append(c.hrr, p...))
		return len(p), err
	}
	return c.bufferFirstTLSFlight.Write(p)
}
