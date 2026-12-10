# TLS / HTTP/2 / QUIC / HTTP/3 差分

对比模式为 <code>external</code>。

共 153 处差异。协议字段 64，时序与流量形态 89，可见性 0。计数按 c2s / s2c 显示。

时间测量容差为 5 ms。字节数和计数按实际值比较。

| 覆盖 | cold-chromium133/conn-001.profile.json | cold-ctls133/conn-001.profile.json |
| --- | --- | --- |
| TLS Records | 6 / 11 | 6 / 11 |
| TCP 读块 | 4 / 5 | 4 / 4 |

## TLS 与 QUIC 指纹

| 指纹 | cold-chromium133/conn-001.profile.json | cold-ctls133/conn-001.profile.json |
| --- | --- | --- |
| JA3 字符串 | <code>771,4865-4866-4867-49195-49199-49196-49200-52393-52392-49171-49172-156-157-47-53,45-35-23-11-16-10-18-5-65281-43-51-27-17613-65037-0-13,4588-29-23-24,0</code> | <code>771,4865-4866-4867-49195-49199-49196-49200-52393-52392-49171-49172-156-157-47-53,65037-17613-51-16-43-65281-11-45-5-0-13-23-10-18-27-35,4588-29-23-24,0</code> |
| JA3 MD5 | <code>733ab3e487cde485502abee0dbc98218</code> | <code>38200f90d40141b427328c51233ff66e</code> |
| JA4 | <code>t13d1516h2_8daaf6152771_d8a2da3f94cd</code> | <code>t13d1516h2_8daaf6152771_d8a2da3f94cd</code> |
| JA4S | <code>t130200_1301_a56c5b993250</code> | <code>t130200_1301_a56c5b993250</code> |
| QUIC JA4 | — | — |

| 字段 | 类型 | cold-chromium133/conn-001.profile.json | cold-ctls133/conn-001.profile.json |
| --- | --- | --- | --- |
| <code>tls.ja3.md5</code> | 协议字段 | <code>733ab3e487cde485502abee0dbc98218</code> | <code>38200f90d40141b427328c51233ff66e</code> |
| <code>tls.ja3.string</code> | 协议字段 | <code>771,4865-4866-4867-49195-49199-49196-49200-52393-52392-49171-49172-156-157-47-53,45-35-23-11-16-10-18-5-65281-43-51-27-17613-65037-0-13,4588-29-23-24,0</code> | <code>771,4865-4866-4867-49195-49199-49196-49200-52393-52392-49171-49172-156-157-47-53,65037-17613-51-16-43-65281-11-45-5-0-13-23-10-18-27-35,4588-29-23-24,0</code> |

## TLS 明文握手与 Record 外层

| 字段 | 类型 | cold-chromium133/conn-001.profile.json | cold-ctls133/conn-001.profile.json |
| --- | --- | --- | --- |
| <code>tls.c2s.handshakes[0].end_offset</code> | 协议字段 | <code>1783</code> | <code>1815</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[1].id</code> | 协议字段 | <code>45</code> | <code>65037</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[1].length</code> | 协议字段 | <code>2</code> | <code>282</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[1].name</code> | 协议字段 | <code>psk_key_exchange_modes</code> | <code>encrypted_client_hello</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[2].id</code> | 协议字段 | <code>35</code> | <code>17613</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[2].length</code> | 协议字段 | <code>0</code> | <code>5</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[2].name</code> | 协议字段 | <code>session_ticket</code> | <code>application_settings</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[3].id</code> | 协议字段 | <code>23</code> | <code>51</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[3].length</code> | 协议字段 | <code>0</code> | <code>1263</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[3].name</code> | 协议字段 | <code>extended_master_secret</code> | <code>key_share</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[4].id</code> | 协议字段 | <code>11</code> | <code>16</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[4].length</code> | 协议字段 | <code>2</code> | <code>14</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[4].name</code> | 协议字段 | <code>ec_point_formats</code> | <code>alpn</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[5].id</code> | 协议字段 | <code>16</code> | <code>43</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[5].length</code> | 协议字段 | <code>14</code> | <code>7</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[5].name</code> | 协议字段 | <code>alpn</code> | <code>supported_versions</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[6].id</code> | 协议字段 | <code>10</code> | <code>65281</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[6].length</code> | 协议字段 | <code>12</code> | <code>1</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[6].name</code> | 协议字段 | <code>supported_groups</code> | <code>renegotiation_info</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[7].id</code> | 协议字段 | <code>18</code> | <code>11</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[7].length</code> | 协议字段 | <code>0</code> | <code>2</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[7].name</code> | 协议字段 | <code>signed_certificate_timestamp</code> | <code>ec_point_formats</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[8].id</code> | 协议字段 | <code>5</code> | <code>45</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[8].length</code> | 协议字段 | <code>5</code> | <code>2</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[8].name</code> | 协议字段 | <code>status_request</code> | <code>psk_key_exchange_modes</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[9].id</code> | 协议字段 | <code>65281</code> | <code>5</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[9].length</code> | 协议字段 | <code>1</code> | <code>5</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[9].name</code> | 协议字段 | <code>renegotiation_info</code> | <code>status_request</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[10].id</code> | 协议字段 | <code>43</code> | <code>0</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[10].length</code> | 协议字段 | <code>7</code> | <code>14</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[10].name</code> | 协议字段 | <code>supported_versions</code> | <code>server_name</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[11].id</code> | 协议字段 | <code>51</code> | <code>13</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[11].length</code> | 协议字段 | <code>1263</code> | <code>18</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[11].name</code> | 协议字段 | <code>key_share</code> | <code>signature_algorithms</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[12].id</code> | 协议字段 | <code>27</code> | <code>23</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[12].length</code> | 协议字段 | <code>3</code> | <code>0</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[12].name</code> | 协议字段 | <code>compress_certificate</code> | <code>extended_master_secret</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[13].id</code> | 协议字段 | <code>17613</code> | <code>10</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[13].length</code> | 协议字段 | <code>5</code> | <code>12</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[13].name</code> | 协议字段 | <code>application_settings</code> | <code>supported_groups</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[14].id</code> | 协议字段 | <code>65037</code> | <code>18</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[14].length</code> | 协议字段 | <code>250</code> | <code>0</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[14].name</code> | 协议字段 | <code>encrypted_client_hello</code> | <code>signed_certificate_timestamp</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[15].id</code> | 协议字段 | <code>0</code> | <code>27</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[15].length</code> | 协议字段 | <code>14</code> | <code>3</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[15].name</code> | 协议字段 | <code>server_name</code> | <code>compress_certificate</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[16].id</code> | 协议字段 | <code>13</code> | <code>35</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[16].length</code> | 协议字段 | <code>18</code> | <code>0</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[16].name</code> | 协议字段 | <code>signature_algorithms</code> | <code>session_ticket</code> |
| <code>tls.c2s.handshakes[0].length</code> | 协议字段 | <code>1774</code> | <code>1806</code> |
| <code>tls.c2s.records[0].end_offset</code> | 协议字段 | <code>1783</code> | <code>1815</code> |
| <code>tls.c2s.records[0].length</code> | 协议字段 | <code>1778</code> | <code>1810</code> |
| <code>tls.c2s.records[1].end_offset</code> | 协议字段 | <code>1789</code> | <code>1821</code> |
| <code>tls.c2s.records[1].start_offset</code> | 协议字段 | <code>1783</code> | <code>1815</code> |
| <code>tls.c2s.records[2].end_offset</code> | 协议字段 | <code>1847</code> | <code>1879</code> |
| <code>tls.c2s.records[2].start_offset</code> | 协议字段 | <code>1789</code> | <code>1821</code> |
| <code>tls.c2s.records[3].end_offset</code> | 协议字段 | <code>1945</code> | <code>1977</code> |
| <code>tls.c2s.records[3].start_offset</code> | 协议字段 | <code>1847</code> | <code>1879</code> |
| <code>tls.c2s.records[4].end_offset</code> | 协议字段 | <code>2442</code> | <code>2474</code> |
| <code>tls.c2s.records[4].start_offset</code> | 协议字段 | <code>1945</code> | <code>1977</code> |
| <code>tls.c2s.records[5].end_offset</code> | 协议字段 | <code>2473</code> | <code>2505</code> |
| <code>tls.c2s.records[5].start_offset</code> | 协议字段 | <code>2442</code> | <code>2474</code> |

## 读块分片、握手里程碑与关闭时间线

| 字段 | 类型 | cold-chromium133/conn-001.profile.json | cold-ctls133/conn-001.profile.json |
| --- | --- | --- | --- |
| <code>timing.directions.c2s.chunk_lengths</code> | 时序 / 形态 | <code>[1783,64,98,528]</code> | <code>[1815,64,595,31]</code> |
| <code>timing.directions.c2s.chunks[0].byte_end</code> | 时序 / 形态 | <code>1783</code> | <code>1815</code> |
| <code>timing.directions.c2s.chunks[1].byte_end</code> | 时序 / 形态 | <code>1847</code> | <code>1879</code> |
| <code>timing.directions.c2s.chunks[1].byte_start</code> | 时序 / 形态 | <code>1783</code> | <code>1815</code> |
| <code>timing.directions.c2s.chunks[1].time_ns</code> | 时序 / 形态 | <code>17155917</code> | <code>2816250</code> |
| <code>timing.directions.c2s.chunks[2].byte_end</code> | 时序 / 形态 | <code>1945</code> | <code>2474</code> |
| <code>timing.directions.c2s.chunks[2].byte_start</code> | 时序 / 形态 | <code>1847</code> | <code>1879</code> |
| <code>timing.directions.c2s.chunks[2].time_ns</code> | 时序 / 形态 | <code>17551542</code> | <code>3024250</code> |
| <code>timing.directions.c2s.chunks[3].byte_end</code> | 时序 / 形态 | <code>2473</code> | <code>2505</code> |
| <code>timing.directions.c2s.chunks[3].byte_start</code> | 时序 / 形态 | <code>1945</code> | <code>2474</code> |
| <code>timing.directions.c2s.chunks[3].chunk_index</code> | 时序 / 形态 | <code>6</code> | <code>5</code> |
| <code>timing.directions.c2s.chunks[3].event_index</code> | 时序 / 形态 | <code>6</code> | <code>5</code> |
| <code>timing.directions.c2s.chunks[3].time_ns</code> | 时序 / 形态 | <code>18003375</code> | <code>3191000</code> |
| <code>timing.directions.c2s.milestones.eof.complete_ns</code> | 时序 / 形态 | <code>21306292</code> | <code>3455708</code> |
| <code>timing.directions.c2s.milestones.eof.first_seen_ns</code> | 时序 / 形态 | <code>21306292</code> | <code>3455708</code> |
| <code>timing.directions.c2s.milestones.fin.complete_ns</code> | 时序 / 形态 | <code>21325792</code> | <code>3463958</code> |
| <code>timing.directions.c2s.milestones.fin.first_seen_ns</code> | 时序 / 形态 | <code>21325792</code> | <code>3463958</code> |
| <code>timing.directions.c2s.records_per_chunk</code> | 时序 / 形态 | <code>[1,2,1,2]</code> | <code>[1,2,2,1]</code> |
| <code>timing.directions.c2s.whole_records_per_chunk</code> | 时序 / 形态 | <code>[1,2,1,2]</code> | <code>[1,2,2,1]</code> |
| <code>timing.directions.s2c.chunk_lengths</code> | 时序 / 形态 | <code>[1999,31,31,165,24]</code> | <code>[1999,62,165,24]</code> |
| <code>timing.directions.s2c.chunks[0].time_ns</code> | 时序 / 形态 | <code>13449500</code> | <code>2347000</code> |
| <code>timing.directions.s2c.chunks[1].byte_end</code> | 时序 / 形态 | <code>2030</code> | <code>2061</code> |
| <code>timing.directions.s2c.chunks[1].time_ns</code> | 时序 / 形态 | <code>17786792</code> | <code>3118375</code> |
| <code>timing.directions.s2c.chunks[2].byte_end</code> | 时序 / 形态 | <code>2061</code> | <code>2226</code> |
| <code>timing.directions.s2c.chunks[2].byte_start</code> | 时序 / 形态 | <code>2030</code> | <code>2061</code> |
| <code>timing.directions.s2c.chunks[2].chunk_index</code> | 时序 / 形态 | <code>5</code> | <code>6</code> |
| <code>timing.directions.s2c.chunks[2].event_index</code> | 时序 / 形态 | <code>5</code> | <code>6</code> |
| <code>timing.directions.s2c.chunks[2].time_ns</code> | 时序 / 形态 | <code>17934542</code> | <code>3200083</code> |
| <code>timing.directions.s2c.chunks[3].byte_end</code> | 时序 / 形态 | <code>2226</code> | <code>2250</code> |
| <code>timing.directions.s2c.chunks[3].byte_start</code> | 时序 / 形态 | <code>2061</code> | <code>2226</code> |
| <code>timing.directions.s2c.chunks[3].event_index</code> | 时序 / 形态 | <code>7</code> | <code>9</code> |
| <code>timing.directions.s2c.chunks[3].time_ns</code> | 时序 / 形态 | <code>19672208</code> | <code>3550083</code> |
| <code>timing.directions.s2c.chunks[4]</code> | 时序 / 形态 | <code>{&#34;byte_end&#34;:2250,&#34;byte_start&#34;:2226,&#34;chunk_index&#34;:8,&#34;event_index&#34;:10,&#34;time_ns&#34;:21446750}</code> | — |
| <code>timing.directions.s2c.milestones.eof.complete_ns</code> | 时序 / 形态 | <code>21454333</code> | <code>3554542</code> |
| <code>timing.directions.s2c.milestones.eof.first_seen_ns</code> | 时序 / 形态 | <code>21454333</code> | <code>3554542</code> |
| <code>timing.directions.s2c.milestones.fin.complete_ns</code> | 时序 / 形态 | <code>21456417</code> | <code>3557083</code> |
| <code>timing.directions.s2c.milestones.fin.first_seen_ns</code> | 时序 / 形态 | <code>21456417</code> | <code>3557083</code> |
| <code>timing.directions.s2c.milestones.server_hello.complete_ns</code> | 时序 / 形态 | <code>13449500</code> | <code>2347000</code> |
| <code>timing.directions.s2c.milestones.server_hello.first_seen_ns</code> | 时序 / 形态 | <code>13449500</code> | <code>2347000</code> |
| <code>timing.directions.s2c.records_per_chunk</code> | 时序 / 形态 | <code>[7,1,1,1,1]</code> | <code>[7,2,1,1]</code> |
| <code>timing.directions.s2c.whole_records_per_chunk</code> | 时序 / 形态 | <code>[7,1,1,1,1]</code> | <code>[7,2,1,1]</code> |
| <code>timing.events[1].time_ns</code> | 时序 / 形态 | <code>13449500</code> | <code>2347000</code> |
| <code>timing.events[2].time_ns</code> | 时序 / 形态 | <code>17155917</code> | <code>2816250</code> |
| <code>timing.events[3].time_ns</code> | 时序 / 形态 | <code>17551542</code> | <code>3024250</code> |
| <code>timing.events[4].time_ns</code> | 时序 / 形态 | <code>17786792</code> | <code>3118375</code> |
| <code>timing.events[5].direction</code> | 时序 / 形态 | <code>s2c</code> | <code>c2s</code> |
| <code>timing.events[5].time_ns</code> | 时序 / 形态 | <code>17934542</code> | <code>3191000</code> |
| <code>timing.events[6].direction</code> | 时序 / 形态 | <code>c2s</code> | <code>s2c</code> |
| <code>timing.events[6].time_ns</code> | 时序 / 形态 | <code>18003375</code> | <code>3200083</code> |
| <code>timing.events[7].chunk_index</code> | 时序 / 形态 | <code>7</code> | — |
| <code>timing.events[7].direction</code> | 时序 / 形态 | <code>s2c</code> | <code>c2s</code> |
| <code>timing.events[7].kind</code> | 时序 / 形态 | <code>data</code> | <code>eof</code> |
| <code>timing.events[7].time_ns</code> | 时序 / 形态 | <code>19672208</code> | <code>3455708</code> |
| <code>timing.events[8].kind</code> | 时序 / 形态 | <code>eof</code> | <code>fin</code> |
| <code>timing.events[8].time_ns</code> | 时序 / 形态 | <code>21306292</code> | <code>3463958</code> |
| <code>timing.events[9].chunk_index</code> | 时序 / 形态 | — | <code>7</code> |
| <code>timing.events[9].direction</code> | 时序 / 形态 | <code>c2s</code> | <code>s2c</code> |
| <code>timing.events[9].kind</code> | 时序 / 形态 | <code>fin</code> | <code>data</code> |
| <code>timing.events[9].time_ns</code> | 时序 / 形态 | <code>21325792</code> | <code>3550083</code> |
| <code>timing.events[10].chunk_index</code> | 时序 / 形态 | <code>8</code> | — |
| <code>timing.events[10].kind</code> | 时序 / 形态 | <code>data</code> | <code>eof</code> |
| <code>timing.events[10].time_ns</code> | 时序 / 形态 | <code>21446750</code> | <code>3554542</code> |
| <code>timing.events[11].kind</code> | 时序 / 形态 | <code>eof</code> | <code>fin</code> |
| <code>timing.events[11].time_ns</code> | 时序 / 形态 | <code>21454333</code> | <code>3557083</code> |
| <code>timing.events[12]</code> | 时序 / 形态 | <code>{&#34;direction&#34;:&#34;s2c&#34;,&#34;kind&#34;:&#34;fin&#34;,&#34;time_ns&#34;:21456417}</code> | — |

## 流量形态与到达间隔

| 字段 | 类型 | cold-chromium133/conn-001.profile.json | cold-ctls133/conn-001.profile.json |
| --- | --- | --- | --- |
| <code>timing.traffic_shape.chunk_iat_ns.count</code> | 时序 / 形态 | <code>8</code> | <code>7</code> |
| <code>timing.traffic_shape.chunk_iat_ns.max</code> | 时序 / 形态 | <code>11999667</code> | <code>483542</code> |
| <code>timing.traffic_shape.chunk_iat_ns.p90</code> | 时序 / 形态 | <code>6194392.000000001</code> | <code>474966.8</code> |
| <code>timing.traffic_shape.direction_runs[0].bytes</code> | 时序 / 形态 | <code>1783</code> | <code>1815</code> |
| <code>timing.traffic_shape.direction_runs[2].bytes</code> | 时序 / 形态 | <code>162</code> | <code>659</code> |
| <code>timing.traffic_shape.direction_runs[3].chunks</code> | 时序 / 形态 | <code>2</code> | <code>1</code> |
| <code>timing.traffic_shape.direction_runs[4].bytes</code> | 时序 / 形态 | <code>528</code> | <code>31</code> |
| <code>timing.traffic_shape.directions.c2s.chunk_iat_ns.max</code> | 时序 / 形态 | <code>15706084</code> | <code>952792</code> |
| <code>timing.traffic_shape.directions.c2s.chunk_iat_ns.mean</code> | 时序 / 形态 | <code>5517847.333333333</code> | <code>442514</code> |
| <code>timing.traffic_shape.directions.c2s.chunk_iat_ns.p90</code> | 时序 / 形态 | <code>12655233.8</code> | <code>803833.6</code> |
| <code>timing.traffic_shape.directions.c2s.chunk_lengths.max</code> | 时序 / 形态 | <code>1783</code> | <code>1815</code> |
| <code>timing.traffic_shape.directions.c2s.chunk_lengths.mean</code> | 时序 / 形态 | <code>618.25</code> | <code>626.25</code> |
| <code>timing.traffic_shape.directions.c2s.chunk_lengths.min</code> | 时序 / 形态 | <code>64</code> | <code>31</code> |
| <code>timing.traffic_shape.directions.c2s.chunk_lengths.p50</code> | 时序 / 形态 | <code>313</code> | <code>329.5</code> |
| <code>timing.traffic_shape.directions.c2s.chunk_lengths.p90</code> | 时序 / 形态 | <code>1406.5</code> | <code>1449</code> |
| <code>timing.traffic_shape.directions.c2s.record_iat_ns.max</code> | 时序 / 形态 | <code>15706084</code> | <code>952792</code> |
| <code>timing.traffic_shape.directions.c2s.record_iat_ns.p90</code> | 时序 / 形态 | <code>9604383.600000001</code> | <code>654875.2000000001</code> |
| <code>timing.traffic_shape.directions.s2c.chunk_iat_ns.count</code> | 时序 / 形态 | <code>4</code> | <code>3</code> |
| <code>timing.traffic_shape.directions.s2c.chunk_lengths.count</code> | 时序 / 形态 | <code>5</code> | <code>4</code> |
| <code>timing.traffic_shape.directions.s2c.chunk_lengths.mean</code> | 时序 / 形态 | <code>450</code> | <code>562.5</code> |
| <code>timing.traffic_shape.directions.s2c.chunk_lengths.p50</code> | 时序 / 形态 | <code>31</code> | <code>113.5</code> |
| <code>timing.traffic_shape.directions.s2c.chunk_lengths.p90</code> | 时序 / 形态 | <code>1265.4</code> | <code>1448.8000000000002</code> |
| <code>timing.traffic_shape.initial_burst.bytes</code> | 时序 / 形态 | <code>1783</code> | <code>1815</code> |
| <code>timing.traffic_shape.record_iat_ns.max</code> | 时序 / 形态 | <code>11999667</code> | <code>483542</code> |

## QUIC Initial 与传输参数

缺少可比较的数据。
