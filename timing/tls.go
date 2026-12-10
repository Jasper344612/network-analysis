package timing

import (
	"cmp"
	"slices"
	"sort"

	"github.com/Jasper344612/network-analysis/tlsinspect"
	"github.com/Jasper344612/network-analysis/wiretap"
)

// AddTLS correlates the TLS parser's wire offsets with TCP reads.
func (p *TimingProfile) AddTLS(t tlsinspect.Profile) {
	var recordTimes []int64
	closures := p.closures()
	p.AlertToClose = nil
	for _, input := range []struct {
		dir wiretap.Direction
		tls tlsinspect.Direction
	}{{wiretap.ClientToServer, t.ClientToServer}, {wiretap.ServerToClient, t.ServerToClient}} {
		d := p.Directions[input.dir]
		d.RecordChunks = make([]int, len(input.tls.Records))
		d.RecordsPerChunk = make([]int, len(d.Chunks))
		d.WholeRecordsPerChunk = make([]int, len(d.Chunks))
		d.HandshakeRecords = make([]int, len(input.tls.Handshakes))
		d.HandshakesPerRecord = make([]int, len(input.tls.Records))
		shape := p.TrafficShape.Directions[input.dir]
		shape.EncryptedRecordCurve = EncryptedRecordCurve(input.tls.Records, t.NegotiatedVersion)
		shape.DynamicRecordSizing = MeasureDynamicRecordSizing(input.tls, t.NegotiatedVersion)
		d.HandshakeFlightCoalescing = d.MeasureHandshakeFlight(input.tls, t.NegotiatedVersion)
		var times []int64
		for i, record := range input.tls.Records {
			first, stop, ok := d.chunkRange(record.StartOffset, record.EndOffset)
			if !ok {
				continue
			}
			d.RecordChunks[i] = stop - first
			for j := first; j < stop; j++ {
				d.RecordsPerChunk[j]++
			}
			if stop-first == 1 && !record.Incomplete {
				d.WholeRecordsPerChunk[first]++
			}
			if record.Incomplete {
				continue
			}
			time, _ := d.Observe(record.StartOffset, record.EndOffset)
			times = append(times, time.CompleteNS)
			if record.Epoch == "handshake" && record.InnerType == "handshake" {
				d.Mark("encrypted_flight", time)
			}
			for _, alert := range record.Alerts {
				if alert.Code == 0 {
					d.Mark("close_notify", time)
				}
				p.linkAlert(closures, input.dir, i, alert.Code, time)
			}
		}
		helloCount := 0
		for i, h := range input.tls.Handshakes {
			d.HandshakeRecords[i] = len(h.RecordIndices)
			for _, recordIndex := range h.RecordIndices {
				d.HandshakesPerRecord[recordIndex]++
			}
			switch h.Type {
			case "client_hello":
				if h.Hello != nil && h.Error == "" {
					helloCount++
					name := h.Type
					if helloCount == 2 {
						name = "second_client_hello"
					}
					d.markHandshake(name, h, input.tls.Records)
				}
			case "server_hello":
				if h.Hello != nil && h.Error == "" {
					if h.Hello.HelloRetryRequest {
						d.markHandshake("hello_retry_request", h, input.tls.Records)
					} else {
						d.markHandshake(h.Type, h, input.tls.Records)
					}
				}
			case "finished":
				name := "server_finished"
				if input.dir == wiretap.ClientToServer {
					name = "client_finished"
				}
				d.markHandshake(name, h, input.tls.Records)
			}
		}
		d.Tickets = d.ticketTimes(input.tls)
		if len(input.tls.ApplicationSpans) > 0 {
			if time, ok := d.ObserveApplication(input.tls, 0, 1); ok {
				d.Mark("first_app_data", time)
			}
		}
		p.TrafficShape.Directions[input.dir].RecordIATNS = iat(times)
		recordTimes = append(recordTimes, times...)
	}
	p.TrafficShape.RecordIATNS = iat(recordTimes)
}

func (d *DirectionTiming) markHandshake(name string, h tlsinspect.Handshake, records []tlsinspect.Record) {
	if time, ok := d.observeHandshake(h, records); ok {
		d.Mark(name, time)
	}
}

func (d *DirectionTiming) observeHandshake(h tlsinspect.Handshake, records []tlsinspect.Record) (Observation, bool) {
	end := h.EndOffset
	if h.Epoch != "" && len(h.RecordIndices) > 0 {
		end = records[h.RecordIndices[len(h.RecordIndices)-1]].EndOffset
	}
	return d.Observe(h.StartOffset, end)
}

func (d *DirectionTiming) ticketTimes(t tlsinspect.Direction) []TicketTiming {
	// A ticket is in the handshake batch if its records and the initial
	// Finished share a captured read chunk in this direction.
	finishedChunks := make(map[int]bool)
	var tickets []TicketTiming
	for i, h := range t.Handshakes {
		switch {
		case h.Type == "finished" && h.Epoch == "handshake":
			for _, ri := range h.RecordIndices {
				r := t.Records[ri]
				first, stop, ok := d.chunkRange(r.StartOffset, r.EndOffset)
				if ok {
					for j := first; j < stop; j++ {
						finishedChunks[j] = true
					}
				}
			}
		case h.Type == "new_session_ticket":
			observation, ok := d.observeHandshake(h, t.Records)
			if !ok {
				continue
			}
			ticket := TicketTiming{HandshakeIndex: i, Time: observation}
			if len(finishedChunks) > 0 {
				same := false
				for _, ri := range h.RecordIndices {
					r := t.Records[ri]
					first, stop, ok := d.chunkRange(r.StartOffset, r.EndOffset)
					if ok {
						for j := first; j < stop; j++ {
							same = same || finishedChunks[j]
						}
					}
				}
				ticket.SameChunkAsFinished = &same
			}
			tickets = append(tickets, ticket)
		}
	}
	return tickets
}

// ObserveApplication locates the first ciphertext content byte and waits for
// the final record's authentication tag before declaring completion.
func (d *DirectionTiming) ObserveApplication(t tlsinspect.Direction, start, end int) (Observation, bool) {
	wireStart, wireEnd, ok := t.ApplicationWireRange(start, end)
	if !ok {
		return Observation{}, false
	}
	return d.Observe(wireStart, wireEnd)
}

type closeEvent struct {
	index int
	Event
}

func (p *TimingProfile) closures() [][]closeEvent {
	byType := make(map[string][]closeEvent)
	for i, event := range p.Events {
		switch event.Kind {
		case "eof", "fin", "rst":
			key := string(event.Direction) + "." + event.Kind
			byType[key] = append(byType[key], closeEvent{i, event})
		}
	}
	var out [][]closeEvent
	for _, dir := range directions {
		for _, kind := range []string{"eof", "fin", "rst"} {
			if group := byType[string(dir)+"."+kind]; len(group) > 0 {
				slices.SortFunc(group, func(a, b closeEvent) int {
					if c := cmp.Compare(a.TimeNS, b.TimeNS); c != 0 {
						return c
					}
					return cmp.Compare(a.index, b.index)
				})
				out = append(out, group)
			}
		}
	}
	return out
}

func (p *TimingProfile) linkAlert(groups [][]closeEvent, dir wiretap.Direction, record int, code uint8, t Observation) {
	for _, group := range groups {
		i := sort.Search(len(group), func(i int) bool {
			e := group[i]
			return e.TimeNS > t.CompleteNS || e.TimeNS == t.CompleteNS && e.index > t.CompleteEvent
		})
		if i < len(group) {
			e := group[i]
			p.AlertToClose = append(p.AlertToClose, AlertToClose{dir, record, code, e.Direction, e.Kind, e.index, e.TimeNS - t.CompleteNS})
		}
	}
}

// HandshakeFlightCoalescing counts observed read chunks, including a chunk
// shared by two or three TLS records just once in the total.
type HandshakeFlightCoalescing struct {
	CCSChunks          []int `json:"ccs_chunks,omitempty"`
	FinishedChunks     []int `json:"finished_chunks"`
	FirstAppDataChunks []int `json:"first_app_data_chunks,omitempty"`
	ChunkCount         int   `json:"chunk_count"`
	FinishedInferred   bool  `json:"finished_inferred,omitempty"`
}

func (d *DirectionTiming) MeasureHandshakeFlight(t tlsinspect.Direction, version uint16) *HandshakeFlightCoalescing {
	flight := t.HandshakeFlight(version)
	if len(flight.Finished) == 0 {
		return nil
	}
	all := make(map[int]bool)
	chunks := func(indices []int) []int {
		var result []int
		for _, i := range indices {
			if i < 0 || i >= len(t.Records) {
				return nil
			}
			r := t.Records[i]
			first, stop, ok := d.chunkRange(r.StartOffset, r.EndOffset)
			if !ok {
				return nil
			}
			for _, chunk := range d.Chunks[first:stop] {
				id := chunk.ChunkIndex
				if len(result) == 0 || result[len(result)-1] != id {
					result = append(result, id)
				}
				all[id] = true
			}
		}
		return result
	}
	out := &HandshakeFlightCoalescing{FinishedInferred: flight.Inferred}
	out.FinishedChunks = chunks(flight.Finished)
	if len(out.FinishedChunks) == 0 {
		return nil
	}
	if flight.CCS != nil {
		out.CCSChunks = chunks([]int{*flight.CCS})
	}
	if flight.FirstAppData != nil {
		out.FirstAppDataChunks = chunks([]int{*flight.FirstAppData})
	}
	out.ChunkCount = len(all)
	return out
}
