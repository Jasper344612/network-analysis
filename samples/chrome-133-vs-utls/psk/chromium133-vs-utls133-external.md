# TLS / HTTP/2 / QUIC / HTTP/3 差分

对比模式为 <code>external</code>。

共 166 处差异。协议字段 111，时序与流量形态 55，可见性 0。计数按 c2s / s2c 显示。

时间测量容差为 5 ms。字节数和计数按实际值比较。

| 覆盖 | chromium133-psk.json | utls133-psk.json |
| --- | --- | --- |
| TLS Records | 6 / 11 | 6 / 13 |
| TCP 读块 | 5 / 4 | 5 / 4 |

## TLS 与 QUIC 指纹

| 指纹 | chromium133-psk.json | utls133-psk.json |
| --- | --- | --- |
| JA3 字符串 | <code>771,4865-4866-4867-49195-49199-49196-49200-52393-52392-49171-49172-156-157-47-53,65281-65037-23-10-51-17613-11-5-13-0-18-16-45-35-43-27-41,4588-29-23-24,0</code> | <code>771,4865-4866-4867-49195-49199-49196-49200-52393-52392-49171-49172-156-157-47-53,5-0-10-11-18-23-43-51-65281-35-16-27-13-17613-65037-45,4588-29-23-24,0</code> |
| JA3 MD5 | <code>26bc01e77e0e6aa32251566d71539da0</code> | <code>d50667b5d344e2511734bbb63371d233</code> |
| JA4 | <code>t13d1517h2_8daaf6152771_b6f405a00624</code> | <code>t13d1516h2_8daaf6152771_d8a2da3f94cd</code> |
| JA4S | <code>t130300_1301_0ee26285a86f</code> | <code>t130200_1301_a56c5b993250</code> |
| QUIC JA4 | — | — |

| 字段 | 类型 | chromium133-psk.json | utls133-psk.json |
| --- | --- | --- | --- |
| <code>tls.ja3.md5</code> | 协议字段 | <code>26bc01e77e0e6aa32251566d71539da0</code> | <code>d50667b5d344e2511734bbb63371d233</code> |
| <code>tls.ja3.string</code> | 协议字段 | <code>771,4865-4866-4867-49195-49199-49196-49200-52393-52392-49171-49172-156-157-47-53,65281-65037-23-10-51-17613-11-5-13-0-18-16-45-35-43-27-41,4588-29-23-24,0</code> | <code>771,4865-4866-4867-49195-49199-49196-49200-52393-52392-49171-49172-156-157-47-53,5-0-10-11-18-23-43-51-65281-35-16-27-13-17613-65037-45,4588-29-23-24,0</code> |
| <code>tls.ja4</code> | 协议字段 | <code>t13d1517h2_8daaf6152771_b6f405a00624</code> | <code>t13d1516h2_8daaf6152771_d8a2da3f94cd</code> |
| <code>tls.ja4s</code> | 协议字段 | <code>t130300_1301_0ee26285a86f</code> | <code>t130200_1301_a56c5b993250</code> |

## TLS 明文握手与 Record 外层

| 字段 | 类型 | chromium133-psk.json | utls133-psk.json |
| --- | --- | --- | --- |
| <code>tls.c2s.handshakes[0].end_offset</code> | 协议字段 | <code>1935</code> | <code>1751</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[1].id</code> | 协议字段 | <code>65281</code> | <code>5</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[1].length</code> | 协议字段 | <code>1</code> | <code>5</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[1].name</code> | 协议字段 | <code>renegotiation_info</code> | <code>status_request</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[2].id</code> | 协议字段 | <code>65037</code> | <code>0</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[2].length</code> | 协议字段 | <code>250</code> | <code>14</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[2].name</code> | 协议字段 | <code>encrypted_client_hello</code> | <code>server_name</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[3].id</code> | 协议字段 | <code>23</code> | <code>10</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[3].length</code> | 协议字段 | <code>0</code> | <code>12</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[3].name</code> | 协议字段 | <code>extended_master_secret</code> | <code>supported_groups</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[4].id</code> | 协议字段 | <code>10</code> | <code>11</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[4].length</code> | 协议字段 | <code>12</code> | <code>2</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[4].name</code> | 协议字段 | <code>supported_groups</code> | <code>ec_point_formats</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[5].id</code> | 协议字段 | <code>51</code> | <code>18</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[5].length</code> | 协议字段 | <code>1263</code> | <code>0</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[5].name</code> | 协议字段 | <code>key_share</code> | <code>signed_certificate_timestamp</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[6].id</code> | 协议字段 | <code>17613</code> | <code>23</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[6].length</code> | 协议字段 | <code>5</code> | <code>0</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[6].name</code> | 协议字段 | <code>application_settings</code> | <code>extended_master_secret</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[7].id</code> | 协议字段 | <code>11</code> | <code>43</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[7].length</code> | 协议字段 | <code>2</code> | <code>7</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[7].name</code> | 协议字段 | <code>ec_point_formats</code> | <code>supported_versions</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[8].id</code> | 协议字段 | <code>5</code> | <code>51</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[8].length</code> | 协议字段 | <code>5</code> | <code>1263</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[8].name</code> | 协议字段 | <code>status_request</code> | <code>key_share</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[9].id</code> | 协议字段 | <code>13</code> | <code>65281</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[9].length</code> | 协议字段 | <code>18</code> | <code>1</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[9].name</code> | 协议字段 | <code>signature_algorithms</code> | <code>renegotiation_info</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[10].id</code> | 协议字段 | <code>0</code> | <code>35</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[10].length</code> | 协议字段 | <code>14</code> | <code>0</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[10].name</code> | 协议字段 | <code>server_name</code> | <code>session_ticket</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[11].id</code> | 协议字段 | <code>18</code> | <code>16</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[11].length</code> | 协议字段 | <code>0</code> | <code>14</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[11].name</code> | 协议字段 | <code>signed_certificate_timestamp</code> | <code>alpn</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[12].id</code> | 协议字段 | <code>16</code> | <code>27</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[12].length</code> | 协议字段 | <code>14</code> | <code>3</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[12].name</code> | 协议字段 | <code>alpn</code> | <code>compress_certificate</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[13].id</code> | 协议字段 | <code>45</code> | <code>13</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[13].length</code> | 协议字段 | <code>2</code> | <code>18</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[13].name</code> | 协议字段 | <code>psk_key_exchange_modes</code> | <code>signature_algorithms</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[14].id</code> | 协议字段 | <code>35</code> | <code>17613</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[14].length</code> | 协议字段 | <code>0</code> | <code>5</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[14].name</code> | 协议字段 | <code>session_ticket</code> | <code>application_settings</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[15].id</code> | 协议字段 | <code>43</code> | <code>65037</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[15].length</code> | 协议字段 | <code>7</code> | <code>218</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[15].name</code> | 协议字段 | <code>supported_versions</code> | <code>encrypted_client_hello</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[16].id</code> | 协议字段 | <code>27</code> | <code>45</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[16].length</code> | 协议字段 | <code>3</code> | <code>2</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[16].name</code> | 协议字段 | <code>compress_certificate</code> | <code>psk_key_exchange_modes</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[18]</code> | 协议字段 | <code>{&#34;id&#34;:41,&#34;length&#34;:148,&#34;name&#34;:&#34;pre_shared_key&#34;}</code> | — |
| <code>tls.c2s.handshakes[0].hello.psk</code> | 协议字段 | <code>{&#34;binder_count&#34;:1,&#34;binder_lengths&#34;:[32],&#34;identity_count&#34;:1,&#34;identity_lengths&#34;:[105],&#34;is_last_extension&#34;:true}</code> | — |
| <code>tls.c2s.handshakes[0].length</code> | 协议字段 | <code>1926</code> | <code>1742</code> |
| <code>tls.c2s.records[0].end_offset</code> | 协议字段 | <code>1935</code> | <code>1751</code> |
| <code>tls.c2s.records[0].length</code> | 协议字段 | <code>1930</code> | <code>1746</code> |
| <code>tls.c2s.records[1].end_offset</code> | 协议字段 | <code>1941</code> | <code>1757</code> |
| <code>tls.c2s.records[1].start_offset</code> | 协议字段 | <code>1935</code> | <code>1751</code> |
| <code>tls.c2s.records[2].end_offset</code> | 协议字段 | <code>1999</code> | <code>1815</code> |
| <code>tls.c2s.records[2].start_offset</code> | 协议字段 | <code>1941</code> | <code>1757</code> |
| <code>tls.c2s.records[3].end_offset</code> | 协议字段 | <code>2097</code> | <code>1907</code> |
| <code>tls.c2s.records[3].length</code> | 协议字段 | <code>93</code> | <code>87</code> |
| <code>tls.c2s.records[3].start_offset</code> | 协议字段 | <code>1999</code> | <code>1815</code> |
| <code>tls.c2s.records[4].end_offset</code> | 协议字段 | <code>2580</code> | <code>2385</code> |
| <code>tls.c2s.records[4].length</code> | 协议字段 | <code>478</code> | <code>473</code> |
| <code>tls.c2s.records[4].start_offset</code> | 协议字段 | <code>2097</code> | <code>1907</code> |
| <code>tls.c2s.records[5].end_offset</code> | 协议字段 | <code>2611</code> | <code>2416</code> |
| <code>tls.c2s.records[5].start_offset</code> | 协议字段 | <code>2580</code> | <code>2385</code> |
| <code>tls.resumed</code> | 协议字段 | <code>true</code> | <code>false</code> |
| <code>tls.s2c.handshakes[0].end_offset</code> | 协议字段 | <code>1221</code> | <code>1215</code> |
| <code>tls.s2c.handshakes[0].hello.extensions[2]</code> | 协议字段 | <code>{&#34;id&#34;:41,&#34;length&#34;:2,&#34;name&#34;:&#34;pre_shared_key&#34;}</code> | — |
| <code>tls.s2c.handshakes[0].hello.psk</code> | 协议字段 | <code>{&#34;is_last_extension&#34;:true,&#34;selected_identity&#34;:0}</code> | — |
| <code>tls.s2c.handshakes[0].hello.resumed</code> | 协议字段 | <code>true</code> | — |
| <code>tls.s2c.handshakes[0].length</code> | 协议字段 | <code>1212</code> | <code>1206</code> |
| <code>tls.s2c.outer_versions.771</code> | 协议字段 | <code>11</code> | <code>13</code> |
| <code>tls.s2c.records[0].end_offset</code> | 协议字段 | <code>1221</code> | <code>1215</code> |
| <code>tls.s2c.records[0].length</code> | 协议字段 | <code>1216</code> | <code>1210</code> |
| <code>tls.s2c.records[1].end_offset</code> | 协议字段 | <code>1227</code> | <code>1221</code> |
| <code>tls.s2c.records[1].start_offset</code> | 协议字段 | <code>1221</code> | <code>1215</code> |
| <code>tls.s2c.records[2].end_offset</code> | 协议字段 | <code>1264</code> | <code>1262</code> |
| <code>tls.s2c.records[2].length</code> | 协议字段 | <code>32</code> | <code>36</code> |
| <code>tls.s2c.records[2].start_offset</code> | 协议字段 | <code>1227</code> | <code>1221</code> |
| <code>tls.s2c.records[3].end_offset</code> | 协议字段 | <code>1322</code> | <code>1653</code> |
| <code>tls.s2c.records[3].length</code> | 协议字段 | <code>53</code> | <code>386</code> |
| <code>tls.s2c.records[3].start_offset</code> | 协议字段 | <code>1264</code> | <code>1262</code> |
| <code>tls.s2c.records[4].end_offset</code> | 协议字段 | <code>1466</code> | <code>1754</code> |
| <code>tls.s2c.records[4].length</code> | 协议字段 | <code>139</code> | <code>96</code> |
| <code>tls.s2c.records[4].start_offset</code> | 协议字段 | <code>1322</code> | <code>1653</code> |
| <code>tls.s2c.records[5].end_offset</code> | 协议字段 | <code>1503</code> | <code>1812</code> |
| <code>tls.s2c.records[5].length</code> | 协议字段 | <code>32</code> | <code>53</code> |
| <code>tls.s2c.records[5].start_offset</code> | 协议字段 | <code>1466</code> | <code>1754</code> |
| <code>tls.s2c.records[6].end_offset</code> | 协议字段 | <code>1534</code> | <code>1956</code> |
| <code>tls.s2c.records[6].length</code> | 协议字段 | <code>26</code> | <code>139</code> |
| <code>tls.s2c.records[6].start_offset</code> | 协议字段 | <code>1503</code> | <code>1812</code> |
| <code>tls.s2c.records[7].end_offset</code> | 协议字段 | <code>1579</code> | <code>1993</code> |
| <code>tls.s2c.records[7].length</code> | 协议字段 | <code>40</code> | <code>32</code> |
| <code>tls.s2c.records[7].start_offset</code> | 协议字段 | <code>1534</code> | <code>1956</code> |
| <code>tls.s2c.records[8].end_offset</code> | 协议字段 | <code>1681</code> | <code>2024</code> |
| <code>tls.s2c.records[8].length</code> | 协议字段 | <code>97</code> | <code>26</code> |
| <code>tls.s2c.records[8].start_offset</code> | 协议字段 | <code>1579</code> | <code>1993</code> |
| <code>tls.s2c.records[9].end_offset</code> | 协议字段 | <code>1720</code> | <code>2069</code> |
| <code>tls.s2c.records[9].length</code> | 协议字段 | <code>34</code> | <code>40</code> |
| <code>tls.s2c.records[9].start_offset</code> | 协议字段 | <code>1681</code> | <code>2024</code> |
| <code>tls.s2c.records[10].end_offset</code> | 协议字段 | <code>1744</code> | <code>2171</code> |
| <code>tls.s2c.records[10].length</code> | 协议字段 | <code>19</code> | <code>97</code> |
| <code>tls.s2c.records[10].start_offset</code> | 协议字段 | <code>1720</code> | <code>2069</code> |
| <code>tls.s2c.records[11]</code> | 协议字段 | — | <code>{&#34;end_offset&#34;:2210,&#34;length&#34;:34,&#34;start_offset&#34;:2171,&#34;type&#34;:&#34;application_data&#34;,&#34;version&#34;:771}</code> |
| <code>tls.s2c.records[12]</code> | 协议字段 | — | <code>{&#34;end_offset&#34;:2234,&#34;length&#34;:19,&#34;start_offset&#34;:2210,&#34;type&#34;:&#34;application_data&#34;,&#34;version&#34;:771}</code> |
| <code>tls.selected_identity</code> | 协议字段 | <code>0</code> | — |

## 读块分片、握手里程碑与关闭时间线

| 字段 | 类型 | chromium133-psk.json | utls133-psk.json |
| --- | --- | --- | --- |
| <code>timing.directions.c2s.chunk_lengths</code> | 时序 / 形态 | <code>[1935,64,98,483,31]</code> | <code>[1751,64,92,478,31]</code> |
| <code>timing.directions.c2s.chunks[0].byte_end</code> | 时序 / 形态 | <code>1935</code> | <code>1751</code> |
| <code>timing.directions.c2s.chunks[1].byte_end</code> | 时序 / 形态 | <code>1999</code> | <code>1815</code> |
| <code>timing.directions.c2s.chunks[1].byte_start</code> | 时序 / 形态 | <code>1935</code> | <code>1751</code> |
| <code>timing.directions.c2s.chunks[2].byte_end</code> | 时序 / 形态 | <code>2097</code> | <code>1907</code> |
| <code>timing.directions.c2s.chunks[2].byte_start</code> | 时序 / 形态 | <code>1999</code> | <code>1815</code> |
| <code>timing.directions.c2s.chunks[3].byte_end</code> | 时序 / 形态 | <code>2580</code> | <code>2385</code> |
| <code>timing.directions.c2s.chunks[3].byte_start</code> | 时序 / 形态 | <code>2097</code> | <code>1907</code> |
| <code>timing.directions.c2s.chunks[4].byte_end</code> | 时序 / 形态 | <code>2611</code> | <code>2416</code> |
| <code>timing.directions.c2s.chunks[4].byte_start</code> | 时序 / 形态 | <code>2580</code> | <code>2385</code> |
| <code>timing.directions.c2s.milestones.rst</code> | 时序 / 形态 | <code>{&#34;complete_event_index&#34;:11,&#34;complete_ns&#34;:1873417,&#34;first_event_index&#34;:11,&#34;first_seen_ns&#34;:1873417}</code> | — |
| <code>timing.directions.s2c.chunk_lengths</code> | 时序 / 形态 | <code>[1466,68,186,24]</code> | <code>[1956,68,186,24]</code> |
| <code>timing.directions.s2c.chunks[0].byte_end</code> | 时序 / 形态 | <code>1466</code> | <code>1956</code> |
| <code>timing.directions.s2c.chunks[1].byte_end</code> | 时序 / 形态 | <code>1534</code> | <code>2024</code> |
| <code>timing.directions.s2c.chunks[1].byte_start</code> | 时序 / 形态 | <code>1466</code> | <code>1956</code> |
| <code>timing.directions.s2c.chunks[2].byte_end</code> | 时序 / 形态 | <code>1720</code> | <code>2210</code> |
| <code>timing.directions.s2c.chunks[2].byte_start</code> | 时序 / 形态 | <code>1534</code> | <code>2024</code> |
| <code>timing.directions.s2c.chunks[3].byte_end</code> | 时序 / 形态 | <code>1744</code> | <code>2234</code> |
| <code>timing.directions.s2c.chunks[3].byte_start</code> | 时序 / 形态 | <code>1720</code> | <code>2210</code> |
| <code>timing.directions.s2c.milestones.eof</code> | 时序 / 形态 | <code>{&#34;complete_event_index&#34;:9,&#34;complete_ns&#34;:1630667,&#34;first_event_index&#34;:9,&#34;first_seen_ns&#34;:1630667}</code> | — |
| <code>timing.directions.s2c.milestones.fin</code> | 时序 / 形态 | <code>{&#34;complete_event_index&#34;:10,&#34;complete_ns&#34;:1638917,&#34;first_event_index&#34;:10,&#34;first_seen_ns&#34;:1638917}</code> | — |
| <code>timing.directions.s2c.milestones.rst</code> | 时序 / 形态 | — | <code>{&#34;complete_event_index&#34;:9,&#34;complete_ns&#34;:3537333,&#34;first_event_index&#34;:9,&#34;first_seen_ns&#34;:3537333}</code> |
| <code>timing.directions.s2c.record_chunks</code> | 时序 / 形态 | <code>[1,1,1,1,1,1,1,1,1,1,1]</code> | <code>[1,1,1,1,1,1,1,1,1,1,1,1,1]</code> |
| <code>timing.directions.s2c.records_per_chunk</code> | 时序 / 形态 | <code>[5,2,3,1]</code> | <code>[7,2,3,1]</code> |
| <code>timing.directions.s2c.whole_records_per_chunk</code> | 时序 / 形态 | <code>[5,2,3,1]</code> | <code>[7,2,3,1]</code> |
| <code>timing.events[9].kind</code> | 时序 / 形态 | <code>eof</code> | <code>rst</code> |
| <code>timing.events[10]</code> | 时序 / 形态 | <code>{&#34;direction&#34;:&#34;s2c&#34;,&#34;kind&#34;:&#34;fin&#34;,&#34;time_ns&#34;:1638917}</code> | — |
| <code>timing.events[11]</code> | 时序 / 形态 | <code>{&#34;direction&#34;:&#34;c2s&#34;,&#34;kind&#34;:&#34;rst&#34;,&#34;time_ns&#34;:1873417}</code> | — |

## 流量形态与到达间隔

| 字段 | 类型 | chromium133-psk.json | utls133-psk.json |
| --- | --- | --- | --- |
| <code>timing.traffic_shape.direction_runs[0].bytes</code> | 时序 / 形态 | <code>1935</code> | <code>1751</code> |
| <code>timing.traffic_shape.direction_runs[1].bytes</code> | 时序 / 形态 | <code>1466</code> | <code>1956</code> |
| <code>timing.traffic_shape.direction_runs[2].bytes</code> | 时序 / 形态 | <code>162</code> | <code>156</code> |
| <code>timing.traffic_shape.direction_runs[4].bytes</code> | 时序 / 形态 | <code>514</code> | <code>509</code> |
| <code>timing.traffic_shape.directions.c2s.chunk_lengths.max</code> | 时序 / 形态 | <code>1935</code> | <code>1751</code> |
| <code>timing.traffic_shape.directions.c2s.chunk_lengths.mean</code> | 时序 / 形态 | <code>522.2</code> | <code>483.2</code> |
| <code>timing.traffic_shape.directions.c2s.chunk_lengths.p50</code> | 时序 / 形态 | <code>98</code> | <code>92</code> |
| <code>timing.traffic_shape.directions.c2s.chunk_lengths.p90</code> | 时序 / 形态 | <code>1354.2</code> | <code>1241.8000000000002</code> |
| <code>timing.traffic_shape.directions.s2c.chunk_lengths.max</code> | 时序 / 形态 | <code>1466</code> | <code>1956</code> |
| <code>timing.traffic_shape.directions.s2c.chunk_lengths.mean</code> | 时序 / 形态 | <code>436</code> | <code>558.5</code> |
| <code>timing.traffic_shape.directions.s2c.chunk_lengths.p90</code> | 时序 / 形态 | <code>1082</code> | <code>1425.0000000000002</code> |
| <code>timing.traffic_shape.directions.s2c.record_iat_ns.count</code> | 时序 / 形态 | <code>10</code> | <code>12</code> |
| <code>timing.traffic_shape.initial_burst.bytes</code> | 时序 / 形态 | <code>1935</code> | <code>1751</code> |
| <code>timing.traffic_shape.record_iat_ns.count</code> | 时序 / 形态 | <code>16</code> | <code>18</code> |
| <code>tls.c2s.encrypted_record_curve.encrypted_record_lengths</code> | 时序 / 形态 | <code>[53,93,478,26]</code> | <code>[53,87,473,26]</code> |
| <code>tls.c2s.encrypted_record_curve.length_distribution.max</code> | 时序 / 形态 | <code>478</code> | <code>473</code> |
| <code>tls.c2s.encrypted_record_curve.length_distribution.mean</code> | 时序 / 形态 | <code>162.5</code> | <code>159.75</code> |
| <code>tls.c2s.encrypted_record_curve.length_distribution.p50</code> | 时序 / 形态 | <code>73</code> | <code>70</code> |
| <code>tls.c2s.encrypted_record_curve.length_distribution.p90</code> | 时序 / 形态 | <code>362.5</code> | <code>357.20000000000005</code> |
| <code>tls.s2c.encrypted_record_curve.encrypted_record_lengths</code> | 时序 / 形态 | <code>[32,53,139,32,26,40,97,34,19]</code> | <code>[36,386,96,53,139,32,26,40,97,34,19]</code> |
| <code>tls.s2c.encrypted_record_curve.first_n</code> | 时序 / 形态 | <code>9</code> | <code>11</code> |
| <code>tls.s2c.encrypted_record_curve.initial_decreases</code> | 时序 / 形态 | <code>4</code> | <code>6</code> |
| <code>tls.s2c.encrypted_record_curve.length_distribution.count</code> | 时序 / 形态 | <code>9</code> | <code>11</code> |
| <code>tls.s2c.encrypted_record_curve.length_distribution.max</code> | 时序 / 形态 | <code>139</code> | <code>386</code> |
| <code>tls.s2c.encrypted_record_curve.length_distribution.mean</code> | 时序 / 形态 | <code>52.44444444444444</code> | <code>87.0909090909091</code> |
| <code>tls.s2c.encrypted_record_curve.length_distribution.p50</code> | 时序 / 形态 | <code>34</code> | <code>40</code> |
| <code>tls.s2c.encrypted_record_curve.length_distribution.p90</code> | 时序 / 形态 | <code>105.4</code> | <code>139</code> |

## QUIC Initial 与传输参数

缺少可比较的数据。
