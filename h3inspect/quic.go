// Package h3inspect inspects QUIC wire traces and separately supplied HTTP/3 plaintext.
package h3inspect

import (
	"context"
	"fmt"
	"slices"

	"github.com/Jasper344612/network-analysis/ext"
	"github.com/Jasper344612/network-analysis/timing"
	"github.com/Jasper344612/network-analysis/wiretap"
)

type Profile struct {
	QUIC QUICProfile `json:"quic"`
	H3   *HTTP3      `json:"h3,omitempty"`
}

type QUICProfile struct {
	Versions      []uint32                                  `json:"versions,omitempty"`
	Datagrams     []Datagram                                `json:"datagrams"`
	ClientHellos  []InitialHello                            `json:"client_hellos,omitempty"`
	ServerHellos  []InitialHello                            `json:"server_hellos,omitempty"`
	IATNS         map[wiretap.Direction]timing.Distribution `json:"iat_ns,omitempty"`
	DatagramIATNS timing.Distribution                       `json:"datagram_iat_ns"`
	Diagnostics   []string                                  `json:"diagnostics,omitempty"`
}

type Datagram struct {
	Direction wiretap.Direction `json:"direction"`
	TimeNS    int64             `json:"time_ns"`
	Length    int               `json:"length"`
	Packets   []Packet          `json:"packets,omitempty"`
}

type Inspector struct{}

var _ ext.ProtocolInspector = Inspector{}

func (Inspector) Inspect(ctx context.Context, input ext.ProtocolTrace) (any, error) {
	if input.Network != "udp" {
		return nil, fmt.Errorf("QUIC inspection expects network udp, got %q", input.Network)
	}
	q, err := Inspect(ctx, input.Trace, input.ApplicationStreams)
	if err != nil {
		return nil, err
	}
	return q, nil
}

type initialSpace struct {
	version   uint32
	keyDCID   string
	clientKey initialKeys
	serverKey initialKeys
	fragments [2][]cryptoFragment
}

type connectionID struct {
	version uint32
	id      string
}

type initialState struct {
	keys        map[connectionID]*initialSpace
	destination map[connectionID]*initialSpace
	clientSCIDs map[string][]*initialSpace
	spaces      []*initialSpace
	expected    [2]uint64
}

func (s *initialState) space(version uint32, dcid string) (*initialSpace, error) {
	id := connectionID{version, dcid}
	if existing := s.keys[id]; existing != nil {
		return existing, nil
	}
	client, err := deriveInitial(version, []byte(dcid), true)
	if err != nil {
		return nil, err
	}
	server, err := deriveInitial(version, []byte(dcid), false)
	if err != nil {
		return nil, err
	}
	space := &initialSpace{version: version, keyDCID: dcid, clientKey: client, serverKey: server}
	s.keys[id] = space
	s.spaces = append(s.spaces, space)
	return space, nil
}

// Inspect expects one QUIC connection per trace and one data event per UDP
// datagram. Initial keys are public. Application streams must be supplied separately.
func Inspect(ctx context.Context, trace wiretap.Trace, streams []ext.ApplicationStream) (Profile, error) {
	var p Profile
	q := &p.QUIC
	q.Datagrams = []Datagram{}
	state := initialState{
		keys: make(map[connectionID]*initialSpace), destination: make(map[connectionID]*initialSpace),
		clientSCIDs: make(map[string][]*initialSpace),
	}
	times := make(map[wiretap.Direction][]int64)
	var allTimes []int64
	for _, e := range trace.Events {
		if err := ctx.Err(); err != nil {
			return Profile{}, err
		}
		if e.Kind != "data" || e.Direction != wiretap.ClientToServer && e.Direction != wiretap.ServerToClient {
			continue
		}
		d := Datagram{Direction: e.Direction, TimeNS: e.TimeNS, Length: len(e.Data)}
		for data := e.Data; len(data) > 0; {
			h, err := parseHeader(data)
			if h.Version != 0 && !slices.Contains(q.Versions, h.Version) {
				q.Versions = append(q.Versions, h.Version)
			}
			if err == nil && h.Type == "initial" {
				err = state.decrypt(data[:h.Length], &h, e.Direction == wiretap.ClientToServer, len(q.Datagrams))
			}
			if err != nil {
				h.Error = err.Error()
			}
			d.Packets = append(d.Packets, h.Packet)
			data = data[h.Length:]
		}
		q.Datagrams = append(q.Datagrams, d)
		times[e.Direction] = append(times[e.Direction], e.TimeNS)
		allTimes = append(allTimes, e.TimeNS)
	}
	for _, space := range state.spaces {
		for side, target := range []*[]InitialHello{&q.ClientHellos, &q.ServerHellos} {
			h, err := initialHellos(space.fragments[side], space.version, q.Datagrams, side == 0)
			*target = append(*target, h...)
			if err != nil {
				q.Diagnostics = append(q.Diagnostics, err.Error())
			}
		}
	}
	q.DatagramIATNS = timing.SummarizeIAT(allTimes)
	q.IATNS = make(map[wiretap.Direction]timing.Distribution, len(times))
	for direction, t := range times {
		q.IATNS[direction] = timing.SummarizeIAT(t)
	}
	if len(streams) > 0 {
		h := InspectHTTP3(streams)
		p.H3 = &h
	}
	return p, nil
}

func (s *initialState) decrypt(data []byte, h *header, client bool, event int) error {
	id := connectionID{h.Version, string(h.dcid)}
	var candidates []*initialSpace
	side := 1
	if client {
		side = 0
		space := s.destination[id]
		if space == nil {
			var err error
			space, err = s.space(h.Version, id.id)
			if err != nil {
				return err
			}
		}
		candidates = []*initialSpace{space}
	} else {
		for _, previous := range s.clientSCIDs[id.id] {
			// A compatible version change also changes the salt and labels.
			space, err := s.space(h.Version, previous.keyDCID)
			if err != nil {
				return err
			}
			if !slices.Contains(candidates, space) {
				candidates = append(candidates, space)
			}
		}
	}
	if len(candidates) == 0 {
		return fmt.Errorf("client Initial DCID was not observed")
	}
	for _, space := range slices.Backward(candidates) {
		keys := space.serverKey
		if client {
			keys = space.clientKey
		}
		plain, number, pnLen, err := keys.open(data, h.pnOffset, s.expected[side])
		if err != nil {
			continue
		}
		s.expected[side] = max(s.expected[side], number+1)
		h.PacketNumber, h.PacketNumberLength = &number, pnLen
		if client {
			scid := string(h.scid)
			if !slices.Contains(s.clientSCIDs[scid], space) {
				s.clientSCIDs[scid] = append(s.clientSCIDs[scid], space)
			}
		} else {
			// The client starts addressing packets to the server's SCID.
			// Packet protection still uses the client Initial's key DCID.
			s.destination[connectionID{h.Version, string(h.scid)}] = space
		}
		fragments, err := readInitialFrames(plain, &h.Packet, event)
		space.fragments[side] = append(space.fragments[side], fragments...)
		return err
	}
	return fmt.Errorf("QUIC Initial authentication failed")
}
