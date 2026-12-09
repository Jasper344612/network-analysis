package tlsinspect

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"fmt"
	"io"

	"github.com/andybalholm/brotli"
	"github.com/klauspost/compress/zstd"
)

const (
	newSessionTicket      = 4
	certificate           = 11
	compressedCertificate = 25
)

type DecryptionStatus string

const (
	DecryptionFull              DecryptionStatus = "full"
	DecryptionPartial           DecryptionStatus = "partial"
	DecryptionNoKeyLog          DecryptionStatus = "no_keylog"
	DecryptionTLS12Unsupported  DecryptionStatus = "tls12_unsupported"
	DecryptionCipherUnsupported DecryptionStatus = "cipher_unsupported"
	DecryptionUnknown           DecryptionStatus = "unknown"
)

type RecordLayer struct {
	CCSRecordIndices         []int          `json:"ccs_record_indices,omitempty"`
	OuterVersions            map[uint16]int `json:"outer_versions,omitempty"`
	MaxEncryptedRecordLength int            `json:"max_encrypted_record_length"`
	InnerPadding             *PaddingStats  `json:"inner_padding,omitempty"`
	TicketCount              int            `json:"ticket_count"`
}

type PaddingStats struct {
	Count int     `json:"count"`
	Min   int     `json:"min"`
	Max   int     `json:"max"`
	Total int64   `json:"total"`
	Mean  float64 `json:"mean"`
}

func summarizeRecordLayer(records []Record) *RecordLayer {
	layer := &RecordLayer{OuterVersions: make(map[uint16]int)}
	for i, r := range records {
		layer.OuterVersions[r.Version]++
		if r.Type == "change_cipher_spec" {
			layer.CCSRecordIndices = append(layer.CCSRecordIndices, i)
		}
		if r.Type != "application_data" {
			continue
		}
		layer.MaxEncryptedRecordLength = max(layer.MaxEncryptedRecordLength, r.Length)
		if r.InnerType == "" {
			continue
		}
		if layer.InnerPadding == nil {
			layer.InnerPadding = &PaddingStats{Min: r.InnerPadding}
		}
		padding := layer.InnerPadding
		padding.Count++
		padding.Min = min(padding.Min, r.InnerPadding)
		padding.Max = max(padding.Max, r.InnerPadding)
		padding.Total += int64(r.InnerPadding)
	}
	if padding := layer.InnerPadding; padding != nil {
		padding.Mean = float64(padding.Total) / float64(padding.Count)
	}
	return layer
}

func (d *Direction) checkDecryption() {
	if len(d.Diagnostics) != 0 {
		d.DecryptionStatus = DecryptionPartial
		return
	}
	for _, r := range d.Records {
		if r.Incomplete || r.Epoch != "" && r.Error != "" || r.Type == "application_data" && r.InnerType == "" {
			d.DecryptionStatus = DecryptionPartial
			return
		}
	}
}

type Certificate struct {
	ChainLength        *int    `json:"chain_length,omitempty"`
	CompressionID      *uint16 `json:"compression_id,omitempty"`
	Compression        string  `json:"compression,omitempty"`
	UncompressedLength int     `json:"uncompressed_length,omitempty"`
}

func (r *reader) num24() int {
	if b := r.take(3); b != nil {
		return int(b[0])<<16 | int(b[1])<<8 | int(b[2])
	}
	return 0
}

func describeCertificate(typ uint8, body []byte) (*Certificate, error) {
	c := &Certificate{}
	if typ == compressedCertificate {
		r := reader{b: body}
		algorithm, size := r.num16(), r.num24()
		compressed := r.take(r.num24())
		if !r.done() || len(compressed) == 0 {
			return c, fmt.Errorf("invalid CompressedCertificate vector")
		}
		c.CompressionID, c.UncompressedLength = &algorithm, size
		var stream io.Reader
		input := bytes.NewReader(compressed)
		switch algorithm {
		case 1:
			c.Compression = "zlib"
			z, err := zlib.NewReader(input)
			if err != nil {
				return c, err
			}
			defer z.Close()
			stream = z
		case 2:
			c.Compression = "brotli"
			stream = brotli.NewReader(input)
		case 3:
			c.Compression = "zstd"
			// TLS limits the expanded Certificate message to a uint24 length.
			z, err := zstd.NewReader(input, zstd.WithDecoderConcurrency(1), zstd.WithDecoderMaxMemory(16<<20))
			if err != nil {
				return c, err
			}
			defer z.Close()
			stream = z
		default:
			c.Compression = fmt.Sprintf("unknown_%d", algorithm)
			return c, fmt.Errorf("unsupported certificate compression %d", algorithm)
		}
		var err error
		body, err = io.ReadAll(io.LimitReader(stream, int64(size)+1))
		if err != nil {
			return c, err
		}
		if len(body) != size {
			return c, fmt.Errorf("expanded Certificate length %d, expected %d", len(body), size)
		}
	}
	r := reader{b: body}
	r.vec8() // certificate_request_context
	chain := reader{b: r.take(r.num24())}
	count := 0
	for len(chain.b) > 0 && !chain.bad {
		if len(chain.take(chain.num24())) == 0 {
			return c, fmt.Errorf("empty Certificate entry")
		}
		chain.vec16() // Per-certificate extensions.
		count++
	}
	if !r.done() || !chain.done() {
		return c, fmt.Errorf("invalid Certificate chain vector")
	}
	c.ChainLength = &count
	return c, nil
}

func describeTicket(body []byte) (*uint32, error) {
	r := reader{b: body}
	fixed := r.take(8) // lifetime and age_add
	r.vec8()           // ticket_nonce
	ticket := r.vec16()
	r.vec16() // extensions
	if !r.done() || len(ticket) == 0 {
		return nil, fmt.Errorf("invalid NewSessionTicket vector")
	}
	lifetime := binary.BigEndian.Uint32(fixed)
	return &lifetime, nil
}
