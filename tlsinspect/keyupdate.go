package tlsinspect

import (
	"encoding/binary"
	"fmt"
)

// KeyUpdateRecord seals a request_update=1 record for a completed TLS 1.3
// handshake. The caller must stop writing through its original TLS endpoint,
// whose write keys will not advance when this record is sent.
func KeyUpdateRecord(c2s, s2c []byte, log KeyLog, client bool) ([]byte, error) {
	p := Inspect(c2s, s2c, log)
	if p.NegotiatedVersion != VersionTLS13 {
		return nil, fmt.Errorf("KeyUpdate requires TLS 1.3")
	}
	cr, _ := frameRecords(c2s)
	sr, _ := frameRecords(s2c)
	ch, sh := findHello(cr, true), findHello(sr, false)
	if ch == nil || sh == nil || sh.HelloRetryRequest || len(ch.Random) != 32 || len(sh.CipherSuites) != 1 {
		return nil, fmt.Errorf("missing TLS 1.3 hello for KeyUpdate")
	}
	suite, ok := suites[sh.CipherSuites[0]]
	if !ok {
		return nil, fmt.Errorf("unsupported TLS 1.3 cipher for KeyUpdate")
	}
	label, direction := serverTraffic, p.ServerToClient
	if client {
		label, direction = clientTraffic, p.ClientToServer
	}
	key, err := makeTrafficKey(suite, log[[32]byte(ch.Random)][label])
	if err != nil {
		return nil, err
	}
	if key == nil || direction.DecryptionStatus != DecryptionFull {
		return nil, fmt.Errorf("incomplete TLS 1.3 write state for KeyUpdate")
	}
	updates := make(map[int]bool)
	complete := false
	for _, m := range direction.Handshakes {
		if m.Type == "finished" && m.Epoch == "handshake" {
			complete = true
		}
		if m.Type == "key_update" && m.KeyUpdateRequest != nil && m.Epoch == "application" {
			updates[m.RecordIndices[len(m.RecordIndices)-1]] = true
		}
	}
	if !complete {
		return nil, fmt.Errorf("missing local Finished for KeyUpdate")
	}
	for i, r := range direction.Records {
		if r.Epoch == "application" {
			key.seq++
			if updates[i] {
				key, err = key.update()
				if err != nil {
					return nil, err
				}
			}
		}
	}
	plain := []byte{keyUpdate, 0, 0, 1, 1, handshakeType}
	header := binary.BigEndian.AppendUint16([]byte{applicationType, 3, 3}, uint16(len(plain)+key.aead.Overhead()))
	return key.aead.Seal(header[:len(header):len(header)], key.nonce(), plain, header), nil
}
