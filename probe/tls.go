package probe

import (
	"bytes"
	"crypto/tls"
	"fmt"
	"io"

	"github.com/Jasper344612/network-analysis/tlsinspect"
)

func tlsServerProbe(name, alpn string, action func(*observer, *tls.Conn) error) func(*observer) error {
	return func(o *observer) error {
		conn := tls.Client(o, &tls.Config{
			ServerName: name, NextProtos: []string{alpn}, KeyLogWriter: &o.keys,
			// The server's certificate is independent of SNI and protocol behavior.
			InsecureSkipVerify: true,
			MinVersion:         tls.VersionTLS13,
			MaxVersion:         tls.VersionTLS13,
		})
		// For SNI and ALPN cases, the ClientHello itself is the stimulus.
		if o.result.Phase == PhaseHandshake {
			defer func() { o.result.Applied = len(o.sent) > 0 }()
		}
		if err := conn.HandshakeContext(o.ctx); err != nil {
			o.watch()
			return err
		}
		state := conn.ConnectionState()
		o.result.TLSVersion, o.result.ALPN = state.Version, state.NegotiatedProtocol
		if o.result.Name != LongIdleCase {
			o.watch()
		}
		if alpn == "h2" && o.result.Name != "key_update_request" && state.NegotiatedProtocol != "h2" {
			return fmt.Errorf("TLS peer did not negotiate h2")
		}
		return action(o, conn)
	}
}

func stopAfterTLS(_ *observer, _ *tls.Conn) error { return errComplete }

func waitForTLS(o *observer, conn *tls.Conn) error {
	o.result.Applied = true
	_, err := io.Copy(io.Discard, conn)
	return err
}

func corruptCiphertext(o *observer, conn *tls.Conn) error {
	o.corrupt = true
	if _, err := conn.Write([]byte{0}); err != nil {
		return err
	}
	return waitForTLS(o, conn)
}

func requestKeyUpdate(o *observer, _ *tls.Conn) error {
	log, err := tlsinspect.ParseKeyLog(bytes.NewReader(o.keys.Bytes()))
	if err != nil {
		return err
	}
	c2s, s2c := o.sent, o.result.Response
	client := o.result.Role == RoleServer
	if !client {
		c2s, s2c = s2c, c2s
	}
	wire, err := tlsinspect.KeyUpdateRecord(c2s, s2c, log, client)
	if err != nil {
		return err
	}
	o.keyUpdateAfterWire = len(o.result.Response)
	if _, err := o.Write(wire); err != nil {
		return err
	}
	o.result.Applied = true
	o.result.KeyUpdate = &KeyUpdateObservation{Request: 1}
	// Keep crypto/tls in read-only mode by observing the remaining wire
	// bytes directly, including anything it already buffered during the
	// handshake (the observer captured those bytes on the original Read).
	o.watch()
	_, err = io.Copy(io.Discard, o)
	return err
}
