package h3inspect

import (
	"fmt"
	"math"

	"github.com/Jasper344612/network-analysis/ext"
	"github.com/Jasper344612/network-analysis/wiretap"
)

type HTTP3 struct {
	Streams []Stream `json:"streams"`
}

type Stream struct {
	Direction    wiretap.Direction  `json:"direction"`
	ID           uint64             `json:"id"`
	Type         string             `json:"type"`
	TypeID       *uint64            `json:"type_id,omitempty"`
	PushID       *uint64            `json:"push_id,omitempty"`
	Frames       []Frame            `json:"frames,omitempty"`
	QPACKBytes   int                `json:"qpack_bytes,omitempty"`
	Instructions []QPACKInstruction `json:"qpack_instructions,omitempty"`
	Error        string             `json:"error,omitempty"`
}

type Frame struct {
	ID       uint64    `json:"id"`
	Type     string    `json:"type"`
	Length   uint64    `json:"length"`
	Settings []Setting `json:"settings,omitempty"`
	Value    *uint64   `json:"value,omitempty"`
	QPACK    *QPACK    `json:"qpack,omitempty"`
	Error    string    `json:"error,omitempty"`
}

type Setting struct {
	ID     uint64 `json:"id"`
	Value  uint64 `json:"value"`
	GREASE bool   `json:"grease,omitempty"`
}

type QPACK struct {
	EncodedRequiredInsertCount uint64 `json:"encoded_required_insert_count"`
	NegativeDeltaBase          bool   `json:"negative_delta_base"`
	DeltaBase                  uint64 `json:"delta_base"`
	FieldLineBytes             int    `json:"field_line_bytes"`
}

type QPACKInstruction struct {
	Type  string `json:"type"`
	Value uint64 `json:"value"`
}

// InspectHTTP3 parses already decrypted and independently reassembled streams.
func InspectHTTP3(streams []ext.ApplicationStream) HTTP3 {
	p := HTTP3{Streams: make([]Stream, 0, len(streams))}
	for _, input := range streams {
		p.Streams = append(p.Streams, inspectStream(input))
	}
	return p
}

func inspectStream(input ext.ApplicationStream) Stream {
	s := Stream{Direction: input.Direction, ID: input.ID, Type: "request"}
	r := cursor(input.Data)
	if s.ID&2 != 0 {
		typ, ok := r.varint()
		if !ok {
			s.Error = "truncated HTTP/3 stream type"
			return s
		}
		s.TypeID = &typ
		switch typ {
		case 0:
			s.Type = "control"
		case 1:
			s.Type = "push"
			id, ok := r.varint()
			if !ok {
				s.Error = "truncated HTTP/3 push ID"
				return s
			}
			s.PushID = &id
		case 2, 3:
			s.Type = "qpack_encoder"
			if typ == 3 {
				s.Type = "qpack_decoder"
			}
			s.QPACKBytes = len(r)
			s.Instructions, s.Error = qpackInstructions(r, typ == 2)
			return s
		default:
			s.Type = "unknown"
			return s
		}
	}
	for len(r) > 0 {
		id, ok := r.varint()
		n, valid := r.varint()
		if !ok || !valid {
			s.Error = "truncated HTTP/3 frame header"
			break
		}
		f := Frame{ID: id, Type: "unknown", Length: n}
		body, complete := r.take(n)
		if !complete {
			f.Error = "truncated HTTP/3 frame payload"
		} else {
			describeFrame(&f, body)
		}
		s.Frames = append(s.Frames, f)
		if !complete {
			break
		}
	}
	return s
}

func describeFrame(f *Frame, r cursor) {
	switch f.ID {
	case 0:
		f.Type = "DATA"
	case 1:
		f.Type = "HEADERS"
		required, ok := prefixedInt(&r, 8)
		if !ok || len(r) == 0 {
			f.Error = "truncated QPACK field section prefix"
			return
		}
		negative := r[0]&0x80 != 0
		delta, ok := prefixedInt(&r, 7)
		if !ok {
			f.Error = "invalid QPACK delta base"
			return
		}
		f.QPACK = &QPACK{required, negative, delta, len(r)}
	case 4:
		f.Type = "SETTINGS"
		for len(r) != 0 {
			id, ok := r.varint()
			value, valid := r.varint()
			if !ok || !valid {
				f.Error = "truncated HTTP/3 setting"
				break
			}
			f.Settings = append(f.Settings, Setting{id, value, reserved(id)})
		}
	case 7, 0xd:
		f.Type = "GOAWAY"
		if f.ID == 0xd {
			f.Type = "MAX_PUSH_ID"
		}
		id, ok := r.varint()
		if !ok || len(r) != 0 {
			f.Error = "invalid HTTP/3 identifier"
			return
		}
		f.Value = &id
	}
}

func prefixedInt(r *cursor, bits uint) (uint64, bool) {
	b, ok := r.take(1)
	if !ok {
		return 0, false
	}
	mask := uint64(1<<bits) - 1
	n := uint64(b[0]) & mask
	if n < mask {
		return n, true
	}
	for shift := uint(0); shift < 64; shift += 7 {
		b, ok := r.take(1)
		if !ok || uint64(b[0]&127) > (math.MaxUint64-n)>>shift {
			return 0, false
		}
		n += uint64(b[0]&127) << shift
		if b[0]&128 == 0 {
			return n, true
		}
	}
	return 0, false
}

func qpackInstructions(r cursor, encoder bool) ([]QPACKInstruction, string) {
	var out []QPACKInstruction
	skipString := func(prefix uint) bool {
		n, ok := prefixedInt(&r, prefix)
		_, complete := r.take(n)
		return ok && complete
	}
	for len(r) != 0 {
		var name string
		var prefix uint
		first := r[0]
		switch {
		case encoder && first&0x80 != 0:
			name, prefix = "insert_with_name_reference", 6
		case encoder && first&0x40 != 0:
			name, prefix = "insert_with_literal_name", 5
		case encoder && first&0x20 != 0:
			name, prefix = "set_dynamic_table_capacity", 5
		case encoder:
			name, prefix = "duplicate", 5
		case first&0x80 != 0:
			name, prefix = "section_acknowledgment", 7
		case first&0x40 != 0:
			name, prefix = "stream_cancellation", 6
		default:
			name, prefix = "insert_count_increment", 6
		}
		value, ok := prefixedInt(&r, prefix)
		if !ok {
			return out, "truncated QPACK instruction"
		}
		if name == "insert_with_literal_name" {
			if _, ok := r.take(value); !ok {
				return out, fmt.Sprintf("truncated QPACK literal name (%d bytes)", value)
			}
		}
		if encoder && first&0xc0 != 0 && !skipString(7) {
			return out, "truncated QPACK literal value"
		}
		out = append(out, QPACKInstruction{name, value})
	}
	return out, ""
}
