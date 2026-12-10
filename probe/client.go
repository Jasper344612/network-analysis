package probe

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"slices"
	"time"

	"github.com/Jasper344612/network-analysis/tlsinspect"
)

// ClientCase is a local test peer's behavior on one accepted TCP connection.
type ClientCase struct {
	Name            string
	Phase           string
	Respond         func(context.Context, net.Conn) error
	LongIdleTimeout time.Duration
}

func (c ClientCase) CaseName() string { return c.Name }

// ClientSuite owns the short-lived CA shared by its baseline and certificate
// cases. The unknown-CA case uses a different signing key.
type ClientSuite struct {
	Cases []ClientCase
	CAPEM []byte
}

func ClientCases() ([]ClientCase, error) {
	suite, err := NewClientSuite("localhost")
	return suite.Cases, err
}

func NewClientSuite(name string) (ClientSuite, error) {
	return NewClientSuiteWithLongIdle(name, 0)
}

func NewClientSuiteWithLongIdle(name string, longIdle time.Duration) (ClientSuite, error) {
	if name == "" {
		name = "localhost"
	}
	now := time.Now()
	ca, err := newCA(now)
	if err != nil {
		return ClientSuite{}, err
	}
	unknown, err := newCA(now)
	if err != nil {
		return ClientSuite{}, err
	}
	from, to := now.Add(-time.Hour), now.Add(12*time.Hour)
	valid, err := ca.leaf(name, 2, from, to)
	if err != nil {
		return ClientSuite{}, err
	}
	untrusted, err := unknown.leaf(name, 2, from, to)
	if err != nil {
		return ClientSuite{}, err
	}
	wrongName, err := ca.leaf(unknownSNI(name), 3, from, to)
	if err != nil {
		return ClientSuite{}, err
	}
	expired, err := ca.leaf(name, 4, now.Add(-48*time.Hour), now.Add(-24*time.Hour))
	if err != nil {
		return ClientSuite{}, err
	}
	cases := []ClientCase{
		clientCase("valid_server_tls13_h2", PhaseH2, tlsClientProbe(valid, false, h2Reply(h2ServeOK))),
		clientCase("bad_record_mac_alert", PhaseHandshake, rawReply([]byte{21, 3, 3, 0, 2, 2, 20})),
		clientCase("corrupted_server_ciphertext", PhasePostHandshake, tlsClientProbe(valid, false, corruptCiphertext)),
		clientCase("invalid_server_hello", PhaseHandshake, rawReply(handshakeRecord(2, []byte{3, 3}))),
		clientCase("server_alpn_unsolicited", PhaseHandshake, tlsClientProbe(valid, true, stopAfterTLS)),
		clientCase("cert_unknown_ca", PhaseHandshake, tlsClientProbe(untrusted, false, stopAfterTLS)),
		clientCase("cert_wrong_san", PhaseHandshake, tlsClientProbe(wrongName, false, stopAfterTLS)),
		clientCase("cert_expired", PhaseHandshake, tlsClientProbe(expired, false, stopAfterTLS)),
		clientCase("server_silent_after_ch", PhaseClientHello, rawReply(nil)),
		clientCase("h2_server_invalid_settings", PhaseH2, tlsClientProbe(valid, false, h2Reply(h2ServeInvalidSettings))),
		clientCase("h2_server_unsolicited_ping_ack", PhaseH2, tlsClientProbe(valid, false, h2Reply(h2ServePingACK))),
		clientCase("h2_server_goaway_no_error", PhaseH2, tlsClientProbe(valid, false, h2Reply(h2ServeGoAway))),
		clientCase("h2_server_rst_stream_protocol_error", PhaseH2, tlsClientProbe(valid, false, h2Reply(h2ServeReset))),
		clientCase("h2_server_zero_window_update", PhaseH2, tlsClientProbe(valid, false, h2Reply(h2ServeZeroWindow))),
		clientCase("server_hello_retry_request", PhaseHandshake, tlsClientProbeWithCurves(valid, false, []tls.CurveID{tls.CurveP256}, stopAfterTLS)),
		clientCase("key_update_request", PhasePostHandshake, tlsClientProbe(valid, false, requestKeyUpdate)),
	}
	if longIdle > 0 {
		idleCase := clientCase(LongIdleCase, PhaseH2, tlsClientProbe(valid, false, longIdleH2(longIdle)))
		idleCase.LongIdleTimeout = longIdle
		cases = append(cases, idleCase)
	}
	return ClientSuite{CAPEM: ca.pem(), Cases: cases}, nil
}

func clientCase(name, phase string, run func(*observer) error) ClientCase {
	return ClientCase{Name: name, Phase: phase, Respond: func(ctx context.Context, conn net.Conn) error {
		if o, ok := conn.(*observer); ok {
			return run(o)
		}
		// Respond is also usable on its own. RunClient adds result collection
		// and always closes the connection.
		if deadline, ok := ctx.Deadline(); ok {
			conn.SetDeadline(deadline)
		}
		o := &observer{Conn: conn, ctx: ctx, idle: DefaultIdleTimeout, start: time.Now(), result: newResult(RoleClient, name, phase)}
		return run(o)
	}}
}

func RunClient(ctx context.Context, conn net.Conn, test ClientCase, timeout time.Duration) Result {
	return RunClientWithTimeouts(ctx, conn, test, timeout, DefaultIdleTimeout)
}

// RunClientWithTimeouts runs one case and closes conn. Response includes the
// peer's ClientHello, so FirstByteNS measures onset of client traffic.
func RunClientWithTimeouts(ctx context.Context, conn net.Conn, test ClientCase, timeout, idle time.Duration) Result {
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	if idle <= 0 {
		idle = DefaultIdleTimeout
	}
	longIdle := max(0, test.LongIdleTimeout)
	ctx, cancel := context.WithTimeout(ctx, timeout+longIdle)
	defer cancel()
	phase := test.Phase
	if phase == "" {
		phase = PhaseHandshake
	}
	o := &observer{Conn: conn, ctx: ctx, idle: idle, result: newResult(RoleClient, test.Name, phase), start: time.Now()}
	o.configureIdle(timeout, longIdle)
	return observe(o, func(o *observer) error { return test.Respond(ctx, o) })
}

func rawReply(reply []byte) func(*observer) error {
	return func(o *observer) error {
		if err := readClientHello(o); err != nil {
			return err
		}
		o.watch()
		if len(reply) != 0 {
			if _, err := o.Write(reply); err != nil {
				return err
			}
		}
		o.result.Applied = true
		return nil
	}
}

func readClientHello(r io.Reader) error {
	var hello []byte
	for {
		var header [5]byte
		if _, err := io.ReadFull(r, header[:]); err != nil {
			return err
		}
		n := int(binary.BigEndian.Uint16(header[3:]))
		if header[0] != 22 || n > 16384 || n == 0 {
			return fmt.Errorf("expected ClientHello handshake record")
		}
		offset := len(hello)
		hello = slices.Grow(hello, n)[:offset+n]
		if _, err := io.ReadFull(r, hello[offset:]); err != nil {
			return err
		}
		if len(hello) >= 4 {
			if hello[0] != 1 {
				return fmt.Errorf("expected ClientHello handshake message")
			}
			length := int(hello[1])<<16 | int(hello[2])<<8 | int(hello[3])
			if len(hello) >= 4+length {
				return nil
			}
		}
	}
}

func tlsClientProbe(cert tls.Certificate, unsolicitedALPN bool, action func(*observer, *tls.Conn) error) func(*observer) error {
	return tlsClientProbeWithCurves(cert, unsolicitedALPN, nil, action)
}

func tlsClientProbeWithCurves(cert tls.Certificate, unsolicitedALPN bool, curves []tls.CurveID, action func(*observer, *tls.Conn) error) func(*observer) error {
	return func(o *observer) error {
		cfg := &tls.Config{
			MinVersion: tls.VersionTLS13, MaxVersion: tls.VersionTLS13,
			NextProtos: []string{"h2"}, Certificates: []tls.Certificate{cert},
			KeyLogWriter: &o.keys, SessionTicketsDisabled: true, CurvePreferences: curves,
		}
		if unsolicitedALPN {
			cfg.GetConfigForClient = func(info *tls.ClientHelloInfo) (*tls.Config, error) {
				// crypto/tls hashes the original ClientHello bytes and uses
				// this parsed slice for selection. Change only the latter so
				// EncryptedExtensions stays validly encrypted for the client.
				if len(info.SupportedProtos) == 0 {
					return nil, fmt.Errorf("client did not offer ALPN")
				}
				protocol := "h99"
				for slices.Contains(info.SupportedProtos, protocol) {
					protocol += "9"
				}
				info.SupportedProtos[0] = protocol
				selected := cfg.Clone()
				selected.NextProtos = []string{protocol}
				return selected, nil
			}
		}
		conn := tls.Server(o, cfg)
		err := conn.HandshakeContext(o.ctx)
		if o.result.Phase == PhaseHandshake && o.sentHandshakeParameters(unsolicitedALPN) {
			o.result.Applied = true
		}
		if o.result.Name != LongIdleCase {
			o.watch()
		}
		if err != nil {
			return err
		}
		state := conn.ConnectionState()
		o.result.TLSVersion, o.result.ALPN = state.Version, state.NegotiatedProtocol
		if o.result.Phase == PhaseH2 && state.NegotiatedProtocol != "h2" {
			return fmt.Errorf("TLS peer did not negotiate h2")
		}
		return action(o, conn)
	}
}

func (o *observer) sentHandshakeParameters(unsolicited bool) bool {
	c2s, s2c := o.result.Response, o.sent
	log, _ := tlsinspect.ParseKeyLog(bytes.NewReader(o.keys.Bytes()))
	profile := tlsinspect.Inspect(c2s, s2c, log)
	for _, message := range profile.ServerToClient.Handshakes {
		if unsolicited && message.Type == "encrypted_extensions" && len(message.ALPN) > 0 && message.ALPN[0] != "h2" ||
			!unsolicited && message.Type == "certificate" && message.Certificate != nil {
			return true
		}
	}
	return false
}
