package timing

import "github.com/Jasper344612/network-analysis/tlsinspect"

const recordRampWindow = 16

// RecordSizeCurve uses only record headers. Its sizes include ciphertext
// overhead and can reflect application writes as well as TLS fragmentation.
type RecordSizeCurve struct {
	EncryptedRecordLengths []int        `json:"encrypted_record_lengths"`
	LengthDistribution     Distribution `json:"length_distribution"`
	FirstN                 int          `json:"first_n"`
	InitialIncreases       int          `json:"initial_increases"`
	InitialDecreases       int          `json:"initial_decreases"`
	LongestInitialRamp     int          `json:"longest_initial_ramp"`
	DynamicSizingObserved  bool         `json:"dynamic_sizing_observed"`
	FixedPayloadLimit      *int         `json:"fixed_payload_limit,omitempty"`
	LimitRecordCount       int          `json:"limit_record_count,omitempty"`
}

// EncryptedRecordCurve can also summarize older profiles using their records.
func EncryptedRecordCurve(records []tlsinspect.Record, version uint16) *RecordSizeCurve {
	s := new(RecordSizeCurve)
	protected := false
	for _, r := range records {
		if r.Incomplete {
			break
		}
		if r.Type == "application_data" || protected {
			s.EncryptedRecordLengths = append(s.EncryptedRecordLengths, r.Length)
		}
		if version != tlsinspect.VersionTLS13 && r.Type == "change_cipher_spec" {
			protected = true
		}
	}
	lengths := s.EncryptedRecordLengths
	if len(lengths) == 0 {
		return nil
	}
	s.LengthDistribution = summarizeInts(lengths)
	s.FirstN = min(recordRampWindow, len(lengths))
	s.LongestInitialRamp = 1
	ramp := 1
	for i := 1; i < s.FirstN; i++ {
		switch {
		case lengths[i] > lengths[i-1]:
			s.InitialIncreases++
			ramp++
		case lengths[i] < lengths[i-1]:
			s.InitialDecreases++
			ramp = 1
		}
		s.LongestInitialRamp = max(s.LongestInitialRamp, ramp)
	}
	s.DynamicSizingObserved = s.LongestInitialRamp >= 3
	// A repeated maximum near a full-sized 16384-byte TLS fragment is
	// evidence of a ceiling. The last short record does not hide it.
	limit := int(s.LengthDistribution.Max)
	if limit >= 16384 && limit <= 16384+256 {
		for _, n := range lengths {
			if n == limit {
				s.LimitRecordCount++
			}
		}
		if s.LimitRecordCount >= 2 {
			s.FixedPayloadLimit = &limit
		}
	}
	return s
}

// DynamicRecordSizing characterizes authenticated TLS 1.3 application records
// or TLS 1.2 records with an application outer type after CCS.
type DynamicRecordSizing struct {
	Pattern          string `json:"pattern"`
	InitialLengths   []int  `json:"initial_lengths"`
	RecordCount      int    `json:"record_count"`
	StartsSmall      bool   `json:"starts_small"`
	InitialIncreases int    `json:"initial_increases"`
	FullSizeRecords  int    `json:"full_size_records"`
}

func MeasureDynamicRecordSizing(d tlsinspect.Direction, version uint16) *DynamicRecordSizing {
	s := &DynamicRecordSizing{Pattern: "undetermined"}
	protected := false
	const smallLimit, fullSize, maxOverhead = 2048, 16384, 256
	var fullPrefix int
	for _, r := range d.Records {
		if r.Incomplete {
			break
		}
		protected = protected || version == tlsinspect.VersionTLS12 && r.Type == "change_cipher_spec"
		if r.Type != "application_data" || !(protected ||
			version == tlsinspect.VersionTLS13 && r.InnerType == "application_data" && r.Epoch == "application") {
			continue
		}
		s.RecordCount++
		full := r.Length >= fullSize && r.Length <= fullSize+maxOverhead
		if full {
			s.FullSizeRecords++
			if s.RecordCount == fullPrefix+1 {
				fullPrefix++
			}
		}
		if len(s.InitialLengths) < recordRampWindow {
			s.InitialLengths = append(s.InitialLengths, r.Length)
		}
	}
	if s.RecordCount == 0 {
		return nil
	}
	s.StartsSmall = s.InitialLengths[0] <= smallLimit
	for i := 1; i < len(s.InitialLengths); i++ {
		prev, next := s.InitialLengths[i-1], s.InitialLengths[i]
		if next < prev {
			break
		}
		if next > prev {
			s.InitialIncreases++
		}
	}
	switch {
	case s.StartsSmall && s.InitialIncreases >= 2:
		s.Pattern = "ramp-up"
	case fullPrefix >= 2 && s.InitialLengths[0] == s.InitialLengths[1]:
		s.Pattern = "fixed-limit"
	case s.StartsSmall && s.InitialIncreases == 1 && s.FullSizeRecords >= 2:
		s.Pattern = "small-then-fixed"
	}
	return s
}
