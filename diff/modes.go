package diff

import (
	"slices"

	"github.com/Jasper344612/network-analysis/h2inspect"
	"github.com/Jasper344612/network-analysis/h3inspect"
	"github.com/Jasper344612/network-analysis/timing"
	"github.com/Jasper344612/network-analysis/tlsinspect"
	"github.com/Jasper344612/network-analysis/wiretap"
)

type Mode string

const (
	ModeFull      Mode = "full"
	ModeShallow   Mode = "shallow"
	ModeHandshake Mode = "handshake"
	ModeExternal  Mode = "external"
)

func (m Mode) effective() Mode {
	if m == "" {
		return ModeFull
	}
	return m
}

func (m Mode) valid() bool {
	return m == ModeFull || m == ModeShallow || m == ModeHandshake || m == ModeExternal
}

func (m Mode) hasSection(s string) bool {
	switch m {
	case ModeShallow:
		return s == sectionFingerprints || s == sectionTLS || s == sectionQUIC || s == sectionProbes
	case ModeHandshake:
		return s == sectionFingerprints || s == sectionTLS || s == sectionQUIC || s == sectionTiming
	case ModeExternal:
		return s != sectionH2 && s != sectionH2Timing && s != sectionProbes
	default:
		return true
	}
}

func comparisonFields(p Profile, options Options) (map[string]any, error) {
	switch options.Mode {
	case ModeExternal:
		return externalFields(p, options)
	case ModeShallow:
		return asFields(shallowFields(p))
	case ModeHandshake:
		return asFields(handshakeFields(p, options))
	default:
		return asFields(canonical(p, options))
	}
}

func shallowFields(p Profile) map[string]any {
	m := make(map[string]any)
	if len(p.Diagnostics) > 0 {
		m["diagnostics"] = p.Diagnostics
	}
	if t := p.TLS; t != nil {
		m["tls"] = map[string]any{
			"ja3": t.JA3, "ja4": t.JA4, "ja4s": t.JA4S, "negotiated_version": t.NegotiatedVersion,
			"negotiated_alpn": t.NegotiatedALPN, "decryption_status": t.DecryptionStatus,
		}
	}
	if p.H2 != nil {
		m["h2"] = map[string]any{"akamai_fingerprint": h2inspect.NormalizeAkamai(p.H2.AkamaiFingerprint)}
	}
	if q := p.QUIC; q != nil {
		m["quic"] = quicSummary(q)
	}
	return m
}

type parameterSummary struct {
	ID      uint64  `json:"id"`
	Length  int     `json:"length"`
	Integer *uint64 `json:"integer,omitempty"`
	GREASE  bool    `json:"grease,omitempty"`
}

type quicHelloSummary struct {
	JA4        string             `json:"ja4,omitempty"`
	Parameters []parameterSummary `json:"transport_parameters,omitempty"`
}

type quicCore struct {
	Versions     []uint32           `json:"versions,omitempty"`
	ClientHellos []quicHelloSummary `json:"client_hellos,omitempty"`
}

func quicSummary(q *h3inspect.QUICProfile) quicCore {
	core := quicCore{Versions: q.Versions}
	for _, hello := range q.ClientHellos {
		h := quicHelloSummary{JA4: hello.JA4}
		for _, param := range hello.TransportParameters {
			h.Parameters = append(h.Parameters, parameterSummary{param.ID, param.Length, param.Integer, param.GREASE})
		}
		core.ClientHellos = append(core.ClientHellos, h)
	}
	return core
}

func handshakeFields(p Profile, options Options) map[string]any {
	m := make(map[string]any)
	if source := p.TLS; source != nil {
		t := *source
		t.DecryptionStatus = ""
		t.ClientToServer = handshakeDirection(t.ClientToServer)
		t.ServerToClient = handshakeDirection(t.ServerToClient)
		m["tls"] = t
	}
	if q := normalizeQUIC(p.QUIC, options); q != nil {
		q.DatagramIATNS, q.IATNS = timing.Distribution{}, nil
		q.Datagrams = nil
		for _, d := range p.QUIC.Datagrams {
			var packets []h3inspect.Packet
			for _, packet := range d.Packets {
				switch packet.Type {
				case "initial", "retry", "version_negotiation":
					packets = append(packets, packet)
				}
			}
			if len(packets) != 0 {
				if options.DisableTiming {
					d.TimeNS = 0
				}
				d.Packets, d.Length = packets, 0
				q.Datagrams = append(q.Datagrams, d)
			}
		}
		m["quic"] = q
	}
	if !options.DisableTiming && p.Timing != nil {
		directions := make(map[wiretap.Direction]any)
		for dir, d := range p.Timing.Directions {
			if d == nil {
				continue
			}
			milestones := selectMilestones(d.Milestones, true)
			directions[dir] = map[string]any{"milestones": milestones, "tickets": d.Tickets}
		}
		m["timing"] = map[string]any{"directions": directions}
	}
	return m
}

func handshakeDirection(d tlsinspect.Direction) tlsinspect.Direction {
	var messages []tlsinspect.Handshake
	for _, h := range d.Handshakes {
		switch h.Type {
		case "client_hello", "server_hello", "encrypted_extensions", "certificate", "compressed_certificate",
			"new_session_ticket", "certificate_request", "certificate_verify", "server_key_exchange",
			"client_key_exchange", "server_hello_done", "end_of_early_data", "finished":
			messages = append(messages, h)
		}
	}
	return normalizeTLS(tlsinspect.Direction{Handshakes: messages})
}

func selectMilestones(source map[string]timing.Observation, handshake bool) map[string]timing.Observation {
	m := make(map[string]timing.Observation)
	for name, value := range source {
		switch name {
		case "client_hello", "server_hello", "hello_retry_request", "second_client_hello":
			m[name] = value
		case "encrypted_flight", "client_finished", "server_finished":
			if handshake {
				m[name] = value
			}
		case "fin", "eof", "rst":
			if !handshake {
				m[name] = value
			}
		}
	}
	return m
}

func normalizeQUIC(source *h3inspect.QUICProfile, options Options) *h3inspect.QUICProfile {
	if source == nil {
		return nil
	}
	q := *source
	normalize := func(source []h3inspect.InitialHello) []h3inspect.InitialHello {
		out := slices.Clone(source)
		for i := range out {
			out[i].Hello = normalizeHello(out[i].Hello)
			if options.DisableTiming {
				out[i].TimeNS = 0
			}
		}
		return out
	}
	q.ClientHellos, q.ServerHellos = normalize(q.ClientHellos), normalize(q.ServerHellos)
	if options.DisableTiming {
		q.IATNS, q.DatagramIATNS = nil, timing.Distribution{}
		q.Datagrams = slices.Clone(q.Datagrams)
		for i := range q.Datagrams {
			q.Datagrams[i].TimeNS = 0
		}
	}
	return &q
}
