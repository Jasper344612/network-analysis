package h2inspect

import (
	"bytes"
	"slices"
	"testing"

	"golang.org/x/net/http2"
	"golang.org/x/net/http2/hpack"
)

func TestRequestHeaderOrderAndGREASESettings(t *testing.T) {
	var wire, block bytes.Buffer
	wire.WriteString(http2.ClientPreface)
	f := http2.NewFramer(&wire, nil)
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	check(f.WriteSettings(
		http2.Setting{ID: http2.SettingEnablePush, Val: 0},
		http2.Setting{ID: 0x4aba, Val: 0xbadf00d},
		http2.Setting{ID: 0x0064, Val: 1},
	))
	enc := hpack.NewEncoder(&block)
	for _, name := range []string{":method", ":scheme", ":authority", ":path", "x-z", "accept", "x-z"} {
		check(enc.WriteField(hpack.HeaderField{Name: name, Value: "x"}))
	}
	check(f.WriteHeaders(http2.HeadersFrameParam{StreamID: 1, BlockFragment: block.Bytes()[:1]}))
	check(f.WriteContinuation(1, true, block.Bytes()[1:]))
	p := Inspect(wire.Bytes(), nil)
	settings, request := p.ClientToServer.Frames[0], p.ClientToServer.Frames[1]
	if !settings.HasGREASESetting || len(settings.Settings) != 2 || len(settings.GREASESettings) != 1 ||
		settings.GREASESettings[0].Slot != 1 || settings.GREASESettings[0].ID != 0x4aba ||
		settings.GREASESettings[0].Value != 0xbadf00d || settings.Settings[1].ID != 0x0064 {
		t.Fatalf("incorrect separation: %+v", settings)
	}
	if legacy := NormalizeAkamai("2:0;19130:1;100:1|00|0|m,s,a,p"); legacy != p.AkamaiFingerprint {
		t.Fatalf("legacy Akamai fingerprint normalized to %q, want %q", legacy, p.AkamaiFingerprint)
	}
	if p.AkamaiFingerprint != "2:0;100:1|00|0|m,s,a,p" ||
		request.RegularHeaderOrder == nil || !slices.Equal(*request.RegularHeaderOrder, []string{"x-z", "accept", "x-z"}) {
		t.Fatalf("incorrect header order or fingerprint: %+v", p)
	}
}

func TestWindowRefillEvents(t *testing.T) {
	at := func(ns int64) *int64 { return &ns }
	var c2s, s2c bytes.Buffer
	c2s.WriteString(http2.ClientPreface)
	c, s := http2.NewFramer(&c2s, nil), http2.NewFramer(&s2c, nil)
	for _, err := range []error{
		c.WriteSettings(http2.Setting{ID: http2.SettingInitialWindowSize, Val: 40000}),
		c.WriteWindowUpdate(0, 34465), // Advertise a 100000-byte receive window.
		s.WriteSettings(),
		s.WriteData(1, false, bytes.Repeat([]byte{'x'}, 19998)),
		s.WriteDataPadded(1, false, []byte{1}, []byte{0}), // 3 flow-controlled bytes.
		c.WriteWindowUpdate(1, 20001),
		s.WriteData(3, false, bytes.Repeat([]byte{'x'}, 29999)),
		c.WriteWindowUpdate(0, 50000),
		c.WriteWindowUpdate(0, 1), // No DATA since the previous update.
	} {
		if err != nil {
			t.Fatal(err)
		}
	}
	p := Inspect(c2s.Bytes(), s2c.Bytes())
	if len(p.WindowRefillEvents) != 0 {
		t.Fatal("untimed directions cannot establish refill order")
	}
	for i, ns := range []int64{0, 1, 5, 7, 8} {
		p.ClientToServer.Frames[i].CompleteNS = at(ns)
	}
	for i, ns := range []int64{2, 3, 4, 6} {
		p.ServerToClient.Frames[i].CompleteNS = at(ns)
	}
	p.SummarizeWindowRefills()
	want := []WindowRefillEvent{
		{Direction: "c2s", FrameIndex: 2, StreamID: 1, DataBytes: 20001, WindowIncrement: 20001, AdvertisedWindow: 40000, Fraction: 20001.0 / 40000},
		{Direction: "c2s", FrameIndex: 3, DataBytes: 50000, WindowIncrement: 50000, AdvertisedWindow: 100000, Fraction: .5},
		{Direction: "c2s", FrameIndex: 4, WindowIncrement: 1, AdvertisedWindow: 100000},
	}
	if !slices.Equal(p.WindowRefillEvents, want) {
		t.Fatalf("refills = %+v, want %+v", p.WindowRefillEvents, want)
	}
	// Repeating the summary over the same frames must be idempotent.
	p.SummarizeWindowRefills()
	if !slices.Equal(p.WindowRefillEvents, want) {
		t.Fatalf("refills changed on recomputation: %+v", p.WindowRefillEvents)
	}
}
