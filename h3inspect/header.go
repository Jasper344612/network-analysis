package h3inspect

import (
	"encoding/binary"
	"fmt"
)

type Packet struct {
	Type               string   `json:"type"`
	Version            uint32   `json:"version"`
	GreaseVersion      bool     `json:"grease_version,omitempty"`
	GREASEVersions     []uint32 `json:"grease_versions,omitempty"`
	AdvertisedVersions []uint32 `json:"advertised_versions,omitempty"`
	FixedBit           bool     `json:"fixed_bit"`
	DCIDLength         int      `json:"dcid_length"`
	SCIDLength         int      `json:"scid_length"`
	TokenLength        *int     `json:"token_length,omitempty"`
	Length             int      `json:"length"`
	PacketNumber       *uint64  `json:"packet_number,omitempty"`
	PacketNumberLength int      `json:"packet_number_length,omitempty"`
	TrailingPadding    *int     `json:"trailing_padding,omitempty"`
	PaddingBytes       int      `json:"padding_bytes,omitempty"`
	Error              string   `json:"error,omitempty"`
}

type header struct {
	Packet
	dcid, scid []byte
	pnOffset   int
}

func IsGREASEVersion(version uint32) bool { return version&0x0f0f0f0f == 0x0a0a0a0a }

func parseHeader(data []byte) (header, error) {
	h := header{Packet: Packet{Type: "short", Length: len(data), FixedBit: data[0]&0x40 != 0}}
	if data[0]&0x80 == 0 {
		return h, nil // A short packet consumes the rest of its datagram.
	}
	h.Type = "long"
	r := cursor(data[1:])
	version, ok := r.take(4)
	if !ok {
		return h, fmt.Errorf("truncated QUIC version")
	}
	h.Version = binary.BigEndian.Uint32(version)
	h.GreaseVersion = IsGREASEVersion(h.Version)
	readCID := func() ([]byte, bool) {
		size, ok := r.take(1)
		if !ok {
			return nil, false
		}
		return r.take(uint64(size[0]))
	}
	if h.dcid, ok = readCID(); !ok {
		return h, fmt.Errorf("truncated QUIC DCID")
	}
	if h.scid, ok = readCID(); !ok {
		return h, fmt.Errorf("truncated QUIC SCID")
	}
	h.DCIDLength, h.SCIDLength = len(h.dcid), len(h.scid)
	code := (data[0] >> 4) & 3
	switch h.Version {
	case 0:
		h.Type = "version_negotiation"
		if len(r) == 0 || len(r)%4 != 0 {
			return h, fmt.Errorf("invalid QUIC version negotiation list")
		}
		for len(r) != 0 {
			b, _ := r.take(4)
			v := binary.BigEndian.Uint32(b)
			h.AdvertisedVersions = append(h.AdvertisedVersions, v)
			if IsGREASEVersion(v) {
				h.GREASEVersions = append(h.GREASEVersions, v)
			}
		}
		return h, nil
	case Version1:
		h.Type = [...]string{"initial", "0rtt", "handshake", "retry"}[code]
	case Version2:
		h.Type = [...]string{"retry", "initial", "0rtt", "handshake"}[code]
	default:
		return h, nil // The layout after connection IDs is version-specific.
	}
	if h.DCIDLength > 20 || h.SCIDLength > 20 {
		return h, fmt.Errorf("QUIC connection ID exceeds 20 bytes")
	}
	switch h.Type {
	case "retry":
		if len(r) <= 16 {
			return h, fmt.Errorf("truncated QUIC Retry token or integrity tag")
		}
		size := len(r) - 16
		h.TokenLength = &size
		return h, nil
	case "initial":
		size, ok := r.varint()
		if !ok {
			return h, fmt.Errorf("truncated QUIC Initial token length")
		}
		if _, ok := r.take(size); !ok {
			return h, fmt.Errorf("truncated QUIC Initial token")
		}
		n := int(size)
		h.TokenLength = &n
	}
	length, ok := r.varint()
	if !ok || length > uint64(len(r)) || length == 0 {
		return h, fmt.Errorf("invalid QUIC packet length")
	}
	h.pnOffset = len(data) - len(r)
	h.Length = h.pnOffset + int(length)
	return h, nil
}
