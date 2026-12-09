package h2inspect

import (
	"cmp"
	"slices"

	"golang.org/x/net/http2"
)

const initialFlowWindow = 65535

type WindowRefillEvent struct {
	Direction        string  `json:"direction"` // Sender of WINDOW_UPDATE.
	FrameIndex       int     `json:"frame_index"`
	StreamID         uint32  `json:"stream_id"`  // Zero identifies the connection window.
	DataBytes        uint64  `json:"data_bytes"` // Flow-controlled bytes, including DATA padding.
	WindowIncrement  uint32  `json:"window_increment"`
	AdvertisedWindow uint64  `json:"advertised_window"`
	Fraction         float64 `json:"fraction"`
}

type flowWindow struct {
	bytes        uint64
	initialGrant uint64
	sawData      bool
}

// SummarizeWindowRefills reconstructs observed receive-window replenishment
// using correlated frame completions from a single capture. Startup grants
// configure the connection window, and are not reported as replenishment.
func (p *Profile) SummarizeWindowRefills() {
	p.WindowRefillEvents = nil
	if !p.ClientToServer.Preface {
		return
	}
	type timedFrame struct {
		Frame
		side, index int
	}
	var frames []timedFrame
	for side, dir := range []Direction{p.ClientToServer, p.ServerToClient} {
		for i, f := range dir.Frames {
			if f.CompleteNS == nil || f.Error != "" || f.Incomplete {
				continue
			}
			switch f.Type {
			case "DATA", "SETTINGS", "WINDOW_UPDATE":
				frames = append(frames, timedFrame{f, side, i})
			}
		}
	}
	slices.SortStableFunc(frames, func(a, b timedFrame) int {
		if order := cmp.Compare(*a.CompleteNS, *b.CompleteNS); order != 0 {
			return order
		}
		if a.CompleteChunkIndex != nil && b.CompleteChunkIndex != nil {
			return cmp.Compare(*a.CompleteChunkIndex, *b.CompleteChunkIndex)
		}
		return 0
	})
	streamSizes := [2]uint64{initialFlowWindow, initialFlowWindow}
	directions := [2]string{"c2s", "s2c"}
	windows := [2]map[uint32]flowWindow{{}, {}}
	for _, f := range frames {
		switch f.Type {
		case "SETTINGS":
			for _, setting := range f.Settings {
				if setting.ID == uint16(http2.SettingInitialWindowSize) && setting.Value <= 0x7fffffff {
					streamSizes[f.side] = uint64(setting.Value)
				}
			}
		case "DATA":
			if f.StreamID == 0 || f.Length == 0 {
				continue
			}
			for _, id := range [2]uint32{0, f.StreamID} {
				receiver := windows[1-f.side]
				w := receiver[id]
				w.bytes += uint64(f.Length)
				w.sawData = true
				receiver[id] = w
			}
		case "WINDOW_UPDATE":
			if f.WindowIncrement == nil || *f.WindowIncrement == 0 {
				continue
			}
			receiver := windows[f.side]
			w := receiver[f.StreamID]
			if !w.sawData {
				w.initialGrant += uint64(*f.WindowIncrement)
			}
			size := streamSizes[f.side] + w.initialGrant
			if f.StreamID == 0 {
				size = initialFlowWindow + w.initialGrant
			}
			if w.sawData && size != 0 {
				p.WindowRefillEvents = append(p.WindowRefillEvents, WindowRefillEvent{
					Direction: directions[f.side], FrameIndex: f.index, StreamID: f.StreamID,
					DataBytes: w.bytes, WindowIncrement: *f.WindowIncrement,
					AdvertisedWindow: size, Fraction: float64(w.bytes) / float64(size),
				})
			}
			w.bytes = 0
			receiver[f.StreamID] = w
		}
	}
}
