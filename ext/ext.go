// Package ext defines integration points for optional protocol and transport
// measurements.
package ext

import (
	"context"
	"time"

	"github.com/Jasper344612/network-analysis/timing"
	"github.com/Jasper344612/network-analysis/wiretap"
)

type PacketTelemetry struct {
	RTT             *time.Duration
	SegmentLengths  map[wiretap.Direction][]int
	Retransmissions map[wiretap.Direction]uint64
}

// PacketTelemetryProvider correlates packet captures or TCP_INFO with a trace.
// Nil fields represent unavailable measurements.
type PacketTelemetryProvider interface {
	Telemetry(context.Context, wiretap.Trace) (PacketTelemetry, error)
}

// ProtocolTrace keeps wire event order. A datagram transport uses one data
// event per datagram so that packet boundaries remain available to inspectors.
type ProtocolTrace struct {
	Network            string
	Trace              wiretap.Trace
	ApplicationStreams []ApplicationStream
}

// ApplicationStream is a separate, already decrypted stream starting at offset
// zero. Supply one reassembled byte stream per stream ID and sending direction.
type ApplicationStream struct {
	Direction wiretap.Direction `json:"direction"`
	ID        uint64            `json:"id"`
	Data      []byte            `json:"data"`
}

// ProtocolInspector returns protocol-specific data, such as an H3/QUIC profile.
type ProtocolInspector interface {
	Inspect(context.Context, ProtocolTrace) (any, error)
}

// TrafficShapeConsumer accepts an observed shape for a traffic shaper.
type TrafficShapeConsumer interface {
	ConsumeTrafficShape(context.Context, timing.TrafficShape) error
}
