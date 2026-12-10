# TLS / HTTP/2 / QUIC / HTTP/3 差分

对比模式为 <code>full</code>。

共 127 处差异。协议字段 65，时序与流量形态 62，可见性 0。计数按 c2s / s2c 显示。

时间测量容差为 5 ms。字节数和计数按实际值比较。

| 覆盖 | chromium133-psk.json | ctls133-psk.json |
| --- | --- | --- |
| TLS Records | 6 / 11 | 6 / 11 |
| TLS 解密状态 | <code>full</code> | <code>full</code> |
| TCP 读块 | 5 / 4 | 5 / 5 |
| HTTP/2 Frames | 4 / 5 | 4 / 5 |
| 已映射时间的 HTTP/2 帧 | 4 / 5 | 4 / 5 |
| HTTP/2 ACK 配对 | 2 | 2 |
| 探针 | 0 | 0 |

## TLS、HTTP/2 与 QUIC 指纹

| 指纹 | chromium133-psk.json | ctls133-psk.json |
| --- | --- | --- |
| JA3 字符串 | <code>771,4865-4866-4867-49195-49199-49196-49200-52393-52392-49171-49172-156-157-47-53,65281-65037-23-10-51-17613-11-5-13-0-18-16-45-35-43-27-41,4588-29-23-24,0</code> | <code>771,4865-4866-4867-49195-49199-49196-49200-52393-52392-49171-49172-156-157-47-53,27-16-18-17613-13-10-65037-45-0-35-5-51-43-11-23-65281-41,4588-29-23-24,0</code> |
| JA3 MD5 | <code>26bc01e77e0e6aa32251566d71539da0</code> | <code>4e43a5a1a45f116083ffc272283e6f10</code> |
| JA4 | <code>t13d1517h2_8daaf6152771_b6f405a00624</code> | <code>t13d1517h2_8daaf6152771_b6f405a00624</code> |
| JA4S | <code>t130300_1301_0ee26285a86f</code> | <code>t130300_1301_0ee26285a86f</code> |
| QUIC JA4 | — | — |
| Akamai HTTP/2 | <code>1:65536;2:0;4:6291456;6:262144&#124;15663105&#124;0&#124;m,a,s,p</code> | <code>1:65536;2:0;4:6291456;6:262144&#124;15663105&#124;0&#124;m,a,s,p</code> |

| 字段 | 类型 | chromium133-psk.json | ctls133-psk.json |
| --- | --- | --- | --- |
| <code>tls.ja3.md5</code> | 协议字段 | <code>26bc01e77e0e6aa32251566d71539da0</code> | <code>4e43a5a1a45f116083ffc272283e6f10</code> |
| <code>tls.ja3.string</code> | 协议字段 | <code>771,4865-4866-4867-49195-49199-49196-49200-52393-52392-49171-49172-156-157-47-53,65281-65037-23-10-51-17613-11-5-13-0-18-16-45-35-43-27-41,4588-29-23-24,0</code> | <code>771,4865-4866-4867-49195-49199-49196-49200-52393-52392-49171-49172-156-157-47-53,27-16-18-17613-13-10-65037-45-0-35-5-51-43-11-23-65281-41,4588-29-23-24,0</code> |

## TLS 握手、Record 与解密可见性

| 字段 | 类型 | chromium133-psk.json | ctls133-psk.json |
| --- | --- | --- | --- |
| <code>tls.c2s.handshakes[0].end_offset</code> | 协议字段 | <code>1935</code> | <code>1903</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[1].id</code> | 协议字段 | <code>65281</code> | <code>27</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[1].length</code> | 协议字段 | <code>1</code> | <code>3</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[1].name</code> | 协议字段 | <code>renegotiation_info</code> | <code>compress_certificate</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[2].id</code> | 协议字段 | <code>65037</code> | <code>16</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[2].length</code> | 协议字段 | <code>250</code> | <code>14</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[2].name</code> | 协议字段 | <code>encrypted_client_hello</code> | <code>alpn</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[3].id</code> | 协议字段 | <code>23</code> | <code>18</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[3].name</code> | 协议字段 | <code>extended_master_secret</code> | <code>signed_certificate_timestamp</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[4].id</code> | 协议字段 | <code>10</code> | <code>17613</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[4].length</code> | 协议字段 | <code>12</code> | <code>5</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[4].name</code> | 协议字段 | <code>supported_groups</code> | <code>application_settings</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[5].id</code> | 协议字段 | <code>51</code> | <code>13</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[5].length</code> | 协议字段 | <code>1263</code> | <code>18</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[5].name</code> | 协议字段 | <code>key_share</code> | <code>signature_algorithms</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[6].id</code> | 协议字段 | <code>17613</code> | <code>10</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[6].length</code> | 协议字段 | <code>5</code> | <code>12</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[6].name</code> | 协议字段 | <code>application_settings</code> | <code>supported_groups</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[7].id</code> | 协议字段 | <code>11</code> | <code>65037</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[7].length</code> | 协议字段 | <code>2</code> | <code>218</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[7].name</code> | 协议字段 | <code>ec_point_formats</code> | <code>encrypted_client_hello</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[8].id</code> | 协议字段 | <code>5</code> | <code>45</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[8].length</code> | 协议字段 | <code>5</code> | <code>2</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[8].name</code> | 协议字段 | <code>status_request</code> | <code>psk_key_exchange_modes</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[9].id</code> | 协议字段 | <code>13</code> | <code>0</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[9].length</code> | 协议字段 | <code>18</code> | <code>14</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[9].name</code> | 协议字段 | <code>signature_algorithms</code> | <code>server_name</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[10].id</code> | 协议字段 | <code>0</code> | <code>35</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[10].length</code> | 协议字段 | <code>14</code> | <code>0</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[10].name</code> | 协议字段 | <code>server_name</code> | <code>session_ticket</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[11].id</code> | 协议字段 | <code>18</code> | <code>5</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[11].length</code> | 协议字段 | <code>0</code> | <code>5</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[11].name</code> | 协议字段 | <code>signed_certificate_timestamp</code> | <code>status_request</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[12].id</code> | 协议字段 | <code>16</code> | <code>51</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[12].length</code> | 协议字段 | <code>14</code> | <code>1263</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[12].name</code> | 协议字段 | <code>alpn</code> | <code>key_share</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[13].id</code> | 协议字段 | <code>45</code> | <code>43</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[13].length</code> | 协议字段 | <code>2</code> | <code>7</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[13].name</code> | 协议字段 | <code>psk_key_exchange_modes</code> | <code>supported_versions</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[14].id</code> | 协议字段 | <code>35</code> | <code>11</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[14].length</code> | 协议字段 | <code>0</code> | <code>2</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[14].name</code> | 协议字段 | <code>session_ticket</code> | <code>ec_point_formats</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[15].id</code> | 协议字段 | <code>43</code> | <code>23</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[15].length</code> | 协议字段 | <code>7</code> | <code>0</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[15].name</code> | 协议字段 | <code>supported_versions</code> | <code>extended_master_secret</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[16].id</code> | 协议字段 | <code>27</code> | <code>65281</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[16].length</code> | 协议字段 | <code>3</code> | <code>1</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[16].name</code> | 协议字段 | <code>compress_certificate</code> | <code>renegotiation_info</code> |
| <code>tls.c2s.handshakes[0].length</code> | 协议字段 | <code>1926</code> | <code>1894</code> |
| <code>tls.c2s.handshakes[1].end_offset</code> | 协议字段 | <code>1982</code> | <code>1950</code> |
| <code>tls.c2s.handshakes[1].start_offset</code> | 协议字段 | <code>1946</code> | <code>1914</code> |
| <code>tls.c2s.records[0].end_offset</code> | 协议字段 | <code>1935</code> | <code>1903</code> |
| <code>tls.c2s.records[0].length</code> | 协议字段 | <code>1930</code> | <code>1898</code> |
| <code>tls.c2s.records[1].end_offset</code> | 协议字段 | <code>1941</code> | <code>1909</code> |
| <code>tls.c2s.records[1].start_offset</code> | 协议字段 | <code>1935</code> | <code>1903</code> |
| <code>tls.c2s.records[2].end_offset</code> | 协议字段 | <code>1999</code> | <code>1967</code> |
| <code>tls.c2s.records[2].start_offset</code> | 协议字段 | <code>1941</code> | <code>1909</code> |
| <code>tls.c2s.records[3].end_offset</code> | 协议字段 | <code>2097</code> | <code>2065</code> |
| <code>tls.c2s.records[3].start_offset</code> | 协议字段 | <code>1999</code> | <code>1967</code> |
| <code>tls.c2s.records[4].end_offset</code> | 协议字段 | <code>2580</code> | <code>2548</code> |
| <code>tls.c2s.records[4].start_offset</code> | 协议字段 | <code>2097</code> | <code>2065</code> |
| <code>tls.c2s.records[5].end_offset</code> | 协议字段 | <code>2611</code> | <code>2579</code> |
| <code>tls.c2s.records[5].start_offset</code> | 协议字段 | <code>2580</code> | <code>2548</code> |

## 读块分片、握手里程碑与关闭时间线

| 字段 | 类型 | chromium133-psk.json | ctls133-psk.json |
| --- | --- | --- | --- |
| <code>timing.alert_to_close[0].close_kind</code> | 时序 / 形态 | <code>rst</code> | <code>eof</code> |
| <code>timing.alert_to_close[1].close_direction</code> | 时序 / 形态 | <code>s2c</code> | <code>c2s</code> |
| <code>timing.alert_to_close[1].close_kind</code> | 时序 / 形态 | <code>eof</code> | <code>fin</code> |
| <code>timing.alert_to_close[2].close_kind</code> | 时序 / 形态 | <code>fin</code> | <code>eof</code> |
| <code>timing.alert_to_close[3]</code> | 时序 / 形态 | — | <code>{&#34;alert_code&#34;:0,&#34;alert_direction&#34;:&#34;s2c&#34;,&#34;close_direction&#34;:&#34;s2c&#34;,&#34;close_event_index&#34;:10,&#34;close_kind&#34;:&#34;fin&#34;,&#34;delay_ns&#34;:19041,&#34;record_index&#34;:10}</code> |
| <code>timing.directions.c2s.chunk_lengths</code> | 时序 / 形态 | <code>[1935,64,98,483,31]</code> | <code>[1903,64,98,483,31]</code> |
| <code>timing.directions.c2s.chunks[0].byte_end</code> | 时序 / 形态 | <code>1935</code> | <code>1903</code> |
| <code>timing.directions.c2s.chunks[1].byte_end</code> | 时序 / 形态 | <code>1999</code> | <code>1967</code> |
| <code>timing.directions.c2s.chunks[1].byte_start</code> | 时序 / 形态 | <code>1935</code> | <code>1903</code> |
| <code>timing.directions.c2s.chunks[2].byte_end</code> | 时序 / 形态 | <code>2097</code> | <code>2065</code> |
| <code>timing.directions.c2s.chunks[2].byte_start</code> | 时序 / 形态 | <code>1999</code> | <code>1967</code> |
| <code>timing.directions.c2s.chunks[3].byte_end</code> | 时序 / 形态 | <code>2580</code> | <code>2548</code> |
| <code>timing.directions.c2s.chunks[3].byte_start</code> | 时序 / 形态 | <code>2097</code> | <code>2065</code> |
| <code>timing.directions.c2s.chunks[3].chunk_index</code> | 时序 / 形态 | <code>5</code> | <code>4</code> |
| <code>timing.directions.c2s.chunks[3].event_index</code> | 时序 / 形态 | <code>5</code> | <code>4</code> |
| <code>timing.directions.c2s.chunks[4].byte_end</code> | 时序 / 形态 | <code>2611</code> | <code>2579</code> |
| <code>timing.directions.c2s.chunks[4].byte_start</code> | 时序 / 形态 | <code>2580</code> | <code>2548</code> |
| <code>timing.directions.c2s.chunks[4].chunk_index</code> | 时序 / 形态 | <code>6</code> | <code>9</code> |
| <code>timing.directions.c2s.chunks[4].event_index</code> | 时序 / 形态 | <code>6</code> | <code>11</code> |
| <code>timing.directions.c2s.milestones.eof</code> | 时序 / 形态 | — | <code>{&#34;complete_event_index&#34;:12,&#34;complete_ns&#34;:1927292,&#34;first_event_index&#34;:12,&#34;first_seen_ns&#34;:1927292}</code> |
| <code>timing.directions.c2s.milestones.fin</code> | 时序 / 形态 | — | <code>{&#34;complete_event_index&#34;:13,&#34;complete_ns&#34;:1933167,&#34;first_event_index&#34;:13,&#34;first_seen_ns&#34;:1933167}</code> |
| <code>timing.directions.c2s.milestones.rst</code> | 时序 / 形态 | <code>{&#34;complete_event_index&#34;:11,&#34;complete_ns&#34;:1873417,&#34;first_event_index&#34;:11,&#34;first_seen_ns&#34;:1873417}</code> | — |
| <code>timing.directions.s2c.chunk_lengths</code> | 时序 / 形态 | <code>[1466,68,186,24]</code> | <code>[1466,68,45,141,24]</code> |
| <code>timing.directions.s2c.chunks[1].chunk_index</code> | 时序 / 形态 | <code>4</code> | <code>5</code> |
| <code>timing.directions.s2c.chunks[1].event_index</code> | 时序 / 形态 | <code>4</code> | <code>5</code> |
| <code>timing.directions.s2c.chunks[2].byte_end</code> | 时序 / 形态 | <code>1720</code> | <code>1579</code> |
| <code>timing.directions.s2c.chunks[2].chunk_index</code> | 时序 / 形态 | <code>7</code> | <code>6</code> |
| <code>timing.directions.s2c.chunks[2].event_index</code> | 时序 / 形态 | <code>7</code> | <code>6</code> |
| <code>timing.directions.s2c.chunks[3].byte_end</code> | 时序 / 形态 | <code>1744</code> | <code>1720</code> |
| <code>timing.directions.s2c.chunks[3].byte_start</code> | 时序 / 形态 | <code>1720</code> | <code>1579</code> |
| <code>timing.directions.s2c.chunks[3].chunk_index</code> | 时序 / 形态 | <code>8</code> | <code>7</code> |
| <code>timing.directions.s2c.chunks[3].event_index</code> | 时序 / 形态 | <code>8</code> | <code>7</code> |
| <code>timing.directions.s2c.chunks[4]</code> | 时序 / 形态 | — | <code>{&#34;byte_end&#34;:1744,&#34;byte_start&#34;:1720,&#34;chunk_index&#34;:8,&#34;event_index&#34;:8,&#34;time_ns&#34;:1874167}</code> |
| <code>timing.directions.s2c.handshake_flight_coalescing.first_app_data_chunks</code> | 时序 / 形态 | <code>[4]</code> | <code>[5]</code> |
| <code>timing.directions.s2c.records_per_chunk</code> | 时序 / 形态 | <code>[5,2,3,1]</code> | <code>[5,2,1,2,1]</code> |
| <code>timing.directions.s2c.whole_records_per_chunk</code> | 时序 / 形态 | <code>[5,2,3,1]</code> | <code>[5,2,1,2,1]</code> |
| <code>timing.events[4].direction</code> | 时序 / 形态 | <code>s2c</code> | <code>c2s</code> |
| <code>timing.events[5].direction</code> | 时序 / 形态 | <code>c2s</code> | <code>s2c</code> |
| <code>timing.events[6].direction</code> | 时序 / 形态 | <code>c2s</code> | <code>s2c</code> |
| <code>timing.events[11].chunk_index</code> | 时序 / 形态 | — | <code>9</code> |
| <code>timing.events[11].error</code> | 时序 / 形态 | <code>read tcp 127.0.0.1:56317-&gt;127.0.0.1:56344: read: connection reset by peer</code> | — |
| <code>timing.events[11].kind</code> | 时序 / 形态 | <code>rst</code> | <code>data</code> |
| <code>timing.events[12]</code> | 时序 / 形态 | — | <code>{&#34;direction&#34;:&#34;c2s&#34;,&#34;kind&#34;:&#34;eof&#34;,&#34;time_ns&#34;:1927292}</code> |
| <code>timing.events[13]</code> | 时序 / 形态 | — | <code>{&#34;direction&#34;:&#34;c2s&#34;,&#34;kind&#34;:&#34;fin&#34;,&#34;time_ns&#34;:1933167}</code> |

## 流量形态与到达间隔

| 字段 | 类型 | chromium133-psk.json | ctls133-psk.json |
| --- | --- | --- | --- |
| <code>timing.traffic_shape.chunk_iat_ns.count</code> | 时序 / 形态 | <code>8</code> | <code>9</code> |
| <code>timing.traffic_shape.direction_runs[0].bytes</code> | 时序 / 形态 | <code>1935</code> | <code>1903</code> |
| <code>timing.traffic_shape.direction_runs[2].bytes</code> | 时序 / 形态 | <code>162</code> | <code>645</code> |
| <code>timing.traffic_shape.direction_runs[2].chunks</code> | 时序 / 形态 | <code>2</code> | <code>3</code> |
| <code>timing.traffic_shape.direction_runs[3].bytes</code> | 时序 / 形态 | <code>68</code> | <code>278</code> |
| <code>timing.traffic_shape.direction_runs[3].chunks</code> | 时序 / 形态 | <code>1</code> | <code>4</code> |
| <code>timing.traffic_shape.direction_runs[4].bytes</code> | 时序 / 形态 | <code>514</code> | <code>31</code> |
| <code>timing.traffic_shape.direction_runs[4].chunks</code> | 时序 / 形态 | <code>2</code> | <code>1</code> |
| <code>timing.traffic_shape.direction_runs[5]</code> | 时序 / 形态 | <code>{&#34;bytes&#34;:210,&#34;chunks&#34;:2,&#34;direction&#34;:&#34;s2c&#34;}</code> | — |
| <code>timing.traffic_shape.directions.c2s.chunk_lengths.max</code> | 时序 / 形态 | <code>1935</code> | <code>1903</code> |
| <code>timing.traffic_shape.directions.c2s.chunk_lengths.mean</code> | 时序 / 形态 | <code>522.2</code> | <code>515.8</code> |
| <code>timing.traffic_shape.directions.c2s.chunk_lengths.p90</code> | 时序 / 形态 | <code>1354.2</code> | <code>1335.0000000000002</code> |
| <code>timing.traffic_shape.directions.s2c.chunk_iat_ns.count</code> | 时序 / 形态 | <code>3</code> | <code>4</code> |
| <code>timing.traffic_shape.directions.s2c.chunk_lengths.count</code> | 时序 / 形态 | <code>4</code> | <code>5</code> |
| <code>timing.traffic_shape.directions.s2c.chunk_lengths.mean</code> | 时序 / 形态 | <code>436</code> | <code>348.8</code> |
| <code>timing.traffic_shape.directions.s2c.chunk_lengths.p50</code> | 时序 / 形态 | <code>127</code> | <code>68</code> |
| <code>timing.traffic_shape.directions.s2c.chunk_lengths.p90</code> | 时序 / 形态 | <code>1082</code> | <code>936.0000000000001</code> |
| <code>timing.traffic_shape.initial_burst.bytes</code> | 时序 / 形态 | <code>1935</code> | <code>1903</code> |

## HTTP/2 帧、SETTINGS 与 HPACK

参与比较的字段在设定条件下一致。

## HTTP/2 帧时序与 ACK 延迟

参与比较的字段在设定条件下一致。

## QUIC 与 HTTP/3

缺少可比较的数据。

## 探针响应

缺少可比较的数据。
