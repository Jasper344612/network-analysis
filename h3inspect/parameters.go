package h3inspect

import (
	"bytes"
	"encoding/binary"
	"fmt"
)

type TransportParameter struct {
	ID             uint64   `json:"id"`
	Length         int      `json:"length"`
	Value          []byte   `json:"value,omitempty"`
	Integer        *uint64  `json:"integer,omitempty"`
	Versions       []uint32 `json:"versions,omitempty"`
	GREASEVersions []uint32 `json:"grease_versions,omitempty"`
	GREASE         bool     `json:"grease,omitempty"`
}

func reserved(id uint64) bool { return id >= 27 && (id-27)%31 == 0 }

// ParseTransportParameters preserves the exact encoded value and order of all
// parameters, including unknown extensions. Known scalar values are decoded too.
func ParseTransportParameters(data []byte) ([]TransportParameter, error) {
	r := cursor(data)
	var params []TransportParameter
	for len(r) > 0 {
		id, ok := r.varint()
		n, valid := r.varint()
		value, complete := r.take(n)
		if !ok || !valid || !complete {
			return params, fmt.Errorf("truncated QUIC transport parameter")
		}
		p := TransportParameter{ID: id, Length: len(value), Value: bytes.Clone(value), GREASE: reserved(id)}
		switch id {
		case 1, 3, 4, 5, 6, 7, 8, 9, 10, 11, 14, 0x20, 0xff04de1b:
			r := cursor(value)
			if n, ok := r.varint(); ok && len(r) == 0 {
				p.Integer = &n
			}
		case 0x11: // version_information
			if len(value)%4 == 0 {
				for len(value) != 0 {
					version := binary.BigEndian.Uint32(value)
					p.Versions = append(p.Versions, version)
					if IsGREASEVersion(version) {
						p.GREASEVersions = append(p.GREASEVersions, version)
					}
					value = value[4:]
				}
			}
		}
		params = append(params, p)
	}
	return params, nil
}
