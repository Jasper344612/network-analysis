package h3inspect

import (
	"bytes"
	"crypto/aes"
	"encoding/binary"
	"encoding/hex"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/Jasper344612/network-analysis/ext"
	"github.com/Jasper344612/network-analysis/wiretap"
)

func fixture(t *testing.T, name string) []byte {
	t.Helper()
	raw, err := os.ReadFile("testdata/" + name + ".hex")
	if err != nil {
		t.Fatal(err)
	}
	return unhex(t, string(raw))
}

func unhex(t *testing.T, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(strings.Join(strings.Fields(s), ""))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestRFCInitialPackets(t *testing.T) {
	for _, tt := range []struct {
		name    string
		version uint32
	}{{"rfc9001", Version1}, {"rfc9369", Version2}} {
		t.Run(tt.name, func(t *testing.T) {
			c := fixture(t, tt.name+"-client")
			s := fixture(t, tt.name+"-server")
			trace := wiretap.Trace{Events: []wiretap.Event{
				{Direction: wiretap.ClientToServer, Kind: "data", TimeNS: 50, Data: c},
				{Direction: wiretap.ServerToClient, Kind: "data", TimeNS: 100, Data: s},
			}}
			result, err := (Inspector{}).Inspect(t.Context(), ext.ProtocolTrace{Network: "udp", Trace: trace})
			if err != nil {
				t.Fatal(err)
			}
			q := result.(Profile).QUIC
			if len(q.Datagrams) != 2 || len(q.ClientHellos) != 1 || len(q.ServerHellos) != 1 ||
				!slices.Equal(q.Versions, []uint32{tt.version}) || q.DatagramIATNS.Min != 50 || len(q.Diagnostics) != 0 {
				t.Fatalf("QUIC profile: %+v", q)
			}
			initial := q.Datagrams[0].Packets[0]
			if initial.Error != "" || initial.Type != "initial" || initial.Length != 1200 ||
				initial.PacketNumber == nil || *initial.PacketNumber != 2 || initial.PacketNumberLength != 4 ||
				initial.DCIDLength != 8 || initial.SCIDLength != 0 || initial.TokenLength == nil || *initial.TokenLength != 0 ||
				initial.TrailingPadding == nil || *initial.TrailingPadding != 917 || initial.PaddingBytes != 917 {
				t.Fatalf("client Initial header: %+v", initial)
			}
			server := q.Datagrams[1].Packets[0]
			if server.PacketNumber == nil || *server.PacketNumber != 1 || server.TrailingPadding == nil ||
				*server.TrailingPadding != 0 || q.ServerHellos[0].Hello.SupportedVersions[0] != 0x304 {
				t.Fatalf("server Initial: %+v, %+v", server, q.ServerHellos[0])
			}
			ch := q.ClientHellos[0]
			if ch.Error != "" || ch.Length != 237 || ch.TimeNS != 50 || !strings.HasPrefix(ch.JA4, "q13") ||
				!slices.Equal(ch.Hello.SNI, []string{"example.com"}) {
				t.Fatalf("QUIC ClientHello: %+v", ch)
			}
			ids := make([]uint64, 0, len(ch.TransportParameters))
			for _, param := range ch.TransportParameters {
				ids = append(ids, param.ID)
			}
			if !slices.Equal(ids, []uint64{4, 5, 7, 8, 1, 9, 15, 6}) ||
				*ch.TransportParameters[4].Integer != 30000 || !bytes.Equal(ch.TransportParameters[6].Value, c[6:14]) {
				t.Fatalf("transport parameters: %+v", ch.TransportParameters)
			}
			c[len(c)-1] ^= 1
			corrupt, err := Inspect(t.Context(), trace, nil)
			if err != nil || corrupt.QUIC.Datagrams[0].Packets[0].Error == "" || len(corrupt.QUIC.ClientHellos) != 0 {
				t.Fatalf("unauthenticated Initial accepted: %+v (%v)", corrupt, err)
			}
		})
	}
}

func TestInitialCIDChangeAndCompatibleVersion(t *testing.T) {
	c1 := fixture(t, "rfc9001-client")
	s1 := fixture(t, "rfc9001-server")
	s2 := fixture(t, "rfc9369-server")
	// Client continues sending Initial ACKs to the server's connection ID
	// without changing the DCID used for packet protection.
	last := sealInitialWithDCID(t, c1[6:14], s1[7:15], nil, nil, 3, 0, nil)
	for _, server := range [][]byte{s1, s2} {
		events := []wiretap.Event{
			{Direction: wiretap.ClientToServer, Kind: "data", Data: c1},
			{Direction: wiretap.ServerToClient, Kind: "data", Data: server},
		}
		if bytes.Equal(server, s1) {
			events = append(events, wiretap.Event{Direction: wiretap.ClientToServer, Kind: "data", Data: last})
		}
		p, err := Inspect(t.Context(), wiretap.Trace{Events: events}, nil)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range p.QUIC.Datagrams {
			if packet := d.Packets[0]; packet.Error != "" || packet.PacketNumber == nil {
				t.Errorf("Initial after CID or version change: %+v", packet)
			}
		}
	}
}

func TestQUICFragmentationCoalescingAndGREASE(t *testing.T) {
	dcid, scid := []byte("initial!"), []byte("client!!")
	versionInfo := unhex(t, "000000017a8a9aaa")
	parameters := parameter(0x1b, []byte{1, 2})
	parameters = append(parameters, parameter(1, testVarint(5000))...)
	parameters = append(parameters, parameter(0x11, versionInfo)...)
	parameters = append(parameters, parameter(62, nil)...)
	extension := binary.BigEndian.AppendUint16(nil, 57)
	extension = binary.BigEndian.AppendUint16(extension, uint16(len(parameters)))
	extension = append(extension, parameters...)
	ch := append([]byte{3, 3}, make([]byte, 32)...)
	ch = append(ch, 0, 0, 2, 0x13, 1, 1, 0)
	ch = binary.BigEndian.AppendUint16(ch, uint16(len(extension)))
	ch = append(ch, extension...)
	ch = append([]byte{1, 0, 0, byte(len(ch))}, ch...)
	a := sealInitial(t, dcid, scid, nil, 255, 0, ch[:20])
	b := sealInitial(t, dcid, scid, nil, 256, 20, ch[20:])
	handshake := unhex(t, "e0000000010000029988")
	vn := unhex(t, "80000000000000000000017a8a9aaa")
	grease := unhex(t, "ca1a2a3a4a000000")
	trace := wiretap.Trace{Events: []wiretap.Event{
		{Direction: wiretap.ClientToServer, Kind: "data", TimeNS: 10, Data: append(b, handshake...)},
		{Direction: wiretap.ServerToClient, Kind: "data", TimeNS: 20, Data: vn},
		{Direction: wiretap.ClientToServer, Kind: "data", TimeNS: 30, Data: a},
		{Direction: wiretap.ClientToServer, Kind: "data", TimeNS: 40, Data: grease},
	}}
	// Capture starts at PN 256, so encode that packet with two bytes; the
	// later PN 255 is then reconstructed relative to the largest seen PN.
	result, err := Inspect(t.Context(), trace, nil)
	if err != nil {
		t.Fatal(err)
	}
	q := result.QUIC
	if len(q.ClientHellos) != 1 || len(q.Diagnostics) != 0 {
		t.Fatalf("fragmented CRYPTO: %+v", q)
	}
	if q.Datagrams[0].Packets[1].Type != "handshake" ||
		!slices.Equal(q.Datagrams[1].Packets[0].AdvertisedVersions, []uint32{1, 0x7a8a9aaa}) ||
		!q.Datagrams[3].Packets[0].GreaseVersion ||
		*q.Datagrams[0].Packets[0].PacketNumber != 256 || *q.Datagrams[2].Packets[0].PacketNumber != 255 {
		t.Fatalf("datagram boundaries or version handling: %+v", q.Datagrams)
	}
	h := q.ClientHellos[0]
	p := h.TransportParameters
	if h.TimeNS != 30 || len(p) != 4 || !p[0].GREASE || !bytes.Equal(p[0].Value, []byte{1, 2}) ||
		*p[1].Integer != 5000 || !slices.Equal(p[2].GREASEVersions, []uint32{0x7a8a9aaa}) || p[3].GREASE {
		t.Fatalf("parameter values or order lost: %+v", h)
	}
	if _, err := ParseTransportParameters([]byte{1, 2, 3}); err == nil {
		t.Fatal("accepted truncated transport parameter")
	}
}

func TestQUICRetryAndMalformedInitial(t *testing.T) {
	dcid, scid := []byte("initial!"), []byte("client!!")
	retry := append(unhex(t, "f00000000100"), byte(len(dcid)))
	retry = append(retry, dcid...)
	retry = append(retry, []byte("ticket")...)
	retry = append(retry, make([]byte, 16)...)
	p := sealInitial(t, dcid, scid, []byte("ticket"), 2, 0, nil)
	for _, input := range [][]byte{p[:4], p[:15], p[:len(p)-1], {0xc0, 0, 0, 0, 1, 0, 0, 0, 1, 0}} {
		q, err := Inspect(t.Context(), wiretap.Trace{Events: []wiretap.Event{{Direction: wiretap.ClientToServer, Kind: "data", Data: input}}}, nil)
		if err != nil || q.QUIC.Datagrams[0].Packets[0].Error == "" {
			t.Fatalf("invalid packet accepted: %+v %v", q, err)
		}
	}
	q, err := Inspect(t.Context(), wiretap.Trace{Events: []wiretap.Event{
		{Direction: wiretap.ServerToClient, Kind: "data", Data: retry},
		{Direction: wiretap.ClientToServer, Kind: "data", Data: p},
	}}, nil)
	if err != nil || q.QUIC.Datagrams[0].Packets[0].Type != "retry" || *q.QUIC.Datagrams[0].Packets[0].TokenLength != 6 ||
		*q.QUIC.Datagrams[1].Packets[0].TokenLength != 6 || q.QUIC.Datagrams[1].Packets[0].Error != "" {
		t.Fatalf("retry token: %+v %v", q, err)
	}
	if packetNumber(0, 1, 256) != 256 || packetNumber(255, 1, 257) != 255 {
		t.Fatal("packet number wraparound was not reconstructed")
	}
}

func TestHTTP3Frames(t *testing.T) {
	p := InspectHTTP3([]ext.ApplicationStream{
		{Direction: wiretap.ClientToServer, ID: 2, Data: unhex(t, "000406011003081b030701040d0105")},
		{Direction: wiretap.ClientToServer, ID: 0, Data: unhex(t, "0104000080c00002abcd")},
		{Direction: wiretap.ServerToClient, ID: 3, Data: unhex(t, "02224161016200")},
		{Direction: wiretap.ClientToServer, ID: 6, Data: unhex(t, "03814403")},
		{Direction: wiretap.ServerToClient, ID: 7, Data: unhex(t, "01010103ff02")},
	})
	settings := p.Streams[0].Frames
	if len(settings) != 3 || settings[0].Type != "SETTINGS" ||
		!slices.Equal(settings[0].Settings, []Setting{{1, 16, false}, {3, 8, false}, {27, 3, true}}) ||
		settings[1].Type != "GOAWAY" || *settings[1].Value != 4 || settings[2].Type != "MAX_PUSH_ID" || *settings[2].Value != 5 {
		t.Fatalf("HTTP/3 control frames: %+v", settings)
	}
	data := p.Streams[1].Frames
	if data[0].QPACK == nil || data[0].QPACK.FieldLineBytes != 2 || data[1].Type != "DATA" || data[1].Length != 2 {
		t.Fatalf("HTTP/3 request frames: %+v", data)
	}
	if p.Streams[2].QPACKBytes != 6 || len(p.Streams[2].Instructions) != 3 ||
		p.Streams[2].Instructions[1].Type != "insert_with_literal_name" ||
		p.Streams[3].Instructions[0] != (QPACKInstruction{"section_acknowledgment", 1}) ||
		p.Streams[3].Instructions[1] != (QPACKInstruction{"stream_cancellation", 4}) ||
		*p.Streams[4].PushID != 1 || p.Streams[4].Frames[0].Error == "" {
		t.Fatalf("QPACK or malformed push stream: %+v", p.Streams)
	}
}

func parameter(id uint64, data []byte) []byte {
	return append(append(testVarint(id), testVarint(uint64(len(data)))...), data...)
}

func testVarint(n uint64) []byte {
	switch {
	case n < 64:
		return []byte{byte(n)}
	case n < 1<<14:
		return binary.BigEndian.AppendUint16(nil, uint16(n)|0x4000)
	default:
		return binary.BigEndian.AppendUint32(nil, uint32(n)|0x80000000)
	}
}

func sealInitial(t *testing.T, dcid, scid, token []byte, pn uint64, offset int, crypto []byte) []byte {
	t.Helper()
	return sealInitialWithDCID(t, dcid, dcid, scid, token, pn, offset, crypto)
}

func sealInitialWithDCID(t *testing.T, keyDCID, dcid, scid, token []byte, pn uint64, offset int, crypto []byte) []byte {
	t.Helper()
	keys, err := deriveInitial(Version1, keyDCID, true)
	if err != nil {
		t.Fatal(err)
	}
	plain := []byte{1}
	if len(crypto) != 0 {
		plain = append(plain, 6)
		plain = append(plain, testVarint(uint64(offset))...)
		plain = append(plain, testVarint(uint64(len(crypto)))...)
		plain = append(plain, crypto...)
	}
	plain = append(plain, 0, 0, 0)
	header := append([]byte{0xc1, 0, 0, 0, 1, byte(len(dcid))}, dcid...)
	header = append(header, byte(len(scid)))
	header = append(header, scid...)
	header = append(header, testVarint(uint64(len(token)))...)
	header = append(header, token...)
	header = append(header, testVarint(uint64(len(plain)+keys.aead.Overhead()+2))...)
	pnOffset := len(header)
	header = binary.BigEndian.AppendUint16(header, uint16(pn))
	nonce := keys.iv
	binary.BigEndian.PutUint64(nonce[4:], binary.BigEndian.Uint64(nonce[4:])^pn)
	protected := keys.aead.Seal(append([]byte(nil), header...), nonce[:], plain, header)
	var mask [aes.BlockSize]byte
	keys.hp.Encrypt(mask[:], protected[pnOffset+4:pnOffset+4+aes.BlockSize])
	protected[0] ^= mask[0] & 0x0f
	protected[pnOffset] ^= mask[1]
	protected[pnOffset+1] ^= mask[2]
	return protected
}
