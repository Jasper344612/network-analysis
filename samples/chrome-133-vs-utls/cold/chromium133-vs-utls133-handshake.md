# TLS / HTTP/2 / QUIC / HTTP/3 差分

对比模式为 <code>handshake</code>。

共 67 处差异。协议字段 55，时序与流量形态 12，可见性 0。计数按 c2s / s2c 显示。

时间测量容差为 5 ms。字节数和计数按实际值比较。

| 覆盖 | cold-chromium133/conn-001.profile.json | cold-utls133/conn-001.profile.json |
| --- | --- | --- |
| TLS Records | — | — |
| TCP 读块 | — | — |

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

## TLS 握手与会话恢复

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
| <code>tls.c2s.handshakes[1].end_offset</code> | 协议字段 | <code>1830</code> | <code>1862</code> |
| <code>tls.c2s.handshakes[1].start_offset</code> | 协议字段 | <code>1794</code> | <code>1826</code> |
| <code>tls.s2c.handshakes[3].end_offset</code> | 协议字段 | <code>1780</code> | <code>1781</code> |
| <code>tls.s2c.handshakes[3].length</code> | 协议字段 | <code>75</code> | <code>76</code> |
| <code>tls.s2c.handshakes[4].end_offset</code> | 协议字段 | <code>1838</code> | <code>1839</code> |
| <code>tls.s2c.handshakes[4].start_offset</code> | 协议字段 | <code>1802</code> | <code>1803</code> |
| <code>tls.s2c.handshakes[5].end_offset</code> | 协议字段 | <code>1982</code> | <code>1983</code> |
| <code>tls.s2c.handshakes[5].start_offset</code> | 协议字段 | <code>1860</code> | <code>1861</code> |

## 握手里程碑

| 字段 | 类型 | cold-chromium133/conn-001.profile.json | cold-utls133/conn-001.profile.json |
| --- | --- | --- | --- |
| <code>timing.directions.c2s.milestones.client_finished.complete_ns</code> | 时序 / 形态 | <code>17155917</code> | <code>3263583</code> |
| <code>timing.directions.c2s.milestones.client_finished.first_seen_ns</code> | 时序 / 形态 | <code>17155917</code> | <code>3263583</code> |
| <code>timing.directions.c2s.milestones.encrypted_flight.complete_ns</code> | 时序 / 形态 | <code>17155917</code> | <code>3263583</code> |
| <code>timing.directions.c2s.milestones.encrypted_flight.first_seen_ns</code> | 时序 / 形态 | <code>17155917</code> | <code>3263583</code> |
| <code>timing.directions.s2c.milestones.encrypted_flight.complete_ns</code> | 时序 / 形态 | <code>13449500</code> | <code>2518708</code> |
| <code>timing.directions.s2c.milestones.encrypted_flight.first_seen_ns</code> | 时序 / 形态 | <code>13449500</code> | <code>2518708</code> |
| <code>timing.directions.s2c.milestones.server_finished.complete_ns</code> | 时序 / 形态 | <code>13449500</code> | <code>2518708</code> |
| <code>timing.directions.s2c.milestones.server_finished.first_seen_ns</code> | 时序 / 形态 | <code>13449500</code> | <code>2518708</code> |
| <code>timing.directions.s2c.milestones.server_hello.complete_ns</code> | 时序 / 形态 | <code>13449500</code> | <code>2518708</code> |
| <code>timing.directions.s2c.milestones.server_hello.first_seen_ns</code> | 时序 / 形态 | <code>13449500</code> | <code>2518708</code> |
| <code>timing.directions.s2c.tickets[0].time.complete_ns</code> | 时序 / 形态 | <code>13449500</code> | <code>2518708</code> |
| <code>timing.directions.s2c.tickets[0].time.first_seen_ns</code> | 时序 / 形态 | <code>13449500</code> | <code>2518708</code> |

## QUIC Initial 与传输参数

缺少可比较的数据。
