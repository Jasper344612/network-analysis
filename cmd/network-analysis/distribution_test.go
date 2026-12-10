package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/Jasper344612/network-analysis/diff"
	"github.com/Jasper344612/network-analysis/tlsinspect"
)

func TestDistributionAndSelfCheckCLI(t *testing.T) {
	dir := t.TempDir()
	a, b := filepath.Join(dir, "a.json"), filepath.Join(dir, "b.json")
	for i, path := range []string{a, b} {
		p := diff.Profile{Version: diff.ProfileVersion, TLS: &tlsinspect.Profile{NegotiatedVersion: uint16(tlsinspect.VersionTLS12 + i)}}
		if err := writeJSON(path, p); err != nil {
			t.Fatal(err)
		}
	}
	check := filepath.Join(dir, "self-check.json")
	readCheck := func() diff.SelfCheckReport {
		t.Helper()
		raw, err := os.ReadFile(check)
		if err != nil {
			t.Fatal(err)
		}
		var report diff.SelfCheckReport
		if err := json.Unmarshal(raw, &report); err != nil {
			t.Fatal(err)
		}
		return report
	}
	if err := run(t.Context(), []string{"self-check", "-out", check, a, a, b, b}); err != nil {
		t.Fatal(err)
	}
	if report := readCheck(); !report.Passed || report.Counts[diff.Same] != 1 || report.Counts[diff.Undetected] != 1 {
		t.Fatalf("unexpected self-check report: %+v", report)
	}
	if err := run(t.Context(), []string{"self-check", "-out", check, a, b, a, b}); err == nil {
		t.Fatal("self-check did not signal differences")
	}
	if report := readCheck(); report.Passed || report.Counts[diff.Differs] != 1 {
		t.Fatalf("missing failure report: %+v", report)
	}

	ref, mimic, output := filepath.Join(dir, "ref.json"), filepath.Join(dir, "mimic.json"), filepath.Join(dir, "diff.json")
	for path, source := range map[string]string{ref: a, mimic: b} {
		if err := run(t.Context(), []string{"aggregate", "-out", path, source, source}); err != nil {
			t.Fatal(err)
		}
	}
	if err := run(t.Context(), []string{"diff", "-distribution", "-format", "json", "-out", output, ref, mimic}); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	var report diff.Report
	if err := json.Unmarshal(raw, &report); err != nil || report.Distribution == nil ||
		report.Distribution.Counts[diff.Differs] != 1 {
		t.Fatalf("unexpected distribution diff: %+v, %v", report.Distribution, err)
	}
}
