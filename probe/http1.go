package probe

import (
	"bufio"
	"bytes"
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"golang.org/x/net/http/httpguts"
)

const PhaseH1 = "http1"

type H1Observation struct {
	StatusLine         string   `json:"status_line"`
	StatusCode         int      `json:"status_code"`
	HeaderOrder        []string `json:"header_order"`
	Server             []string `json:"server,omitempty"`
	ConnectionClose    bool     `json:"connection_close"`
	KeepAlive          *bool    `json:"keep_alive,omitempty"`
	ResponseCompleteNS *int64   `json:"response_complete_ns,omitempty"`
	ResponseToTCPEndNS *int64   `json:"response_to_tcp_end_ns,omitempty"`
}

func h1ServerCases(name string) []ServerCase {
	return []ServerCase{
		{"h1_valid_get", PhaseH1, h1Probe(name, "GET / HTTP/1.1", true, true)},
		{"h1_missing_host", PhaseH1, h1Probe(name, "GET / HTTP/1.1", false, true)},
		{"h1_malformed_request_line", PhaseH1, h1Probe(name, "GET / HTTP/1.X", true, true)},
		{"h1_http10_close", PhaseH1, h1Probe(name, "GET / HTTP/1.0", true, false)},
	}
}

func h1Probe(name, line string, host, alpn bool) func(*observer) error {
	return func(o *observer) error {
		request := line + "\r\n"
		if host {
			host, err := h1Host(name)
			if err != nil {
				return err
			}
			request += "Host: " + host + "\r\n"
		}
		config := &tls.Config{
			ServerName: name, MinVersion: tls.VersionTLS12,
			KeyLogWriter: &o.keys, InsecureSkipVerify: true,
		}
		if alpn {
			config.NextProtos = []string{"http/1.1"}
		}
		conn := tls.Client(o, config)
		if err := conn.HandshakeContext(o.ctx); err != nil {
			o.watch()
			return err
		}
		state := conn.ConnectionState()
		o.result.TLSVersion, o.result.ALPN = state.Version, state.NegotiatedProtocol
		o.watch()
		if _, err := io.WriteString(conn, request+"\r\n"); err != nil {
			return err
		}
		o.result.Applied = true

		observation, resp, reader, err := readH1Response(bufio.NewReaderSize(conn, 64<<10))
		if err != nil {
			return err
		}
		o.result.H1 = observation
		if _, err := io.Copy(io.Discard, resp.Body); err != nil {
			return err
		}
		if err := resp.Body.Close(); err != nil {
			return err
		}
		done := time.Since(o.start).Nanoseconds()
		observation.ResponseCompleteNS = &done
		o.watch()
		// Observe a TLS close alert, TCP termination, or idle keep-alive.
		_, err = io.Copy(io.Discard, reader)
		return err
	}
}

func h1Host(name string) (string, error) {
	if ip := net.ParseIP(name); ip != nil && ip.To4() == nil {
		name = "[" + name + "]"
	}
	if name == "" || !httpguts.ValidHostHeader(name) {
		return "", fmt.Errorf("invalid HTTP Host %q", name)
	}
	return name, nil
}

// Read the original header lines before net/http parses framing and semantics.
func readH1Response(reader *bufio.Reader) (*H1Observation, *http.Response, *bufio.Reader, error) {
	const maxHead, maxInterim = 64 << 10, 8
	for range maxInterim + 1 {
		var raw bytes.Buffer
		result := &H1Observation{HeaderOrder: []string{}}
		for {
			line, err := reader.ReadSlice('\n')
			if err != nil {
				return nil, nil, nil, err
			}
			if raw.Len()+len(line) > maxHead {
				return nil, nil, nil, fmt.Errorf("HTTP/1.1 response headers exceed %d bytes", maxHead)
			}
			text := strings.TrimRight(string(line), "\r\n")
			if raw.Len() == 0 {
				result.StatusLine = text
			} else if name, _, ok := strings.Cut(text, ":"); ok && len(text) > 0 && text[0] != ' ' && text[0] != '\t' {
				result.HeaderOrder = append(result.HeaderOrder, name)
			}
			raw.Write(line)
			if text == "" {
				break
			}
		}
		// Parse only the captured head, then continue through the same
		// buffered reader so no body bytes are lost.
		parsed := bufio.NewReader(io.MultiReader(&raw, reader))
		resp, err := http.ReadResponse(parsed, nil)
		if err != nil {
			return nil, nil, nil, err
		}
		if resp.StatusCode >= 100 && resp.StatusCode < 200 && resp.StatusCode != 101 {
			resp.Body.Close()
			reader = parsed
			continue
		}
		result.StatusCode = resp.StatusCode
		result.ConnectionClose = resp.Close
		result.Server = resp.Header.Values("Server")
		return result, resp, parsed, nil
	}
	return nil, nil, nil, fmt.Errorf("too many informational HTTP responses")
}
