package tlsinspect

import (
	"bufio"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"hash"
	"io"
	"strings"

	"golang.org/x/crypto/chacha20poly1305"
)

const (
	clientHandshake = "CLIENT_HANDSHAKE_TRAFFIC_SECRET"
	serverHandshake = "SERVER_HANDSHAKE_TRAFFIC_SECRET"
	clientTraffic   = "CLIENT_TRAFFIC_SECRET_0"
	serverTraffic   = "SERVER_TRAFFIC_SECRET_0"
)

type KeyLog map[[32]byte]map[string][]byte

func ParseKeyLog(input io.Reader) (KeyLog, error) {
	keys := make(KeyLog)
	scanner := bufio.NewScanner(input)
	for line := 1; scanner.Scan(); line++ {
		text := strings.TrimSpace(scanner.Text())
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		fields := strings.Fields(text)
		switch fields[0] {
		case clientHandshake, serverHandshake, clientTraffic, serverTraffic, masterSecret:
		default:
			continue
		}
		if len(fields) != 3 {
			return nil, fmt.Errorf("key log line %d: expected label, client random and secret", line)
		}
		random, err := hex.DecodeString(fields[1])
		if err != nil || len(random) != 32 {
			return nil, fmt.Errorf("key log line %d: invalid client random", line)
		}
		secret, err := hex.DecodeString(fields[2])
		if err != nil || (len(secret) != 48 && (fields[0] == masterSecret || len(secret) != 32)) {
			return nil, fmt.Errorf("key log line %d: invalid traffic secret", line)
		}
		id := [32]byte(random)
		if keys[id] == nil {
			keys[id] = make(map[string][]byte)
		}
		keys[id][fields[0]] = secret
	}
	return keys, scanner.Err()
}

type cipherSuite struct {
	hash    func() hash.Hash
	keySize int
	newAEAD func([]byte) (cipher.AEAD, error)
}

func aesGCM(key []byte) (cipher.AEAD, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

var suites = map[uint16]cipherSuite{
	0x1301: {sha256.New, 16, aesGCM},
	0x1302: {sha512.New384, 32, aesGCM},
	0x1303: {sha256.New, chacha20poly1305.KeySize, chacha20poly1305.New},
}

func expandLabel(hash func() hash.Hash, secret []byte, label string, length int) ([]byte, error) {
	fullLabel := "tls13 " + label
	info := binary.BigEndian.AppendUint16(nil, uint16(length))
	info = append(info, byte(len(fullLabel)))
	info = append(info, fullLabel...)
	info = append(info, 0) // Empty context vector.
	return hkdf.Expand(hash, secret, string(info), length)
}

type trafficKey struct {
	suite  cipherSuite
	secret []byte
	aead   cipher.AEAD
	iv     [12]byte
	seq    uint64
}

func makeTrafficKey(suite cipherSuite, secret []byte) (*trafficKey, error) {
	if len(secret) == 0 {
		return nil, nil
	}
	if len(secret) != suite.hash().Size() {
		return nil, fmt.Errorf("traffic secret length %d does not match cipher suite", len(secret))
	}
	key, err := expandLabel(suite.hash, secret, "key", suite.keySize)
	if err != nil {
		return nil, err
	}
	iv, err := expandLabel(suite.hash, secret, "iv", 12)
	if err != nil {
		return nil, err
	}
	aead, err := suite.newAEAD(key)
	if err != nil {
		return nil, err
	}
	return &trafficKey{suite: suite, secret: secret, aead: aead, iv: [12]byte(iv)}, nil
}

func (k *trafficKey) nonce() []byte {
	nonce := k.iv
	sequence := binary.BigEndian.Uint64(nonce[4:]) ^ k.seq
	binary.BigEndian.PutUint64(nonce[4:], sequence)
	return nonce[:]
}

func (k *trafficKey) open(record rawRecord) ([]byte, error) {
	plaintext, err := k.aead.Open(nil, k.nonce(), record.body, record.header)
	if err == nil {
		k.seq++
	}
	return plaintext, err
}

func (k *trafficKey) update() (*trafficKey, error) {
	secret, err := expandLabel(k.suite.hash, k.secret, "traffic upd", k.suite.hash().Size())
	if err != nil {
		return nil, err
	}
	return makeTrafficKey(k.suite, secret)
}
