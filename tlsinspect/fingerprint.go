package tlsinspect

import (
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

type JA3Fingerprint struct {
	String string `json:"string"`
	MD5    string `json:"md5"`
}

func fingerprintJA3(h *Hello) JA3Fingerprint {
	points := make([]string, 0, len(h.ECPointFormats))
	for _, point := range h.ECPointFormats {
		points = append(points, strconv.Itoa(point))
	}
	raw := strings.Join([]string{
		strconv.Itoa(int(h.LegacyVersion)),
		codeList(withoutGREASE(h.CipherSuites), false),
		codeList(withoutGREASE(extensionIDs(h)), false),
		codeList(withoutGREASE(h.SupportedGroups), false),
		strings.Join(points, "-"),
	}, ",")
	return JA3Fingerprint{String: raw, MD5: fmt.Sprintf("%x", md5.Sum([]byte(raw)))}
}

func fingerprintJA4(h *Hello) string {
	return clientJA4(h, "t")
}

// QUICJA4 fingerprints the ClientHello carried in QUIC CRYPTO frames.
func QUICJA4(h *Hello) string { return clientJA4(h, "q") }

func clientJA4(h *Hello, transport string) string {
	ciphers := withoutGREASE(h.CipherSuites)
	extensions := withoutGREASE(extensionIDs(h))
	destination := "i"
	if slices.Contains(extensions, 0) {
		destination = "d"
	}
	prefix := fmt.Sprintf("%s%s%s%02d%02d%s", transport, fingerprintVersion(h), destination,
		min(99, len(ciphers)), min(99, len(extensions)), fingerprintALPN(h.ALPN))
	slices.Sort(ciphers)
	extensions = slices.DeleteFunc(extensions, func(id uint16) bool { return id == 0 || id == 16 })
	slices.Sort(extensions)
	extensionInput := codeList(extensions, true)
	if sig := withoutGREASE(h.SignatureSchemes); len(extensions) > 0 && len(sig) > 0 {
		extensionInput += "_" + codeList(sig, true)
	}
	return prefix + "_" + fingerprintHash(codeList(ciphers, true)) + "_" + fingerprintHash(extensionInput)
}

func fingerprintJA4S(h *Hello) string {
	// JA4S preserves the ServerHello extension order, including GREASE.
	extensions := extensionIDs(h)
	return fmt.Sprintf("t%s%02d%s_%04x_%s", fingerprintVersion(h), min(99, len(extensions)),
		fingerprintALPN(h.ALPN), h.CipherSuites[0], fingerprintHash(codeList(extensions, true)))
}

func fingerprintVersion(h *Hello) string {
	version := h.LegacyVersion
	if supported := withoutGREASE(h.SupportedVersions); len(supported) > 0 {
		version = slices.Max(supported)
	}
	switch version {
	case 0x0304:
		return "13"
	case 0x0303:
		return "12"
	case 0x0302:
		return "11"
	case 0x0301:
		return "10"
	case 0x0300:
		return "s3"
	case 0x0002:
		return "s2"
	default:
		return "00"
	}
}

func fingerprintALPN(protocols []string) string {
	if len(protocols) == 0 || protocols[0] == "" {
		return "00"
	}
	p := protocols[0]
	first, last := p[0], p[len(p)-1]
	alnum := func(b byte) bool {
		return '0' <= b && b <= '9' || 'A' <= b && b <= 'Z' || 'a' <= b && b <= 'z'
	}
	if alnum(first) && alnum(last) {
		return string([]byte{first, last})
	}
	const digits = "0123456789abcdef"
	return string([]byte{digits[first>>4], digits[last&15]})
}

func fingerprintHash(value string) string {
	if value == "" {
		return "000000000000"
	}
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:6])
}

func extensionIDs(h *Hello) []uint16 {
	ids := make([]uint16, 0, len(h.Extensions))
	for _, extension := range h.Extensions {
		ids = append(ids, extension.ID)
	}
	return ids
}

func withoutGREASE(values []uint16) []uint16 {
	return slices.DeleteFunc(slices.Clone(values), IsGREASE)
}

func codeList(values []uint16, hexCodes bool) string {
	codes := make([]string, 0, len(values))
	for _, value := range values {
		if hexCodes {
			codes = append(codes, fmt.Sprintf("%04x", value))
		} else {
			codes = append(codes, strconv.Itoa(int(value)))
		}
	}
	if hexCodes {
		return strings.Join(codes, ",")
	}
	return strings.Join(codes, "-")
}
