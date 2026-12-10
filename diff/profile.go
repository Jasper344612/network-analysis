// Package diff compares protocol profiles without connection-specific TLS bytes.
package diff

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/Jasper344612/network-analysis/ext"
	"github.com/Jasper344612/network-analysis/h2inspect"
	"github.com/Jasper344612/network-analysis/h3inspect"
	"github.com/Jasper344612/network-analysis/probe"
	"github.com/Jasper344612/network-analysis/timing"
	"github.com/Jasper344612/network-analysis/tlsinspect"
	"github.com/Jasper344612/network-analysis/wiretap"

	"golang.org/x/net/http2"
)

const ProfileVersion = 1

const ALPNH2WithoutPreface = "alpn_h2_without_preface"

type Profile struct {
	Diagnostics []string               `json:"diagnostics,omitempty"`
	Version     int                    `json:"version"`
	TLS         *tlsinspect.Profile    `json:"tls,omitempty"`
	H2          *h2inspect.Profile     `json:"h2,omitempty"`
	H3          *h3inspect.HTTP3       `json:"h3,omitempty"`
	QUIC        *h3inspect.QUICProfile `json:"quic,omitempty"`
	Timing      *timing.TimingProfile  `json:"timing,omitempty"`
	Probes      []probe.Result         `json:"probes,omitempty"`
	Baseline    *Baseline              `json:"baseline,omitempty"`
}

// InspectQUIC keeps public QUIC Initial observations and supplied HTTP/3
// plaintext in separate fields so comparisons can select their visibility.
func InspectQUIC(ctx context.Context, input ext.ProtocolTrace) (Profile, error) {
	raw, err := (h3inspect.Inspector{}).Inspect(ctx, input)
	if err != nil {
		return Profile{}, err
	}
	p := raw.(h3inspect.Profile)
	return Profile{Version: ProfileVersion, H3: p.H3, QUIC: &p.QUIC}, nil
}

func Inspect(trace wiretap.Trace, log tlsinspect.KeyLog) Profile {
	t := tlsinspect.Inspect(trace.Stream(wiretap.ClientToServer), trace.Stream(wiretap.ServerToClient), log)
	observed := timing.Inspect(trace)
	observed.AddTLS(t)
	return inspectProtocols(t, observed)
}

func inspectProtocols(t tlsinspect.Profile, observed timing.TimingProfile) Profile {
	p := Profile{Version: ProfileVersion, TLS: &t, Timing: &observed}
	c, s := t.ClientToServer.ApplicationData, t.ServerToClient.ApplicationData
	hasPreface := h2inspect.HasClientPreface(c)
	if t.NegotiatedALPN == "h2" && !hasPreface && !bytes.HasPrefix([]byte(http2.ClientPreface), c) {
		p.Diagnostics = append(p.Diagnostics, ALPNH2WithoutPreface)
	}
	if t.NegotiatedALPN == "h2" && (len(c) > 0 || len(s) > 0) || hasPreface {
		h := h2inspect.Inspect(c, s)
		client := observed.Directions[wiretap.ClientToServer]
		server := observed.Directions[wiretap.ServerToClient]
		if h.ClientToServer.Preface {
			if time, ok := client.ObserveApplication(t.ClientToServer, 0, len(http2.ClientPreface)); ok {
				client.Mark("first_h2_preface", time)
			}
		}
		clientTimes := timeFrames(observed.Events, client, t.ClientToServer, h.ClientToServer.Frames)
		serverTimes := timeFrames(observed.Events, server, t.ServerToClient, h.ServerToClient.Frames)
		observed.TrafficShape.SetFrameTimes(clientTimes, serverTimes)
		h.PairAcknowledgments()
		h.SummarizeWindowRefills()
		h.SummarizeStreams()
		markHeadersDataRecords(t.ClientToServer, h.ClientToServer.Frames)
		markHeadersDataRecords(t.ServerToClient, h.ServerToClient.Frames)
		p.H2 = &h
	}
	return p
}

func markHeadersDataRecords(t tlsinspect.Direction, frames []h2inspect.Frame) {
	for i := range frames {
		header := &frames[i]
		if header.Type != "HEADERS" || header.Incomplete || header.Error != "" {
			continue
		}
		j := i + 1
		for j < len(frames) && frames[j].Type == "CONTINUATION" && frames[j].StreamID == header.StreamID {
			j++
		}
		if j == len(frames) {
			continue
		}
		data := frames[j]
		if data.Type != "DATA" || data.StreamID != header.StreamID || data.Incomplete || data.Error != "" {
			continue
		}
		// Containment of the entire range also covers any CONTINUATION frames.
		_, same := t.ApplicationRecord(header.StartOffset, data.EndOffset)
		if _, _, mapped := t.ApplicationWireRange(header.StartOffset, data.EndOffset); same || mapped {
			header.HeadersDataSameRecord = &same
		}
	}
}

func timeFrames(events []timing.Event, index *timing.DirectionTiming, tls tlsinspect.Direction, frames []h2inspect.Frame) []int64 {
	var completed []int64
	for i := range frames {
		f := &frames[i]
		if observation, ok := index.ObserveApplication(tls, f.StartOffset, f.EndOffset); ok {
			f.FirstSeenNS, f.FirstChunkIndex = &observation.FirstSeenNS, events[observation.FirstEvent].ChunkIndex
			if !f.Incomplete {
				f.CompleteNS, f.CompleteChunkIndex = &observation.CompleteNS, events[observation.CompleteEvent].ChunkIndex
				completed = append(completed, observation.CompleteNS)
				if f.Type == "SETTINGS" && f.Flags&uint8(http2.FlagSettingsAck) == 0 && f.Error == "" {
					index.Mark("first_h2_settings", observation)
				}
			}
		}
	}
	return completed
}

func LoadProfile(path string) (Profile, error) {
	var p Profile
	content, err := os.ReadFile(path)
	if err != nil {
		return p, err
	}
	if err := json.Unmarshal(content, &p); err != nil {
		return p, err
	}
	if p.Version != ProfileVersion {
		return p, fmt.Errorf("unsupported profile version %d", p.Version)
	}
	return p, nil
}
