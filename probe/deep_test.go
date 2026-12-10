package probe

import (
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"slices"
	"testing"
	"time"

	"github.com/Jasper344612/network-analysis/timing"
	"github.com/Jasper344612/network-analysis/tlsinspect"

	"golang.org/x/net/http2"
)

func TestClientHelloRetryRequest(t *testing.T) {
	suite := testClientSuite(t, "localhost")
	result, err := exerciseClientCase(t, suite, "server_hello_retry_request",
		func(ctx context.Context, client *tls.Conn) error { return client.HandshakeContext(ctx) })
	if err != nil || !result.Applied || result.HelloRetry == nil || !result.HelloRetry.HandshakeComplete ||
		!result.HelloRetry.SecondClientHello || result.HelloRetry.Retry.SelectedGroup == nil || *result.HelloRetry.Retry.SelectedGroup != uint16(tls.CurveP256) ||
		!slices.Equal(result.HelloRetry.Retry.ClientHelloChanges.AfterKeyShares, []uint16{23}) {
		t.Fatalf("HRR exchange: %+v, close=%s, error=%q, peer error=%v", result.HelloRetry, result.Close, result.Error, err)
	}
}

func TestKeyUpdateProbeBothDirections(t *testing.T) {
	respond := func(ctx context.Context, peer *tls.Conn) error {
		if err := peer.HandshakeContext(ctx); err != nil {
			return err
		}
		// Real crypto/tls updates its receive key, sends request_update=0,
		// then waits for application data or EOF.
		_, err := io.Copy(io.Discard, peer)
		if errors.Is(err, io.ErrUnexpectedEOF) {
			return nil
		}
		return err
	}
	ca, err := newCA(time.Now())
	if err != nil {
		t.Fatal(err)
	}
	cert, err := ca.leaf("probe.example", 1, time.Now().Add(-time.Hour), time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	serverTest, serverErr := exerciseServerCase(t, "key_update_request", func(raw net.Conn) error {
		return respond(t.Context(), tls.Server(raw, &tls.Config{
			Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS13, NextProtos: []string{"h2"},
		}))
	})
	clientTest, clientErr := exerciseClientCase(t, testClientSuite(t, "localhost"), "key_update_request", respond)
	for _, tt := range []struct {
		result Result
		err    error
	}{{serverTest, serverErr}, {clientTest, clientErr}} {
		r := tt.result
		if tt.err != nil || !r.Applied || r.KeyUpdate == nil || !r.KeyUpdate.Replied ||
			r.KeyUpdate.Request != 1 || r.KeyUpdate.PeerMessages != 1 ||
			!slices.Equal(r.KeyUpdate.PeerRequests, []int{0}) || len(r.Alerts) != 0 {
			t.Fatalf("%s KeyUpdate: %+v, result=%+v, peer error=%v", r.Role, r.KeyUpdate, r, tt.err)
		}
	}
}

func TestKeyUpdatePeerClosesWithoutReply(t *testing.T) {
	suite := testClientSuite(t, "localhost")
	result, err := exerciseClientCase(t, suite, "key_update_request", func(ctx context.Context, peer *tls.Conn) error {
		if err := peer.HandshakeContext(ctx); err != nil {
			return err
		}
		// Read the encrypted stimulus without letting crypto/tls reply,
		// then use the regular TLS endpoint to send close_notify.
		var header [5]byte
		if _, err := io.ReadFull(peer.NetConn(), header[:]); err != nil {
			return err
		}
		length := int(header[3])<<8 | int(header[4])
		if _, err := io.CopyN(io.Discard, peer.NetConn(), int64(length)); err != nil {
			return err
		}
		return peer.CloseWrite()
	})
	if err != nil || !result.Applied || result.KeyUpdate == nil || result.KeyUpdate.Replied ||
		result.KeyUpdate.PeerMessages != 0 || result.Close != "close_notify" || result.TCPEnd != "fin" {
		t.Fatalf("KeyUpdate without response: applied=%v KeyUpdate=%+v close=%s tcp_end=%s err=%v",
			result.Applied, result.KeyUpdate, result.Close, result.TCPEnd, err)
	}
}

func TestSessionResumptionProbe(t *testing.T) {
	ca, err := newCA(time.Now())
	if err != nil {
		t.Fatal(err)
	}
	cert, err := ca.leaf("localhost", 1, time.Now().Add(-time.Hour), time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"accepted", "rejected", "no_ticket"} {
		t.Run(mode, func(t *testing.T) {
			cfg := &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS13, SessionTicketsDisabled: mode == "no_ticket"}
			var reconnect [32]byte
			reconnect[0] = 1
			connects := 0
			done := make(chan error, 2)
			dial := func(ctx context.Context) (net.Conn, error) {
				a, b := net.Pipe()
				connects++
				config := cfg
				if connects == 2 && mode == "rejected" {
					config = cfg.Clone()
					config.SetSessionTicketKeys([][32]byte{reconnect})
				}
				go func() {
					defer b.Close()
					peer := tls.Server(b, config)
					done <- peer.HandshakeContext(ctx)
				}()
				return a, nil
			}
			cases, err := SelectCases(ServerCases("localhost"), "session_resumption")
			if err != nil {
				t.Fatal(err)
			}
			r := runServerCase(t.Context(), cases[0], ServerOptions{ServerName: "localhost", Timeout: time.Second, IdleTimeout: testIdle}, dial)
			for range connects {
				if err := <-done; err != nil {
					t.Fatal(err)
				}
			}
			res := r.Resumption
			if connects != 2 || res == nil || !res.ColdHandshake || !res.ReconnectAttempted || res.Resumed != (mode == "accepted") ||
				res.TicketReceived != (mode != "no_ticket") || (res.SelectedIdentity != nil) != (mode == "accepted") ||
				(r.Applied != (mode != "no_ticket")) || res.ClientHelloChanges == nil {
				t.Fatalf("resumption: %+v, result: %+v", res, r)
			}
			if mode != "no_ticket" && (res.SecondOffer == nil || !res.SecondOffer.IsLastExtension ||
				res.SecondOffer.IdentityCount != 1 || res.SecondOffer.BinderCount != 1 ||
				!slices.Contains(res.ClientHelloChanges.AddedExtensions, 41)) {
				t.Fatalf("resumption offer: %+v", res)
			}
		})
	}
}

func TestLongIdleTimelineBothRoles(t *testing.T) {
	ca, err := newCA(time.Now())
	if err != nil {
		t.Fatal(err)
	}
	cert, err := ca.leaf("localhost", 1, time.Now().Add(-time.Hour), time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	for _, role := range []string{RoleServer, RoleClient} {
		t.Run(role, func(t *testing.T) {
			a, b := net.Pipe()
			defer a.Close()
			defer b.Close()
			const setup, idle = 2 * time.Second, 300 * time.Millisecond
			ctx, cancel := context.WithTimeout(t.Context(), setup+idle)
			defer cancel()
			b.SetDeadline(time.Now().Add(setup))
			done := make(chan error, 1)
			go func() {
				defer b.Close()
				cfg := &tls.Config{Certificates: []tls.Certificate{cert}, InsecureSkipVerify: true, NextProtos: []string{"h2"}}
				peer := tls.Server(b, cfg)
				if role == RoleClient {
					peer = tls.Client(b, cfg)
				}
				done <- sendIdleEvents(peer, role == RoleClient)
			}()
			local := &observer{Conn: a, ctx: ctx, idle: testIdle, start: time.Now(), result: newResult(role, LongIdleCase, PhaseH2)}
			local.configureIdle(setup, idle)
			action := tlsServerProbe("localhost", "h2", longIdleH2(idle))
			if role == RoleClient {
				action = tlsClientProbe(cert, false, longIdleH2(idle))
			}
			r := observe(local, action)
			if err := <-done; err != nil {
				t.Fatal(err)
			}
			if r.LongIdle == nil || !r.Applied || r.TCPEnd != "fin" || r.Close != "close_notify" {
				t.Fatalf("long idle: %+v", r)
			}
			got := r.LongIdle
			var kinds []string
			for i, event := range got.Events {
				kinds = append(kinds, event.Kind)
				if event.TimeNS < 0 || i > 0 && event.TimeNS < got.Events[i-1].TimeNS {
					t.Fatalf("out-of-order idle events: %+v", got.Events)
				}
			}
			if !slices.Equal(kinds, []string{"ping", "ping", "goaway", "close_notify", "fin"}) ||
				len(got.PingPeriodNS) != 1 || got.PingPeriodNS[0] != got.Events[1].TimeNS-got.Events[0].TimeNS ||
				got.PingPeriodNS[0] <= 0 {
				t.Fatalf("idle timeline: %+v", got)
			}
		})
	}
}

func TestLargeTLSWriteRecordSizing(t *testing.T) {
	ca, err := newCA(time.Now())
	if err != nil {
		t.Fatal(err)
	}
	cert, err := ca.leaf("localhost", 1, time.Now().Add(-time.Hour), time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	a, b := net.Pipe()
	defer a.Close()
	defer b.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	end, _ := ctx.Deadline()
	a.SetDeadline(end)
	b.SetDeadline(end)
	const size = 256 << 10
	payload := bytes.Repeat([]byte{42}, size)
	done := make(chan error, 1)
	go func() {
		defer b.Close()
		server := tls.Server(b, &tls.Config{Certificates: []tls.Certificate{cert}, DynamicRecordSizingDisabled: true})
		if _, err := io.CopyN(io.Discard, server, size); err != nil {
			done <- err
			return
		}
		_, err := server.Write(payload)
		done <- err
	}()
	recorder := &observer{Conn: a, start: time.Now()}
	client := tls.Client(recorder, &tls.Config{InsecureSkipVerify: true, KeyLogWriter: &recorder.keys})
	if _, err := client.Write(payload); err != nil {
		t.Fatal(err)
	}
	if _, err := io.CopyN(io.Discard, client, size); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	log, err := tlsinspect.ParseKeyLog(&recorder.keys)
	if err != nil {
		t.Fatal(err)
	}
	p := tlsinspect.Inspect(recorder.sent, recorder.result.Response, log)
	c := timing.EncryptedRecordCurve(p.ClientToServer.Records, p.NegotiatedVersion)
	s := timing.EncryptedRecordCurve(p.ServerToClient.Records, p.NegotiatedVersion)
	if p.NegotiatedVersion != tls.VersionTLS13 || c == nil || s == nil || !c.DynamicSizingObserved ||
		c.InitialIncreases < 3 || s.FixedPayloadLimit == nil || *s.FixedPayloadLimit != 16401 || s.LimitRecordCount != size/16384 {
		t.Fatalf("Go TLS write sizes: adaptive=%+v fixed=%+v", c, s)
	}
	up := timing.MeasureDynamicRecordSizing(p.ClientToServer, p.NegotiatedVersion)
	down := timing.MeasureDynamicRecordSizing(p.ServerToClient, p.NegotiatedVersion)
	if up == nil || down == nil || up.Pattern != "ramp-up" || down.Pattern != "fixed-limit" ||
		up.InitialLengths[0] > 2048 || down.FullSizeRecords != size/16384 {
		t.Fatalf("authenticated application records: adaptive=%+v fixed=%+v", up, down)
	}
}

func sendIdleEvents(peer *tls.Conn, asClient bool) error {
	if err := peer.Handshake(); err != nil {
		return err
	}
	read := http2.NewFramer(nil, peer)
	write := http2.NewFramer(peer, nil)
	if asClient {
		if _, err := io.WriteString(peer, http2.ClientPreface); err != nil {
			return err
		}
	} else {
		preface := make([]byte, len(http2.ClientPreface))
		if _, err := io.ReadFull(peer, preface); err != nil {
			return err
		}
	}
	if _, err := read.ReadFrame(); err != nil { // Initial probe SETTINGS.
		return err
	}
	if err := write.WriteSettings(); err != nil {
		return err
	}
	if err := write.WriteSettingsAck(); err != nil {
		return err
	}
	if frame, err := read.ReadFrame(); err != nil {
		return err
	} else if ack, ok := frame.(*http2.SettingsFrame); !ok || !ack.IsAck() {
		return fmt.Errorf("expected SETTINGS ACK, got %T", frame)
	}
	for i := range 2 {
		token := [8]byte{byte(i)}
		if err := write.WritePing(false, token); err != nil {
			return err
		}
		if frame, err := read.ReadFrame(); err != nil {
			return err
		} else if ping, ok := frame.(*http2.PingFrame); !ok || !ping.IsAck() || ping.Data != token {
			return fmt.Errorf("expected matching PING ACK, got %T", frame)
		}
	}
	if err := write.WriteGoAway(0, http2.ErrCodeNo, nil); err != nil {
		return err
	}
	return peer.CloseWrite()
}
