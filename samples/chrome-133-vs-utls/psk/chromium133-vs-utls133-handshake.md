# TLS / HTTP/2 / QUIC / HTTP/3 差分

对比模式为 <code>handshake</code>。

共 83 处差异。协议字段 82，时序与流量形态 1，可见性 0。计数按 c2s / s2c 显示。

时间测量容差为 5 ms。字节数和计数按实际值比较。

| 覆盖 | chromium133-psk.json | utls133-psk.json |
| --- | --- | --- |
| TLS Records | — | — |
| TCP 读块 | — | — |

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

## TLS 握手与会话恢复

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
| <code>tls.c2s.handshakes[1].end_offset</code> | 协议字段 | <code>1982</code> | <code>1798</code> |
| <code>tls.c2s.handshakes[1].start_offset</code> | 协议字段 | <code>1946</code> | <code>1762</code> |
| <code>tls.resumed</code> | 协议字段 | <code>true</code> | — |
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
| <code>tls.selected_identity</code> | 协议字段 | <code>0</code> | — |

## 握手里程碑

| 字段 | 类型 | chromium133-psk.json | utls133-psk.json |
| --- | --- | --- | --- |
| <code>timing.directions.s2c.tickets[0].handshake_index</code> | 时序 / 形态 | <code>3</code> | <code>5</code> |

## QUIC Initial 与传输参数

缺少可比较的数据。
