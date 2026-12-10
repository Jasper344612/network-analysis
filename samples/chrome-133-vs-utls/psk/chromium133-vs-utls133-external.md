# TLS / HTTP/2 / QUIC / HTTP/3 差分

对比模式为 <code>external</code>。

共 191 处差异。协议字段 104，时序与流量形态 87，可见性 0。计数按 c2s / s2c 显示。

时间测量容差为 5 ms。字节数和计数按实际值比较。

| 覆盖 | psk-chromium133/conn-002.profile.json | psk-utls133/conn-002.profile.json |
| --- | --- | --- |
| TLS Records | 6 / 9 | 7 / 11 |
| TCP 读块 | 5 / 4 | 6 / 4 |

## TLS 与 QUIC 指纹

| 指纹 | psk-chromium133/conn-002.profile.json | psk-utls133/conn-002.profile.json |
| --- | --- | --- |
| JA3 字符串 | <code>771,4865-4866-4867-49195-49199-49196-49200-52393-52392-49171-49172-156-157-47-53,65281-17613-45-18-0-35-43-65037-27-10-5-11-16-23-51-13-41,4588-29-23-24,0</code> | <code>771,4865-4866-4867-49195-49199-49196-49200-52393-52392-49171-49172-156-157-47-53,27-16-65281-17613-5-51-10-0-43-13-45-11-23-65037-18-35,4588-29-23-24,0</code> |
| JA3 MD5 | <code>cef1c927734969d79700e59744cb347c</code> | <code>4614123e492e67df6dfbb5005528376a</code> |
| JA4 | <code>t13d1517h2_8daaf6152771_b6f405a00624</code> | <code>t13d1516h2_8daaf6152771_d8a2da3f94cd</code> |
| JA4S | <code>t130300_1301_0ee26285a86f</code> | <code>t130200_1301_a56c5b993250</code> |
| QUIC JA4 | — | — |

| 字段 | 类型 | psk-chromium133/conn-002.profile.json | psk-utls133/conn-002.profile.json |
| --- | --- | --- | --- |
| <code>tls.ja3.md5</code> | 协议字段 | <code>cef1c927734969d79700e59744cb347c</code> | <code>4614123e492e67df6dfbb5005528376a</code> |
| <code>tls.ja3.string</code> | 协议字段 | <code>771,4865-4866-4867-49195-49199-49196-49200-52393-52392-49171-49172-156-157-47-53,65281-17613-45-18-0-35-43-65037-27-10-5-11-16-23-51-13-41,4588-29-23-24,0</code> | <code>771,4865-4866-4867-49195-49199-49196-49200-52393-52392-49171-49172-156-157-47-53,27-16-65281-17613-5-51-10-0-43-13-45-11-23-65037-18-35,4588-29-23-24,0</code> |
| <code>tls.ja4</code> | 协议字段 | <code>t13d1517h2_8daaf6152771_b6f405a00624</code> | <code>t13d1516h2_8daaf6152771_d8a2da3f94cd</code> |
| <code>tls.ja4s</code> | 协议字段 | <code>t130300_1301_0ee26285a86f</code> | <code>t130200_1301_a56c5b993250</code> |

## TLS 明文握手与 Record 外层

| 字段 | 类型 | psk-chromium133/conn-002.profile.json | psk-utls133/conn-002.profile.json |
| --- | --- | --- | --- |
| <code>tls.c2s.handshakes[0].end_offset</code> | 协议字段 | <code>1871</code> | <code>1751</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[1].id</code> | 协议字段 | <code>65281</code> | <code>27</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[1].length</code> | 协议字段 | <code>1</code> | <code>3</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[1].name</code> | 协议字段 | <code>renegotiation_info</code> | <code>compress_certificate</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[2].id</code> | 协议字段 | <code>17613</code> | <code>16</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[2].length</code> | 协议字段 | <code>5</code> | <code>14</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[2].name</code> | 协议字段 | <code>application_settings</code> | <code>alpn</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[3].id</code> | 协议字段 | <code>45</code> | <code>65281</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[3].length</code> | 协议字段 | <code>2</code> | <code>1</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[3].name</code> | 协议字段 | <code>psk_key_exchange_modes</code> | <code>renegotiation_info</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[4].id</code> | 协议字段 | <code>18</code> | <code>17613</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[4].length</code> | 协议字段 | <code>0</code> | <code>5</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[4].name</code> | 协议字段 | <code>signed_certificate_timestamp</code> | <code>application_settings</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[5].id</code> | 协议字段 | <code>0</code> | <code>5</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[5].length</code> | 协议字段 | <code>14</code> | <code>5</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[5].name</code> | 协议字段 | <code>server_name</code> | <code>status_request</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[6].id</code> | 协议字段 | <code>35</code> | <code>51</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[6].length</code> | 协议字段 | <code>0</code> | <code>1263</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[6].name</code> | 协议字段 | <code>session_ticket</code> | <code>key_share</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[7].id</code> | 协议字段 | <code>43</code> | <code>10</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[7].length</code> | 协议字段 | <code>7</code> | <code>12</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[7].name</code> | 协议字段 | <code>supported_versions</code> | <code>supported_groups</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[8].id</code> | 协议字段 | <code>65037</code> | <code>0</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[8].length</code> | 协议字段 | <code>186</code> | <code>14</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[8].name</code> | 协议字段 | <code>encrypted_client_hello</code> | <code>server_name</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[9].id</code> | 协议字段 | <code>27</code> | <code>43</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[9].length</code> | 协议字段 | <code>3</code> | <code>7</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[9].name</code> | 协议字段 | <code>compress_certificate</code> | <code>supported_versions</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[10].id</code> | 协议字段 | <code>10</code> | <code>13</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[10].length</code> | 协议字段 | <code>12</code> | <code>18</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[10].name</code> | 协议字段 | <code>supported_groups</code> | <code>signature_algorithms</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[11].id</code> | 协议字段 | <code>5</code> | <code>45</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[11].length</code> | 协议字段 | <code>5</code> | <code>2</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[11].name</code> | 协议字段 | <code>status_request</code> | <code>psk_key_exchange_modes</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[13].id</code> | 协议字段 | <code>16</code> | <code>23</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[13].length</code> | 协议字段 | <code>14</code> | <code>0</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[13].name</code> | 协议字段 | <code>alpn</code> | <code>extended_master_secret</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[14].id</code> | 协议字段 | <code>23</code> | <code>65037</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[14].length</code> | 协议字段 | <code>0</code> | <code>218</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[14].name</code> | 协议字段 | <code>extended_master_secret</code> | <code>encrypted_client_hello</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[15].id</code> | 协议字段 | <code>51</code> | <code>18</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[15].length</code> | 协议字段 | <code>1263</code> | <code>0</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[15].name</code> | 协议字段 | <code>key_share</code> | <code>signed_certificate_timestamp</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[16].id</code> | 协议字段 | <code>13</code> | <code>35</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[16].length</code> | 协议字段 | <code>18</code> | <code>0</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[16].name</code> | 协议字段 | <code>signature_algorithms</code> | <code>session_ticket</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[18]</code> | 协议字段 | <code>{&#34;id&#34;:41,&#34;length&#34;:148,&#34;name&#34;:&#34;pre_shared_key&#34;}</code> | — |
| <code>tls.c2s.handshakes[0].hello.psk</code> | 协议字段 | <code>{&#34;binder_count&#34;:1,&#34;binder_lengths&#34;:[32],&#34;identity_count&#34;:1,&#34;identity_lengths&#34;:[105],&#34;is_last_extension&#34;:true}</code> | — |
| <code>tls.c2s.handshakes[0].length</code> | 协议字段 | <code>1862</code> | <code>1742</code> |
| <code>tls.c2s.outer_versions.771</code> | 协议字段 | <code>5</code> | <code>6</code> |
| <code>tls.c2s.records[0].end_offset</code> | 协议字段 | <code>1871</code> | <code>1751</code> |
| <code>tls.c2s.records[0].length</code> | 协议字段 | <code>1866</code> | <code>1746</code> |
| <code>tls.c2s.records[1].end_offset</code> | 协议字段 | <code>1877</code> | <code>1757</code> |
| <code>tls.c2s.records[1].start_offset</code> | 协议字段 | <code>1871</code> | <code>1751</code> |
| <code>tls.c2s.records[2].end_offset</code> | 协议字段 | <code>1935</code> | <code>1815</code> |
| <code>tls.c2s.records[2].start_offset</code> | 协议字段 | <code>1877</code> | <code>1757</code> |
| <code>tls.c2s.records[3].end_offset</code> | 协议字段 | <code>2033</code> | <code>1907</code> |
| <code>tls.c2s.records[3].length</code> | 协议字段 | <code>93</code> | <code>87</code> |
| <code>tls.c2s.records[3].start_offset</code> | 协议字段 | <code>1935</code> | <code>1815</code> |
| <code>tls.c2s.records[4].end_offset</code> | 协议字段 | <code>2530</code> | <code>2399</code> |
| <code>tls.c2s.records[4].length</code> | 协议字段 | <code>492</code> | <code>487</code> |
| <code>tls.c2s.records[4].start_offset</code> | 协议字段 | <code>2033</code> | <code>1907</code> |
| <code>tls.c2s.records[5].end_offset</code> | 协议字段 | <code>2561</code> | <code>2430</code> |
| <code>tls.c2s.records[5].start_offset</code> | 协议字段 | <code>2530</code> | <code>2399</code> |
| <code>tls.c2s.records[6]</code> | 协议字段 | — | <code>{&#34;end_offset&#34;:2454,&#34;length&#34;:19,&#34;start_offset&#34;:2430,&#34;type&#34;:&#34;application_data&#34;,&#34;version&#34;:771}</code> |
| <code>tls.resumed</code> | 协议字段 | <code>true</code> | <code>false</code> |
| <code>tls.s2c.handshakes[0].end_offset</code> | 协议字段 | <code>1221</code> | <code>1215</code> |
| <code>tls.s2c.handshakes[0].hello.extensions[2]</code> | 协议字段 | <code>{&#34;id&#34;:41,&#34;length&#34;:2,&#34;name&#34;:&#34;pre_shared_key&#34;}</code> | — |
| <code>tls.s2c.handshakes[0].hello.psk</code> | 协议字段 | <code>{&#34;is_last_extension&#34;:true,&#34;selected_identity&#34;:0}</code> | — |
| <code>tls.s2c.handshakes[0].hello.resumed</code> | 协议字段 | <code>true</code> | — |
| <code>tls.s2c.handshakes[0].length</code> | 协议字段 | <code>1212</code> | <code>1206</code> |
| <code>tls.s2c.outer_versions.771</code> | 协议字段 | <code>9</code> | <code>11</code> |
| <code>tls.s2c.records[0].end_offset</code> | 协议字段 | <code>1221</code> | <code>1215</code> |
| <code>tls.s2c.records[0].length</code> | 协议字段 | <code>1216</code> | <code>1210</code> |
| <code>tls.s2c.records[1].end_offset</code> | 协议字段 | <code>1227</code> | <code>1221</code> |
| <code>tls.s2c.records[1].start_offset</code> | 协议字段 | <code>1221</code> | <code>1215</code> |
| <code>tls.s2c.records[2].end_offset</code> | 协议字段 | <code>1264</code> | <code>1262</code> |
| <code>tls.s2c.records[2].length</code> | 协议字段 | <code>32</code> | <code>36</code> |
| <code>tls.s2c.records[2].start_offset</code> | 协议字段 | <code>1227</code> | <code>1221</code> |
| <code>tls.s2c.records[3].end_offset</code> | 协议字段 | <code>1322</code> | <code>1696</code> |
| <code>tls.s2c.records[3].length</code> | 协议字段 | <code>53</code> | <code>429</code> |
| <code>tls.s2c.records[3].start_offset</code> | 协议字段 | <code>1264</code> | <code>1262</code> |
| <code>tls.s2c.records[4].end_offset</code> | 协议字段 | <code>1466</code> | <code>1796</code> |
| <code>tls.s2c.records[4].length</code> | 协议字段 | <code>139</code> | <code>95</code> |
| <code>tls.s2c.records[4].start_offset</code> | 协议字段 | <code>1322</code> | <code>1696</code> |
| <code>tls.s2c.records[5].end_offset</code> | 协议字段 | <code>1497</code> | <code>1854</code> |
| <code>tls.s2c.records[5].length</code> | 协议字段 | <code>26</code> | <code>53</code> |
| <code>tls.s2c.records[5].start_offset</code> | 协议字段 | <code>1466</code> | <code>1796</code> |
| <code>tls.s2c.records[6].end_offset</code> | 协议字段 | <code>1528</code> | <code>1998</code> |
| <code>tls.s2c.records[6].length</code> | 协议字段 | <code>26</code> | <code>139</code> |
| <code>tls.s2c.records[6].start_offset</code> | 协议字段 | <code>1497</code> | <code>1854</code> |
| <code>tls.s2c.records[7].end_offset</code> | 协议字段 | <code>1693</code> | <code>2029</code> |
| <code>tls.s2c.records[7].length</code> | 协议字段 | <code>160</code> | <code>26</code> |
| <code>tls.s2c.records[7].start_offset</code> | 协议字段 | <code>1528</code> | <code>1998</code> |
| <code>tls.s2c.records[8].end_offset</code> | 协议字段 | <code>1717</code> | <code>2060</code> |
| <code>tls.s2c.records[8].length</code> | 协议字段 | <code>19</code> | <code>26</code> |
| <code>tls.s2c.records[8].start_offset</code> | 协议字段 | <code>1693</code> | <code>2029</code> |
| <code>tls.s2c.records[9]</code> | 协议字段 | — | <code>{&#34;end_offset&#34;:2225,&#34;length&#34;:160,&#34;start_offset&#34;:2060,&#34;type&#34;:&#34;application_data&#34;,&#34;version&#34;:771}</code> |
| <code>tls.s2c.records[10]</code> | 协议字段 | — | <code>{&#34;end_offset&#34;:2249,&#34;length&#34;:19,&#34;start_offset&#34;:2225,&#34;type&#34;:&#34;application_data&#34;,&#34;version&#34;:771}</code> |
| <code>tls.selected_identity</code> | 协议字段 | <code>0</code> | — |

## 读块分片、握手里程碑与关闭时间线

| 字段 | 类型 | psk-chromium133/conn-002.profile.json | psk-utls133/conn-002.profile.json |
| --- | --- | --- | --- |
| <code>timing.directions.c2s.chunk_lengths</code> | 时序 / 形态 | <code>[1871,64,98,497,31]</code> | <code>[1751,64,92,492,31,24]</code> |
| <code>timing.directions.c2s.chunks[0].byte_end</code> | 时序 / 形态 | <code>1871</code> | <code>1751</code> |
| <code>timing.directions.c2s.chunks[1].byte_end</code> | 时序 / 形态 | <code>1935</code> | <code>1815</code> |
| <code>timing.directions.c2s.chunks[1].byte_start</code> | 时序 / 形态 | <code>1871</code> | <code>1751</code> |
| <code>timing.directions.c2s.chunks[2].byte_end</code> | 时序 / 形态 | <code>2033</code> | <code>1907</code> |
| <code>timing.directions.c2s.chunks[2].byte_start</code> | 时序 / 形态 | <code>1935</code> | <code>1815</code> |
| <code>timing.directions.c2s.chunks[3].byte_end</code> | 时序 / 形态 | <code>2530</code> | <code>2399</code> |
| <code>timing.directions.c2s.chunks[3].byte_start</code> | 时序 / 形态 | <code>2033</code> | <code>1907</code> |
| <code>timing.directions.c2s.chunks[3].chunk_index</code> | 时序 / 形态 | <code>4</code> | <code>5</code> |
| <code>timing.directions.c2s.chunks[3].event_index</code> | 时序 / 形态 | <code>4</code> | <code>5</code> |
| <code>timing.directions.c2s.chunks[4].byte_end</code> | 时序 / 形态 | <code>2561</code> | <code>2430</code> |
| <code>timing.directions.c2s.chunks[4].byte_start</code> | 时序 / 形态 | <code>2530</code> | <code>2399</code> |
| <code>timing.directions.c2s.chunks[5]</code> | 时序 / 形态 | — | <code>{&#34;byte_end&#34;:2454,&#34;byte_start&#34;:2430,&#34;chunk_index&#34;:8,&#34;event_index&#34;:8,&#34;time_ns&#34;:5455583}</code> |
| <code>timing.directions.c2s.record_chunks</code> | 时序 / 形态 | <code>[1,1,1,1,1,1]</code> | <code>[1,1,1,1,1,1,1]</code> |
| <code>timing.directions.c2s.records_per_chunk</code> | 时序 / 形态 | <code>[1,2,1,1,1]</code> | <code>[1,2,1,1,1,1]</code> |
| <code>timing.directions.c2s.whole_records_per_chunk</code> | 时序 / 形态 | <code>[1,2,1,1,1]</code> | <code>[1,2,1,1,1,1]</code> |
| <code>timing.directions.s2c.chunk_lengths</code> | 时序 / 形态 | <code>[1466,62,165,24]</code> | <code>[1998,62,165,24]</code> |
| <code>timing.directions.s2c.chunks[0].byte_end</code> | 时序 / 形态 | <code>1466</code> | <code>1998</code> |
| <code>timing.directions.s2c.chunks[1].byte_end</code> | 时序 / 形态 | <code>1528</code> | <code>2060</code> |
| <code>timing.directions.s2c.chunks[1].byte_start</code> | 时序 / 形态 | <code>1466</code> | <code>1998</code> |
| <code>timing.directions.s2c.chunks[1].chunk_index</code> | 时序 / 形态 | <code>5</code> | <code>4</code> |
| <code>timing.directions.s2c.chunks[1].event_index</code> | 时序 / 形态 | <code>5</code> | <code>4</code> |
| <code>timing.directions.s2c.chunks[2].byte_end</code> | 时序 / 形态 | <code>1693</code> | <code>2225</code> |
| <code>timing.directions.s2c.chunks[2].byte_start</code> | 时序 / 形态 | <code>1528</code> | <code>2060</code> |
| <code>timing.directions.s2c.chunks[3].byte_end</code> | 时序 / 形态 | <code>1717</code> | <code>2249</code> |
| <code>timing.directions.s2c.chunks[3].byte_start</code> | 时序 / 形态 | <code>1693</code> | <code>2225</code> |
| <code>timing.directions.s2c.chunks[3].chunk_index</code> | 时序 / 形态 | <code>8</code> | <code>9</code> |
| <code>timing.directions.s2c.chunks[3].event_index</code> | 时序 / 形态 | <code>10</code> | <code>11</code> |
| <code>timing.directions.s2c.record_chunks</code> | 时序 / 形态 | <code>[1,1,1,1,1,1,1,1,1]</code> | <code>[1,1,1,1,1,1,1,1,1,1,1]</code> |
| <code>timing.directions.s2c.records_per_chunk</code> | 时序 / 形态 | <code>[5,2,1,1]</code> | <code>[7,2,1,1]</code> |
| <code>timing.directions.s2c.whole_records_per_chunk</code> | 时序 / 形态 | <code>[5,2,1,1]</code> | <code>[7,2,1,1]</code> |
| <code>timing.events[4].direction</code> | 时序 / 形态 | <code>c2s</code> | <code>s2c</code> |
| <code>timing.events[5].direction</code> | 时序 / 形态 | <code>s2c</code> | <code>c2s</code> |
| <code>timing.events[8].chunk_index</code> | 时序 / 形态 | — | <code>8</code> |
| <code>timing.events[8].kind</code> | 时序 / 形态 | <code>eof</code> | <code>data</code> |
| <code>timing.events[9].kind</code> | 时序 / 形态 | <code>fin</code> | <code>eof</code> |
| <code>timing.events[10].chunk_index</code> | 时序 / 形态 | <code>8</code> | — |
| <code>timing.events[10].direction</code> | 时序 / 形态 | <code>s2c</code> | <code>c2s</code> |
| <code>timing.events[10].kind</code> | 时序 / 形态 | <code>data</code> | <code>fin</code> |
| <code>timing.events[11].chunk_index</code> | 时序 / 形态 | — | <code>9</code> |
| <code>timing.events[11].kind</code> | 时序 / 形态 | <code>eof</code> | <code>data</code> |
| <code>timing.events[12].kind</code> | 时序 / 形态 | <code>fin</code> | <code>eof</code> |
| <code>timing.events[13]</code> | 时序 / 形态 | — | <code>{&#34;direction&#34;:&#34;s2c&#34;,&#34;kind&#34;:&#34;fin&#34;,&#34;time_ns&#34;:5597125}</code> |

## 流量形态与到达间隔

| 字段 | 类型 | psk-chromium133/conn-002.profile.json | psk-utls133/conn-002.profile.json |
| --- | --- | --- | --- |
| <code>timing.traffic_shape.chunk_iat_ns.count</code> | 时序 / 形态 | <code>8</code> | <code>9</code> |
| <code>timing.traffic_shape.direction_runs[0].bytes</code> | 时序 / 形态 | <code>1871</code> | <code>1751</code> |
| <code>timing.traffic_shape.direction_runs[1].bytes</code> | 时序 / 形态 | <code>1466</code> | <code>1998</code> |
| <code>timing.traffic_shape.direction_runs[2].bytes</code> | 时序 / 形态 | <code>659</code> | <code>156</code> |
| <code>timing.traffic_shape.direction_runs[2].chunks</code> | 时序 / 形态 | <code>3</code> | <code>2</code> |
| <code>timing.traffic_shape.direction_runs[4].bytes</code> | 时序 / 形态 | <code>31</code> | <code>523</code> |
| <code>timing.traffic_shape.direction_runs[4].chunks</code> | 时序 / 形态 | <code>1</code> | <code>2</code> |
| <code>timing.traffic_shape.direction_runs[5].bytes</code> | 时序 / 形态 | <code>189</code> | <code>165</code> |
| <code>timing.traffic_shape.direction_runs[5].chunks</code> | 时序 / 形态 | <code>2</code> | <code>1</code> |
| <code>timing.traffic_shape.direction_runs[6]</code> | 时序 / 形态 | — | <code>{&#34;bytes&#34;:24,&#34;chunks&#34;:1,&#34;direction&#34;:&#34;c2s&#34;}</code> |
| <code>timing.traffic_shape.direction_runs[7]</code> | 时序 / 形态 | — | <code>{&#34;bytes&#34;:24,&#34;chunks&#34;:1,&#34;direction&#34;:&#34;s2c&#34;}</code> |
| <code>timing.traffic_shape.directions.c2s.chunk_iat_ns.count</code> | 时序 / 形态 | <code>4</code> | <code>5</code> |
| <code>timing.traffic_shape.directions.c2s.chunk_lengths.count</code> | 时序 / 形态 | <code>5</code> | <code>6</code> |
| <code>timing.traffic_shape.directions.c2s.chunk_lengths.max</code> | 时序 / 形态 | <code>1871</code> | <code>1751</code> |
| <code>timing.traffic_shape.directions.c2s.chunk_lengths.mean</code> | 时序 / 形态 | <code>512.2</code> | <code>409</code> |
| <code>timing.traffic_shape.directions.c2s.chunk_lengths.min</code> | 时序 / 形态 | <code>31</code> | <code>24</code> |
| <code>timing.traffic_shape.directions.c2s.chunk_lengths.p50</code> | 时序 / 形态 | <code>98</code> | <code>78</code> |
| <code>timing.traffic_shape.directions.c2s.chunk_lengths.p90</code> | 时序 / 形态 | <code>1321.4</code> | <code>1121.5000000000002</code> |
| <code>timing.traffic_shape.directions.c2s.record_iat_ns.count</code> | 时序 / 形态 | <code>5</code> | <code>6</code> |
| <code>timing.traffic_shape.directions.s2c.chunk_lengths.max</code> | 时序 / 形态 | <code>1466</code> | <code>1998</code> |
| <code>timing.traffic_shape.directions.s2c.chunk_lengths.mean</code> | 时序 / 形态 | <code>429.25</code> | <code>562.25</code> |
| <code>timing.traffic_shape.directions.s2c.chunk_lengths.p90</code> | 时序 / 形态 | <code>1075.7</code> | <code>1448.1000000000001</code> |
| <code>timing.traffic_shape.directions.s2c.record_iat_ns.count</code> | 时序 / 形态 | <code>8</code> | <code>10</code> |
| <code>timing.traffic_shape.initial_burst.bytes</code> | 时序 / 形态 | <code>1871</code> | <code>1751</code> |
| <code>timing.traffic_shape.record_iat_ns.count</code> | 时序 / 形态 | <code>14</code> | <code>17</code> |
| <code>tls.c2s.encrypted_record_curve.encrypted_record_lengths</code> | 时序 / 形态 | <code>[53,93,492,26]</code> | <code>[53,87,487,26,19]</code> |
| <code>tls.c2s.encrypted_record_curve.first_n</code> | 时序 / 形态 | <code>4</code> | <code>5</code> |
| <code>tls.c2s.encrypted_record_curve.initial_decreases</code> | 时序 / 形态 | <code>1</code> | <code>2</code> |
| <code>tls.c2s.encrypted_record_curve.length_distribution.count</code> | 时序 / 形态 | <code>4</code> | <code>5</code> |
| <code>tls.c2s.encrypted_record_curve.length_distribution.max</code> | 时序 / 形态 | <code>492</code> | <code>487</code> |
| <code>tls.c2s.encrypted_record_curve.length_distribution.mean</code> | 时序 / 形态 | <code>166</code> | <code>134.4</code> |
| <code>tls.c2s.encrypted_record_curve.length_distribution.min</code> | 时序 / 形态 | <code>26</code> | <code>19</code> |
| <code>tls.c2s.encrypted_record_curve.length_distribution.p50</code> | 时序 / 形态 | <code>73</code> | <code>53</code> |
| <code>tls.c2s.encrypted_record_curve.length_distribution.p90</code> | 时序 / 形态 | <code>372.3</code> | <code>327.00000000000006</code> |
| <code>tls.s2c.encrypted_record_curve.dynamic_sizing_observed</code> | 时序 / 形态 | <code>true</code> | <code>false</code> |
| <code>tls.s2c.encrypted_record_curve.encrypted_record_lengths</code> | 时序 / 形态 | <code>[32,53,139,26,26,160,19]</code> | <code>[36,429,95,53,139,26,26,160,19]</code> |
| <code>tls.s2c.encrypted_record_curve.first_n</code> | 时序 / 形态 | <code>7</code> | <code>9</code> |
| <code>tls.s2c.encrypted_record_curve.initial_decreases</code> | 时序 / 形态 | <code>2</code> | <code>4</code> |
| <code>tls.s2c.encrypted_record_curve.length_distribution.count</code> | 时序 / 形态 | <code>7</code> | <code>9</code> |
| <code>tls.s2c.encrypted_record_curve.length_distribution.max</code> | 时序 / 形态 | <code>160</code> | <code>429</code> |
| <code>tls.s2c.encrypted_record_curve.length_distribution.mean</code> | 时序 / 形态 | <code>65</code> | <code>109.22222222222223</code> |
| <code>tls.s2c.encrypted_record_curve.length_distribution.p50</code> | 时序 / 形态 | <code>32</code> | <code>53</code> |
| <code>tls.s2c.encrypted_record_curve.length_distribution.p90</code> | 时序 / 形态 | <code>147.4</code> | <code>213.80000000000004</code> |
| <code>tls.s2c.encrypted_record_curve.longest_initial_ramp</code> | 时序 / 形态 | <code>3</code> | <code>2</code> |

## QUIC Initial 与传输参数

缺少可比较的数据。
