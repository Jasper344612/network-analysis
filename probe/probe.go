// Package probe measures how TLS peers respond to protocol conformance tests.
package probe

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"syscall"
	"time"

	"github.com/Jasper344612/network-analysis/h2inspect"
	"github.com/Jasper344612/network-analysis/tlsinspect"
	"github.com/Jasper344612/network-analysis/wiretap"

	"golang.org/x/net/http2"
)

const (
	RoleClient = "client"
	RoleServer = "server"

	PhaseConnect       = "connect"
	PhaseClientHello   = "client_hello"
	PhaseHandshake     = "handshake"
	PhasePostHandshake = "post_handshake"
	PhaseH2            = "http2"

	DefaultTimeout     = 2 * time.Second
	DefaultIdleTimeout = 250 * time.Millisecond
	maxResponse        = 1 << 20
)

type Result struct {
	Role               string                 `json:"role,omitempty"` // TLS role of the peer under test.
	CaseID             string                 `json:"case_id,omitempty"`
	Name               string                 `json:"name"`
	Phase              string                 `json:"phase,omitempty"` // Phase targeted by the case.
	Applied            bool                   `json:"applied"`         // The stimulus was sent, or the planned idle phase was reached.
	Response           []byte                 `json:"response,omitempty"`
	Records            []tlsinspect.Record    `json:"records,omitempty"`
	Alerts             []tlsinspect.Alert     `json:"alerts"`
	FirstByteNS        *int64                 `json:"first_byte_ns"`
	ElapsedNS          int64                  `json:"elapsed_ns"`
	Close              string                 `json:"close"`
	TCPEnd             string                 `json:"tcp_end,omitempty"`
	ObservationTimeout bool                   `json:"observation_timeout"`
	TLSVersion         uint16                 `json:"tls_version,omitempty"`
	ALPN               string                 `json:"alpn,omitempty"`
	HelloRetry         *HRRObservation        `json:"hello_retry,omitempty"`
	KeyUpdate          *KeyUpdateObservation  `json:"key_update,omitempty"`
	Resumption         *ResumptionObservation `json:"resumption,omitempty"`
	LongIdle           *IdleObservation       `json:"long_idle,omitempty"`
	TLS12              *TLS12Observation      `json:"tls12,omitempty"`
	H1                 *H1Observation         `json:"h1,omitempty"`
	H2                 *H2Observation         `json:"h2,omitempty"`
	Error              string                 `json:"error,omitempty"`
}

type HRRObservation struct {
	Retry             *tlsinspect.HelloRetry `json:"retry,omitempty"`
	SecondClientHello bool                   `json:"second_client_hello"`
	HandshakeComplete bool                   `json:"handshake_complete"`
}

type KeyUpdateObservation struct {
	Request      uint8 `json:"request"`
	PeerMessages int   `json:"peer_messages"`
	PeerRequests []int `json:"peer_requests,omitempty"`
	Replied      bool  `json:"replied"`
}

type H2Observation struct {
	PeerPreface     bool              `json:"peer_preface,omitempty"`
	PeerSettings    []h2inspect.Frame `json:"peer_settings,omitempty"`
	PeerSettingsACK int               `json:"peer_settings_ack,omitempty"`
	PeerPingACK     int               `json:"peer_ping_ack,omitempty"`
	PeerHeaders     int               `json:"peer_headers,omitempty"`
	PeerErrors      []H2Error         `json:"peer_errors,omitempty"`
	SentErrors      []H2Error         `json:"sent_errors,omitempty"`
}

type H2Error struct {
	Type         string  `json:"type"`
	StreamID     uint32  `json:"stream_id"`
	LastStreamID *uint32 `json:"last_stream_id,omitempty"`
	Code         uint32  `json:"code"`
	Name         string  `json:"name"`
	DebugData    []byte  `json:"debug_data,omitempty"`
}

type observer struct {
	net.Conn
	result             Result
	start              time.Time
	ctx                context.Context
	idle               time.Duration
	readErr            error
	tcpEndNS           *int64
	sent               []byte
	keys               bytes.Buffer
	corrupt            bool
	idleCapture        *wiretap.Trace
	setupDeadline      time.Time
	lastDataNS         int64
	keyUpdateAfterWire int
}

var (
	errResponseLimit = errors.New("response capture limit reached")
	errComplete      = errors.New("observation completed")
)

func (o *observer) Read(p []byte) (int, error) {
	remaining := maxResponse - len(o.result.Response)
	if remaining == 0 {
		o.readErr = errResponseLimit
		return 0, o.readErr
	}
	n, err := o.Conn.Read(p[:min(len(p), remaining)])
	ns := time.Since(o.start).Nanoseconds()
	if n > 0 {
		if o.result.FirstByteNS == nil {
			o.result.FirstByteNS = &ns
		}
		start := len(o.result.Response)
		o.result.Response = append(o.result.Response, p[:n]...)
		if o.idleCapture != nil {
			o.lastDataNS = ns
			o.idleCapture.Events = append(o.idleCapture.Events, wiretap.Event{
				Direction: wiretap.ServerToClient, TimeNS: ns, Kind: "data", Data: o.result.Response[start:],
			})
		}
	}
	if o.idleCapture != nil && err != nil {
		kind := ""
		switch {
		case errors.Is(err, io.EOF):
			kind = "fin"
		case errors.Is(err, syscall.ECONNRESET):
			kind = "rst"
		}
		if kind != "" {
			o.idleCapture.Events = append(o.idleCapture.Events, wiretap.Event{Direction: wiretap.ServerToClient, TimeNS: ns, Kind: kind})
		}
	}
	if o.tcpEndNS == nil && (errors.Is(err, io.EOF) || errors.Is(err, syscall.ECONNRESET)) {
		o.tcpEndNS = &ns
	}
	o.readErr = err
	return n, err
}

func (o *observer) Write(p []byte) (int, error) {
	if o.corrupt {
		o.corrupt = false
		// Handshake completed. The next TLS Write emits a real TLS 1.3
		// application record. Flip a bit in its authentication tag.
		if len(p) < 22 || p[0] != 23 || (int(p[3])<<8|int(p[4])) != len(p)-5 {
			return 0, fmt.Errorf("expected one TLS 1.3 ciphertext record")
		}
		p = bytes.Clone(p)
		p[len(p)-1] ^= 1
	}
	n, err := o.Conn.Write(p)
	o.sent = append(o.sent, p[:min(n, maxResponse-len(o.sent))]...)
	return n, err
}

// watch bounds the wait for a reaction after a case has reached its target
// phase without extending the original deadline.
func (o *observer) watch() {
	deadline := time.Now().Add(o.idle)
	if end, ok := o.ctx.Deadline(); ok && end.Before(deadline) {
		deadline = end
	}
	o.Conn.SetDeadline(deadline)
	if o.ctx.Err() != nil {
		o.Conn.SetDeadline(time.Now())
	}
}

func newResult(role, name, phase string) Result {
	return Result{Role: role, CaseID: name, Name: name, Phase: phase, TCPEnd: "unobserved"}
}

func observe(o *observer, action func(*observer) error) Result {
	defer o.Conn.Close()
	if deadline, ok := o.ctx.Deadline(); ok {
		if !o.setupDeadline.IsZero() && o.setupDeadline.Before(deadline) {
			deadline = o.setupDeadline
		}
		o.Conn.SetDeadline(deadline)
	}
	stop := context.AfterFunc(o.ctx, func() { o.Conn.SetDeadline(time.Now()) })
	defer stop()

	actionErr := action(o)
	end := o.readErr
	if end == nil && !errors.Is(actionErr, errComplete) {
		if isTimeout(actionErr) || errors.Is(actionErr, syscall.ECONNRESET) ||
			errors.Is(actionErr, net.ErrClosed) {
			end = actionErr
		} else {
			io.Copy(io.Discard, o)
			end = o.readErr
		}
	}

	r := o.result
	r.ElapsedNS = time.Since(o.start).Nanoseconds()
	switch {
	case errors.Is(end, io.EOF):
		r.TCPEnd, r.Close = "fin", "fin"
	case errors.Is(end, syscall.ECONNRESET):
		r.TCPEnd, r.Close = "rst", "rst"
	case errors.Is(o.ctx.Err(), context.Canceled):
		r.Close = "canceled"
	case isTimeout(end):
		r.Close, r.ObservationTimeout = "timeout", true
	case errors.Is(end, errResponseLimit):
		r.Close = "response_limit"
	case errors.Is(actionErr, errComplete) && end == nil:
		r.Close = "complete"
	default:
		r.Close = "error"
		if end != nil {
			r.Error = end.Error()
		}
	}
	if actionErr != nil && !errors.Is(actionErr, end) && !errors.Is(actionErr, errComplete) && !errors.Is(actionErr, io.EOF) && r.Error == "" {
		r.Error = actionErr.Error()
	}
	o.inspect(&r)
	for _, alert := range r.Alerts {
		if alert.Code == 0 {
			r.Close = "close_notify"
			break
		}
	}
	if h := r.H1; h != nil && h.ResponseCompleteNS != nil {
		keepAlive := !h.ConnectionClose && h.StatusCode != 101 && r.Close == "timeout"
		h.KeepAlive = &keepAlive
		if o.tcpEndNS != nil {
			delay := max(0, *o.tcpEndNS-*h.ResponseCompleteNS)
			h.ResponseToTCPEndNS = &delay
		}
	}
	return r
}

func isTimeout(err error) bool {
	var ne net.Error
	return errors.Is(err, context.DeadlineExceeded) || errors.As(err, &ne) && ne.Timeout()
}

func looksLikeTLS(b []byte) []byte {
	if len(b) >= 5 && b[0] >= 20 && b[0] <= 24 && b[1] == 3 {
		return b
	}
	return nil
}

func (o *observer) inspect(r *Result) {
	c2s, s2c := looksLikeTLS(o.sent), looksLikeTLS(r.Response)
	if r.Role == RoleClient {
		c2s, s2c = s2c, c2s
	}
	log, _ := tlsinspect.ParseKeyLog(&o.keys) // Only generated by crypto/tls.
	profile := tlsinspect.Inspect(c2s, s2c, log)
	peer := profile.ServerToClient
	if r.Role == RoleClient {
		peer = profile.ClientToServer
	}
	r.Records = peer.Records
	if r.TLS12 != nil {
		r.TLS12.inspect(profile)
		if r.TLSVersion == 0 {
			r.TLSVersion, r.ALPN = profile.NegotiatedVersion, profile.NegotiatedALPN
		}
	}
	for _, record := range r.Records {
		r.Alerts = append(r.Alerts, record.Alerts...)
	}
	if r.Name == "server_hello_retry_request" {
		r.HelloRetry = &HRRObservation{Retry: profile.HelloRetry, HandshakeComplete: r.TLSVersion == tlsinspect.VersionTLS13}
		r.Applied = profile.HelloRetry != nil && profile.HelloRetry.SelectedGroup != nil && *profile.HelloRetry.SelectedGroup == 23
		if profile.HelloRetry != nil {
			r.HelloRetry.SecondClientHello = profile.HelloRetry.ClientHelloChanges != nil
		}
	}
	if r.KeyUpdate != nil {
		for _, m := range peer.Handshakes {
			if m.Type == "key_update" && m.Epoch == "application" && m.StartOffset >= o.keyUpdateAfterWire {
				r.KeyUpdate.PeerMessages++
				if m.KeyUpdateRequest != nil {
					r.KeyUpdate.PeerRequests = append(r.KeyUpdate.PeerRequests, int(*m.KeyUpdateRequest))
					r.KeyUpdate.Replied = r.KeyUpdate.Replied || *m.KeyUpdateRequest == 0
				}
			}
		}
	}
	if r.LongIdle != nil {
		o.inspectIdle(r, peer)
	}
	if r.ALPN != "h2" {
		return
	}
	h := h2inspect.Inspect(profile.ClientToServer.ApplicationData, profile.ServerToClient.ApplicationData)
	in, out := h.ServerToClient, h.ClientToServer
	if r.Role == RoleClient {
		in, out = out, in
	}
	result := H2Observation{PeerPreface: in.Preface, PeerErrors: h2Errors(in.Frames), SentErrors: h2Errors(out.Frames)}
	for _, f := range in.Frames {
		if f.Incomplete || f.Error != "" {
			continue
		}
		switch f.Type {
		case "SETTINGS":
			if f.Flags&uint8(http2.FlagSettingsAck) != 0 {
				result.PeerSettingsACK++
			} else {
				result.PeerSettings = append(result.PeerSettings, f)
			}
		case "PING":
			if f.Flags&uint8(http2.FlagPingAck) != 0 {
				result.PeerPingACK++
			}
		case "HEADERS":
			result.PeerHeaders++
		}
	}
	r.H2 = &result
}

func h2Errors(frames []h2inspect.Frame) []H2Error {
	var found []H2Error
	for _, f := range frames {
		if (f.Type == "GOAWAY" || f.Type == "RST_STREAM") && f.ErrorCode != nil {
			found = append(found, H2Error{f.Type, f.StreamID, f.LastStreamID, *f.ErrorCode, f.ErrorName, f.DebugData})
		}
	}
	return found
}

// SelectCases matches comma-separated case IDs and preserves requested order.
// An empty filter selects the entire matrix in its original order.
func SelectCases[T interface{ CaseName() string }](cases []T, filter string) ([]T, error) {
	if strings.TrimSpace(filter) == "" {
		return cases, nil
	}
	byName := make(map[string]T, len(cases))
	for _, c := range cases {
		byName[c.CaseName()] = c
	}
	var selected []T
	seen := make(map[string]bool)
	for _, name := range strings.Split(filter, ",") {
		name = strings.TrimSpace(name)
		c, exists := byName[name]
		if !exists {
			return nil, fmt.Errorf("unknown case %q", name)
		}
		if !seen[name] {
			selected = append(selected, c)
			seen[name] = true
		}
	}
	return selected, nil
}
