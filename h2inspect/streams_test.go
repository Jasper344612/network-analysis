package h2inspect

import (
	"bytes"
	"slices"
	"testing"

	"golang.org/x/net/http2"
)

func TestStreamConcurrencyAndPriority(t *testing.T) {
	var client, server bytes.Buffer
	client.WriteString(http2.ClientPreface)
	c, s := http2.NewFramer(&client, nil), http2.NewFramer(&server, nil)
	writes := []error{
		c.WriteHeaders(http2.HeadersFrameParam{StreamID: 1, EndHeaders: true, EndStream: true, Priority: http2.PriorityParam{Weight: 20}}),
		c.WriteHeaders(http2.HeadersFrameParam{StreamID: 3, EndHeaders: true, EndStream: true}),
		c.WritePriority(3, http2.PriorityParam{StreamDep: 1, Weight: 99}),
		c.WriteRawFrame(0x10, 0, 0, []byte{0, 0, 0, 3, 'u', '=', '5'}),
		s.WriteHeaders(http2.HeadersFrameParam{StreamID: 1, EndHeaders: true}),
		s.WriteHeaders(http2.HeadersFrameParam{StreamID: 3, EndHeaders: true}),
		s.WriteData(3, false, []byte("a")),
		s.WriteData(1, true, []byte("b")),
		s.WriteRSTStream(3, http2.ErrCodeCancel),
	}
	for _, err := range writes {
		if err != nil {
			t.Fatal(err)
		}
	}
	p := Inspect(client.Bytes(), server.Bytes())
	if p.UniqueStreamCount != 2 || p.ServerToClient.MaxConcurrentStreamsObserved != 2 ||
		!slices.Equal(p.ServerToClient.StreamInterleaveRuns, []StreamRun{{1, 1}, {3, 2}, {1, 1}}) {
		t.Fatalf("directional stream activity: %+v", p)
	}
	for i, at := range []int64{10, 20, 22, 23} {
		p.ClientToServer.Frames[i].CompleteNS = &at
	}
	for i, at := range []int64{15, 30, 34, 35, 40} {
		p.ServerToClient.Frames[i].CompleteNS = &at
	}
	p.SummarizeStreams()
	if p.MaxConcurrentStreamsObserved != 2 ||
		!slices.Equal(p.StreamInterleaveRuns, []StreamRun{{1, 2}, {3, 3}, {1, 1}}) ||
		len(p.PriorityUpdates) != 3 || p.PriorityUpdates[1].Priority.Weight != 100 ||
		p.PriorityUpdates[2].Update.Value != "u=5" || p.PriorityUpdates[2].StreamID != 3 {
		t.Fatalf("cross-direction stream summary: %+v", p.StreamActivity)
	}
	// A sequential second request opens after both halves of stream 1 close.
	*p.ClientToServer.Frames[1].CompleteNS = 36
	*p.ServerToClient.Frames[1].CompleteNS = 37
	*p.ServerToClient.Frames[2].CompleteNS = 38
	*p.ClientToServer.Frames[2].CompleteNS = 38
	*p.ClientToServer.Frames[3].CompleteNS = 39
	p.SummarizeStreams()
	if p.MaxConcurrentStreamsObserved != 1 {
		t.Fatalf("closed stream counted as active: %+v", p.StreamActivity)
	}
}
