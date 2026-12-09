package tlsinspect

// HandshakeFlightRecords identifies the first handshake's tail in one direction.
type HandshakeFlightRecords struct {
	CCS          *int
	Finished     []int
	FirstAppData *int
	Inferred     bool // TLS 1.2 outer handshake type after CCS, without keys.
}

func (d Direction) HandshakeFlight(version uint16) HandshakeFlightRecords {
	var flight HandshakeFlightRecords
	if version != VersionTLS12 && version != VersionTLS13 {
		return flight
	}
	for _, h := range d.Handshakes {
		if h.Type == "finished" && h.Epoch != "" && h.Error == "" {
			flight.Finished = h.RecordIndices
			break
		}
	}
	for i, r := range d.Records {
		if r.Incomplete {
			break
		}
		if flight.CCS == nil && r.Type == "change_cipher_spec" &&
			(len(flight.Finished) == 0 || i < flight.Finished[0]) {
			flight.CCS = &i
		}
		if r.Type == "application_data" &&
			(version == VersionTLS12 && flight.CCS != nil ||
				version == VersionTLS13 && r.InnerType == "application_data" && r.Epoch == "application") {
			flight.FirstAppData = &i
			break
		}
	}
	if version == VersionTLS12 && len(flight.Finished) == 0 && flight.CCS != nil {
		for i := *flight.CCS + 1; i < len(d.Records); i++ {
			r := d.Records[i]
			if r.Type != "handshake" || r.Incomplete || r.Epoch != "" {
				break
			}
			flight.Finished = append(flight.Finished, i)
		}
		flight.Inferred = len(flight.Finished) > 0
	}
	return flight
}
