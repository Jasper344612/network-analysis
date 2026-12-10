package diff

import (
	"encoding/json"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/Jasper344612/network-analysis/timing"
)

func compareBaselines(left, right Profile, options Options, add func(string, any, any)) error {
	leftSingle, rightSingle := left.Baseline == nil, right.Baseline == nil
	if leftSingle {
		p, err := Aggregate([]Profile{left})
		if err != nil {
			return err
		}
		left = p
	}
	if rightSingle {
		p, err := Aggregate([]Profile{right})
		if err != nil {
			return err
		}
		right = p
	}
	a, b := left.Baseline, right.Baseline
	rate := func(path string, a, b Occurrence) {
		switch {
		case leftSingle:
			if a.Count > 0 && b.Count == 0 || a.Count == 0 && b.Rate == 1 {
				add(path, number(a.Rate), number(b.Rate))
			}
		case rightSingle:
			if b.Count > 0 && a.Count == 0 || b.Count == 0 && a.Rate == 1 {
				add(path, number(a.Rate), number(b.Rate))
			}
		default:
			if a.Rate != b.Rate {
				add(path, number(a.Rate), number(b.Rate))
			}
		}
	}
	outcomes := func(path string, a, b map[string]Occurrence) {
		for _, key := range sortedKeys(a, b) {
			if !baselineOutcomeAllowed(path, key, options) {
				continue
			}
			rate(path+"["+key+"].rate", a[key], b[key])
		}
	}
	stats := func(path string, a, b timing.Distribution, aSamples, bSamples int) {
		if leftSingle != rightSingle {
			sample, baseline := a, b
			if rightSingle {
				sample, baseline = b, a
			}
			if sample.Count == 0 || baseline.Count == 0 {
				// Optional metrics may be absent in a single run. Presence is
				// still compared when the baseline always observes the metric.
				if a.Count > 0 || b.Count > 0 {
					rate(path+".presence", occurrence(a.Count, aSamples), occurrence(b.Count, bSamples))
				}
				return
			}
			check := func(value, min, max float64) {
				bound := value
				switch {
				case value < min:
					bound = min
				case value > max:
					bound = max
				}
				if bound != value {
					x, y := number(value), number(bound)
					if rightSingle {
						x, y = y, x
					}
					add(path, x, y)
				}
			}
			check(sample.Min, baseline.Min, baseline.Max)
			if sample.Max != sample.Min && (sample.Min >= baseline.Min || sample.Max > baseline.Max) {
				check(sample.Max, baseline.Min, baseline.Max)
			}
			return
		}
		rate(path+".presence", occurrence(a.Count, aSamples), occurrence(b.Count, bSamples))
		if a.Count == 0 || b.Count == 0 {
			return
		}
		for _, item := range []struct {
			key  string
			a, b float64
		}{
			{"min", a.Min, b.Min}, {"p50", a.P50, b.P50}, {"p90", a.P90, b.P90},
			{"max", a.Max, b.Max}, {"mean", a.Mean, b.Mean},
		} {
			if item.a != item.b {
				add(path+"."+item.key, number(item.a), number(item.b))
			}
		}
	}
	outcomes("baseline.occurrences", a.Occurrences, b.Occurrences)
	if !options.DisableTiming {
		var x, y timing.AggregateProfile
		if a.Timing != nil {
			x = *a.Timing
		}
		if b.Timing != nil {
			y = *b.Timing
		}
		for _, key := range sortedKeys(x.Metrics, y.Metrics) {
			if !baselineMetricAllowed(key, options.Mode) {
				continue
			}
			stats("baseline.timing["+key+"]", x.Metrics[key], y.Metrics[key], x.Samples, y.Samples)
		}
	}
	if options.Mode == ModeExternal || options.Mode == ModeHandshake {
		return nil
	}
	for _, key := range sortedKeys(a.Probes, b.Probes) {
		path := "baseline.probes[" + key + "]"
		x, y := a.Probes[key], b.Probes[key]
		var xrate, yrate Occurrence
		if x != nil {
			xrate = x.Coverage
		}
		if y != nil {
			yrate = y.Coverage
		}
		rate(path+".coverage.rate", xrate, yrate)
		if x == nil || y == nil {
			continue
		}
		outcomes(path+".occurrences", x.Occurrences, y.Occurrences)
		if options.IncludeProbeTiming {
			stats(path+".first_byte_ns", x.FirstByteNS, y.FirstByteNS, x.ElapsedNS.Count, y.ElapsedNS.Count)
			stats(path+".elapsed_ns", x.ElapsedNS, y.ElapsedNS, x.ElapsedNS.Count, y.ElapsedNS.Count)
		}
	}
	return nil
}

func occurrence(count, total int) Occurrence {
	if total == 0 {
		return Occurrence{}
	}
	return Occurrence{Count: count, Rate: float64(count) / float64(total)}
}

func sortedKeys[V any](a, b map[string]V) []string {
	all := maps.Clone(a)
	if all == nil {
		all = make(map[string]V, len(b))
	}
	maps.Copy(all, b)
	return slices.Sorted(maps.Keys(all))
}

func number(v float64) json.Number {
	return json.Number(strconv.FormatFloat(v, 'g', -1, 64))
}

func baselineTimeValue(path string) bool {
	if strings.HasSuffix(path, ".presence") {
		return false
	}
	if tail, ok := strings.CutPrefix(path, "baseline.timing["); ok {
		metric, _, _ := strings.Cut(tail, "]")
		return strings.Contains(metric, "_ns") && !strings.HasSuffix(metric, ".count")
	}
	if strings.HasPrefix(path, "baseline.probes[") {
		_, metric, _ := strings.Cut(path, "].")
		return strings.HasPrefix(metric, "first_byte_ns") || strings.HasPrefix(metric, "elapsed_ns")
	}
	return false
}

func baselineOutcomeAllowed(path, key string, options Options) bool {
	if key == "timing.present" {
		return !options.DisableTiming
	}
	if options.Mode == ModeFull {
		return true
	}
	if path != "baseline.occurrences" {
		return options.Mode == ModeShallow && (key == "applied" || key == "observation_timeout" ||
			strings.HasPrefix(key, "alert.") || strings.HasPrefix(key, "close.") || strings.HasPrefix(key, "tcp_end."))
	}
	first, rest, _ := strings.Cut(key, ".")
	if first == "quic" {
		return strings.HasPrefix(rest, "core.")
	}
	if first == "h2" {
		return options.Mode == ModeShallow && strings.HasPrefix(rest, "akamai.")
	}
	if first != "tls" {
		return false
	}
	field, _, _ := strings.Cut(rest, ".")
	switch field {
	case "ja3", "ja4", "ja4s", "version":
		return true
	case "alpn":
		return options.Mode == ModeShallow || options.Mode == ModeHandshake
	case "decryption", "diagnostic":
		return options.Mode == ModeShallow
	case "plain_alert":
		return options.Mode == ModeExternal
	case "resumed", "hrr":
		return options.Mode != ModeShallow
	default:
		return false
	}
}

func baselineMetricAllowed(key string, mode Mode) bool {
	if mode == ModeFull {
		return true
	}
	first, fields, _ := strings.Cut(key, ".")
	if first == "quic" {
		return mode == ModeExternal && (strings.HasPrefix(fields, "udp_iat_ns.") || strings.HasPrefix(fields, "udp_lengths."))
	}
	field := first
	if first == "c2s" || first == "s2c" {
		field, _, _ = strings.Cut(fields, ".")
	}
	switch field {
	case "client_hello", "server_hello", "hello_retry_request", "second_client_hello":
		return true
	case "encrypted_flight", "client_finished", "server_finished", "tickets":
		return mode == ModeHandshake
	case "eof", "fin", "rst", "chunk_iat_ns", "record_iat_ns", "direction_runs", "initial_burst",
		"chunk_lengths", "record_chunks", "records_per_chunk", "whole_records_per_chunk", "encrypted_record_curve":
		return mode == ModeExternal
	default:
		return false
	}
}
