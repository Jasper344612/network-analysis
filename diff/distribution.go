package diff

import (
	"fmt"
	"math/rand/v2"
)

type Verdict string

const (
	Same        Verdict = "same"
	Differs     Verdict = "differs"
	RefFixed    Verdict = "ref-fixed"
	MimicFixed  Verdict = "mimic-fixed"
	DistDiffers Verdict = "dist-differs"
	Undetected  Verdict = "undetected"

	distributionAlpha = 0.01
	permutationLimit  = 50000
)

type FieldDistribution struct {
	Field        string         `json:"field"`
	RefSamples   int            `json:"ref_samples"`
	MimicSamples int            `json:"mimic_samples"`
	Verdict      Verdict        `json:"verdict"`
	RefCounts    map[string]int `json:"ref_counts"`
	MimicCounts  map[string]int `json:"mimic_counts"`
	PValue       *float64       `json:"p_value,omitempty"`
	TVD          *float64       `json:"tvd,omitempty"`
	Method       string         `json:"method,omitempty"`
	Permutations int            `json:"permutations,omitempty"`
}

type DistributionReport struct {
	RefSamples       int                 `json:"ref_samples"`
	MimicSamples     int                 `json:"mimic_samples"`
	TestedFields     int                 `json:"tested_fields"`
	Threshold        float64             `json:"threshold,omitempty"`
	Counts           map[Verdict]int     `json:"counts"`
	Fields           []FieldDistribution `json:"fields"`
	UncomparedFields []string            `json:"uncompared_fields,omitempty"`
}

type SelfCheckReport struct {
	Passed bool `json:"passed"`
	DistributionReport
}

// CompareSampleDistributions gives each profile one observation per available field.
func CompareSampleDistributions(ref, mimic []Profile) (DistributionReport, error) {
	a, err := Aggregate(ref)
	if err != nil {
		return DistributionReport{}, fmt.Errorf("reference: %w", err)
	}
	b, err := Aggregate(mimic)
	if err != nil {
		return DistributionReport{}, fmt.Errorf("mimic: %w", err)
	}
	return CompareDistributions(a.Baseline, b.Baseline)
}

// SelfCheck compares the odd and even observations in original collection order.
func SelfCheck(samples []Profile) (SelfCheckReport, error) {
	if len(samples) < 2 {
		return SelfCheckReport{}, fmt.Errorf("self-check needs at least two unaggregated profiles")
	}
	halves := [2][]Profile{}
	for i, p := range samples {
		halves[i%2] = append(halves[i%2], p)
	}
	report, err := CompareSampleDistributions(halves[0], halves[1])
	if err != nil {
		return SelfCheckReport{}, err
	}
	return SelfCheckReport{
		Passed:             report.Counts[Differs]+report.Counts[RefFixed]+report.Counts[MimicFixed]+report.Counts[DistDiffers] == 0,
		DistributionReport: report,
	}, nil
}

// CompareDistributions compares stored frequency tables. Suitably observed
// subsets can participate, while fields visible on only one side are listed.
func CompareDistributions(ref, mimic *Baseline) (DistributionReport, error) {
	return compareDistributions(ref, mimic, func(string) bool { return true })
}

func compareDistributions(ref, mimic *Baseline, allow func(string) bool) (DistributionReport, error) {
	var report DistributionReport
	if ref == nil || mimic == nil || len(ref.ValueCounts) == 0 || len(mimic.ValueCounts) == 0 {
		return report, fmt.Errorf("distribution comparison needs two baselines with value_counts (aggregate the original profiles)")
	}
	report.RefSamples, report.MimicSamples = ref.Samples, mimic.Samples
	report.Counts = map[Verdict]int{Same: 0, Differs: 0, RefFixed: 0, MimicFixed: 0, DistDiffers: 0, Undetected: 0}
	for _, field := range sortedKeys(ref.ValueCounts, mimic.ValueCounts) {
		if !allow(field) {
			continue
		}
		a, b := ref.ValueCounts[field], mimic.ValueCounts[field]
		n, okA := frequencyTotal(a, ref.Samples)
		m, okB := frequencyTotal(b, mimic.Samples)
		if !okA || !okB {
			return report, fmt.Errorf("invalid value_counts for %q", field)
		}
		if n == 0 || m == 0 {
			report.UncomparedFields = append(report.UncomparedFields, field)
			continue
		}
		row := FieldDistribution{Field: field, RefSamples: n, MimicSamples: m, RefCounts: a, MimicCounts: b}
		switch {
		case len(a) == 1 && len(b) == 1:
			row.Verdict = Differs
			for value := range a {
				if b[value] != 0 {
					row.Verdict = Same
				}
			}
		case len(a) == 1:
			row.Verdict = RefFixed
		case len(b) == 1:
			row.Verdict = MimicFixed
		default:
			report.TestedFields++
		}
		report.Fields = append(report.Fields, row)
	}
	if len(report.Fields) == 0 {
		return report, fmt.Errorf("distribution comparison has no jointly observed fields")
	}
	if report.TestedFields > 0 {
		report.Threshold = distributionAlpha / float64(report.TestedFields)
	}
	for i := range report.Fields {
		row := &report.Fields[i]
		if row.Verdict == "" {
			// The plus-one Monte Carlo estimate must be able to reach the
			// corrected threshold even when many fields participate.
			draws := max(permutationLimit, 200*report.TestedFields)
			p, tvd, method, permutations := permutationTVD(row.RefCounts, row.MimicCounts, row.RefSamples, row.MimicSamples, draws)
			row.PValue, row.TVD, row.Method, row.Permutations = &p, &tvd, method, permutations
			row.Verdict = Undetected
			if p <= report.Threshold {
				row.Verdict = DistDiffers
			}
		}
		report.Counts[row.Verdict]++
	}
	return report, nil
}

func frequencyTotal(counts map[string]int, samples int) (int, bool) {
	// Bound products in the integer TVD statistic and reject bad input tables.
	if samples < 1 || samples > 1<<30 {
		return 0, false
	}
	total := 0
	for _, count := range counts {
		if count <= 0 || count > samples-total {
			return 0, false
		}
		total += count
	}
	return total, true
}

func permutationTVD(a, b map[string]int, n, m, draws int) (p, tvd float64, method string, permutations int) {
	if n > m {
		a, b, n, m = b, a, m, n
	}
	values := sortedKeys(a, b)
	pool := make([]int, 0, n+m)
	totals, counts := make([]int, len(values)), make([]int, len(values))
	for i, v := range values {
		totals[i], counts[i] = a[v]+b[v], a[v]
		for range totals[i] {
			pool = append(pool, i)
		}
	}
	// All assignments have the same denominator. Integer scores give exact
	// ties, including under unequal sample sizes.
	score := func() int64 {
		var s int64
		for i, total := range totals {
			delta := int64(counts[i])*int64(n+m) - int64(total)*int64(n)
			s += max(delta, -delta)
		}
		return s
	}
	observed := score()
	tvd = float64(observed) / (2 * float64(n) * float64(m))
	extreme := 0
	clear(counts)
	if exact := boundedChoose(n+m, n); exact <= permutationLimit {
		var enumerate func(int, int)
		enumerate = func(start, remaining int) {
			if remaining == 0 {
				if score() >= observed {
					extreme++
				}
				return
			}
			for i := start; i <= len(pool)-remaining; i++ {
				counts[pool[i]]++
				enumerate(i+1, remaining-1)
				counts[pool[i]]--
			}
		}
		enumerate(0, n)
		return float64(extreme) / float64(exact), tvd, "exact", exact
	}

	rng := rand.New(rand.NewPCG(1, 2))
	for i := 0; i < draws; i++ {
		clear(counts)
		// A partial Fisher–Yates shuffle samples the smaller group uniformly.
		for j := 0; j < n; j++ {
			k := j + rng.IntN(len(pool)-j)
			pool[j], pool[k] = pool[k], pool[j]
			counts[pool[j]]++
		}
		if score() >= observed {
			extreme++
		}
	}
	return float64(extreme+1) / float64(draws+1), tvd, "monte-carlo", draws
}

func boundedChoose(n, k int) int {
	count := int64(1)
	for i := 1; i <= k; i++ {
		count = count * int64(n-i+1) / int64(i)
		if count > permutationLimit {
			return permutationLimit + 1
		}
	}
	return int(count)
}
