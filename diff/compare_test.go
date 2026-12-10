package diff

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/Jasper344612/network-analysis/h2inspect"
	"github.com/Jasper344612/network-analysis/probe"
	"github.com/Jasper344612/network-analysis/timing"
	"github.com/Jasper344612/network-analysis/tlsinspect"
	"github.com/Jasper344612/network-analysis/wiretap"
)

func TestCompareGREASESlots(t *testing.T) {
	makeProfile := func(grease uint16, value byte) (Profile, *tlsinspect.Hello) {
		h := &tlsinspect.Hello{
			Random: []byte{value}, SessionID: []byte{value}, SessionIDLength: 1,
			CipherSuites: []uint16{grease, 0x1301},
			Extensions: []tlsinspect.Extension{
				{ID: grease, Name: "GREASE", Length: 1},
				{ID: 51, Name: "key_share", Length: 12},
			},
			GREASESlots:     []string{"cipher_suites[0]", "extensions[0]", "key_shares[0]"},
			SupportedGroups: []uint16{grease, 29},
			KeyShares: []tlsinspect.KeyShare{
				{Group: grease, PublicKey: []byte{value}, KeyLength: 1},
				{Group: 29, PublicKey: []byte{value}, KeyLength: 1},
			},
		}
		p := Profile{
			Version: ProfileVersion,
			TLS: &tlsinspect.Profile{ClientToServer: tlsinspect.Direction{
				Handshakes: []tlsinspect.Handshake{{Type: "client_hello", Hello: h}},
			}},
			Probes: []probe.Result{{Name: "idle_timeout", Close: "timeout", ElapsedNS: int64(value)}},
		}
		return p, h
	}
	left, original := makeProfile(0x1a1a, 1)
	right, changed := makeProfile(0xfafa, 2)
	report, err := Compare(left, right, Options{})
	if err != nil || len(report.Differences) != 0 {
		t.Fatalf("expected identical behavior: %+v, %v", report.Differences, err)
	}
	if original.CipherSuites[0] != 0x1a1a || original.KeyShares[1].PublicKey[0] != 1 {
		t.Fatal("canonicalization mutated the input")
	}
	changed.CipherSuites[0], changed.CipherSuites[1] = changed.CipherSuites[1], changed.CipherSuites[0]
	changed.GREASESlots[0] = "cipher_suites[1]"
	report, err = Compare(left, right, Options{IncludeProbeTiming: true})
	if err != nil || len(report.Differences) != 3 {
		t.Fatalf("expected GREASE order and probe timing differences: %+v, %v", report.Differences, err)
	}
}

func TestCompareProbesAlignsRoleAndCaseID(t *testing.T) {
	result := func(role, id, close string) probe.Result {
		return probe.Result{Role: role, CaseID: id, Close: close}
	}
	left := Profile{Probes: []probe.Result{
		result(probe.RoleServer, "first", "fin"),
		result(probe.RoleClient, "shared", "rst"),
		result(probe.RoleServer, "shared", "timeout"),
		result(probe.RoleServer, "last", "fin"),
	}}
	right := Profile{Probes: []probe.Result{
		result(probe.RoleServer, "last", "fin"),
		result(probe.RoleServer, "shared", "fin"),
		result(probe.RoleClient, "shared", "rst"),
	}}
	report, err := Compare(left, right, Options{})
	if err != nil {
		t.Fatal(err)
	}
	got := report.Differences
	if len(got) != 2 || got[0].Path != "probes[server:first]" || got[0].Right != nil ||
		got[1].Path != "probes[server:shared].close" || got[1].Left != "timeout" || got[1].Right != "fin" {
		t.Fatalf("probe cases shifted or crossed roles: %+v", got)
	}
	legacy := Profile{Probes: []probe.Result{{Name: "last", Close: "fin"}}}
	report, err = Compare(legacy, Profile{Probes: right.Probes[:1]}, Options{})
	if err != nil || len(report.Differences) != 0 {
		t.Fatalf("legacy probe names no longer correlate: %+v, %v", report.Differences, err)
	}
}

func TestTimingToleranceAndSections(t *testing.T) {
	dir := wiretap.ClientToServer
	makeProfile := func(gap int64, frameComplete int64, size int, ja4 string) Profile {
		t := timing.Inspect(wiretap.Trace{Events: []wiretap.Event{
			{Direction: dir, Kind: "data", Data: make([]byte, size)},
			{Direction: dir, Kind: "data", Data: []byte{1}, TimeNS: gap},
			{Direction: dir, Kind: "eof", TimeNS: gap},
		}})
		return Profile{
			TLS: &tlsinspect.Profile{JA4: ja4},
			H2: &h2inspect.Profile{ClientToServer: h2inspect.Direction{
				Frames: []h2inspect.Frame{{Type: "SETTINGS", CompleteNS: &frameComplete}},
			}},
			Timing: &t,
		}
	}
	left := makeProfile(10_000_000, 1_000_000, 1, "left")
	right := makeProfile(14_000_000, 8_000_000, 2, "right")
	report, err := Compare(left, right, Options{TimingToleranceMS: 4})
	if err != nil || !report.StructuredTiming {
		t.Fatalf("timing should be enabled by default: %+v, %v", report, err)
	}
	seen := make(map[string]Difference)
	for _, change := range report.Differences {
		seen[change.Path] = change
		if strings.Contains(change.Path, "_iat_ns") || strings.Contains(change.Path, ".eof.") {
			t.Fatalf("within-tolerance timing produced a difference: %+v", change)
		}
	}
	if seen["h2.c2s.frames[0].complete_ns"].Kind != "timing" ||
		seen["tls.ja4"].Kind != "deterministic" ||
		seen["timing.traffic_shape.directions.c2s.chunk_lengths.max"].Section != sectionShape {
		t.Fatalf("incorrect difference categories: %+v", seen)
	}
	md := report.Markdown("left", "right")
	if !strings.Contains(md, "4 ms") || !strings.Contains(md, "HTTP/2 帧时序与 ACK 延迟") || !strings.Contains(md, "流量形态与到达间隔") {
		t.Fatalf("missing report sections: %s", md)
	}
	data, err := json.Marshal(report)
	if err != nil || !bytes.Contains(data, []byte(`"sections"`)) || !bytes.Contains(data, []byte(`"timing_tolerance_ms":4`)) {
		t.Fatalf("missing structured JSON report: %s, %v", data, err)
	}
	report, err = Compare(left, right, Options{DisableTiming: true})
	if err != nil || len(report.Differences) != 1 || report.Differences[0].Path != "tls.ja4" {
		t.Fatalf("disable timing reported capture differences: %+v, %v", report, err)
	}
	// The IAT sample count stays exact, even with a positive time tolerance.
	right.Timing.TrafficShape.ChunkIATNS.Count++
	report, err = Compare(left, right, Options{TimingToleranceMS: 4})
	if err != nil || !slices.ContainsFunc(report.Differences, func(d Difference) bool {
		return d.Path == "timing.traffic_shape.chunk_iat_ns.count"
	}) {
		t.Fatalf("timing tolerance hid an IAT sample-count change: %+v, %v", report, err)
	}
}

func TestMissingKeysAreVisibilityDifferences(t *testing.T) {
	dir := wiretap.ClientToServer
	visible, opaque := timing.Inspect(wiretap.Trace{}), timing.Inspect(wiretap.Trace{})
	visible.Directions[dir].Mark("client_finished", timing.Observation{CompleteNS: 10})
	left := Profile{TLS: &tlsinspect.Profile{
		DecryptionStatus: tlsinspect.DecryptionFull, NegotiatedALPN: "h2",
		ClientToServer: tlsinspect.Direction{
			DecryptionStatus: tlsinspect.DecryptionFull,
			Handshakes:       []tlsinspect.Handshake{{Type: "finished", Epoch: "handshake"}},
		},
	}, Timing: &visible, H2: &h2inspect.Profile{}}
	right := Profile{TLS: &tlsinspect.Profile{
		DecryptionStatus: tlsinspect.DecryptionNoKeyLog,
		ClientToServer:   tlsinspect.Direction{DecryptionStatus: tlsinspect.DecryptionNoKeyLog},
	}, Timing: &opaque}
	report, err := Compare(left, right, Options{})
	if err != nil || len(report.Differences) < 5 {
		t.Fatalf("missing visibility evidence: %+v, %v", report.Differences, err)
	}
	for _, change := range report.Differences {
		if change.Kind != "visibility" {
			t.Fatalf("unobservable field reported as a behavioral difference: %+v", change)
		}
	}
}
