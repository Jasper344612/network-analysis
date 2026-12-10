package timing

import (
	"encoding/binary"
	"reflect"
	"testing"
	"time"

	"github.com/Jasper344612/network-analysis/tlsinspect"
	"github.com/Jasper344612/network-analysis/wiretap"
)

func TestChunkRangesMilestonesAndTrafficShape(t *testing.T) {
	record := func(kind byte, body []byte) []byte {
		head := binary.BigEndian.AppendUint16([]byte{kind, 3, 3}, uint16(len(body)))
		return append(head, body...)
	}
	hello := append([]byte{3, 3}, make([]byte, 32)...)
	hello = append(hello, 0, 0, 2, 0x13, 1, 1, 0)
	handshake := append([]byte{1, 0, 0, byte(len(hello))}, hello...)
	first := record(22, handshake[:7])
	second := record(22, append(handshake[7:], 0, 0, 0, 0))
	alert := record(21, []byte{1, 0})
	c2s, s2c := wiretap.ClientToServer, wiretap.ServerToClient
	event := func(dir wiretap.Direction, ns int64, kind string, data []byte) wiretap.Event {
		return wiretap.Event{Direction: dir, TimeNS: ns, Kind: kind, Data: data}
	}
	trace := wiretap.Trace{
		StartedAt: time.Unix(1, 0),
		Events: []wiretap.Event{
			event(c2s, 0, "data", first[:2]),
			event(s2c, 10, "error", nil),
			event(c2s, 20, "data", append(append(append([]byte(nil), first[2:]...), second...), alert...)),
			event(s2c, 30, "data", []byte{1, 2, 3}),
			event(s2c, 40, "data", []byte{4}),
			event(c2s, 50, "eof", nil),
			event(c2s, 60, "fin", nil),
			event(s2c, 65, "rst", nil),
		},
	}
	trace.Events[1].Error = "relay error"
	p := Inspect(trace)
	p.AddTLS(tlsinspect.Inspect(trace.Stream(c2s), nil, nil))
	d := p.Directions[c2s]
	last := len(first) + len(second) + len(alert)
	if !p.StartedAt.Equal(trace.StartedAt) || len(p.Events) != 8 || p.Events[1].Error != "relay error" ||
		p.Events[1].ChunkIndex != nil || *p.Events[4].ChunkIndex != 3 ||
		!reflect.DeepEqual(d.Chunks, []Chunk{{0, 0, 0, 2, 0}, {1, 2, 2, last, 20}}) ||
		!reflect.DeepEqual(d.ChunkLengths, []int{2, last - 2}) {
		t.Fatalf("incorrect event index: %+v, %+v", p.Events, d)
	}
	if !reflect.DeepEqual(d.RecordChunks, []int{2, 1, 1}) ||
		!reflect.DeepEqual(d.RecordsPerChunk, []int{1, 3}) ||
		!reflect.DeepEqual(d.WholeRecordsPerChunk, []int{0, 2}) ||
		!reflect.DeepEqual(d.HandshakeRecords, []int{2, 1}) ||
		!reflect.DeepEqual(d.HandshakesPerRecord, []int{1, 2, 0}) {
		t.Fatalf("incorrect split and coalescing counts: %+v", d)
	}
	if d.Milestones["client_hello"] != (Observation{20, 20, 2, 2}) ||
		d.Milestones["close_notify"].CompleteNS != 20 || d.Milestones["eof"].CompleteNS != 50 ||
		d.Milestones["fin"].CompleteNS != 60 || p.Directions[s2c].Milestones["rst"].CompleteNS != 65 {
		t.Fatalf("incorrect milestones: %+v, %+v", d.Milestones, p.Directions[s2c].Milestones)
	}
	wantLinks := []AlertToClose{
		{c2s, 2, 0, c2s, "eof", 5, 30}, {c2s, 2, 0, c2s, "fin", 6, 40}, {c2s, 2, 0, s2c, "rst", 7, 45},
	}
	if !reflect.DeepEqual(p.AlertToClose, wantLinks) {
		t.Fatalf("alert-to-close = %+v, want %+v", p.AlertToClose, wantLinks)
	}
	s := p.TrafficShape
	if !reflect.DeepEqual(s.DirectionRuns, []DirectionRun{{c2s, 2, last}, {s2c, 2, 4}}) ||
		*s.InitialBurst != s.DirectionRuns[0] || s.ChunkIATNS.Count != 3 ||
		s.ChunkIATNS.Min != 10 || s.ChunkIATNS.P50 != 10 || s.ChunkIATNS.Max != 20 ||
		s.Directions[s2c].ChunkLengths.P50 != 2 || s.RecordIATNS.Count != 2 || s.RecordIATNS.Max != 0 {
		t.Fatalf("incorrect shape: %+v", s)
	}
	if _, ok := d.Observe(last, last+1); ok {
		t.Fatal("range beyond capture must not be timed")
	}
}

func TestAggregateSampleRanges(t *testing.T) {
	var profiles []TimingProfile
	for _, ns := range []int64{10, 30, 50} {
		trace := wiretap.Trace{Events: []wiretap.Event{{Direction: wiretap.ClientToServer, TimeNS: ns, Kind: "fin"}}}
		profiles = append(profiles, Inspect(trace))
	}
	profiles = append(profiles, Inspect(wiretap.Trace{}))
	got := Aggregate(profiles)
	want := Distribution{Count: 3, Min: 10, P50: 30, P90: 46, Max: 50, Mean: 30}
	if got.Samples != 4 || got.Metrics["c2s.fin.complete_ns"] != want ||
		got.Metrics["c2s.chunk_iat_ns.count"].Count != 4 {
		t.Fatalf("incorrect aggregation: %+v", got)
	}
	if _, present := got.Metrics["c2s.chunk_iat_ns.p50"]; present {
		t.Fatal("empty IATs should not become zero latency measurements")
	}
}

func TestTicketHandshakeBatch(t *testing.T) {
	dir := wiretap.ServerToClient
	p := Inspect(wiretap.Trace{Events: []wiretap.Event{
		{Direction: dir, TimeNS: 10, Kind: "data", Data: make([]byte, 40)},
		{Direction: dir, TimeNS: 20, Kind: "data", Data: make([]byte, 20)},
	}})
	p.AddTLS(tlsinspect.Profile{ServerToClient: tlsinspect.Direction{
		Records: []tlsinspect.Record{
			{StartOffset: 0, EndOffset: 20}, {StartOffset: 20, EndOffset: 40}, {StartOffset: 40, EndOffset: 60},
		},
		Handshakes: []tlsinspect.Handshake{
			{Type: "finished", Epoch: "handshake", StartOffset: 5, EndOffset: 10, RecordIndices: []int{0}},
			{Type: "new_session_ticket", Epoch: "application", StartOffset: 25, EndOffset: 30, RecordIndices: []int{1}},
			{Type: "new_session_ticket", Epoch: "application", StartOffset: 45, EndOffset: 50, RecordIndices: []int{2}},
		},
	}})
	tickets := p.Directions[dir].Tickets
	if len(tickets) != 2 || tickets[0].SameChunkAsFinished == nil || !*tickets[0].SameChunkAsFinished ||
		tickets[1].SameChunkAsFinished == nil || *tickets[1].SameChunkAsFinished || tickets[1].Time.CompleteNS != 20 {
		t.Fatalf("incorrect ticket batches: %+v", tickets)
	}
}
