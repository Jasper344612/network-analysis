// Package tlsinspect dissects TLS records and decrypts TLS 1.3 with a key log.
package tlsinspect

import (
	"encoding/binary"
	"fmt"
	"sort"
)

const (
	changeCipherSpec = 20
	alertType        = 21
	handshakeType    = 22
	applicationType  = 23
	clientHello      = 1
	serverHello      = 2
	encryptedExts    = 8
	finished         = 20
	keyUpdate        = 24
)

type Alert struct {
	Level       uint8  `json:"level"`
	LevelName   string `json:"level_name"`
	Code        uint8  `json:"code"`
	Description string `json:"description"`
}

type Record struct {
	StartOffset         int     `json:"start_offset"`
	EndOffset           int     `json:"end_offset"` // End of captured wire bytes, even if truncated.
	Type                string  `json:"type"`
	Version             uint16  `json:"version"`
	Length              int     `json:"length"`
	Incomplete          bool    `json:"incomplete,omitempty"`
	InnerType           string  `json:"inner_type,omitempty"`
	Epoch               string  `json:"epoch,omitempty"`
	ExplicitNonceLength int     `json:"explicit_nonce_length,omitempty"`
	InnerPadding        int     `json:"inner_padding,omitempty"`
	Alerts              []Alert `json:"alerts,omitempty"`
	Plaintext           []byte  `json:"plaintext,omitempty"` // Authenticated alert or handshake bytes.
	Error               string  `json:"error,omitempty"`
}

type Handshake struct {
	// Wire offsets enclose the message bytes, including its handshake header.
	// For encrypted messages they locate the corresponding ciphertext bytes.
	StartOffset           int          `json:"start_offset"`
	EndOffset             int          `json:"end_offset"`
	RecordIndices         []int        `json:"record_indices,omitempty"`
	Epoch                 string       `json:"epoch,omitempty"`
	Certificate           *Certificate `json:"certificate,omitempty"`
	TicketLifetimeSeconds *uint32      `json:"ticket_lifetime_seconds,omitempty"`
	KeyExchangeGroup      *uint16      `json:"key_exchange_group,omitempty"`
	KeyUpdateRequest      *uint8       `json:"key_update_request,omitempty"`
	Type                  string       `json:"type"`
	Length                int          `json:"length"`
	Hello                 *Hello       `json:"hello,omitempty"`
	Extensions            []Extension  `json:"extensions,omitempty"`
	EarlyData             bool         `json:"early_data,omitempty"`
	ALPN                  []string     `json:"alpn,omitempty"`
	Error                 string       `json:"error,omitempty"`
}

// ApplicationSpan maps consecutive application plaintext bytes to their record.
type ApplicationSpan struct {
	StartOffset int `json:"start_offset"`
	EndOffset   int `json:"end_offset"`
	RecordIndex int `json:"record_index"`
}

type Direction struct {
	DecryptionStatus       DecryptionStatus  `json:"decryption_status,omitempty"`
	TLS13                  *RecordLayer      `json:"tls13_record_layer,omitempty"`
	ApplicationSpans       []ApplicationSpan `json:"application_spans,omitempty"`
	EncryptedRecordLengths []int             `json:"encrypted_record_lengths,omitempty"`
	Records                []Record          `json:"records"`
	Handshakes             []Handshake       `json:"handshakes,omitempty"`
	ApplicationData        []byte            `json:"application_data,omitempty"`
	Diagnostics            []string          `json:"diagnostics,omitempty"`
}

// ApplicationRecord resolves a nonempty plaintext range wholly contained in a record.
func (d Direction) ApplicationRecord(start, end int) (int, bool) {
	if start < 0 || end <= start {
		return 0, false
	}
	spans := d.ApplicationSpans
	i := sort.Search(len(spans), func(i int) bool { return spans[i].EndOffset > start })
	if i == len(spans) || start < spans[i].StartOffset || end > spans[i].EndOffset {
		return 0, false
	}
	record := spans[i].RecordIndex
	return record, record >= 0 && record < len(d.Records)
}

// ApplicationWireRange maps plaintext offsets to the first ciphertext content
// byte and the end of the last record, including its authentication tag.
func (d Direction) ApplicationWireRange(start, end int) (wireStart, wireEnd int, ok bool) {
	if start < 0 || end <= start || end > len(d.ApplicationData) {
		return 0, 0, false
	}
	spans := d.ApplicationSpans
	first := sort.Search(len(spans), func(i int) bool { return spans[i].EndOffset > start })
	last := sort.Search(len(spans), func(i int) bool { return spans[i].EndOffset >= end })
	if first == len(spans) || last == len(spans) || spans[first].StartOffset > start {
		return 0, 0, false
	}
	from, to := spans[first].RecordIndex, spans[last].RecordIndex
	if from < 0 || to < from || to >= len(d.Records) {
		return 0, 0, false
	}
	return d.Records[from].StartOffset + 5 + d.Records[from].ExplicitNonceLength + start - spans[first].StartOffset, d.Records[to].EndOffset, true
}

type Profile struct {
	DecryptionStatus  DecryptionStatus `json:"decryption_status,omitempty"`
	JA3               *JA3Fingerprint  `json:"ja3,omitempty"`
	JA4               string           `json:"ja4,omitempty"`
	JA4S              string           `json:"ja4s,omitempty"`
	NegotiatedVersion uint16           `json:"negotiated_version,omitempty"`
	Resumed           bool             `json:"resumed,omitempty"`
	SelectedIdentity  *uint16          `json:"selected_identity,omitempty"`
	HelloRetry        *HelloRetry      `json:"hello_retry,omitempty"`
	NegotiatedALPN    string           `json:"negotiated_alpn,omitempty"`
	ClientToServer    Direction        `json:"c2s"`
	ServerToClient    Direction        `json:"s2c"`
}

type rawRecord struct {
	start  int
	header []byte
	body   []byte
}

func (r rawRecord) length() int {
	return int(binary.BigEndian.Uint16(r.header[3:]))
}

func frameRecords(stream []byte) ([]rawRecord, string) {
	var records []rawRecord
	for offset := 0; len(stream) >= 5; {
		n := int(binary.BigEndian.Uint16(stream[3:5]))
		captured := min(n, len(stream)-5)
		records = append(records, rawRecord{start: offset, header: stream[:5], body: stream[5 : 5+captured]})
		if captured != n {
			return records, fmt.Sprintf("record %d: expected %d payload bytes, captured %d", len(records)-1, n, captured)
		}
		stream = stream[5+n:]
		offset += 5 + n
	}
	if len(stream) != 0 {
		return records, fmt.Sprintf("incomplete TLS record header: %d of 5 bytes", len(stream))
	}
	return records, ""
}

type handshakePart struct {
	start, length, record int
}

type handshakes struct {
	pending []byte
	parts   []handshakePart
}

func (h *handshakes) add(b []byte, start, record int, visit func(uint8, []byte, int, int, []int)) {
	if len(b) == 0 {
		return
	}
	if len(h.pending) == 0 {
		h.pending = b[:len(b):len(b)]
	} else {
		h.pending = append(h.pending, b...)
	}
	h.parts = append(h.parts, handshakePart{start, len(b), record})
	for len(h.pending) >= 4 {
		n := int(h.pending[1])<<16 | int(h.pending[2])<<8 | int(h.pending[3])
		if n > len(h.pending)-4 {
			break
		}
		start := h.parts[0].start
		var end int
		var indices []int
		for remaining := 4 + n; remaining > 0; {
			part := &h.parts[0]
			used := min(remaining, part.length)
			indices = append(indices, part.record)
			end = part.start + used
			part.start, part.length = end, part.length-used
			if part.length == 0 {
				h.parts = h.parts[1:]
			}
			remaining -= used
		}
		visit(h.pending[0], h.pending[4:4+n], start, end, indices)
		h.pending = h.pending[4+n:]
	}
}

func findHello(records []rawRecord, client bool) *Hello {
	expected := uint8(serverHello)
	if client {
		expected = clientHello
	}
	var hello *Hello
	var assembler handshakes
	for i, r := range records {
		if r.header[0] != handshakeType || r.length() != len(r.body) {
			continue
		}
		assembler.add(r.body, r.start+5, i, func(typ uint8, body []byte, _, _ int, _ []int) {
			if typ == expected && (hello == nil || hello.HelloRetryRequest) {
				if candidate, err := parseHello(body, client); err == nil {
					hello = candidate
				}
			}
		})
		if hello != nil && !hello.HelloRetryRequest {
			return hello
		}
	}
	return hello
}

// Inspect expects independent, reassembled TCP byte streams starting at the
// beginning of the connection. A missing key log still permits plaintext inspection.
func Inspect(c2s, s2c []byte, log KeyLog) Profile {
	clientRecords, clientDiagnostic := frameRecords(c2s)
	serverRecords, serverDiagnostic := frameRecords(s2c)
	ch := findHello(clientRecords, true)
	sh := findHello(serverRecords, false)
	var p Profile
	if ch != nil {
		ja3 := fingerprintJA3(ch)
		p.JA3, p.JA4 = &ja3, fingerprintJA4(ch)
	}
	if sh != nil && !sh.HelloRetryRequest {
		p.JA4S = fingerprintJA4S(sh)
	}
	var suite cipherSuite
	var secrets map[string][]byte
	if sh != nil {
		suite = suites[sh.CipherSuites[0]]
		p.NegotiatedVersion = sh.LegacyVersion
		if len(sh.SupportedVersions) == 1 {
			p.NegotiatedVersion = sh.SupportedVersions[0]
		}
		if len(sh.ALPN) == 1 {
			p.NegotiatedALPN = sh.ALPN[0]
		}
		if ch != nil && len(ch.Random) == 32 && len(sh.CipherSuites) == 1 && !sh.HelloRetryRequest {
			secrets = log[[32]byte(ch.Random)]
		}
	}
	status := DecryptionUnknown
	var clientLegacy, serverLegacy *legacyKey
	var legacyECDHE bool
	switch {
	case p.NegotiatedVersion == VersionTLS13:
		switch {
		case sh.HelloRetryRequest:
			status = DecryptionUnknown
		case suite.hash == nil:
			status = DecryptionCipherUnsupported
		case len(secrets) == 0:
			status = DecryptionNoKeyLog
		default:
			status = DecryptionFull
		}
	case p.NegotiatedVersion == VersionTLS12:
		status = DecryptionTLS12Unsupported
		clientLegacy, serverLegacy = tls12Keys(ch, sh, log)
		legacyECDHE = isLegacyECDHE(sh.CipherSuites[0])
		if clientLegacy != nil && serverLegacy != nil {
			status = DecryptionFull
		}
	case p.NegotiatedVersion != 0:
		status = DecryptionTLS12Unsupported
	}
	tls13 := p.NegotiatedVersion == VersionTLS13
	p.ClientToServer = inspectDirection(clientRecords, clientDiagnostic, tls13, status, suite, secrets[clientHandshake], secrets[clientTraffic], clientLegacy, false)
	p.ServerToClient = inspectDirection(serverRecords, serverDiagnostic, tls13, status, suite, secrets[serverHandshake], secrets[serverTraffic], serverLegacy, legacyECDHE)
	if tls13 && !sh.HelloRetryRequest && sh.PSK != nil && sh.PSK.SelectedIdentity != nil {
		p.SelectedIdentity, p.Resumed = sh.PSK.SelectedIdentity, true
	}
	p.HelloRetry = summarizeHelloRetry(p.ClientToServer, p.ServerToClient)
	p.DecryptionStatus = status
	if p.ClientToServer.DecryptionStatus == DecryptionPartial || p.ServerToClient.DecryptionStatus == DecryptionPartial {
		p.DecryptionStatus = DecryptionPartial
	}
	for _, message := range p.ServerToClient.Handshakes {
		if message.Type == "encrypted_extensions" && len(message.ALPN) == 1 {
			p.NegotiatedALPN = message.ALPN[0]
		}
	}
	return p
}

func inspectDirection(records []rawRecord, diagnostic string, tls13 bool, status DecryptionStatus, suite cipherSuite, hsSecret, appSecret []byte, legacy *legacyKey, legacyECDHE bool) Direction {
	d := Direction{DecryptionStatus: status, Records: make([]Record, 0, len(records))}
	if diagnostic != "" {
		d.Diagnostics = append(d.Diagnostics, diagnostic)
	}
	var hsKey, appKey *trafficKey
	if tls13 && suite.hash != nil {
		var err error
		hsKey, err = makeTrafficKey(suite, hsSecret)
		if err != nil {
			d.Diagnostics = append(d.Diagnostics, "handshake key: "+err.Error())
		}
		appKey, err = makeTrafficKey(suite, appSecret)
		if err != nil {
			d.Diagnostics = append(d.Diagnostics, "application key: "+err.Error())
		}
	}
	var assembler handshakes
	encryptedLegacy := false
	var lastHandshakeEpoch string
	for i, raw := range records {
		typ := raw.header[0]
		r := Record{
			Type: recordName(typ), Version: binary.BigEndian.Uint16(raw.header[1:3]), Length: raw.length(),
			StartOffset: raw.start, EndOffset: raw.start + 5 + len(raw.body),
		}
		if len(raw.body) != r.Length {
			r.Incomplete = true
			d.Records = append(d.Records, r)
			break
		}
		if typ == applicationType || encryptedLegacy {
			d.EncryptedRecordLengths = append(d.EncryptedRecordLengths, r.Length)
		}
		body := raw.body
		switch {
		case encryptedLegacy:
			if legacy == nil {
				d.Records = append(d.Records, r)
				continue
			}
			r.Epoch, r.ExplicitNonceLength = "protected", legacy.explicitNonce
			var err error
			body, err = legacy.open(raw)
			if err != nil {
				r.Error = "TLS 1.2 record authentication failed"
				assembler = handshakes{}
				d.Records = append(d.Records, r)
				continue
			}
			r.InnerType = r.Type
			if typ == alertType || typ == handshakeType {
				r.Plaintext = body
			}
		case typ == changeCipherSpec && !tls13:
			encryptedLegacy = true
		case typ == applicationType && tls13:
			var plaintext []byte
			if hsKey != nil {
				if opened, err := hsKey.open(raw); err == nil {
					r.Epoch, plaintext = "handshake", opened
				}
			}
			if r.Epoch == "" && appKey != nil {
				if opened, err := appKey.open(raw); err == nil {
					r.Epoch, plaintext = "application", opened
					hsKey = nil
				}
			}
			if r.Epoch == "" {
				if len(assembler.pending) > 0 {
					d.Diagnostics = append(d.Diagnostics, "handshake interrupted by an opaque record")
					assembler = handshakes{}
				}
				r.Error = "TLS 1.3 traffic key unavailable"
				if appKey != nil || hsKey != nil {
					r.Error = "TLS 1.3 record authentication failed"
				}
				d.Records = append(d.Records, r)
				continue
			}
			end := len(plaintext) - 1
			for end >= 0 && plaintext[end] == 0 {
				end--
			}
			if end < 0 {
				r.Error = "TLSInnerPlaintext has no content type"
				d.Records = append(d.Records, r)
				continue
			}
			typ, body = plaintext[end], plaintext[:end]
			if typ != alertType && typ != handshakeType && typ != applicationType {
				r.Error = "invalid TLSInnerPlaintext content type"
				d.Records = append(d.Records, r)
				continue
			}
			r.InnerType, r.InnerPadding = recordName(typ), len(plaintext)-end-1
			if typ == alertType || typ == handshakeType {
				r.Plaintext = body
			}
		}
		switch typ {
		case alertType:
			for i := 0; i+1 < len(body); i += 2 {
				r.Alerts = append(r.Alerts, newAlert(body[i], body[i+1]))
			}
			if len(body) == 0 || len(body)%2 != 0 {
				r.Error = "invalid TLS alert length"
			}
		case handshakeType:
			if len(assembler.pending) > 0 && r.Epoch != lastHandshakeEpoch {
				d.Diagnostics = append(d.Diagnostics, "handshake interrupted by an epoch change")
				assembler = handshakes{}
			}
			lastHandshakeEpoch = r.Epoch
			assembler.add(body, raw.start+5+r.ExplicitNonceLength, i, func(messageType uint8, messageBody []byte, start, end int, indices []int) {
				message := describeHandshake(messageType, messageBody, tls13)
				message.StartOffset, message.EndOffset, message.RecordIndices = start, end, indices
				message.Epoch = r.Epoch
				if legacyECDHE && message.Type == "server_key_exchange" && r.Epoch == "" {
					message.KeyExchangeGroup = keyExchangeGroup(messageBody)
				}
				d.Handshakes = append(d.Handshakes, message)
				if r.Epoch == "handshake" && messageType == finished {
					hsKey = nil
				}
				if r.Epoch == "application" && messageType == keyUpdate && len(messageBody) == 1 && messageBody[0] <= 1 {
					next, err := appKey.update()
					if err != nil {
						r.Error = "traffic key update: " + err.Error()
					} else {
						appKey = next
					}
				}
			})
		case applicationType:
			if r.Epoch != "" && len(body) > 0 {
				start := len(d.ApplicationData)
				d.ApplicationData = append(d.ApplicationData, body...)
				d.ApplicationSpans = append(d.ApplicationSpans, ApplicationSpan{start, len(d.ApplicationData), i})
			}
		}
		d.Records = append(d.Records, r)
	}
	if len(assembler.pending) != 0 {
		d.Diagnostics = append(d.Diagnostics, fmt.Sprintf("incomplete handshake message: %d captured bytes", len(assembler.pending)))
	}
	if tls13 {
		d.TLS13 = summarizeRecordLayer(d.Records)
		for _, message := range d.Handshakes {
			if message.Type == "new_session_ticket" {
				d.TLS13.TicketCount++
			}
		}
	}
	if d.DecryptionStatus == DecryptionFull {
		d.checkDecryption()
	}
	return d
}

func describeHandshake(typ uint8, body []byte, tls13 bool) Handshake {
	message := Handshake{Type: handshakeName(typ), Length: len(body)}
	var err error
	switch typ {
	case clientHello, serverHello:
		message.Hello, err = parseHello(body, typ == clientHello)
	case encryptedExts:
		r := reader{b: body}
		extensions := r.vec16()
		if !r.done() {
			err = fmt.Errorf("invalid EncryptedExtensions vector")
			break
		}
		var h Hello
		err = parseExtensions(extensions, &h, false, nil)
		message.Extensions, message.ALPN, message.EarlyData = h.Extensions, h.ALPN, h.EarlyData
	case certificate, compressedCertificate:
		if tls13 {
			message.Certificate, err = describeCertificate(typ, body)
		}
	case newSessionTicket:
		if tls13 {
			message.TicketLifetimeSeconds, err = describeTicket(body)
		}
	case keyUpdate:
		if tls13 {
			if len(body) == 1 && body[0] <= 1 {
				value := body[0]
				message.KeyUpdateRequest = &value
			} else {
				err = fmt.Errorf("invalid KeyUpdate request")
			}
		}
	}
	if err != nil {
		message.Error = err.Error()
	}
	return message
}

var alertNames = map[uint8]string{
	0: "close_notify", 10: "unexpected_message", 20: "bad_record_mac", 21: "decryption_failed",
	22: "record_overflow", 30: "decompression_failure", 40: "handshake_failure",
	41: "no_certificate", 42: "bad_certificate", 43: "unsupported_certificate",
	44: "certificate_revoked", 45: "certificate_expired", 46: "certificate_unknown",
	47: "illegal_parameter", 48: "unknown_ca", 49: "access_denied", 50: "decode_error",
	51: "decrypt_error", 60: "export_restriction", 70: "protocol_version",
	71: "insufficient_security", 80: "internal_error", 86: "inappropriate_fallback",
	90: "user_canceled", 100: "no_renegotiation", 109: "missing_extension",
	110: "unsupported_extension", 111: "certificate_unobtainable", 112: "unrecognized_name",
	113: "bad_certificate_status_response", 114: "bad_certificate_hash_value",
	115: "unknown_psk_identity", 116: "certificate_required", 120: "no_application_protocol",
	121: "ech_required",
}

func newAlert(level, code uint8) Alert {
	levels := map[uint8]string{1: "warning", 2: "fatal"}
	return Alert{Level: level, LevelName: codeName(levels, level), Code: code, Description: codeName(alertNames, code)}
}

var recordNames = map[uint8]string{
	20: "change_cipher_spec", 21: "alert", 22: "handshake", 23: "application_data", 24: "heartbeat",
}

var handshakeNames = map[uint8]string{
	0: "hello_request", 1: "client_hello", 2: "server_hello", 4: "new_session_ticket",
	5: "end_of_early_data", 8: "encrypted_extensions", 11: "certificate",
	12: "server_key_exchange", 13: "certificate_request", 14: "server_hello_done",
	15: "certificate_verify", 16: "client_key_exchange", 20: "finished",
	21: "certificate_url", 22: "certificate_status", 23: "supplemental_data",
	24: "key_update", 25: "compressed_certificate", 254: "message_hash",
}

func recordName(typ uint8) string    { return codeName(recordNames, typ) }
func handshakeName(typ uint8) string { return codeName(handshakeNames, typ) }

func codeName(names map[uint8]string, code uint8) string {
	if name, ok := names[code]; ok {
		return name
	}
	return fmt.Sprintf("unknown_0x%02x", code)
}
