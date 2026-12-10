# Chrome 133 three-way benchmark

Chromium and ctls-go sent identical 461-byte HTTP/2 HEADERS frames and identical 660-byte HTTP/1.1 requests for `GET /baseline`. Their cold JA4, JA4S, Akamai H2 fingerprint, and measured TLS record sizes matched. uTLS with Go's HTTP/2 transport matched JA4 and JA4S. Chromium and ctls-go resumed TLS on the second connection, while the stock uTLS preset completed a second full handshake.

## Setup

- Google Chrome for Testing **133.0.6943.141** on macOS arm64, running headless with QUIC disabled and an isolated profile. The test profile specifies the same navigation language as the ctls-go Chrome profile.
- ctls-go **`chrome/133`** via `ctls.NewTransport`, commit `e6fe3d531a3b741551c87976aaa17e1eab4dce33`. uTLS **v1.8.2** used the stock `HelloChrome_133` preset, paired with **`golang.org/x/net/http2.Transport` v0.63.0**. The uTLS client sent the same ordinary navigation header names and values captured from Chromium. Each implementation chose its own wire order and encoding.
- Built `network-analysis` using Go **1.27.4** from commit `9fc0146597e4eb3c0f22422fe6596f6b325899de`, which records HPACK indices. All six HTTP/2 capture runs used one loopback TLS 1.3 server process, certificate, origin and capture proxy address. The server sent GOAWAY after each complete response. The two-connection runs reused one browser context or Go transport and its session cache.
- Every client validated certificates. The capture clients trusted the same temporary root. Each `probe-client -driver external` suite supplied its own temporary root. Chromium trusted that root in its isolated certificate database. Each client passed the valid-certificate control and reported the expected errors for unknown issuer, wrong SAN, and expired leaf. [Chromium 133 certificate database](https://github.com/chromium/chromium/blob/133.0.6943.141/chrome/browser/net/server_certificate_database.cc)
- Each client ran one cold connection, one sequence of two TCP connections for resumption, and the 16 default client probe cases. The probes used a 2 s connected timeout and a 250 ms observation window. The Go transports remained open beyond the observation window to avoid counting driver cleanup as peer behavior. `unobserved` means the server observed neither FIN nor RST in that window.
- Chromium is on the left of every report. Cold and resumption counts are the number of diff entries at each mode, with the default 5 ms tolerance for timing comparisons. TLS extension order, GREASE values, timing and loopback read boundaries can vary. [Machine-readable observations](observations.json)

## Cold connection

The initial HTTP/2 flight includes the connection preface, initial SETTINGS and stream-0 WINDOW_UPDATE. The first request size includes the HTTP/2 frame header and the HPACK block. TLS ciphertext sizes include the inner content-type byte and authentication tag. Wire sizes also include the 5-byte TLS record header.

| Metric | Chromium 133 | ctls-go | uTLS + x/net/http2 |
| --- | --- | --- | --- |
| JA4 | `t13d1516h2_8daaf6152771_d8a2da3f94cd` | `t13d1516h2_8daaf6152771_d8a2da3f94cd` | `t13d1516h2_8daaf6152771_d8a2da3f94cd` |
| JA4S | `t130200_1301_a56c5b993250` | `t130200_1301_a56c5b993250` | `t130200_1301_a56c5b993250` |
| Akamai H2 | `1:65536;2:0;4:6291456;6:262144\|15663105\|0\|m,a,s,p` | `1:65536;2:0;4:6291456;6:262144\|15663105\|0\|m,a,s,p` | `2:0;4:4194304;5:1048576;6:10485760\|1073741824\|0\|a,m,p,s` |
| Initial H2 flight (plaintext / ciphertext / wire) | 76 / 93 / 98 B | 76 / 93 / 98 B | 70 / 87 / 92 B |
| First request HEADERS (plaintext / ciphertext / wire) | 461 / 478 / 483 B | 461 / 478 / 483 B | 456 / 473 / 478 B |
| H2 SETTINGS in wire order (ID=value) | `1=65536, 2=0, 4=6291456, 6=262144` | `1=65536, 2=0, 4=6291456, 6=262144` | `2=0, 4=4194304, 5=1048576, 6=10485760` |
| H2 SETTINGS GREASE (ID=value, zero-based slot) | `2762=392024533` at 4 | `2650=38315288` at 4 | Absent |
| Connection WINDOW_UPDATE increment | 15,663,105 | 15,663,105 | 1,073,741,824 |
| Pseudo-header order | `:method :authority :scheme :path` | `:method :authority :scheme :path` | `:authority :method :path :scheme` |

| Chromium compared with | Shallow | Handshake | External | Full |
| --- | --- | --- | --- | --- |
| ctls-go | [2](cold/chromium133-vs-ctls133-shallow.md) | [56](cold/chromium133-vs-ctls133-handshake.md) | [141](cold/chromium133-vs-ctls133-external.md) | [187](cold/chromium133-vs-ctls133-full.md) |
| uTLS + x/net/http2 | [3](cold/chromium133-vs-utls133-shallow.md) | [64](cold/chromium133-vs-utls133-handshake.md) | [174](cold/chromium133-vs-utls133-external.md) | [322](cold/chromium133-vs-utls133-full.md) |

### Raw request parity

The byte comparison used complete plaintext messages recorded by the server and was cross-checked against the client streams decrypted from their captures. For HTTP/1.1, a separate TLS 1.3 listener selected only `http/1.1`. Its comparison includes the request line, original header order and casing, and terminating CRLF pair.

| GET /baseline | Chromium 133 | ctls-go | Shared SHA-256 |
| --- | --- | --- | --- |
| Complete HTTP/2 HEADERS frame | 461 B | 461 B | `4bd8dc2b520003935f22e67191ecc5e91e4c7e1ff841e0741cc43a1a0aec93b1` |
| Complete HTTP/1.1 request | 660 B | 660 B | `5f0743cf591604ad198038ecfc66bbfb4bcd71c1c806f16aac421e09170f13c7` |

The matching HTTP/2 frame includes the HPACK block and priority fields. The decoded encoding records also match for all 17 fields, including static index 16 for the literal `accept-encoding` name. [Encoding records](observations.json)

## TLS 1.3 resumption

| Client | Server `DidResume`, TCP 1 → 2 | ClientHello PSK, TCP 1 → 2 | Server selected identity on TCP 2 | JA4 on TCP 2 |
| --- | --- | --- | --- | --- |
| Chromium 133 | `false → true` | absent → index 18 of 19 (last) | 0 | `t13d1517h2_8daaf6152771_b6f405a00624` |
| ctls-go | `false → true` | absent → index 18 of 19 (last) | 0 | `t13d1517h2_8daaf6152771_b6f405a00624` |
| uTLS + x/net/http2 | `false → false` | absent → absent | Absent | `t13d1516h2_8daaf6152771_d8a2da3f94cd` |

All first connections used the cold JA4. Each of the six connections received one NewSessionTicket. The resumed Chromium and ctls-go ClientHellos carried one 105-byte PSK identity and a 32-byte binder. The stock uTLS preset omits the `pre_shared_key` extension and made a second full handshake with an enabled session cache. The diffs below compare each client's second TCP connection. [uTLS v1.8.2 preset source](https://github.com/refraction-networking/utls/blob/v1.8.2/u_parrots.go#L884)

| Chromium compared with | Shallow | Handshake | External | Full |
| --- | --- | --- | --- | --- |
| ctls-go | [2](psk/chromium133-vs-ctls133-shallow.md) | [53](psk/chromium133-vs-ctls133-handshake.md) | [118](psk/chromium133-vs-ctls133-external.md) | [127](psk/chromium133-vs-ctls133-full.md) |
| uTLS + x/net/http2 | [5](psk/chromium133-vs-utls133-shallow.md) | [83](psk/chromium133-vs-utls133-handshake.md) | [166](psk/chromium133-vs-utls133-external.md) | [309](psk/chromium133-vs-utls133-full.md) |

## Client active probes

| Match against Chromium | ctls-go | uTLS + x/net/http2 |
| --- | --- | --- |
| Exact client TLS Alert sequence (level and code) | 16/16 | 6/16 |
| TCP state (FIN, RST or unobserved) | 16/16 | 9/16 |
| TCP FIN/RST when Chromium showed a terminal event | 10/10 | 5/10 |
| Exact client HTTP/2 error frames on H2 cases | 5/5 | 2/5 |
| Exact H2 error frames and same TCP state on H2 cases | 5/5 | 0/5 |
| Full diff entries | [140](probes/chromium133-vs-ctls133.md) | [313](probes/chromium133-vs-utls133.md) |

Empty Alert or HTTP/2 error sequences count as matches when both clients sent none. HTTP/2 error sequences include frame type, error code, stream IDs, last-stream ID and debug data. The table shows client-sent errors. The server supplied the GOAWAY and RST_STREAM messages in the respective probe cases.

| Probe | Chromium 133 Alert / TCP / H2 error | ctls-go Alert / TCP / H2 error | uTLS + x/net/http2 Alert / TCP / H2 error |
| --- | --- | --- | --- |
| `valid_server_tls13_h2` | — / unobserved / — | — / unobserved / — | — / unobserved / — |
| `bad_record_mac_alert` | — / FIN / — | — / FIN / — | — / FIN / — |
| `corrupted_server_ciphertext` | bad_record_mac(20) / FIN / — | bad_record_mac(20) / FIN / — | bad_record_mac(20), close_notify(0) / FIN / — |
| `invalid_server_hello` | decode_error(50) / FIN / — | decode_error(50) / FIN / — | unexpected_message(10) / FIN / — |
| `server_alpn_unsolicited` | illegal_parameter(47) / FIN / — | illegal_parameter(47) / FIN / — | no_application_protocol(120) / RST / — |
| `cert_unknown_ca` | certificate_unknown(46) / FIN / — | certificate_unknown(46) / FIN / — | bad_certificate(42) / RST / — |
| `cert_wrong_san` | certificate_unknown(46) / FIN / — | certificate_unknown(46) / FIN / — | bad_certificate(42) / RST / — |
| `cert_expired` | certificate_unknown(46) / FIN / — | certificate_unknown(46) / FIN / — | bad_certificate(42) / RST / — |
| `server_silent_after_ch` | — / unobserved / — | — / unobserved / — | — / unobserved / — |
| `h2_server_invalid_settings` | — / unobserved / — | — / unobserved / — | close_notify(0) / FIN / — |
| `h2_server_unsolicited_ping_ack` | — / RST / GOAWAY(PROTOCOL_ERROR) | — / RST / GOAWAY(PROTOCOL_ERROR) | — / unobserved / — |
| `h2_server_goaway_no_error` | — / FIN / — | — / FIN / — | close_notify(0) / FIN / RST_STREAM(CANCEL) |
| `h2_server_rst_stream_protocol_error` | — / unobserved / — | — / unobserved / — | close_notify(0) / FIN / — |
| `h2_server_zero_window_update` | — / FIN / GOAWAY(PROTOCOL_ERROR) | — / FIN / GOAWAY(PROTOCOL_ERROR) | close_notify(0) / FIN / — |
| `server_hello_retry_request` | — / unobserved / — | — / unobserved / — | — / unobserved / — |
| `key_update_request` | — / unobserved / — | — / unobserved / — | — / unobserved / — |

| TLS 1.3 probe | Chromium 133 | ctls-go | uTLS + x/net/http2 |
| --- | --- | --- | --- |
| HelloRetryRequest | P-256, second ClientHello sent, handshake complete (1806 → 614 B) | P-256, second ClientHello sent, handshake complete (1742 → 550 B) | P-256, second ClientHello sent, handshake complete (1742 → 550 B) |
| KeyUpdate (`request_update=1`) | 1 reply, `request_update=0` | No reply observed (0 messages) | 1 reply, `request_update=0` |
