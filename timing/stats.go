package timing

import (
	"fmt"
	"math"
	"slices"
)

type Distribution struct {
	Count int     `json:"count"`
	Min   float64 `json:"min"`
	P50   float64 `json:"p50"`
	P90   float64 `json:"p90"`
	Max   float64 `json:"max"`
	Mean  float64 `json:"mean"`
}

// Summarize computes a distribution for already measured samples.
func Summarize(values []float64) Distribution { return summarize(slices.Clone(values)) }

func summarize(values []float64) Distribution {
	if len(values) == 0 {
		return Distribution{}
	}
	slices.Sort(values)
	var sum float64
	for _, value := range values {
		sum += value
	}
	percentile := func(q float64) float64 {
		position := q * float64(len(values)-1)
		lo, hi := int(math.Floor(position)), int(math.Ceil(position))
		return values[lo] + (position-float64(lo))*(values[hi]-values[lo])
	}
	return Distribution{
		Count: len(values), Min: values[0], P50: percentile(.5), P90: percentile(.9),
		Max: values[len(values)-1], Mean: sum / float64(len(values)),
	}
}

func summarizeInts(values []int) Distribution {
	numbers := make([]float64, len(values))
	for i, value := range values {
		numbers[i] = float64(value)
	}
	return summarize(numbers)
}

func iat(times []int64) Distribution {
	if len(times) < 2 {
		return Distribution{}
	}
	times = slices.Clone(times)
	slices.Sort(times)
	intervals := make([]float64, 0, len(times)-1)
	for i := 1; i < len(times); i++ {
		intervals = append(intervals, float64(times[i]-times[i-1]))
	}
	return summarize(intervals)
}

type AggregateProfile struct {
	Samples int                     `json:"samples"`
	Metrics map[string]Distribution `json:"metrics"`
}

// Aggregate gives each trace one vote per metric. Missing milestones and
// empty distributions contribute no value. Count is the number of samples
// with a value, and Min/Max give the range across those samples.
func Aggregate(profiles []TimingProfile) AggregateProfile {
	result := AggregateProfile{Samples: len(profiles), Metrics: make(map[string]Distribution)}
	vectors := make(map[string][]float64)
	for _, p := range profiles {
		for name, value := range sampleMetrics(p) {
			vectors[name] = append(vectors[name], value)
		}
	}
	for name, values := range vectors {
		result.Metrics[name] = summarize(values)
	}
	return result
}

func sampleMetrics(p TimingProfile) map[string]float64 {
	values := make(map[string]float64)
	add := func(name string, d Distribution) {
		values[name+".count"] = float64(d.Count)
		if d.Count > 0 {
			values[name+".min"], values[name+".max"] = d.Min, d.Max
			values[name+".p50"], values[name+".p90"], values[name+".mean"] = d.P50, d.P90, d.Mean
		}
	}
	s := p.TrafficShape
	add("chunk_iat_ns", s.ChunkIATNS)
	add("record_iat_ns", s.RecordIATNS)
	add("frame_iat_ns", s.FrameIATNS)
	values["direction_runs.count"] = float64(len(s.DirectionRuns))
	for i, run := range s.DirectionRuns {
		prefix := fmt.Sprintf("direction_runs.%d.%s", i, run.Direction)
		values[prefix+".bytes"], values[prefix+".chunks"] = float64(run.Bytes), float64(run.Chunks)
	}
	if burst := s.InitialBurst; burst != nil {
		prefix := "initial_burst." + string(burst.Direction)
		values[prefix+".bytes"], values[prefix+".chunks"] = float64(burst.Bytes), float64(burst.Chunks)
	}
	for dir, shape := range s.Directions {
		prefix := string(dir) + "."
		add(prefix+"chunk_lengths", shape.ChunkLengths)
		add(prefix+"chunk_iat_ns", shape.ChunkIATNS)
		add(prefix+"record_iat_ns", shape.RecordIATNS)
		add(prefix+"frame_iat_ns", shape.FrameIATNS)
		if sizing := shape.DynamicRecordSizing; sizing != nil {
			values[prefix+"dynamic_record_sizing.initial_increases"] = float64(sizing.InitialIncreases)
			values[prefix+"dynamic_record_sizing.full_size_records"] = float64(sizing.FullSizeRecords)
		}
		if curve := shape.EncryptedRecordCurve; curve != nil {
			add(prefix+"encrypted_record_curve.lengths", curve.LengthDistribution)
			values[prefix+"encrypted_record_curve.initial_increases"] = float64(curve.InitialIncreases)
			values[prefix+"encrypted_record_curve.limit_record_count"] = float64(curve.LimitRecordCount)
		}
	}
	for dir, d := range p.Directions {
		prefix := string(dir) + "."
		if flight := d.HandshakeFlightCoalescing; flight != nil && len(flight.FirstAppDataChunks) != 0 {
			values[prefix+"handshake_flight_coalescing.chunk_count"] = float64(flight.ChunkCount)
		}
		add(prefix+"record_chunks", summarizeInts(d.RecordChunks))
		add(prefix+"records_per_chunk", summarizeInts(d.RecordsPerChunk))
		add(prefix+"whole_records_per_chunk", summarizeInts(d.WholeRecordsPerChunk))
		add(prefix+"handshake_records", summarizeInts(d.HandshakeRecords))
		add(prefix+"handshakes_per_record", summarizeInts(d.HandshakesPerRecord))
		for name, t := range d.Milestones {
			values[prefix+name+".first_seen_ns"] = float64(t.FirstSeenNS)
			values[prefix+name+".complete_ns"] = float64(t.CompleteNS)
		}
		for i, ticket := range d.Tickets {
			values[fmt.Sprintf("%stickets.%d.complete_ns", prefix, i)] = float64(ticket.Time.CompleteNS)
		}
	}
	closures := make(map[string][]float64)
	for _, link := range p.AlertToClose {
		key := fmt.Sprintf("alert_to_close.%s.%d.%s.%s.delay_ns", link.AlertDirection, link.AlertCode, link.CloseDirection, link.CloseKind)
		closures[key] = append(closures[key], float64(link.DelayNS))
	}
	for key, samples := range closures {
		add(key, summarize(samples))
	}
	return values
}

// SummarizeNS computes the standard distribution of nanosecond measurements.
func SummarizeNS(values []int64) Distribution {
	numbers := make([]float64, len(values))
	for i, value := range values {
		numbers[i] = float64(value)
	}
	return summarize(numbers)
}

// SummarizeLengths computes the distribution of wire byte counts.
func SummarizeLengths(values []int) Distribution { return summarizeInts(values) }

// SummarizeIAT summarizes gaps between relative timestamps in nanoseconds.
func SummarizeIAT(times []int64) Distribution { return iat(times) }
