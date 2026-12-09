package tlsinspect

import (
	"slices"
	"testing"
)

func TestJA3SalesforceVector(t *testing.T) {
	h := &Hello{
		LegacyVersion:   0x0301,
		CipherSuites:    []uint16{0x1a1a, 47, 53, 5, 10, 49161, 49162, 49171, 49172, 50, 56, 19, 4},
		Extensions:      []Extension{{ID: 0}, {ID: 0x2a2a}, {ID: 10}, {ID: 11}},
		SupportedGroups: []uint16{23, 24, 25, 0xfafa}, ECPointFormats: []int{0},
	}
	want := JA3Fingerprint{
		String: "769,47-53-5-10-49161-49162-49171-49172-50-56-19-4,0-10-11,23-24-25,0",
		MD5:    "ada70206e40642a3e4461f35503241d5",
	}
	if got := fingerprintJA3(h); got != want {
		t.Fatalf("JA3 = %+v, want %+v", got, want)
	}
}

func TestJA4FoxIOVector(t *testing.T) {
	h := &Hello{
		LegacyVersion: 0x0303, SupportedVersions: []uint16{0x1a1a, 0x0303, 0x0304}, ALPN: []string{"h2", "http/1.1"},
		CipherSuites:     []uint16{0x1301, 0x1302, 0x1303, 0xc02b, 0xc02f, 0xc02c, 0xc030, 0xcca9, 0xcca8, 0xc013, 0xc014, 0x009c, 0x009d, 0x002f, 0x0035, 0xfafa},
		SignatureSchemes: []uint16{0x0403, 0x0804, 0x0401, 0x0503, 0x0805, 0x0501, 0x0806, 0x0601, 0x2a2a},
	}
	for _, id := range []uint16{0x001b, 0, 0x0033, 0x0010, 0x4469, 0x0017, 0x002d, 0x000d, 0x0005, 0x0023, 0x0012, 0x002b, 0xff01, 0x000b, 0x000a, 0x0015, 0xdada} {
		h.Extensions = append(h.Extensions, Extension{ID: id})
	}
	const want = "t13d1516h2_8daaf6152771_e5627efa2ab1"
	if got := fingerprintJA4(h); got != want {
		t.Fatalf("JA4 = %q, want %q", got, want)
	}
	slices.Reverse(h.CipherSuites)
	slices.Reverse(h.Extensions)
	if got := fingerprintJA4(h); got != want {
		t.Fatalf("JA4 changed after reversing ciphers/extensions: %q", got)
	}
	slices.Reverse(h.SignatureSchemes)
	if got := fingerprintJA4(h); got == want {
		t.Fatal("JA4 must preserve signature scheme order")
	}
	if got := fingerprintJA4(&Hello{LegacyVersion: 0x0303, ALPN: []string{"\xab\xcd"}}); got != "t12i0000ad_000000000000_000000000000" {
		t.Fatalf("JA4 with binary ALPN = %q", got)
	}
}

func TestJA4SServerHelloOrder(t *testing.T) {
	h := &Hello{
		LegacyVersion: 0x0303, SupportedVersions: []uint16{0x0304},
		CipherSuites: []uint16{0x1301}, Extensions: []Extension{{ID: 0x33}, {ID: 0x2b}},
	}
	const want = "t130200_1301_234ea6891581"
	if got := fingerprintJA4S(h); got != want {
		t.Fatalf("JA4S = %q, want %q", got, want)
	}
	slices.Reverse(h.Extensions)
	if got := fingerprintJA4S(h); got == want {
		t.Fatal("JA4S must preserve ServerHello extension order")
	}
}
