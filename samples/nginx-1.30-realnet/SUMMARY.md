# remote-host real-network end-to-end test after the server parity fixes

2026-12-10. Chrome → Docker Nginx and ctls → Go ctls both returned **HTTP 200 over HTTP/2 and TLS 1.3**. The 33-probe comparison fell from **220 to 55 field differences**. Both servers also returned HTTP 200 on both requests in each HTTP/1.1 and HTTP/2 test, and the second connection resumed TLS 1.3 in all four combinations.

## Versions and setup

| Component | Observed version |
| --- | --- |
| Chrome | Google Chrome 158.0.8127.108 on macOS arm64 |
| Docker image | `nginx:stable-alpine`, manifest `sha256:f0727776f9401cbf050049551a438f4a5343b007220b14c9432af54a0bb9a849`, image ID `sha256:4e1344beeb5325f610d40944e24a9cdfda2854969343779710cd8bfab9b5b09b`. Reused the locally cached image with the same digest as the first run. |
| Nginx | 1.30.9, built with GCC 15.2.0 on Alpine 15.2.0 |
| Nginx OpenSSL | Built with 3.5.9 (29 Sep 2026), running with 3.5.10 (1 Dec 2026). Alpine packages were `libssl3-3.5.10-r0` and `libcrypto3-3.5.10-r0`. |
| remote-host | Linux x86_64, Docker 26.1.5+dfsg1, host OpenSSL 3.5.6 (7 Apr 2026) |
| ctls | HEAD `7a15f70e8daf25da10afcd47fea813949b6f19a3` plus the local working-tree changes, including the untracked Go file. Server profile `nginx/1.30-openssl3.5`, client profile `chrome/158`. The Go source fingerprint for this working tree was `d874b9c4701e33cdb008a7f50dc3a130640bc0f64ab937d0adf3f9954b9049ee`. |
| tls-analysis | `049a5ae04efd815beb2264070e43b6d9e2e2e7fe` for the existing macOS binary and the fresh Linux build. Both binaries reported `vcs.modified=false`. |
| Build and capture tools | Go 1.27.4, OpenSSH 10.2p1, Apple tcpdump 4.99.1 with libpcap 1.10.1, TShark 4.4.5 |

Nginx published container port 443 on remote-host at `127.0.0.1:19443`. The Go server listened at `127.0.0.1:19444`. Both loaded the same self-signed RSA-2048 certificate with SAN `DNS:ctls.test` and served the same 16-byte body, `ctls realnet ok\n`. The macOS SSH tunnel forwarded those same loopback ports to remote-host. The Go source fingerprint above hashes sorted repository-relative Go filenames and the SHA-256 digest of each file, including untracked Go files.

## Before and after

The first run is documented in the original summary (outside this sample suite). All rows count fields reported by the same analyzer revision. Protocol counts include record lengths and offsets, so one length change can affect several rows. Timing and traffic-shape counts describe the observed loopback traces through SSH, with the default 5 ms timing tolerance.

| Comparison | Total before → after | Protocol fields before → after | Timing and traffic shape before → after | Reports |
| --- | ---: | ---: | ---: | --- |
| Shallow | 2 → 2 | 2 → 2 | 0 → 0 | [Markdown](diff-shallow.md) · [JSON](diff-shallow.json) |
| Handshake | 82 → 49 | 68 → 49 | 14 → 0 | [Markdown](diff-handshake.md) · [JSON](diff-handshake.json) |
| External | 219 → 152 | 88 → 59 | 131 → 93 | [Markdown](diff-external.md) · [JSON](diff-external.json) |
| Full | 333 → 218 | 137 → 85 | 196 → 133 | [Markdown](diff-full.md) · [JSON](diff-full.json) |
| 33 server probes | 220 → 55 | 220 → 55 | 0 → 0 | [Markdown](diff-server-33probes.md) · [JSON](diff-server-33probes.json) |

## Four-mode capture findings

The left side is Chrome → Docker Nginx. The right side is ctls `chrome/158` → Go ctls `nginx/1.30-openssl3.5`. TCP stream 0 on each capture included its SYN and decrypted `GET /` and HTTP 200. Both profiles reported full TLS decryption. Chrome also requested `/favicon.ico` on the selected connection and opened another TLS connection with no HTTP request. The diff includes the favicon traffic in stream 0. The Go client issued one request.

- **Shallow.** Both JA3 fields still differ because ClientHello extensions appeared in a different order. Client JA4 `t13d1517h2_8daaf6152771_cb7bf5808d99`, server JA4S `t130200_1301_a56c5b993250`, and the Akamai HTTP/2 fingerprint all match.
- **Handshake.** ClientHello body sizes were 1,908 B and 1,972 B in the first capture and were both 1,940 B in this capture. The current ClientHello extension ordering and GREASE values still differ. Both servers now send `server_name` followed by `alpn` in EncryptedExtensions. Both send two 245 B NewSessionTicket bodies. The original ctls sizes were 118 B and 126 B. Every server handshake message in the selected capture matches the corresponding message type and length.
- **External.** TLS record lengths and boundaries, TCP payload grouping and connection shutdown still contribute differences. For the main response, both servers now put HEADERS and DATA in separate TLS records. Nginx bundled its HTTP/2 SETTINGS ACK with the response HEADERS. ctls included that ACK in its preceding record with SETTINGS and WINDOW_UPDATE. Both DATA records had a 42 B encrypted payload. Chrome's extra request and the different TLS shutdown also affect the observed packet and record counts.
- **Full.** Both main response HEADERS blocks were 50 B, with indexed `:status` and incremental indexing for the other four headers. The first run showed four indexing differences. The remaining HTTP/2 field differences are the destination port in `:authority`, the response Date, and frames and stream counts from Chrome's favicon request. This capture is a single pair of connections, so timing changes also reflect run-to-run traffic variation.

## 33 server probes

The analyzer emitted **33 results per server** and applied **32 per server**, as in the first run. Both servers advertised `MAX_FRAME_SIZE=16777215`, the largest encodable HTTP/2 frame length, which left `h2_oversized_frame` unable to send its intended stimulus. The optional long-idle case was outside the default suite.

Differences appeared in **9 reports**, down from **26**. The other 24 reports had zero field differences, including the one inapplicable probe. Of the 55 remaining rows, 53 describe TLS records and two are HTTP 400 response Dates.

| Probe behavior | Before, Nginx / ctls | After, Nginx / ctls |
| --- | --- | --- |
| Duplicate-extension and oversized-record alert record versions | `0x0303` / `0x0301` | `0x0303` / `0x0303` |
| TLS 1.2 valid-handshake ServerHello record payload | 97 B / 63 B | 97 B / 97 B |
| Resumption identity offered on new connection | 224 B / 105 B | 224 B / 224 B, both selected identity 0 |
| HTTP/2 SETTINGS sent before `bad_record_mac` in the corrupted-ciphertext probe | Absent / present | Absent / absent, both emitted `bad_record_mac` |

- Missing or unknown SNI and three HTTP/1.1 probes (`h1_valid_get`, `h1_missing_host`, `h1_malformed_request_line`) still show differences in ticket record lengths and downstream offsets. Nginx used some 250 B or 282 B encrypted ticket records in these cases, while the corresponding ctls records were 266 B.
- The HTTP/2 zero-window-update and window-overflow probes agree on the observed HTTP/2 error and TLS `close_notify`, with different TLS record grouping. Nginx used encrypted application records of 57 B and 43 B before the alert. ctls used one of 83 B.
- Both raw plaintext HTTP and invalid TLS record type returned HTTP 400 with only Date differences. The idle-stream probe timed out on both in the 250 ms observation window, with no GOAWAY or TCP close observed.

## HTTP/1.1 and TLS 1.3 PSK

Each row used a fresh Go ctls `chrome/158` client with one session cache across two sequential requests. It drained each response and closed idle connections before dialing again. The client logged TLS version, negotiated ALPN, and `DidResume`. The dial counter and capture each confirmed two separate TCP connections. TShark found no PSK extension in the first ClientHello or ServerHello and found extension 41 in both messages on the second connection in each row.

| Server | Negotiated ALPN | HTTP status, requests 1 / 2 | TLS version, requests 1 / 2 | Resumed, requests 1 / 2 |
| --- | --- | --- | --- | --- |
| Docker Nginx | `http/1.1` | 200 / 200 | 1.3 / 1.3 | No / Yes |
| Go ctls | `http/1.1` | 200 / 200 | 1.3 / 1.3 | No / Yes |
| Docker Nginx | `h2` | 200 / 200 | 1.3 / 1.3 | No / Yes |
| Go ctls | `h2` | 200 / 200 | 1.3 / 1.3 | No / Yes |

## Reproduction and cleanup

The temporary module used a local `replace ctls => <workspace>`. Its server used `ctls.NewServer(handler, ctls.WithProfile("nginx/1.30-openssl3.5"), ctls.WithCertificates(cert))`. Both the server and `tls-analysis/cmd/tls-analysis` were built for `GOOS=linux GOARCH=amd64 CGO_ENABLED=0`. The macOS client used `ctls.NewTransport`, `WithProfile("chrome/158")`, `WithInsecureSkipVerify(true)`, a loopback dialer, and `WithKeyLogWriter` for the main capture. The session tests used `WithDefaultSessionCache(8)` and selected `WithALPN("http/1.1")` for the two HTTP/1.1 rows.

On remote-host, ran `./tls-analysis probe-server -target 127.0.0.1:PORT -server-name ctls.test -out OUTPUT.json` against each server inside `<scratch>/ctls-realnet-test`. On macOS, started SSH with `-o BatchMode=yes -o ExitOnForwardFailure=yes -N` and the two explicit loopback forwards. Chrome used `--headless=new`, `--host-resolver-rules="MAP ctls.test 127.0.0.1"`, `--ignore-certificate-errors`, a fresh temporary user directory and a temporary key log. tcpdump captured only the relevant TCP port on `lo0` with immediate mode and zero kernel drops for all six captures. TShark identified and decoded the selected streams. The temporary converter kept contiguous TCP payloads, packet timestamps relative to the SYN, and FIN/RST events. `<scratch>/ctls-tls-analysis inspect` built the profiles with the temporary key logs, and `<scratch>/ctls-tls-analysis diff` generated the four capture reports and the full probe report in both formats.

Removed the test Nginx container and stopped the Go server by its verified PID. Verified on remote-host that `<scratch>/ctls-realnet-test` was absent, no containers had `ctls` in their name, and ports 19443 and 19444 had no TCP listeners. Existing containers and production ports were left untouched. Stopped the local SSH tunnel and verified both local ports were free. Removed the local test directory, including the captures, key logs, temporary code, binaries, and Chrome profile. The pre-existing local analyzer and cached Nginx image were reused. Before-and-after Go source fingerprints matched for both repositories.
