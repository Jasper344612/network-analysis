# Benchmark samples

These suites contain reports from benchmark runs on 2026-12-10. Each
summary describes its setup and measurements. The diffs are available in
Markdown and JSON.

## Chrome 133 three-way comparison

[Benchmark summary](chrome-133-vs-utls/SUMMARY.md)

Captured Chromium **133.0.6943.141**, ctls-go `chrome/133` at
`e6fe3d531a3b`, and uTLS **v1.8.2** with Go's
`x/net/http2`, using network-analysis at
`9fc0146597e4` with HPACK index reporting.

Chromium and ctls-go matched on cold JA4, JA4S and Akamai H2 and sent
identical 461-byte HTTP/2 HEADERS frames and 660-byte HTTP/1.1 requests for
`GET /baseline`. Both resumed TLS on the second TCP connection. The
stock uTLS preset made a second full handshake. The probe suites matched
Chromium's exact TLS alert sequence in 16/16 cases for ctls-go and
6/16 cases for uTLS.

- [Cold connection diffs](chrome-133-vs-utls/cold/) cover four levels of detail.
- [Resumption diffs](chrome-133-vs-utls/psk/) compare the second TCP connection at the same four levels.
- [Client probe diffs](chrome-133-vs-utls/probes/) compare responses to 16 cases.
- [Observations](chrome-133-vs-utls/observations.json) include fingerprints, record sizes, HPACK indices, request digests, resumption results and probe measurements.

## Nginx 1.30.9 over a real network

[Benchmark summary](nginx-1.30-realnet/SUMMARY.md)

Compares Chrome 158 talking to Docker Nginx 1.30.9 with ctls talking to a
Go server using the ctls Nginx profile. Both returned HTTP 200 over HTTP/2
and TLS 1.3. In the follow-up run, the server probe comparison counted 55
field differences, down from 220 in the first run.

- `diff-{shallow,handshake,external,full}.{md,json}` contains four views of the same capture comparison, from fingerprint checks through the full decoded report.
- `diff-server-33probes.{md,json}` compares the two servers' behavior across 33 probe cases. The summary gives the before-and-after counts.
