# TLS / HTTP/2 / QUIC / HTTP/3 差分

对比模式为 <code>external</code>。

共 174 处差异。协议字段 84，时序与流量形态 90，可见性 0。计数按 c2s / s2c 显示。

时间测量容差为 5 ms。字节数和计数按实际值比较。

| 覆盖 | chromium133-cold.json | utls133-cold.json |
| --- | --- | --- |
| TLS Records | 6 / 13 | 6 / 13 |
| TCP 读块 | 4 / 5 | 5 / 5 |

## TLS 与 QUIC 指纹

| 指纹 | chromium133-cold.json | utls133-cold.json |
| --- | --- | --- |
| JA3 字符串 | <code>771,4865-4866-4867-49195-49199-49196-49200-52393-52392-49171-49172-156-157-47-53,18-45-13-27-35-11-17613-10-23-51-43-5-0-65281-16-65037,4588-29-23-24,0</code> | <code>771,4865-4866-4867-49195-49199-49196-49200-52393-52392-49171-49172-156-157-47-53,65281-23-27-45-11-0-10-5-65037-18-51-16-17613-35-13-43,4588-29-23-24,0</code> |
| JA3 MD5 | <code>14b9dcd0390a9b3fb03c349ed19bdef7</code> | <code>98d01c7550b0900c6e44c5f7a331eaf1</code> |
| JA4 | <code>t13d1516h2_8daaf6152771_d8a2da3f94cd</code> | <code>t13d1516h2_8daaf6152771_d8a2da3f94cd</code> |
| JA4S | <code>t130200_1301_a56c5b993250</code> | <code>t130200_1301_a56c5b993250</code> |
| QUIC JA4 | — | — |

| 字段 | 类型 | chromium133-cold.json | utls133-cold.json |
| --- | --- | --- | --- |
| <code>tls.ja3.md5</code> | 协议字段 | <code>14b9dcd0390a9b3fb03c349ed19bdef7</code> | <code>98d01c7550b0900c6e44c5f7a331eaf1</code> |
| <code>tls.ja3.string</code> | 协议字段 | <code>771,4865-4866-4867-49195-49199-49196-49200-52393-52392-49171-49172-156-157-47-53,18-45-13-27-35-11-17613-10-23-51-43-5-0-65281-16-65037,4588-29-23-24,0</code> | <code>771,4865-4866-4867-49195-49199-49196-49200-52393-52392-49171-49172-156-157-47-53,65281-23-27-45-11-0-10-5-65037-18-51-16-17613-35-13-43,4588-29-23-24,0</code> |

## TLS 明文握手与 Record 外层

| 字段 | 类型 | chromium133-cold.json | utls133-cold.json |
| --- | --- | --- | --- |
| <code>tls.c2s.handshakes[0].end_offset</code> | 协议字段 | <code>1783</code> | <code>1719</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[1].id</code> | 协议字段 | <code>18</code> | <code>65281</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[1].length</code> | 协议字段 | <code>0</code> | <code>1</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[1].name</code> | 协议字段 | <code>signed_certificate_timestamp</code> | <code>renegotiation_info</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[2].id</code> | 协议字段 | <code>45</code> | <code>23</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[2].length</code> | 协议字段 | <code>2</code> | <code>0</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[2].name</code> | 协议字段 | <code>psk_key_exchange_modes</code> | <code>extended_master_secret</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[3].id</code> | 协议字段 | <code>13</code> | <code>27</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[3].length</code> | 协议字段 | <code>18</code> | <code>3</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[3].name</code> | 协议字段 | <code>signature_algorithms</code> | <code>compress_certificate</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[4].id</code> | 协议字段 | <code>27</code> | <code>45</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[4].length</code> | 协议字段 | <code>3</code> | <code>2</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[4].name</code> | 协议字段 | <code>compress_certificate</code> | <code>psk_key_exchange_modes</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[5].id</code> | 协议字段 | <code>35</code> | <code>11</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[5].length</code> | 协议字段 | <code>0</code> | <code>2</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[5].name</code> | 协议字段 | <code>session_ticket</code> | <code>ec_point_formats</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[6].id</code> | 协议字段 | <code>11</code> | <code>0</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[6].length</code> | 协议字段 | <code>2</code> | <code>14</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[6].name</code> | 协议字段 | <code>ec_point_formats</code> | <code>server_name</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[7].id</code> | 协议字段 | <code>17613</code> | <code>10</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[7].length</code> | 协议字段 | <code>5</code> | <code>12</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[7].name</code> | 协议字段 | <code>application_settings</code> | <code>supported_groups</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[8].id</code> | 协议字段 | <code>10</code> | <code>5</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[8].length</code> | 协议字段 | <code>12</code> | <code>5</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[8].name</code> | 协议字段 | <code>supported_groups</code> | <code>status_request</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[9].id</code> | 协议字段 | <code>23</code> | <code>65037</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[9].length</code> | 协议字段 | <code>0</code> | <code>186</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[9].name</code> | 协议字段 | <code>extended_master_secret</code> | <code>encrypted_client_hello</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[10].id</code> | 协议字段 | <code>51</code> | <code>18</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[10].length</code> | 协议字段 | <code>1263</code> | <code>0</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[10].name</code> | 协议字段 | <code>key_share</code> | <code>signed_certificate_timestamp</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[11].id</code> | 协议字段 | <code>43</code> | <code>51</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[11].length</code> | 协议字段 | <code>7</code> | <code>1263</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[11].name</code> | 协议字段 | <code>supported_versions</code> | <code>key_share</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[12].id</code> | 协议字段 | <code>5</code> | <code>16</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[12].length</code> | 协议字段 | <code>5</code> | <code>14</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[12].name</code> | 协议字段 | <code>status_request</code> | <code>alpn</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[13].id</code> | 协议字段 | <code>0</code> | <code>17613</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[13].length</code> | 协议字段 | <code>14</code> | <code>5</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[13].name</code> | 协议字段 | <code>server_name</code> | <code>application_settings</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[14].id</code> | 协议字段 | <code>65281</code> | <code>35</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[14].length</code> | 协议字段 | <code>1</code> | <code>0</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[14].name</code> | 协议字段 | <code>renegotiation_info</code> | <code>session_ticket</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[15].id</code> | 协议字段 | <code>16</code> | <code>13</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[15].length</code> | 协议字段 | <code>14</code> | <code>18</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[15].name</code> | 协议字段 | <code>alpn</code> | <code>signature_algorithms</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[16].id</code> | 协议字段 | <code>65037</code> | <code>43</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[16].length</code> | 协议字段 | <code>250</code> | <code>7</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[16].name</code> | 协议字段 | <code>encrypted_client_hello</code> | <code>supported_versions</code> |
| <code>tls.c2s.handshakes[0].length</code> | 协议字段 | <code>1774</code> | <code>1710</code> |
| <code>tls.c2s.records[0].end_offset</code> | 协议字段 | <code>1783</code> | <code>1719</code> |
| <code>tls.c2s.records[0].length</code> | 协议字段 | <code>1778</code> | <code>1714</code> |
| <code>tls.c2s.records[1].end_offset</code> | 协议字段 | <code>1789</code> | <code>1725</code> |
| <code>tls.c2s.records[1].start_offset</code> | 协议字段 | <code>1783</code> | <code>1719</code> |
| <code>tls.c2s.records[2].end_offset</code> | 协议字段 | <code>1847</code> | <code>1783</code> |
| <code>tls.c2s.records[2].start_offset</code> | 协议字段 | <code>1789</code> | <code>1725</code> |
| <code>tls.c2s.records[3].end_offset</code> | 协议字段 | <code>1945</code> | <code>1875</code> |
| <code>tls.c2s.records[3].length</code> | 协议字段 | <code>93</code> | <code>87</code> |
| <code>tls.c2s.records[3].start_offset</code> | 协议字段 | <code>1847</code> | <code>1783</code> |
| <code>tls.c2s.records[4].end_offset</code> | 协议字段 | <code>2428</code> | <code>2353</code> |
| <code>tls.c2s.records[4].length</code> | 协议字段 | <code>478</code> | <code>473</code> |
| <code>tls.c2s.records[4].start_offset</code> | 协议字段 | <code>1945</code> | <code>1875</code> |
| <code>tls.c2s.records[5].end_offset</code> | 协议字段 | <code>2459</code> | <code>2384</code> |
| <code>tls.c2s.records[5].start_offset</code> | 协议字段 | <code>2428</code> | <code>2353</code> |
| <code>tls.s2c.records[4].end_offset</code> | 协议字段 | <code>1754</code> | <code>1755</code> |
| <code>tls.s2c.records[4].length</code> | 协议字段 | <code>96</code> | <code>97</code> |
| <code>tls.s2c.records[5].end_offset</code> | 协议字段 | <code>1812</code> | <code>1813</code> |
| <code>tls.s2c.records[5].start_offset</code> | 协议字段 | <code>1754</code> | <code>1755</code> |
| <code>tls.s2c.records[6].end_offset</code> | 协议字段 | <code>1956</code> | <code>1957</code> |
| <code>tls.s2c.records[6].start_offset</code> | 协议字段 | <code>1812</code> | <code>1813</code> |
| <code>tls.s2c.records[7].end_offset</code> | 协议字段 | <code>1993</code> | <code>1994</code> |
| <code>tls.s2c.records[7].start_offset</code> | 协议字段 | <code>1956</code> | <code>1957</code> |
| <code>tls.s2c.records[8].end_offset</code> | 协议字段 | <code>2024</code> | <code>2025</code> |
| <code>tls.s2c.records[8].start_offset</code> | 协议字段 | <code>1993</code> | <code>1994</code> |
| <code>tls.s2c.records[9].end_offset</code> | 协议字段 | <code>2069</code> | <code>2070</code> |
| <code>tls.s2c.records[9].start_offset</code> | 协议字段 | <code>2024</code> | <code>2025</code> |
| <code>tls.s2c.records[10].end_offset</code> | 协议字段 | <code>2171</code> | <code>2172</code> |
| <code>tls.s2c.records[10].start_offset</code> | 协议字段 | <code>2069</code> | <code>2070</code> |
| <code>tls.s2c.records[11].end_offset</code> | 协议字段 | <code>2210</code> | <code>2211</code> |
| <code>tls.s2c.records[11].start_offset</code> | 协议字段 | <code>2171</code> | <code>2172</code> |
| <code>tls.s2c.records[12].end_offset</code> | 协议字段 | <code>2234</code> | <code>2235</code> |
| <code>tls.s2c.records[12].start_offset</code> | 协议字段 | <code>2210</code> | <code>2211</code> |

## 读块分片、握手里程碑与关闭时间线

| 字段 | 类型 | chromium133-cold.json | utls133-cold.json |
| --- | --- | --- | --- |
| <code>timing.directions.c2s.chunk_lengths</code> | 时序 / 形态 | <code>[1783,64,98,514]</code> | <code>[1719,64,92,478,31]</code> |
| <code>timing.directions.c2s.chunks[0].byte_end</code> | 时序 / 形态 | <code>1783</code> | <code>1719</code> |
| <code>timing.directions.c2s.chunks[1].byte_end</code> | 时序 / 形态 | <code>1847</code> | <code>1783</code> |
| <code>timing.directions.c2s.chunks[1].byte_start</code> | 时序 / 形态 | <code>1783</code> | <code>1719</code> |
| <code>timing.directions.c2s.chunks[1].time_ns</code> | 时序 / 形态 | <code>8168042</code> | <code>1640042</code> |
| <code>timing.directions.c2s.chunks[2].byte_end</code> | 时序 / 形态 | <code>1945</code> | <code>1875</code> |
| <code>timing.directions.c2s.chunks[2].byte_start</code> | 时序 / 形态 | <code>1847</code> | <code>1783</code> |
| <code>timing.directions.c2s.chunks[2].time_ns</code> | 时序 / 形态 | <code>8510333</code> | <code>1757500</code> |
| <code>timing.directions.c2s.chunks[3].byte_end</code> | 时序 / 形态 | <code>2459</code> | <code>2353</code> |
| <code>timing.directions.c2s.chunks[3].byte_start</code> | 时序 / 形态 | <code>1945</code> | <code>1875</code> |
| <code>timing.directions.c2s.chunks[3].chunk_index</code> | 时序 / 形态 | <code>6</code> | <code>5</code> |
| <code>timing.directions.c2s.chunks[3].event_index</code> | 时序 / 形态 | <code>6</code> | <code>5</code> |
| <code>timing.directions.c2s.chunks[3].time_ns</code> | 时序 / 形态 | <code>9334458</code> | <code>1878167</code> |
| <code>timing.directions.c2s.chunks[4]</code> | 时序 / 形态 | — | <code>{&#34;byte_end&#34;:2384,&#34;byte_start&#34;:2353,&#34;chunk_index&#34;:6,&#34;event_index&#34;:6,&#34;time_ns&#34;:1921375}</code> |
| <code>timing.directions.c2s.milestones.rst</code> | 时序 / 形态 | <code>{&#34;complete_event_index&#34;:11,&#34;complete_ns&#34;:10999250,&#34;first_event_index&#34;:11,&#34;first_seen_ns&#34;:10999250}</code> | — |
| <code>timing.directions.c2s.records_per_chunk</code> | 时序 / 形态 | <code>[1,2,1,2]</code> | <code>[1,2,1,1,1]</code> |
| <code>timing.directions.c2s.whole_records_per_chunk</code> | 时序 / 形态 | <code>[1,2,1,2]</code> | <code>[1,2,1,1,1]</code> |
| <code>timing.directions.s2c.chunk_lengths</code> | 时序 / 形态 | <code>[1956,37,31,186,24]</code> | <code>[1957,68,147,39,24]</code> |
| <code>timing.directions.s2c.chunks[0].byte_end</code> | 时序 / 形态 | <code>1956</code> | <code>1957</code> |
| <code>timing.directions.s2c.chunks[1].byte_end</code> | 时序 / 形态 | <code>1993</code> | <code>2025</code> |
| <code>timing.directions.s2c.chunks[1].byte_start</code> | 时序 / 形态 | <code>1956</code> | <code>1957</code> |
| <code>timing.directions.s2c.chunks[1].time_ns</code> | 时序 / 形态 | <code>8579458</code> | <code>1853459</code> |
| <code>timing.directions.s2c.chunks[2].byte_end</code> | 时序 / 形态 | <code>2024</code> | <code>2172</code> |
| <code>timing.directions.s2c.chunks[2].byte_start</code> | 时序 / 形态 | <code>1993</code> | <code>2025</code> |
| <code>timing.directions.s2c.chunks[2].chunk_index</code> | 时序 / 形态 | <code>5</code> | <code>7</code> |
| <code>timing.directions.s2c.chunks[2].event_index</code> | 时序 / 形态 | <code>5</code> | <code>7</code> |
| <code>timing.directions.s2c.chunks[2].time_ns</code> | 时序 / 形态 | <code>8589000</code> | <code>1969917</code> |
| <code>timing.directions.s2c.chunks[3].byte_end</code> | 时序 / 形态 | <code>2210</code> | <code>2211</code> |
| <code>timing.directions.s2c.chunks[3].byte_start</code> | 时序 / 形态 | <code>2024</code> | <code>2172</code> |
| <code>timing.directions.s2c.chunks[3].chunk_index</code> | 时序 / 形态 | <code>7</code> | <code>8</code> |
| <code>timing.directions.s2c.chunks[3].event_index</code> | 时序 / 形态 | <code>7</code> | <code>8</code> |
| <code>timing.directions.s2c.chunks[3].time_ns</code> | 时序 / 形态 | <code>9484042</code> | <code>1977959</code> |
| <code>timing.directions.s2c.chunks[4].byte_end</code> | 时序 / 形态 | <code>2234</code> | <code>2235</code> |
| <code>timing.directions.s2c.chunks[4].byte_start</code> | 时序 / 形态 | <code>2210</code> | <code>2211</code> |
| <code>timing.directions.s2c.chunks[4].chunk_index</code> | 时序 / 形态 | <code>8</code> | <code>9</code> |
| <code>timing.directions.s2c.chunks[4].event_index</code> | 时序 / 形态 | <code>8</code> | <code>9</code> |
| <code>timing.directions.s2c.chunks[4].time_ns</code> | 时序 / 形态 | <code>9833667</code> | <code>2082709</code> |
| <code>timing.directions.s2c.milestones.eof</code> | 时序 / 形态 | <code>{&#34;complete_event_index&#34;:9,&#34;complete_ns&#34;:9852583,&#34;first_event_index&#34;:9,&#34;first_seen_ns&#34;:9852583}</code> | — |
| <code>timing.directions.s2c.milestones.fin</code> | 时序 / 形态 | <code>{&#34;complete_event_index&#34;:10,&#34;complete_ns&#34;:9872917,&#34;first_event_index&#34;:10,&#34;first_seen_ns&#34;:9872917}</code> | — |
| <code>timing.directions.s2c.milestones.rst</code> | 时序 / 形态 | — | <code>{&#34;complete_event_index&#34;:10,&#34;complete_ns&#34;:2106500,&#34;first_event_index&#34;:10,&#34;first_seen_ns&#34;:2106500}</code> |
| <code>timing.directions.s2c.records_per_chunk</code> | 时序 / 形态 | <code>[7,1,1,3,1]</code> | <code>[7,2,2,1,1]</code> |
| <code>timing.directions.s2c.whole_records_per_chunk</code> | 时序 / 形态 | <code>[7,1,1,3,1]</code> | <code>[7,2,2,1,1]</code> |
| <code>timing.events[2].time_ns</code> | 时序 / 形态 | <code>8168042</code> | <code>1640042</code> |
| <code>timing.events[3].time_ns</code> | 时序 / 形态 | <code>8510333</code> | <code>1757500</code> |
| <code>timing.events[4].time_ns</code> | 时序 / 形态 | <code>8579458</code> | <code>1853459</code> |
| <code>timing.events[5].direction</code> | 时序 / 形态 | <code>s2c</code> | <code>c2s</code> |
| <code>timing.events[5].time_ns</code> | 时序 / 形态 | <code>8589000</code> | <code>1878167</code> |
| <code>timing.events[6].time_ns</code> | 时序 / 形态 | <code>9334458</code> | <code>1921375</code> |
| <code>timing.events[7].time_ns</code> | 时序 / 形态 | <code>9484042</code> | <code>1969917</code> |
| <code>timing.events[8].time_ns</code> | 时序 / 形态 | <code>9833667</code> | <code>1977959</code> |
| <code>timing.events[9].chunk_index</code> | 时序 / 形态 | — | <code>9</code> |
| <code>timing.events[9].kind</code> | 时序 / 形态 | <code>eof</code> | <code>data</code> |
| <code>timing.events[9].time_ns</code> | 时序 / 形态 | <code>9852583</code> | <code>2082709</code> |
| <code>timing.events[10].kind</code> | 时序 / 形态 | <code>fin</code> | <code>rst</code> |
| <code>timing.events[10].time_ns</code> | 时序 / 形态 | <code>9872917</code> | <code>2106500</code> |
| <code>timing.events[11]</code> | 时序 / 形态 | <code>{&#34;direction&#34;:&#34;c2s&#34;,&#34;kind&#34;:&#34;rst&#34;,&#34;time_ns&#34;:10999250}</code> | — |

## 流量形态与到达间隔

| 字段 | 类型 | chromium133-cold.json | utls133-cold.json |
| --- | --- | --- | --- |
| <code>timing.traffic_shape.chunk_iat_ns.count</code> | 时序 / 形态 | <code>8</code> | <code>9</code> |
| <code>timing.traffic_shape.chunk_iat_ns.max</code> | 时序 / 形态 | <code>5833584</code> | <code>620458</code> |
| <code>timing.traffic_shape.direction_runs[0].bytes</code> | 时序 / 形态 | <code>1783</code> | <code>1719</code> |
| <code>timing.traffic_shape.direction_runs[1].bytes</code> | 时序 / 形态 | <code>1956</code> | <code>1957</code> |
| <code>timing.traffic_shape.direction_runs[2].bytes</code> | 时序 / 形态 | <code>162</code> | <code>156</code> |
| <code>timing.traffic_shape.direction_runs[3].chunks</code> | 时序 / 形态 | <code>2</code> | <code>1</code> |
| <code>timing.traffic_shape.direction_runs[4].bytes</code> | 时序 / 形态 | <code>514</code> | <code>509</code> |
| <code>timing.traffic_shape.direction_runs[4].chunks</code> | 时序 / 形态 | <code>1</code> | <code>2</code> |
| <code>timing.traffic_shape.direction_runs[5].chunks</code> | 时序 / 形态 | <code>2</code> | <code>3</code> |
| <code>timing.traffic_shape.directions.c2s.chunk_iat_ns.count</code> | 时序 / 形态 | <code>3</code> | <code>4</code> |
| <code>timing.traffic_shape.directions.c2s.chunk_iat_ns.max</code> | 时序 / 形态 | <code>7672459</code> | <code>1035375</code> |
| <code>timing.traffic_shape.directions.c2s.chunk_iat_ns.p90</code> | 时序 / 形态 | <code>6302792.2</code> | <code>760962.6000000001</code> |
| <code>timing.traffic_shape.directions.c2s.chunk_lengths.count</code> | 时序 / 形态 | <code>4</code> | <code>5</code> |
| <code>timing.traffic_shape.directions.c2s.chunk_lengths.max</code> | 时序 / 形态 | <code>1783</code> | <code>1719</code> |
| <code>timing.traffic_shape.directions.c2s.chunk_lengths.mean</code> | 时序 / 形态 | <code>614.75</code> | <code>476.8</code> |
| <code>timing.traffic_shape.directions.c2s.chunk_lengths.min</code> | 时序 / 形态 | <code>64</code> | <code>31</code> |
| <code>timing.traffic_shape.directions.c2s.chunk_lengths.p50</code> | 时序 / 形态 | <code>306</code> | <code>92</code> |
| <code>timing.traffic_shape.directions.c2s.chunk_lengths.p90</code> | 时序 / 形态 | <code>1402.3000000000002</code> | <code>1222.6000000000001</code> |
| <code>timing.traffic_shape.directions.c2s.record_iat_ns.max</code> | 时序 / 形态 | <code>7672459</code> | <code>1035375</code> |
| <code>timing.traffic_shape.directions.s2c.chunk_iat_ns.max</code> | 时序 / 形态 | <code>6245000</code> | <code>833875</code> |
| <code>timing.traffic_shape.directions.s2c.chunk_lengths.max</code> | 时序 / 形态 | <code>1956</code> | <code>1957</code> |
| <code>timing.traffic_shape.directions.s2c.chunk_lengths.mean</code> | 时序 / 形态 | <code>446.8</code> | <code>447</code> |
| <code>timing.traffic_shape.directions.s2c.chunk_lengths.p50</code> | 时序 / 形态 | <code>37</code> | <code>68</code> |
| <code>timing.traffic_shape.directions.s2c.chunk_lengths.p90</code> | 时序 / 形态 | <code>1248.0000000000002</code> | <code>1233.0000000000002</code> |
| <code>timing.traffic_shape.directions.s2c.record_iat_ns.max</code> | 时序 / 形态 | <code>6245000</code> | <code>833875</code> |
| <code>timing.traffic_shape.initial_burst.bytes</code> | 时序 / 形态 | <code>1783</code> | <code>1719</code> |
| <code>timing.traffic_shape.record_iat_ns.max</code> | 时序 / 形态 | <code>5833584</code> | <code>620458</code> |
| <code>tls.c2s.encrypted_record_curve.encrypted_record_lengths</code> | 时序 / 形态 | <code>[53,93,478,26]</code> | <code>[53,87,473,26]</code> |
| <code>tls.c2s.encrypted_record_curve.length_distribution.max</code> | 时序 / 形态 | <code>478</code> | <code>473</code> |
| <code>tls.c2s.encrypted_record_curve.length_distribution.mean</code> | 时序 / 形态 | <code>162.5</code> | <code>159.75</code> |
| <code>tls.c2s.encrypted_record_curve.length_distribution.p50</code> | 时序 / 形态 | <code>73</code> | <code>70</code> |
| <code>tls.c2s.encrypted_record_curve.length_distribution.p90</code> | 时序 / 形态 | <code>362.5</code> | <code>357.20000000000005</code> |
| <code>tls.s2c.encrypted_record_curve.encrypted_record_lengths</code> | 时序 / 形态 | <code>[36,386,96,53,139,32,26,40,97,34,19]</code> | <code>[36,386,97,53,139,32,26,40,97,34,19]</code> |
| <code>tls.s2c.encrypted_record_curve.length_distribution.mean</code> | 时序 / 形态 | <code>87.0909090909091</code> | <code>87.18181818181819</code> |

## QUIC Initial 与传输参数

缺少可比较的数据。
