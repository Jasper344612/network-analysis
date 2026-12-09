package tlsinspect

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"slices"
	"testing"
)

func deepExtension(id uint16, body []byte) []byte {
	return append(binary.BigEndian.AppendUint16(binary.BigEndian.AppendUint16(nil, id), uint16(len(body))), body...)
}

func deepHello(client bool, random []byte, exts ...[]byte) []byte {
	b := append([]byte{3, 3}, random...)
	b = append(b, 0)
	if client {
		b = append(b, 0, 2, 0x13, 1, 1, 0)
	} else {
		b = append(b, 0x13, 1, 0)
	}
	data := bytes.Join(exts, nil)
	return append(binary.BigEndian.AppendUint16(b, uint16(len(data))), data...)
}

func TestPSKOfferSelectionAndEarlyData(t *testing.T) {
	var identities, binders []byte
	for i, n := range []int{11, 200} {
		identities = binary.BigEndian.AppendUint16(identities, uint16(n))
		identities = append(identities, make([]byte, n+4)...)
		binders = append(binders, byte(32+16*i))
		binders = append(binders, make([]byte, 32+16*i)...)
	}
	psk := append(binary.BigEndian.AppendUint16(nil, uint16(len(identities))), identities...)
	psk = append(binary.BigEndian.AppendUint16(psk, uint16(len(binders))), binders...)
	version := deepExtension(43, []byte{2, 3, 4})
	random := make([]byte, 32)
	body := deepHello(true, random, version, deepExtension(42, nil), deepExtension(41, psk))
	client := testRecord(handshakeType, testHandshake(clientHello, body))
	server := testRecord(handshakeType, testHandshake(serverHello, deepHello(false, random,
		deepExtension(43, []byte{3, 4}), deepExtension(41, []byte{0, 0}))))
	p := Inspect(client, server, nil)
	ch, sh := p.ClientToServer.Handshakes[0].Hello, p.ServerToClient.Handshakes[0].Hello
	if !ch.EarlyData || ch.PSK == nil || !ch.PSK.IsLastExtension || ch.PSK.IdentityCount != 2 || ch.PSK.BinderCount != 2 ||
		!slices.Equal(ch.PSK.IdentityLengths, []int{11, 200}) || !slices.Equal(ch.PSK.BinderLengths, []int{32, 48}) {
		t.Fatalf("PSK offer was not parsed: %+v (%+v)", ch, ch.PSK)
	}
	if !p.Resumed || !sh.Resumed || p.SelectedIdentity == nil || *p.SelectedIdentity != 0 || sh.PSK.SelectedIdentity == nil {
		t.Fatalf("PSK selected identity zero was lost: %+v", p)
	}
	badOrder, err := ParseClientHello(deepHello(true, random, deepExtension(41, psk), version), nil)
	if err != nil || badOrder.PSK.IsLastExtension {
		t.Fatalf("PSK order not visible: %+v %v", badOrder, err)
	}
	for _, b := range [][]byte{psk[:len(psk)-1], psk[:len(identities)+2], {0, 0, 0, 0}} {
		if _, err := ParseClientHello(deepHello(true, random, version, deepExtension(41, b)), nil); err == nil {
			t.Fatalf("accepted invalid PSK: %x", b)
		}
	}
	ee := describeHandshake(encryptedExts, []byte{0, 4, 0, 42, 0, 0}, true)
	if !ee.EarlyData || ee.Error != "" {
		t.Fatalf("0-RTT acceptance unavailable: %+v", ee)
	}
}

func TestHelloRetryRequestAndSecondHello(t *testing.T) {
	retryRandom, err := hex.DecodeString("cf21ad74e59a6111be1d8c021e65b891c2a211167abb8c5e079e09e2c8a8339c")
	if err != nil {
		t.Fatal(err)
	}
	random := make([]byte, 32)
	makeCH := func(group byte, extra []byte) []byte {
		return testHandshake(clientHello, deepHello(true, random, deepExtension(43, []byte{2, 3, 4}),
			deepExtension(51, []byte{0, 5, 0, group, 0, 1, 2}), extra))
	}
	cookie := deepExtension(44, []byte{0, 2, 0x12, 0x34})
	ch := append(testRecord(handshakeType, makeCH(29, deepExtension(42, nil))), testRecord(changeCipherSpec, []byte{1})...)
	second := makeCH(23, cookie)
	ch = append(ch, testRecord(handshakeType, second[:7])...)
	ch = append(ch, testRecord(handshakeType, second[7:])...)
	hrr := testRecord(handshakeType, testHandshake(serverHello, deepHello(false, retryRandom,
		deepExtension(43, []byte{3, 4}), deepExtension(51, []byte{0, 23}), cookie)))
	final := testRecord(handshakeType, testHandshake(serverHello, deepHello(false, random, deepExtension(43, []byte{3, 4}))))
	p := Inspect(ch, append(hrr, final...), nil)
	if p.HelloRetry == nil || p.HelloRetry.SelectedGroup == nil || *p.HelloRetry.SelectedGroup != 23 ||
		!p.HelloRetry.Cookie || p.JA4S == "" || len(p.ClientToServer.Handshakes[1].RecordIndices) != 2 {
		t.Fatalf("HRR not recognized: %+v", p)
	}
	d := p.HelloRetry.ClientHelloChanges
	if d == nil || !d.CookieAdded || !d.EarlyDataRemoved || !d.ExtensionOrderChanged ||
		!slices.Equal(d.BeforeKeyShares, []uint16{29}) || !slices.Equal(d.AfterKeyShares, []uint16{23}) ||
		!slices.Equal(d.AddedExtensions, []uint16{44}) || !slices.Equal(d.RemovedExtensions, []uint16{42}) {
		t.Fatalf("second ClientHello changes: %+v", d)
	}
	retryRandom[31] ^= 1
	sh, err := ParseServerHello(deepHello(false, retryRandom, deepExtension(43, []byte{3, 4})))
	if err != nil || sh.HelloRetryRequest {
		t.Fatalf("wrong HRR random recognized: %+v %v", sh, err)
	}
}
