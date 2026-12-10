# TLS / HTTP/2 / QUIC / HTTP/3 差分

对比模式为 <code>full</code>。

共 379 处差异。协议字段 206，时序与流量形态 173，可见性 0。计数按 c2s / s2c 显示。

时间测量容差为 5 ms。字节数和计数按实际值比较。

| 覆盖 | cold-chromium133/conn-001.profile.json | cold-utls133/conn-001.profile.json |
| --- | --- | --- |
| TLS Records | 6 / 11 | 7 / 11 |
| TLS 解密状态 | <code>full</code> | <code>full</code> |
| TCP 读块 | 4 / 5 | 6 / 4 |
| HTTP/2 Frames | 4 / 5 | 4 / 5 |
| 已映射时间的 HTTP/2 帧 | 4 / 5 | 4 / 5 |
| HTTP/2 ACK 配对 | 2 | 2 |
| 探针 | 0 | 0 |

## TLS、HTTP/2 与 QUIC 指纹

| 指纹 | cold-chromium133/conn-001.profile.json | cold-utls133/conn-001.profile.json |
| --- | --- | --- |
| JA3 字符串 | <code>771,4865-4866-4867-49195-49199-49196-49200-52393-52392-49171-49172-156-157-47-53,45-35-23-11-16-10-18-5-65281-43-51-27-17613-65037-0-13,4588-29-23-24,0</code> | <code>771,4865-4866-4867-49195-49199-49196-49200-52393-52392-49171-49172-156-157-47-53,11-16-27-45-18-35-65037-65281-13-17613-51-5-43-10-23-0,4588-29-23-24,0</code> |
| JA3 MD5 | <code>733ab3e487cde485502abee0dbc98218</code> | <code>be76bb70a955d0ef3456aa8b0f393bc7</code> |
| JA4 | <code>t13d1516h2_8daaf6152771_d8a2da3f94cd</code> | <code>t13d1516h2_8daaf6152771_d8a2da3f94cd</code> |
| JA4S | <code>t130200_1301_a56c5b993250</code> | <code>t130200_1301_a56c5b993250</code> |
| QUIC JA4 | — | — |
| Akamai HTTP/2 | <code>1:65536;2:0;4:6291456;6:262144&#124;15663105&#124;0&#124;m,a,s,p</code> | <code>2:0;4:4194304;5:1048576;6:10485760&#124;1073741824&#124;0&#124;a,m,p,s</code> |

| 字段 | 类型 | cold-chromium133/conn-001.profile.json | cold-utls133/conn-001.profile.json |
| --- | --- | --- | --- |
| <code>h2.akamai_fingerprint</code> | 协议字段 | <code>1:65536;2:0;4:6291456;6:262144&#124;15663105&#124;0&#124;m,a,s,p</code> | <code>2:0;4:4194304;5:1048576;6:10485760&#124;1073741824&#124;0&#124;a,m,p,s</code> |
| <code>tls.ja3.md5</code> | 协议字段 | <code>733ab3e487cde485502abee0dbc98218</code> | <code>be76bb70a955d0ef3456aa8b0f393bc7</code> |
| <code>tls.ja3.string</code> | 协议字段 | <code>771,4865-4866-4867-49195-49199-49196-49200-52393-52392-49171-49172-156-157-47-53,45-35-23-11-16-10-18-5-65281-43-51-27-17613-65037-0-13,4588-29-23-24,0</code> | <code>771,4865-4866-4867-49195-49199-49196-49200-52393-52392-49171-49172-156-157-47-53,11-16-27-45-18-35-65037-65281-13-17613-51-5-43-10-23-0,4588-29-23-24,0</code> |

## TLS 握手、Record 与解密可见性

| 字段 | 类型 | cold-chromium133/conn-001.profile.json | cold-utls133/conn-001.profile.json |
| --- | --- | --- | --- |
| <code>tls.c2s.application_spans[0].end_offset</code> | 协议字段 | <code>76</code> | <code>70</code> |
| <code>tls.c2s.application_spans[1].end_offset</code> | 协议字段 | <code>551</code> | <code>79</code> |
| <code>tls.c2s.application_spans[1].start_offset</code> | 协议字段 | <code>76</code> | <code>70</code> |
| <code>tls.c2s.application_spans[2].end_offset</code> | 协议字段 | <code>560</code> | <code>549</code> |
| <code>tls.c2s.application_spans[2].start_offset</code> | 协议字段 | <code>551</code> | <code>79</code> |
| <code>tls.c2s.encrypted_record_lengths</code> | 协议字段 | <code>[53,93,492,26]</code> | <code>[53,87,26,487,19]</code> |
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
| <code>tls.c2s.records[6]</code> | 协议字段 | — | <code>{&#34;alerts&#34;:[{&#34;code&#34;:0,&#34;description&#34;:&#34;close_notify&#34;,&#34;level&#34;:1,&#34;level_name&#34;:&#34;warning&#34;}],&#34;end_offset&#34;:2518,&#34;epoch&#34;:&#34;application&#34;,&#34;inner_type&#34;:&#34;alert&#34;,&#34;length&#34;:19,&#34;start_offset&#34;:2494,&#34;type&#34;:&#34;application_data&#34;,&#34;version&#34;:771}</code> |
| <code>tls.c2s.tls13_record_layer.inner_padding.count</code> | 协议字段 | <code>4</code> | <code>5</code> |
| <code>tls.c2s.tls13_record_layer.max_encrypted_record_length</code> | 协议字段 | <code>492</code> | <code>487</code> |
| <code>tls.c2s.tls13_record_layer.outer_versions.771</code> | 协议字段 | <code>5</code> | <code>6</code> |
| <code>tls.s2c.encrypted_record_lengths</code> | 协议字段 | <code>[36,429,96,53,139,26,26,160,19]</code> | <code>[36,429,97,53,139,26,26,160,19]</code> |
| <code>tls.s2c.handshakes[3].end_offset</code> | 协议字段 | <code>1780</code> | <code>1781</code> |
| <code>tls.s2c.handshakes[3].length</code> | 协议字段 | <code>75</code> | <code>76</code> |
| <code>tls.s2c.handshakes[4].end_offset</code> | 协议字段 | <code>1838</code> | <code>1839</code> |
| <code>tls.s2c.handshakes[4].start_offset</code> | 协议字段 | <code>1802</code> | <code>1803</code> |
| <code>tls.s2c.handshakes[5].end_offset</code> | 协议字段 | <code>1982</code> | <code>1983</code> |
| <code>tls.s2c.handshakes[5].start_offset</code> | 协议字段 | <code>1860</code> | <code>1861</code> |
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
| <code>timing.alert_to_close[0].alert_direction</code> | 时序 / 形态 | <code>s2c</code> | <code>c2s</code> |
| <code>timing.alert_to_close[0].close_direction</code> | 时序 / 形态 | <code>s2c</code> | <code>c2s</code> |
| <code>timing.alert_to_close[0].record_index</code> | 时序 / 形态 | <code>10</code> | <code>6</code> |
| <code>timing.alert_to_close[1].alert_direction</code> | 时序 / 形态 | <code>s2c</code> | <code>c2s</code> |
| <code>timing.alert_to_close[1].close_direction</code> | 时序 / 形态 | <code>s2c</code> | <code>c2s</code> |
| <code>timing.alert_to_close[1].record_index</code> | 时序 / 形态 | <code>10</code> | <code>6</code> |
| <code>timing.alert_to_close[2]</code> | 时序 / 形态 | — | <code>{&#34;alert_code&#34;:0,&#34;alert_direction&#34;:&#34;c2s&#34;,&#34;close_direction&#34;:&#34;s2c&#34;,&#34;close_event_index&#34;:12,&#34;close_kind&#34;:&#34;eof&#34;,&#34;delay_ns&#34;:97916,&#34;record_index&#34;:6}</code> |
| <code>timing.alert_to_close[3]</code> | 时序 / 形态 | — | <code>{&#34;alert_code&#34;:0,&#34;alert_direction&#34;:&#34;c2s&#34;,&#34;close_direction&#34;:&#34;s2c&#34;,&#34;close_event_index&#34;:13,&#34;close_kind&#34;:&#34;fin&#34;,&#34;delay_ns&#34;:102416,&#34;record_index&#34;:6}</code> |
| <code>timing.alert_to_close[4]</code> | 时序 / 形态 | — | <code>{&#34;alert_code&#34;:0,&#34;alert_direction&#34;:&#34;s2c&#34;,&#34;close_direction&#34;:&#34;s2c&#34;,&#34;close_event_index&#34;:12,&#34;close_kind&#34;:&#34;eof&#34;,&#34;delay_ns&#34;:4583,&#34;record_index&#34;:10}</code> |
| <code>timing.alert_to_close[5]</code> | 时序 / 形态 | — | <code>{&#34;alert_code&#34;:0,&#34;alert_direction&#34;:&#34;s2c&#34;,&#34;close_direction&#34;:&#34;s2c&#34;,&#34;close_event_index&#34;:13,&#34;close_kind&#34;:&#34;fin&#34;,&#34;delay_ns&#34;:9083,&#34;record_index&#34;:10}</code> |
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
| <code>timing.directions.c2s.handshakes_per_record</code> | 时序 / 形态 | <code>[1,0,1,0,0,0]</code> | <code>[1,0,1,0,0,0,0]</code> |
| <code>timing.directions.c2s.milestones.client_finished.complete_ns</code> | 时序 / 形态 | <code>17155917</code> | <code>3263583</code> |
| <code>timing.directions.c2s.milestones.client_finished.first_seen_ns</code> | 时序 / 形态 | <code>17155917</code> | <code>3263583</code> |
| <code>timing.directions.c2s.milestones.close_notify</code> | 时序 / 形态 | — | <code>{&#34;complete_event_index&#34;:8,&#34;complete_ns&#34;:4315667,&#34;first_event_index&#34;:8,&#34;first_seen_ns&#34;:4315667}</code> |
| <code>timing.directions.c2s.milestones.encrypted_flight.complete_ns</code> | 时序 / 形态 | <code>17155917</code> | <code>3263583</code> |
| <code>timing.directions.c2s.milestones.encrypted_flight.first_seen_ns</code> | 时序 / 形态 | <code>17155917</code> | <code>3263583</code> |
| <code>timing.directions.c2s.milestones.eof.complete_ns</code> | 时序 / 形态 | <code>21306292</code> | <code>4324375</code> |
| <code>timing.directions.c2s.milestones.eof.first_seen_ns</code> | 时序 / 形态 | <code>21306292</code> | <code>4324375</code> |
| <code>timing.directions.c2s.milestones.fin.complete_ns</code> | 时序 / 形态 | <code>21325792</code> | <code>4331042</code> |
| <code>timing.directions.c2s.milestones.fin.first_seen_ns</code> | 时序 / 形态 | <code>21325792</code> | <code>4331042</code> |
| <code>timing.directions.c2s.milestones.first_app_data.complete_ns</code> | 时序 / 形态 | <code>17551542</code> | <code>3869375</code> |
| <code>timing.directions.c2s.milestones.first_app_data.first_seen_ns</code> | 时序 / 形态 | <code>17551542</code> | <code>3869375</code> |
| <code>timing.directions.c2s.milestones.first_h2_preface.complete_ns</code> | 时序 / 形态 | <code>17551542</code> | <code>3869375</code> |
| <code>timing.directions.c2s.milestones.first_h2_preface.first_seen_ns</code> | 时序 / 形态 | <code>17551542</code> | <code>3869375</code> |
| <code>timing.directions.c2s.milestones.first_h2_settings.complete_ns</code> | 时序 / 形态 | <code>17551542</code> | <code>3869375</code> |
| <code>timing.directions.c2s.milestones.first_h2_settings.first_seen_ns</code> | 时序 / 形态 | <code>17551542</code> | <code>3869375</code> |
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
| <code>timing.directions.s2c.milestones.close_notify.complete_ns</code> | 时序 / 形态 | <code>21446750</code> | <code>4409000</code> |
| <code>timing.directions.s2c.milestones.close_notify.first_seen_ns</code> | 时序 / 形态 | <code>21446750</code> | <code>4409000</code> |
| <code>timing.directions.s2c.milestones.encrypted_flight.complete_ns</code> | 时序 / 形态 | <code>13449500</code> | <code>2518708</code> |
| <code>timing.directions.s2c.milestones.encrypted_flight.first_seen_ns</code> | 时序 / 形态 | <code>13449500</code> | <code>2518708</code> |
| <code>timing.directions.s2c.milestones.eof.complete_ns</code> | 时序 / 形态 | <code>21454333</code> | <code>4413583</code> |
| <code>timing.directions.s2c.milestones.eof.first_seen_ns</code> | 时序 / 形态 | <code>21454333</code> | <code>4413583</code> |
| <code>timing.directions.s2c.milestones.fin.complete_ns</code> | 时序 / 形态 | <code>21456417</code> | <code>4418083</code> |
| <code>timing.directions.s2c.milestones.fin.first_seen_ns</code> | 时序 / 形态 | <code>21456417</code> | <code>4418083</code> |
| <code>timing.directions.s2c.milestones.first_app_data.complete_ns</code> | 时序 / 形态 | <code>17786792</code> | <code>3937375</code> |
| <code>timing.directions.s2c.milestones.first_app_data.first_seen_ns</code> | 时序 / 形态 | <code>17786792</code> | <code>3937375</code> |
| <code>timing.directions.s2c.milestones.first_h2_settings.complete_ns</code> | 时序 / 形态 | <code>17786792</code> | <code>3937375</code> |
| <code>timing.directions.s2c.milestones.first_h2_settings.first_seen_ns</code> | 时序 / 形态 | <code>17786792</code> | <code>3937375</code> |
| <code>timing.directions.s2c.milestones.server_finished.complete_ns</code> | 时序 / 形态 | <code>13449500</code> | <code>2518708</code> |
| <code>timing.directions.s2c.milestones.server_finished.first_seen_ns</code> | 时序 / 形态 | <code>13449500</code> | <code>2518708</code> |
| <code>timing.directions.s2c.milestones.server_hello.complete_ns</code> | 时序 / 形态 | <code>13449500</code> | <code>2518708</code> |
| <code>timing.directions.s2c.milestones.server_hello.first_seen_ns</code> | 时序 / 形态 | <code>13449500</code> | <code>2518708</code> |
| <code>timing.directions.s2c.records_per_chunk</code> | 时序 / 形态 | <code>[7,1,1,1,1]</code> | <code>[7,2,1,1]</code> |
| <code>timing.directions.s2c.tickets[0].time.complete_ns</code> | 时序 / 形态 | <code>13449500</code> | <code>2518708</code> |
| <code>timing.directions.s2c.tickets[0].time.first_seen_ns</code> | 时序 / 形态 | <code>13449500</code> | <code>2518708</code> |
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
| <code>timing.traffic_shape.directions.c2s.dynamic_record_sizing.initial_increases</code> | 时序 / 形态 | <code>1</code> | <code>0</code> |
| <code>timing.traffic_shape.directions.c2s.dynamic_record_sizing.initial_lengths</code> | 时序 / 形态 | <code>[93,492,26]</code> | <code>[87,26,487]</code> |
| <code>timing.traffic_shape.directions.c2s.encrypted_record_curve.dynamic_sizing_observed</code> | 时序 / 形态 | <code>true</code> | <code>false</code> |
| <code>timing.traffic_shape.directions.c2s.encrypted_record_curve.encrypted_record_lengths</code> | 时序 / 形态 | <code>[53,93,492,26]</code> | <code>[53,87,26,487,19]</code> |
| <code>timing.traffic_shape.directions.c2s.encrypted_record_curve.first_n</code> | 时序 / 形态 | <code>4</code> | <code>5</code> |
| <code>timing.traffic_shape.directions.c2s.encrypted_record_curve.initial_decreases</code> | 时序 / 形态 | <code>1</code> | <code>2</code> |
| <code>timing.traffic_shape.directions.c2s.encrypted_record_curve.length_distribution.count</code> | 时序 / 形态 | <code>4</code> | <code>5</code> |
| <code>timing.traffic_shape.directions.c2s.encrypted_record_curve.length_distribution.max</code> | 时序 / 形态 | <code>492</code> | <code>487</code> |
| <code>timing.traffic_shape.directions.c2s.encrypted_record_curve.length_distribution.mean</code> | 时序 / 形态 | <code>166</code> | <code>134.4</code> |
| <code>timing.traffic_shape.directions.c2s.encrypted_record_curve.length_distribution.min</code> | 时序 / 形态 | <code>26</code> | <code>19</code> |
| <code>timing.traffic_shape.directions.c2s.encrypted_record_curve.length_distribution.p50</code> | 时序 / 形态 | <code>73</code> | <code>53</code> |
| <code>timing.traffic_shape.directions.c2s.encrypted_record_curve.length_distribution.p90</code> | 时序 / 形态 | <code>372.3</code> | <code>327.00000000000006</code> |
| <code>timing.traffic_shape.directions.c2s.encrypted_record_curve.longest_initial_ramp</code> | 时序 / 形态 | <code>3</code> | <code>2</code> |
| <code>timing.traffic_shape.directions.c2s.record_iat_ns.count</code> | 时序 / 形态 | <code>5</code> | <code>6</code> |
| <code>timing.traffic_shape.directions.c2s.record_iat_ns.max</code> | 时序 / 形态 | <code>15706084</code> | <code>1126041</code> |
| <code>timing.traffic_shape.directions.c2s.record_iat_ns.p90</code> | 时序 / 形态 | <code>9604383.600000001</code> | <code>865916.5</code> |
| <code>timing.traffic_shape.directions.s2c.chunk_iat_ns.count</code> | 时序 / 形态 | <code>4</code> | <code>3</code> |
| <code>timing.traffic_shape.directions.s2c.chunk_lengths.count</code> | 时序 / 形态 | <code>5</code> | <code>4</code> |
| <code>timing.traffic_shape.directions.s2c.chunk_lengths.max</code> | 时序 / 形态 | <code>1999</code> | <code>2000</code> |
| <code>timing.traffic_shape.directions.s2c.chunk_lengths.mean</code> | 时序 / 形态 | <code>450</code> | <code>562.75</code> |
| <code>timing.traffic_shape.directions.s2c.chunk_lengths.p50</code> | 时序 / 形态 | <code>31</code> | <code>113.5</code> |
| <code>timing.traffic_shape.directions.s2c.chunk_lengths.p90</code> | 时序 / 形态 | <code>1265.4</code> | <code>1449.5000000000002</code> |
| <code>timing.traffic_shape.directions.s2c.encrypted_record_curve.encrypted_record_lengths</code> | 时序 / 形态 | <code>[36,429,96,53,139,26,26,160,19]</code> | <code>[36,429,97,53,139,26,26,160,19]</code> |
| <code>timing.traffic_shape.directions.s2c.encrypted_record_curve.length_distribution.mean</code> | 时序 / 形态 | <code>109.33333333333333</code> | <code>109.44444444444444</code> |
| <code>timing.traffic_shape.initial_burst.bytes</code> | 时序 / 形态 | <code>1783</code> | <code>1815</code> |
| <code>timing.traffic_shape.record_iat_ns.count</code> | 时序 / 形态 | <code>16</code> | <code>17</code> |
| <code>timing.traffic_shape.record_iat_ns.max</code> | 时序 / 形态 | <code>11999667</code> | <code>744875</code> |

## HTTP/2 帧、SETTINGS 与 HPACK

| 字段 | 类型 | cold-chromium133/conn-001.profile.json | cold-utls133/conn-001.profile.json |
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
| <code>h2.c2s.frames[2].end_offset</code> | 协议字段 | <code>551</code> | <code>79</code> |
| <code>h2.c2s.frames[2].flags</code> | 协议字段 | <code>37</code> | <code>1</code> |
| <code>h2.c2s.frames[2].header_encodings[0]</code> | 协议字段 | <code>{&#34;representation&#34;:&#34;indexed&#34;}</code> | — |
| <code>h2.c2s.frames[2].header_encodings[1]</code> | 协议字段 | <code>{&#34;representation&#34;:&#34;incremental_indexing&#34;,&#34;value_huffman&#34;:true}</code> | — |
| <code>h2.c2s.frames[2].header_encodings[2]</code> | 协议字段 | <code>{&#34;representation&#34;:&#34;indexed&#34;}</code> | — |
| <code>h2.c2s.frames[2].header_encodings[3]</code> | 协议字段 | <code>{&#34;representation&#34;:&#34;indexed&#34;}</code> | — |
| <code>h2.c2s.frames[2].header_encodings[4]</code> | 协议字段 | <code>{&#34;name_huffman&#34;:true,&#34;representation&#34;:&#34;incremental_indexing&#34;,&#34;value_huffman&#34;:true}</code> | — |
| <code>h2.c2s.frames[2].header_encodings[5]</code> | 协议字段 | <code>{&#34;representation&#34;:&#34;incremental_indexing&#34;,&#34;value_huffman&#34;:true}</code> | — |
| <code>h2.c2s.frames[2].header_encodings[6]</code> | 协议字段 | <code>{&#34;name_huffman&#34;:true,&#34;representation&#34;:&#34;incremental_indexing&#34;,&#34;value_huffman&#34;:true}</code> | — |
| <code>h2.c2s.frames[2].header_encodings[7]</code> | 协议字段 | <code>{&#34;name_huffman&#34;:true,&#34;representation&#34;:&#34;incremental_indexing&#34;}</code> | — |
| <code>h2.c2s.frames[2].header_encodings[8]</code> | 协议字段 | <code>{&#34;name_huffman&#34;:true,&#34;representation&#34;:&#34;incremental_indexing&#34;}</code> | — |
| <code>h2.c2s.frames[2].header_encodings[9]</code> | 协议字段 | <code>{&#34;representation&#34;:&#34;incremental_indexing&#34;,&#34;value_huffman&#34;:true}</code> | — |
| <code>h2.c2s.frames[2].header_encodings[10]</code> | 协议字段 | <code>{&#34;name_huffman&#34;:true,&#34;representation&#34;:&#34;incremental_indexing&#34;}</code> | — |
| <code>h2.c2s.frames[2].header_encodings[11]</code> | 协议字段 | <code>{&#34;representation&#34;:&#34;incremental_indexing&#34;,&#34;value_huffman&#34;:true}</code> | — |
| <code>h2.c2s.frames[2].header_encodings[12]</code> | 协议字段 | <code>{&#34;representation&#34;:&#34;incremental_indexing&#34;,&#34;value_huffman&#34;:true}</code> | — |
| <code>h2.c2s.frames[2].header_encodings[13]</code> | 协议字段 | <code>{&#34;name_huffman&#34;:true,&#34;representation&#34;:&#34;incremental_indexing&#34;,&#34;value_huffman&#34;:true}</code> | — |
| <code>h2.c2s.frames[2].header_encodings[14]</code> | 协议字段 | <code>{&#34;name_huffman&#34;:true,&#34;representation&#34;:&#34;incremental_indexing&#34;,&#34;value_huffman&#34;:true}</code> | — |
| <code>h2.c2s.frames[2].header_encodings[15]</code> | 协议字段 | <code>{&#34;name_huffman&#34;:true,&#34;representation&#34;:&#34;incremental_indexing&#34;}</code> | — |
| <code>h2.c2s.frames[2].header_encodings[16]</code> | 协议字段 | <code>{&#34;name_huffman&#34;:true,&#34;representation&#34;:&#34;incremental_indexing&#34;,&#34;value_huffman&#34;:true}</code> | — |
| <code>h2.c2s.frames[2].header_encodings[17]</code> | 协议字段 | <code>{&#34;representation&#34;:&#34;incremental_indexing&#34;,&#34;value_huffman&#34;:true}</code> | — |
| <code>h2.c2s.frames[2].header_encodings[18]</code> | 协议字段 | <code>{&#34;name_huffman&#34;:true,&#34;representation&#34;:&#34;incremental_indexing&#34;,&#34;value_huffman&#34;:true}</code> | — |
| <code>h2.c2s.frames[2].headers[0]</code> | 协议字段 | <code>{&#34;name&#34;:&#34;:method&#34;,&#34;value&#34;:&#34;GET&#34;}</code> | — |
| <code>h2.c2s.frames[2].headers[1]</code> | 协议字段 | <code>{&#34;name&#34;:&#34;:authority&#34;,&#34;value&#34;:&#34;localhost:53601&#34;}</code> | — |
| <code>h2.c2s.frames[2].headers[2]</code> | 协议字段 | <code>{&#34;name&#34;:&#34;:scheme&#34;,&#34;value&#34;:&#34;https&#34;}</code> | — |
| <code>h2.c2s.frames[2].headers[3]</code> | 协议字段 | <code>{&#34;name&#34;:&#34;:path&#34;,&#34;value&#34;:&#34;/&#34;}</code> | — |
| <code>h2.c2s.frames[2].headers[4]</code> | 协议字段 | <code>{&#34;name&#34;:&#34;pragma&#34;,&#34;value&#34;:&#34;no-cache&#34;}</code> | — |
| <code>h2.c2s.frames[2].headers[5]</code> | 协议字段 | <code>{&#34;name&#34;:&#34;cache-control&#34;,&#34;value&#34;:&#34;no-cache&#34;}</code> | — |
| <code>h2.c2s.frames[2].headers[6]</code> | 协议字段 | <code>{&#34;name&#34;:&#34;sec-ch-ua&#34;,&#34;value&#34;:&#34;\&#34;Chromium\&#34;;v=\&#34;133\&#34;, \&#34;Not(A:Brand\&#34;;v=\&#34;99\&#34;&#34;}</code> | — |
| <code>h2.c2s.frames[2].headers[7]</code> | 协议字段 | <code>{&#34;name&#34;:&#34;sec-ch-ua-mobile&#34;,&#34;value&#34;:&#34;?0&#34;}</code> | — |
| <code>h2.c2s.frames[2].headers[8]</code> | 协议字段 | <code>{&#34;name&#34;:&#34;sec-ch-ua-platform&#34;,&#34;value&#34;:&#34;\&#34;macOS\&#34;&#34;}</code> | — |
| <code>h2.c2s.frames[2].headers[9]</code> | 协议字段 | <code>{&#34;name&#34;:&#34;accept-language&#34;,&#34;value&#34;:&#34;zh-CN,zh;q=0.9&#34;}</code> | — |
| <code>h2.c2s.frames[2].headers[10]</code> | 协议字段 | <code>{&#34;name&#34;:&#34;upgrade-insecure-requests&#34;,&#34;value&#34;:&#34;1&#34;}</code> | — |
| <code>h2.c2s.frames[2].headers[11]</code> | 协议字段 | <code>{&#34;name&#34;:&#34;user-agent&#34;,&#34;value&#34;:&#34;Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) HeadlessChrome/133.0.0.0 Safari/537.36&#34;}</code> | — |
| <code>h2.c2s.frames[2].headers[12]</code> | 协议字段 | <code>{&#34;name&#34;:&#34;accept&#34;,&#34;value&#34;:&#34;text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.7&#34;}</code> | — |
| <code>h2.c2s.frames[2].headers[13]</code> | 协议字段 | <code>{&#34;name&#34;:&#34;sec-fetch-site&#34;,&#34;value&#34;:&#34;none&#34;}</code> | — |
| <code>h2.c2s.frames[2].headers[14]</code> | 协议字段 | <code>{&#34;name&#34;:&#34;sec-fetch-mode&#34;,&#34;value&#34;:&#34;navigate&#34;}</code> | — |
| <code>h2.c2s.frames[2].headers[15]</code> | 协议字段 | <code>{&#34;name&#34;:&#34;sec-fetch-user&#34;,&#34;value&#34;:&#34;?1&#34;}</code> | — |
| <code>h2.c2s.frames[2].headers[16]</code> | 协议字段 | <code>{&#34;name&#34;:&#34;sec-fetch-dest&#34;,&#34;value&#34;:&#34;document&#34;}</code> | — |
| <code>h2.c2s.frames[2].headers[17]</code> | 协议字段 | <code>{&#34;name&#34;:&#34;accept-encoding&#34;,&#34;value&#34;:&#34;gzip, deflate, br, zstd&#34;}</code> | — |
| <code>h2.c2s.frames[2].headers[18]</code> | 协议字段 | <code>{&#34;name&#34;:&#34;priority&#34;,&#34;value&#34;:&#34;u=0, i&#34;}</code> | — |
| <code>h2.c2s.frames[2].length</code> | 协议字段 | <code>466</code> | <code>0</code> |
| <code>h2.c2s.frames[2].priority</code> | 协议字段 | <code>{&#34;depends_on&#34;:0,&#34;exclusive&#34;:true,&#34;weight&#34;:256}</code> | — |
| <code>h2.c2s.frames[2].regular_header_order</code> | 协议字段 | <code>[&#34;pragma&#34;,&#34;cache-control&#34;,&#34;sec-ch-ua&#34;,&#34;sec-ch-ua-mobile&#34;,&#34;sec-ch-ua-platform&#34;,&#34;accept-language&#34;,&#34;upgrade-insecure-requests&#34;,&#34;user-agent&#34;,&#34;accept&#34;,&#34;sec-fetch-site&#34;,&#34;sec-fetch-mode&#34;,&#34;sec-fetch-user&#34;,&#34;sec-fetch-dest&#34;,&#34;accept-encoding&#34;,&#34;priority&#34;]</code> | — |
| <code>h2.c2s.frames[2].start_offset</code> | 协议字段 | <code>76</code> | <code>70</code> |
| <code>h2.c2s.frames[2].stream_id</code> | 协议字段 | <code>1</code> | <code>0</code> |
| <code>h2.c2s.frames[2].type</code> | 协议字段 | <code>HEADERS</code> | <code>SETTINGS</code> |
| <code>h2.c2s.frames[3].end_offset</code> | 协议字段 | <code>560</code> | <code>549</code> |
| <code>h2.c2s.frames[3].flags</code> | 协议字段 | <code>1</code> | <code>5</code> |
| <code>h2.c2s.frames[3].header_encodings[0]</code> | 协议字段 | — | <code>{&#34;representation&#34;:&#34;incremental_indexing&#34;,&#34;value_huffman&#34;:true}</code> |
| <code>h2.c2s.frames[3].header_encodings[1]</code> | 协议字段 | — | <code>{&#34;representation&#34;:&#34;indexed&#34;}</code> |
| <code>h2.c2s.frames[3].header_encodings[2]</code> | 协议字段 | — | <code>{&#34;representation&#34;:&#34;indexed&#34;}</code> |
| <code>h2.c2s.frames[3].header_encodings[3]</code> | 协议字段 | — | <code>{&#34;representation&#34;:&#34;indexed&#34;}</code> |
| <code>h2.c2s.frames[3].header_encodings[4]</code> | 协议字段 | — | <code>{&#34;name_huffman&#34;:true,&#34;representation&#34;:&#34;incremental_indexing&#34;,&#34;value_huffman&#34;:true}</code> |
| <code>h2.c2s.frames[3].header_encodings[5]</code> | 协议字段 | — | <code>{&#34;representation&#34;:&#34;incremental_indexing&#34;,&#34;value_huffman&#34;:true}</code> |
| <code>h2.c2s.frames[3].header_encodings[6]</code> | 协议字段 | — | <code>{&#34;name_huffman&#34;:true,&#34;representation&#34;:&#34;incremental_indexing&#34;,&#34;value_huffman&#34;:true}</code> |
| <code>h2.c2s.frames[3].header_encodings[7]</code> | 协议字段 | — | <code>{&#34;name_huffman&#34;:true,&#34;representation&#34;:&#34;incremental_indexing&#34;,&#34;value_huffman&#34;:true}</code> |
| <code>h2.c2s.frames[3].header_encodings[8]</code> | 协议字段 | — | <code>{&#34;name_huffman&#34;:true,&#34;representation&#34;:&#34;incremental_indexing&#34;}</code> |
| <code>h2.c2s.frames[3].header_encodings[9]</code> | 协议字段 | — | <code>{&#34;name_huffman&#34;:true,&#34;representation&#34;:&#34;incremental_indexing&#34;}</code> |
| <code>h2.c2s.frames[3].header_encodings[10]</code> | 协议字段 | — | <code>{&#34;name_huffman&#34;:true,&#34;representation&#34;:&#34;incremental_indexing&#34;}</code> |
| <code>h2.c2s.frames[3].header_encodings[11]</code> | 协议字段 | — | <code>{&#34;name_huffman&#34;:true,&#34;representation&#34;:&#34;incremental_indexing&#34;,&#34;value_huffman&#34;:true}</code> |
| <code>h2.c2s.frames[3].header_encodings[12]</code> | 协议字段 | — | <code>{&#34;name_huffman&#34;:true,&#34;representation&#34;:&#34;incremental_indexing&#34;,&#34;value_huffman&#34;:true}</code> |
| <code>h2.c2s.frames[3].header_encodings[13]</code> | 协议字段 | — | <code>{&#34;name_huffman&#34;:true,&#34;representation&#34;:&#34;incremental_indexing&#34;}</code> |
| <code>h2.c2s.frames[3].header_encodings[14]</code> | 协议字段 | — | <code>{&#34;representation&#34;:&#34;incremental_indexing&#34;,&#34;value_huffman&#34;:true}</code> |
| <code>h2.c2s.frames[3].header_encodings[15]</code> | 协议字段 | — | <code>{&#34;name_huffman&#34;:true,&#34;representation&#34;:&#34;incremental_indexing&#34;,&#34;value_huffman&#34;:true}</code> |
| <code>h2.c2s.frames[3].header_encodings[16]</code> | 协议字段 | — | <code>{&#34;representation&#34;:&#34;incremental_indexing&#34;,&#34;value_huffman&#34;:true}</code> |
| <code>h2.c2s.frames[3].header_encodings[17]</code> | 协议字段 | — | <code>{&#34;representation&#34;:&#34;incremental_indexing&#34;,&#34;value_huffman&#34;:true}</code> |
| <code>h2.c2s.frames[3].header_encodings[18]</code> | 协议字段 | — | <code>{&#34;representation&#34;:&#34;incremental_indexing&#34;,&#34;value_huffman&#34;:true}</code> |
| <code>h2.c2s.frames[3].headers[0]</code> | 协议字段 | — | <code>{&#34;name&#34;:&#34;:authority&#34;,&#34;value&#34;:&#34;localhost:53601&#34;}</code> |
| <code>h2.c2s.frames[3].headers[1]</code> | 协议字段 | — | <code>{&#34;name&#34;:&#34;:method&#34;,&#34;value&#34;:&#34;GET&#34;}</code> |
| <code>h2.c2s.frames[3].headers[2]</code> | 协议字段 | — | <code>{&#34;name&#34;:&#34;:path&#34;,&#34;value&#34;:&#34;/&#34;}</code> |
| <code>h2.c2s.frames[3].headers[3]</code> | 协议字段 | — | <code>{&#34;name&#34;:&#34;:scheme&#34;,&#34;value&#34;:&#34;https&#34;}</code> |
| <code>h2.c2s.frames[3].headers[4]</code> | 协议字段 | — | <code>{&#34;name&#34;:&#34;sec-fetch-site&#34;,&#34;value&#34;:&#34;none&#34;}</code> |
| <code>h2.c2s.frames[3].headers[5]</code> | 协议字段 | — | <code>{&#34;name&#34;:&#34;accept-encoding&#34;,&#34;value&#34;:&#34;gzip, deflate, br, zstd&#34;}</code> |
| <code>h2.c2s.frames[3].headers[6]</code> | 协议字段 | — | <code>{&#34;name&#34;:&#34;priority&#34;,&#34;value&#34;:&#34;u=0, i&#34;}</code> |
| <code>h2.c2s.frames[3].headers[7]</code> | 协议字段 | — | <code>{&#34;name&#34;:&#34;sec-fetch-mode&#34;,&#34;value&#34;:&#34;navigate&#34;}</code> |
| <code>h2.c2s.frames[3].headers[8]</code> | 协议字段 | — | <code>{&#34;name&#34;:&#34;sec-fetch-user&#34;,&#34;value&#34;:&#34;?1&#34;}</code> |
| <code>h2.c2s.frames[3].headers[9]</code> | 协议字段 | — | <code>{&#34;name&#34;:&#34;upgrade-insecure-requests&#34;,&#34;value&#34;:&#34;1&#34;}</code> |
| <code>h2.c2s.frames[3].headers[10]</code> | 协议字段 | — | <code>{&#34;name&#34;:&#34;sec-ch-ua-mobile&#34;,&#34;value&#34;:&#34;?0&#34;}</code> |
| <code>h2.c2s.frames[3].headers[11]</code> | 协议字段 | — | <code>{&#34;name&#34;:&#34;sec-fetch-dest&#34;,&#34;value&#34;:&#34;document&#34;}</code> |
| <code>h2.c2s.frames[3].headers[12]</code> | 协议字段 | — | <code>{&#34;name&#34;:&#34;sec-ch-ua&#34;,&#34;value&#34;:&#34;\&#34;Chromium\&#34;;v=\&#34;133\&#34;, \&#34;Not(A:Brand\&#34;;v=\&#34;99\&#34;&#34;}</code> |
| <code>h2.c2s.frames[3].headers[13]</code> | 协议字段 | — | <code>{&#34;name&#34;:&#34;sec-ch-ua-platform&#34;,&#34;value&#34;:&#34;\&#34;macOS\&#34;&#34;}</code> |
| <code>h2.c2s.frames[3].headers[14]</code> | 协议字段 | — | <code>{&#34;name&#34;:&#34;user-agent&#34;,&#34;value&#34;:&#34;Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) HeadlessChrome/133.0.0.0 Safari/537.36&#34;}</code> |
| <code>h2.c2s.frames[3].headers[15]</code> | 协议字段 | — | <code>{&#34;name&#34;:&#34;pragma&#34;,&#34;value&#34;:&#34;no-cache&#34;}</code> |
| <code>h2.c2s.frames[3].headers[16]</code> | 协议字段 | — | <code>{&#34;name&#34;:&#34;cache-control&#34;,&#34;value&#34;:&#34;no-cache&#34;}</code> |
| <code>h2.c2s.frames[3].headers[17]</code> | 协议字段 | — | <code>{&#34;name&#34;:&#34;accept-language&#34;,&#34;value&#34;:&#34;zh-CN,zh;q=0.9&#34;}</code> |
| <code>h2.c2s.frames[3].headers[18]</code> | 协议字段 | — | <code>{&#34;name&#34;:&#34;accept&#34;,&#34;value&#34;:&#34;text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.7&#34;}</code> |
| <code>h2.c2s.frames[3].length</code> | 协议字段 | <code>0</code> | <code>461</code> |
| <code>h2.c2s.frames[3].regular_header_order</code> | 协议字段 | — | <code>[&#34;sec-fetch-site&#34;,&#34;accept-encoding&#34;,&#34;priority&#34;,&#34;sec-fetch-mode&#34;,&#34;sec-fetch-user&#34;,&#34;upgrade-insecure-requests&#34;,&#34;sec-ch-ua-mobile&#34;,&#34;sec-fetch-dest&#34;,&#34;sec-ch-ua&#34;,&#34;sec-ch-ua-platform&#34;,&#34;user-agent&#34;,&#34;pragma&#34;,&#34;cache-control&#34;,&#34;accept-language&#34;,&#34;accept&#34;]</code> |
| <code>h2.c2s.frames[3].start_offset</code> | 协议字段 | <code>551</code> | <code>79</code> |
| <code>h2.c2s.frames[3].stream_id</code> | 协议字段 | <code>0</code> | <code>1</code> |
| <code>h2.c2s.frames[3].type</code> | 协议字段 | <code>SETTINGS</code> | <code>HEADERS</code> |
| <code>h2.c2s.priority_updates[0]</code> | 协议字段 | <code>{&#34;direction&#34;:&#34;c2s&#34;,&#34;frame_index&#34;:2,&#34;priority&#34;:{&#34;depends_on&#34;:0,&#34;exclusive&#34;:true,&#34;weight&#34;:256},&#34;stream_id&#34;:1}</code> | — |
| <code>h2.priority_updates[0]</code> | 协议字段 | <code>{&#34;direction&#34;:&#34;c2s&#34;,&#34;frame_index&#34;:2,&#34;priority&#34;:{&#34;depends_on&#34;:0,&#34;exclusive&#34;:true,&#34;weight&#34;:256},&#34;stream_id&#34;:1}</code> | — |

## HTTP/2 帧时序与 ACK 延迟

| 字段 | 类型 | cold-chromium133/conn-001.profile.json | cold-utls133/conn-001.profile.json |
| --- | --- | --- | --- |
| <code>h2.acknowledgments[1].ack_frame</code> | 时序 / 形态 | <code>3</code> | <code>2</code> |
| <code>h2.c2s.frames[0].complete_ns</code> | 时序 / 形态 | <code>17551542</code> | <code>3869375</code> |
| <code>h2.c2s.frames[0].first_seen_ns</code> | 时序 / 形态 | <code>17551542</code> | <code>3869375</code> |
| <code>h2.c2s.frames[1].complete_ns</code> | 时序 / 形态 | <code>17551542</code> | <code>3869375</code> |
| <code>h2.c2s.frames[1].first_seen_ns</code> | 时序 / 形态 | <code>17551542</code> | <code>3869375</code> |
| <code>h2.c2s.frames[2].complete_ns</code> | 时序 / 形态 | <code>18003375</code> | <code>4009917</code> |
| <code>h2.c2s.frames[2].first_seen_ns</code> | 时序 / 形态 | <code>18003375</code> | <code>4009917</code> |
| <code>h2.c2s.frames[3].complete_ns</code> | 时序 / 形态 | <code>18003375</code> | <code>4079458</code> |
| <code>h2.c2s.frames[3].first_seen_ns</code> | 时序 / 形态 | <code>18003375</code> | <code>4079458</code> |
| <code>h2.s2c.frames[0].complete_ns</code> | 时序 / 形态 | <code>17786792</code> | <code>3937375</code> |
| <code>h2.s2c.frames[0].first_seen_ns</code> | 时序 / 形态 | <code>17786792</code> | <code>3937375</code> |
| <code>h2.s2c.frames[1].complete_ns</code> | 时序 / 形态 | <code>17934542</code> | <code>3937375</code> |
| <code>h2.s2c.frames[1].first_seen_ns</code> | 时序 / 形态 | <code>17934542</code> | <code>3937375</code> |
| <code>h2.s2c.frames[2].complete_ns</code> | 时序 / 形态 | <code>19672208</code> | <code>4201750</code> |
| <code>h2.s2c.frames[2].first_seen_ns</code> | 时序 / 形态 | <code>19672208</code> | <code>4201750</code> |
| <code>h2.s2c.frames[3].complete_ns</code> | 时序 / 形态 | <code>19672208</code> | <code>4201750</code> |
| <code>h2.s2c.frames[3].first_seen_ns</code> | 时序 / 形态 | <code>19672208</code> | <code>4201750</code> |
| <code>h2.s2c.frames[4].complete_ns</code> | 时序 / 形态 | <code>19672208</code> | <code>4201750</code> |
| <code>h2.s2c.frames[4].first_seen_ns</code> | 时序 / 形态 | <code>19672208</code> | <code>4201750</code> |

## QUIC 与 HTTP/3

缺少可比较的数据。

## 探针响应

缺少可比较的数据。
