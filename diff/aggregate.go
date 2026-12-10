package diff

import (
	"encoding/json"
	"fmt"

	"github.com/Jasper344612/network-analysis/h2inspect"
	"github.com/Jasper344612/network-analysis/probe"
	"github.com/Jasper344612/network-analysis/timing"
	"github.com/Jasper344612/network-analysis/tlsinspect"
)

type Baseline struct {
	ValueCounts map[string]map[string]int `json:"value_counts,omitempty"`
	Samples     int                       `json:"samples"`
	Timing      *timing.AggregateProfile  `json:"timing,omitempty"`
	Occurrences map[string]Occurrence     `json:"occurrences,omitempty"`
	Probes      map[string]*ProbeBaseline `json:"probes,omitempty"`
}

type Occurrence struct {
	Count int     `json:"count"`
	Rate  float64 `json:"rate"`
}

type ProbeBaseline struct {
	Coverage    Occurrence            `json:"coverage"`
	Occurrences map[string]Occurrence `json:"occurrences"`
	FirstByteNS timing.Distribution   `json:"first_byte_ns"`
	ElapsedNS   timing.Distribution   `json:"elapsed_ns"`
}

type probeSamples struct {
	baseline ProbeBaseline
	first    []int64
	elapsed  []int64
}

// Aggregate gives each input profile one vote for each observed outcome.
// Timing distributions use every measured run and omit missing first bytes.
func Aggregate(profiles []Profile) (Profile, error) {
	if len(profiles) == 0 {
		return Profile{}, fmt.Errorf("aggregate needs at least one profile")
	}
	b := &Baseline{Samples: len(profiles), ValueCounts: make(map[string]map[string]int), Occurrences: make(map[string]Occurrence), Probes: make(map[string]*ProbeBaseline)}
	groups := make([][]probe.Result, len(profiles))
	for i, p := range profiles {
		if p.Version != ProfileVersion || p.Baseline != nil {
			return Profile{}, fmt.Errorf("sample %d must be an unaggregated profile of version %d", i+1, ProfileVersion)
		}
		groups[i] = p.Probes
	}
	resolveID := probeIDResolver(groups...)
	cases := make(map[string]*probeSamples)
	var timings []timing.TimingProfile
	quicMetrics := make(map[string][]float64)
	timingSamples := 0
	for _, p := range profiles {
		addSampleValues(b.ValueCounts, p, resolveID)
		if p.Timing != nil || p.QUIC != nil {
			timingSamples++
		}
		for key := range profileOutcomes(p) {
			hit(b.Occurrences, key)
		}
		if p.Timing != nil {
			timings = append(timings, *p.Timing)
		}
		if p.QUIC != nil {
			q := p.QUIC
			lengths := make([]int, 0, len(q.Datagrams))
			for _, d := range q.Datagrams {
				lengths = append(lengths, d.Length)
			}
			for name, d := range map[string]timing.Distribution{
				"quic.udp_lengths": timing.SummarizeLengths(lengths), "quic.udp_iat_ns": q.DatagramIATNS,
			} {
				quicMetrics[name+".count"] = append(quicMetrics[name+".count"], float64(d.Count))
				if d.Count > 0 {
					for key, value := range map[string]float64{"min": d.Min, "p50": d.P50, "p90": d.P90, "max": d.Max, "mean": d.Mean} {
						quicMetrics[name+"."+key] = append(quicMetrics[name+"."+key], value)
					}
				}
			}
		}
		perCase := make(map[string]map[string]bool)
		for _, r := range p.Probes {
			id := resolveID(r)
			key := id.role + ":" + id.caseID
			s := cases[key]
			if s == nil {
				s = &probeSamples{baseline: ProbeBaseline{Occurrences: make(map[string]Occurrence)}}
				cases[key] = s
			}
			if r.FirstByteNS != nil {
				s.first = append(s.first, *r.FirstByteNS)
			}
			s.elapsed = append(s.elapsed, r.ElapsedNS)
			if perCase[key] == nil {
				perCase[key] = make(map[string]bool)
			}
			probeOutcomes(perCase[key], r)
		}
		for key, outcomes := range perCase {
			s := cases[key]
			s.baseline.Coverage.Count++
			for outcome := range outcomes {
				hit(s.baseline.Occurrences, outcome)
			}
		}
	}
	setRates(b.Occurrences, b.Samples)
	if len(timings) > 0 || len(quicMetrics) > 0 {
		t := timing.Aggregate(timings)
		for key, values := range quicMetrics {
			t.Metrics[key] = timing.Summarize(values)
		}
		t.Samples = timingSamples
		b.Timing = &t
	}
	for key, s := range cases {
		s.baseline.Coverage.Rate = float64(s.baseline.Coverage.Count) / float64(b.Samples)
		setRates(s.baseline.Occurrences, s.baseline.Coverage.Count)
		s.baseline.FirstByteNS = timing.SummarizeNS(s.first)
		s.baseline.ElapsedNS = timing.SummarizeNS(s.elapsed)
		b.Probes[key] = &s.baseline
	}
	return Profile{Version: ProfileVersion, Baseline: b}, nil
}

func hit(counts map[string]Occurrence, key string) {
	o := counts[key]
	o.Count++
	counts[key] = o
}

func setRates(counts map[string]Occurrence, samples int) {
	for key, o := range counts {
		o.Rate = float64(o.Count) / float64(samples)
		counts[key] = o
	}
}

func profileOutcomes(p Profile) map[string]bool {
	m := make(map[string]bool)
	for _, diagnostic := range p.Diagnostics {
		m["tls.diagnostic."+diagnostic] = true
	}
	if p.TLS != nil {
		if p.TLS.NegotiatedVersion != 0 {
			m[fmt.Sprintf("tls.version.%d", p.TLS.NegotiatedVersion)] = true
		}
		if p.TLS.Resumed {
			m["tls.resumed"] = true
		}
		if p.TLS.HelloRetry != nil {
			m["tls.hrr"] = true
			if group := p.TLS.HelloRetry.SelectedGroup; group != nil {
				m[fmt.Sprintf("tls.hrr.group.%d", *group)] = true
			}
		}
		for dir, source := range map[string]tlsinspect.Direction{"c2s": p.TLS.ClientToServer, "s2c": p.TLS.ServerToClient} {
			wire := externalDirection(source, p.TLS.NegotiatedVersion)
			for _, record := range wire.Records {
				for _, alert := range record.Alerts {
					m[fmt.Sprintf("tls.plain_alert.%s.%d.%d", dir, alert.Level, alert.Code)] = true
				}
			}
		}
		if p.TLS.JA3 != nil && p.TLS.JA3.MD5 != "" {
			m["tls.ja3."+p.TLS.JA3.MD5] = true
		}
		for key, value := range map[string]string{
			"ja4": p.TLS.JA4, "ja4s": p.TLS.JA4S, "alpn": p.TLS.NegotiatedALPN,
			"decryption": string(p.TLS.DecryptionStatus),
		} {
			if value != "" {
				m["tls."+key+"."+value] = true
			}
		}
	}
	if p.H2 != nil && p.H2.AkamaiFingerprint != "" {
		m["h2.akamai."+h2inspect.NormalizeAkamai(p.H2.AkamaiFingerprint)] = true
	}
	if p.QUIC != nil {
		// Ordered parameters are included without application data or raw secrets.
		if summary, err := json.Marshal(quicSummary(p.QUIC)); err == nil {
			m["quic.core."+string(summary)] = true
		}
	}
	if p.Timing != nil {
		m["timing.present"] = true
	}
	return m
}

func probeOutcomes(m map[string]bool, r probe.Result) {
	for key, value := range map[string]string{"phase": r.Phase, "close": r.Close, "tcp_end": r.TCPEnd, "alpn": r.ALPN} {
		if value != "" {
			m[key+"."+value] = true
		}
	}
	if r.Applied {
		m["applied"] = true
	}
	if r.ObservationTimeout {
		m["observation_timeout"] = true
	}
	if r.FirstByteNS != nil {
		m["first_byte_observed"] = true
	}
	for _, a := range r.Alerts {
		m[fmt.Sprintf("alert.%d.%d", a.Level, a.Code)] = true
	}
	if r.Resumption != nil && r.Resumption.Resumed {
		m["tls.resumed"] = true
	}
	if r.HelloRetry != nil && r.HelloRetry.SecondClientHello {
		m["tls.hrr.second_client_hello"] = true
	}
	if r.KeyUpdate != nil && r.KeyUpdate.Replied {
		m["tls.key_update.replied"] = true
	}
	if r.H2 == nil {
		return
	}
	for key, observed := range map[string]bool{
		"preface": r.H2.PeerPreface, "settings": len(r.H2.PeerSettings) > 0, "settings_ack": r.H2.PeerSettingsACK > 0,
		"ping_ack": r.H2.PeerPingACK > 0, "headers": r.H2.PeerHeaders > 0,
	} {
		if observed {
			m["h2.peer."+key] = true
		}
	}
	for side, frames := range map[string][]probe.H2Error{"peer": r.H2.PeerErrors, "sent": r.H2.SentErrors} {
		for _, frame := range frames {
			m[fmt.Sprintf("h2.%s.%s.%d", side, frame.Type, frame.Code)] = true
		}
	}
}
