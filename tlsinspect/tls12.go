package tlsinspect

import (
	"crypto/hmac"
	"crypto/rand"
	"encoding/binary"
	"fmt"
)

const (
	VersionTLS12 = 0x0303
	masterSecret = "CLIENT_RANDOM"
)

type legacySuite struct {
	cipherSuite
	explicitNonce int
}

func tls12Suite(id uint16) legacySuite {
	switch id {
	case 0x009c, 0xc02b, 0xc02f: // RSA and ECDHE AES-128-GCM.
		return legacySuite{suites[0x1301], 8}
	case 0x009d, 0xc02c, 0xc030: // RSA and ECDHE AES-256-GCM.
		return legacySuite{suites[0x1302], 8}
	case 0xcca8, 0xcca9: // ECDHE ChaCha20-Poly1305.
		return legacySuite{suites[0x1303], 0}
	default:
		return legacySuite{}
	}
}

type legacyKey struct {
	trafficKey
	explicitNonce int
}

func tls12Keys(ch, sh *Hello, log KeyLog) (client, server *legacyKey) {
	if ch == nil || sh == nil {
		return nil, nil
	}
	suite := tls12Suite(sh.CipherSuites[0])
	secret := log[[32]byte(ch.Random)][masterSecret]
	if suite.hash == nil || len(secret) != 48 {
		return nil, nil
	}
	// RFC 5246, §6.3. AEAD suites have no separate MAC key.
	ivSize := 12 - suite.explicitNonce
	seed := append([]byte("key expansion"), sh.Random...)
	seed = append(seed, ch.Random...)
	mac := func(data ...[]byte) []byte {
		h := hmac.New(suite.hash, secret)
		for _, part := range data {
			h.Write(part)
		}
		return h.Sum(nil)
	}
	var block []byte
	for a := mac(seed); len(block) < 2*(suite.keySize+ivSize); a = mac(a) {
		block = append(block, mac(a, seed)...)
	}
	makeKey := func(side int) *legacyKey {
		aead, err := suite.newAEAD(block[side*suite.keySize : (side+1)*suite.keySize])
		if err != nil {
			return nil
		}
		k := &legacyKey{trafficKey: trafficKey{aead: aead}, explicitNonce: suite.explicitNonce}
		start := 2*suite.keySize + side*ivSize
		copy(k.iv[:], block[start:start+ivSize])
		return k
	}
	return makeKey(0), makeKey(1)
}

func (k *legacyKey) additionalData(header []byte, plaintextLen int) []byte {
	data := binary.BigEndian.AppendUint64(nil, k.seq)
	data = append(data, header[:3]...)
	return binary.BigEndian.AppendUint16(data, uint16(plaintextLen))
}

func (k *legacyKey) open(record rawRecord) ([]byte, error) {
	n := len(record.body) - k.explicitNonce - k.aead.Overhead()
	if n < 0 || n > 16384 {
		return nil, fmt.Errorf("invalid TLS 1.2 protected record length")
	}
	nonce := k.nonce()
	if k.explicitNonce != 0 {
		copy(nonce[4:], record.body[:k.explicitNonce])
	}
	body, err := k.aead.Open(nil, nonce, record.body[k.explicitNonce:], k.additionalData(record.header, n))
	// Each record on the wire consumes a sequence number.
	k.seq++
	return body, err
}

func (k *legacyKey) seal(typ uint8, body []byte) []byte {
	wire := binary.BigEndian.AppendUint16([]byte{typ, 3, 3}, uint16(len(body)+k.explicitNonce+k.aead.Overhead()))
	aad := k.additionalData(wire, len(body))
	nonce := k.nonce()
	if k.explicitNonce != 0 {
		wire = append(wire, nonce[4:]...)
	}
	k.seq++
	return k.aead.Seal(wire, nonce, body, aad)
}

// TLS12RenegotiationRecord uses the active client traffic keys and binds the
// next ClientHello to the first Finished as specified by RFC 5746.
func TLS12RenegotiationRecord(c2s, s2c []byte, log KeyLog) ([]byte, error) {
	client, _ := frameRecords(c2s)
	server, _ := frameRecords(s2c)
	ch, sh := findHello(client, true), findHello(server, false)
	if sh == nil || sh.LegacyVersion != VersionTLS12 || len(sh.SupportedVersions) > 0 && sh.SupportedVersions[0] != VersionTLS12 {
		return nil, fmt.Errorf("TLS 1.2 ServerHello unavailable")
	}
	key, _ := tls12Keys(ch, sh, log)
	if key == nil {
		return nil, fmt.Errorf("TLS 1.2 client traffic key unavailable")
	}

	var initialHello, verifyData []byte
	var handshake handshakes
	protected := false
	for i, r := range client {
		switch {
		case !protected && r.header[0] == changeCipherSpec:
			protected = true
			handshake = handshakes{}
		case !protected && r.header[0] == handshakeType:
			handshake.add(r.body, r.start+5, i, func(typ uint8, body []byte, _, _ int, _ []int) {
				if typ == clientHello && initialHello == nil {
					initialHello = body
				}
			})
		case protected:
			body, err := key.open(r)
			if err != nil {
				return nil, fmt.Errorf("read TLS 1.2 client flight: %w", err)
			}
			if r.header[0] == handshakeType {
				handshake.add(body, r.start+5+key.explicitNonce, i, func(typ uint8, body []byte, _, _ int, _ []int) {
					if typ == finished && verifyData == nil {
						verifyData = body
					}
				})
			}
		}
	}
	if len(initialHello) == 0 || len(verifyData) != 12 {
		return nil, fmt.Errorf("TLS 1.2 initial ClientHello or Finished unavailable")
	}
	body, err := renegotiationHello(initialHello, verifyData)
	if err != nil {
		return nil, err
	}
	message := append([]byte{clientHello, byte(len(body) >> 16), byte(len(body) >> 8), byte(len(body))}, body...)
	return key.seal(handshakeType, message), nil
}

func renegotiationHello(initial, verifyData []byte) ([]byte, error) {
	r := reader{b: initial}
	body := append([]byte(nil), r.take(34)...)
	r.vec8() // Start a new session.
	ciphers, compression := r.vec16(), r.vec8()
	var originalExtensions []byte
	if !r.bad && len(r.b) != 0 {
		originalExtensions = r.vec16()
	}
	if !r.done() {
		return nil, fmt.Errorf("invalid initial TLS 1.2 ClientHello")
	}
	rand.Read(body[2:])
	body = append(body, 0)
	var offered []byte
	for len(ciphers) >= 2 {
		suite := binary.BigEndian.Uint16(ciphers)
		ciphers = ciphers[2:]
		if suite != 0x00ff { // SCSV is only valid on the initial handshake.
			offered = binary.BigEndian.AppendUint16(offered, suite)
		}
	}
	body = append(binary.BigEndian.AppendUint16(body, uint16(len(offered))), offered...)
	body = append(body, byte(len(compression)))
	body = append(body, compression...)

	r = reader{b: originalExtensions}
	var extensions []byte
	for !r.bad && len(r.b) != 0 {
		id, data := r.num16(), r.vec16()
		if id != 0xff01 {
			extensions = appendExtension(extensions, id, data)
		}
	}
	if !r.done() {
		return nil, fmt.Errorf("invalid initial TLS 1.2 extensions")
	}
	extensions = appendExtension(extensions, 0xff01, append([]byte{byte(len(verifyData))}, verifyData...))
	return append(binary.BigEndian.AppendUint16(body, uint16(len(extensions))), extensions...), nil
}

func appendExtension(out []byte, id uint16, data []byte) []byte {
	out = binary.BigEndian.AppendUint16(out, id)
	out = binary.BigEndian.AppendUint16(out, uint16(len(data)))
	return append(out, data...)
}

func isLegacyECDHE(suite uint16) bool {
	switch suite {
	case 0xc009, 0xc00a, 0xc013, 0xc014, 0xc023, 0xc024, 0xc027, 0xc028,
		0xc02b, 0xc02c, 0xc02f, 0xc030, 0xcca8, 0xcca9:
		return true
	default:
		return false
	}
}

// ECDHE ServerKeyExchange starts with the curve type and named group.
func keyExchangeGroup(body []byte) *uint16 {
	if len(body) < 4 || body[0] != 3 || body[3] == 0 || int(body[3])+4 > len(body) {
		return nil
	}
	group := binary.BigEndian.Uint16(body[1:3])
	return &group
}
