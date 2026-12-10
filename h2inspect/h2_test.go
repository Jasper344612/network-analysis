package h2inspect

import (
	"bytes"
	"reflect"
	"testing"

	"golang.org/x/net/http2"
	"golang.org/x/net/http2/hpack"
)

func TestFramesAndContinuations(t *testing.T) {
	var wire, block bytes.Buffer
	wire.WriteString(http2.ClientPreface)
	framer := http2.NewFramer(&wire, nil)
	encoder := hpack.NewEncoder(&block)
	regular := hpack.HeaderField{Name: "x-test", Value: "indexed on the next stream"}
	for _, f := range []hpack.HeaderField{{Name: ":path", Value: "/"}, {Name: ":method", Value: "GET"}, regular} {
		if err := encoder.WriteField(f); err != nil {
			t.Fatal(err)
		}
	}
	first := bytes.Clone(block.Bytes())
	block.Reset()
	if err := encoder.WriteField(regular); err != nil {
		t.Fatal(err)
	}
	priority := http2.PriorityParam{StreamDep: 5, Exclusive: true, Weight: 15}
	for _, err := range []error{
		framer.WriteSettings(http2.Setting{ID: http2.SettingMaxFrameSize, Val: 16384},
			http2.Setting{ID: http2.SettingHeaderTableSize, Val: 4096}),
		framer.WriteHeaders(http2.HeadersFrameParam{StreamID: 1, BlockFragment: first[:3], Priority: priority}),
		framer.WriteContinuation(1, true, first[3:]),
		framer.WriteHeaders(http2.HeadersFrameParam{StreamID: 3, BlockFragment: block.Bytes(), EndHeaders: true}),
		framer.WriteWindowUpdate(0, 1024),
		framer.WritePriority(3, priority),
		framer.WritePing(true, [8]byte{42}),
		framer.WriteDataPadded(1, true, []byte("ok"), []byte{0, 0}),
		framer.WriteRSTStream(3, http2.ErrCodeCancel),
		framer.WriteGoAway(3, http2.ErrCodeNo, []byte("closing")),
	} {
		if err != nil {
			t.Fatal(err)
		}
	}
	d := Inspect(wire.Bytes(), nil).ClientToServer
	wantTypes := []string{"SETTINGS", "HEADERS", "CONTINUATION", "HEADERS", "WINDOW_UPDATE", "PRIORITY", "PING", "DATA", "RST_STREAM", "GOAWAY"}
	var gotTypes []string
	for _, f := range d.Frames {
		if f.Error != "" {
			t.Fatalf("frame %s: %s", f.Type, f.Error)
		}
		gotTypes = append(gotTypes, f.Type)
	}
	if !d.Preface || len(d.Diagnostics) != 0 || !reflect.DeepEqual(gotTypes, wantTypes) {
		t.Fatalf("unexpected frames: %+v", d)
	}
	frames := d.Frames
	if frames[0].Settings[0].ID != uint16(http2.SettingMaxFrameSize) ||
		frames[0].Settings[1].Value != 4096 || frames[1].Priority == nil || frames[1].Priority.Weight != 16 ||
		!reflect.DeepEqual(frames[1].Headers, []Header{{Name: ":path", Value: "/"}, {Name: ":method", Value: "GET"}, {Name: regular.Name, Value: regular.Value}}) ||
		len(frames[3].Headers) != 1 || frames[3].Headers[0].Value != regular.Value ||
		*frames[4].WindowIncrement != 1024 || frames[5].Priority.DependsOn != 5 ||
		frames[6].Flags != uint8(http2.FlagPingAck) || frames[6].PingData[0] != 42 ||
		*frames[7].DataLength != 2 || frames[7].Flags != uint8(http2.FlagDataEndStream|http2.FlagDataPadded) ||
		frames[8].ErrorName != "CANCEL" || *frames[9].LastStreamID != 3 || string(frames[9].DebugData) != "closing" {
		t.Fatalf("unexpected frame fields: %+v", frames)
	}
}

func TestAkamaiFingerprintAndHPACKEncoding(t *testing.T) {
	var wire bytes.Buffer
	wire.WriteString(http2.ClientPreface)
	f := http2.NewFramer(&wire, nil)
	block := []byte{0x3f, 0x61, 0x82, 0x84, 0x01, 0x01, 'x', 0x87, 0x10}
	for _, value := range []string{"x-secret", "sensitive value"} {
		size := hpack.HuffmanEncodeLength(value)
		block = append(block, 0x80|byte(size))
		block = hpack.AppendHuffmanString(block, value)
	}
	for _, err := range []error{
		f.WriteSettings(http2.Setting{ID: 1, Val: 65536}, http2.Setting{ID: 4, Val: 131072}, http2.Setting{ID: 5, Val: 16384}),
		f.WriteWindowUpdate(1, 100), // Only the connection-level update affects the fingerprint.
		f.WriteWindowUpdate(0, 12517377),
		f.WritePriority(3, http2.PriorityParam{Weight: 200}),
		f.WritePriority(5, http2.PriorityParam{Weight: 100}),
		f.WritePriority(7, http2.PriorityParam{}),
		f.WritePriority(9, http2.PriorityParam{StreamDep: 7}),
		f.WritePriority(11, http2.PriorityParam{StreamDep: 3}),
		f.WriteHeaders(http2.HeadersFrameParam{StreamID: 1, BlockFragment: block[:1]}),
		f.WriteContinuation(1, true, block[1:]),
		f.WritePriority(13, http2.PriorityParam{Weight: 90}), // After the first request.
		f.WritePing(false, [8]byte{42}),
	} {
		if err != nil {
			t.Fatal(err)
		}
	}
	p := Inspect(wire.Bytes(), nil)
	const want = "1:65536;4:131072;5:16384|12517377|3:0:0:201,5:0:0:101,7:0:0:1,9:0:7:1,11:0:3:1|m,p,a,s"
	if p.AkamaiFingerprint != want {
		t.Fatalf("Akamai = %q, want %q", p.AkamaiFingerprint, want)
	}
	frames := p.ClientToServer.Frames
	end := len(http2.ClientPreface)
	for _, frame := range frames {
		if frame.Error != "" || frame.StartOffset != end || frame.EndOffset != end+9+int(frame.Length) {
			t.Fatalf("incorrect frame range or parsing: %+v", frame)
		}
		end = frame.EndOffset
	}
	headers := frames[8]
	if !reflect.DeepEqual(headers.DynamicTableSizeUpdates, []uint32{128}) ||
		len(headers.HeaderEncodings) != 5 || len(headers.Headers) != 5 ||
		headers.HeaderEncodings[0].Representation != "indexed" ||
		headers.HeaderEncodings[4] != (HeaderEncoding{Representation: "never_indexed", NameHuffman: true, ValueHuffman: true, NeverIndexed: true}) ||
		headers.Headers[4] != (Header{"x-secret", "sensitive value", true}) {
		t.Fatalf("incorrect HPACK details: %+v", headers)
	}
	truncated := Inspect(wire.Bytes()[:end-1], nil).ClientToServer.Frames
	last := truncated[len(truncated)-1]
	if !last.Incomplete || last.EndOffset != end-1 {
		t.Fatalf("incorrect truncated frame range: %+v", last)
	}
}

func TestCrossDirectionAcknowledgments(t *testing.T) {
	frame := func(kind string, ack bool, payload byte, time int64, chunk int) Frame {
		f := Frame{Type: kind, CompleteNS: &time, CompleteChunkIndex: &chunk}
		if kind == "PING" {
			f.PingData = []byte{payload, 0, 0, 0, 0, 0, 0, 0}
		}
		if ack {
			f.Flags = 1
		}
		return f
	}
	p := Profile{
		ClientToServer: Direction{Frames: []Frame{
			frame("SETTINGS", false, 0, 10, 1),
			frame("SETTINGS", false, 0, 11, 2),
			frame("PING", false, 1, 15, 3),
			frame("PING", false, 2, 17, 5),
			frame("PING", true, 1, 24, 10),
		}},
		ServerToClient: Direction{Frames: []Frame{
			frame("SETTINGS", true, 0, 10, 0), // Orphan, before the first request at the same nanosecond.
			frame("PING", false, 1, 16, 4),    // Same payload, opposite sender.
			frame("SETTINGS", true, 0, 20, 6),
			frame("PING", true, 2, 21, 7), // PING ACKs can arrive out of request order.
			frame("PING", true, 1, 22, 8),
			frame("SETTINGS", true, 0, 23, 9),
		}},
	}
	p.PairAcknowledgments()
	want := []Acknowledgment{
		{"SETTINGS", "c2s", 0, 2, 10}, {"PING", "c2s", 3, 3, 4}, {"PING", "c2s", 2, 4, 7},
		{"SETTINGS", "c2s", 1, 5, 12}, {"PING", "s2c", 1, 4, 8},
	}
	if !reflect.DeepEqual(p.Acknowledgments, want) {
		t.Fatalf("ACK pairs = %+v, want %+v", p.Acknowledgments, want)
	}
}

func TestInspectHPACKIndex(t *testing.T) {
	// 0x04 = without indexing, static name index 4 (:path); 0x05 = static name index 5 (:path).
	block := func(first byte) []byte {
		return []byte{0x82, first, 0x09, '/', 'b', 'a', 's', 'e', 'l', 'i', 'n', 'e'}
	}
	_, enc4, err := inspectHPACK(block(0x04))
	if err != nil {
		t.Fatal(err)
	}
	if len(enc4) != 2 || enc4[0].Index != 2 || enc4[1].Representation != "without_indexing" || enc4[1].Index != 4 {
		t.Fatalf("enc4 = %+v, want index 2 then without_indexing index 4", enc4)
	}

	_, enc5, err := inspectHPACK(block(0x05))
	if err != nil {
		t.Fatal(err)
	}
	if len(enc5) != 2 || enc5[1].Representation != "without_indexing" || enc5[1].Index != 5 {
		t.Fatalf("enc5 = %+v, want without_indexing index 5", enc5)
	}
}
