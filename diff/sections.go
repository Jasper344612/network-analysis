package diff

import (
	"strconv"
	"strings"

	"github.com/Jasper344612/network-analysis/tlsinspect"
)

const (
	sectionFingerprints = "fingerprints"
	sectionTLS          = "tls"
	sectionTiming       = "timing"
	sectionShape        = "traffic_shape"
	sectionH2           = "http2"
	sectionH2Timing     = "http2_timing"
	sectionProbes       = "probes"
	sectionQUIC         = "quic_http3"
)

var reportSections = []Section{
	{ID: sectionFingerprints, Title: "TLS、HTTP/2 与 QUIC 指纹"},
	{ID: sectionTLS, Title: "TLS 握手、Record 与解密可见性"},
	{ID: sectionTiming, Title: "读块分片、握手里程碑与关闭时间线"},
	{ID: sectionShape, Title: "流量形态与到达间隔"},
	{ID: sectionH2, Title: "HTTP/2 帧、SETTINGS 与 HPACK"},
	{ID: sectionH2Timing, Title: "HTTP/2 帧时序与 ACK 延迟"},
	{ID: sectionQUIC, Title: "QUIC 与 HTTP/3"},
	{ID: sectionProbes, Title: "探针响应"},
}

func sectionsForMode(mode Mode) []Section {
	var sections []Section
	for _, section := range reportSections {
		if !mode.hasSection(section.ID) {
			continue
		}
		switch {
		case section.ID == sectionFingerprints && (mode == ModeExternal || mode == ModeHandshake):
			section.Title = "TLS 与 QUIC 指纹"
		case section.ID == sectionTLS && mode == ModeExternal:
			section.Title = "TLS 明文握手与 Record 外层"
		case section.ID == sectionTLS && mode == ModeHandshake:
			section.Title = "TLS 握手与会话恢复"
		case section.ID == sectionTLS && mode == ModeShallow:
			section.Title = "TLS 协商与解密可见性"
		case section.ID == sectionQUIC && mode != ModeFull:
			section.Title = "QUIC Initial 与传输参数"
		case section.ID == sectionTiming && mode == ModeHandshake:
			section.Title = "握手里程碑"
		}
		sections = append(sections, section)
	}
	return sections
}

func comparisonSection(path string) string {
	switch {
	case strings.HasPrefix(path, "baseline.occurrences[tls.ja"), strings.HasPrefix(path, "baseline.occurrences[h2.akamai."),
		strings.HasPrefix(path, "tls.ja"), path == "h2.akamai_fingerprint":
		return sectionFingerprints
	case strings.HasPrefix(path, "timing.traffic_shape") || strings.Contains(path, ".encrypted_record_curve") || strings.Contains(path, ".dynamic_record_sizing"):
		return sectionShape
	case strings.HasPrefix(path, "baseline.timing["), strings.HasPrefix(path, "baseline.occurrences[timing."),
		path == "timing" || strings.HasPrefix(path, "timing."):
		return sectionTiming
	case strings.HasPrefix(path, "h2.acknowledgments"),
		strings.HasPrefix(path, "h2.") && strings.HasSuffix(path, "_ns"):
		return sectionH2Timing
	case path == "h2" || strings.HasPrefix(path, "h2."):
		return sectionH2
	case path == "quic" || strings.HasPrefix(path, "quic.") || path == "h3" || strings.HasPrefix(path, "h3.") ||
		strings.HasPrefix(path, "baseline.occurrences[quic."):
		return sectionQUIC
	case strings.HasPrefix(path, "probes["), strings.HasPrefix(path, "baseline.probes["):
		return sectionProbes
	default:
		return sectionTLS
	}
}

func isIATValue(path string) bool {
	return (strings.HasPrefix(path, "timing.traffic_shape.") && strings.Contains(path, "_iat_ns.") ||
		strings.HasPrefix(path, "quic.datagram_iat_ns.") || strings.HasPrefix(path, "quic.iat_ns.")) &&
		!strings.HasSuffix(path, ".count")
}

func visibilityDifference(path string, left, right Profile) bool {
	if strings.HasSuffix(path, ".decryption_status") || path == "timing" {
		return true
	}
	a, b := left.TLS, right.TLS
	if a == nil || b == nil {
		return false
	}
	unavailable := func(status tlsinspect.DecryptionStatus) bool {
		return status != "" && status != tlsinspect.DecryptionFull
	}
	if path == "h2" || strings.HasPrefix(path, "h2.") || path == "tls.negotiated_alpn" ||
		strings.HasPrefix(path, "diagnostics") ||
		strings.HasPrefix(path, "timing.alert_to_close") || strings.Contains(path, ".frame_iat_ns") {
		return unavailable(a.DecryptionStatus) || unavailable(b.DecryptionStatus)
	}
	for _, d := range []struct {
		name        string
		left, right tlsinspect.Direction
	}{
		{"c2s", a.ClientToServer, b.ClientToServer}, {"s2c", a.ServerToClient, b.ServerToClient},
	} {
		if !unavailable(d.left.DecryptionStatus) && !unavailable(d.right.DecryptionStatus) {
			continue
		}
		if rest, ok := strings.CutPrefix(path, "timing.directions."+d.name+"."); ok {
			if strings.HasPrefix(rest, "tickets") || strings.HasPrefix(rest, "handshake_records") ||
				strings.HasPrefix(rest, "handshakes_per_record") ||
				strings.HasPrefix(rest, "milestones.") && encryptedMilestone(strings.TrimPrefix(rest, "milestones.")) {
				return true
			}
		}
		if rest, ok := strings.CutPrefix(path, "tls."+d.name+"."); ok {
			if strings.HasPrefix(rest, "diagnostics") || strings.HasPrefix(rest, "application_spans") || strings.HasPrefix(rest, "tls13_record_layer.inner_padding") ||
				rest == "tls13_record_layer.ticket_count" {
				return true
			}
			if i, _, ok := arrayMember(rest, "handshakes"); ok {
				return (i < len(d.left.Handshakes) && d.left.Handshakes[i].Epoch != "") ||
					(i < len(d.right.Handshakes) && d.right.Handshakes[i].Epoch != "")
			}
			if i, field, ok := arrayMember(rest, "records"); ok && (strings.HasPrefix(field, "inner_") ||
				strings.HasPrefix(field, "alerts") || field == "epoch" || field == "error") {
				return (i < len(d.left.Records) && (d.left.Records[i].Type == "application_data" || d.left.Records[i].Epoch != "")) ||
					(i < len(d.right.Records) && (d.right.Records[i].Type == "application_data" || d.right.Records[i].Epoch != ""))
			}
		}
	}
	return false
}

func arrayMember(path, name string) (int, string, bool) {
	tail, ok := strings.CutPrefix(path, name+"[")
	if !ok {
		return 0, "", false
	}
	index, field, ok := strings.Cut(tail, "]")
	i, err := strconv.Atoi(index)
	return i, strings.TrimPrefix(field, "."), ok && err == nil && i >= 0
}

func encryptedMilestone(path string) bool {
	name, _, _ := strings.Cut(path, ".")
	switch name {
	case "encrypted_flight", "client_finished", "server_finished", "first_app_data", "first_h2_preface", "first_h2_settings", "close_notify":
		return true
	default:
		return false
	}
}
