package probe

import (
	"bytes"
	"crypto/rand"
	"crypto/tls"
	"encoding/binary"
	"io"
	"net"
	"slices"
	"strings"

	"github.com/Jasper344612/network-analysis/tlsinspect"
)

type TLS12Observation struct {
	HandshakeComplete   bool     `json:"handshake_complete"`
	OfferedCipherSuites []uint16 `json:"offered_cipher_suites,omitempty"`
	CipherSuite         *uint16  `json:"cipher_suite,omitempty"`
	CipherOfferIndex    *int     `json:"cipher_offer_index,omitempty"`
	SelectedGroup       *uint16  `json:"selected_group,omitempty"`
}

var tls12CipherSuites = []uint16{
	tls.TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256, tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256,
	tls.TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384, tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384,
	tls.TLS_ECDHE_ECDSA_WITH_CHACHA20_POLY1305_SHA256, tls.TLS_ECDHE_RSA_WITH_CHACHA20_POLY1305_SHA256,
}

func tls12ServerCases(name string) []ServerCase {
	return []ServerCase{
		{"tls12_valid_handshake", PhaseHandshake, tls12HandshakeProbe(name, false)},
		{"tls12_unsupported_curve", PhaseClientHello, func(o *observer) error {
			o.result.TLS12 = new(TLS12Observation)
			return sendProbe(o, unsupportedCurveHello(name), false)
		}},
		{"tls12_renegotiation_attempt", PhasePostHandshake, tls12HandshakeProbe(name, true)},
	}
}

func tls12HandshakeProbe(name string, renegotiate bool) func(*observer) error {
	return func(o *observer) error {
		o.result.TLS12 = new(TLS12Observation)
		conn := tls.Client(o, &tls.Config{
			ServerName: name, MinVersion: tls.VersionTLS12, MaxVersion: tls.VersionTLS12,
			CipherSuites: tls12CipherSuites, KeyLogWriter: &o.keys, InsecureSkipVerify: true,
		})
		err := conn.HandshakeContext(o.ctx)
		if !renegotiate {
			o.result.Applied = len(o.sent) > 0
		}
		o.watch()
		if err != nil {
			return err
		}
		state := conn.ConnectionState()
		o.result.TLSVersion, o.result.ALPN = state.Version, state.NegotiatedProtocol
		o.result.TLS12.HandshakeComplete = true
		if !renegotiate {
			return errComplete
		}
		log, err := tlsinspect.ParseKeyLog(bytes.NewReader(o.keys.Bytes()))
		if err != nil {
			return err
		}
		wire, err := tlsinspect.TLS12RenegotiationRecord(o.sent, o.result.Response, log)
		if err != nil {
			return err
		}
		if _, err := o.Write(wire); err != nil {
			return err
		}
		o.result.Applied = true
		// Read the peer's authenticated response from the capture, without
		// making crypto/tls initiate any extra handshake messages.
		_, err = io.Copy(io.Discard, o)
		return err
	}
}

func unsupportedCurveHello(name string) []byte {
	body := make([]byte, 34)
	body[0], body[1] = 3, 3
	rand.Read(body[2:])
	var suites []byte
	for _, suite := range tls12CipherSuites {
		suites = binary.BigEndian.AppendUint16(suites, suite)
	}
	body = append(body, 0) // Empty session ID.
	body = append(body, vector16(suites)...)
	body = append(body, 1, 0) // Null compression.
	var extensions []byte
	extensions = appendHelloExtension(extensions, 10, []byte{0, 2, 0xff, 0xff})
	extensions = appendHelloExtension(extensions, 11, []byte{1, 0})
	extensions = appendHelloExtension(extensions, 13, []byte{0, 12, 4, 3, 5, 3, 6, 3, 8, 4, 4, 1, 5, 1})
	extensions = appendHelloExtension(extensions, 43, []byte{2, 3, 3})
	extensions = appendHelloExtension(extensions, 0xff01, []byte{0})
	if name = strings.TrimSuffix(name, "."); name != "" && net.ParseIP(name) == nil {
		extensions = appendHelloExtension(extensions, 0, vector16(append([]byte{0}, vector16([]byte(name))...)))
	}
	return handshakeRecord(1, append(body, vector16(extensions)...))
}

func appendHelloExtension(out []byte, id uint16, data []byte) []byte {
	return append(binary.BigEndian.AppendUint16(out, id), vector16(data)...)
}

func (out *TLS12Observation) inspect(p tlsinspect.Profile) {
	for _, h := range p.ClientToServer.Handshakes {
		if h.Type == "client_hello" && h.Hello != nil {
			out.OfferedCipherSuites = h.Hello.CipherSuites
			break
		}
	}
	for _, h := range p.ServerToClient.Handshakes {
		switch {
		case h.Type == "server_hello" && h.Hello != nil && out.CipherSuite == nil:
			if p.NegotiatedVersion != tls.VersionTLS12 {
				continue
			}
			selected := h.Hello.CipherSuites[0]
			out.CipherSuite = &selected
			if i := slices.Index(out.OfferedCipherSuites, selected); i >= 0 {
				out.CipherOfferIndex = &i
			}
		case h.Type == "server_key_exchange" && h.KeyExchangeGroup != nil && out.SelectedGroup == nil:
			out.SelectedGroup = h.KeyExchangeGroup
		}
	}
}
