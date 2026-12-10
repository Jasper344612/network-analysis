package diff

import (
	"github.com/Jasper344612/network-analysis/timing"
	"github.com/Jasper344612/network-analysis/tlsinspect"
	"github.com/Jasper344612/network-analysis/wiretap"
)

// Build the public view before comparing anything, including nested values and
// coverage. An opaque application record can never contribute an inner value.
func externalFields(p Profile, options Options) (map[string]any, error) {
	m := make(map[string]any)
	var c2s, s2c tlsinspect.Direction
	var version uint16
	if t := p.TLS; t != nil {
		version = t.NegotiatedVersion
		c2s = externalDirection(t.ClientToServer, version)
		s2c = externalDirection(t.ServerToClient, version)
		public := map[string]any{
			"ja3": t.JA3, "ja4": t.JA4, "ja4s": t.JA4S, "negotiated_version": version,
			"c2s": publicDirection(c2s, version), "s2c": publicDirection(s2c, version),
			"hello_retry": t.HelloRetry, "resumed": t.Resumed, "selected_identity": t.SelectedIdentity,
		}
		for _, h := range s2c.Handshakes {
			if h.Type == "server_hello" && h.Hello != nil && !h.Hello.HelloRetryRequest && len(h.Hello.ALPN) == 1 {
				public["negotiated_alpn"] = h.Hello.ALPN[0]
			}
		}
		m["tls"] = public
	}
	if p.QUIC != nil {
		m["quic"] = normalizeQUIC(p.QUIC, options)
	}
	if p.Timing != nil && !options.DisableTiming {
		records := map[wiretap.Direction][]tlsinspect.Record{
			wiretap.ClientToServer: c2s.Records, wiretap.ServerToClient: s2c.Records,
		}
		m["timing"] = externalTiming(p.Timing, records)
	}
	return asFields(m)
}

func externalDirection(d tlsinspect.Direction, version uint16) tlsinspect.Direction {
	out := tlsinspect.Direction{}
	protected, ccs := false, len(d.Records)
	for i, r := range d.Records {
		wire := tlsinspect.Record{
			Type: r.Type, Version: r.Version, Length: r.Length, Incomplete: r.Incomplete,
			StartOffset: r.StartOffset, EndOffset: r.EndOffset,
		}
		if r.Type == "alert" && !protected && !r.Incomplete {
			wire.Alerts = r.Alerts
		}
		out.Records = append(out.Records, wire)
		if version != tlsinspect.VersionTLS13 && r.Type == "change_cipher_spec" && !protected {
			protected, ccs = true, i
		}
	}
	for _, h := range d.Handshakes {
		if h.Epoch != "" || (h.Type != "client_hello" && h.Type != "server_hello") || h.Hello == nil {
			continue
		}
		valid := true
		for _, i := range h.RecordIndices {
			valid = valid && i >= 0 && i < ccs && out.Records[i].Type == "handshake"
		}
		if valid {
			out.Handshakes = append(out.Handshakes, tlsinspect.Handshake{
				Type: h.Type, StartOffset: h.StartOffset, EndOffset: h.EndOffset, RecordIndices: h.RecordIndices,
				Length: h.Length, Hello: normalizeHello(h.Hello), Error: h.Error,
			})
		}
	}
	return out
}

func publicDirection(d tlsinspect.Direction, version uint16) map[string]any {
	ccs := []int{}
	versions := make(map[uint16]int)
	for i, r := range d.Records {
		versions[r.Version]++
		if r.Type == "change_cipher_spec" {
			ccs = append(ccs, i)
		}
	}
	return map[string]any{
		"records": d.Records, "handshakes": d.Handshakes, "ccs_record_indices": ccs, "outer_versions": versions,
		"encrypted_record_curve": timing.EncryptedRecordCurve(d.Records, version),
	}
}

func externalTiming(t *timing.TimingProfile, records map[wiretap.Direction][]tlsinspect.Record) map[string]any {
	directions := make(map[wiretap.Direction]any)
	for dir, d := range t.Directions {
		if d != nil {
			directions[dir] = map[string]any{
				"chunks": d.Chunks, "chunk_lengths": d.ChunkLengths, "record_chunks": d.RecordChunks,
				"records_per_chunk": d.RecordsPerChunk, "whole_records_per_chunk": d.WholeRecordsPerChunk,
				"milestones": selectMilestones(d.Milestones, false),
			}
		}
	}
	events := make([]timing.Event, 0, len(t.Events))
	for _, e := range t.Events {
		switch e.Kind {
		case "data", "fin", "eof", "rst":
			events = append(events, timing.Event{Direction: e.Direction, TimeNS: e.TimeNS, Kind: e.Kind, ChunkIndex: e.ChunkIndex})
		}
	}
	links := make([]timing.AlertToClose, 0)
	for _, link := range t.AlertToClose {
		r := records[link.AlertDirection]
		if link.RecordIndex < 0 || link.RecordIndex >= len(r) {
			continue
		}
		for _, alert := range r[link.RecordIndex].Alerts {
			if alert.Code == link.AlertCode {
				links = append(links, link)
				break
			}
		}
	}
	s := t.TrafficShape
	shape := make(map[wiretap.Direction]any)
	for dir, d := range s.Directions {
		if d != nil {
			shape[dir] = map[string]any{
				"chunk_lengths": d.ChunkLengths, "chunk_iat_ns": d.ChunkIATNS, "record_iat_ns": d.RecordIATNS,
			}
		}
	}
	return map[string]any{
		"directions": directions, "events": events, "alert_to_close": links,
		"traffic_shape": map[string]any{
			"directions": shape, "chunk_iat_ns": s.ChunkIATNS, "record_iat_ns": s.RecordIATNS,
			"direction_runs": s.DirectionRuns, "initial_burst": s.InitialBurst,
		},
	}
}
