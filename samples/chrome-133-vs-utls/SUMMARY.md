# Chrome 133 three-way benchmark

Chromium and ctls-go matched on the cold JA4, JA4S, Akamai H2 fingerprint, and both measured TLS record sizes. uTLS with x/net/http2 matched the two TLS fingerprints and differed on every HTTP/2 metric in the cold table. Chromium and ctls-go resumed their TLS sessions. The stock uTLS preset opened a second full handshake. Chromium and uTLS replied to KeyUpdate within the probe window.

## Setup

- Real Chromium **133.0.6943.141**, Google Chrome for Testing macOS arm64 binary under `.cache/chromium-133`, running headless with QUIC disabled and an isolated profile.
- ctls-go **`chrome/133`** through `ctls.NewTransport`, commit `0ce39830a893b280a357e584fdfe4638bb5a66f2`. uTLS **v1.8.2** through the unmodified `utls.HelloChrome_133` preset and **`golang.org/x/net/http2.Transport` v0.63.0**. The two Go clients sent the same ordinary header names and values as the Chromium cold request. Each stack selected its own wire order and encoding.
- Go **1.27.4** on macOS arm64. Built `<scratch>/network-analysis` from `network-analysis/cmd/network-analysis`, commit `0c6a1c1721b82167e12993d40e6d22aa67f51a57`. The same loopback TLS 1.3 / HTTP/2 server process, certificate, `localhost` origin, and capture proxy address served all six capture runs. The server sent HTTP/2 GOAWAY after each complete response and closed the connection. The resumption runs reused the same browser context or Go transport and session cache across two sequential TCP connections.
- The three capture clients trusted the same temporary root. The stock `probe-client -driver external` command generated a fresh short-lived root for each suite. Each external client trusted its suite's root and performed normal certificate validation. Chromium used the certificate database in its temporary profile. All three passed the valid-certificate control and rejected the unknown issuer, wrong SAN, and expired leaf with the expected certificate diagnostics. [Chromium 133 certificate database](https://github.com/chromium/chromium/blob/133.0.6943.141/chrome/browser/net/server_certificate_database.cc)
- One cold request, one two-connection resumption run, and one 16-case probe suite per client. The connected probe timeout was 2 s and the observation window was 250 ms. `unobserved` means the server observed neither FIN nor RST during that window. Several Chromium navigations retried after the single-case listener closed. Probe counts use what the server observed on the first accepted connection. The three certificate cases also had specific browser diagnostics.
- All reports compare Chromium on the left. Cold and resumption counts come from the number of entries in `network-analysis diff` JSON, with structured timing enabled and the default 5 ms timing tolerance. Random TLS extension order, GREASE values, and loopback read boundaries can change those counts between runs. [Machine-readable observations](observations.json)

## Cold connection

The initial HTTP/2 flight covers the connection preface, initial SETTINGS and stream-0 WINDOW_UPDATE. First request ciphertext counts the TLS record payload carrying the first HEADERS frame, including the TLS 1.3 inner content-type byte and authentication tag. The wire sizes also count the 5-byte TLS record header. In this sample each measured unit landed in its own record.

| Metric | Chromium 133 | ctls-go | uTLS + x/net/http2 |
| --- | --- | --- | --- |
| JA4 | `t13d1516h2_8daaf6152771_d8a2da3f94cd` | `t13d1516h2_8daaf6152771_d8a2da3f94cd` | `t13d1516h2_8daaf6152771_d8a2da3f94cd` |
| JA4S | `t130200_1301_a56c5b993250` | `t130200_1301_a56c5b993250` | `t130200_1301_a56c5b993250` |
| Akamai H2 | `1:65536;2:0;4:6291456;6:262144\|15663105\|0\|m,a,s,p` | `1:65536;2:0;4:6291456;6:262144\|15663105\|0\|m,a,s,p` | `2:0;4:4194304;5:1048576;6:10485760\|1073741824\|0\|a,m,p,s` |
| Initial H2 flight (plaintext / ciphertext / wire) | 76 / 93 / 98 B | 76 / 93 / 98 B | 70 / 87 / 92 B |
| First request HEADERS (plaintext / ciphertext / wire) | 475 / 492 / 497 B | 475 / 492 / 497 B | 470 / 487 / 492 B |
| H2 SETTINGS in wire order (ID=value) | `1=65536, 2=0, 4=6291456, 6=262144` | `1=65536, 2=0, 4=6291456, 6=262144` | `2=0, 4=4194304, 5=1048576, 6=10485760` |
| H2 SETTINGS GREASE (ID=value, zero-based slot) | `10762=2885979961` at 4 | `19066=1159036199` at 4 | Absent |
| Connection WINDOW_UPDATE increment | 15,663,105 | 15,663,105 | 1,073,741,824 |
| Pseudo-header order | `:method :authority :scheme :path` | `:method :authority :scheme :path` | `:authority :method :path :scheme` |

| Chromium compared with | Shallow | Handshake | External | Full |
| --- | ---: | ---: | ---: | ---: |
| ctls-go | [2](cold/chromium133-vs-ctls133-shallow.md) | [66](cold/chromium133-vs-ctls133-handshake.md) | [153](cold/chromium133-vs-ctls133-external.md) | [240](cold/chromium133-vs-ctls133-full.md) |
| uTLS + x/net/http2 | [3](cold/chromium133-vs-utls133-shallow.md) | [67](cold/chromium133-vs-utls133-handshake.md) | [196](cold/chromium133-vs-utls133-external.md) | [379](cold/chromium133-vs-utls133-full.md) |

Both shallow ctls-go differences are JA3 fields. The uTLS pair adds the Akamai H2 difference.

## TLS 1.3 resumption

| Client | Server `DidResume`, TCP 1 → 2 | ClientHello PSK, TCP 1 → 2 | Server selected identity on TCP 2 | JA4 on TCP 2 |
| --- | --- | --- | --- | --- |
| Chromium | `false → true` | absent → index 18 of 19 (last) | 0 | `t13d1517h2_8daaf6152771_b6f405a00624` |
| ctls-go | `false → true` | absent → index 18 of 19 (last) | 0 | `t13d1517h2_8daaf6152771_b6f405a00624` |
| uTLS + x/net/http2 | `false → false` | absent → absent | Absent | `t13d1516h2_8daaf6152771_d8a2da3f94cd` |

All first connections used the same cold JA4 and the server sent one NewSessionTicket on each. The resumed ClientHellos each contained one 105-byte identity and one 32-byte binder. The stock uTLS v1.8.2 `HelloChrome_133` extension list omits `pre_shared_key`. Its second-connection JA4 is from a full handshake with an enabled session cache. [uTLS v1.8.2 preset source](https://github.com/refraction-networking/utls/blob/v1.8.2/u_parrots.go#L884)

| Chromium compared with | Shallow | Handshake | External | Full |
| --- | ---: | ---: | ---: | ---: |
| ctls-go | [2](psk/chromium133-vs-ctls133-shallow.md) | [50](psk/chromium133-vs-ctls133-handshake.md) | [85](psk/chromium133-vs-ctls133-external.md) | [133](psk/chromium133-vs-ctls133-full.md) |
| uTLS + x/net/http2 | [5](psk/chromium133-vs-utls133-shallow.md) | [80](psk/chromium133-vs-utls133-handshake.md) | [191](psk/chromium133-vs-utls133-external.md) | [321](psk/chromium133-vs-utls133-full.md) |

## Client active probes

| Match against Chromium | ctls-go | uTLS + x/net/http2 |
| --- | ---: | ---: |
| Exact client TLS Alert sequence (level and code) | 15/16 | 7/16 |
| TCP terminal state (FIN, RST or unobserved) | 15/16 | 9/16 |
| TCP FIN/RST, where Chromium showed a terminal event | 10/10 | 5/10 |
| Exact client HTTP/2 error frames on H2 cases | 5/5 | 2/5 |
| Exact H2 error frames and same TCP terminal state on H2 cases | 4/5 | 0/5 |
| Full diff entries | [128](probes/chromium133-vs-ctls133.md) | [315](probes/chromium133-vs-utls133.md) |

Empty Alert or HTTP/2 error sequences count as matches when both clients sent none. HTTP/2 error comparison includes frame type, error code, stream IDs, last-stream ID and debug data. The error column lists client-sent frames. The server sent GOAWAY(NO_ERROR) in the GOAWAY case and RST_STREAM(PROTOCOL_ERROR) in the reset case.

| Probe | Chromium Alert / TCP / H2 error | ctls-go Alert / TCP / H2 error | uTLS Alert / TCP / H2 error |
| --- | --- | --- | --- |
| `valid_server_tls13_h2` | — / unobserved / — | — / unobserved / — | — / unobserved / — |
| `bad_record_mac_alert` | — / FIN / — | — / FIN / — | — / FIN / — |
| `corrupted_server_ciphertext` | bad_record_mac(20) / FIN / — | bad_record_mac(20) / FIN / — | bad_record_mac(20) / FIN / — |
| `invalid_server_hello` | decode_error(50) / FIN / — | decode_error(50) / FIN / — | unexpected_message(10) / FIN / — |
| `server_alpn_unsolicited` | illegal_parameter(47) / FIN / — | illegal_parameter(47) / FIN / — | no_application_protocol(120) / RST / — |
| `cert_unknown_ca` | certificate_unknown(46) / FIN / — | certificate_unknown(46) / FIN / — | bad_certificate(42) / RST / — |
| `cert_wrong_san` | certificate_unknown(46) / FIN / — | certificate_unknown(46) / FIN / — | bad_certificate(42) / RST / — |
| `cert_expired` | certificate_unknown(46) / FIN / — | certificate_unknown(46) / FIN / — | bad_certificate(42) / RST / — |
| `server_silent_after_ch` | — / unobserved / — | — / unobserved / — | — / unobserved / — |
| `h2_server_invalid_settings` | — / unobserved / — | — / unobserved / — | close_notify(0) / FIN / — |
| `h2_server_unsolicited_ping_ack` | — / RST / GOAWAY(PROTOCOL_ERROR) | — / RST / GOAWAY(PROTOCOL_ERROR) | — / unobserved / — |
| `h2_server_goaway_no_error` | — / FIN / — | — / FIN / — | close_notify(0) / FIN / RST_STREAM(CANCEL) |
| `h2_server_rst_stream_protocol_error` | — / unobserved / — | close_notify(0) / FIN / — | close_notify(0) / FIN / — |
| `h2_server_zero_window_update` | — / FIN / GOAWAY(PROTOCOL_ERROR) | — / FIN / GOAWAY(PROTOCOL_ERROR) | close_notify(0) / FIN / — |
| `server_hello_retry_request` | — / unobserved / — | — / unobserved / — | — / unobserved / — |
| `key_update_request` | — / unobserved / — | — / unobserved / — | — / unobserved / — |

| TLS 1.3 probe | Chromium 133 | ctls-go | uTLS + x/net/http2 |
| --- | --- | --- | --- |
| HelloRetryRequest | P-256, second ClientHello sent, handshake complete (1774 → 582 B) | P-256, second ClientHello sent, handshake complete (1710 → 518 B) | P-256, second ClientHello sent, handshake complete (1806 → 614 B) |
| KeyUpdate (`request_update=1`) | One reply with `request_update=0` | No reply observed (0 messages) | One reply with `request_update=0` |
