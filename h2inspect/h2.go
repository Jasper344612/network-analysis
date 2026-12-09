// Package h2inspect dissects HTTP/2 plaintext, keeping wire and header order.
package h2inspect

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"math"
	"slices"
	"strings"

	"golang.org/x/net/http2"
	"golang.org/x/net/http2/hpack"
)

type Profile struct {
	AkamaiFingerprint string `json:"akamai_fingerprint,omitempty"`
	StreamActivity
	WindowRefillEvents []WindowRefillEvent `json:"window_refill_events,omitempty"`
	Acknowledgments    []Acknowledgment    `json:"acknowledgments,omitempty"`
	ClientToServer     Direction           `json:"c2s"`
	ServerToClient     Direction           `json:"s2c"`
}

type Direction struct {
	StreamActivity
	Preface     bool     `json:"preface"`
	Frames      []Frame  `json:"frames"`
	Diagnostics []string `json:"diagnostics,omitempty"`
}

type Setting struct {
	ID    uint16 `json:"id"`
	Name  string `json:"name"`
	Value uint32 `json:"value"`
}

type GREASESetting struct {
	Slot int `json:"slot"` // Zero-based position in the original SETTINGS payload.
	Setting
}

type Header struct {
	Name      string `json:"name"`
	Value     string `json:"value"`
	Sensitive bool   `json:"sensitive,omitempty"`
}

type Priority struct {
	DependsOn uint32 `json:"depends_on"`
	Exclusive bool   `json:"exclusive"`
	Weight    int    `json:"weight"` // The actual weight (1–256).
}

type PriorityUpdate struct {
	StreamID uint32 `json:"prioritized_stream_id"`
	Value    string `json:"value"`
}

type Frame struct {
	StartOffset             int              `json:"start_offset"`
	EndOffset               int              `json:"end_offset"`
	Incomplete              bool             `json:"incomplete,omitempty"`
	FirstSeenNS             *int64           `json:"first_seen_ns,omitempty"`
	CompleteNS              *int64           `json:"complete_ns,omitempty"`
	FirstChunkIndex         *int             `json:"first_chunk_index,omitempty"`
	CompleteChunkIndex      *int             `json:"complete_chunk_index,omitempty"`
	DynamicTableSizeUpdates []uint32         `json:"dynamic_table_size_updates,omitempty"`
	HeaderEncodings         []HeaderEncoding `json:"header_encodings,omitempty"`
	Type                    string           `json:"type"`
	StreamID                uint32           `json:"stream_id"`
	Length                  uint32           `json:"length"`
	Flags                   uint8            `json:"flags"`
	Settings                []Setting        `json:"settings,omitempty"`
	HasGREASESetting        bool             `json:"has_grease_setting,omitempty"`
	GREASESettings          []GREASESetting  `json:"grease_settings,omitempty"`
	RegularHeaderOrder      *[]string        `json:"regular_header_order,omitempty"`
	HeadersDataSameRecord   *bool            `json:"headers_data_same_record,omitempty"`
	WindowIncrement         *uint32          `json:"window_increment,omitempty"`
	Headers                 []Header         `json:"headers,omitempty"` // Includes pseudo-headers in original HPACK order.
	Priority                *Priority        `json:"priority,omitempty"`
	PriorityUpdate          *PriorityUpdate  `json:"priority_update,omitempty"`
	PromiseID               *uint32          `json:"promise_id,omitempty"`
	PingData                []byte           `json:"ping_data,omitempty"`
	LastStreamID            *uint32          `json:"last_stream_id,omitempty"`
	ErrorCode               *uint32          `json:"error_code,omitempty"`
	ErrorName               string           `json:"error_name,omitempty"`
	DebugData               []byte           `json:"debug_data,omitempty"`
	DataLength              *int             `json:"data_length,omitempty"`
	Error                   string           `json:"error,omitempty"`
}

func HasClientPreface(stream []byte) bool {
	return bytes.HasPrefix(stream, []byte(http2.ClientPreface))
}

func Inspect(c2s, s2c []byte) Profile {
	p := Profile{ClientToServer: inspect(c2s, true), ServerToClient: inspect(s2c, false)}
	p.AkamaiFingerprint = akamaiFingerprint(p.ClientToServer)
	p.SummarizeStreams()
	return p
}

func inspect(stream []byte, client bool) Direction {
	d := Direction{Frames: []Frame{}}
	streamSize := len(stream)
	if client {
		d.Preface = HasClientPreface(stream)
		if !d.Preface {
			d.Diagnostics = append(d.Diagnostics, "client connection preface missing or incomplete")
			return d
		}
		stream = stream[len(http2.ClientPreface):]
	}
	input := bytes.NewReader(stream)
	framer := http2.NewFramer(nil, input)
	// Track CONTINUATION ourselves so PUSH_PROMISE blocks work as well.
	framer.AllowIllegalReads = true
	decoder := hpack.NewDecoder(4096, nil)
	// The peer can advertise a larger limit. This offline decoder sees each
	// byte stream independently and accepts encoded size updates.
	decoder.SetAllowedMaxDynamicTableSize(math.MaxUint32)
	var block []byte
	blockStart := -1
	for input.Len() != 0 {
		startOffset := streamSize - input.Len()
		fh, err := framer.ReadFrameHeader()
		if err != nil {
			d.Diagnostics = append(d.Diagnostics, "frame header: "+err.Error())
			break
		}
		index := len(d.Frames)
		d.Frames = append(d.Frames, Frame{
			Type: fh.Type.String(), StreamID: fh.StreamID, Length: fh.Length, Flags: uint8(fh.Flags),
			StartOffset: startOffset, EndOffset: streamSize - input.Len(),
		})
		entry := &d.Frames[index]
		if blockStart >= 0 && (fh.Type != http2.FrameContinuation || fh.StreamID != d.Frames[blockStart].StreamID) {
			d.Frames[blockStart].Error = "header block interrupted before END_HEADERS"
			decoder, block, blockStart = nil, nil, -1
		}
		frame, err := framer.ReadFrameForHeader(fh)
		entry.EndOffset = streamSize - input.Len()
		entry.Incomplete = entry.EndOffset-entry.StartOffset < 9+int(fh.Length)
		if err != nil {
			entry.Error = err.Error()
			if detail := framer.ErrorDetail(); detail != nil {
				entry.Error += ": " + detail.Error()
			}
			if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
				break
			}
			if fh.Type == http2.FrameHeaders || fh.Type == http2.FrameContinuation || fh.Type == http2.FramePushPromise {
				decoder = nil
			}
			continue
		}
		var fragment []byte
		var endHeaders bool
		switch f := frame.(type) {
		case *http2.SettingsFrame:
			f.ForeachSetting(func(setting http2.Setting) error {
				entry.Settings = append(entry.Settings, Setting{uint16(setting.ID), setting.ID.String(), setting.Val})
				return nil
			})
			entry.SeparateGREASESettings()
		case *http2.WindowUpdateFrame:
			entry.WindowIncrement = &f.Increment
		case *http2.HeadersFrame:
			if f.HasPriority() {
				entry.Priority = describePriority(f.Priority)
			}
			blockStart, fragment, endHeaders = index, f.HeaderBlockFragment(), f.HeadersEnded()
		case *http2.PushPromiseFrame:
			entry.PromiseID = &f.PromiseID
			blockStart, fragment, endHeaders = index, f.HeaderBlockFragment(), f.HeadersEnded()
		case *http2.ContinuationFrame:
			if blockStart < 0 {
				entry.Error = "unexpected CONTINUATION"
				decoder = nil
				continue
			}
			fragment, endHeaders = f.HeaderBlockFragment(), f.HeadersEnded()
		case *http2.PriorityFrame:
			entry.Priority = describePriority(f.PriorityParam)
		case *http2.PriorityUpdateFrame:
			entry.PriorityUpdate = &PriorityUpdate{f.PrioritizedStreamID, f.Priority}
		case *http2.PingFrame:
			entry.PingData = bytes.Clone(f.Data[:])
		case *http2.GoAwayFrame:
			code := uint32(f.ErrCode)
			entry.LastStreamID, entry.ErrorCode, entry.ErrorName = &f.LastStreamID, &code, f.ErrCode.String()
			entry.DebugData = bytes.Clone(f.DebugData())
		case *http2.RSTStreamFrame:
			code := uint32(f.ErrCode)
			entry.ErrorCode, entry.ErrorName = &code, f.ErrCode.String()
		case *http2.DataFrame:
			length := len(f.Data())
			entry.DataLength = &length
		}
		if blockStart < 0 {
			continue
		}
		block = append(block, fragment...)
		if !endHeaders {
			continue
		}
		start := &d.Frames[blockStart]
		sizeUpdates, encodings, encodingErr := inspectHPACK(block)
		if encodingErr == nil {
			start.DynamicTableSizeUpdates, start.HeaderEncodings = sizeUpdates, encodings
		}
		if decoder != nil {
			fields, err := decoder.DecodeFull(block)
			if err != nil {
				start.Error = "HPACK: " + err.Error()
				decoder = nil // A damaged block can desynchronize the dynamic table.
			}
			for _, field := range fields {
				start.Headers = append(start.Headers, Header{field.Name, field.Value, field.Sensitive})
			}
		} else {
			start.Error = "HPACK state unavailable after earlier header error"
		}
		if encodingErr != nil && start.Error == "" {
			start.Error = "HPACK encoding: " + encodingErr.Error()
		}
		start.RegularHeaderOrder = start.RequestHeaderOrder()
		block, blockStart = nil, -1
	}
	if blockStart >= 0 && d.Frames[blockStart].Error == "" {
		d.Frames[blockStart].Error = fmt.Sprintf("incomplete header block for stream %d", d.Frames[blockStart].StreamID)
	}
	return d
}

func describePriority(p http2.PriorityParam) *Priority {
	return &Priority{DependsOn: p.StreamDep, Exclusive: p.Exclusive, Weight: int(p.Weight) + 1}
}

// RequestHeaderOrder returns the ordinary headers of a decoded request.
// The pointer distinguishes an empty order from an unobserved request.
func (f Frame) RequestHeaderOrder() *[]string {
	if f.Type != "HEADERS" || f.Error != "" || f.Incomplete {
		return nil
	}
	if f.RegularHeaderOrder != nil {
		return f.RegularHeaderOrder
	}
	names := []string{}
	request := false
	for _, h := range f.Headers {
		request = request || h.Name == ":method"
		if !strings.HasPrefix(h.Name, ":") {
			names = append(names, h.Name)
		}
	}
	if request {
		return &names
	}
	return nil
}

func isGREASESetting(id uint16) bool {
	// Chromium uses independent high and low bytes in this range.
	return id&0x0f0f == 0x0a0a
}

// SeparateGREASESettings also normalizes SETTINGS from older profile files.
func (f *Frame) SeparateGREASESettings() {
	original := f.Settings
	removed := false
	for slot, setting := range original {
		if isGREASESetting(setting.ID) {
			if !removed {
				f.Settings = append([]Setting(nil), original[:slot]...)
				f.GREASESettings = slices.Clone(f.GREASESettings)
				removed = true
			}
			f.GREASESettings = append(f.GREASESettings, GREASESetting{Slot: slot, Setting: setting})
			f.HasGREASESetting = true
		} else if removed {
			f.Settings = append(f.Settings, setting)
		}
	}
}
