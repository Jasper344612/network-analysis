package probe

import (
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"crypto/tls"
	"encoding/binary"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"
)

const sessionResumptionCase = "session_resumption"

type ServerCase struct {
	Name   string
	Phase  string
	action func(*observer) error
}

func (c ServerCase) CaseName() string { return c.Name }

// ServerCases prepares the matrix for a DNS name. IP literals follow Go's
// convention of omitting SNI. The runner supplies the observation timeouts.
func ServerCases(serverName string) []ServerCase {
	cases := []ServerCase{
		{"valid_tls13_h2", PhaseH2, tlsServerProbe(serverName, "h2", h2Baseline)},
		{"invalid_record_version", PhaseClientHello, sendHello(serverName, func(b []byte) []byte {
			b[1], b[2] = 1, 1
			return b
		}, false)},
		{"invalid_record_type", PhaseClientHello, sendHello(serverName, func(b []byte) []byte {
			b[0] = 0x19
			return b
		}, false)},
		{"oversized_record", PhaseClientHello, sendHello(serverName, func(b []byte) []byte {
			binary.BigEndian.PutUint16(b[3:5], 16384+2048+1)
			return b[:5]
		}, false)},
		{"truncated_client_hello", PhaseClientHello, sendHello(serverName, func(b []byte) []byte {
			return b[:len(b)/2]
		}, true)},
		{"plaintext_http", PhaseHandshake, func(o *observer) error {
			return sendProbe(o, []byte("GET / HTTP/1.1\r\nHost: localhost\r\nConnection: close\r\n\r\n"), false)
		}},
		{"unsupported_cipher", PhaseClientHello, func(o *observer) error {
			return sendProbe(o, makeClientHello(serverName, 0xfffe, false), false)
		}},
		{"duplicate_extension", PhaseClientHello, func(o *observer) error {
			return sendProbe(o, makeClientHello(serverName, tls.TLS_AES_128_GCM_SHA256, true), false)
		}},
		{"missing_sni", PhaseHandshake, tlsServerProbe("", "h2", h2Baseline)},
		{"unknown_sni", PhaseHandshake, tlsServerProbe(unknownSNI(serverName), "h2", h2Baseline)},
		{"alpn_mismatch", PhaseHandshake, tlsServerProbe(serverName, "h99", stopAfterTLS)},
		{"corrupted_ciphertext_after_handshake", PhasePostHandshake, tlsServerProbe(serverName, "h2", corruptCiphertext)},
		{"idle_after_connect", PhaseConnect, func(o *observer) error {
			o.result.Applied = true
			o.watch()
			return nil
		}},
		{"idle_mid_client_hello", PhaseClientHello, sendHello(serverName, func(b []byte) []byte {
			return b[:len(b)/2]
		}, false)},
		{"idle_after_tls_before_h2", PhaseH2, tlsServerProbe(serverName, "h2", waitForTLS)},
		{"h2_invalid_preface", PhaseH2, tlsServerProbe(serverName, "h2", h2InvalidPreface)},
		{"h2_missing_initial_settings", PhaseH2, tlsServerProbe(serverName, "h2", h2MissingSettings)},
		{"h2_invalid_settings_value", PhaseH2, tlsServerProbe(serverName, "h2", h2InvalidSettings)},
		{"h2_zero_window_update", PhaseH2, tlsServerProbe(serverName, "h2", h2ZeroWindow)},
		{"h2_window_overflow", PhaseH2, tlsServerProbe(serverName, "h2", h2WindowOverflow)},
		{"h2_invalid_pseudo_header", PhaseH2, tlsServerProbe(serverName, "h2", h2InvalidPseudoHeader)},
		{"h2_unsolicited_ping_ack", PhaseH2, tlsServerProbe(serverName, "h2", h2UnsolicitedPingACK)},
		{"h2_frame_on_idle_stream", PhaseH2, tlsServerProbe(serverName, "h2", h2FrameOnIdleStream)},
		{"h2_oversized_frame", PhaseH2, tlsServerProbe(serverName, "h2", h2OversizedFrame)},
		{"key_update_request", PhasePostHandshake, tlsServerProbe(serverName, "h2", requestKeyUpdate)},
		{sessionResumptionCase, PhaseHandshake, nil},
	}
	cases = append(cases, tls12ServerCases(serverName)...)
	return append(cases, h1ServerCases(serverName)...)
}

func unknownSNI(name string) string {
	if strings.EqualFold(strings.TrimSuffix(name, "."), "unknown.invalid") {
		return "another-unknown.invalid"
	}
	return "unknown.invalid"
}

type ServerOptions struct {
	ServerName      string
	Cases           string // Comma-separated case IDs.
	Timeout         time.Duration
	IdleTimeout     time.Duration
	Parallel        int
	LongIdleTimeout time.Duration
}

// RunServer retains the original sequential entry point.
func RunServer(ctx context.Context, target string, timeout time.Duration) []Result {
	results, _ := RunServerWithOptions(ctx, target, ServerOptions{Timeout: timeout})
	return results
}

// RunServerWithOptions opens a fresh connection for each selected case.
func RunServerWithOptions(ctx context.Context, target string, opts ServerOptions) ([]Result, error) {
	host, _, err := net.SplitHostPort(target)
	if err != nil {
		return nil, err
	}
	if opts.ServerName == "" {
		opts.ServerName = host
		if net.ParseIP(host) != nil {
			opts.ServerName = "localhost"
		}
	}
	available := ServerCases(opts.ServerName)
	if opts.LongIdleTimeout > 0 {
		available = append(available, ServerCase{LongIdleCase, PhaseH2, tlsServerProbe(opts.ServerName, "h2", longIdleH2(opts.LongIdleTimeout))})
	}
	cases, err := SelectCases(available, opts.Cases)
	if err != nil {
		return nil, err
	}
	var dialer net.Dialer
	results := make([]Result, len(cases))
	var workers sync.WaitGroup
	workers.Add(max(1, min(opts.Parallel, len(cases))))
	next := make(chan int)
	for range max(1, min(opts.Parallel, len(cases))) {
		go func() {
			defer workers.Done()
			for i := range next {
				results[i] = runServerCase(ctx, cases[i], opts, func(ctx context.Context) (net.Conn, error) {
					return dialer.DialContext(ctx, "tcp", target)
				})
			}
		}()
	}
	count := 0
schedule:
	for i := range cases {
		if ctx.Err() != nil {
			break
		}
		select {
		case <-ctx.Done():
			break schedule
		case next <- i:
			count++
		}
	}
	close(next)
	workers.Wait()
	return results[:count], nil
}

func runServerCase(ctx context.Context, test ServerCase, opts ServerOptions, dial func(context.Context) (net.Conn, error)) Result {
	if opts.Timeout <= 0 {
		opts.Timeout = DefaultTimeout
	}
	if opts.IdleTimeout <= 0 {
		opts.IdleTimeout = DefaultIdleTimeout
	}
	if test.Name == sessionResumptionCase {
		return runResumption(ctx, opts, dial)
	}
	longIdle := time.Duration(0)
	if test.Name == LongIdleCase {
		longIdle = opts.LongIdleTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, opts.Timeout+longIdle)
	defer cancel()
	start := time.Now()
	result := newResult(RoleServer, test.Name, test.Phase)
	conn, err := dial(ctx)
	if err != nil {
		result.ElapsedNS, result.Close, result.Error = time.Since(start).Nanoseconds(), "dial_error", err.Error()
		result.ObservationTimeout = isTimeout(err)
		return result
	}
	o := &observer{Conn: conn, ctx: ctx, idle: opts.IdleTimeout, result: result, start: start}
	o.configureIdle(opts.Timeout, longIdle)
	return observe(o, test.action)
}

func sendHello(name string, change func([]byte) []byte, halfClose bool) func(*observer) error {
	return func(o *observer) error {
		return sendProbe(o, change(makeClientHello(name, tls.TLS_AES_128_GCM_SHA256, false)), halfClose)
	}
}

func sendProbe(o *observer, request []byte, halfClose bool) error {
	o.watch()
	if _, err := o.Write(request); err != nil {
		return err
	}
	if halfClose {
		c, ok := o.Conn.(interface{ CloseWrite() error })
		if !ok {
			return fmt.Errorf("connection does not support closing its write side")
		}
		if err := c.CloseWrite(); err != nil {
			return err
		}
	}
	o.result.Applied = true
	return nil
}

func makeClientHello(name string, suite uint16, duplicate bool) []byte {
	body := make([]byte, 34)
	body[0], body[1] = 3, 3
	rand.Read(body[2:])
	body = append(body, 0, 0, 2, byte(suite>>8), byte(suite), 1, 0) // Session ID, suites and compression.
	var extensions []byte
	extend := func(id uint16, value []byte) {
		extensions = appendHelloExtension(extensions, id, value)
	}
	group := []byte{0, 2, 0, 29} // X25519
	extend(10, group)
	extend(13, []byte{0, 8, 4, 3, 8, 4, 8, 7, 4, 1}) // ECDSA, RSA-PSS, Ed25519, RSA PKCS#1.
	extend(43, []byte{2, 3, 4})                      // TLS 1.3
	key, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		panic(err) // crypto/rand.Reader failure is fatal.
	}
	extend(51, vector16(append([]byte{0, 29}, vector16(key.PublicKey().Bytes())...)))
	extend(16, []byte{0, 3, 2, 'h', '2'}) // ALPN
	if name = strings.TrimSuffix(name, "."); name != "" && net.ParseIP(name) == nil {
		extend(0, vector16(append([]byte{0}, vector16([]byte(name))...)))
	}
	if duplicate {
		extend(10, group)
	}
	return handshakeRecord(1, append(body, vector16(extensions)...))
}

func vector16(value []byte) []byte {
	return append(binary.BigEndian.AppendUint16(nil, uint16(len(value))), value...)
}

func handshakeRecord(typ byte, body []byte) []byte {
	length := len(body)
	record := binary.BigEndian.AppendUint16([]byte{22, 3, 3}, uint16(length+4))
	record = append(record, typ, byte(length>>16), byte(length>>8), byte(length))
	return append(record, body...)
}
