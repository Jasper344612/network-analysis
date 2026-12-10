package probe

import (
	"bufio"
	"bytes"
	"context"
	"crypto/tls"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/Jasper344612/network-analysis/tlsinspect"

	"golang.org/x/net/http2"
	"golang.org/x/net/http2/hpack"
)

const testIdle = 150 * time.Millisecond

func TestServerProbeRawCases(t *testing.T) {
	for _, name := range []string{
		"invalid_record_version", "invalid_record_type", "oversized_record", "truncated_client_hello",
		"plaintext_http", "unsupported_cipher", "duplicate_extension", "idle_after_connect", "idle_mid_client_hello",
	} {
		t.Run(name, func(t *testing.T) {
			idle := strings.HasPrefix(name, "idle_")
			r, err := exerciseServerCase(t, name, func(conn net.Conn) error {
				if name == "idle_after_connect" {
					n, err := io.Copy(io.Discard, conn)
					if err != nil || n != 0 {
						return fmt.Errorf("idle case received %d bytes, %v", n, err)
					}
					return nil
				}
				raw, err := readProbeInput(conn, name)
				if err != nil {
					return err
				}
				if err := verifyProbeInput(raw, name); err != nil {
					return err
				}
				if idle {
					return nil
				}
				if name == "plaintext_http" {
					_, err = conn.Write([]byte("HTTP/1.1 400 Bad Request\r\nConnection: close\r\n\r\n"))
				} else {
					_, err = conn.Write([]byte{21, 3, 3, 0, 2, 2, 50})
				}
				return err
			})
			if err != nil {
				t.Fatal(err)
			}
			assertResult(t, r, RoleServer, name)
			if !r.Applied {
				t.Fatalf("case not applied: %+v", r)
			}
			switch {
			case idle:
				if !r.ObservationTimeout || r.TCPEnd != "unobserved" || r.FirstByteNS != nil {
					t.Errorf("expected short local timeout without peer bytes: %+v", r)
				}
			case name == "plaintext_http":
				if !bytes.HasPrefix(r.Response, []byte("HTTP/1.1 400")) || len(r.Records) != 0 || r.TCPEnd != "fin" {
					t.Errorf("expected plaintext HTTP and FIN: %+v", r)
				}
			default:
				if len(r.Alerts) != 1 || r.Alerts[0].Code != 50 || r.TCPEnd != "fin" || r.FirstByteNS == nil {
					t.Errorf("expected captured plaintext Alert and FIN: %+v", r)
				}
			}
		})
	}
}

func readProbeInput(conn net.Conn, name string) ([]byte, error) {
	switch name {
	case "truncated_client_hello", "idle_mid_client_hello":
		// The local read side stays open for the reply after CloseWrite.
		return io.ReadAll(conn)
	case "plaintext_http":
		return io.ReadAll(io.LimitReader(conn, int64(len("GET / HTTP/1.1\r\nHost: localhost\r\nConnection: close\r\n\r\n"))))
	}
	raw := make([]byte, 5)
	if _, err := io.ReadFull(conn, raw); err != nil {
		return nil, err
	}
	if name == "oversized_record" {
		return raw, nil
	}
	raw = append(raw, make([]byte, int(binary.BigEndian.Uint16(raw[3:])))...)
	_, err := io.ReadFull(conn, raw[5:])
	return raw, err
}

func verifyProbeInput(raw []byte, name string) error {
	switch name {
	case "plaintext_http":
		if bytes.HasPrefix(raw, []byte("GET / HTTP/1.1\r\n")) {
			return nil
		}
	case "invalid_record_version":
		if raw[0] == 22 && raw[1] == 1 && raw[2] == 1 {
			return nil
		}
	case "invalid_record_type":
		if raw[0] == 0x19 && raw[1] == 3 {
			return nil
		}
	case "oversized_record":
		if len(raw) == 5 && binary.BigEndian.Uint16(raw[3:]) > 16384+2048 {
			return nil
		}
	case "truncated_client_hello", "idle_mid_client_hello":
		if len(raw) > 9 && len(raw)-5 < int(binary.BigEndian.Uint16(raw[3:])) {
			return nil
		}
	default:
		d := tlsinspect.Inspect(raw, nil, nil).ClientToServer
		if len(d.Handshakes) == 0 || d.Handshakes[0].Hello == nil {
			return errors.New("ClientHello did not parse")
		}
		h := d.Handshakes[0].Hello
		if !slices.Equal(h.SNI, []string{"probe.example"}) || !slices.Equal(h.SupportedVersions, []uint16{tls.VersionTLS13}) {
			return fmt.Errorf("wrong SNI or supported versions: %v %v", h.SNI, h.SupportedVersions)
		}
		if name == "unsupported_cipher" && slices.Equal(h.CipherSuites, []uint16{0xfffe}) {
			return nil
		}
		if name == "duplicate_extension" {
			count := 0
			for _, ext := range h.Extensions {
				if ext.ID == 10 {
					count++
				}
			}
			if count == 2 {
				return nil
			}
		}
	}
	return fmt.Errorf("incorrect wire stimulus for %s (%d bytes)", name, len(raw))
}

func TestServerProbeTLSAndH2Cases(t *testing.T) {
	now := time.Now()
	ca, err := newCA(now)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := ca.leaf("probe.example", 2, now.Add(-time.Hour), now.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{
		"valid_tls13_h2", "missing_sni", "unknown_sni", "alpn_mismatch", "corrupted_ciphertext_after_handshake", "idle_after_tls_before_h2",
		"h2_invalid_preface", "h2_missing_initial_settings", "h2_invalid_settings_value", "h2_zero_window_update",
		"h2_window_overflow", "h2_invalid_pseudo_header", "h2_unsolicited_ping_ack", "h2_frame_on_idle_stream", "h2_oversized_frame",
	} {
		t.Run(name, func(t *testing.T) {
			r, err := exerciseServerCase(t, name, func(raw net.Conn) error {
				wantSNI := "probe.example"
				switch name {
				case "missing_sni":
					wantSNI = ""
				case "unknown_sni":
					wantSNI = "unknown.invalid"
				}
				conn := tls.Server(raw, &tls.Config{
					MinVersion: tls.VersionTLS13, MaxVersion: tls.VersionTLS13, NextProtos: []string{"h2"},
					SessionTicketsDisabled: true, Certificates: []tls.Certificate{cert},
					GetConfigForClient: func(info *tls.ClientHelloInfo) (*tls.Config, error) {
						if info.ServerName != wantSNI {
							return nil, fmt.Errorf("SNI: got %q, want %q", info.ServerName, wantSNI)
						}
						if name == "alpn_mismatch" && !slices.Equal(info.SupportedProtos, []string{"h99"}) {
							return nil, fmt.Errorf("ALPN: got %q, want h99", info.SupportedProtos)
						}
						return nil, nil
					},
				})
				if err := conn.Handshake(); err != nil {
					if name == "alpn_mismatch" && strings.Contains(err.Error(), "unsupported application protocols") {
						return nil
					}
					return err
				}
				switch name {
				case "corrupted_ciphertext_after_handshake":
					var p [1]byte
					if _, err := conn.Read(p[:]); err != nil && strings.Contains(err.Error(), "bad record MAC") {
						return nil
					}
					return errors.New("expected real TLS record authentication failure")
				case "idle_after_tls_before_h2":
					if n, err := io.Copy(io.Discard, conn); n != 0 || !errors.Is(err, io.EOF) && err != nil {
						return fmt.Errorf("unexpected application bytes: %d, %v", n, err)
					}
					return nil
				}
				return inspectClientFrames(conn, name)
			})
			if err != nil {
				t.Fatal(err)
			}
			assertResult(t, r, RoleServer, name)
			if !r.Applied || r.FirstByteNS == nil {
				t.Fatalf("missing successful stimulus or peer bytes: %+v", r)
			}
			switch name {
			case "alpn_mismatch":
				if len(r.Alerts) != 1 || r.Alerts[0].Code != 120 {
					t.Errorf("expected no_application_protocol: %+v", r.Alerts)
				}
			case "corrupted_ciphertext_after_handshake":
				if len(r.Alerts) != 1 || r.Alerts[0].Code != 20 || r.Records[len(r.Records)-1].InnerType != "alert" || r.TCPEnd != "fin" {
					t.Errorf("expected authenticated bad_record_mac followed by FIN: alerts=%+v, tcp=%s", r.Alerts, r.TCPEnd)
				}
			case "idle_after_tls_before_h2":
				if !r.ObservationTimeout || r.TCPEnd != "unobserved" || r.ALPN != "h2" {
					t.Errorf("expected bounded idle after handshake: %+v", r)
				}
			case "valid_tls13_h2", "missing_sni", "unknown_sni":
				if r.Close != "complete" || r.ObservationTimeout || r.ALPN != "h2" || r.TLSVersion != tls.VersionTLS13 ||
					r.H2 == nil || len(r.H2.PeerSettings) != 1 || r.H2.PeerSettingsACK != 1 || r.H2.PeerPingACK != 1 {
					t.Errorf("unexpected baseline outcome: close=%s h2=%+v, err=%s", r.Close, r.H2, r.Error)
				}
			default:
				if r.H2 == nil || len(r.H2.PeerErrors) != 1 || r.TCPEnd != "fin" {
					t.Fatalf("missing H2 error or FIN: h2=%+v tcp=%s", r.H2, r.TCPEnd)
				}
				f := r.H2.PeerErrors[0]
				if name == "h2_invalid_pseudo_header" {
					if f.Type != "RST_STREAM" || f.StreamID != 1 || f.Code != 1 {
						t.Errorf("unexpected RST_STREAM: %+v", f)
					}
				} else if f.Type != "GOAWAY" || f.LastStreamID == nil || *f.LastStreamID != 0 || !bytes.Equal(f.DebugData, []byte(name)) {
					t.Errorf("unexpected GOAWAY: %+v", f)
				}
			}
		})
	}
}

func inspectClientFrames(conn *tls.Conn, name string) error {
	input := bufio.NewReader(conn)
	f := http2.NewFramer(conn, input)
	f.AllowIllegalReads = true
	var preface [len(http2.ClientPreface)]byte
	if _, err := io.ReadFull(input, preface[:]); err != nil {
		return err
	}
	if name == "h2_invalid_preface" {
		if string(preface[:]) == http2.ClientPreface {
			return errors.New("expected malformed preface")
		}
		return f.WriteGoAway(0, http2.ErrCodeProtocol, []byte(name))
	}
	if string(preface[:]) != http2.ClientPreface {
		return errors.New("expected client preface")
	}
	first, err := f.ReadFrame()
	if err != nil {
		return err
	}
	if name == "h2_missing_initial_settings" {
		if ping, ok := first.(*http2.PingFrame); !ok || ping.IsAck() {
			return fmt.Errorf("expected PING as initial frame, got %T", first)
		}
		return f.WriteGoAway(0, http2.ErrCodeProtocol, []byte(name))
	}
	settingsFrame, ok := first.(*http2.SettingsFrame)
	if !ok || settingsFrame.IsAck() {
		return errors.New("expected initial SETTINGS")
	}
	if name == "h2_invalid_settings_value" {
		if value, _ := settingsFrame.Value(http2.SettingMaxFrameSize); value != defaultMaxFrameSize-1 {
			return fmt.Errorf("expected MAX_FRAME_SIZE 16383, got %d", value)
		}
		return f.WriteGoAway(0, http2.ErrCodeProtocol, []byte(name))
	}
	if name == "h2_oversized_frame" {
		if err := f.WriteSettings(http2.Setting{ID: http2.SettingMaxFrameSize, Val: 20000}); err != nil {
			return err
		}
		header, err := f.ReadFrameHeader()
		if err != nil {
			return err
		}
		if header.Length != 20001 {
			return fmt.Errorf("expected frame above advertised max, got %d", header.Length)
		}
		return f.WriteGoAway(0, http2.ErrCodeFrameSize, []byte(name))
	}
	next, err := f.ReadFrame()
	if name == "h2_zero_window_update" && err != nil {
		var connErr http2.ConnectionError
		if errors.As(err, &connErr) && http2.ErrCode(connErr) == http2.ErrCodeProtocol {
			return f.WriteGoAway(0, http2.ErrCodeProtocol, []byte(name))
		}
	}
	if err != nil {
		return err
	}
	switch frame := next.(type) {
	case *http2.PingFrame:
		if name == "h2_unsolicited_ping_ack" && frame.IsAck() && frame.Data == probePing {
			return f.WriteGoAway(0, http2.ErrCodeProtocol, []byte(name))
		}
		if !frame.IsAck() && frame.Data == probePing && (name == "valid_tls13_h2" || name == "missing_sni" || name == "unknown_sni") {
			reply, err := frameBytes("", settings, (*http2.Framer).WriteSettingsAck, pingACK)
			if err != nil {
				return err
			}
			if _, err := conn.Write(reply); err != nil {
				return err
			}
			ack, err := f.ReadFrame()
			if err != nil {
				return err
			}
			if settingsAck, ok := ack.(*http2.SettingsFrame); ok && settingsAck.IsAck() {
				return nil
			}
		}
	case *http2.WindowUpdateFrame:
		if name == "h2_window_overflow" && frame.StreamID == 0 && frame.Increment == 1<<31-1 {
			return f.WriteGoAway(0, http2.ErrCodeFlowControl, []byte(name))
		}
	case *http2.RSTStreamFrame:
		if name == "h2_frame_on_idle_stream" && frame.StreamID == 1 {
			return f.WriteGoAway(0, http2.ErrCodeProtocol, []byte(name))
		}
	case *http2.HeadersFrame:
		if name == "h2_invalid_pseudo_header" && frame.StreamID == 1 {
			fields, err := hpack.NewDecoder(4096, nil).DecodeFull(frame.HeaderBlockFragment())
			if err == nil && frame.HeadersEnded() && !slices.ContainsFunc(fields, func(h hpack.HeaderField) bool { return h.Name == ":method" }) {
				return f.WriteRSTStream(frame.StreamID, http2.ErrCodeProtocol)
			}
		}
	}
	return fmt.Errorf("%s: incorrect frame %T", name, next)
}

func exerciseServerCase(t *testing.T, name string, peer func(net.Conn) error) (Result, error) {
	t.Helper()
	cases, err := SelectCases(ServerCases("probe.example"), name)
	if err != nil {
		t.Fatal(err)
	}
	a, b := net.Pipe()
	local, remote := net.Conn(a), net.Conn(b)
	if name == "truncated_client_hello" {
		a.Close()
		b.Close()
		ar, bw := net.Pipe()
		br, aw := net.Pipe()
		local, remote = splitPipe{ar, aw}, splitPipe{br, bw}
	}
	remote.SetDeadline(time.Now().Add(3 * time.Second))
	done := make(chan error, 1)
	go func() {
		defer remote.Close()
		done <- peer(remote)
	}()
	r := runServerCase(context.Background(), cases[0], ServerOptions{Timeout: 2 * time.Second, IdleTimeout: testIdle},
		func(context.Context) (net.Conn, error) { return local, nil })
	return r, <-done
}

type splitPipe struct {
	net.Conn // Read side
	out      net.Conn
}

func (c splitPipe) Write(p []byte) (int, error)        { return c.out.Write(p) }
func (c splitPipe) CloseWrite() error                  { return c.out.Close() }
func (c splitPipe) Close() error                       { return errors.Join(c.Conn.Close(), c.out.Close()) }
func (c splitPipe) SetWriteDeadline(t time.Time) error { return c.out.SetWriteDeadline(t) }
func (c splitPipe) SetDeadline(t time.Time) error {
	return errors.Join(c.Conn.SetReadDeadline(t), c.out.SetWriteDeadline(t))
}

func TestServerProbeRecordsResetAndRejectsUnknownCase(t *testing.T) {
	tests := ServerCases("probe.example")
	selected, err := SelectCases(tests, "idle_after_connect, valid_tls13_h2,idle_after_connect")
	if err != nil || len(selected) != 2 || selected[0].Name != "idle_after_connect" || selected[1].Name != "valid_tls13_h2" {
		t.Fatalf("unexpected selection: %v, %v", selected, err)
	}
	if _, err := RunServerWithOptions(t.Context(), "127.0.0.1:443", ServerOptions{Cases: "not_a_case"}); err == nil {
		t.Fatal("unknown case was accepted")
	}
	local, peer := net.Pipe()
	defer peer.Close()
	result := runServerCase(t.Context(), selected[0], ServerOptions{}, func(context.Context) (net.Conn, error) {
		return resetOnRead{local}, nil
	})
	if result.TCPEnd != "rst" || result.Close != "rst" || result.ObservationTimeout || result.FirstByteNS != nil {
		t.Fatalf("peer reset should be distinct from local timeout: %+v", result)
	}
}

type resetOnRead struct{ net.Conn }

func (resetOnRead) Read([]byte) (int, error) { return 0, syscall.ECONNRESET }
