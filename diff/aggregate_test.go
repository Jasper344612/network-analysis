package diff

import (
	"slices"
	"strings"
	"testing"

	"github.com/Jasper344612/network-analysis/probe"
	"github.com/Jasper344612/network-analysis/timing"
	"github.com/Jasper344612/network-analysis/tlsinspect"
	"github.com/Jasper344612/network-analysis/wiretap"
)

func TestAggregateProfile(t *testing.T) {
	first, second := int64(2_000_000), int64(4_000_000)
	reaction := probe.Result{
		Role: probe.RoleClient, CaseID: "h2_server_invalid_settings", Phase: probe.PhaseH2, Applied: true,
		FirstByteNS: &first, ElapsedNS: 10_000_000, TCPEnd: "fin", Close: "fin",
		Alerts: []tlsinspect.Alert{{Level: 2, Code: 20}, {Level: 2, Code: 20}},
		H2:     &probe.H2Observation{PeerErrors: []probe.H2Error{{Type: "GOAWAY", Code: 1}}},
	}
	another := reaction
	another.FirstByteNS, another.ElapsedNS = &second, 30_000_000
	another.H2, another.Alerts = nil, nil
	silent := another
	silent.FirstByteNS, silent.ObservationTimeout = nil, true
	silent.Close, silent.TCPEnd, silent.ElapsedNS = "timeout", "unobserved", 50_000_000
	timed := func(gap int64) *timing.TimingProfile {
		p := timing.Inspect(wiretap.Trace{Events: []wiretap.Event{
			{Direction: wiretap.ClientToServer, Kind: "data", Data: []byte{1}},
			{Direction: wiretap.ClientToServer, Kind: "data", Data: []byte{2}, TimeNS: gap},
		}})
		return &p
	}
	profiles := []Profile{
		{Version: ProfileVersion, Timing: timed(5), Probes: []probe.Result{reaction, another}},
		{Version: ProfileVersion, Timing: timed(9), Probes: []probe.Result{silent}},
		{Version: ProfileVersion, Probes: []probe.Result{{Role: probe.RoleServer, CaseID: reaction.CaseID}}},
	}
	p, err := Aggregate(profiles)
	if err != nil {
		t.Fatal(err)
	}
	b := p.Baseline
	if b.Samples != 3 || b.Timing.Samples != 2 || b.Timing.Metrics["chunk_iat_ns.p50"].P50 != 7 {
		t.Fatalf("unexpected timing sample distribution: %+v", b)
	}
	c := b.Probes["client:"+reaction.CaseID]
	if len(b.Probes) != 2 || c.Coverage != (Occurrence{2, 2.0 / 3}) ||
		c.Occurrences["alert.2.20"] != (Occurrence{1, 0.5}) ||
		c.Occurrences["h2.peer.GOAWAY.1"] != (Occurrence{1, 0.5}) ||
		c.Occurrences["observation_timeout"] != (Occurrence{1, 0.5}) ||
		c.Occurrences["applied"] != (Occurrence{2, 1}) {
		t.Fatalf("unexpected coverage or occurrence: %+v", c)
	}
	if c.FirstByteNS.Count != 2 || c.FirstByteNS.P50 != 3_000_000 || c.ElapsedNS.Count != 3 ||
		c.ElapsedNS.Min != 10_000_000 || c.ElapsedNS.P90 != 46_000_000 || c.ElapsedNS.Max != 50_000_000 {
		t.Fatalf("unexpected probe distribution: %+v", c)
	}
	if _, err := Aggregate([]Profile{p}); err == nil {
		t.Fatal("aggregating a computed baseline would discard individual measurements")
	}
}

func TestCompareBaselineWithTolerance(t *testing.T) {
	profile := func(delay int64, close string) Profile {
		p := timing.Inspect(wiretap.Trace{Events: []wiretap.Event{
			{Direction: wiretap.ClientToServer, Kind: "data", Data: []byte{1}},
			{Direction: wiretap.ClientToServer, Kind: "data", Data: []byte{2}, TimeNS: delay},
		}})
		return Profile{
			Version: ProfileVersion, Timing: &p,
			Probes: []probe.Result{{Role: probe.RoleServer, CaseID: "idle_after_connect", ElapsedNS: delay, Close: close}},
		}
	}
	a, err := Aggregate([]Profile{profile(10_000_000, "fin"), profile(20_000_000, "timeout")})
	if err != nil {
		t.Fatal(err)
	}
	current := profile(24_000_000, "fin")
	for _, sides := range [][2]Profile{{a, current}, {current, a}} {
		r, err := Compare(sides[0], sides[1], Options{TimingToleranceMS: 5, IncludeProbeTiming: true})
		if err != nil || len(r.Differences) != 0 {
			t.Fatalf("allowed outcome and tolerable delay produced a difference: %+v, %v", r.Differences, err)
		}
		r, err = Compare(sides[0], sides[1], Options{TimingToleranceMS: 3, IncludeProbeTiming: true})
		if err != nil || !slices.ContainsFunc(r.Differences, func(d Difference) bool {
			return strings.Contains(d.Path, "elapsed_ns") && d.Kind == "timing"
		}) || !slices.ContainsFunc(r.Differences, func(d Difference) bool {
			return strings.Contains(d.Path, "chunk_iat_ns") && d.Section == sectionTiming
		}) {
			t.Fatalf("delay outside tolerance not reported: %+v, %v", r.Differences, err)
		}
	}
	current.Probes[0].Close = "rst"
	r, err := Compare(a, current, Options{DisableTiming: true})
	if err != nil || len(r.Differences) != 1 || !strings.Contains(r.Differences[0].Path, "close.rst") {
		t.Fatalf("unexpected new reaction comparison: %+v, %v", r.Differences, err)
	}
	b, err := Aggregate([]Profile{profile(10_000_000, "fin"), profile(20_000_000, "fin")})
	if err != nil {
		t.Fatal(err)
	}
	r, err = Compare(a, b, Options{IncludeProbeTiming: true})
	if err != nil || len(r.Differences) != 2 {
		t.Fatalf("expected two frequency differences: %+v, %v", r.Differences, err)
	}
}
