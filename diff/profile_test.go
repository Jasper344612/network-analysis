package diff

import (
	"bytes"
	"testing"

	"github.com/Jasper344612/network-analysis/h2inspect"
	"github.com/Jasper344612/network-analysis/timing"
	"github.com/Jasper344612/network-analysis/tlsinspect"
	"github.com/Jasper344612/network-analysis/wiretap"

	"golang.org/x/net/http2"
)

func TestFrameTimesThroughTLSPlaintext(t *testing.T) {
	var clear bytes.Buffer
	clear.WriteString(http2.ClientPreface)
	f := http2.NewFramer(&clear, nil)
	if err := f.WriteSettings(); err != nil {
		t.Fatal(err)
	}
	if err := f.WritePing(false, [8]byte{42}); err != nil {
		t.Fatal(err)
	}
	// SETTINGS starts in Record 0 and completes in Record 1. TLS overhead
	// arrives in a separate TCP read after the corresponding content bytes.
	data := clear.Bytes()
	tls := tlsinspect.Direction{
		ApplicationData: data,
		ApplicationSpans: []tlsinspect.ApplicationSpan{
			{StartOffset: 0, EndOffset: 28, RecordIndex: 0}, {StartOffset: 28, EndOffset: len(data), RecordIndex: 1},
		},
		Records: []tlsinspect.Record{{StartOffset: 0, EndOffset: 50}, {StartOffset: 50, EndOffset: 94}},
	}
	c2s := wiretap.ClientToServer
	trace := wiretap.Trace{Events: []wiretap.Event{
		{Direction: c2s, Kind: "data", Data: make([]byte, 29), TimeNS: 10},
		{Direction: c2s, Kind: "data", Data: make([]byte, 21), TimeNS: 20},
		{Direction: c2s, Kind: "data", Data: make([]byte, 27), TimeNS: 30},
		{Direction: c2s, Kind: "data", Data: make([]byte, 17), TimeNS: 40},
	}}
	observed := timing.Inspect(trace)
	index := observed.Directions[c2s]
	frames := h2inspect.Inspect(data, nil).ClientToServer.Frames
	times := timeFrames(observed.Events, index, tls, frames)
	observed.TrafficShape.SetFrameTimes(times, nil)
	if len(times) != 2 || times[0] != 40 || times[1] != 40 ||
		*frames[0].FirstSeenNS != 20 || *frames[0].FirstChunkIndex != 1 ||
		*frames[0].CompleteNS != 40 || *frames[0].CompleteChunkIndex != 3 ||
		*frames[1].FirstSeenNS != 30 || index.Milestones["first_h2_settings"].CompleteNS != 40 {
		t.Fatalf("incorrect TLS to H2 frame timing: %+v, %+v", frames, index.Milestones)
	}
	if observed.TrafficShape.FrameIATNS.Count != 1 || observed.TrafficShape.FrameIATNS.Mean != 0 {
		t.Fatalf("frame IAT = %+v", observed.TrafficShape.FrameIATNS)
	}
}

func TestALPNH2WithoutPreface(t *testing.T) {
	for _, tc := range []struct {
		name, alpn, data string
		warn             bool
	}{
		{"http1 on h2", "h2", "GET / HTTP/1.1\r\n\r\n", true},
		{"short mismatch", "h2", "G", true},
		{"correct", "h2", http2.ClientPreface, false},
		{"truncated prefix", "h2", http2.ClientPreface[:5], false},
		{"unavailable", "h2", "", false},
		{"http1 on http1", "http/1.1", "GET / HTTP/1.1\r\n\r\n", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := tlsinspect.Profile{NegotiatedALPN: tc.alpn, ClientToServer: tlsinspect.Direction{ApplicationData: []byte(tc.data)}}
			p := inspectProtocols(input, timing.Inspect(wiretap.Trace{}))
			want := tc.warn
			got := len(p.Diagnostics) == 1 && p.Diagnostics[0] == ALPNH2WithoutPreface
			if got != want {
				t.Fatalf("diagnostics = %v, want marker %t", p.Diagnostics, want)
			}
		})
	}
}

func TestHeadersDataRecordCoalescing(t *testing.T) {
	frames := []h2inspect.Frame{
		{Type: "HEADERS", StreamID: 1, StartOffset: 0, EndOffset: 14},
		{Type: "CONTINUATION", StreamID: 1, StartOffset: 14, EndOffset: 30},
		{Type: "DATA", StreamID: 1, StartOffset: 30, EndOffset: 45},
		{Type: "HEADERS", StreamID: 3, StartOffset: 45, EndOffset: 65},
		{Type: "DATA", StreamID: 3, StartOffset: 65, EndOffset: 80},
		{Type: "HEADERS", StreamID: 5, StartOffset: 80, EndOffset: 94},
		{Type: "DATA", StreamID: 7, StartOffset: 94, EndOffset: 110},
	}
	d := tlsinspect.Direction{ApplicationData: make([]byte, 110), Records: make([]tlsinspect.Record, 2), ApplicationSpans: []tlsinspect.ApplicationSpan{
		{StartOffset: 0, EndOffset: 65, RecordIndex: 0},
		{StartOffset: 65, EndOffset: 110, RecordIndex: 1},
	}}
	markHeadersDataRecords(d, frames)
	if frames[0].HeadersDataSameRecord == nil || !*frames[0].HeadersDataSameRecord ||
		frames[3].HeadersDataSameRecord == nil || *frames[3].HeadersDataSameRecord ||
		frames[5].HeadersDataSameRecord != nil {
		t.Fatalf("incorrect coalescing: %+v", frames)
	}
}
