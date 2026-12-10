package diff

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/Jasper344612/network-analysis/h2inspect"
	"github.com/Jasper344612/network-analysis/probe"
	"github.com/Jasper344612/network-analysis/timing"
	"github.com/Jasper344612/network-analysis/tlsinspect"
	"github.com/Jasper344612/network-analysis/wiretap"
)

func addSampleValues(counts map[string]map[string]int, p Profile, resolveID func(probe.Result) probeID) {
	add := func(path string, value any) {
		encoded, err := json.Marshal(value)
		if err != nil {
			return
		}
		if counts[path] == nil {
			counts[path] = make(map[string]int)
		}
		counts[path][string(encoded)]++
	}
	if t := p.TLS; t != nil {
		if t.NegotiatedVersion != 0 {
			add("tls.negotiated_version", t.NegotiatedVersion)
			add("tls.resumed", t.Resumed)
		}
		if t.NegotiatedALPN != "" {
			add("tls.negotiated_alpn", t.NegotiatedALPN)
		}
		if t.NegotiatedALPN == "h2" && len(t.ClientToServer.ApplicationData) > 0 &&
			(p.H2 != nil && p.H2.ClientToServer.Preface || slices.Contains(p.Diagnostics, ALPNH2WithoutPreface)) {
			add("h2.alpn_without_preface", slices.Contains(p.Diagnostics, ALPNH2WithoutPreface))
		}
		for side, d := range []tlsinspect.Direction{t.ClientToServer, t.ServerToClient} {
			dir := [2]wiretap.Direction{wiretap.ClientToServer, wiretap.ServerToClient}[side]
			prefix := "tls." + string(dir) + "."
			for _, message := range d.Handshakes {
				if message.Hello == nil || message.Error != "" || message.Epoch != "" {
					continue
				}
				h := message.Hello
				ids, echLengths := []uint16{}, []int{}
				for _, ext := range h.Extensions {
					id := ext.ID
					if tlsinspect.IsGREASE(id) {
						id = grease
					}
					ids = append(ids, id)
					if ext.ID == 0xfe0d {
						echLengths = append(echLengths, ext.Length)
					}
				}
				add(prefix+"extension_order", ids)
				add(prefix+"grease_slots", append([]string{}, h.GREASESlots...))
				add(prefix+"ech_lengths", echLengths)
				add(prefix+"cipher_suites", normalizeCodes(h.CipherSuites))
				break
			}
			var lengths []int
			for _, r := range d.Records {
				if r.Incomplete {
					break
				}
				lengths = append(lengths, r.Length)
			}
			if len(lengths) > 0 {
				add(prefix+"record_lengths", lengths)
			}
			if shape := timing.MeasureDynamicRecordSizing(d, t.NegotiatedVersion); shape != nil {
				add(prefix+"application_record_initial_lengths", shape.InitialLengths)
				add(prefix+"dynamic_record_sizing", shape.Pattern)
			}
			if p.Timing != nil {
				if d := p.Timing.Directions[dir]; d != nil && d.HandshakeFlightCoalescing != nil {
					f := d.HandshakeFlightCoalescing
					if len(f.FirstAppDataChunks) != 0 {
						add("timing."+string(dir)+".handshake_flight_chunks", f.ChunkCount)
					}
				}
			}
		}
	}
	if h := p.H2; h != nil && h.ClientToServer.Preface {
		for side, d := range []h2inspect.Direction{h.ClientToServer, h.ServerToClient} {
			prefix := [2]string{"h2.c2s.", "h2.s2c."}[side]
			var requestOrders [][]string
			var sameRecord []bool
			settingsSeen := false
			for _, frame := range d.Frames {
				if frame.Error != "" || frame.Incomplete {
					continue
				}
				if !settingsSeen && frame.Type == "SETTINGS" && frame.Flags&1 == 0 {
					settingsSeen = true
					frame.SeparateGREASESettings()
					slots := make([]int, 0, len(frame.GREASESettings))
					for _, g := range frame.GREASESettings {
						slots = append(slots, g.Slot)
					}
					add(prefix+"settings", append([]h2inspect.Setting{}, frame.Settings...))
					add(prefix+"grease_setting_slots", slots)
				}
				if order := frame.RequestHeaderOrder(); order != nil {
					requestOrders = append(requestOrders, *order)
				}
				if frame.HeadersDataSameRecord != nil {
					sameRecord = append(sameRecord, *frame.HeadersDataSameRecord)
				}
			}
			if len(requestOrders) != 0 {
				add(prefix+"regular_header_order", requestOrders)
			}
			if len(sameRecord) != 0 {
				add(prefix+"headers_data_same_record", sameRecord)
			}
			var refills [][3]uint64
			for _, event := range h.WindowRefillEvents {
				if "h2."+event.Direction+"." == prefix {
					refills = append(refills, [3]uint64{uint64(event.StreamID), event.DataBytes, event.AdvertisedWindow})
				}
			}
			if len(refills) != 0 {
				add(prefix+"window_refills", refills)
			}
		}
	}
	seen := make(map[probeID]bool)
	for _, r := range p.Probes {
		id := resolveID(r)
		if seen[id] {
			continue
		}
		seen[id] = true
		prefix := fmt.Sprintf("probes[%s:%s].", id.role, id.caseID)
		add(prefix+"applied", r.Applied)
		if !r.Applied {
			continue
		}
		add(prefix+"close", r.Close)
		add(prefix+"tcp_end", r.TCPEnd)
		alerts := make([][2]uint8, 0, len(r.Alerts))
		for _, a := range r.Alerts {
			alerts = append(alerts, [2]uint8{a.Level, a.Code})
		}
		add(prefix+"alerts", alerts)
		if r.TLS12 != nil && r.TLS12.CipherSuite != nil {
			add(prefix+"tls12.cipher_suite", *r.TLS12.CipherSuite)
			if group := r.TLS12.SelectedGroup; group != nil {
				add(prefix+"tls12.selected_group", *group)
			}
		}
		if h := r.H1; h != nil {
			add(prefix+"h1.status_line", h.StatusLine)
			add(prefix+"h1.header_order", h.HeaderOrder)
			add(prefix+"h1.server", h.Server)
			if h.KeepAlive != nil {
				add(prefix+"h1.keep_alive", *h.KeepAlive)
			}
		}
	}
}

func distributionFieldAllowed(field string, options Options) bool {
	shape := strings.HasSuffix(field, ".application_record_initial_lengths") || strings.HasSuffix(field, ".dynamic_record_sizing")
	if options.DisableTiming && (shape || strings.HasPrefix(field, "timing.") || strings.HasSuffix(field, ".window_refills")) {
		return false
	}
	switch options.Mode {
	case ModeShallow:
		return field == "tls.negotiated_version" || field == "tls.negotiated_alpn" || field == "h2.alpn_without_preface" ||
			strings.HasPrefix(field, "probes[") && (strings.HasSuffix(field, ".applied") ||
				strings.HasSuffix(field, ".close") || strings.HasSuffix(field, ".tcp_end") || strings.HasSuffix(field, ".alerts"))
	case ModeExternal:
		return strings.HasPrefix(field, "tls.") && !shape && field != "tls.negotiated_alpn"
	case ModeHandshake:
		return strings.HasPrefix(field, "tls.") && !shape && !strings.HasSuffix(field, ".record_lengths")
	default:
		return true
	}
}
