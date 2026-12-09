package diff

import (
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html"
	"strings"
	"unicode/utf8"
)

func (r Report) Markdown(left, right string) string {
	var out strings.Builder
	fmt.Fprintln(&out, "# TLS / HTTP/2 / QUIC / HTTP/3 差分")
	fmt.Fprintf(&out, "\n对比模式为 %s。\n", code(string(r.Mode.effective())))
	counts := make(map[string]int)
	for _, difference := range r.Differences {
		counts[difference.Kind]++
	}
	fmt.Fprintf(&out, "\n共 %d 处差异。协议字段 %d，时序与流量形态 %d，可见性 %d。计数按 c2s / s2c 显示。\n",
		len(r.Differences), counts["deterministic"], counts["timing"], counts["visibility"])
	if r.StructuredTiming || r.ProbeTiming {
		fmt.Fprintf(&out, "\n时间测量容差为 %g ms。字节数和计数按实际值比较。\n", r.TimingToleranceMS)
	}
	fmt.Fprintf(&out, "\n| 覆盖 | %s | %s |\n| --- | --- | --- |\n", cell(left), cell(right))
	fmt.Fprintf(&out, "| TLS Records | %s | %s |\n", countText(r.Left.TLSRecordCounts), countText(r.Right.TLSRecordCounts))
	if r.Mode == ModeFull || r.Mode == ModeShallow || r.Mode == "" {
		fmt.Fprintf(&out, "| TLS 解密状态 | %s | %s |\n", optionalCode(string(r.Left.DecryptionStatus)), optionalCode(string(r.Right.DecryptionStatus)))
	}
	fmt.Fprintf(&out, "| TCP 读块 | %s | %s |\n", countText(r.Left.ChunkCounts), countText(r.Right.ChunkCounts))
	if r.Mode == ModeFull || r.Mode == "" {
		fmt.Fprintf(&out, "| HTTP/2 Frames | %s | %s |\n", countText(r.Left.H2FrameCounts), countText(r.Right.H2FrameCounts))
		fmt.Fprintf(&out, "| 已映射时间的 HTTP/2 帧 | %s | %s |\n", countText(r.Left.TimedH2Frames), countText(r.Right.TimedH2Frames))
		fmt.Fprintf(&out, "| HTTP/2 ACK 配对 | %d | %d |\n", r.Left.ACKPairs, r.Right.ACKPairs)
	}
	if r.Left.QUICDatagrams != nil || r.Right.QUICDatagrams != nil {
		fmt.Fprintf(&out, "| QUIC UDP 数据报 | %s | %s |\n", countText(r.Left.QUICDatagrams), countText(r.Right.QUICDatagrams))
	}
	if r.Mode.effective().hasSection(sectionProbes) {
		fmt.Fprintf(&out, "| 探针 | %d | %d |\n", r.Left.ProbeCount, r.Right.ProbeCount)
	}
	labels := map[string]string{"deterministic": "协议字段", "timing": "时序 / 形态", "visibility": "可见性"}
	if r.Left.BaselineSamples > 0 || r.Right.BaselineSamples > 0 {
		fmt.Fprintf(&out, "| 基线样本 | %d | %d |\n", r.Left.BaselineSamples, r.Right.BaselineSamples)
	}
	if r.Distribution != nil {
		fmt.Fprintln(&out, "\n## 多样本分布")
		r.Distribution.writeMarkdown(&out)
	}
	for _, section := range sectionsForMode(r.Mode.effective()) {
		fmt.Fprintf(&out, "\n## %s\n", section.Title)
		if section.ID == sectionFingerprints {
			fingerprintTable(&out, left, right, r.Left, r.Right, r.Mode.effective())
		}
		var rows []Difference
		for _, difference := range r.Differences {
			if difference.Section == section.ID {
				rows = append(rows, difference)
			}
		}
		if len(rows) == 0 {
			switch {
			case !r.StructuredTiming && (section.ID == sectionH2Timing || section.ID == sectionTiming || section.ID == sectionShape):
				fmt.Fprintln(&out, "\n已关闭结构化时序比较。")
			case !r.hasCoverage(section.ID):
				fmt.Fprintln(&out, "\n缺少可比较的数据。")
			default:
				fmt.Fprintln(&out, "\n参与比较的字段在设定条件下一致。")
			}
			continue
		}
		fmt.Fprintf(&out, "\n| 字段 | 类型 | %s | %s |\n| --- | --- | --- | --- |\n", cell(left), cell(right))
		for _, row := range rows {
			fmt.Fprintf(&out, "| %s | %s | %s | %s |\n", code(row.Path), labels[row.Kind], display(row.Path, row.Left), display(row.Path, row.Right))
		}
	}
	return out.String()
}

func (r Report) hasCoverage(section string) bool {
	switch section {
	case sectionFingerprints:
		return r.Left.JA3 != nil && r.Right.JA3 != nil ||
			r.Left.JA4S != "" && r.Right.JA4S != "" ||
			r.Left.Akamai != "" && r.Right.Akamai != ""
	case sectionTLS:
		return r.Left.TLSRecordCounts != nil && r.Right.TLSRecordCounts != nil
	case sectionTiming, sectionShape:
		return r.Left.ChunkCounts != nil && r.Right.ChunkCounts != nil
	case sectionH2:
		return r.Left.H2FrameCounts != nil && r.Right.H2FrameCounts != nil
	case sectionH2Timing:
		hasFrames := func(count *DirectionCounts) bool {
			return count != nil && count.ClientToServer+count.ServerToClient > 0
		}
		return hasFrames(r.Left.TimedH2Frames) && hasFrames(r.Right.TimedH2Frames)
	case sectionQUIC:
		return r.Left.QUICDatagrams != nil && r.Right.QUICDatagrams != nil || r.Left.QUICJA4 != "" && r.Right.QUICJA4 != ""
	case sectionProbes:
		return r.Left.ProbeCount > 0 && r.Right.ProbeCount > 0
	default:
		return false
	}
}

func fingerprintTable(out *strings.Builder, left, right string, a, b Coverage, mode Mode) {
	var aString, aHash, bString, bHash string
	if a.JA3 != nil {
		aString, aHash = a.JA3.String, a.JA3.MD5
	}
	if b.JA3 != nil {
		bString, bHash = b.JA3.String, b.JA3.MD5
	}
	fmt.Fprintf(out, "\n| 指纹 | %s | %s |\n| --- | --- | --- |\n", cell(left), cell(right))
	rows := [][3]string{
		{"JA3 字符串", aString, bString}, {"JA3 MD5", aHash, bHash}, {"JA4", a.JA4, b.JA4},
		{"JA4S", a.JA4S, b.JA4S}, {"QUIC JA4", a.QUICJA4, b.QUICJA4},
	}
	if mode == ModeFull || mode == ModeShallow {
		rows = append(rows, [3]string{"Akamai HTTP/2", a.Akamai, b.Akamai})
	}
	for _, row := range rows {
		fmt.Fprintf(out, "| %s | %s | %s |\n", row[0], optionalCode(row[1]), optionalCode(row[2]))
	}
}

func optionalCode(value string) string {
	if value == "" {
		return "—"
	}
	return code(value)
}

func countText(count *DirectionCounts) string {
	if count == nil {
		return "—"
	}
	return fmt.Sprintf("%d / %d", count.ClientToServer, count.ServerToClient)
}

func display(path string, value any) string {
	if value == nil {
		return "—"
	}
	if strings.HasSuffix(path, ".cipher_suites") {
		if values, ok := value.([]any); ok {
			var names []string
			for _, item := range values {
				if number, ok := item.(json.Number); ok {
					n, err := number.Int64()
					if err == nil {
						name := "GREASE"
						if uint16(n) != grease {
							name = tls.CipherSuiteName(uint16(n))
						}
						names = append(names, name)
					}
				}
			}
			if len(names) == len(values) {
				return code(strings.Join(names, ", "))
			}
		}
	}
	switch value := value.(type) {
	case string:
		if strings.HasSuffix(path, ".response") {
			if decoded, err := base64.StdEncoding.DecodeString(value); err == nil && utf8.Valid(decoded) {
				value = string(decoded)
			}
		}
		return code(limit(value, 320))
	case json.Number:
		if strings.HasSuffix(path, ".version") || strings.HasSuffix(path, "_version") {
			if number, err := value.Int64(); err == nil {
				return code(fmt.Sprintf("0x%04X", number))
			}
		}
	}
	b, _ := json.Marshal(value)
	return code(limit(string(b), 320))
}

func limit(s string, length int) string {
	if text := []rune(s); len(text) > length {
		return string(text[:length]) + "…"
	}
	return s
}

func cell(s string) string {
	s = html.EscapeString(s)
	s = strings.ReplaceAll(s, "|", "&#124;")
	s = strings.ReplaceAll(s, "\r", "\\r")
	return strings.ReplaceAll(s, "\n", "\\n")
}

func code(s string) string { return "<code>" + cell(s) + "</code>" }

func (r DistributionReport) writeMarkdown(out *strings.Builder) {
	fmt.Fprintf(out, "\n参考端 %d 个样本，模仿端 %d 个样本。\n", r.RefSamples, r.MimicSamples)
	if r.TestedFields > 0 {
		fmt.Fprintf(out, "\n%d 个双侧变化字段进入置换检验。Bonferroni 阈值为 %.6g。\n", r.TestedFields, r.Threshold)
	}
	fmt.Fprintln(out, "\n| 字段 | 判定 | 观测数（参考 / 模仿） | p 值 | TVD |\n| --- | --- | --- | --- | --- |")
	for _, row := range r.Fields {
		p, tvd := "—", "—"
		if row.PValue != nil && row.TVD != nil {
			p, tvd = fmt.Sprintf("%.6g", *row.PValue), fmt.Sprintf("%.6g", *row.TVD)
		}
		fmt.Fprintf(out, "| %s | %s | %d / %d | %s | %s |\n", code(row.Field), code(string(row.Verdict)), row.RefSamples, row.MimicSamples, p, tvd)
	}
	if len(r.UncomparedFields) > 0 {
		fmt.Fprintln(out, "\n仅一侧有观测的字段")
		fmt.Fprintln(out)
		for _, field := range r.UncomparedFields {
			fmt.Fprintf(out, "- %s\n", code(field))
		}
	}
}
