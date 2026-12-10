// Package timing relates protocol byte ranges to observed TCP reads.
package timing

import (
	"cmp"
	"slices"
	"sort"
	"time"

	"github.com/Jasper344612/network-analysis/wiretap"
)

type Event struct {
	Direction  wiretap.Direction `json:"direction"`
	TimeNS     int64             `json:"time_ns"`
	Kind       string            `json:"kind"`
	Error      string            `json:"error,omitempty"`
	ChunkIndex *int              `json:"chunk_index,omitempty"`
}

type Chunk struct {
	ChunkIndex int   `json:"chunk_index"` // Index among data events across both directions.
	EventIndex int   `json:"event_index"` // Index in the original trace.
	ByteStart  int   `json:"byte_start"`
	ByteEnd    int   `json:"byte_end"`
	TimeNS     int64 `json:"time_ns"`
}

type Observation struct {
	FirstSeenNS   int64 `json:"first_seen_ns"`
	CompleteNS    int64 `json:"complete_ns"`
	FirstEvent    int   `json:"first_event_index"`
	CompleteEvent int   `json:"complete_event_index"`
}

type DirectionTiming struct {
	HandshakeFlightCoalescing *HandshakeFlightCoalescing `json:"handshake_flight_coalescing,omitempty"`
	Chunks                    []Chunk                    `json:"chunks,omitempty"`
	ChunkLengths              []int                      `json:"chunk_lengths,omitempty"`
	RecordChunks              []int                      `json:"record_chunks,omitempty"`
	RecordsPerChunk           []int                      `json:"records_per_chunk,omitempty"`
	WholeRecordsPerChunk      []int                      `json:"whole_records_per_chunk,omitempty"`
	HandshakeRecords          []int                      `json:"handshake_records,omitempty"`
	HandshakesPerRecord       []int                      `json:"handshakes_per_record,omitempty"`
	Milestones                map[string]Observation     `json:"milestones,omitempty"`
	Tickets                   []TicketTiming             `json:"tickets,omitempty"`
}

type TicketTiming struct {
	HandshakeIndex      int         `json:"handshake_index"`
	Time                Observation `json:"time"`
	SameChunkAsFinished *bool       `json:"same_chunk_as_finished,omitempty"`
}

type AlertToClose struct {
	AlertDirection wiretap.Direction `json:"alert_direction"`
	RecordIndex    int               `json:"record_index"`
	AlertCode      uint8             `json:"alert_code"`
	CloseDirection wiretap.Direction `json:"close_direction"`
	CloseKind      string            `json:"close_kind"`
	CloseEvent     int               `json:"close_event_index"`
	DelayNS        int64             `json:"delay_ns"`
}

type TimingProfile struct {
	StartedAt    time.Time                              `json:"started_at"`
	Events       []Event                                `json:"events"`
	Directions   map[wiretap.Direction]*DirectionTiming `json:"directions"`
	AlertToClose []AlertToClose                         `json:"alert_to_close,omitempty"`
	TrafficShape TrafficShape                           `json:"traffic_shape"`
}

type TrafficShape struct {
	Directions    map[wiretap.Direction]*DirectionShape `json:"directions"`
	ChunkIATNS    Distribution                          `json:"chunk_iat_ns"`
	RecordIATNS   Distribution                          `json:"record_iat_ns"`
	FrameIATNS    Distribution                          `json:"frame_iat_ns"`
	DirectionRuns []DirectionRun                        `json:"direction_runs,omitempty"`
	InitialBurst  *DirectionRun                         `json:"initial_burst,omitempty"`
}

type DirectionShape struct {
	DynamicRecordSizing  *DynamicRecordSizing `json:"dynamic_record_sizing,omitempty"`
	ChunkLengths         Distribution         `json:"chunk_lengths"`
	EncryptedRecordCurve *RecordSizeCurve     `json:"encrypted_record_curve,omitempty"`
	ChunkIATNS           Distribution         `json:"chunk_iat_ns"`
	RecordIATNS          Distribution         `json:"record_iat_ns"`
	FrameIATNS           Distribution         `json:"frame_iat_ns"`
}

type DirectionRun struct {
	Direction wiretap.Direction `json:"direction"`
	Chunks    int               `json:"chunks"`
	Bytes     int               `json:"bytes"`
}

var directions = [...]wiretap.Direction{wiretap.ClientToServer, wiretap.ServerToClient}

// Inspect keeps every event's metadata. Payload bytes remain in the Trace.
func Inspect(trace wiretap.Trace) TimingProfile {
	p := TimingProfile{
		StartedAt: trace.StartedAt, Events: make([]Event, 0, len(trace.Events)),
		Directions:   make(map[wiretap.Direction]*DirectionTiming),
		TrafficShape: TrafficShape{Directions: make(map[wiretap.Direction]*DirectionShape)},
	}
	for _, dir := range directions {
		p.Directions[dir] = &DirectionTiming{}
		p.TrafficShape.Directions[dir] = &DirectionShape{}
	}
	var reads []Chunk
	for i, raw := range trace.Events {
		event := Event{Direction: raw.Direction, TimeNS: raw.TimeNS, Kind: raw.Kind, Error: raw.Error}
		if d := p.Directions[event.Direction]; d != nil {
			switch event.Kind {
			case "data":
				if len(raw.Data) > 0 {
					start := 0
					if len(d.Chunks) > 0 {
						start = d.Chunks[len(d.Chunks)-1].ByteEnd
					}
					index := len(reads)
					event.ChunkIndex = &index
					chunk := Chunk{index, i, start, start + len(raw.Data), raw.TimeNS}
					d.Chunks = append(d.Chunks, chunk)
					d.ChunkLengths = append(d.ChunkLengths, len(raw.Data))
					reads = append(reads, chunk)
				}
			case "eof", "fin", "rst":
				d.Mark(event.Kind, Observation{raw.TimeNS, raw.TimeNS, i, i})
			}
		}
		p.Events = append(p.Events, event)
	}
	var times []int64
	for dir, d := range p.Directions {
		var chunkTimes []int64
		for _, chunk := range d.Chunks {
			chunkTimes = append(chunkTimes, chunk.TimeNS)
		}
		shape := p.TrafficShape.Directions[dir]
		shape.ChunkLengths = summarizeInts(d.ChunkLengths)
		shape.ChunkIATNS = iat(chunkTimes)
	}
	slices.SortStableFunc(reads, func(a, b Chunk) int { return cmp.Compare(a.TimeNS, b.TimeNS) })
	var runs []DirectionRun
	for _, chunk := range reads {
		dir := p.Events[chunk.EventIndex].Direction
		times = append(times, chunk.TimeNS)
		if len(runs) == 0 || runs[len(runs)-1].Direction != dir {
			runs = append(runs, DirectionRun{Direction: dir})
		}
		runs[len(runs)-1].Chunks++
		runs[len(runs)-1].Bytes += chunk.ByteEnd - chunk.ByteStart
	}
	p.TrafficShape.DirectionRuns = runs
	p.TrafficShape.ChunkIATNS = iat(times)
	if len(p.TrafficShape.DirectionRuns) > 0 {
		first := p.TrafficShape.DirectionRuns[0]
		p.TrafficShape.InitialBurst = &first
	}
	return p
}

// Mark records the earliest completion of a milestone.
func (d *DirectionTiming) Mark(name string, observation Observation) {
	if d.Milestones == nil {
		d.Milestones = make(map[string]Observation)
	}
	if old, ok := d.Milestones[name]; !ok || observation.CompleteNS < old.CompleteNS ||
		observation.CompleteNS == old.CompleteNS && observation.CompleteEvent < old.CompleteEvent {
		d.Milestones[name] = observation
	}
}

// Observe resolves a captured byte range to the events carrying its endpoints.
func (d *DirectionTiming) Observe(start, end int) (Observation, bool) {
	first, stop, ok := d.chunkRange(start, end)
	if !ok {
		return Observation{}, false
	}
	a, b := d.Chunks[first], d.Chunks[stop-1]
	return Observation{a.TimeNS, b.TimeNS, a.EventIndex, b.EventIndex}, true
}

func (d *DirectionTiming) chunkRange(start, end int) (int, int, bool) {
	if start < 0 || end <= start || len(d.Chunks) == 0 || end > d.Chunks[len(d.Chunks)-1].ByteEnd {
		return 0, 0, false
	}
	first := sort.Search(len(d.Chunks), func(i int) bool { return d.Chunks[i].ByteEnd > start })
	last := sort.Search(len(d.Chunks), func(i int) bool { return d.Chunks[i].ByteEnd >= end })
	return first, last + 1, true
}

// SetFrameTimes adds IATs between authenticated frame completions.
func (s *TrafficShape) SetFrameTimes(c2s, s2c []int64) {
	s.Directions[wiretap.ClientToServer].FrameIATNS = iat(c2s)
	s.Directions[wiretap.ServerToClient].FrameIATNS = iat(s2c)
	s.FrameIATNS = iat(slices.Concat(c2s, s2c))
}
