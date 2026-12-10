# Benchmark samples

These suites contain reports from benchmark runs on 2026-12-10. Read each
suite's summary for the setup, results, and limits of the measurements.
The reports are available in Markdown and JSON.

## Chrome 133 three-way comparison

[Benchmark summary](chrome-133-vs-utls/SUMMARY.md)

Compares Chromium 133 with ctls-go and with uTLS paired with Go's
`x/net/http2`. In the cold run, all three matched the JA4 and JA4S TLS
fingerprints. Chromium and ctls-go also matched the Akamai HTTP/2
fingerprint and the measured TLS record sizes. Both resumed TLS on the
second connection. The stock uTLS preset opened a second full handshake.

- [`cold/`](chrome-133-vs-utls/cold/) contains diffs for the initial connections at four detail levels.
- [`psk/`](chrome-133-vs-utls/psk/) contains diffs from the TLS 1.3 session resumption runs at the same four detail levels.
- [`probes/`](chrome-133-vs-utls/probes/) compares the clients' responses to 16 test cases.
- [`observations.json`](chrome-133-vs-utls/observations.json) records the measured fingerprints, record sizes, resumption results, and probe observations.

## Nginx 1.30.9 over a real network

[Benchmark summary](nginx-1.30-realnet/SUMMARY.md)

Compares Chrome 158 talking to Docker Nginx 1.30.9 with ctls talking to a
Go server using the ctls Nginx profile. Both returned HTTP 200 over HTTP/2
and TLS 1.3. In the follow-up run, the server probe comparison counted 55
field differences, down from 220 in the first run.

- `diff-{shallow,handshake,external,full}.{md,json}` contains four views of the same capture comparison, from fingerprint checks through the full decoded report.
- `diff-server-33probes.{md,json}` compares the two servers' behavior across 33 probe cases. The summary gives the before-and-after counts.
