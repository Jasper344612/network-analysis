package probe

import (
	"bufio"
	"cmp"
	"crypto/tls"
	"fmt"
	"io"
	"slices"
	"time"

	"github.com/Jasper344612/network-analysis/h2inspect"
	"github.com/Jasper344612/network-analysis/timing"
	"github.com/Jasper344612/network-analysis/tlsinspect"
	"github.com/Jasper344612/network-analysis/wiretap"

	"golang.org/x/net/http2"
	"golang.org/x/net/http2/hpack"
)

const LongIdleCase = "long_idle_after_h2"

type IdleObservation struct {
	StartNS      int64       `json:"start_ns"`
	WindowNS     int64       `json:"window_ns"`
	Events       []IdleEvent `json:"events"`
	firstReadNS  int64
	PingPeriodNS []int64 `json:"ping_period_ns,omitempty"`
}

type IdleEvent struct {
	Kind   string  `json:"kind"`
	TimeNS int64   `json:"time_ns"` // Relative to the start of the idle window.
	Code   *uint32 `json:"code,omitempty"`
}

func (o *observer) configureIdle(setup, idle time.Duration) {
	if idle > 0 {
		o.idleCapture = &wiretap.Trace{}
		o.setupDeadline = time.Now().Add(setup)
	}
}

func (o *observer) beginIdle(window time.Duration) {
	start := time.Now()
	deadline := start.Add(window)
	if end, ok := o.ctx.Deadline(); ok && end.Before(deadline) {
		deadline = end
	}
	o.result.LongIdle = &IdleObservation{
		StartNS: start.Sub(o.start).Nanoseconds(), WindowNS: deadline.Sub(start).Nanoseconds(), Events: []IdleEvent{}, firstReadNS: o.lastDataNS,
	}
	o.result.Applied = true
	_ = o.Conn.SetDeadline(deadline)
	if o.ctx.Err() != nil {
		_ = o.Conn.SetDeadline(time.Now())
	}
}

func longIdleH2(window time.Duration) func(*observer, *tls.Conn) error {
	return func(o *observer, conn *tls.Conn) error {
		asClient := o.result.Role == RoleServer
		prefix := ""
		if asClient {
			prefix = http2.ClientPreface
		}
		wire, err := frameBytes(prefix, settings)
		if err != nil {
			return err
		}
		return exchangeH2(o, conn, wire, false, func(input *bufio.Reader, send sendH2) error {
			if !asClient {
				preface := make([]byte, len(http2.ClientPreface))
				if _, err := io.ReadFull(input, preface); err != nil {
					return err
				}
				if string(preface) != http2.ClientPreface {
					return fmt.Errorf("expected client HTTP/2 connection preface")
				}
			}
			f := http2.NewFramer(nil, input)
			var gotSettings, gotACK bool
			for {
				frame, err := f.ReadFrame()
				if err != nil {
					return err
				}
				switch frame := frame.(type) {
				case *http2.SettingsFrame:
					if frame.IsAck() {
						gotACK = true
					} else {
						if err := send.frames(false, (*http2.Framer).WriteSettingsAck); err != nil {
							return err
						}
						gotSettings = true
					}
				case *http2.PingFrame:
					if !frame.IsAck() {
						data := frame.Data
						if err := send.frames(false, func(f *http2.Framer) error { return f.WritePing(true, data) }); err != nil {
							return err
						}
					}
				case *http2.HeadersFrame:
					if !asClient && frame.StreamEnded() {
						id := frame.StreamID
						if err := send.frames(false, func(f *http2.Framer) error {
							return writeHeaders(f, id, hpack.HeaderField{Name: ":status", Value: "200"})
						}); err != nil {
							return err
						}
					}
				}
				if gotSettings && gotACK && o.result.LongIdle == nil {
					o.beginIdle(window)
				}
			}
		})
	}
}

func (o *observer) inspectIdle(r *Result, peer tlsinspect.Direction) {
	if o.idleCapture == nil {
		return
	}
	p := timing.Inspect(*o.idleCapture)
	d := p.Directions[wiretap.ServerToClient] // Capture only the peer's reads.
	idle := r.LongIdle
	// Frames already buffered by the read completing SETTINGS share that
	// read's timestamp and are observed at the beginning of the idle window.
	recordEvent := func(kind string, ns int64, code *uint32) {
		if ns >= idle.firstReadNS {
			idle.Events = append(idle.Events, IdleEvent{kind, max(0, ns-idle.StartNS), code})
		}
	}
	var frames []h2inspect.Frame
	if r.Role == RoleClient {
		frames = h2inspect.Inspect(peer.ApplicationData, nil).ClientToServer.Frames
	} else {
		frames = h2inspect.Inspect(nil, peer.ApplicationData).ServerToClient.Frames
	}
	for _, f := range frames {
		if f.Incomplete || f.Error != "" {
			continue
		}
		t, ok := d.ObserveApplication(peer, f.StartOffset, f.EndOffset)
		if !ok {
			continue
		}
		switch f.Type {
		case "PING":
			if f.Flags&uint8(http2.FlagPingAck) == 0 {
				recordEvent("ping", t.CompleteNS, nil)
			}
		case "GOAWAY":
			recordEvent("goaway", t.CompleteNS, f.ErrorCode)
		}
	}
	for _, record := range peer.Records {
		for _, alert := range record.Alerts {
			if t, ok := d.Observe(record.StartOffset, record.EndOffset); ok && alert.Code == 0 {
				recordEvent("close_notify", t.CompleteNS, nil)
			}
		}
	}
	for _, event := range p.Events {
		if event.Kind == "fin" || event.Kind == "rst" {
			recordEvent(event.Kind, event.TimeNS, nil)
		}
	}
	slices.SortStableFunc(idle.Events, func(a, b IdleEvent) int { return cmp.Compare(a.TimeNS, b.TimeNS) })
	var previous *int64
	for _, event := range idle.Events {
		if event.Kind == "ping" {
			if previous != nil {
				idle.PingPeriodNS = append(idle.PingPeriodNS, event.TimeNS-*previous)
			}
			previous = &event.TimeNS
		}
	}
}
