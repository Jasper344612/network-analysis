package h2inspect

import (
	"fmt"
	"io"
	"math"
)

// HeaderEncoding describes one field representation in the reassembled block.
// The entries are in the same order as the decoded Headers, when available.
type HeaderEncoding struct {
	Representation string `json:"representation"`
	Index          uint32 `json:"index,omitempty"`
	NameHuffman    bool   `json:"name_huffman,omitempty"`
	ValueHuffman   bool   `json:"value_huffman,omitempty"`
	NeverIndexed   bool   `json:"never_indexed,omitempty"`
}

func inspectHPACK(block []byte) ([]uint32, []HeaderEncoding, error) {
	r := hpackReader{remaining: block}
	var tableSizes []uint32
	var encodings []HeaderEncoding
	for len(r.remaining) > 0 && r.err == nil {
		b := r.remaining[0]
		e := HeaderEncoding{}
		switch {
		case b&0x80 != 0:
			e.Index = r.integer(7)
			e.Representation = "indexed"
		case b&0x40 != 0:
			e.Representation = "incremental_indexing"
			r.literal(6, &e)
		case b&0x20 != 0:
			tableSizes = append(tableSizes, r.integer(5))
			continue
		default:
			e.Representation = "without_indexing"
			if b&0x10 != 0 {
				e.Representation, e.NeverIndexed = "never_indexed", true
			}
			r.literal(4, &e)
		}
		encodings = append(encodings, e)
	}
	return tableSizes, encodings, r.err
}

type hpackReader struct {
	remaining []byte
	err       error
}

func (r *hpackReader) integer(prefix uint8) uint32 {
	if len(r.remaining) == 0 {
		r.err = io.ErrUnexpectedEOF
		return 0
	}
	mask := byte(1<<prefix) - 1
	value := uint64(r.remaining[0] & mask)
	r.remaining = r.remaining[1:]
	if value < uint64(mask) {
		return uint32(value)
	}
	for shift := uint(0); shift < 35 && len(r.remaining) > 0; shift += 7 {
		b := r.remaining[0]
		r.remaining = r.remaining[1:]
		value += uint64(b&0x7f) << shift
		if value > math.MaxUint32 {
			break
		}
		if b&0x80 == 0 {
			return uint32(value)
		}
	}
	r.err = fmt.Errorf("truncated or overflowing HPACK integer")
	return 0
}

func (r *hpackReader) stringHuffman() bool {
	if r.err != nil {
		return false
	}
	if len(r.remaining) == 0 {
		r.err = io.ErrUnexpectedEOF
		return false
	}
	huffman := r.remaining[0]&0x80 != 0
	size := r.integer(7)
	if uint64(size) > uint64(len(r.remaining)) {
		r.err = io.ErrUnexpectedEOF
		return false
	}
	r.remaining = r.remaining[size:]
	return huffman
}

func (r *hpackReader) literal(prefix uint8, e *HeaderEncoding) {
	e.Index = r.integer(prefix)
	if e.Index == 0 {
		e.NameHuffman = r.stringHuffman()
	}
	e.ValueHuffman = r.stringHuffman()
}
