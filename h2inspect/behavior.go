package h2inspect

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/net/http2"
)

func akamaiFingerprint(d Direction) string {
	var settings, priorities, pseudo []string
	window := "00"
	hasSettings, hasWindow := false, false
	for _, frame := range d.Frames {
		if frame.Type == "HEADERS" {
			if frame.Error == "" {
				for _, h := range frame.Headers {
					switch h.Name {
					case ":method", ":authority", ":scheme", ":path":
						pseudo = append(pseudo, h.Name[1:2])
					}
				}
			}
			break
		}
		if frame.Error != "" || frame.Incomplete {
			continue
		}
		switch frame.Type {
		case "SETTINGS":
			if !hasSettings && frame.Flags&uint8(http2.FlagSettingsAck) == 0 {
				hasSettings = true
				for _, setting := range frame.Settings {
					settings = append(settings, fmt.Sprintf("%d:%d", setting.ID, setting.Value))
				}
			}
		case "WINDOW_UPDATE":
			if !hasWindow && frame.StreamID == 0 && frame.WindowIncrement != nil {
				window = strconv.FormatUint(uint64(*frame.WindowIncrement), 10)
				hasWindow = true
			}
		case "PRIORITY":
			if p := frame.Priority; p != nil {
				exclusive := 0
				if p.Exclusive {
					exclusive = 1
				}
				priorities = append(priorities, fmt.Sprintf("%d:%d:%d:%d", frame.StreamID, exclusive, p.DependsOn, p.Weight))
			}
		}
	}
	if !hasSettings || len(pseudo) == 0 {
		return ""
	}
	if len(priorities) == 0 {
		priorities = []string{"0"}
	}
	return strings.Join([]string{strings.Join(settings, ";"), window, strings.Join(priorities, ","), strings.Join(pseudo, ",")}, "|")
}

// NormalizeAkamai removes reserved SETTINGS loaded from older profile files.
func NormalizeAkamai(fingerprint string) string {
	settings, rest, ok := strings.Cut(fingerprint, "|")
	if !ok {
		return fingerprint
	}
	entries := strings.Split(settings, ";")
	regular := slices.DeleteFunc(entries, func(entry string) bool {
		id, _, ok := strings.Cut(entry, ":")
		n, err := strconv.ParseUint(id, 10, 16)
		return ok && err == nil && isGREASESetting(uint16(n))
	})
	return strings.Join(regular, ";") + "|" + rest
}

type Acknowledgment struct {
	Type             string `json:"type"`
	RequestDirection string `json:"request_direction"`
	RequestFrame     int    `json:"request_frame"`
	ACKFrame         int    `json:"ack_frame"` // Index in the opposite direction.
	DelayNS          int64  `json:"delay_ns"`
}

// PairAcknowledgments pairs timed SETTINGS and PINGs across directions. SETTINGS
// acknowledgments follow request order, while PING acknowledgments echo the payload.
func (p *Profile) PairAcknowledgments() {
	type timedFrame struct {
		*Frame
		side, index int
	}
	var frames []timedFrame
	for side, direction := range []Direction{p.ClientToServer, p.ServerToClient} {
		for i := range direction.Frames {
			f := &direction.Frames[i]
			if f.CompleteNS != nil && !f.Incomplete && f.Error == "" && f.StreamID == 0 &&
				(f.Type == "SETTINGS" || f.Type == "PING" && len(f.PingData) == 8) {
				frames = append(frames, timedFrame{f, side, i})
			}
		}
	}
	slices.SortStableFunc(frames, func(a, b timedFrame) int {
		if c := cmp.Compare(*a.CompleteNS, *b.CompleteNS); c != 0 {
			return c
		}
		chunk := func(f *Frame) int {
			if f.CompleteChunkIndex != nil {
				return *f.CompleteChunkIndex
			}
			return math.MaxInt
		}
		return cmp.Compare(chunk(a.Frame), chunk(b.Frame))
	})
	type key struct {
		side          int
		kind, payload string
	}
	pending := make(map[key][]timedFrame)
	p.Acknowledgments = nil
	for _, f := range frames {
		k := key{f.side, f.Type, string(f.PingData)}
		if f.Flags&1 == 0 { // ACK is 0x1 for SETTINGS and PING.
			pending[k] = append(pending[k], f)
			continue
		}
		k.side = 1 - k.side
		queue := pending[k]
		if len(queue) == 0 {
			continue
		}
		request := queue[0]
		if len(queue) == 1 {
			delete(pending, k)
		} else {
			pending[k] = queue[1:]
		}
		p.Acknowledgments = append(p.Acknowledgments, Acknowledgment{
			Type: f.Type, RequestDirection: [2]string{"c2s", "s2c"}[request.side],
			RequestFrame: request.index, ACKFrame: f.index, DelayNS: *f.CompleteNS - *request.CompleteNS,
		})
	}
}
