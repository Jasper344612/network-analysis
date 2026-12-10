# TLS / HTTP/2 / QUIC / HTTP/3 差分

对比模式为 <code>full</code>。

共 218 处差异。协议字段 85，时序与流量形态 133，可见性 0。计数按 c2s / s2c 显示。

时间测量容差为 5 ms。字节数和计数按实际值比较。

| 覆盖 | chrome.profile.json | ctls.profile.json |
| --- | --- | --- |
| TLS Records | 8 / 12 | 7 / 12 |
| TLS 解密状态 | <code>full</code> | <code>full</code> |
| TCP 读块 | 7 / 3 | 6 / 4 |
| HTTP/2 Frames | 6 / 7 | 4 / 5 |
| 已映射时间的 HTTP/2 帧 | 6 / 7 | 4 / 5 |
| HTTP/2 ACK 配对 | 2 | 2 |
| 探针 | 0 | 0 |

## TLS、HTTP/2 与 QUIC 指纹

| 指纹 | chrome.profile.json | ctls.profile.json |
| --- | --- | --- |
| JA3 字符串 | <code>771,4865-4866-4867-49195-49199-49196-49200-52393-52392-49171-49172-156-157-47-53,17613-23-51-45-65037-10-65281-43-11-5-0-18-13-51764-35-16-27,4588-29-23-24,0</code> | <code>771,4865-4866-4867-49195-49199-49196-49200-52393-52392-49171-49172-156-157-47-53,17613-27-5-11-35-43-10-45-51-23-65037-16-51764-0-65281-13-18,4588-29-23-24,0</code> |
| JA3 MD5 | <code>d951a7b4fdecd6a6329f757668ce0ebf</code> | <code>2ecfedaf3350cd0e63b159e40bcf6ff7</code> |
| JA4 | <code>t13d1517h2_8daaf6152771_cb7bf5808d99</code> | <code>t13d1517h2_8daaf6152771_cb7bf5808d99</code> |
| JA4S | <code>t130200_1301_a56c5b993250</code> | <code>t130200_1301_a56c5b993250</code> |
| QUIC JA4 | — | — |
| Akamai HTTP/2 | <code>1:65536;2:0;4:6291456;6:262144&#124;15663105&#124;0&#124;m,a,s,p</code> | <code>1:65536;2:0;4:6291456;6:262144&#124;15663105&#124;0&#124;m,a,s,p</code> |

| 字段 | 类型 | chrome.profile.json | ctls.profile.json |
| --- | --- | --- | --- |
| <code>tls.ja3.md5</code> | 协议字段 | <code>d951a7b4fdecd6a6329f757668ce0ebf</code> | <code>2ecfedaf3350cd0e63b159e40bcf6ff7</code> |
| <code>tls.ja3.string</code> | 协议字段 | <code>771,4865-4866-4867-49195-49199-49196-49200-52393-52392-49171-49172-156-157-47-53,17613-23-51-45-65037-10-65281-43-11-5-0-18-13-51764-35-16-27,4588-29-23-24,0</code> | <code>771,4865-4866-4867-49195-49199-49196-49200-52393-52392-49171-49172-156-157-47-53,17613-27-5-11-35-43-10-45-51-23-65037-16-51764-0-65281-13-18,4588-29-23-24,0</code> |

## TLS 握手、Record 与解密可见性

| 字段 | 类型 | chrome.profile.json | ctls.profile.json |
| --- | --- | --- | --- |
| <code>tls.c2s.application_spans[3]</code> | 协议字段 | <code>{&#34;end_offset&#34;:705,&#34;record_index&#34;:6,&#34;start_offset&#34;:559}</code> | — |
| <code>tls.c2s.application_spans[4]</code> | 协议字段 | <code>{&#34;end_offset&#34;:718,&#34;record_index&#34;:7,&#34;start_offset&#34;:705}</code> | — |
| <code>tls.c2s.encrypted_record_lengths</code> | 协议字段 | <code>[53,87,497,26,163,30]</code> | <code>[53,87,497,26,19]</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[2].id</code> | 协议字段 | <code>23</code> | <code>27</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[2].length</code> | 协议字段 | <code>0</code> | <code>3</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[2].name</code> | 协议字段 | <code>extended_master_secret</code> | <code>compress_certificate</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[3].id</code> | 协议字段 | <code>51</code> | <code>5</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[3].length</code> | 协议字段 | <code>1263</code> | <code>5</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[3].name</code> | 协议字段 | <code>key_share</code> | <code>status_request</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[4].id</code> | 协议字段 | <code>45</code> | <code>11</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[4].name</code> | 协议字段 | <code>psk_key_exchange_modes</code> | <code>ec_point_formats</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[5].id</code> | 协议字段 | <code>65037</code> | <code>35</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[5].length</code> | 协议字段 | <code>218</code> | <code>0</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[5].name</code> | 协议字段 | <code>encrypted_client_hello</code> | <code>session_ticket</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[6].id</code> | 协议字段 | <code>10</code> | <code>43</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[6].length</code> | 协议字段 | <code>12</code> | <code>7</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[6].name</code> | 协议字段 | <code>supported_groups</code> | <code>supported_versions</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[7].id</code> | 协议字段 | <code>65281</code> | <code>10</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[7].length</code> | 协议字段 | <code>1</code> | <code>12</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[7].name</code> | 协议字段 | <code>renegotiation_info</code> | <code>supported_groups</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[8].id</code> | 协议字段 | <code>43</code> | <code>45</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[8].length</code> | 协议字段 | <code>7</code> | <code>2</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[8].name</code> | 协议字段 | <code>supported_versions</code> | <code>psk_key_exchange_modes</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[9].id</code> | 协议字段 | <code>11</code> | <code>51</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[9].length</code> | 协议字段 | <code>2</code> | <code>1263</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[9].name</code> | 协议字段 | <code>ec_point_formats</code> | <code>key_share</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[10].id</code> | 协议字段 | <code>5</code> | <code>23</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[10].length</code> | 协议字段 | <code>5</code> | <code>0</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[10].name</code> | 协议字段 | <code>status_request</code> | <code>extended_master_secret</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[11].id</code> | 协议字段 | <code>0</code> | <code>65037</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[11].length</code> | 协议字段 | <code>14</code> | <code>218</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[11].name</code> | 协议字段 | <code>server_name</code> | <code>encrypted_client_hello</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[12].id</code> | 协议字段 | <code>18</code> | <code>16</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[12].length</code> | 协议字段 | <code>0</code> | <code>14</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[12].name</code> | 协议字段 | <code>signed_certificate_timestamp</code> | <code>alpn</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[13].id</code> | 协议字段 | <code>13</code> | <code>51764</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[13].length</code> | 协议字段 | <code>26</code> | <code>186</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[13].name</code> | 协议字段 | <code>signature_algorithms</code> | <code>unknown_0xca34</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[14].id</code> | 协议字段 | <code>51764</code> | <code>0</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[14].length</code> | 协议字段 | <code>186</code> | <code>14</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[14].name</code> | 协议字段 | <code>unknown_0xca34</code> | <code>server_name</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[15].id</code> | 协议字段 | <code>35</code> | <code>65281</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[15].length</code> | 协议字段 | <code>0</code> | <code>1</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[15].name</code> | 协议字段 | <code>session_ticket</code> | <code>renegotiation_info</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[16].id</code> | 协议字段 | <code>16</code> | <code>13</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[16].length</code> | 协议字段 | <code>14</code> | <code>26</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[16].name</code> | 协议字段 | <code>alpn</code> | <code>signature_algorithms</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[17].id</code> | 协议字段 | <code>27</code> | <code>18</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[17].length</code> | 协议字段 | <code>3</code> | <code>0</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[17].name</code> | 协议字段 | <code>compress_certificate</code> | <code>signed_certificate_timestamp</code> |
| <code>tls.c2s.records[6].alerts[0]</code> | 协议字段 | — | <code>{&#34;code&#34;:0,&#34;description&#34;:&#34;close_notify&#34;,&#34;level&#34;:1,&#34;level_name&#34;:&#34;warning&#34;}</code> |
| <code>tls.c2s.records[6].end_offset</code> | 协议字段 | <code>2806</code> | <code>2662</code> |
| <code>tls.c2s.records[6].inner_type</code> | 协议字段 | <code>application_data</code> | <code>alert</code> |
| <code>tls.c2s.records[6].length</code> | 协议字段 | <code>163</code> | <code>19</code> |
| <code>tls.c2s.records[7]</code> | 协议字段 | <code>{&#34;end_offset&#34;:2841,&#34;epoch&#34;:&#34;application&#34;,&#34;inner_type&#34;:&#34;application_data&#34;,&#34;length&#34;:30,&#34;start_offset&#34;:2806,&#34;type&#34;:&#34;application_data&#34;,&#34;version&#34;:771}</code> | — |
| <code>tls.c2s.tls13_record_layer.inner_padding.count</code> | 协议字段 | <code>6</code> | <code>5</code> |
| <code>tls.c2s.tls13_record_layer.outer_versions.771</code> | 协议字段 | <code>7</code> | <code>6</code> |
| <code>tls.s2c.application_spans[0].end_offset</code> | 协议字段 | <code>40</code> | <code>49</code> |
| <code>tls.s2c.application_spans[1].start_offset</code> | 协议字段 | <code>40</code> | <code>49</code> |
| <code>tls.s2c.application_spans[3]</code> | 协议字段 | <code>{&#34;end_offset&#34;:216,&#34;record_index&#34;:11,&#34;start_offset&#34;:133}</code> | — |
| <code>tls.s2c.encrypted_record_lengths</code> | 协议字段 | <code>[36,833,281,53,266,266,57,85,42,100]</code> | <code>[36,833,281,53,266,266,66,76,42,19]</code> |
| <code>tls.s2c.records[8].end_offset</code> | 协议字段 | <code>3048</code> | <code>3057</code> |
| <code>tls.s2c.records[8].length</code> | 协议字段 | <code>57</code> | <code>66</code> |
| <code>tls.s2c.records[9].length</code> | 协议字段 | <code>85</code> | <code>76</code> |
| <code>tls.s2c.records[9].start_offset</code> | 协议字段 | <code>3048</code> | <code>3057</code> |
| <code>tls.s2c.records[11].alerts[0]</code> | 协议字段 | — | <code>{&#34;code&#34;:0,&#34;description&#34;:&#34;close_notify&#34;,&#34;level&#34;:1,&#34;level_name&#34;:&#34;warning&#34;}</code> |
| <code>tls.s2c.records[11].end_offset</code> | 协议字段 | <code>3290</code> | <code>3209</code> |
| <code>tls.s2c.records[11].inner_type</code> | 协议字段 | <code>application_data</code> | <code>alert</code> |
| <code>tls.s2c.records[11].length</code> | 协议字段 | <code>100</code> | <code>19</code> |

## 读块分片、握手里程碑与关闭时间线

| 字段 | 类型 | chrome.profile.json | ctls.profile.json |
| --- | --- | --- | --- |
| <code>timing.alert_to_close[0]</code> | 时序 / 形态 | — | <code>{&#34;alert_code&#34;:0,&#34;alert_direction&#34;:&#34;c2s&#34;,&#34;close_direction&#34;:&#34;c2s&#34;,&#34;close_event_index&#34;:9,&#34;close_kind&#34;:&#34;fin&#34;,&#34;delay_ns&#34;:31000,&#34;record_index&#34;:6}</code> |
| <code>timing.alert_to_close[1]</code> | 时序 / 形态 | — | <code>{&#34;alert_code&#34;:0,&#34;alert_direction&#34;:&#34;c2s&#34;,&#34;close_direction&#34;:&#34;c2s&#34;,&#34;close_event_index&#34;:11,&#34;close_kind&#34;:&#34;rst&#34;,&#34;delay_ns&#34;:17003000,&#34;record_index&#34;:6}</code> |
| <code>timing.alert_to_close[2]</code> | 时序 / 形态 | — | <code>{&#34;alert_code&#34;:0,&#34;alert_direction&#34;:&#34;s2c&#34;,&#34;close_direction&#34;:&#34;c2s&#34;,&#34;close_event_index&#34;:11,&#34;close_kind&#34;:&#34;rst&#34;,&#34;delay_ns&#34;:56000,&#34;record_index&#34;:11}</code> |
| <code>timing.directions.c2s.chunk_lengths</code> | 时序 / 形态 | <code>[1949,64,92,502,31,168,35]</code> | <code>[1949,64,92,502,31,24]</code> |
| <code>timing.directions.c2s.chunks[4].chunk_index</code> | 时序 / 形态 | <code>6</code> | <code>7</code> |
| <code>timing.directions.c2s.chunks[4].event_index</code> | 时序 / 形态 | <code>6</code> | <code>7</code> |
| <code>timing.directions.c2s.chunks[4].time_ns</code> | 时序 / 形态 | <code>59696000</code> | <code>70741000</code> |
| <code>timing.directions.c2s.chunks[5].byte_end</code> | 时序 / 形态 | <code>2806</code> | <code>2662</code> |
| <code>timing.directions.c2s.chunks[5].chunk_index</code> | 时序 / 形态 | <code>7</code> | <code>8</code> |
| <code>timing.directions.c2s.chunks[5].event_index</code> | 时序 / 形态 | <code>7</code> | <code>8</code> |
| <code>timing.directions.c2s.chunks[5].time_ns</code> | 时序 / 形态 | <code>124744000</code> | <code>71103000</code> |
| <code>timing.directions.c2s.chunks[6]</code> | 时序 / 形态 | <code>{&#34;byte_end&#34;:2841,&#34;byte_start&#34;:2806,&#34;chunk_index&#34;:8,&#34;event_index&#34;:8,&#34;time_ns&#34;:134738000}</code> | — |
| <code>timing.directions.c2s.handshakes_per_record</code> | 时序 / 形态 | <code>[1,0,1,0,0,0,0,0]</code> | <code>[1,0,1,0,0,0,0]</code> |
| <code>timing.directions.c2s.milestones.close_notify</code> | 时序 / 形态 | — | <code>{&#34;complete_event_index&#34;:8,&#34;complete_ns&#34;:71103000,&#34;first_event_index&#34;:8,&#34;first_seen_ns&#34;:71103000}</code> |
| <code>timing.directions.c2s.milestones.fin.complete_ns</code> | 时序 / 形态 | <code>239285000</code> | <code>71134000</code> |
| <code>timing.directions.c2s.milestones.fin.first_seen_ns</code> | 时序 / 形态 | <code>239285000</code> | <code>71134000</code> |
| <code>timing.directions.c2s.milestones.rst</code> | 时序 / 形态 | — | <code>{&#34;complete_event_index&#34;:11,&#34;complete_ns&#34;:88106000,&#34;first_event_index&#34;:11,&#34;first_seen_ns&#34;:88106000}</code> |
| <code>timing.directions.c2s.record_chunks</code> | 时序 / 形态 | <code>[1,1,1,1,1,1,1,1]</code> | <code>[1,1,1,1,1,1,1]</code> |
| <code>timing.directions.c2s.records_per_chunk</code> | 时序 / 形态 | <code>[1,2,1,1,1,1,1]</code> | <code>[1,2,1,1,1,1]</code> |
| <code>timing.directions.c2s.whole_records_per_chunk</code> | 时序 / 形态 | <code>[1,2,1,1,1,1,1]</code> | <code>[1,2,1,1,1,1]</code> |
| <code>timing.directions.s2c.chunk_lengths</code> | 时序 / 形态 | <code>[2444,741,105]</code> | <code>[2444,542,199,24]</code> |
| <code>timing.directions.s2c.chunks[1].byte_end</code> | 时序 / 形态 | <code>3185</code> | <code>2986</code> |
| <code>timing.directions.s2c.chunks[2].byte_end</code> | 时序 / 形态 | <code>3290</code> | <code>3185</code> |
| <code>timing.directions.s2c.chunks[2].byte_start</code> | 时序 / 形态 | <code>3185</code> | <code>2986</code> |
| <code>timing.directions.s2c.chunks[2].chunk_index</code> | 时序 / 形态 | <code>9</code> | <code>6</code> |
| <code>timing.directions.s2c.chunks[2].event_index</code> | 时序 / 形态 | <code>9</code> | <code>6</code> |
| <code>timing.directions.s2c.chunks[2].time_ns</code> | 时序 / 形态 | <code>137023000</code> | <code>70545000</code> |
| <code>timing.directions.s2c.chunks[3]</code> | 时序 / 形态 | — | <code>{&#34;byte_end&#34;:3209,&#34;byte_start&#34;:3185,&#34;chunk_index&#34;:9,&#34;event_index&#34;:10,&#34;time_ns&#34;:88050000}</code> |
| <code>timing.directions.s2c.handshake_flight_coalescing.first_app_data_chunks</code> | 时序 / 形态 | <code>[5]</code> | <code>[6]</code> |
| <code>timing.directions.s2c.milestones.close_notify</code> | 时序 / 形态 | — | <code>{&#34;complete_event_index&#34;:10,&#34;complete_ns&#34;:88050000,&#34;first_event_index&#34;:10,&#34;first_seen_ns&#34;:88050000}</code> |
| <code>timing.directions.s2c.milestones.fin</code> | 时序 / 形态 | <code>{&#34;complete_event_index&#34;:11,&#34;complete_ns&#34;:253887000,&#34;first_event_index&#34;:11,&#34;first_seen_ns&#34;:253887000}</code> | — |
| <code>timing.directions.s2c.milestones.first_app_data.complete_ns</code> | 时序 / 形态 | <code>58026000</code> | <code>70545000</code> |
| <code>timing.directions.s2c.milestones.first_app_data.first_seen_ns</code> | 时序 / 形态 | <code>58026000</code> | <code>70545000</code> |
| <code>timing.directions.s2c.milestones.first_h2_settings.complete_ns</code> | 时序 / 形态 | <code>58026000</code> | <code>70545000</code> |
| <code>timing.directions.s2c.milestones.first_h2_settings.first_seen_ns</code> | 时序 / 形态 | <code>58026000</code> | <code>70545000</code> |
| <code>timing.directions.s2c.records_per_chunk</code> | 时序 / 形态 | <code>[6,5,1]</code> | <code>[6,2,3,1]</code> |
| <code>timing.directions.s2c.whole_records_per_chunk</code> | 时序 / 形态 | <code>[6,5,1]</code> | <code>[6,2,3,1]</code> |
| <code>timing.events[6].direction</code> | 时序 / 形态 | <code>c2s</code> | <code>s2c</code> |
| <code>timing.events[6].time_ns</code> | 时序 / 形态 | <code>59696000</code> | <code>70545000</code> |
| <code>timing.events[7].time_ns</code> | 时序 / 形态 | <code>124744000</code> | <code>70741000</code> |
| <code>timing.events[8].time_ns</code> | 时序 / 形态 | <code>134738000</code> | <code>71103000</code> |
| <code>timing.events[9].chunk_index</code> | 时序 / 形态 | <code>9</code> | — |
| <code>timing.events[9].direction</code> | 时序 / 形态 | <code>s2c</code> | <code>c2s</code> |
| <code>timing.events[9].kind</code> | 时序 / 形态 | <code>data</code> | <code>fin</code> |
| <code>timing.events[9].time_ns</code> | 时序 / 形态 | <code>137023000</code> | <code>71134000</code> |
| <code>timing.events[10].chunk_index</code> | 时序 / 形态 | — | <code>9</code> |
| <code>timing.events[10].direction</code> | 时序 / 形态 | <code>c2s</code> | <code>s2c</code> |
| <code>timing.events[10].kind</code> | 时序 / 形态 | <code>fin</code> | <code>data</code> |
| <code>timing.events[10].time_ns</code> | 时序 / 形态 | <code>239285000</code> | <code>88050000</code> |
| <code>timing.events[11].direction</code> | 时序 / 形态 | <code>s2c</code> | <code>c2s</code> |
| <code>timing.events[11].kind</code> | 时序 / 形态 | <code>fin</code> | <code>rst</code> |
| <code>timing.events[11].time_ns</code> | 时序 / 形态 | <code>253887000</code> | <code>88106000</code> |

## 流量形态与到达间隔

| 字段 | 类型 | chrome.profile.json | ctls.profile.json |
| --- | --- | --- | --- |
| <code>timing.traffic_shape.chunk_iat_ns.max</code> | 时序 / 形态 | <code>65048000</code> | <code>31064000</code> |
| <code>timing.traffic_shape.chunk_iat_ns.mean</code> | 时序 / 形态 | <code>15107222.222222222</code> | <code>9702555.555555556</code> |
| <code>timing.traffic_shape.chunk_iat_ns.p90</code> | 时序 / 形态 | <code>35865600.00000001</code> | <code>22087200.000000004</code> |
| <code>timing.traffic_shape.direction_runs[3].chunks</code> | 时序 / 形态 | <code>1</code> | <code>2</code> |
| <code>timing.traffic_shape.direction_runs[4].bytes</code> | 时序 / 形态 | <code>234</code> | <code>55</code> |
| <code>timing.traffic_shape.direction_runs[4].chunks</code> | 时序 / 形态 | <code>3</code> | <code>2</code> |
| <code>timing.traffic_shape.direction_runs[5].bytes</code> | 时序 / 形态 | <code>105</code> | <code>24</code> |
| <code>timing.traffic_shape.directions.c2s.chunk_iat_ns.count</code> | 时序 / 形态 | <code>6</code> | <code>5</code> |
| <code>timing.traffic_shape.directions.c2s.chunk_iat_ns.max</code> | 时序 / 形态 | <code>65048000</code> | <code>36845000</code> |
| <code>timing.traffic_shape.directions.c2s.chunk_iat_ns.mean</code> | 时序 / 形态 | <code>22280000</code> | <code>14075200</code> |
| <code>timing.traffic_shape.directions.c2s.chunk_iat_ns.p50</code> | 时序 / 形态 | <code>16700500</code> | <code>362000</code> |
| <code>timing.traffic_shape.directions.c2s.chunk_iat_ns.p90</code> | 时序 / 形态 | <code>48806000</code> | <code>35315800</code> |
| <code>timing.traffic_shape.directions.c2s.chunk_lengths.count</code> | 时序 / 形态 | <code>7</code> | <code>6</code> |
| <code>timing.traffic_shape.directions.c2s.chunk_lengths.mean</code> | 时序 / 形态 | <code>405.85714285714283</code> | <code>443.6666666666667</code> |
| <code>timing.traffic_shape.directions.c2s.chunk_lengths.min</code> | 时序 / 形态 | <code>31</code> | <code>24</code> |
| <code>timing.traffic_shape.directions.c2s.chunk_lengths.p50</code> | 时序 / 形态 | <code>92</code> | <code>78</code> |
| <code>timing.traffic_shape.directions.c2s.chunk_lengths.p90</code> | 时序 / 形态 | <code>1080.8000000000002</code> | <code>1225.5000000000002</code> |
| <code>timing.traffic_shape.directions.c2s.dynamic_record_sizing.initial_lengths</code> | 时序 / 形态 | <code>[87,497,26,163,30]</code> | <code>[87,497,26]</code> |
| <code>timing.traffic_shape.directions.c2s.dynamic_record_sizing.record_count</code> | 时序 / 形态 | <code>5</code> | <code>3</code> |
| <code>timing.traffic_shape.directions.c2s.encrypted_record_curve.encrypted_record_lengths</code> | 时序 / 形态 | <code>[53,87,497,26,163,30]</code> | <code>[53,87,497,26,19]</code> |
| <code>timing.traffic_shape.directions.c2s.encrypted_record_curve.first_n</code> | 时序 / 形态 | <code>6</code> | <code>5</code> |
| <code>timing.traffic_shape.directions.c2s.encrypted_record_curve.initial_increases</code> | 时序 / 形态 | <code>3</code> | <code>2</code> |
| <code>timing.traffic_shape.directions.c2s.encrypted_record_curve.length_distribution.count</code> | 时序 / 形态 | <code>6</code> | <code>5</code> |
| <code>timing.traffic_shape.directions.c2s.encrypted_record_curve.length_distribution.mean</code> | 时序 / 形态 | <code>142.66666666666666</code> | <code>136.4</code> |
| <code>timing.traffic_shape.directions.c2s.encrypted_record_curve.length_distribution.min</code> | 时序 / 形态 | <code>26</code> | <code>19</code> |
| <code>timing.traffic_shape.directions.c2s.encrypted_record_curve.length_distribution.p50</code> | 时序 / 形态 | <code>70</code> | <code>53</code> |
| <code>timing.traffic_shape.directions.c2s.encrypted_record_curve.length_distribution.p90</code> | 时序 / 形态 | <code>330.00000000000006</code> | <code>333.00000000000006</code> |
| <code>timing.traffic_shape.directions.c2s.frame_iat_ns.count</code> | 时序 / 形态 | <code>5</code> | <code>3</code> |
| <code>timing.traffic_shape.directions.c2s.frame_iat_ns.max</code> | 时序 / 形态 | <code>65048000</code> | <code>36845000</code> |
| <code>timing.traffic_shape.directions.c2s.frame_iat_ns.mean</code> | 时序 / 形态 | <code>19728600</code> | <code>12299333.333333334</code> |
| <code>timing.traffic_shape.directions.c2s.frame_iat_ns.p50</code> | 时序 / 形态 | <code>9994000</code> | <code>53000</code> |
| <code>timing.traffic_shape.directions.c2s.frame_iat_ns.p90</code> | 时序 / 形态 | <code>48391600</code> | <code>29486600</code> |
| <code>timing.traffic_shape.directions.c2s.record_iat_ns.count</code> | 时序 / 形态 | <code>7</code> | <code>6</code> |
| <code>timing.traffic_shape.directions.c2s.record_iat_ns.max</code> | 时序 / 形态 | <code>65048000</code> | <code>36845000</code> |
| <code>timing.traffic_shape.directions.c2s.record_iat_ns.mean</code> | 时序 / 形态 | <code>19097142.85714286</code> | <code>11729333.333333334</code> |
| <code>timing.traffic_shape.directions.c2s.record_iat_ns.p50</code> | 时序 / 形态 | <code>9994000</code> | <code>228000</code> |
| <code>timing.traffic_shape.directions.c2s.record_iat_ns.p90</code> | 时序 / 形态 | <code>45557600.00000001</code> | <code>34933500</code> |
| <code>timing.traffic_shape.directions.s2c.chunk_iat_ns.count</code> | 时序 / 形态 | <code>2</code> | <code>3</code> |
| <code>timing.traffic_shape.directions.s2c.chunk_iat_ns.max</code> | 时序 / 形态 | <code>78997000</code> | <code>21948000</code> |
| <code>timing.traffic_shape.directions.s2c.chunk_iat_ns.mean</code> | 时序 / 形态 | <code>53697500</code> | <code>18753000</code> |
| <code>timing.traffic_shape.directions.s2c.chunk_iat_ns.min</code> | 时序 / 形态 | <code>28398000</code> | <code>16806000</code> |
| <code>timing.traffic_shape.directions.s2c.chunk_iat_ns.p50</code> | 时序 / 形态 | <code>53697500</code> | <code>17505000</code> |
| <code>timing.traffic_shape.directions.s2c.chunk_iat_ns.p90</code> | 时序 / 形态 | <code>73937100</code> | <code>21059400</code> |
| <code>timing.traffic_shape.directions.s2c.chunk_lengths.count</code> | 时序 / 形态 | <code>3</code> | <code>4</code> |
| <code>timing.traffic_shape.directions.s2c.chunk_lengths.mean</code> | 时序 / 形态 | <code>1096.6666666666667</code> | <code>802.25</code> |
| <code>timing.traffic_shape.directions.s2c.chunk_lengths.min</code> | 时序 / 形态 | <code>105</code> | <code>24</code> |
| <code>timing.traffic_shape.directions.s2c.chunk_lengths.p50</code> | 时序 / 形态 | <code>741</code> | <code>370.5</code> |
| <code>timing.traffic_shape.directions.s2c.chunk_lengths.p90</code> | 时序 / 形态 | <code>2103.4</code> | <code>1873.4</code> |
| <code>timing.traffic_shape.directions.s2c.dynamic_record_sizing.initial_lengths</code> | 时序 / 形态 | <code>[57,85,42,100]</code> | <code>[66,76,42]</code> |
| <code>timing.traffic_shape.directions.s2c.dynamic_record_sizing.record_count</code> | 时序 / 形态 | <code>4</code> | <code>3</code> |
| <code>timing.traffic_shape.directions.s2c.encrypted_record_curve.encrypted_record_lengths</code> | 时序 / 形态 | <code>[36,833,281,53,266,266,57,85,42,100]</code> | <code>[36,833,281,53,266,266,66,76,42,19]</code> |
| <code>timing.traffic_shape.directions.s2c.encrypted_record_curve.initial_decreases</code> | 时序 / 形态 | <code>4</code> | <code>5</code> |
| <code>timing.traffic_shape.directions.s2c.encrypted_record_curve.initial_increases</code> | 时序 / 形态 | <code>4</code> | <code>3</code> |
| <code>timing.traffic_shape.directions.s2c.encrypted_record_curve.length_distribution.mean</code> | 时序 / 形态 | <code>201.9</code> | <code>193.8</code> |
| <code>timing.traffic_shape.directions.s2c.encrypted_record_curve.length_distribution.min</code> | 时序 / 形态 | <code>36</code> | <code>19</code> |
| <code>timing.traffic_shape.directions.s2c.encrypted_record_curve.length_distribution.p50</code> | 时序 / 形态 | <code>92.5</code> | <code>71</code> |
| <code>timing.traffic_shape.directions.s2c.frame_iat_ns.count</code> | 时序 / 形态 | <code>6</code> | <code>4</code> |
| <code>timing.traffic_shape.directions.s2c.frame_iat_ns.max</code> | 时序 / 形态 | <code>78997000</code> | <code>0</code> |
| <code>timing.traffic_shape.directions.s2c.frame_iat_ns.mean</code> | 时序 / 形态 | <code>13166166.666666666</code> | <code>0</code> |
| <code>timing.traffic_shape.directions.s2c.frame_iat_ns.p90</code> | 时序 / 形态 | <code>39498500.00000001</code> | <code>0</code> |
| <code>timing.traffic_shape.directions.s2c.record_iat_ns.max</code> | 时序 / 形态 | <code>78997000</code> | <code>21948000</code> |
| <code>timing.traffic_shape.directions.s2c.record_iat_ns.p90</code> | 时序 / 形态 | <code>28398000</code> | <code>17505000</code> |
| <code>timing.traffic_shape.frame_iat_ns.count</code> | 时序 / 形态 | <code>12</code> | <code>8</code> |
| <code>timing.traffic_shape.frame_iat_ns.max</code> | 时序 / 形态 | <code>65048000</code> | <code>36649000</code> |
| <code>timing.traffic_shape.frame_iat_ns.p90</code> | 时序 / 形态 | <code>20562700.000000004</code> | <code>11131900.000000006</code> |
| <code>timing.traffic_shape.record_iat_ns.count</code> | 时序 / 形态 | <code>19</code> | <code>18</code> |
| <code>timing.traffic_shape.record_iat_ns.max</code> | 时序 / 形态 | <code>65048000</code> | <code>31064000</code> |
| <code>timing.traffic_shape.record_iat_ns.p90</code> | 时序 / 形态 | <code>23103600.000000004</code> | <code>17815800</code> |

## HTTP/2 帧、SETTINGS 与 HPACK

| 字段 | 类型 | chrome.profile.json | ctls.profile.json |
| --- | --- | --- | --- |
| <code>h2.c2s.frames[2].headers[1].value</code> | 协议字段 | <code>ctls.test:19443</code> | <code>ctls.test:19444</code> |
| <code>h2.c2s.frames[4]</code> | 协议字段 | <code>{&#34;complete_ns&#34;:124744000,&#34;end_offset&#34;:705,&#34;first_seen_ns&#34;:124744000,&#34;flags&#34;:37,&#34;header_encodings&#34;:[{&#34;representation&#34;:&#34;indexed&#34;},{&#34;representation&#34;:&#34;indexed&#34;},{&#34;representation&#34;:&#34;indexed&#34;},{&#34;representation&#34;:&#34;without_indexing&#34;,&#34;value_huffman&#34;:true},{&#34;representation&#34;:&#34;indexed&#34;},{&#34;representation&#34;:&#34;indexed&#34;},{&#34;representation&#34;…</code> | — |
| <code>h2.c2s.frames[5]</code> | 协议字段 | <code>{&#34;complete_ns&#34;:134738000,&#34;end_offset&#34;:718,&#34;error_code&#34;:8,&#34;error_name&#34;:&#34;CANCEL&#34;,&#34;first_seen_ns&#34;:134738000,&#34;flags&#34;:0,&#34;length&#34;:4,&#34;start_offset&#34;:705,&#34;stream_id&#34;:3,&#34;type&#34;:&#34;RST_STREAM&#34;}</code> | — |
| <code>h2.c2s.priority_updates[1]</code> | 协议字段 | <code>{&#34;direction&#34;:&#34;c2s&#34;,&#34;frame_index&#34;:4,&#34;priority&#34;:{&#34;depends_on&#34;:0,&#34;exclusive&#34;:true,&#34;weight&#34;:220},&#34;stream_id&#34;:3}</code> | — |
| <code>h2.c2s.stream_interleave_runs[1]</code> | 协议字段 | <code>{&#34;frames&#34;:1,&#34;stream_id&#34;:3}</code> | — |
| <code>h2.c2s.unique_stream_count</code> | 协议字段 | <code>2</code> | <code>1</code> |
| <code>h2.priority_updates[1]</code> | 协议字段 | <code>{&#34;direction&#34;:&#34;c2s&#34;,&#34;frame_index&#34;:4,&#34;priority&#34;:{&#34;depends_on&#34;:0,&#34;exclusive&#34;:true,&#34;weight&#34;:220},&#34;stream_id&#34;:3}</code> | — |
| <code>h2.s2c.frames[3].headers[2].value</code> | 协议字段 | <code>Thu, 10 Dec 2026 07:56:34 GMT</code> | <code>Thu, 10 Dec 2026 07:56:39 GMT</code> |
| <code>h2.s2c.frames[5]</code> | 协议字段 | <code>{&#34;complete_ns&#34;:137023000,&#34;end_offset&#34;:191,&#34;first_seen_ns&#34;:137023000,&#34;flags&#34;:4,&#34;header_encodings&#34;:[{&#34;representation&#34;:&#34;indexed&#34;},{&#34;representation&#34;:&#34;incremental_indexing&#34;,&#34;value_huffman&#34;:true},{&#34;representation&#34;:&#34;incremental_indexing&#34;,&#34;value_huffman&#34;:true},{&#34;representation&#34;:&#34;incremental_indexing&#34;,&#34;value_huffman&#34;:true},{&#34;re…</code> | — |
| <code>h2.s2c.frames[6]</code> | 协议字段 | <code>{&#34;complete_ns&#34;:137023000,&#34;data_length&#34;:16,&#34;end_offset&#34;:216,&#34;first_seen_ns&#34;:137023000,&#34;flags&#34;:1,&#34;length&#34;:16,&#34;start_offset&#34;:191,&#34;stream_id&#34;:3,&#34;type&#34;:&#34;DATA&#34;}</code> | — |
| <code>h2.s2c.stream_interleave_runs[1]</code> | 协议字段 | <code>{&#34;frames&#34;:2,&#34;stream_id&#34;:3}</code> | — |
| <code>h2.s2c.unique_stream_count</code> | 协议字段 | <code>2</code> | <code>1</code> |
| <code>h2.stream_interleave_runs[1]</code> | 协议字段 | <code>{&#34;frames&#34;:3,&#34;stream_id&#34;:3}</code> | — |
| <code>h2.unique_stream_count</code> | 协议字段 | <code>2</code> | <code>1</code> |

## HTTP/2 帧时序与 ACK 延迟

| 字段 | 类型 | chrome.profile.json | ctls.profile.json |
| --- | --- | --- | --- |
| <code>h2.acknowledgments[0].delay_ns</code> | 时序 / 形态 | <code>21931000</code> | <code>36702000</code> |
| <code>h2.c2s.frames[3].complete_ns</code> | 时序 / 形态 | <code>59696000</code> | <code>70741000</code> |
| <code>h2.c2s.frames[3].first_seen_ns</code> | 时序 / 形态 | <code>59696000</code> | <code>70741000</code> |
| <code>h2.s2c.frames[0].complete_ns</code> | 时序 / 形态 | <code>58026000</code> | <code>70545000</code> |
| <code>h2.s2c.frames[0].first_seen_ns</code> | 时序 / 形态 | <code>58026000</code> | <code>70545000</code> |
| <code>h2.s2c.frames[1].complete_ns</code> | 时序 / 形态 | <code>58026000</code> | <code>70545000</code> |
| <code>h2.s2c.frames[1].first_seen_ns</code> | 时序 / 形态 | <code>58026000</code> | <code>70545000</code> |
| <code>h2.s2c.frames[2].complete_ns</code> | 时序 / 形态 | <code>58026000</code> | <code>70545000</code> |
| <code>h2.s2c.frames[2].first_seen_ns</code> | 时序 / 形态 | <code>58026000</code> | <code>70545000</code> |
| <code>h2.s2c.frames[3].complete_ns</code> | 时序 / 形态 | <code>58026000</code> | <code>70545000</code> |
| <code>h2.s2c.frames[3].first_seen_ns</code> | 时序 / 形态 | <code>58026000</code> | <code>70545000</code> |
| <code>h2.s2c.frames[4].complete_ns</code> | 时序 / 形态 | <code>58026000</code> | <code>70545000</code> |
| <code>h2.s2c.frames[4].first_seen_ns</code> | 时序 / 形态 | <code>58026000</code> | <code>70545000</code> |

## QUIC 与 HTTP/3

缺少可比较的数据。

## 探针响应

缺少可比较的数据。
