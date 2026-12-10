package timing

import (
	"encoding/binary"
	"slices"
	"testing"

	"github.com/Jasper344612/network-analysis/tlsinspect"
	"github.com/Jasper344612/network-analysis/wiretap"
)

func TestEncryptedRecordCurveLargeFlights(t *testing.T) {
	ramp := []int{850, 1200, 2300, 5000, 10000, 16401, 16401, 400}
	fixed := []int{16401, 16401, 16401, 380}
	wire := func(lengths []int) []byte {
		var data []byte
		for _, n := range lengths {
			data = binary.BigEndian.AppendUint16(append(data, 23, 3, 3), uint16(n))
			data = append(data, make([]byte, n)...)
		}
		return data
	}
	c2s, s2c := wire(ramp), wire(fixed)
	trace := wiretap.Trace{Events: []wiretap.Event{
		{Direction: wiretap.ClientToServer, Kind: "data", Data: c2s[:900]},
		{Direction: wiretap.ServerToClient, Kind: "data", Data: s2c[:40000], TimeNS: 100},
		{Direction: wiretap.ClientToServer, Kind: "data", Data: c2s[900:], TimeNS: 200},
		{Direction: wiretap.ServerToClient, Kind: "data", Data: s2c[40000:], TimeNS: 300},
	}}
	tls := tlsinspect.Inspect(c2s, s2c, nil)
	p := Inspect(trace)
	p.AddTLS(tls)
	up, down := p.TrafficShape.Directions[wiretap.ClientToServer].EncryptedRecordCurve, p.TrafficShape.Directions[wiretap.ServerToClient].EncryptedRecordCurve
	if !slices.Equal(tls.ClientToServer.EncryptedRecordLengths, ramp) || !slices.Equal(up.EncryptedRecordLengths, ramp) ||
		!up.DynamicSizingObserved || up.InitialIncreases != 5 || up.LongestInitialRamp != 6 ||
		up.FixedPayloadLimit == nil || *up.FixedPayloadLimit != 16401 || up.LimitRecordCount != 2 {
		t.Fatalf("ramp: %+v", up)
	}
	if !slices.Equal(down.EncryptedRecordLengths, fixed) || down.DynamicSizingObserved || down.LimitRecordCount != 3 ||
		down.FixedPayloadLimit == nil || down.LengthDistribution.Max != 16401 {
		t.Fatalf("fixed fragments: %+v", down)
	}
	if p.Directions[wiretap.ClientToServer].RecordChunks[1] != 2 || p.Directions[wiretap.ServerToClient].WholeRecordsPerChunk[0] != 2 {
		t.Fatalf("TCP fragmentation not retained: %+v", p.Directions)
	}
}

func TestDynamicApplicationRecordSizing(t *testing.T) {
	for _, tc := range []struct {
		name, pattern   string
		lengths         []int
		wantFullRecords int
	}{
		{"small with plateaus", "ramp-up", []int{2048, 2048, 4096, 4096, 16401, 16401, 400}, 2},
		{"fixed", "fixed-limit", []int{16401, 16401, 400}, 2},
		{"single jump", "small-then-fixed", []int{1200, 16401, 16401}, 2},
		{"short traffic", "undetermined", []int{1600, 300}, 0},
		{"not small", "undetermined", []int{2049, 4000, 7000}, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := tlsinspect.Direction{Records: []tlsinspect.Record{
				{Type: "application_data", InnerType: "handshake", Epoch: "handshake", Length: 90},
				{Type: "application_data", InnerType: "handshake", Epoch: "application", Length: 105},
			}}
			for _, n := range tc.lengths {
				d.Records = append(d.Records, tlsinspect.Record{Type: "application_data", InnerType: "application_data", Epoch: "application", Length: n})
			}
			d.Records = append(d.Records, tlsinspect.Record{Type: "application_data", Length: 16401, Incomplete: true})
			got := MeasureDynamicRecordSizing(d, tlsinspect.VersionTLS13)
			if got == nil || got.Pattern != tc.pattern || !slices.Equal(got.InitialLengths, tc.lengths) ||
				got.RecordCount != len(tc.lengths) || got.FullSizeRecords != tc.wantFullRecords {
				t.Fatalf("unexpected sizing summary: %+v", got)
			}
		})
	}
	opaque := tlsinspect.Direction{Records: []tlsinspect.Record{{Type: "application_data", Length: 1000}}}
	if s := MeasureDynamicRecordSizing(opaque, tlsinspect.VersionTLS13); s != nil {
		t.Fatalf("opaque TLS 1.3 record misclassified as application: %+v", s)
	}
}

func TestHandshakeFlightCoalescing(t *testing.T) {
	for _, chunkLengths := range [][]int{{40}, {6, 19, 15}, {7, 33}} {
		trace := wiretap.Trace{}
		for i, size := range chunkLengths {
			trace.Events = append(trace.Events, wiretap.Event{
				Direction: wiretap.ServerToClient, Kind: "data", Data: make([]byte, size), TimeNS: int64(i),
			})
		}
		timing := Inspect(trace)
		d := tlsinspect.Direction{Records: []tlsinspect.Record{
			{Type: "change_cipher_spec", StartOffset: 0, EndOffset: 6},
			{Type: "handshake", StartOffset: 6, EndOffset: 25},
			{Type: "application_data", StartOffset: 25, EndOffset: 40},
		}}
		timing.AddTLS(tlsinspect.Profile{NegotiatedVersion: tlsinspect.VersionTLS12, ServerToClient: d})
		got := timing.Directions[wiretap.ServerToClient].HandshakeFlightCoalescing
		if got == nil || got.ChunkCount != len(chunkLengths) || !got.FinishedInferred ||
			!slices.Equal(got.CCSChunks, []int{0}) || !slices.Equal(got.FirstAppDataChunks, []int{len(chunkLengths) - 1}) {
			t.Fatalf("chunks %v, got %+v", chunkLengths, got)
		}
		d.Handshakes = []tlsinspect.Handshake{{Type: "finished", Epoch: "protected", RecordIndices: []int{1}}}
		got = timing.Directions[wiretap.ServerToClient].MeasureHandshakeFlight(d, tlsinspect.VersionTLS12)
		if got == nil || got.ChunkCount != len(chunkLengths) || got.FinishedInferred {
			t.Fatalf("authenticated Finished lost: %+v", got)
		}
	}
}
