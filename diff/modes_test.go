package diff

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/Jasper344612/network-analysis/ext"
	"github.com/Jasper344612/network-analysis/h3inspect"
	"github.com/Jasper344612/network-analysis/probe"
	"github.com/Jasper344612/network-analysis/timing"
	"github.com/Jasper344612/network-analysis/tlsinspect"
	"github.com/Jasper344612/network-analysis/wiretap"

	"golang.org/x/net/http2"
)

func TestModesAgainstSameTLSWireWithAndWithoutKeys(t *testing.T) {
	trace, log := encryptedTrace(t)
	visible, opaque := Inspect(trace, log), Inspect(trace, nil)
	if visible.H2 == nil || visible.H2.AkamaiFingerprint == "" || visible.TLS.NegotiatedALPN != "h2" ||
		len(visible.Timing.AlertToClose) == 0 || visible.TLS.DecryptionStatus != tlsinspect.DecryptionFull {
		t.Fatal("test trace did not expose the TLS 1.3 and H2 inner fields")
	}
	pathGroups := map[Mode]struct {
		require, forbid []string
	}{
		ModeFull:    {[]string{"h2", "tls.negotiated_alpn", "key_update_request", "ticket_lifetime_seconds", "timing.alert_to_close"}, nil},
		ModeShallow: {[]string{"h2", "tls.negotiated_alpn", "tls.decryption_status"}, []string{"handshakes", "records", "timing", "ticket_lifetime_seconds"}},
		ModeHandshake: {[]string{"tls.negotiated_alpn", "ticket_lifetime_seconds", "certificate"},
			[]string{"h2", "key_update_request", "tls.s2c.records", "alert_to_close", "traffic_shape"}},
		ModeExternal: {nil, []string{"h2", "key_update_request", "ticket_lifetime_seconds", "certificate", "decryption_status", "close_notify", "frame_iat_ns"}},
	}
	for mode, paths := range pathGroups {
		t.Run(string(mode), func(t *testing.T) {
			report, err := Compare(visible, opaque, Options{Mode: mode})
			if err != nil || report.Mode != mode {
				t.Fatalf("compare: %+v %v", report, err)
			}
			var names []string
			for _, d := range report.Differences {
				names = append(names, d.Path)
			}
			joined := strings.Join(names, "\n")
			for _, want := range paths.require {
				// When a whole object is missing, its inner keys appear in the
				// value, e.g. a certificate under handshakes[i].
				if !strings.Contains(joined, want) && !strings.Contains(fmt.Sprint(report.Differences), want) {
					t.Errorf("missing %q in %v", want, names)
				}
			}
			for _, forbidden := range paths.forbid {
				if strings.Contains(joined, forbidden) {
					t.Errorf("unexpected %q in %v", forbidden, names)
				}
			}
			if mode == ModeExternal {
				if len(report.Differences) != 0 || report.Left.DecryptionStatus != "" ||
					report.Left.Akamai != "" || report.Left.H2FrameCounts != nil || report.Left.ACKPairs != 0 {
					t.Fatalf("external coverage or differences leaked inner data: %+v", report)
				}
				if md := report.Markdown("a", "b"); strings.Contains(md, "Akamai") || strings.Contains(md, "TLS 解密状态") {
					t.Fatalf("Markdown external report leaked inner coverage: %s", md)
				}
			}
		})
	}
	if report, err := Compare(visible, opaque, Options{}); err != nil || report.Mode != ModeFull {
		t.Fatalf("default mode: %s %v", report.Mode, err)
	}
	if _, err := Compare(visible, opaque, Options{Mode: "unknown"}); err == nil {
		t.Fatal("unrecognized mode accepted")
	}
}

func TestExternalReportsPublicWireAndSuppressesWholeObjects(t *testing.T) {
	trace, log := encryptedTrace(t)
	left := Inspect(trace, log)
	left.Probes = []probe.Result{{
		Name: "key_update_request", Applied: true, Close: "close_notify", ALPN: "inner-probe-alpn",
		H2: &probe.H2Observation{PeerHeaders: 3}, Alerts: []tlsinspect.Alert{{Code: 0, Description: "secret-alert"}},
	}}
	left.H3 = &h3inspect.HTTP3{Streams: []h3inspect.Stream{{Type: "secret-http3"}}}
	trace.Events[2].Data = append(append([]byte{}, trace.Events[2].Data...), 21, 3, 3, 0, 2, 2, 47)
	trace.Events[2].TimeNS += 230
	trace.Events[len(trace.Events)-1].Kind = "rst"
	right := Inspect(trace, nil)
	report, err := Compare(left, right, Options{Mode: ModeExternal})
	if err != nil {
		t.Fatal(err)
	}
	content, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{left.H2.AkamaiFingerprint, "secret-http3", "secret-alert", "inner-probe-alpn",
		"encrypted_extensions", "key_update", "ticket_lifetime_seconds", "inner_padding", "close_notify", "frame_iat_ns", "decryption_status"} {
		if bytes.Contains(content, []byte(secret)) {
			t.Fatalf("external report contains %q: %s", secret, content)
		}
	}
	for _, public := range []string{"illegal_parameter", "chunk_lengths", "record_chunks", "rst", "time_ns"} {
		if !bytes.Contains(content, []byte(public)) {
			t.Errorf("external report lacks %q: %s", public, content)
		}
	}

	// A missing TLS or timing parent must be safe even when the report
	// embeds its complete object as one difference.
	missing, err := Compare(left, Profile{}, Options{Mode: ModeExternal})
	encoded, marshalErr := json.Marshal(missing)
	if err != nil || marshalErr != nil || bytes.Contains(encoded, []byte("inner_type")) ||
		bytes.Contains(encoded, []byte("client_finished")) || bytes.Contains(encoded, []byte("plaintext")) ||
		bytes.Contains(encoded, []byte("application_spans")) {
		t.Fatalf("external missing-parent report: %s, %v, %v", encoded, err, marshalErr)
	}
}

func TestQUICAndProbeModeBoundaries(t *testing.T) {
	wire := wiretap.Trace{Events: []wiretap.Event{
		{Direction: wiretap.ClientToServer, Kind: "data", Data: []byte{0x40, 0x01}, TimeNS: 10},
		{Direction: wiretap.ServerToClient, Kind: "data", Data: []byte{0x40, 0x02}, TimeNS: 50},
	}}
	inspect := func(settings, summary byte, extraTime int64) Profile {
		t.Helper()
		trace := wire
		trace.Events = slices.Clone(wire.Events)
		trace.Events[1].TimeNS += extraTime
		p, err := InspectQUIC(t.Context(), ext.ProtocolTrace{Network: "udp", Trace: trace,
			ApplicationStreams: []ext.ApplicationStream{{Direction: wiretap.ClientToServer, ID: 2, Data: []byte{0, 4, 2, 1, settings}}}})
		if err != nil {
			t.Fatal(err)
		}
		p.QUIC.Versions = []uint32{1}
		n := uint64(summary)
		p.QUIC.ClientHellos = []h3inspect.InitialHello{{Version: 1,
			TransportParameters: []h3inspect.TransportParameter{{ID: 1, Length: 1, Integer: &n, Value: []byte{summary}}}}}
		p.Probes = []probe.Result{{Name: "key_update_request", Phase: "post_handshake", Applied: true, Close: "timeout",
			ALPN: string([]byte{settings}), KeyUpdate: &probe.KeyUpdateObservation{Replied: settings == 1}}}
		return p
	}
	a, b := inspect(1, 4, 0), inspect(2, 5, 400)
	for _, mode := range []Mode{ModeFull, ModeShallow, ModeHandshake, ModeExternal} {
		r, err := Compare(a, b, Options{Mode: mode})
		found := func(prefix string) bool {
			return slices.ContainsFunc(r.Differences, func(d Difference) bool { return strings.HasPrefix(d.Path, prefix) })
		}
		if err != nil || !found("quic.client_hellos") || found("h3.") != (mode == ModeFull) ||
			found("quic.datagrams") != (mode == ModeFull || mode == ModeExternal) || found("probes[") != (mode == ModeFull) {
			t.Errorf("QUIC / probe boundary for %s: %+v %v", mode, r.Differences, err)
		}
	}
	aBase, _ := Aggregate([]Profile{a})
	bBase, _ := Aggregate([]Profile{b})
	aBase.Baseline.Occurrences["h2.akamai.secret-akamai"] = Occurrence{1, 1}
	aBase.Baseline.Occurrences["tls.alpn.secret-alpn"] = Occurrence{1, 1}
	aBase.Baseline.Timing.Metrics["s2c.frame_iat_ns.mean"] = timing.Distribution{Count: 1, Min: 1, Max: 1}
	report, err := Compare(aBase, bBase, Options{Mode: ModeExternal})
	data, _ := json.Marshal(report)
	if err != nil || bytes.Contains(data, []byte("secret-")) || bytes.Contains(data, []byte("frame_iat_ns")) ||
		bytes.Contains(data, []byte("key_update")) || !bytes.Contains(data, []byte("quic.udp_iat_ns")) {
		t.Fatalf("external baseline: %s (%v)", data, err)
	}
}

func encryptedTrace(t *testing.T) (wiretap.Trace, tlsinspect.KeyLog) {
	t.Helper()
	random := bytes.Repeat([]byte{8}, 32)
	hs, app, chs, capp := bytes.Repeat([]byte{1}, 32), bytes.Repeat([]byte{2}, 32),
		bytes.Repeat([]byte{3}, 32), bytes.Repeat([]byte{4}, 32)
	client := append(append([]byte{3, 3}, random...), 0, 0, 2, 0x13, 1, 1, 0, 0, 7, 0, 43, 0, 3, 2, 3, 4)
	server := append(append([]byte{3, 3}, make([]byte, 32)...), 0, 0x13, 1, 0, 0, 6, 0, 43, 0, 2, 3, 4)
	finished := diffHandshake(20, make([]byte, 32))
	c1 := diffRecord(22, diffHandshake(1, client))
	s1 := diffRecord(22, diffHandshake(2, server))
	var h2 bytes.Buffer
	h2.WriteString(http2.ClientPreface)
	framer := http2.NewFramer(&h2, nil)
	if err := framer.WriteSettings(http2.Setting{ID: 4, Val: 1 << 20}); err != nil {
		t.Fatal(err)
	}
	if err := framer.WriteHeaders(http2.HeadersFrameParam{StreamID: 1, EndStream: true, EndHeaders: true, BlockFragment: []byte{0x82, 0x87, 0x84}}); err != nil {
		t.Fatal(err)
	}
	c2 := diffSeal(t, chs, 0, 22, finished)
	c2 = append(c2, diffSeal(t, capp, 0, 23, h2.Bytes())...)
	ee := diffHandshake(8, []byte{0, 9, 0, 16, 0, 5, 0, 3, 2, 'h', '2'})
	cert := diffHandshake(11, []byte{0, 0, 0, 0})
	ticket := diffHandshake(4, []byte{0, 0, 0, 60, 0, 0, 0, 0, 0, 0, 1, 42, 0, 0})
	s2 := diffSeal(t, hs, 0, 22, slices.Concat(ee, cert, finished))
	s2 = append(s2, diffSeal(t, app, 0, 22, ticket)...)
	s2 = append(s2, diffSeal(t, app, 1, 21, []byte{1, 0})...)
	s2 = append(s2, diffSeal(t, app, 2, 22, diffHandshake(24, []byte{0}))...)
	log, err := tlsinspect.ParseKeyLog(strings.NewReader(fmt.Sprintf(
		"CLIENT_HANDSHAKE_TRAFFIC_SECRET %x %x\nSERVER_HANDSHAKE_TRAFFIC_SECRET %x %x\nCLIENT_TRAFFIC_SECRET_0 %x %x\nSERVER_TRAFFIC_SECRET_0 %x %x\n",
		random, chs, random, hs, random, capp, random, app)))
	if err != nil {
		t.Fatal(err)
	}
	return wiretap.Trace{Events: []wiretap.Event{
		{Direction: wiretap.ClientToServer, Kind: "data", Data: c1, TimeNS: 10},
		{Direction: wiretap.ServerToClient, Kind: "data", Data: s1, TimeNS: 20},
		{Direction: wiretap.ClientToServer, Kind: "data", Data: c2, TimeNS: 30},
		{Direction: wiretap.ServerToClient, Kind: "data", Data: s2, TimeNS: 40},
		{Direction: wiretap.ServerToClient, Kind: "fin", TimeNS: 50},
	}}, log
}

func diffRecord(typ byte, body []byte) []byte {
	return append(binary.BigEndian.AppendUint16([]byte{typ, 3, 3}, uint16(len(body))), body...)
}

func diffHandshake(typ byte, body []byte) []byte {
	return append([]byte{typ, 0, 0, byte(len(body))}, body...)
}

func diffSeal(t *testing.T, secret []byte, seq uint64, inner byte, body []byte) []byte {
	t.Helper()
	expand := func(size byte, label string) []byte {
		t.Helper()
		info := append([]byte{0, size, byte(len(label))}, label...)
		key, err := hkdf.Expand(sha256.New, secret, string(append(info, 0)), int(size))
		if err != nil {
			t.Fatal(err)
		}
		return key
	}
	block, err := aes.NewCipher(expand(16, "tls13 key"))
	if err != nil {
		t.Fatal(err)
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		t.Fatal(err)
	}
	iv := expand(12, "tls13 iv")
	binary.BigEndian.PutUint64(iv[4:], binary.BigEndian.Uint64(iv[4:])^seq)
	plain := append(slices.Clone(body), inner)
	header := binary.BigEndian.AppendUint16([]byte{23, 3, 3}, uint16(len(plain)+aead.Overhead()))
	return aead.Seal(slices.Clone(header), iv, plain, header)
}
