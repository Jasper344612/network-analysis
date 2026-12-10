package main

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Jasper344612/network-analysis/diff"
	"github.com/Jasper344612/network-analysis/ext"
	"github.com/Jasper344612/network-analysis/wiretap"
)

func TestQUICInspectAndDiffCLI(t *testing.T) {
	dir := t.TempDir()
	tracePath := filepath.Join(dir, "quic.trace.json")
	streamPath := filepath.Join(dir, "h3.streams.json")
	profilePath := filepath.Join(dir, "quic.profile.json")
	reportPath := filepath.Join(dir, "quic.report.json")
	read := func(path string) []byte {
		t.Helper()
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	fixture := read("../../h3inspect/testdata/rfc9001-client.hex")
	data, err := hex.DecodeString(strings.Join(strings.Fields(string(fixture)), ""))
	if err != nil {
		t.Fatal(err)
	}
	trace := wiretap.Trace{Version: 1, Network: "udp", Events: []wiretap.Event{
		{Direction: wiretap.ClientToServer, Kind: "data", TimeNS: 400, Data: data},
	}}
	if err := trace.Save(tracePath); err != nil {
		t.Fatal(err)
	}
	if err := writeJSON(streamPath, []ext.ApplicationStream{{
		Direction: wiretap.ClientToServer, ID: 2, Data: []byte{0, 4, 2, 1, 8},
	}}); err != nil {
		t.Fatal(err)
	}
	if err := run(t.Context(), []string{"inspect", "-trace", tracePath, "-h3-streams", streamPath, "-out", profilePath}); err != nil {
		t.Fatal(err)
	}
	p, err := diff.LoadProfile(profilePath)
	if err != nil || p.TLS != nil || p.QUIC == nil || len(p.QUIC.ClientHellos) != 1 || p.H3 == nil ||
		p.H3.Streams[0].Frames[0].Settings[0].Value != 8 {
		t.Fatalf("QUIC inspect output: %+v %v", p, err)
	}
	for _, mode := range []string{"full", "shallow", "handshake", "external"} {
		if err := run(t.Context(), []string{"diff", "-mode", mode, "-format", "json", "-out", reportPath, profilePath, tracePath}); err != nil {
			t.Fatal(err)
		}
		var r diff.Report
		if err := json.Unmarshal(read(reportPath), &r); err != nil {
			t.Fatal(err)
		}
		wantDiff := mode == "full"
		if r.Mode != diff.Mode(mode) || (len(r.Differences) > 0) != wantDiff ||
			wantDiff && !slices.ContainsFunc(r.Differences, func(d diff.Difference) bool { return d.Path == "h3" }) {
			t.Fatalf("raw trace vs profile in %s mode: %+v", mode, r.Differences)
		}
	}
	trace.Network = ""
	if err := trace.Save(tracePath); err != nil {
		t.Fatal(err)
	}
	if err := run(t.Context(), []string{"inspect", "-network", "udp", "-trace", tracePath, "-out", profilePath}); err != nil {
		t.Fatal(err)
	}
	if p, err := diff.LoadProfile(profilePath); err != nil || p.QUIC == nil || p.H3 != nil {
		t.Fatalf("explicit UDP mode: %+v %v", p, err)
	}
	if err := run(t.Context(), []string{"diff", "-mode", "invalid", profilePath, profilePath}); err == nil {
		t.Fatal("invalid diff mode accepted")
	}
}
