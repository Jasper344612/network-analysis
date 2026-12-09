package tlsinspect

import (
	"bytes"
	"compress/zlib"
	"crypto/cipher"
	"crypto/hkdf"
	"encoding/binary"
	"fmt"
	"slices"
	"testing"
)

func testRecord(typ byte, body []byte) []byte {
	header := binary.BigEndian.AppendUint16([]byte{typ, 3, 3}, uint16(len(body)))
	return append(header, body...)
}

func testHandshake(typ byte, body []byte) []byte {
	return append([]byte{typ, byte(len(body) >> 16), byte(len(body) >> 8), byte(len(body))}, body...)
}

func testSeal(t *testing.T, suite cipherSuite, secret []byte, sequence uint64, inner []byte) []byte {
	t.Helper()
	expand := func(length int, label string) []byte {
		info := fmt.Sprintf("\x00%c%c%s\x00", length, len(label), label)
		b, err := hkdf.Expand(suite.hash, secret, info, length)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	key := expand(suite.keySize, "tls13 key")
	var aead cipher.AEAD
	aead, err := suite.newAEAD(key)
	if err != nil {
		t.Fatal(err)
	}
	iv := expand(12, "tls13 iv")
	for i := 0; i < 8; i++ {
		iv[11-i] ^= byte(sequence >> (8 * i))
	}
	header := binary.BigEndian.AppendUint16([]byte{23, 3, 3}, uint16(len(inner)+aead.Overhead()))
	return aead.Seal(header, iv, inner, header)
}

func TestTLS13DecryptEpochs(t *testing.T) {
	for _, id := range []uint16{0x1301, 0x1302, 0x1303} {
		t.Run(fmt.Sprintf("%04x", id), func(t *testing.T) {
			suite := suites[id]
			random := bytes.Repeat([]byte{0x42}, 32)
			ch := append([]byte{3, 3}, random...)
			ch = append(ch, 0, 0, 2, byte(id>>8), byte(id), 1, 0, 0, 7, 0, 43, 0, 3, 2, 3, 4)
			ch = testHandshake(clientHello, ch)

			sh := append([]byte{3, 3}, make([]byte, 32)...)
			sh = append(sh, 0, byte(id>>8), byte(id), 0, 0, 6, 0, 43, 0, 2, 3, 4)
			sh = testRecord(handshakeType, testHandshake(serverHello, sh))

			hs := bytes.Repeat([]byte{0x10}, suite.hash().Size())
			app := bytes.Repeat([]byte{0x20}, suite.hash().Size())
			log, err := ParseKeyLog(bytes.NewBufferString(fmt.Sprintf(
				"# sample\nSERVER_HANDSHAKE_TRAFFIC_SECRET %x %x\nSERVER_TRAFFIC_SECRET_0 %x %x\n", random, hs, random, app)))
			if err != nil {
				t.Fatal(err)
			}

			ee := testHandshake(encryptedExts, []byte{0, 9, 0, 16, 0, 5, 0, 3, 2, 'h', '2'})
			fin := testHandshake(finished, make([]byte, suite.hash().Size()))
			post := append(sh, testSeal(t, suite, hs, 0, append(ee[:3:3], handshakeType))...)
			post = append(post, testSeal(t, suite, hs, 1, append(append(ee[3:], fin...), handshakeType, 0, 0))...)
			post = append(post, testSeal(t, suite, app, 0, []byte{'h', 'i', applicationType, 0})...)
			post = append(post, testSeal(t, suite, app, 1, []byte{1, 0, alertType})...)
			c2s := append(testRecord(handshakeType, ch[:3]), testRecord(handshakeType, ch[3:])...)
			profile := Inspect(c2s, post, log)
			direction := profile.ServerToClient
			if profile.NegotiatedVersion != VersionTLS13 || profile.NegotiatedALPN != "h2" ||
				!bytes.Equal(direction.ApplicationData, []byte("hi")) {
				t.Fatalf("unexpected decrypted profile: %+v", profile)
			}
			if len(direction.Records) != 5 || len(direction.Handshakes) != 3 ||
				direction.Records[2].InnerPadding != 2 || direction.Records[3].Epoch != "application" {
				t.Fatalf("incorrect record or handshake framing: %+v", direction)
			}
			if profile.DecryptionStatus != DecryptionFull || profile.JA3 == nil || profile.JA4 == "" || profile.JA4S == "" {
				t.Fatalf("missing decryption status or fingerprints: %+v", profile)
			}
			eeMessage := direction.Handshakes[1]
			if !slices.Equal(eeMessage.RecordIndices, []int{1, 2}) ||
				eeMessage.StartOffset != direction.Records[1].StartOffset+5 ||
				eeMessage.EndOffset != direction.Records[2].StartOffset+5+len(ee)-3 ||
				direction.Handshakes[2].StartOffset != eeMessage.EndOffset ||
				len(eeMessage.Extensions) != 1 || eeMessage.Extensions[0].ID != 16 {
				t.Fatalf("incorrect encrypted handshake offsets: %+v", eeMessage)
			}
			if span := direction.ApplicationSpans[0]; span != (ApplicationSpan{0, 2, 3}) {
				t.Fatalf("invalid application span: %+v", span)
			}
			opaque := Inspect(c2s, post, nil)
			if opaque.DecryptionStatus != DecryptionNoKeyLog || len(opaque.ServerToClient.Handshakes) != 1 ||
				opaque.ServerToClient.TLS13.InnerPadding != nil || opaque.NegotiatedALPN != "" {
				t.Fatalf("unavailable plaintext treated as observed: %+v", opaque)
			}
			last := direction.Records[4]
			if len(last.Alerts) != 1 || last.Alerts[0].Description != "close_notify" || !bytes.Equal(last.Plaintext, []byte{1, 0}) {
				t.Fatalf("incorrect alert: %+v", last)
			}

			broken := Inspect(c2s, post[:len(post)-1], log).ServerToClient
			if !broken.Records[4].Incomplete || broken.Records[4].EndOffset != len(post)-1 ||
				broken.DecryptionStatus != DecryptionPartial || len(broken.Diagnostics) == 0 {
				t.Fatalf("truncation not reported: %+v", broken)
			}
		})
	}
}

func TestTLS13HandshakeDetailsAndKeyUpdate(t *testing.T) {
	suite := suites[0x1301]
	hs := bytes.Repeat([]byte{0x10}, suite.hash().Size())
	app := bytes.Repeat([]byte{0x20}, suite.hash().Size())
	next, err := expandLabel(suite.hash, app, "traffic upd", suite.hash().Size())
	if err != nil {
		t.Fatal(err)
	}

	chain := []byte{0, 0, 0, 12, 0, 0, 1, 'a', 0, 0, 0, 0, 1, 'b', 0, 0}
	var compressed bytes.Buffer
	z := zlib.NewWriter(&compressed)
	if _, err := z.Write(chain); err != nil {
		t.Fatal(err)
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	body := []byte{0, 1, 0, 0, byte(len(chain)), 0, 0, byte(compressed.Len())}
	body = append(body, compressed.Bytes()...)
	flight := testHandshake(compressedCertificate, body)
	flight = append(flight, testHandshake(finished, make([]byte, suite.hash().Size()))...)
	ticket := testHandshake(newSessionTicket, []byte{0, 0, 0, 30, 0, 0, 0, 0, 0, 0, 1, 't', 0, 0})
	update := testHandshake(keyUpdate, []byte{1})

	raw := testRecord(changeCipherSpec, []byte{1})
	raw[2] = 1
	for _, record := range [][]byte{
		testSeal(t, suite, hs, 0, append(flight, handshakeType, 0, 0, 0)),
		testSeal(t, suite, app, 0, append(ticket, handshakeType)),
		testSeal(t, suite, app, 1, append(update, handshakeType)),
		testSeal(t, suite, next, 0, []byte{'x', applicationType}),
	} {
		raw = append(raw, record...)
	}
	records, diagnostic := frameRecords(raw)
	d := inspectDirection(records, diagnostic, true, DecryptionFull, suite, hs, app, nil, false)
	if d.DecryptionStatus != DecryptionFull || string(d.ApplicationData) != "x" || len(d.Handshakes) != 4 {
		t.Fatalf("unexpected decrypted flight: %+v", d)
	}
	cert, finishedMessage, nst, ku := d.Handshakes[0], d.Handshakes[1], d.Handshakes[2], d.Handshakes[3]
	if cert.Error != "" || cert.Certificate == nil || cert.Certificate.ChainLength == nil ||
		*cert.Certificate.ChainLength != 2 || cert.Certificate.Compression != "zlib" ||
		finishedMessage.StartOffset != cert.EndOffset || nst.TicketLifetimeSeconds == nil ||
		*nst.TicketLifetimeSeconds != 30 || nst.Epoch != "application" || ku.KeyUpdateRequest == nil || *ku.KeyUpdateRequest != 1 {
		t.Fatalf("incorrect handshake details: %+v", d.Handshakes)
	}
	layer := d.TLS13
	if layer.TicketCount != 1 || !slices.Equal(layer.CCSRecordIndices, []int{0}) ||
		layer.OuterVersions[0x0301] != 1 || layer.OuterVersions[0x0303] != 4 ||
		layer.MaxEncryptedRecordLength != records[1].length() ||
		*layer.InnerPadding != (PaddingStats{Count: 4, Min: 0, Max: 3, Total: 3, Mean: .75}) {
		t.Fatalf("incorrect record layer: %+v", layer)
	}
	if c, err := describeCertificate(certificate, chain); err != nil || c.ChainLength == nil || *c.ChainLength != 2 {
		t.Fatalf("plaintext certificate chain = %+v, %v", c, err)
	}
}

func TestTLS12Visibility(t *testing.T) {
	body := append([]byte{3, 3}, make([]byte, 32)...)
	body = append(body, 0, 0xc0, 0x2f, 0)
	wire := testRecord(handshakeType, testHandshake(serverHello, body))
	wire = append(wire, testRecord(changeCipherSpec, []byte{1})...)
	wire = append(wire, testRecord(alertType, []byte{1, 0})...)
	p := Inspect(nil, wire, nil)
	if p.DecryptionStatus != DecryptionTLS12Unsupported || len(p.ServerToClient.Records[2].Alerts) != 0 {
		t.Fatalf("TLS 1.2 encrypted Alert was treated as plaintext: %+v", p)
	}
}
