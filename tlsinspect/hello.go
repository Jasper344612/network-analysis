package tlsinspect

import (
	"bytes"
	"encoding/binary"
	"fmt"
)

const VersionTLS13 uint16 = 0x0304

type Extension struct {
	ID     uint16 `json:"id"`
	Name   string `json:"name"`
	Length int    `json:"length"`
}

type KeyShare struct {
	Group     uint16 `json:"group"`
	KeyLength int    `json:"key_length,omitempty"`
	PublicKey []byte `json:"public_key,omitempty"`
}

type Hello struct {
	LegacyVersion     uint16      `json:"legacy_version"`
	Random            []byte      `json:"random,omitempty"`
	SessionID         []byte      `json:"session_id,omitempty"`
	SessionIDLength   int         `json:"session_id_length"`
	CipherSuites      []uint16    `json:"cipher_suites"`
	Compression       []int       `json:"compression_methods"`
	Extensions        []Extension `json:"extensions,omitempty"`
	GREASESlots       []string    `json:"grease_slots,omitempty"`
	SNI               []string    `json:"sni,omitempty"`
	ALPN              []string    `json:"alpn,omitempty"`
	SupportedVersions []uint16    `json:"supported_versions,omitempty"`
	SupportedGroups   []uint16    `json:"supported_groups,omitempty"`
	KeyShares         []KeyShare  `json:"key_shares,omitempty"`
	SignatureSchemes  []uint16    `json:"signature_schemes,omitempty"`
	CertSignatures    []uint16    `json:"certificate_signature_schemes,omitempty"`
	PSKModes          []int       `json:"psk_modes,omitempty"`
	ECPointFormats    []int       `json:"ec_point_formats,omitempty"`
	Padding           *int        `json:"padding,omitempty"`
	PSK               *PSK        `json:"psk,omitempty"`
	Resumed           bool        `json:"resumed,omitempty"`
	EarlyData         bool        `json:"early_data,omitempty"`
	Cookie            bool        `json:"cookie,omitempty"`
	SelectedGroup     *uint16     `json:"selected_group,omitempty"`
	HelloRetryRequest bool        `json:"hello_retry_request,omitempty"`
}

// PSK keeps offer lengths and the selected index without logging tickets or binders.
type PSK struct {
	IsLastExtension  bool    `json:"is_last_extension"`
	IdentityCount    int     `json:"identity_count,omitempty"`
	IdentityLengths  []int   `json:"identity_lengths,omitempty"`
	BinderCount      int     `json:"binder_count,omitempty"`
	BinderLengths    []int   `json:"binder_lengths,omitempty"`
	SelectedIdentity *uint16 `json:"selected_identity,omitempty"`
}

// ParseClientHello parses a TLS handshake body, without its four-byte header.
// visit, when provided, receives each extension body for protocol-specific parsing.
func ParseClientHello(body []byte, visit func(Extension, []byte)) (*Hello, error) {
	return parseHelloWithExtensions(body, true, visit)
}

// ParseServerHello parses a ServerHello or HelloRetryRequest handshake body.
func ParseServerHello(body []byte) (*Hello, error) { return parseHello(body, false) }

var helloRetryRandom = []byte{
	0xcf, 0x21, 0xad, 0x74, 0xe5, 0x9a, 0x61, 0x11, 0xbe, 0x1d, 0x8c, 0x02, 0x1e, 0x65, 0xb8, 0x91,
	0xc2, 0xa2, 0x11, 0x16, 0x7a, 0xbb, 0x8c, 0x5e, 0x07, 0x9e, 0x09, 0xe2, 0xc8, 0xa8, 0x33, 0x9c,
}

func IsGREASE(value uint16) bool {
	return value&0x0f0f == 0x0a0a && value>>8 == value&0xff
}

func ExtensionName(id uint16) string {
	if IsGREASE(id) {
		return "GREASE"
	}
	if name, ok := extensionNames[id]; ok {
		return name
	}
	return fmt.Sprintf("unknown_0x%04x", id)
}

var extensionNames = map[uint16]string{
	0: "server_name", 1: "max_fragment_length", 2: "client_certificate_url",
	3: "trusted_ca_keys", 4: "truncated_hmac", 5: "status_request",
	7: "client_authz", 8: "server_authz", 9: "cert_type",
	10: "supported_groups", 11: "ec_point_formats", 13: "signature_algorithms",
	14: "use_srtp", 15: "heartbeat", 16: "alpn", 17: "status_request_v2",
	18: "signed_certificate_timestamp", 19: "client_certificate_type", 20: "server_certificate_type",
	21: "padding", 22: "encrypt_then_mac", 23: "extended_master_secret",
	24: "token_binding", 25: "cached_info", 26: "tls_lts", 27: "compress_certificate",
	28: "record_size_limit", 34: "delegated_credentials", 35: "session_ticket",
	41: "pre_shared_key", 42: "early_data", 43: "supported_versions", 44: "cookie",
	45: "psk_key_exchange_modes", 47: "certificate_authorities", 48: "oid_filters",
	49: "post_handshake_auth", 50: "signature_algorithms_cert", 51: "key_share",
	57: "quic_transport_parameters", 17513: "application_settings_old",
	17613: "application_settings", 0xfe0d: "encrypted_client_hello", 0xff01: "renegotiation_info",
}

// reader centralizes bounds checks for TLS's length-prefixed vectors.
type reader struct {
	b   []byte
	bad bool
}

func (r *reader) take(n int) []byte {
	if r.bad || n > len(r.b) {
		r.bad = true
		return nil
	}
	b := r.b[:n]
	r.b = r.b[n:]
	return b
}

func (r *reader) num8() int {
	if b := r.take(1); b != nil {
		return int(b[0])
	}
	return 0
}

func (r *reader) num16() uint16 {
	if b := r.take(2); b != nil {
		return binary.BigEndian.Uint16(b)
	}
	return 0
}

func (r *reader) vec8() []byte  { return r.take(r.num8()) }
func (r *reader) vec16() []byte { return r.take(int(r.num16())) }
func (r *reader) done() bool    { return !r.bad && len(r.b) == 0 }

func list16(b []byte) ([]uint16, bool) {
	r := reader{b: b}
	var values []uint16
	for len(r.b) > 0 && !r.bad {
		values = append(values, r.num16())
	}
	return values, r.done()
}

func list8(b []byte) []int {
	var values []int
	for _, value := range b {
		values = append(values, int(value))
	}
	return values
}

func parseHello(body []byte, client bool) (*Hello, error) {
	return parseHelloWithExtensions(body, client, nil)
}

func parseHelloWithExtensions(body []byte, client bool, visit func(Extension, []byte)) (*Hello, error) {
	r := reader{b: body}
	h := &Hello{LegacyVersion: r.num16(), Random: r.take(32), SessionID: r.vec8()}
	h.SessionIDLength = len(h.SessionID)
	h.HelloRetryRequest = !client && bytes.Equal(h.Random, helloRetryRandom)
	if client {
		var ok bool
		h.CipherSuites, ok = list16(r.vec16())
		if !ok {
			return h, fmt.Errorf("invalid cipher suites vector")
		}
		h.Compression = list8(r.vec8())
	} else {
		h.CipherSuites = []uint16{r.num16()}
		h.Compression = []int{r.num8()}
	}
	var extensions []byte
	if len(r.b) != 0 {
		extensions = r.vec16()
	}
	if !r.done() {
		return h, fmt.Errorf("truncated or malformed Hello")
	}
	return h, parseExtensions(extensions, h, client, visit)
}

func parseExtensions(block []byte, h *Hello, client bool, visit func(Extension, []byte)) error {
	r := reader{b: block}
	var firstErr error
	for len(r.b) > 0 && !r.bad {
		id := r.num16()
		body := r.vec16()
		if r.bad {
			break
		}
		extension := Extension{ID: id, Name: ExtensionName(id), Length: len(body)}
		h.Extensions = append(h.Extensions, extension)
		if visit != nil {
			visit(extension, body)
		}
		if !parseExtension(id, body, h, client) && firstErr == nil {
			firstErr = fmt.Errorf("malformed %s extension", ExtensionName(id))
		}
		if id == 41 && h.PSK != nil {
			h.PSK.IsLastExtension = r.done()
		}
	}
	h.GREASESlots = greaseSlots(h)
	if !r.done() {
		return fmt.Errorf("truncated extension vector")
	}
	return firstErr
}

func parseExtension(id uint16, body []byte, h *Hello, client bool) bool {
	r := reader{b: body}
	ok := true
	switch id {
	case 0:
		if !client && len(body) == 0 { // A server can acknowledge SNI with an empty extension.
			return true
		}
		names := reader{b: r.vec16()}
		for len(names.b) > 0 && !names.bad {
			kind := names.num8()
			name := names.vec16()
			if kind == 0 && !names.bad {
				h.SNI = append(h.SNI, string(name))
			}
		}
		ok = names.done()
	case 10:
		h.SupportedGroups, ok = list16(r.vec16())
	case 11:
		h.ECPointFormats = list8(r.vec8())
	case 13:
		h.SignatureSchemes, ok = list16(r.vec16())
	case 16:
		protocols := reader{b: r.vec16()}
		for len(protocols.b) > 0 && !protocols.bad {
			name := protocols.vec8()
			if len(name) == 0 {
				return false
			}
			h.ALPN = append(h.ALPN, string(name))
		}
		ok = protocols.done()
	case 21:
		length := len(body)
		h.Padding = &length
		return true
	case 41:
		return parsePSK(body, h, client)
	case 42:
		h.EarlyData = true
	case 44:
		h.Cookie = true
		ok = len(r.vec16()) != 0
	case 43:
		if client {
			h.SupportedVersions, ok = list16(r.vec8())
		} else {
			h.SupportedVersions = []uint16{r.num16()}
		}
	case 45:
		h.PSKModes = list8(r.vec8())
	case 50:
		h.CertSignatures, ok = list16(r.vec16())
	case 51:
		if h.HelloRetryRequest {
			group := r.num16()
			if !r.bad {
				h.SelectedGroup = &group
				h.KeyShares = append(h.KeyShares, KeyShare{Group: group})
			}
			break
		}
		shares := &r
		if client {
			shares = &reader{b: r.vec16()}
		}
		for len(shares.b) > 0 && !shares.bad {
			group, key := shares.num16(), shares.vec16()
			if !shares.bad {
				h.KeyShares = append(h.KeyShares, KeyShare{Group: group, KeyLength: len(key), PublicKey: key})
			}
			if !client {
				break
			}
		}
		ok = shares.done()
	default:
		return true
	}
	return ok && r.done()
}

func parsePSK(body []byte, h *Hello, client bool) bool {
	r := reader{b: body}
	h.PSK = new(PSK)
	if !client {
		selected := r.num16()
		if !r.done() || h.HelloRetryRequest {
			return false
		}
		h.PSK.SelectedIdentity, h.Resumed = &selected, true
		return true
	}
	identities := reader{b: r.vec16()}
	for len(identities.b) > 0 && !identities.bad {
		identity := identities.vec16()
		identities.take(4) // obfuscated_ticket_age
		if identities.bad || len(identity) == 0 {
			return false
		}
		h.PSK.IdentityLengths = append(h.PSK.IdentityLengths, len(identity))
		h.PSK.IdentityCount++
	}
	binders := reader{b: r.vec16()}
	for len(binders.b) > 0 && !binders.bad {
		binder := binders.vec8()
		if binders.bad || len(binder) < 32 {
			return false
		}
		h.PSK.BinderLengths = append(h.PSK.BinderLengths, len(binder))
		h.PSK.BinderCount++
	}
	return r.done() && identities.done() && binders.done() &&
		h.PSK.IdentityCount > 0 && h.PSK.IdentityCount == h.PSK.BinderCount
}

func greaseSlots(h *Hello) []string {
	var slots []string
	appendSlots := func(field string, values []uint16) {
		for i, value := range values {
			if IsGREASE(value) {
				slots = append(slots, fmt.Sprintf("%s[%d]", field, i))
			}
		}
	}
	appendSlots("cipher_suites", h.CipherSuites)
	for i, extension := range h.Extensions {
		if IsGREASE(extension.ID) {
			slots = append(slots, fmt.Sprintf("extensions[%d]", i))
		}
	}
	appendSlots("supported_versions", h.SupportedVersions)
	appendSlots("supported_groups", h.SupportedGroups)
	appendSlots("signature_schemes", h.SignatureSchemes)
	appendSlots("certificate_signature_schemes", h.CertSignatures)
	for i, share := range h.KeyShares {
		if IsGREASE(share.Group) {
			slots = append(slots, fmt.Sprintf("key_shares[%d]", i))
		}
	}
	return slots
}
