package diff

import (
	"math"
	"reflect"
	"testing"

	"github.com/Jasper344612/network-analysis/h2inspect"
	"github.com/Jasper344612/network-analysis/tlsinspect"
)

func TestDistributionVerdicts(t *testing.T) {
	ref := &Baseline{Samples: 8, ValueCounts: map[string]map[string]int{
		"same": {"a": 8}, "differs": {"a": 8}, "ref-fixed": {"a": 8},
		"mimic-fixed": {"a": 4, "b": 4}, "dist-differs": {"a": 7, "b": 1},
		"undetected": {"a": 4, "b": 4}, "visible-on-ref": {"a": 8},
	}}
	mimic := &Baseline{Samples: 8, ValueCounts: map[string]map[string]int{
		"same": {"a": 8}, "differs": {"b": 8}, "ref-fixed": {"a": 4, "b": 4},
		"mimic-fixed": {"a": 8}, "dist-differs": {"c": 7, "d": 1},
		"undetected": {"a": 4, "b": 4},
	}}
	got, err := CompareDistributions(ref, mimic)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Fields) != 6 || got.TestedFields != 2 || got.Threshold != .005 ||
		!reflect.DeepEqual(got.UncomparedFields, []string{"visible-on-ref"}) {
		t.Fatalf("unexpected coverage or threshold: %+v", got)
	}
	for _, row := range got.Fields {
		if row.Verdict != Verdict(row.Field) || got.Counts[row.Verdict] != 1 {
			t.Fatalf("incorrect verdict: %+v", row)
		}
		switch row.Verdict {
		case DistDiffers:
			if row.Method != "exact" || row.Permutations != 12870 || *row.TVD != 1 || math.Abs(*row.PValue-4.0/12870) > 1e-12 {
				t.Fatalf("incorrect exact permutation result: %+v (p=%g)", row, *row.PValue)
			}
		case Undetected:
			if *row.PValue != 1 || *row.TVD != 0 {
				t.Fatalf("identical distributions: %+v", row)
			}
		default:
			if row.PValue != nil || row.TVD != nil {
				t.Fatalf("unneeded permutation for a constant field: %+v", row)
			}
		}
	}
}

func TestMonteCarloDeterministicUnequalSizes(t *testing.T) {
	a := &Baseline{Samples: 18, ValueCounts: map[string]map[string]int{"x": {"a": 12, "b": 6}}}
	b := &Baseline{Samples: 22, ValueCounts: map[string]map[string]int{"x": {"b": 4, "c": 18}}}
	first, err := CompareDistributions(a, b)
	if err != nil {
		t.Fatal(err)
	}
	next, err := CompareDistributions(a, b)
	reverse, reverseErr := CompareDistributions(b, a)
	row := first.Fields[0]
	if err != nil || reverseErr != nil || !reflect.DeepEqual(first, next) ||
		*row.PValue != *reverse.Fields[0].PValue || row.Method != "monte-carlo" ||
		row.Permutations < 50000 || *row.PValue <= 0 || row.Verdict != DistDiffers ||
		math.Abs(*row.TVD-18.0/22) > 1e-12 {
		t.Fatalf("unexpected deterministic estimate: %+v (p=%g, tvd=%g), errors %v %v", row, *row.PValue, *row.TVD, err, reverseErr)
	}
}

func orderSample(names ...string) Profile {
	headers := []h2inspect.Header{{Name: ":method", Value: "GET"}}
	for _, name := range names {
		headers = append(headers, h2inspect.Header{Name: name})
	}
	return Profile{Version: ProfileVersion, H2: &h2inspect.Profile{ClientToServer: h2inspect.Direction{
		Preface: true, Frames: []h2inspect.Frame{{Type: "HEADERS", StreamID: 1, Headers: headers}},
	}}}
}

func TestAggregateDistributionAndOddEvenSelfCheck(t *testing.T) {
	a, b := orderSample("accept", "user-agent"), orderSample("user-agent", "accept")
	samples := []Profile{a, a, b, b, a}
	baseline, err := Aggregate(samples)
	if err != nil {
		t.Fatal(err)
	}
	field := "h2.c2s.regular_header_order"
	want := map[string]int{`[["accept","user-agent"]]`: 3, `[["user-agent","accept"]]`: 2}
	if !reflect.DeepEqual(baseline.Baseline.ValueCounts[field], want) {
		t.Fatalf("wire orders missing from old raw profiles: %v", baseline.Baseline.ValueCounts)
	}
	report, err := SelfCheck(samples)
	if err != nil || !report.Passed || report.RefSamples != 3 || report.MimicSamples != 2 || report.Counts[Undetected] != 1 {
		t.Fatalf("negative control rejected: %+v, %v", report, err)
	}
	report, err = SelfCheck([]Profile{a, b, a, b})
	if err != nil || report.Passed || report.Counts[Differs] != 1 {
		t.Fatalf("control with alternating fixed values passed: %+v, %v", report, err)
	}
	report, err = SelfCheck([]Profile{a, a, a, b})
	if err != nil || report.Passed || report.Counts[RefFixed] != 1 {
		t.Fatalf("control with one fixed half passed: %+v, %v", report, err)
	}
	if _, err := SelfCheck([]Profile{a}); err == nil {
		t.Fatal("self-check accepted one sample")
	}
	if _, err := CompareDistributions(&Baseline{Samples: 8}, baseline.Baseline); err == nil {
		t.Fatal("legacy aggregate without value_counts silently passed")
	}
	legacy := Profile{Version: ProfileVersion, Baseline: &Baseline{Samples: 8}}
	if _, err := Compare(legacy, baseline, Options{}); err != nil {
		t.Fatalf("normal diff must accept old aggregates: %v", err)
	}
}

func TestAggregateTLSDistributions(t *testing.T) {
	p := Profile{Version: ProfileVersion, TLS: &tlsinspect.Profile{ClientToServer: tlsinspect.Direction{
		Handshakes: []tlsinspect.Handshake{{Type: "client_hello", Hello: &tlsinspect.Hello{
			Extensions:  []tlsinspect.Extension{{ID: 0x7a7a}, {ID: 0xfe0d, Length: 241}},
			GREASESlots: []string{"extensions[0]"},
		}}},
		Records: []tlsinspect.Record{{Length: 256}, {Length: 1240}, {Length: 9000, Incomplete: true}},
	}}}
	got, err := Aggregate([]Profile{p})
	if err != nil {
		t.Fatal(err)
	}
	for name, value := range map[string]string{
		"extension_order": "[2570,65037]", "grease_slots": `["extensions[0]"]`,
		"ech_lengths": "[241]", "record_lengths": "[256,1240]",
	} {
		if got.Baseline.ValueCounts["tls.c2s."+name][value] != 1 {
			t.Errorf("%s missing %s: %v", name, value, got.Baseline.ValueCounts)
		}
	}
}
