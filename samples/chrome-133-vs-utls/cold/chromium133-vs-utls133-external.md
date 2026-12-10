# TLS / HTTP/2 / QUIC / HTTP/3 差分

对比模式为 <code>external</code>。

共 196 处差异。协议字段 78，时序与流量形态 118，可见性 0。计数按 c2s / s2c 显示。

时间测量容差为 5 ms。字节数和计数按实际值比较。

| 覆盖 | cold-chromium133/conn-001.profile.json | cold-utls133/conn-001.profile.json |
| --- | --- | --- |
| TLS Records | 6 / 11 | 7 / 11 |
| TCP 读块 | 4 / 5 | 6 / 4 |

## TLS 与 QUIC 指纹

| 指纹 | cold-chromium133/conn-001.profile.json | cold-utls133/conn-001.profile.json |
| --- | --- | --- |
| JA3 字符串 | <code>771,4865-4866-4867-49195-49199-49196-49200-52393-52392-49171-49172-156-157-47-53,45-35-23-11-16-10-18-5-65281-43-51-27-17613-65037-0-13,4588-29-23-24,0</code> | <code>771,4865-4866-4867-49195-49199-49196-49200-52393-52392-49171-49172-156-157-47-53,11-16-27-45-18-35-65037-65281-13-17613-51-5-43-10-23-0,4588-29-23-24,0</code> |
| JA3 MD5 | <code>733ab3e487cde485502abee0dbc98218</code> | <code>be76bb70a955d0ef3456aa8b0f393bc7</code> |
| JA4 | <code>t13d1516h2_8daaf6152771_d8a2da3f94cd</code> | <code>t13d1516h2_8daaf6152771_d8a2da3f94cd</code> |
| JA4S | <code>t130200_1301_a56c5b993250</code> | <code>t130200_1301_a56c5b993250</code> |
| QUIC JA4 | — | — |

| 字段 | 类型 | cold-chromium133/conn-001.profile.json | cold-utls133/conn-001.profile.json |
| --- | --- | --- | --- |
| <code>tls.ja3.md5</code> | 协议字段 | <code>733ab3e487cde485502abee0dbc98218</code> | <code>be76bb70a955d0ef3456aa8b0f393bc7</code> |
| <code>tls.ja3.string</code> | 协议字段 | <code>771,4865-4866-4867-49195-49199-49196-49200-52393-52392-49171-49172-156-157-47-53,45-35-23-11-16-10-18-5-65281-43-51-27-17613-65037-0-13,4588-29-23-24,0</code> | <code>771,4865-4866-4867-49195-49199-49196-49200-52393-52392-49171-49172-156-157-47-53,11-16-27-45-18-35-65037-65281-13-17613-51-5-43-10-23-0,4588-29-23-24,0</code> |

## TLS 明文握手与 Record 外层

| 字段 | 类型 | cold-chromium133/conn-001.profile.json | cold-utls133/conn-001.profile.json |
| --- | --- | --- | --- |
| <code>tls.c2s.handshakes[0].end_offset</code> | 协议字段 | <code>1783</code> | <code>1815</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[1].id</code> | 协议字段 | <code>45</code> | <code>11</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[1].name</code> | 协议字段 | <code>psk_key_exchange_modes</code> | <code>ec_point_formats</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[2].id</code> | 协议字段 | <code>35</code> | <code>16</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[2].length</code> | 协议字段 | <code>0</code> | <code>14</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[2].name</code> | 协议字段 | <code>session_ticket</code> | <code>alpn</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[3].id</code> | 协议字段 | <code>23</code> | <code>27</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[3].length</code> | 协议字段 | <code>0</code> | <code>3</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[3].name</code> | 协议字段 | <code>extended_master_secret</code> | <code>compress_certificate</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[4].id</code> | 协议字段 | <code>11</code> | <code>45</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[4].name</code> | 协议字段 | <code>ec_point_formats</code> | <code>psk_key_exchange_modes</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[5].id</code> | 协议字段 | <code>16</code> | <code>18</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[5].length</code> | 协议字段 | <code>14</code> | <code>0</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[5].name</code> | 协议字段 | <code>alpn</code> | <code>signed_certificate_timestamp</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[6].id</code> | 协议字段 | <code>10</code> | <code>35</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[6].length</code> | 协议字段 | <code>12</code> | <code>0</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[6].name</code> | 协议字段 | <code>supported_groups</code> | <code>session_ticket</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[7].id</code> | 协议字段 | <code>18</code> | <code>65037</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[7].length</code> | 协议字段 | <code>0</code> | <code>282</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[7].name</code> | 协议字段 | <code>signed_certificate_timestamp</code> | <code>encrypted_client_hello</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[8].id</code> | 协议字段 | <code>5</code> | <code>65281</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[8].length</code> | 协议字段 | <code>5</code> | <code>1</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[8].name</code> | 协议字段 | <code>status_request</code> | <code>renegotiation_info</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[9].id</code> | 协议字段 | <code>65281</code> | <code>13</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[9].length</code> | 协议字段 | <code>1</code> | <code>18</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[9].name</code> | 协议字段 | <code>renegotiation_info</code> | <code>signature_algorithms</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[10].id</code> | 协议字段 | <code>43</code> | <code>17613</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[10].length</code> | 协议字段 | <code>7</code> | <code>5</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[10].name</code> | 协议字段 | <code>supported_versions</code> | <code>application_settings</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[12].id</code> | 协议字段 | <code>27</code> | <code>5</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[12].length</code> | 协议字段 | <code>3</code> | <code>5</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[12].name</code> | 协议字段 | <code>compress_certificate</code> | <code>status_request</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[13].id</code> | 协议字段 | <code>17613</code> | <code>43</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[13].length</code> | 协议字段 | <code>5</code> | <code>7</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[13].name</code> | 协议字段 | <code>application_settings</code> | <code>supported_versions</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[14].id</code> | 协议字段 | <code>65037</code> | <code>10</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[14].length</code> | 协议字段 | <code>250</code> | <code>12</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[14].name</code> | 协议字段 | <code>encrypted_client_hello</code> | <code>supported_groups</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[15].id</code> | 协议字段 | <code>0</code> | <code>23</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[15].length</code> | 协议字段 | <code>14</code> | <code>0</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[15].name</code> | 协议字段 | <code>server_name</code> | <code>extended_master_secret</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[16].id</code> | 协议字段 | <code>13</code> | <code>0</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[16].length</code> | 协议字段 | <code>18</code> | <code>14</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[16].name</code> | 协议字段 | <code>signature_algorithms</code> | <code>server_name</code> |
| <code>tls.c2s.handshakes[0].length</code> | 协议字段 | <code>1774</code> | <code>1806</code> |
| <code>tls.c2s.outer_versions.771</code> | 协议字段 | <code>5</code> | <code>6</code> |
| <code>tls.c2s.records[0].end_offset</code> | 协议字段 | <code>1783</code> | <code>1815</code> |
| <code>tls.c2s.records[0].length</code> | 协议字段 | <code>1778</code> | <code>1810</code> |
| <code>tls.c2s.records[1].end_offset</code> | 协议字段 | <code>1789</code> | <code>1821</code> |
| <code>tls.c2s.records[1].start_offset</code> | 协议字段 | <code>1783</code> | <code>1815</code> |
| <code>tls.c2s.records[2].end_offset</code> | 协议字段 | <code>1847</code> | <code>1879</code> |
| <code>tls.c2s.records[2].start_offset</code> | 协议字段 | <code>1789</code> | <code>1821</code> |
| <code>tls.c2s.records[3].end_offset</code> | 协议字段 | <code>1945</code> | <code>1971</code> |
| <code>tls.c2s.records[3].length</code> | 协议字段 | <code>93</code> | <code>87</code> |
| <code>tls.c2s.records[3].start_offset</code> | 协议字段 | <code>1847</code> | <code>1879</code> |
| <code>tls.c2s.records[4].end_offset</code> | 协议字段 | <code>2442</code> | <code>2002</code> |
| <code>tls.c2s.records[4].length</code> | 协议字段 | <code>492</code> | <code>26</code> |
| <code>tls.c2s.records[4].start_offset</code> | 协议字段 | <code>1945</code> | <code>1971</code> |
| <code>tls.c2s.records[5].end_offset</code> | 协议字段 | <code>2473</code> | <code>2494</code> |
| <code>tls.c2s.records[5].length</code> | 协议字段 | <code>26</code> | <code>487</code> |
| <code>tls.c2s.records[5].start_offset</code> | 协议字段 | <code>2442</code> | <code>2002</code> |
| <code>tls.c2s.records[6]</code> | 协议字段 | — | <code>{&#34;end_offset&#34;:2518,&#34;length&#34;:19,&#34;start_offset&#34;:2494,&#34;type&#34;:&#34;application_data&#34;,&#34;version&#34;:771}</code> |
| <code>tls.s2c.records[4].end_offset</code> | 协议字段 | <code>1797</code> | <code>1798</code> |
| <code>tls.s2c.records[4].length</code> | 协议字段 | <code>96</code> | <code>97</code> |
| <code>tls.s2c.records[5].end_offset</code> | 协议字段 | <code>1855</code> | <code>1856</code> |
| <code>tls.s2c.records[5].start_offset</code> | 协议字段 | <code>1797</code> | <code>1798</code> |
| <code>tls.s2c.records[6].end_offset</code> | 协议字段 | <code>1999</code> | <code>2000</code> |
| <code>tls.s2c.records[6].start_offset</code> | 协议字段 | <code>1855</code> | <code>1856</code> |
| <code>tls.s2c.records[7].end_offset</code> | 协议字段 | <code>2030</code> | <code>2031</code> |
| <code>tls.s2c.records[7].start_offset</code> | 协议字段 | <code>1999</code> | <code>2000</code> |
| <code>tls.s2c.records[8].end_offset</code> | 协议字段 | <code>2061</code> | <code>2062</code> |
| <code>tls.s2c.records[8].start_offset</code> | 协议字段 | <code>2030</code> | <code>2031</code> |
| <code>tls.s2c.records[9].end_offset</code> | 协议字段 | <code>2226</code> | <code>2227</code> |
| <code>tls.s2c.records[9].start_offset</code> | 协议字段 | <code>2061</code> | <code>2062</code> |
| <code>tls.s2c.records[10].end_offset</code> | 协议字段 | <code>2250</code> | <code>2251</code> |
| <code>tls.s2c.records[10].start_offset</code> | 协议字段 | <code>2226</code> | <code>2227</code> |

## 读块分片、握手里程碑与关闭时间线

| 字段 | 类型 | cold-chromium133/conn-001.profile.json | cold-utls133/conn-001.profile.json |
| --- | --- | --- | --- |
| <code>timing.directions.c2s.chunk_lengths</code> | 时序 / 形态 | <code>[1783,64,98,528]</code> | <code>[1815,64,92,31,492,24]</code> |
| <code>timing.directions.c2s.chunks[0].byte_end</code> | 时序 / 形态 | <code>1783</code> | <code>1815</code> |
| <code>timing.directions.c2s.chunks[1].byte_end</code> | 时序 / 形态 | <code>1847</code> | <code>1879</code> |
| <code>timing.directions.c2s.chunks[1].byte_start</code> | 时序 / 形态 | <code>1783</code> | <code>1815</code> |
| <code>timing.directions.c2s.chunks[1].time_ns</code> | 时序 / 形态 | <code>17155917</code> | <code>3263583</code> |
| <code>timing.directions.c2s.chunks[2].byte_end</code> | 时序 / 形态 | <code>1945</code> | <code>1971</code> |
| <code>timing.directions.c2s.chunks[2].byte_start</code> | 时序 / 形态 | <code>1847</code> | <code>1879</code> |
| <code>timing.directions.c2s.chunks[2].time_ns</code> | 时序 / 形态 | <code>17551542</code> | <code>3869375</code> |
| <code>timing.directions.c2s.chunks[3].byte_end</code> | 时序 / 形态 | <code>2473</code> | <code>2002</code> |
| <code>timing.directions.c2s.chunks[3].byte_start</code> | 时序 / 形态 | <code>1945</code> | <code>1971</code> |
| <code>timing.directions.c2s.chunks[3].chunk_index</code> | 时序 / 形态 | <code>6</code> | <code>5</code> |
| <code>timing.directions.c2s.chunks[3].event_index</code> | 时序 / 形态 | <code>6</code> | <code>5</code> |
| <code>timing.directions.c2s.chunks[3].time_ns</code> | 时序 / 形态 | <code>18003375</code> | <code>4009917</code> |
| <code>timing.directions.c2s.chunks[4]</code> | 时序 / 形态 | — | <code>{&#34;byte_end&#34;:2494,&#34;byte_start&#34;:2002,&#34;chunk_index&#34;:6,&#34;event_index&#34;:6,&#34;time_ns&#34;:4079458}</code> |
| <code>timing.directions.c2s.chunks[5]</code> | 时序 / 形态 | — | <code>{&#34;byte_end&#34;:2518,&#34;byte_start&#34;:2494,&#34;chunk_index&#34;:8,&#34;event_index&#34;:8,&#34;time_ns&#34;:4315667}</code> |
| <code>timing.directions.c2s.milestones.eof.complete_ns</code> | 时序 / 形态 | <code>21306292</code> | <code>4324375</code> |
| <code>timing.directions.c2s.milestones.eof.first_seen_ns</code> | 时序 / 形态 | <code>21306292</code> | <code>4324375</code> |
| <code>timing.directions.c2s.milestones.fin.complete_ns</code> | 时序 / 形态 | <code>21325792</code> | <code>4331042</code> |
| <code>timing.directions.c2s.milestones.fin.first_seen_ns</code> | 时序 / 形态 | <code>21325792</code> | <code>4331042</code> |
| <code>timing.directions.c2s.record_chunks</code> | 时序 / 形态 | <code>[1,1,1,1,1,1]</code> | <code>[1,1,1,1,1,1,1]</code> |
| <code>timing.directions.c2s.records_per_chunk</code> | 时序 / 形态 | <code>[1,2,1,2]</code> | <code>[1,2,1,1,1,1]</code> |
| <code>timing.directions.c2s.whole_records_per_chunk</code> | 时序 / 形态 | <code>[1,2,1,2]</code> | <code>[1,2,1,1,1,1]</code> |
| <code>timing.directions.s2c.chunk_lengths</code> | 时序 / 形态 | <code>[1999,31,31,165,24]</code> | <code>[2000,62,165,24]</code> |
| <code>timing.directions.s2c.chunks[0].byte_end</code> | 时序 / 形态 | <code>1999</code> | <code>2000</code> |
| <code>timing.directions.s2c.chunks[0].time_ns</code> | 时序 / 形态 | <code>13449500</code> | <code>2518708</code> |
| <code>timing.directions.s2c.chunks[1].byte_end</code> | 时序 / 形态 | <code>2030</code> | <code>2062</code> |
| <code>timing.directions.s2c.chunks[1].byte_start</code> | 时序 / 形态 | <code>1999</code> | <code>2000</code> |
| <code>timing.directions.s2c.chunks[1].time_ns</code> | 时序 / 形态 | <code>17786792</code> | <code>3937375</code> |
| <code>timing.directions.s2c.chunks[2].byte_end</code> | 时序 / 形态 | <code>2061</code> | <code>2227</code> |
| <code>timing.directions.s2c.chunks[2].byte_start</code> | 时序 / 形态 | <code>2030</code> | <code>2062</code> |
| <code>timing.directions.s2c.chunks[2].chunk_index</code> | 时序 / 形态 | <code>5</code> | <code>7</code> |
| <code>timing.directions.s2c.chunks[2].event_index</code> | 时序 / 形态 | <code>5</code> | <code>7</code> |
| <code>timing.directions.s2c.chunks[2].time_ns</code> | 时序 / 形态 | <code>17934542</code> | <code>4201750</code> |
| <code>timing.directions.s2c.chunks[3].byte_end</code> | 时序 / 形态 | <code>2226</code> | <code>2251</code> |
| <code>timing.directions.s2c.chunks[3].byte_start</code> | 时序 / 形态 | <code>2061</code> | <code>2227</code> |
| <code>timing.directions.s2c.chunks[3].chunk_index</code> | 时序 / 形态 | <code>7</code> | <code>9</code> |
| <code>timing.directions.s2c.chunks[3].event_index</code> | 时序 / 形态 | <code>7</code> | <code>11</code> |
| <code>timing.directions.s2c.chunks[3].time_ns</code> | 时序 / 形态 | <code>19672208</code> | <code>4409000</code> |
| <code>timing.directions.s2c.chunks[4]</code> | 时序 / 形态 | <code>{&#34;byte_end&#34;:2250,&#34;byte_start&#34;:2226,&#34;chunk_index&#34;:8,&#34;event_index&#34;:10,&#34;time_ns&#34;:21446750}</code> | — |
| <code>timing.directions.s2c.milestones.eof.complete_ns</code> | 时序 / 形态 | <code>21454333</code> | <code>4413583</code> |
| <code>timing.directions.s2c.milestones.eof.first_seen_ns</code> | 时序 / 形态 | <code>21454333</code> | <code>4413583</code> |
| <code>timing.directions.s2c.milestones.fin.complete_ns</code> | 时序 / 形态 | <code>21456417</code> | <code>4418083</code> |
| <code>timing.directions.s2c.milestones.fin.first_seen_ns</code> | 时序 / 形态 | <code>21456417</code> | <code>4418083</code> |
| <code>timing.directions.s2c.milestones.server_hello.complete_ns</code> | 时序 / 形态 | <code>13449500</code> | <code>2518708</code> |
| <code>timing.directions.s2c.milestones.server_hello.first_seen_ns</code> | 时序 / 形态 | <code>13449500</code> | <code>2518708</code> |
| <code>timing.directions.s2c.records_per_chunk</code> | 时序 / 形态 | <code>[7,1,1,1,1]</code> | <code>[7,2,1,1]</code> |
| <code>timing.directions.s2c.whole_records_per_chunk</code> | 时序 / 形态 | <code>[7,1,1,1,1]</code> | <code>[7,2,1,1]</code> |
| <code>timing.events[1].time_ns</code> | 时序 / 形态 | <code>13449500</code> | <code>2518708</code> |
| <code>timing.events[2].time_ns</code> | 时序 / 形态 | <code>17155917</code> | <code>3263583</code> |
| <code>timing.events[3].time_ns</code> | 时序 / 形态 | <code>17551542</code> | <code>3869375</code> |
| <code>timing.events[4].time_ns</code> | 时序 / 形态 | <code>17786792</code> | <code>3937375</code> |
| <code>timing.events[5].direction</code> | 时序 / 形态 | <code>s2c</code> | <code>c2s</code> |
| <code>timing.events[5].time_ns</code> | 时序 / 形态 | <code>17934542</code> | <code>4009917</code> |
| <code>timing.events[6].time_ns</code> | 时序 / 形态 | <code>18003375</code> | <code>4079458</code> |
| <code>timing.events[7].time_ns</code> | 时序 / 形态 | <code>19672208</code> | <code>4201750</code> |
| <code>timing.events[8].chunk_index</code> | 时序 / 形态 | — | <code>8</code> |
| <code>timing.events[8].kind</code> | 时序 / 形态 | <code>eof</code> | <code>data</code> |
| <code>timing.events[8].time_ns</code> | 时序 / 形态 | <code>21306292</code> | <code>4315667</code> |
| <code>timing.events[9].kind</code> | 时序 / 形态 | <code>fin</code> | <code>eof</code> |
| <code>timing.events[9].time_ns</code> | 时序 / 形态 | <code>21325792</code> | <code>4324375</code> |
| <code>timing.events[10].chunk_index</code> | 时序 / 形态 | <code>8</code> | — |
| <code>timing.events[10].direction</code> | 时序 / 形态 | <code>s2c</code> | <code>c2s</code> |
| <code>timing.events[10].kind</code> | 时序 / 形态 | <code>data</code> | <code>fin</code> |
| <code>timing.events[10].time_ns</code> | 时序 / 形态 | <code>21446750</code> | <code>4331042</code> |
| <code>timing.events[11].chunk_index</code> | 时序 / 形态 | — | <code>9</code> |
| <code>timing.events[11].kind</code> | 时序 / 形态 | <code>eof</code> | <code>data</code> |
| <code>timing.events[11].time_ns</code> | 时序 / 形态 | <code>21454333</code> | <code>4409000</code> |
| <code>timing.events[12].kind</code> | 时序 / 形态 | <code>fin</code> | <code>eof</code> |
| <code>timing.events[12].time_ns</code> | 时序 / 形态 | <code>21456417</code> | <code>4413583</code> |
| <code>timing.events[13]</code> | 时序 / 形态 | — | <code>{&#34;direction&#34;:&#34;s2c&#34;,&#34;kind&#34;:&#34;fin&#34;,&#34;time_ns&#34;:4418083}</code> |

## 流量形态与到达间隔

| 字段 | 类型 | cold-chromium133/conn-001.profile.json | cold-utls133/conn-001.profile.json |
| --- | --- | --- | --- |
| <code>timing.traffic_shape.chunk_iat_ns.count</code> | 时序 / 形态 | <code>8</code> | <code>9</code> |
| <code>timing.traffic_shape.chunk_iat_ns.max</code> | 时序 / 形态 | <code>11999667</code> | <code>744875</code> |
| <code>timing.traffic_shape.chunk_iat_ns.p90</code> | 时序 / 形态 | <code>6194392.000000001</code> | <code>633608.6</code> |
| <code>timing.traffic_shape.direction_runs[0].bytes</code> | 时序 / 形态 | <code>1783</code> | <code>1815</code> |
| <code>timing.traffic_shape.direction_runs[1].bytes</code> | 时序 / 形态 | <code>1999</code> | <code>2000</code> |
| <code>timing.traffic_shape.direction_runs[2].bytes</code> | 时序 / 形态 | <code>162</code> | <code>156</code> |
| <code>timing.traffic_shape.direction_runs[3].chunks</code> | 时序 / 形态 | <code>2</code> | <code>1</code> |
| <code>timing.traffic_shape.direction_runs[4].bytes</code> | 时序 / 形态 | <code>528</code> | <code>523</code> |
| <code>timing.traffic_shape.direction_runs[4].chunks</code> | 时序 / 形态 | <code>1</code> | <code>2</code> |
| <code>timing.traffic_shape.direction_runs[5].bytes</code> | 时序 / 形态 | <code>189</code> | <code>165</code> |
| <code>timing.traffic_shape.direction_runs[5].chunks</code> | 时序 / 形态 | <code>2</code> | <code>1</code> |
| <code>timing.traffic_shape.direction_runs[6]</code> | 时序 / 形态 | — | <code>{&#34;bytes&#34;:24,&#34;chunks&#34;:1,&#34;direction&#34;:&#34;c2s&#34;}</code> |
| <code>timing.traffic_shape.direction_runs[7]</code> | 时序 / 形态 | — | <code>{&#34;bytes&#34;:24,&#34;chunks&#34;:1,&#34;direction&#34;:&#34;s2c&#34;}</code> |
| <code>timing.traffic_shape.directions.c2s.chunk_iat_ns.count</code> | 时序 / 形态 | <code>3</code> | <code>5</code> |
| <code>timing.traffic_shape.directions.c2s.chunk_iat_ns.max</code> | 时序 / 形态 | <code>15706084</code> | <code>1126041</code> |
| <code>timing.traffic_shape.directions.c2s.chunk_iat_ns.mean</code> | 时序 / 形态 | <code>5517847.333333333</code> | <code>435625</code> |
| <code>timing.traffic_shape.directions.c2s.chunk_iat_ns.p90</code> | 时序 / 形态 | <code>12655233.8</code> | <code>917941.4</code> |
| <code>timing.traffic_shape.directions.c2s.chunk_lengths.count</code> | 时序 / 形态 | <code>4</code> | <code>6</code> |
| <code>timing.traffic_shape.directions.c2s.chunk_lengths.max</code> | 时序 / 形态 | <code>1783</code> | <code>1815</code> |
| <code>timing.traffic_shape.directions.c2s.chunk_lengths.mean</code> | 时序 / 形态 | <code>618.25</code> | <code>419.6666666666667</code> |
| <code>timing.traffic_shape.directions.c2s.chunk_lengths.min</code> | 时序 / 形态 | <code>64</code> | <code>24</code> |
| <code>timing.traffic_shape.directions.c2s.chunk_lengths.p50</code> | 时序 / 形态 | <code>313</code> | <code>78</code> |
| <code>timing.traffic_shape.directions.c2s.chunk_lengths.p90</code> | 时序 / 形态 | <code>1406.5</code> | <code>1153.5000000000002</code> |
| <code>timing.traffic_shape.directions.c2s.record_iat_ns.count</code> | 时序 / 形态 | <code>5</code> | <code>6</code> |
| <code>timing.traffic_shape.directions.c2s.record_iat_ns.max</code> | 时序 / 形态 | <code>15706084</code> | <code>1126041</code> |
| <code>timing.traffic_shape.directions.c2s.record_iat_ns.p90</code> | 时序 / 形态 | <code>9604383.600000001</code> | <code>865916.5</code> |
| <code>timing.traffic_shape.directions.s2c.chunk_iat_ns.count</code> | 时序 / 形态 | <code>4</code> | <code>3</code> |
| <code>timing.traffic_shape.directions.s2c.chunk_lengths.count</code> | 时序 / 形态 | <code>5</code> | <code>4</code> |
| <code>timing.traffic_shape.directions.s2c.chunk_lengths.max</code> | 时序 / 形态 | <code>1999</code> | <code>2000</code> |
| <code>timing.traffic_shape.directions.s2c.chunk_lengths.mean</code> | 时序 / 形态 | <code>450</code> | <code>562.75</code> |
| <code>timing.traffic_shape.directions.s2c.chunk_lengths.p50</code> | 时序 / 形态 | <code>31</code> | <code>113.5</code> |
| <code>timing.traffic_shape.directions.s2c.chunk_lengths.p90</code> | 时序 / 形态 | <code>1265.4</code> | <code>1449.5000000000002</code> |
| <code>timing.traffic_shape.initial_burst.bytes</code> | 时序 / 形态 | <code>1783</code> | <code>1815</code> |
| <code>timing.traffic_shape.record_iat_ns.count</code> | 时序 / 形态 | <code>16</code> | <code>17</code> |
| <code>timing.traffic_shape.record_iat_ns.max</code> | 时序 / 形态 | <code>11999667</code> | <code>744875</code> |
| <code>tls.c2s.encrypted_record_curve.dynamic_sizing_observed</code> | 时序 / 形态 | <code>true</code> | <code>false</code> |
| <code>tls.c2s.encrypted_record_curve.encrypted_record_lengths</code> | 时序 / 形态 | <code>[53,93,492,26]</code> | <code>[53,87,26,487,19]</code> |
| <code>tls.c2s.encrypted_record_curve.first_n</code> | 时序 / 形态 | <code>4</code> | <code>5</code> |
| <code>tls.c2s.encrypted_record_curve.initial_decreases</code> | 时序 / 形态 | <code>1</code> | <code>2</code> |
| <code>tls.c2s.encrypted_record_curve.length_distribution.count</code> | 时序 / 形态 | <code>4</code> | <code>5</code> |
| <code>tls.c2s.encrypted_record_curve.length_distribution.max</code> | 时序 / 形态 | <code>492</code> | <code>487</code> |
| <code>tls.c2s.encrypted_record_curve.length_distribution.mean</code> | 时序 / 形态 | <code>166</code> | <code>134.4</code> |
| <code>tls.c2s.encrypted_record_curve.length_distribution.min</code> | 时序 / 形态 | <code>26</code> | <code>19</code> |
| <code>tls.c2s.encrypted_record_curve.length_distribution.p50</code> | 时序 / 形态 | <code>73</code> | <code>53</code> |
| <code>tls.c2s.encrypted_record_curve.length_distribution.p90</code> | 时序 / 形态 | <code>372.3</code> | <code>327.00000000000006</code> |
| <code>tls.c2s.encrypted_record_curve.longest_initial_ramp</code> | 时序 / 形态 | <code>3</code> | <code>2</code> |
| <code>tls.s2c.encrypted_record_curve.encrypted_record_lengths</code> | 时序 / 形态 | <code>[36,429,96,53,139,26,26,160,19]</code> | <code>[36,429,97,53,139,26,26,160,19]</code> |
| <code>tls.s2c.encrypted_record_curve.length_distribution.mean</code> | 时序 / 形态 | <code>109.33333333333333</code> | <code>109.44444444444444</code> |

## QUIC Initial 与传输参数

缺少可比较的数据。
