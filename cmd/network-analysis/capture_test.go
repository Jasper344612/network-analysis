package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/Jasper344612/network-analysis/diff"
	"github.com/Jasper344612/network-analysis/h2inspect"
	"github.com/Jasper344612/network-analysis/tlsinspect"
	"github.com/Jasper344612/network-analysis/wiretap"
)

func TestCaptureToDirectory(t *testing.T) {
	for _, numbers := range [][]int{{2, 1}, {}} {
		t.Run(fmt.Sprint(numbers), func(t *testing.T) {
			dir := t.TempDir()
			now := time.Now()
			err := captureToDirectory(context.Background(), dir, "", func(save func(wiretap.Session)) error {
				var wg sync.WaitGroup
				for _, number := range numbers {
					wg.Go(func() {
						trace := wiretap.Trace{
							Version: 1, StartedAt: now,
							Events: []wiretap.Event{{Direction: wiretap.ClientToServer, Kind: "data", Data: []byte{byte(number)}}},
						}
						save(wiretap.Session{Number: number, EndedAt: now.Add(time.Second), Trace: trace})
					})
				}
				wg.Wait()
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			content, err := os.ReadFile(filepath.Join(dir, "sessions.json"))
			if err != nil {
				t.Fatal(err)
			}
			var entries []sessionEntry
			if err := json.Unmarshal(content, &entries); err != nil {
				t.Fatal(err)
			}
			if entries == nil || len(entries) != len(numbers) {
				t.Fatalf("unexpected index: %s", content)
			}
			for i, entry := range entries {
				number := i + 1
				if entry.Number != number || entry.Trace != fmt.Sprintf("conn-%03d.trace.json", number) ||
					entry.Profile != fmt.Sprintf("conn-%03d.profile.json", number) ||
					!entry.StartedAt.Equal(now) || !entry.EndedAt.Equal(now.Add(time.Second)) ||
					entry.TLSDecryptionFull || entry.ALPN != "" || entry.H2Frames != 0 || entry.HasHTTPRequest {
					t.Fatalf("unexpected session entry: %+v", entry)
				}
				trace, err := wiretap.Load(filepath.Join(dir, entry.Trace))
				if err != nil {
					t.Fatal(err)
				}
				if stream := trace.Stream(wiretap.ClientToServer); !slices.Equal(stream, []byte{byte(number)}) {
					t.Fatalf("session %d: unexpected stream %v", number, stream)
				}
				if _, err := diff.LoadProfile(filepath.Join(dir, entry.Profile)); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}

func TestSessionRequestSummary(t *testing.T) {
	settings := h2inspect.Frame{Type: "SETTINGS"}
	request := h2inspect.Frame{Type: "HEADERS", Headers: []h2inspect.Header{{Name: ":method", Value: "GET"}}}
	for _, tc := range []struct {
		name       string
		tls        tlsinspect.Profile
		h2         *h2inspect.Profile
		frames     int
		hasRequest bool
	}{
		{
			name: "h2 request",
			tls:  tlsinspect.Profile{NegotiatedALPN: "h2", DecryptionStatus: tlsinspect.DecryptionFull},
			h2: &h2inspect.Profile{
				ClientToServer: h2inspect.Direction{Frames: []h2inspect.Frame{settings, request}},
				ServerToClient: h2inspect.Direction{Frames: []h2inspect.Frame{settings}},
			},
			frames: 3, hasRequest: true,
		},
		{
			name: "h2 preconnect",
			tls:  tlsinspect.Profile{NegotiatedALPN: "h2", DecryptionStatus: tlsinspect.DecryptionFull},
			h2: &h2inspect.Profile{
				ClientToServer: h2inspect.Direction{Frames: []h2inspect.Frame{settings}},
				ServerToClient: h2inspect.Direction{Frames: []h2inspect.Frame{settings}},
			},
			frames: 2,
		},
		{
			name: "http/1.1 request",
			tls: tlsinspect.Profile{
				NegotiatedALPN: "http/1.1", DecryptionStatus: tlsinspect.DecryptionFull,
				ClientToServer: tlsinspect.Direction{ApplicationData: []byte("GET / HTTP/1.1\r\nHost: example.com\r\n\r\n")},
			},
			hasRequest: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var entry sessionEntry
			entry.summarize(diff.Profile{TLS: &tc.tls, H2: tc.h2})
			if !entry.TLSDecryptionFull || entry.ALPN != tc.tls.NegotiatedALPN ||
				entry.H2Frames != tc.frames || entry.HasHTTPRequest != tc.hasRequest {
				t.Fatalf("unexpected summary: %+v", entry)
			}
		})
	}
}
