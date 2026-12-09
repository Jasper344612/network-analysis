package h2inspect

import (
	"cmp"
	"slices"

	"golang.org/x/net/http2"
)

type StreamActivity struct {
	UniqueStreamCount            int              `json:"unique_stream_count,omitempty"`
	MaxConcurrentStreamsObserved int              `json:"max_concurrent_streams_observed,omitempty"`
	StreamInterleaveRuns         []StreamRun      `json:"stream_interleave_runs,omitempty"`
	PriorityUpdates              []StreamPriority `json:"priority_updates,omitempty"`
}

type StreamRun struct {
	StreamID uint32 `json:"stream_id"`
	Frames   int    `json:"frames"`
}

type StreamPriority struct {
	Direction string          `json:"direction"`
	Frame     int             `json:"frame_index"`
	StreamID  uint32          `json:"stream_id"`
	Priority  *Priority       `json:"priority,omitempty"`
	Update    *PriorityUpdate `json:"priority_update,omitempty"`
}

type streamFrame struct {
	*Frame
	side, index int
}

func (f streamFrame) carriesStream() bool {
	return f.StreamID != 0 && (f.Type == "HEADERS" || f.Type == "DATA")
}

// SummarizeStreams uses cross-direction order when capture timing is available.
// With independently supplied streams, the connection peak is a lower bound,
// and runs are reported per direction only.
func (p *Profile) SummarizeStreams() {
	var all []streamFrame
	timed := true
	unique := make(map[uint32]bool)
	for side, direction := range []*Direction{&p.ClientToServer, &p.ServerToClient} {
		var frames []streamFrame
		for i := range direction.Frames {
			f := &direction.Frames[i]
			if f.Incomplete || (f.Type == "CONTINUATION") {
				continue
			}
			entry := streamFrame{f, side, i}
			if !entry.carriesStream() && f.Type != "RST_STREAM" && f.Priority == nil && f.PriorityUpdate == nil {
				continue
			}
			if entry.carriesStream() {
				unique[f.StreamID] = true
			}
			timed = timed && f.CompleteNS != nil
			frames = append(frames, entry)
		}
		direction.StreamActivity = streamActivity(frames, false)
		all = append(all, frames...)
	}
	if !timed {
		p.StreamActivity = StreamActivity{
			UniqueStreamCount:            len(unique),
			MaxConcurrentStreamsObserved: max(p.ClientToServer.MaxConcurrentStreamsObserved, p.ServerToClient.MaxConcurrentStreamsObserved),
			PriorityUpdates:              slices.Concat(p.ClientToServer.PriorityUpdates, p.ServerToClient.PriorityUpdates),
		}
		return
	}
	slices.SortStableFunc(all, func(a, b streamFrame) int {
		if order := cmp.Compare(*a.CompleteNS, *b.CompleteNS); order != 0 {
			return order
		}
		if a.CompleteChunkIndex != nil && b.CompleteChunkIndex != nil {
			return cmp.Compare(*a.CompleteChunkIndex, *b.CompleteChunkIndex)
		}
		return 0
	})
	p.StreamActivity = streamActivity(all, true)
}

func streamActivity(frames []streamFrame, duplex bool) StreamActivity {
	var activity StreamActivity
	type state struct {
		active bool
		closed uint8
	}
	streams := make(map[uint32]state)
	active := 0
	for _, f := range frames {
		switch {
		case f.PriorityUpdate != nil:
			activity.PriorityUpdates = append(activity.PriorityUpdates,
				StreamPriority{[...]string{"c2s", "s2c"}[f.side], f.index, f.PriorityUpdate.StreamID, nil, f.PriorityUpdate})
		case f.Priority != nil:
			activity.PriorityUpdates = append(activity.PriorityUpdates,
				StreamPriority{[...]string{"c2s", "s2c"}[f.side], f.index, f.StreamID, f.Priority, nil})
		}
		id := f.StreamID
		s, seen := streams[id]
		if f.Type == "RST_STREAM" && f.ErrorCode != nil {
			if s.active {
				active--
			}
			streams[id] = state{closed: 3}
			continue
		}
		if !f.carriesStream() {
			continue
		}
		if !seen {
			s.active = true
			if duplex && id%2 == 0 {
				s.closed = 1 // A pushed stream is already half closed on the client side.
			}
			active++
			activity.MaxConcurrentStreamsObserved = max(activity.MaxConcurrentStreamsObserved, active)
		}
		if s.active && f.Flags&uint8(http2.FlagDataEndStream) != 0 {
			s.closed |= 1 << f.side
			if !duplex || s.closed == 3 {
				s.active = false
				active--
			}
		}
		streams[id] = s
		runs := activity.StreamInterleaveRuns
		if len(runs) == 0 || runs[len(runs)-1].StreamID != id {
			activity.StreamInterleaveRuns = append(runs, StreamRun{StreamID: id})
		}
		activity.StreamInterleaveRuns[len(activity.StreamInterleaveRuns)-1].Frames++
	}
	unique := make(map[uint32]bool)
	for _, run := range activity.StreamInterleaveRuns {
		unique[run.StreamID] = true
	}
	activity.UniqueStreamCount = len(unique)
	return activity
}
