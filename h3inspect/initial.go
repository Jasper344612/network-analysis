package h3inspect

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
)

const (
	Version1 uint32 = 1
	Version2 uint32 = 0x6b3343cf
)

type initialKeys struct {
	aead cipher.AEAD
	hp   cipher.Block
	iv   [12]byte
}

func deriveInitial(version uint32, dcid []byte, client bool) (initialKeys, error) {
	var saltHex, prefix string
	switch version {
	case Version1:
		saltHex, prefix = "38762cf7f55934b34d179ae6a4c80cadccbb7f0a", "quic "
	case Version2:
		saltHex, prefix = "0dede3def700a6db819381be6e269dcbf9bd2ed9", "quicv2 "
	default:
		return initialKeys{}, fmt.Errorf("unsupported QUIC version %#x", version)
	}
	salt, _ := hex.DecodeString(saltHex)
	initial, err := hkdf.Extract(sha256.New, dcid, salt)
	if err != nil {
		return initialKeys{}, err
	}
	label := "server in"
	if client {
		label = "client in"
	}
	secret, err := expand(initial, label, 32)
	if err != nil {
		return initialKeys{}, err
	}
	key, err := expand(secret, prefix+"key", 16)
	if err != nil {
		return initialKeys{}, err
	}
	iv, err := expand(secret, prefix+"iv", 12)
	if err != nil {
		return initialKeys{}, err
	}
	hp, err := expand(secret, prefix+"hp", 16)
	if err != nil {
		return initialKeys{}, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return initialKeys{}, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return initialKeys{}, err
	}
	mask, err := aes.NewCipher(hp)
	return initialKeys{aead: aead, hp: mask, iv: [12]byte(iv)}, err
}

func expand(secret []byte, label string, size uint16) ([]byte, error) {
	label = "tls13 " + label
	info := binary.BigEndian.AppendUint16(nil, size)
	info = append(info, byte(len(label)))
	info = append(info, label...)
	info = append(info, 0) // Empty context.
	return hkdf.Expand(sha256.New, secret, string(info), int(size))
}

func (k initialKeys) open(packet []byte, offset int, expected uint64) ([]byte, uint64, int, error) {
	if len(packet)-offset < 4+aes.BlockSize {
		return nil, 0, 0, fmt.Errorf("incomplete Initial header protection sample")
	}
	var mask [aes.BlockSize]byte
	k.hp.Encrypt(mask[:], packet[offset+4:offset+4+aes.BlockSize])
	first := packet[0] ^ (mask[0] & 0x0f)
	pnLen := int(first&3) + 1
	header := append([]byte(nil), packet[:offset+pnLen]...)
	header[0] = first
	var truncated uint64
	for i := range pnLen {
		header[offset+i] ^= mask[i+1]
		truncated = truncated<<8 | uint64(header[offset+i])
	}
	pn := packetNumber(truncated, pnLen, expected)
	nonce := k.iv
	binary.BigEndian.PutUint64(nonce[4:], binary.BigEndian.Uint64(nonce[4:])^pn)
	plain, err := k.aead.Open(nil, nonce[:], packet[len(header):], header)
	if err == nil && first&0x0c != 0 {
		err = fmt.Errorf("nonzero Initial reserved bits")
	}
	return plain, pn, pnLen, err
}

func packetNumber(truncated uint64, length int, expected uint64) uint64 {
	window := uint64(1) << (8 * length)
	half := window / 2
	candidate := expected&^(window-1) | truncated
	switch {
	case candidate+half <= expected && candidate+window < 1<<62:
		return candidate + window
	case candidate > expected+half && candidate >= window:
		return candidate - window
	default:
		return candidate
	}
}
