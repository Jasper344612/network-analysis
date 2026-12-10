package probe

import (
	"context"
	"crypto/tls"
	"io"
	"net"
	"time"

	"github.com/Jasper344612/network-analysis/tlsinspect"
)

type ResumptionObservation struct {
	ColdHandshake      bool                    `json:"cold_handshake"`
	TicketReceived     bool                    `json:"ticket_received"`
	ReconnectAttempted bool                    `json:"reconnect_attempted"`
	Resumed            bool                    `json:"resumed"`
	ColdError          string                  `json:"cold_error,omitempty"`
	SecondOffer        *tlsinspect.PSK         `json:"second_offer,omitempty"`
	SelectedIdentity   *uint16                 `json:"selected_identity,omitempty"`
	ClientHelloChanges *tlsinspect.HelloChange `json:"client_hello_changes,omitempty"`
}

type ticketCache struct {
	tls.ClientSessionCache
	received bool
}

func (c *ticketCache) Put(key string, session *tls.ClientSessionState) {
	c.received = c.received || session != nil
	c.ClientSessionCache.Put(key, session)
}

func runResumption(ctx context.Context, opts ServerOptions, dial func(context.Context) (net.Conn, error)) Result {
	start := time.Now()
	observation := new(ResumptionObservation)
	cache := &ticketCache{ClientSessionCache: tls.NewLRUClientSessionCache(1)}
	config := &tls.Config{
		ServerName: opts.ServerName, NextProtos: []string{"h2", "http/1.1"}, ClientSessionCache: cache,
		MinVersion: tls.VersionTLS13, MaxVersion: tls.VersionTLS13, InsecureSkipVerify: true,
	}
	var coldHello tlsinspect.Handshake
	run := func(cold bool) Result {
		ctx, cancel := context.WithTimeout(ctx, opts.Timeout)
		defer cancel()
		result := newResult(RoleServer, sessionResumptionCase, PhaseHandshake)
		result.Resumption = observation
		raw, err := dial(ctx)
		if err != nil {
			result.Close, result.Error, result.ObservationTimeout = "dial_error", err.Error(), isTimeout(err)
			return result
		}
		o := &observer{Conn: raw, ctx: ctx, idle: opts.IdleTimeout, result: result, start: start}
		return observe(o, func(o *observer) error {
			cfg := config.Clone()
			cfg.KeyLogWriter = &o.keys
			conn := tls.Client(o, cfg)
			err := conn.HandshakeContext(ctx)
			o.watch()
			var hello tlsinspect.Handshake
			wire := tlsinspect.Inspect(o.sent, o.result.Response, nil)
			for _, m := range wire.ClientToServer.Handshakes {
				if m.Type == "client_hello" && m.Hello != nil {
					hello = m
					break
				}
			}
			if cold {
				coldHello, observation.ColdHandshake = hello, err == nil
			} else {
				if hello.Hello != nil {
					observation.SecondOffer = hello.Hello.PSK
				}
				observation.SelectedIdentity = wire.SelectedIdentity
				observation.ClientHelloChanges = tlsinspect.CompareHellos(coldHello, hello)
				o.result.Applied = observation.SecondOffer != nil
			}
			if err != nil {
				return err
			}
			state := conn.ConnectionState()
			o.result.TLSVersion, o.result.ALPN = state.Version, state.NegotiatedProtocol
			if !cold {
				observation.Resumed = state.DidResume
				return errComplete
			}
			// Tickets are processed through Read. For h2, send the preface
			// and wait for PING/SETTINGS replies as on a normal connection.
			if !cache.received && state.NegotiatedProtocol == "h2" {
				return h2Baseline(o, conn)
			}
			if !cache.received {
				_, err := io.Copy(io.Discard, conn)
				return err
			}
			return errComplete
		})
	}
	result := run(true)
	observation.TicketReceived = cache.received
	observation.ColdError = result.Error
	if observation.ColdHandshake && ctx.Err() == nil {
		observation.ReconnectAttempted = true
		result = run(false)
	} else {
		result.Applied = false
	}
	result.ElapsedNS = time.Since(start).Nanoseconds()
	return result
}
