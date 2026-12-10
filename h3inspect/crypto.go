package h3inspect

import (
	"bytes"
	"cmp"
	"fmt"
	"slices"

	"github.com/Jasper344612/network-analysis/tlsinspect"
)

const maxCryptoBytes = 1 << 20

type cryptoFragment struct {
	offset int
	data   []byte
	event  int
}

func readInitialFrames(plain []byte, p *Packet, event int) ([]cryptoFragment, error) {
	r := cursor(plain)
	var fragments []cryptoFragment
	trailing := 0
	for len(r) > 0 {
		before := len(r)
		typ, ok := r.varint()
		if !ok {
			return fragments, fmt.Errorf("truncated Initial frame type")
		}
		if typ == 0 {
			n := before - len(r)
			trailing += n
			p.PaddingBytes += n
			continue
		}
		trailing = 0
		switch typ {
		case 1: // PING
		case 2, 3: // ACK, ACK_ECN
			if !readACK(&r, typ == 3) {
				return fragments, fmt.Errorf("truncated Initial ACK")
			}
		case 6:
			offset, ok := r.varint()
			length, valid := r.varint()
			data, complete := r.take(length)
			if !ok || !valid || !complete {
				return fragments, fmt.Errorf("truncated CRYPTO frame")
			}
			if offset+length > maxCryptoBytes {
				return fragments, fmt.Errorf("Initial CRYPTO exceeds %d bytes", maxCryptoBytes)
			}
			if length != 0 {
				fragments = append(fragments, cryptoFragment{int(offset), data, event})
			}
		case 0x1c: // Transport CONNECTION_CLOSE
			if !skipVarints(&r, 2) {
				return fragments, fmt.Errorf("truncated Initial CONNECTION_CLOSE")
			}
			n, ok := r.varint()
			if _, complete := r.take(n); !ok || !complete {
				return fragments, fmt.Errorf("truncated Initial CONNECTION_CLOSE reason")
			}
		default:
			return fragments, fmt.Errorf("unexpected frame %#x in Initial", typ)
		}
	}
	p.TrailingPadding = &trailing
	return fragments, nil
}

func readACK(r *cursor, ecn bool) bool {
	if !skipVarints(r, 2) {
		return false
	}
	count, ok := r.varint()
	if !ok || !skipVarints(r, 1) || count > uint64(len(*r)/2) || !skipVarints(r, 2*count) {
		return false
	}
	return !ecn || skipVarints(r, 3)
}

func skipVarints(r *cursor, n uint64) bool {
	for range n {
		if _, ok := r.varint(); !ok {
			return false
		}
	}
	return true
}

type InitialHello struct {
	Version             uint32               `json:"version"`
	Length              int                  `json:"length"`
	TimeNS              int64                `json:"time_ns"`
	JA4                 string               `json:"ja4,omitempty"`
	Hello               *tlsinspect.Hello    `json:"hello,omitempty"`
	TransportParameters []TransportParameter `json:"transport_parameters,omitempty"`
	Error               string               `json:"error,omitempty"`
}

func initialHellos(fragments []cryptoFragment, version uint32, datagrams []Datagram, client bool) ([]InitialHello, error) {
	slices.SortStableFunc(fragments, func(a, b cryptoFragment) int { return cmp.Compare(a.offset, b.offset) })
	var stream []byte
	var spans []cryptoFragment
	gap := false
	for _, part := range fragments {
		overlap := len(stream) - part.offset
		if overlap < 0 {
			gap = true
			break
		}
		n := min(overlap, len(part.data))
		if !bytes.Equal(stream[part.offset:part.offset+n], part.data[:n]) {
			return nil, fmt.Errorf("conflicting Initial CRYPTO bytes at offset %d", part.offset)
		}
		if n < len(part.data) {
			spans = append(spans, part)
			stream = append(stream, part.data[n:]...)
		}
	}
	var hellos []InitialHello
	var offset, completeEvent, spanIndex int
	for len(stream) >= 4 {
		length := int(stream[1])<<16 | int(stream[2])<<8 | int(stream[3])
		if length > len(stream)-4 {
			break
		}
		end := offset + 4 + length
		for spanIndex < len(spans) && spans[spanIndex].offset < end {
			completeEvent = max(completeEvent, spans[spanIndex].event)
			// The next message can also complete in this span.
			if spans[spanIndex].offset+len(spans[spanIndex].data) >= end {
				break
			}
			spanIndex++
		}
		ch := InitialHello{Version: version, Length: length, TimeNS: datagrams[completeEvent].TimeNS}
		body := stream[4 : end-offset]
		switch {
		case client && stream[0] == 1:
			h, err := tlsinspect.ParseClientHello(body, func(ext tlsinspect.Extension, body []byte) {
				if ext.ID == 0x39 {
					params, err := ParseTransportParameters(body)
					ch.TransportParameters = append(ch.TransportParameters, params...)
					if err != nil {
						ch.Error = err.Error()
					}
				}
			})
			ch.Hello = h
			if err != nil {
				ch.Error = err.Error()
			} else {
				ch.JA4 = tlsinspect.QUICJA4(h)
			}
			hellos = append(hellos, ch)
		case !client && stream[0] == 2:
			h, err := tlsinspect.ParseServerHello(body)
			ch.Hello = h
			if err != nil {
				ch.Error = err.Error()
			}
			hellos = append(hellos, ch)
		}
		offset, stream = end, stream[4+length:]
	}
	if len(stream) != 0 || gap {
		return hellos, fmt.Errorf("incomplete Initial CRYPTO handshake")
	}
	return hellos, nil
}
