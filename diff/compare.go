package diff

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/Jasper344612/network-analysis/h2inspect"
	"github.com/Jasper344612/network-analysis/timing"
	"github.com/Jasper344612/network-analysis/tlsinspect"
	"github.com/Jasper344612/network-analysis/wiretap"
)

const DefaultTimingToleranceMS = 5

type Options struct {
	Mode                 Mode
	IncludeDistributions bool
	IncludeProbeTiming   bool
	DisableTiming        bool
	TimingToleranceMS    float64 // Absolute tolerance in milliseconds. Zero is exact.
}

type Difference struct {
	Path    string `json:"path"`
	Kind    string `json:"kind"`
	Section string `json:"section"`
	Left    any    `json:"left"`
	Right   any    `json:"right"`
}

type Coverage struct {
	QUICDatagrams    *DirectionCounts            `json:"quic_datagrams,omitempty"`
	QUICJA4          string                      `json:"quic_ja4,omitempty"`
	TLSRecordCounts  *DirectionCounts            `json:"tls_record_counts,omitempty"`
	H2FrameCounts    *DirectionCounts            `json:"h2_frame_counts,omitempty"`
	TimedH2Frames    *DirectionCounts            `json:"timed_h2_frames,omitempty"`
	ChunkCounts      *DirectionCounts            `json:"chunk_counts,omitempty"`
	BaselineSamples  int                         `json:"baseline_samples,omitempty"`
	ProbeCount       int                         `json:"probe_count"`
	ACKPairs         int                         `json:"ack_pairs"`
	DecryptionStatus tlsinspect.DecryptionStatus `json:"decryption_status,omitempty"`
	JA3              *tlsinspect.JA3Fingerprint  `json:"ja3,omitempty"`
	JA4              string                      `json:"ja4,omitempty"`
	JA4S             string                      `json:"ja4s,omitempty"`
	Akamai           string                      `json:"akamai_fingerprint,omitempty"`
}

type DirectionCounts struct {
	ClientToServer int `json:"c2s"`
	ServerToClient int `json:"s2c"`
}

type Section struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Differences int    `json:"difference_count"`
}

type Report struct {
	Distribution      *DistributionReport `json:"distribution,omitempty"`
	Mode              Mode                `json:"mode"`
	Left              Coverage            `json:"left"`
	Right             Coverage            `json:"right"`
	Differences       []Difference        `json:"differences"`
	Sections          []Section           `json:"sections"`
	StructuredTiming  bool                `json:"structured_timing"`
	TimingToleranceMS float64             `json:"timing_tolerance_ms"`
	ProbeTiming       bool                `json:"probe_timing"`
}

func Compare(left, right Profile, options Options) (Report, error) {
	options.Mode = options.Mode.effective()
	if !options.Mode.valid() {
		return Report{}, fmt.Errorf("unknown comparison mode %q (want full, shallow, handshake, or external)", options.Mode)
	}
	options.IncludeProbeTiming = options.IncludeProbeTiming && options.Mode == ModeFull
	options.DisableTiming = options.DisableTiming || options.Mode == ModeShallow
	report := Report{
		Mode: options.Mode, Left: coverage(left, options.Mode), Right: coverage(right, options.Mode), Differences: []Difference{},
		StructuredTiming: !options.DisableTiming, TimingToleranceMS: options.TimingToleranceMS,
		ProbeTiming: options.IncludeProbeTiming,
	}
	if math.IsNaN(options.TimingToleranceMS) || math.IsInf(options.TimingToleranceMS, 0) || options.TimingToleranceMS < 0 {
		return report, fmt.Errorf("timing tolerance must be finite and nonnegative")
	}
	counts := make(map[string]int)
	add := func(path string, a, b any) {
		section := comparisonSection(path)
		isTime := strings.HasSuffix(path, "_ns") || strings.Contains(path, ".ping_period_ns[") || baselineTimeValue(path)
		if (isTime || isIATValue(path)) && withinTolerance(a, b, options.TimingToleranceMS*1e6) {
			return
		}
		kind := "deterministic"
		if section == sectionTiming || section == sectionShape || section == sectionH2Timing || isTime || isIATValue(path) {
			kind = "timing"
		}
		if options.Mode != ModeExternal && visibilityDifference(path, left, right) {
			kind = "visibility"
		}
		counts[section]++
		report.Differences = append(report.Differences, Difference{path, kind, section, a, b})
	}
	if options.IncludeDistributions {
		distribution, err := compareDistributions(left.Baseline, right.Baseline, func(field string) bool {
			return distributionFieldAllowed(field, options)
		})
		if err != nil {
			return report, err
		}
		report.Distribution = &distribution
	}
	if left.Baseline != nil || right.Baseline != nil {
		if err := compareBaselines(left, right, options, add); err != nil {
			return report, err
		}
	} else {
		a, err := comparisonFields(left, options)
		if err != nil {
			return report, err
		}
		b, err := comparisonFields(right, options)
		if err != nil {
			return report, err
		}
		delete(a, "version")
		delete(b, "version")
		compareValue("", a, b, add)
		if options.Mode == ModeFull || options.Mode == ModeShallow {
			if err := compareProbes(left.Probes, right.Probes, options, add); err != nil {
				return report, err
			}
		}
	}
	for _, section := range sectionsForMode(options.Mode) {
		section.Differences = counts[section.ID]
		report.Sections = append(report.Sections, section)
	}
	return report, nil
}

func withinTolerance(a, b any, tolerance float64) bool {
	if tolerance == 0 {
		return false
	}
	left, lok := a.(json.Number)
	right, rok := b.(json.Number)
	if !lok || !rok {
		return false
	}
	x, errX := left.Int64()
	y, errY := right.Int64()
	if errX == nil && errY == nil {
		delta := uint64(max(x, y)) - uint64(min(x, y))
		return float64(delta) <= tolerance
	}
	xf, errX := left.Float64()
	yf, errY := right.Float64()
	return errX == nil && errY == nil && math.Abs(xf-yf) <= tolerance
}

func coverage(p Profile, mode Mode) Coverage {
	c := Coverage{ProbeCount: len(p.Probes)}
	if p.Baseline != nil {
		c.ProbeCount, c.BaselineSamples = len(p.Baseline.Probes), p.Baseline.Samples
	}
	if p.TLS != nil {
		t := p.TLS
		c.TLSRecordCounts = &DirectionCounts{len(t.ClientToServer.Records), len(t.ServerToClient.Records)}
		c.DecryptionStatus, c.JA3, c.JA4, c.JA4S = t.DecryptionStatus, t.JA3, t.JA4, t.JA4S
	}
	if p.H2 != nil {
		h := p.H2
		c.H2FrameCounts = &DirectionCounts{len(h.ClientToServer.Frames), len(h.ServerToClient.Frames)}
		c.TimedH2Frames = &DirectionCounts{timedFrames(h.ClientToServer.Frames), timedFrames(h.ServerToClient.Frames)}
		c.Akamai, c.ACKPairs = h2inspect.NormalizeAkamai(h.AkamaiFingerprint), len(h.Acknowledgments)
	}
	if p.QUIC != nil {
		c.QUICDatagrams = new(DirectionCounts)
		for _, d := range p.QUIC.Datagrams {
			if d.Direction == wiretap.ClientToServer {
				c.QUICDatagrams.ClientToServer++
			} else if d.Direction == wiretap.ServerToClient {
				c.QUICDatagrams.ServerToClient++
			}
		}
		if len(p.QUIC.ClientHellos) > 0 {
			c.QUICJA4 = p.QUIC.ClientHellos[0].JA4
		}
	}
	if p.Timing != nil {
		c.ChunkCounts = &DirectionCounts{chunkCount(p.Timing, wiretap.ClientToServer), chunkCount(p.Timing, wiretap.ServerToClient)}
	}
	if mode != ModeFull {
		c.H2FrameCounts, c.TimedH2Frames, c.ACKPairs = nil, nil, 0
	}
	if mode == ModeExternal || mode == ModeHandshake {
		c.ProbeCount, c.DecryptionStatus, c.Akamai = 0, "", ""
	}
	if mode == ModeHandshake || mode == ModeShallow {
		c.TLSRecordCounts, c.ChunkCounts, c.QUICDatagrams = nil, nil, nil
	}
	return c
}

func chunkCount(p *timing.TimingProfile, dir wiretap.Direction) int {
	if d := p.Directions[dir]; d != nil {
		return len(d.Chunks)
	}
	return 0
}

func timedFrames(frames []h2inspect.Frame) int {
	count := 0
	for _, frame := range frames {
		if frame.CompleteNS != nil {
			count++
		}
	}
	return count
}

func canonical(p Profile, options Options) Profile {
	p.Probes = nil
	if p.TLS != nil {
		t := *p.TLS
		t.ClientToServer, t.ServerToClient = normalizeTLS(t.ClientToServer), normalizeTLS(t.ServerToClient)
		p.TLS = &t
	}
	if p.H2 != nil {
		h := *p.H2
		h.AkamaiFingerprint = h2inspect.NormalizeAkamai(h.AkamaiFingerprint)
		h.ClientToServer.Frames = normalizeFrames(h.ClientToServer.Frames, options.DisableTiming)
		h.ServerToClient.Frames = normalizeFrames(h.ServerToClient.Frames, options.DisableTiming)
		if options.DisableTiming {
			h.Acknowledgments = nil
		} else {
			h.Acknowledgments = slices.Clone(h.Acknowledgments)
			slices.SortFunc(h.Acknowledgments, func(a, b h2inspect.Acknowledgment) int {
				if order := strings.Compare(a.RequestDirection, b.RequestDirection); order != 0 {
					return order
				}
				return a.RequestFrame - b.RequestFrame
			})
		}
		p.H2 = &h
	}
	if options.DisableTiming {
		p.Timing = nil
	}
	p.QUIC = normalizeQUIC(p.QUIC, options)

	return p
}

func normalizeRecords(records []tlsinspect.Record) []tlsinspect.Record {
	records = slices.Clone(records)
	for i := range records {
		records[i].Plaintext = nil
	}
	return records
}

func normalizeFrames(frames []h2inspect.Frame, disableTiming bool) []h2inspect.Frame {
	frames = slices.Clone(frames)
	for i := range frames {
		f := &frames[i]
		f.PingData = nil
		f.SeparateGREASESettings()
		f.GREASESettings = slices.Clone(f.GREASESettings)
		for j := range f.GREASESettings {
			f.GREASESettings[j].Setting = h2inspect.Setting{}
		}
		f.RegularHeaderOrder = f.RequestHeaderOrder()
		f.FirstChunkIndex, f.CompleteChunkIndex = nil, nil
		if disableTiming {
			f.FirstSeenNS, f.CompleteNS = nil, nil
		}
	}
	return frames
}

func normalizeTLS(d tlsinspect.Direction) tlsinspect.Direction {
	d.ApplicationData = nil
	d.Records = normalizeRecords(d.Records)
	d.Handshakes = slices.Clone(d.Handshakes)
	for i := range d.Handshakes {
		message := &d.Handshakes[i]
		message.Extensions = normalizeExtensions(message.Extensions)
		if message.Hello == nil {
			continue
		}
		message.Hello = normalizeHello(message.Hello)
	}
	return d
}

func normalizeHello(hello *tlsinspect.Hello) *tlsinspect.Hello {
	if hello == nil {
		return nil
	}
	h := *hello
	h.Random, h.SessionID = nil, nil
	h.CipherSuites = normalizeCodes(h.CipherSuites)
	h.SupportedVersions = normalizeCodes(h.SupportedVersions)
	h.SupportedGroups = normalizeCodes(h.SupportedGroups)
	h.SignatureSchemes = normalizeCodes(h.SignatureSchemes)
	h.CertSignatures = normalizeCodes(h.CertSignatures)
	h.Extensions = normalizeExtensions(h.Extensions)
	h.KeyShares = slices.Clone(h.KeyShares)
	for i := range h.KeyShares {
		share := &h.KeyShares[i]
		share.PublicKey = nil
		if tlsinspect.IsGREASE(share.Group) {
			share.Group, share.KeyLength = grease, 0
		}
	}
	return &h
}

const grease uint16 = 0x0a0a

func normalizeCodes(codes []uint16) []uint16 {
	codes = slices.Clone(codes)
	for i, code := range codes {
		if tlsinspect.IsGREASE(code) {
			codes[i] = grease
		}
	}
	return codes
}

func normalizeExtensions(extensions []tlsinspect.Extension) []tlsinspect.Extension {
	extensions = slices.Clone(extensions)
	for i := range extensions {
		if tlsinspect.IsGREASE(extensions[i].ID) {
			extensions[i] = tlsinspect.Extension{ID: grease, Name: "GREASE"}
		}
	}
	return extensions
}

func asFields(p any) (map[string]any, error) {
	data, err := json.Marshal(p)
	if err != nil {
		return nil, err
	}
	reader := json.NewDecoder(bytes.NewReader(data))
	reader.UseNumber()
	var fields map[string]any
	err = reader.Decode(&fields)
	return fields, err
}

func compareValue(path string, a, b any, add func(string, any, any)) {
	if path == "timing.started_at" || strings.HasPrefix(path, "timing.") && strings.HasSuffix(path, "_event_index") {
		return
	}
	if strings.HasPrefix(path, "timing.directions.") && strings.HasSuffix(path, ".milestones") {
		// Expose each missing milestone so its visibility can be classified.
		if a == nil {
			a = map[string]any{}
		}
		if b == nil {
			b = map[string]any{}
		}
	}
	if left, ok := a.(map[string]any); ok {
		if right, ok := b.(map[string]any); ok {
			keys := maps.Clone(left)
			maps.Copy(keys, right)
			for _, key := range slices.Sorted(maps.Keys(keys)) {
				child := key
				if path != "" {
					child = path + "." + key
				}
				compareValue(child, left[key], right[key], add)
			}
			return
		}
	}
	left, leftList := a.([]any)
	right, rightList := b.([]any)
	if (leftList || a == nil) && (rightList || b == nil) && (hasObjects(left) || hasObjects(right) || strings.HasSuffix(path, ".ping_period_ns")) {
		for i := range max(len(left), len(right)) {
			compareValue(path+"["+strconv.Itoa(i)+"]", at(left, i), at(right, i), add)
		}
		return
	}
	if !reflect.DeepEqual(a, b) {
		add(path, a, b)
	}
}

func hasObjects(values []any) bool {
	if len(values) == 0 {
		return false
	}
	_, ok := values[0].(map[string]any)
	return ok
}

func at(values []any, index int) any {
	if index < len(values) {
		return values[index]
	}
	return nil
}
