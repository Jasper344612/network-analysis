# TLS / HTTP/2 / QUIC / HTTP/3 差分

对比模式为 <code>full</code>。

共 309 处差异。协议字段 245，时序与流量形态 64，可见性 0。计数按 c2s / s2c 显示。

时间测量容差为 5 ms。字节数和计数按实际值比较。

| 覆盖 | chromium133-psk.json | utls133-psk.json |
| --- | --- | --- |
| TLS Records | 6 / 11 | 6 / 13 |
| TLS 解密状态 | <code>full</code> | <code>full</code> |
| TCP 读块 | 5 / 4 | 5 / 4 |
| HTTP/2 Frames | 4 / 5 | 4 / 5 |
| 已映射时间的 HTTP/2 帧 | 4 / 5 | 4 / 5 |
| HTTP/2 ACK 配对 | 2 | 2 |
| 探针 | 0 | 0 |

## TLS、HTTP/2 与 QUIC 指纹

| 指纹 | chromium133-psk.json | utls133-psk.json |
| --- | --- | --- |
| JA3 字符串 | <code>771,4865-4866-4867-49195-49199-49196-49200-52393-52392-49171-49172-156-157-47-53,65281-65037-23-10-51-17613-11-5-13-0-18-16-45-35-43-27-41,4588-29-23-24,0</code> | <code>771,4865-4866-4867-49195-49199-49196-49200-52393-52392-49171-49172-156-157-47-53,5-0-10-11-18-23-43-51-65281-35-16-27-13-17613-65037-45,4588-29-23-24,0</code> |
| JA3 MD5 | <code>26bc01e77e0e6aa32251566d71539da0</code> | <code>d50667b5d344e2511734bbb63371d233</code> |
| JA4 | <code>t13d1517h2_8daaf6152771_b6f405a00624</code> | <code>t13d1516h2_8daaf6152771_d8a2da3f94cd</code> |
| JA4S | <code>t130300_1301_0ee26285a86f</code> | <code>t130200_1301_a56c5b993250</code> |
| QUIC JA4 | — | — |
| Akamai HTTP/2 | <code>1:65536;2:0;4:6291456;6:262144&#124;15663105&#124;0&#124;m,a,s,p</code> | <code>2:0;4:4194304;5:1048576;6:10485760&#124;1073741824&#124;0&#124;a,m,p,s</code> |

| 字段 | 类型 | chromium133-psk.json | utls133-psk.json |
| --- | --- | --- | --- |
| <code>h2.akamai_fingerprint</code> | 协议字段 | <code>1:65536;2:0;4:6291456;6:262144&#124;15663105&#124;0&#124;m,a,s,p</code> | <code>2:0;4:4194304;5:1048576;6:10485760&#124;1073741824&#124;0&#124;a,m,p,s</code> |
| <code>tls.ja3.md5</code> | 协议字段 | <code>26bc01e77e0e6aa32251566d71539da0</code> | <code>d50667b5d344e2511734bbb63371d233</code> |
| <code>tls.ja3.string</code> | 协议字段 | <code>771,4865-4866-4867-49195-49199-49196-49200-52393-52392-49171-49172-156-157-47-53,65281-65037-23-10-51-17613-11-5-13-0-18-16-45-35-43-27-41,4588-29-23-24,0</code> | <code>771,4865-4866-4867-49195-49199-49196-49200-52393-52392-49171-49172-156-157-47-53,5-0-10-11-18-23-43-51-65281-35-16-27-13-17613-65037-45,4588-29-23-24,0</code> |
| <code>tls.ja4</code> | 协议字段 | <code>t13d1517h2_8daaf6152771_b6f405a00624</code> | <code>t13d1516h2_8daaf6152771_d8a2da3f94cd</code> |
| <code>tls.ja4s</code> | 协议字段 | <code>t130300_1301_0ee26285a86f</code> | <code>t130200_1301_a56c5b993250</code> |

## TLS 握手、Record 与解密可见性

| 字段 | 类型 | chromium133-psk.json | utls133-psk.json |
| --- | --- | --- | --- |
| <code>tls.c2s.application_spans[0].end_offset</code> | 协议字段 | <code>76</code> | <code>70</code> |
| <code>tls.c2s.application_spans[1].end_offset</code> | 协议字段 | <code>537</code> | <code>526</code> |
| <code>tls.c2s.application_spans[1].start_offset</code> | 协议字段 | <code>76</code> | <code>70</code> |
| <code>tls.c2s.application_spans[2].end_offset</code> | 协议字段 | <code>546</code> | <code>535</code> |
| <code>tls.c2s.application_spans[2].start_offset</code> | 协议字段 | <code>537</code> | <code>526</code> |
| <code>tls.c2s.encrypted_record_lengths</code> | 协议字段 | <code>[53,93,478,26]</code> | <code>[53,87,473,26]</code> |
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
| <code>tls.c2s.handshakes[1].end_offset</code> | 协议字段 | <code>1982</code> | <code>1798</code> |
| <code>tls.c2s.handshakes[1].start_offset</code> | 协议字段 | <code>1946</code> | <code>1762</code> |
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
| <code>tls.c2s.tls13_record_layer.max_encrypted_record_length</code> | 协议字段 | <code>478</code> | <code>473</code> |
| <code>tls.resumed</code> | 协议字段 | <code>true</code> | — |
| <code>tls.s2c.application_spans[0].record_index</code> | 协议字段 | <code>5</code> | <code>7</code> |
| <code>tls.s2c.application_spans[1].record_index</code> | 协议字段 | <code>6</code> | <code>8</code> |
| <code>tls.s2c.application_spans[2].record_index</code> | 协议字段 | <code>7</code> | <code>9</code> |
| <code>tls.s2c.application_spans[3].record_index</code> | 协议字段 | <code>8</code> | <code>10</code> |
| <code>tls.s2c.application_spans[4].record_index</code> | 协议字段 | <code>9</code> | <code>11</code> |
| <code>tls.s2c.encrypted_record_lengths</code> | 协议字段 | <code>[32,53,139,32,26,40,97,34,19]</code> | <code>[36,386,96,53,139,32,26,40,97,34,19]</code> |
| <code>tls.s2c.handshakes[0].end_offset</code> | 协议字段 | <code>1221</code> | <code>1215</code> |
| <code>tls.s2c.handshakes[0].hello.extensions[2]</code> | 协议字段 | <code>{&#34;id&#34;:41,&#34;length&#34;:2,&#34;name&#34;:&#34;pre_shared_key&#34;}</code> | — |
| <code>tls.s2c.handshakes[0].hello.psk</code> | 协议字段 | <code>{&#34;is_last_extension&#34;:true,&#34;selected_identity&#34;:0}</code> | — |
| <code>tls.s2c.handshakes[0].hello.resumed</code> | 协议字段 | <code>true</code> | — |
| <code>tls.s2c.handshakes[0].length</code> | 协议字段 | <code>1212</code> | <code>1206</code> |
| <code>tls.s2c.handshakes[1].end_offset</code> | 协议字段 | <code>1247</code> | <code>1245</code> |
| <code>tls.s2c.handshakes[1].extensions[1]</code> | 协议字段 | — | <code>{&#34;id&#34;:0,&#34;length&#34;:0,&#34;name&#34;:&#34;server_name&#34;}</code> |
| <code>tls.s2c.handshakes[1].length</code> | 协议字段 | <code>11</code> | <code>15</code> |
| <code>tls.s2c.handshakes[1].start_offset</code> | 协议字段 | <code>1232</code> | <code>1226</code> |
| <code>tls.s2c.handshakes[2].certificate</code> | 协议字段 | — | <code>{&#34;chain_length&#34;:1}</code> |
| <code>tls.s2c.handshakes[2].end_offset</code> | 协议字段 | <code>1305</code> | <code>1636</code> |
| <code>tls.s2c.handshakes[2].length</code> | 协议字段 | <code>32</code> | <code>365</code> |
| <code>tls.s2c.handshakes[2].start_offset</code> | 协议字段 | <code>1269</code> | <code>1267</code> |
| <code>tls.s2c.handshakes[2].type</code> | 协议字段 | <code>finished</code> | <code>certificate</code> |
| <code>tls.s2c.handshakes[3].end_offset</code> | 协议字段 | <code>1449</code> | <code>1737</code> |
| <code>tls.s2c.handshakes[3].epoch</code> | 协议字段 | <code>application</code> | <code>handshake</code> |
| <code>tls.s2c.handshakes[3].length</code> | 协议字段 | <code>118</code> | <code>75</code> |
| <code>tls.s2c.handshakes[3].start_offset</code> | 协议字段 | <code>1327</code> | <code>1658</code> |
| <code>tls.s2c.handshakes[3].ticket_lifetime_seconds</code> | 协议字段 | <code>604800</code> | — |
| <code>tls.s2c.handshakes[3].type</code> | 协议字段 | <code>new_session_ticket</code> | <code>certificate_verify</code> |
| <code>tls.s2c.handshakes[4]</code> | 协议字段 | — | <code>{&#34;end_offset&#34;:1795,&#34;epoch&#34;:&#34;handshake&#34;,&#34;length&#34;:32,&#34;record_indices&#34;:[5],&#34;start_offset&#34;:1759,&#34;type&#34;:&#34;finished&#34;}</code> |
| <code>tls.s2c.handshakes[5]</code> | 协议字段 | — | <code>{&#34;end_offset&#34;:1939,&#34;epoch&#34;:&#34;application&#34;,&#34;length&#34;:118,&#34;record_indices&#34;:[6],&#34;start_offset&#34;:1817,&#34;ticket_lifetime_seconds&#34;:604800,&#34;type&#34;:&#34;new_session_ticket&#34;}</code> |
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
| <code>tls.s2c.records[4].epoch</code> | 协议字段 | <code>application</code> | <code>handshake</code> |
| <code>tls.s2c.records[4].length</code> | 协议字段 | <code>139</code> | <code>96</code> |
| <code>tls.s2c.records[4].start_offset</code> | 协议字段 | <code>1322</code> | <code>1653</code> |
| <code>tls.s2c.records[5].end_offset</code> | 协议字段 | <code>1503</code> | <code>1812</code> |
| <code>tls.s2c.records[5].epoch</code> | 协议字段 | <code>application</code> | <code>handshake</code> |
| <code>tls.s2c.records[5].inner_type</code> | 协议字段 | <code>application_data</code> | <code>handshake</code> |
| <code>tls.s2c.records[5].length</code> | 协议字段 | <code>32</code> | <code>53</code> |
| <code>tls.s2c.records[5].start_offset</code> | 协议字段 | <code>1466</code> | <code>1754</code> |
| <code>tls.s2c.records[6].end_offset</code> | 协议字段 | <code>1534</code> | <code>1956</code> |
| <code>tls.s2c.records[6].inner_type</code> | 协议字段 | <code>application_data</code> | <code>handshake</code> |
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
| <code>tls.s2c.records[10].alerts[0]</code> | 协议字段 | <code>{&#34;code&#34;:0,&#34;description&#34;:&#34;close_notify&#34;,&#34;level&#34;:1,&#34;level_name&#34;:&#34;warning&#34;}</code> | — |
| <code>tls.s2c.records[10].end_offset</code> | 协议字段 | <code>1744</code> | <code>2171</code> |
| <code>tls.s2c.records[10].inner_type</code> | 协议字段 | <code>alert</code> | <code>application_data</code> |
| <code>tls.s2c.records[10].length</code> | 协议字段 | <code>19</code> | <code>97</code> |
| <code>tls.s2c.records[10].start_offset</code> | 协议字段 | <code>1720</code> | <code>2069</code> |
| <code>tls.s2c.records[11]</code> | 协议字段 | — | <code>{&#34;end_offset&#34;:2210,&#34;epoch&#34;:&#34;application&#34;,&#34;inner_type&#34;:&#34;application_data&#34;,&#34;length&#34;:34,&#34;start_offset&#34;:2171,&#34;type&#34;:&#34;application_data&#34;,&#34;version&#34;:771}</code> |
| <code>tls.s2c.records[12]</code> | 协议字段 | — | <code>{&#34;alerts&#34;:[{&#34;code&#34;:0,&#34;description&#34;:&#34;close_notify&#34;,&#34;level&#34;:1,&#34;level_name&#34;:&#34;warning&#34;}],&#34;end_offset&#34;:2234,&#34;epoch&#34;:&#34;application&#34;,&#34;inner_type&#34;:&#34;alert&#34;,&#34;length&#34;:19,&#34;start_offset&#34;:2210,&#34;type&#34;:&#34;application_data&#34;,&#34;version&#34;:771}</code> |
| <code>tls.s2c.tls13_record_layer.inner_padding.count</code> | 协议字段 | <code>9</code> | <code>11</code> |
| <code>tls.s2c.tls13_record_layer.max_encrypted_record_length</code> | 协议字段 | <code>139</code> | <code>386</code> |
| <code>tls.s2c.tls13_record_layer.outer_versions.771</code> | 协议字段 | <code>11</code> | <code>13</code> |
| <code>tls.selected_identity</code> | 协议字段 | <code>0</code> | — |

## 读块分片、握手里程碑与关闭时间线

| 字段 | 类型 | chromium133-psk.json | utls133-psk.json |
| --- | --- | --- | --- |
| <code>timing.alert_to_close[0].close_direction</code> | 时序 / 形态 | <code>c2s</code> | <code>s2c</code> |
| <code>timing.alert_to_close[0].record_index</code> | 时序 / 形态 | <code>10</code> | <code>12</code> |
| <code>timing.alert_to_close[1]</code> | 时序 / 形态 | <code>{&#34;alert_code&#34;:0,&#34;alert_direction&#34;:&#34;s2c&#34;,&#34;close_direction&#34;:&#34;s2c&#34;,&#34;close_event_index&#34;:9,&#34;close_kind&#34;:&#34;eof&#34;,&#34;delay_ns&#34;:7708,&#34;record_index&#34;:10}</code> | — |
| <code>timing.alert_to_close[2]</code> | 时序 / 形态 | <code>{&#34;alert_code&#34;:0,&#34;alert_direction&#34;:&#34;s2c&#34;,&#34;close_direction&#34;:&#34;s2c&#34;,&#34;close_event_index&#34;:10,&#34;close_kind&#34;:&#34;fin&#34;,&#34;delay_ns&#34;:15958,&#34;record_index&#34;:10}</code> | — |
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
| <code>timing.directions.s2c.handshake_records</code> | 时序 / 形态 | <code>[1,1,1,1]</code> | <code>[1,1,1,1,1,1]</code> |
| <code>timing.directions.s2c.handshakes_per_record</code> | 时序 / 形态 | <code>[1,0,1,1,1,0,0,0,0,0,0]</code> | <code>[1,0,1,1,1,1,1,0,0,0,0,0,0]</code> |
| <code>timing.directions.s2c.milestones.eof</code> | 时序 / 形态 | <code>{&#34;complete_event_index&#34;:9,&#34;complete_ns&#34;:1630667,&#34;first_event_index&#34;:9,&#34;first_seen_ns&#34;:1630667}</code> | — |
| <code>timing.directions.s2c.milestones.fin</code> | 时序 / 形态 | <code>{&#34;complete_event_index&#34;:10,&#34;complete_ns&#34;:1638917,&#34;first_event_index&#34;:10,&#34;first_seen_ns&#34;:1638917}</code> | — |
| <code>timing.directions.s2c.milestones.rst</code> | 时序 / 形态 | — | <code>{&#34;complete_event_index&#34;:9,&#34;complete_ns&#34;:3537333,&#34;first_event_index&#34;:9,&#34;first_seen_ns&#34;:3537333}</code> |
| <code>timing.directions.s2c.record_chunks</code> | 时序 / 形态 | <code>[1,1,1,1,1,1,1,1,1,1,1]</code> | <code>[1,1,1,1,1,1,1,1,1,1,1,1,1]</code> |
| <code>timing.directions.s2c.records_per_chunk</code> | 时序 / 形态 | <code>[5,2,3,1]</code> | <code>[7,2,3,1]</code> |
| <code>timing.directions.s2c.tickets[0].handshake_index</code> | 时序 / 形态 | <code>3</code> | <code>5</code> |
| <code>timing.directions.s2c.whole_records_per_chunk</code> | 时序 / 形态 | <code>[5,2,3,1]</code> | <code>[7,2,3,1]</code> |
| <code>timing.events[9].error</code> | 时序 / 形态 | — | <code>read tcp 127.0.0.1:56361-&gt;127.0.0.1:56316: read: connection reset by peer</code> |
| <code>timing.events[9].kind</code> | 时序 / 形态 | <code>eof</code> | <code>rst</code> |
| <code>timing.events[10]</code> | 时序 / 形态 | <code>{&#34;direction&#34;:&#34;s2c&#34;,&#34;kind&#34;:&#34;fin&#34;,&#34;time_ns&#34;:1638917}</code> | — |
| <code>timing.events[11]</code> | 时序 / 形态 | <code>{&#34;direction&#34;:&#34;c2s&#34;,&#34;error&#34;:&#34;read tcp 127.0.0.1:56317-\u003e127.0.0.1:56344: read: connection reset by peer&#34;,&#34;kind&#34;:&#34;rst&#34;,&#34;time_ns&#34;:1873417}</code> | — |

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
| <code>timing.traffic_shape.directions.c2s.dynamic_record_sizing.initial_lengths</code> | 时序 / 形态 | <code>[93,478,26]</code> | <code>[87,473,26]</code> |
| <code>timing.traffic_shape.directions.c2s.encrypted_record_curve.encrypted_record_lengths</code> | 时序 / 形态 | <code>[53,93,478,26]</code> | <code>[53,87,473,26]</code> |
| <code>timing.traffic_shape.directions.c2s.encrypted_record_curve.length_distribution.max</code> | 时序 / 形态 | <code>478</code> | <code>473</code> |
| <code>timing.traffic_shape.directions.c2s.encrypted_record_curve.length_distribution.mean</code> | 时序 / 形态 | <code>162.5</code> | <code>159.75</code> |
| <code>timing.traffic_shape.directions.c2s.encrypted_record_curve.length_distribution.p50</code> | 时序 / 形态 | <code>73</code> | <code>70</code> |
| <code>timing.traffic_shape.directions.c2s.encrypted_record_curve.length_distribution.p90</code> | 时序 / 形态 | <code>362.5</code> | <code>357.20000000000005</code> |
| <code>timing.traffic_shape.directions.s2c.chunk_lengths.max</code> | 时序 / 形态 | <code>1466</code> | <code>1956</code> |
| <code>timing.traffic_shape.directions.s2c.chunk_lengths.mean</code> | 时序 / 形态 | <code>436</code> | <code>558.5</code> |
| <code>timing.traffic_shape.directions.s2c.chunk_lengths.p90</code> | 时序 / 形态 | <code>1082</code> | <code>1425.0000000000002</code> |
| <code>timing.traffic_shape.directions.s2c.encrypted_record_curve.encrypted_record_lengths</code> | 时序 / 形态 | <code>[32,53,139,32,26,40,97,34,19]</code> | <code>[36,386,96,53,139,32,26,40,97,34,19]</code> |
| <code>timing.traffic_shape.directions.s2c.encrypted_record_curve.first_n</code> | 时序 / 形态 | <code>9</code> | <code>11</code> |
| <code>timing.traffic_shape.directions.s2c.encrypted_record_curve.initial_decreases</code> | 时序 / 形态 | <code>4</code> | <code>6</code> |
| <code>timing.traffic_shape.directions.s2c.encrypted_record_curve.length_distribution.count</code> | 时序 / 形态 | <code>9</code> | <code>11</code> |
| <code>timing.traffic_shape.directions.s2c.encrypted_record_curve.length_distribution.max</code> | 时序 / 形态 | <code>139</code> | <code>386</code> |
| <code>timing.traffic_shape.directions.s2c.encrypted_record_curve.length_distribution.mean</code> | 时序 / 形态 | <code>52.44444444444444</code> | <code>87.0909090909091</code> |
| <code>timing.traffic_shape.directions.s2c.encrypted_record_curve.length_distribution.p50</code> | 时序 / 形态 | <code>34</code> | <code>40</code> |
| <code>timing.traffic_shape.directions.s2c.encrypted_record_curve.length_distribution.p90</code> | 时序 / 形态 | <code>105.4</code> | <code>139</code> |
| <code>timing.traffic_shape.directions.s2c.record_iat_ns.count</code> | 时序 / 形态 | <code>10</code> | <code>12</code> |
| <code>timing.traffic_shape.initial_burst.bytes</code> | 时序 / 形态 | <code>1935</code> | <code>1751</code> |
| <code>timing.traffic_shape.record_iat_ns.count</code> | 时序 / 形态 | <code>16</code> | <code>18</code> |

## HTTP/2 帧、SETTINGS 与 HPACK

| 字段 | 类型 | chromium133-psk.json | utls133-psk.json |
| --- | --- | --- | --- |
| <code>h2.c2s.frames[0].end_offset</code> | 协议字段 | <code>63</code> | <code>57</code> |
| <code>h2.c2s.frames[0].grease_settings[0]</code> | 协议字段 | <code>{&#34;id&#34;:0,&#34;name&#34;:&#34;&#34;,&#34;slot&#34;:4,&#34;value&#34;:0}</code> | — |
| <code>h2.c2s.frames[0].has_grease_setting</code> | 协议字段 | <code>true</code> | — |
| <code>h2.c2s.frames[0].length</code> | 协议字段 | <code>30</code> | <code>24</code> |
| <code>h2.c2s.frames[0].settings[0].id</code> | 协议字段 | <code>1</code> | <code>2</code> |
| <code>h2.c2s.frames[0].settings[0].name</code> | 协议字段 | <code>HEADER_TABLE_SIZE</code> | <code>ENABLE_PUSH</code> |
| <code>h2.c2s.frames[0].settings[0].value</code> | 协议字段 | <code>65536</code> | <code>0</code> |
| <code>h2.c2s.frames[0].settings[1].id</code> | 协议字段 | <code>2</code> | <code>4</code> |
| <code>h2.c2s.frames[0].settings[1].name</code> | 协议字段 | <code>ENABLE_PUSH</code> | <code>INITIAL_WINDOW_SIZE</code> |
| <code>h2.c2s.frames[0].settings[1].value</code> | 协议字段 | <code>0</code> | <code>4194304</code> |
| <code>h2.c2s.frames[0].settings[2].id</code> | 协议字段 | <code>4</code> | <code>5</code> |
| <code>h2.c2s.frames[0].settings[2].name</code> | 协议字段 | <code>INITIAL_WINDOW_SIZE</code> | <code>MAX_FRAME_SIZE</code> |
| <code>h2.c2s.frames[0].settings[2].value</code> | 协议字段 | <code>6291456</code> | <code>1048576</code> |
| <code>h2.c2s.frames[0].settings[3].value</code> | 协议字段 | <code>262144</code> | <code>10485760</code> |
| <code>h2.c2s.frames[1].end_offset</code> | 协议字段 | <code>76</code> | <code>70</code> |
| <code>h2.c2s.frames[1].start_offset</code> | 协议字段 | <code>63</code> | <code>57</code> |
| <code>h2.c2s.frames[1].window_increment</code> | 协议字段 | <code>15663105</code> | <code>1073741824</code> |
| <code>h2.c2s.frames[2].end_offset</code> | 协议字段 | <code>537</code> | <code>526</code> |
| <code>h2.c2s.frames[2].flags</code> | 协议字段 | <code>37</code> | <code>5</code> |
| <code>h2.c2s.frames[2].header_encodings[0].index</code> | 协议字段 | <code>2</code> | <code>1</code> |
| <code>h2.c2s.frames[2].header_encodings[0].representation</code> | 协议字段 | <code>indexed</code> | <code>incremental_indexing</code> |
| <code>h2.c2s.frames[2].header_encodings[0].value_huffman</code> | 协议字段 | — | <code>true</code> |
| <code>h2.c2s.frames[2].header_encodings[1].index</code> | 协议字段 | <code>1</code> | <code>2</code> |
| <code>h2.c2s.frames[2].header_encodings[1].representation</code> | 协议字段 | <code>incremental_indexing</code> | <code>indexed</code> |
| <code>h2.c2s.frames[2].header_encodings[1].value_huffman</code> | 协议字段 | <code>true</code> | — |
| <code>h2.c2s.frames[2].header_encodings[2].index</code> | 协议字段 | <code>7</code> | <code>5</code> |
| <code>h2.c2s.frames[2].header_encodings[2].representation</code> | 协议字段 | <code>indexed</code> | <code>incremental_indexing</code> |
| <code>h2.c2s.frames[2].header_encodings[2].value_huffman</code> | 协议字段 | — | <code>true</code> |
| <code>h2.c2s.frames[2].header_encodings[3].index</code> | 协议字段 | <code>4</code> | <code>7</code> |
| <code>h2.c2s.frames[2].header_encodings[3].representation</code> | 协议字段 | <code>without_indexing</code> | <code>indexed</code> |
| <code>h2.c2s.frames[2].header_encodings[3].value_huffman</code> | 协议字段 | <code>true</code> | — |
| <code>h2.c2s.frames[2].header_encodings[4].index</code> | 协议字段 | — | <code>16</code> |
| <code>h2.c2s.frames[2].header_encodings[4].name_huffman</code> | 协议字段 | <code>true</code> | — |
| <code>h2.c2s.frames[2].header_encodings[6].index</code> | 协议字段 | — | <code>58</code> |
| <code>h2.c2s.frames[2].header_encodings[6].name_huffman</code> | 协议字段 | <code>true</code> | — |
| <code>h2.c2s.frames[2].header_encodings[6].value_huffman</code> | 协议字段 | — | <code>true</code> |
| <code>h2.c2s.frames[2].header_encodings[7].index</code> | 协议字段 | <code>17</code> | — |
| <code>h2.c2s.frames[2].header_encodings[7].name_huffman</code> | 协议字段 | — | <code>true</code> |
| <code>h2.c2s.frames[2].header_encodings[8].value_huffman</code> | 协议字段 | — | <code>true</code> |
| <code>h2.c2s.frames[2].header_encodings[9].index</code> | 协议字段 | <code>58</code> | — |
| <code>h2.c2s.frames[2].header_encodings[9].name_huffman</code> | 协议字段 | — | <code>true</code> |
| <code>h2.c2s.frames[2].header_encodings[10].index</code> | 协议字段 | <code>19</code> | — |
| <code>h2.c2s.frames[2].header_encodings[10].name_huffman</code> | 协议字段 | — | <code>true</code> |
| <code>h2.c2s.frames[2].header_encodings[11].value_huffman</code> | 协议字段 | <code>true</code> | — |
| <code>h2.c2s.frames[2].header_encodings[12].index</code> | 协议字段 | — | <code>17</code> |
| <code>h2.c2s.frames[2].header_encodings[12].name_huffman</code> | 协议字段 | <code>true</code> | — |
| <code>h2.c2s.frames[2].header_encodings[14].index</code> | 协议字段 | — | <code>19</code> |
| <code>h2.c2s.frames[2].header_encodings[14].name_huffman</code> | 协议字段 | <code>true</code> | — |
| <code>h2.c2s.frames[2].header_encodings[15].index</code> | 协议字段 | <code>16</code> | — |
| <code>h2.c2s.frames[2].header_encodings[15].name_huffman</code> | 协议字段 | — | <code>true</code> |
| <code>h2.c2s.frames[2].header_encodings[15].value_huffman</code> | 协议字段 | <code>true</code> | — |
| <code>h2.c2s.frames[2].headers[0].name</code> | 协议字段 | <code>:method</code> | <code>:authority</code> |
| <code>h2.c2s.frames[2].headers[0].value</code> | 协议字段 | <code>GET</code> | <code>localhost:56317</code> |
| <code>h2.c2s.frames[2].headers[1].name</code> | 协议字段 | <code>:authority</code> | <code>:method</code> |
| <code>h2.c2s.frames[2].headers[1].value</code> | 协议字段 | <code>localhost:56317</code> | <code>GET</code> |
| <code>h2.c2s.frames[2].headers[2].name</code> | 协议字段 | <code>:scheme</code> | <code>:path</code> |
| <code>h2.c2s.frames[2].headers[2].value</code> | 协议字段 | <code>https</code> | <code>/baseline</code> |
| <code>h2.c2s.frames[2].headers[3].name</code> | 协议字段 | <code>:path</code> | <code>:scheme</code> |
| <code>h2.c2s.frames[2].headers[3].value</code> | 协议字段 | <code>/baseline</code> | <code>https</code> |
| <code>h2.c2s.frames[2].headers[4].name</code> | 协议字段 | <code>sec-ch-ua</code> | <code>accept-encoding</code> |
| <code>h2.c2s.frames[2].headers[4].value</code> | 协议字段 | <code>&#34;Chromium&#34;;v=&#34;133&#34;, &#34;Not(A:Brand&#34;;v=&#34;99&#34;</code> | <code>gzip, deflate, br, zstd</code> |
| <code>h2.c2s.frames[2].headers[5].name</code> | 协议字段 | <code>sec-ch-ua-mobile</code> | <code>sec-ch-ua-platform</code> |
| <code>h2.c2s.frames[2].headers[5].value</code> | 协议字段 | <code>?0</code> | <code>&#34;macOS&#34;</code> |
| <code>h2.c2s.frames[2].headers[6].name</code> | 协议字段 | <code>sec-ch-ua-platform</code> | <code>user-agent</code> |
| <code>h2.c2s.frames[2].headers[6].value</code> | 协议字段 | <code>&#34;macOS&#34;</code> | <code>Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) HeadlessChrome/133.0.0.0 Safari/537.36</code> |
| <code>h2.c2s.frames[2].headers[7].name</code> | 协议字段 | <code>accept-language</code> | <code>sec-fetch-site</code> |
| <code>h2.c2s.frames[2].headers[7].value</code> | 协议字段 | <code>zh-CN,zh;q=0.9</code> | <code>none</code> |
| <code>h2.c2s.frames[2].headers[8].name</code> | 协议字段 | <code>upgrade-insecure-requests</code> | <code>sec-fetch-mode</code> |
| <code>h2.c2s.frames[2].headers[8].value</code> | 协议字段 | <code>1</code> | <code>navigate</code> |
| <code>h2.c2s.frames[2].headers[9].name</code> | 协议字段 | <code>user-agent</code> | <code>priority</code> |
| <code>h2.c2s.frames[2].headers[9].value</code> | 协议字段 | <code>Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) HeadlessChrome/133.0.0.0 Safari/537.36</code> | <code>u=0, i</code> |
| <code>h2.c2s.frames[2].headers[10].name</code> | 协议字段 | <code>accept</code> | <code>sec-ch-ua</code> |
| <code>h2.c2s.frames[2].headers[10].value</code> | 协议字段 | <code>text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.7</code> | <code>&#34;Chromium&#34;;v=&#34;133&#34;, &#34;Not(A:Brand&#34;;v=&#34;99&#34;</code> |
| <code>h2.c2s.frames[2].headers[11].name</code> | 协议字段 | <code>sec-fetch-site</code> | <code>sec-ch-ua-mobile</code> |
| <code>h2.c2s.frames[2].headers[11].value</code> | 协议字段 | <code>none</code> | <code>?0</code> |
| <code>h2.c2s.frames[2].headers[12].name</code> | 协议字段 | <code>sec-fetch-mode</code> | <code>accept-language</code> |
| <code>h2.c2s.frames[2].headers[12].value</code> | 协议字段 | <code>navigate</code> | <code>zh-CN,zh;q=0.9</code> |
| <code>h2.c2s.frames[2].headers[13].name</code> | 协议字段 | <code>sec-fetch-user</code> | <code>upgrade-insecure-requests</code> |
| <code>h2.c2s.frames[2].headers[13].value</code> | 协议字段 | <code>?1</code> | <code>1</code> |
| <code>h2.c2s.frames[2].headers[14].name</code> | 协议字段 | <code>sec-fetch-dest</code> | <code>accept</code> |
| <code>h2.c2s.frames[2].headers[14].value</code> | 协议字段 | <code>document</code> | <code>text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.7</code> |
| <code>h2.c2s.frames[2].headers[15].name</code> | 协议字段 | <code>accept-encoding</code> | <code>sec-fetch-user</code> |
| <code>h2.c2s.frames[2].headers[15].value</code> | 协议字段 | <code>gzip, deflate, br, zstd</code> | <code>?1</code> |
| <code>h2.c2s.frames[2].headers[16].name</code> | 协议字段 | <code>priority</code> | <code>sec-fetch-dest</code> |
| <code>h2.c2s.frames[2].headers[16].value</code> | 协议字段 | <code>u=0, i</code> | <code>document</code> |
| <code>h2.c2s.frames[2].length</code> | 协议字段 | <code>452</code> | <code>447</code> |
| <code>h2.c2s.frames[2].priority</code> | 协议字段 | <code>{&#34;depends_on&#34;:0,&#34;exclusive&#34;:true,&#34;weight&#34;:256}</code> | — |
| <code>h2.c2s.frames[2].regular_header_order</code> | 协议字段 | <code>[&#34;sec-ch-ua&#34;,&#34;sec-ch-ua-mobile&#34;,&#34;sec-ch-ua-platform&#34;,&#34;accept-language&#34;,&#34;upgrade-insecure-requests&#34;,&#34;user-agent&#34;,&#34;accept&#34;,&#34;sec-fetch-site&#34;,&#34;sec-fetch-mode&#34;,&#34;sec-fetch-user&#34;,&#34;sec-fetch-dest&#34;,&#34;accept-encoding&#34;,&#34;priority&#34;]</code> | <code>[&#34;accept-encoding&#34;,&#34;sec-ch-ua-platform&#34;,&#34;user-agent&#34;,&#34;sec-fetch-site&#34;,&#34;sec-fetch-mode&#34;,&#34;priority&#34;,&#34;sec-ch-ua&#34;,&#34;sec-ch-ua-mobile&#34;,&#34;accept-language&#34;,&#34;upgrade-insecure-requests&#34;,&#34;accept&#34;,&#34;sec-fetch-user&#34;,&#34;sec-fetch-dest&#34;]</code> |
| <code>h2.c2s.frames[2].start_offset</code> | 协议字段 | <code>76</code> | <code>70</code> |
| <code>h2.c2s.frames[3].end_offset</code> | 协议字段 | <code>546</code> | <code>535</code> |
| <code>h2.c2s.frames[3].start_offset</code> | 协议字段 | <code>537</code> | <code>526</code> |
| <code>h2.c2s.priority_updates[0]</code> | 协议字段 | <code>{&#34;direction&#34;:&#34;c2s&#34;,&#34;frame_index&#34;:2,&#34;priority&#34;:{&#34;depends_on&#34;:0,&#34;exclusive&#34;:true,&#34;weight&#34;:256},&#34;stream_id&#34;:1}</code> | — |
| <code>h2.priority_updates[0]</code> | 协议字段 | <code>{&#34;direction&#34;:&#34;c2s&#34;,&#34;frame_index&#34;:2,&#34;priority&#34;:{&#34;depends_on&#34;:0,&#34;exclusive&#34;:true,&#34;weight&#34;:256},&#34;stream_id&#34;:1}</code> | — |

## HTTP/2 帧时序与 ACK 延迟

参与比较的字段在设定条件下一致。

## QUIC 与 HTTP/3

缺少可比较的数据。

## 探针响应

缺少可比较的数据。
