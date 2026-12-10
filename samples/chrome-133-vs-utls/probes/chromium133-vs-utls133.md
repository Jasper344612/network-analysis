# TLS / HTTP/2 / QUIC / HTTP/3 差分

对比模式为 <code>full</code>。

共 315 处差异。协议字段 315，时序与流量形态 0，可见性 0。计数按 c2s / s2c 显示。

时间测量容差为 5 ms。字节数和计数按实际值比较。

| 覆盖 | probes-chromium133/profile.json | probes-utls133/profile.json |
| --- | --- | --- |
| TLS Records | — | — |
| TLS 解密状态 | — | — |
| TCP 读块 | — | — |
| HTTP/2 Frames | — | — |
| 已映射时间的 HTTP/2 帧 | — | — |
| HTTP/2 ACK 配对 | 0 | 0 |
| 探针 | 16 | 16 |

## TLS、HTTP/2 与 QUIC 指纹

| 指纹 | probes-chromium133/profile.json | probes-utls133/profile.json |
| --- | --- | --- |
| JA3 字符串 | — | — |
| JA3 MD5 | — | — |
| JA4 | — | — |
| JA4S | — | — |
| QUIC JA4 | — | — |
| Akamai HTTP/2 | — | — |

缺少可比较的数据。

## TLS 握手、Record 与解密可见性

缺少可比较的数据。

## 读块分片、握手里程碑与关闭时间线

缺少可比较的数据。

## 流量形态与到达间隔

缺少可比较的数据。

## HTTP/2 帧、SETTINGS 与 HPACK

缺少可比较的数据。

## HTTP/2 帧时序与 ACK 延迟

缺少可比较的数据。

## QUIC 与 HTTP/3

缺少可比较的数据。

## 探针响应

| 字段 | 类型 | probes-chromium133/profile.json | probes-utls133/profile.json |
| --- | --- | --- | --- |
| <code>probes[client:bad_record_mac_alert].records[0].end_offset</code> | 协议字段 | <code>1783</code> | <code>1815</code> |
| <code>probes[client:bad_record_mac_alert].records[0].length</code> | 协议字段 | <code>1778</code> | <code>1810</code> |
| <code>probes[client:cert_expired].alerts[0].code</code> | 协议字段 | <code>46</code> | <code>42</code> |
| <code>probes[client:cert_expired].alerts[0].description</code> | 协议字段 | <code>certificate_unknown</code> | <code>bad_certificate</code> |
| <code>probes[client:cert_expired].close</code> | 协议字段 | <code>fin</code> | <code>rst</code> |
| <code>probes[client:cert_expired].error</code> | 协议字段 | <code>remote error: tls: unknown certificate</code> | <code>remote error: tls: bad certificate</code> |
| <code>probes[client:cert_expired].records[0].end_offset</code> | 协议字段 | <code>1783</code> | <code>1815</code> |
| <code>probes[client:cert_expired].records[0].length</code> | 协议字段 | <code>1778</code> | <code>1810</code> |
| <code>probes[client:cert_expired].records[1].end_offset</code> | 协议字段 | <code>1789</code> | <code>1821</code> |
| <code>probes[client:cert_expired].records[1].start_offset</code> | 协议字段 | <code>1783</code> | <code>1815</code> |
| <code>probes[client:cert_expired].records[2].alerts[0].code</code> | 协议字段 | <code>46</code> | <code>42</code> |
| <code>probes[client:cert_expired].records[2].alerts[0].description</code> | 协议字段 | <code>certificate_unknown</code> | <code>bad_certificate</code> |
| <code>probes[client:cert_expired].records[2].end_offset</code> | 协议字段 | <code>1813</code> | <code>1845</code> |
| <code>probes[client:cert_expired].records[2].start_offset</code> | 协议字段 | <code>1789</code> | <code>1821</code> |
| <code>probes[client:cert_expired].tcp_end</code> | 协议字段 | <code>fin</code> | <code>rst</code> |
| <code>probes[client:cert_unknown_ca].alerts[0].code</code> | 协议字段 | <code>46</code> | <code>42</code> |
| <code>probes[client:cert_unknown_ca].alerts[0].description</code> | 协议字段 | <code>certificate_unknown</code> | <code>bad_certificate</code> |
| <code>probes[client:cert_unknown_ca].close</code> | 协议字段 | <code>fin</code> | <code>rst</code> |
| <code>probes[client:cert_unknown_ca].error</code> | 协议字段 | <code>remote error: tls: unknown certificate</code> | <code>remote error: tls: bad certificate</code> |
| <code>probes[client:cert_unknown_ca].records[0].end_offset</code> | 协议字段 | <code>1751</code> | <code>1719</code> |
| <code>probes[client:cert_unknown_ca].records[0].length</code> | 协议字段 | <code>1746</code> | <code>1714</code> |
| <code>probes[client:cert_unknown_ca].records[1].end_offset</code> | 协议字段 | <code>1757</code> | <code>1725</code> |
| <code>probes[client:cert_unknown_ca].records[1].start_offset</code> | 协议字段 | <code>1751</code> | <code>1719</code> |
| <code>probes[client:cert_unknown_ca].records[2].alerts[0].code</code> | 协议字段 | <code>46</code> | <code>42</code> |
| <code>probes[client:cert_unknown_ca].records[2].alerts[0].description</code> | 协议字段 | <code>certificate_unknown</code> | <code>bad_certificate</code> |
| <code>probes[client:cert_unknown_ca].records[2].end_offset</code> | 协议字段 | <code>1781</code> | <code>1749</code> |
| <code>probes[client:cert_unknown_ca].records[2].start_offset</code> | 协议字段 | <code>1757</code> | <code>1725</code> |
| <code>probes[client:cert_unknown_ca].tcp_end</code> | 协议字段 | <code>fin</code> | <code>rst</code> |
| <code>probes[client:cert_wrong_san].alerts[0].code</code> | 协议字段 | <code>46</code> | <code>42</code> |
| <code>probes[client:cert_wrong_san].alerts[0].description</code> | 协议字段 | <code>certificate_unknown</code> | <code>bad_certificate</code> |
| <code>probes[client:cert_wrong_san].close</code> | 协议字段 | <code>fin</code> | <code>rst</code> |
| <code>probes[client:cert_wrong_san].error</code> | 协议字段 | <code>remote error: tls: unknown certificate</code> | <code>remote error: tls: bad certificate</code> |
| <code>probes[client:cert_wrong_san].records[2].alerts[0].code</code> | 协议字段 | <code>46</code> | <code>42</code> |
| <code>probes[client:cert_wrong_san].records[2].alerts[0].description</code> | 协议字段 | <code>certificate_unknown</code> | <code>bad_certificate</code> |
| <code>probes[client:cert_wrong_san].tcp_end</code> | 协议字段 | <code>fin</code> | <code>rst</code> |
| <code>probes[client:corrupted_server_ciphertext].h2.peer_settings[0].end_offset</code> | 协议字段 | <code>63</code> | <code>57</code> |
| <code>probes[client:corrupted_server_ciphertext].h2.peer_settings[0].grease_settings[0]</code> | 协议字段 | <code>{&#34;id&#34;:0,&#34;name&#34;:&#34;&#34;,&#34;slot&#34;:4,&#34;value&#34;:0}</code> | — |
| <code>probes[client:corrupted_server_ciphertext].h2.peer_settings[0].has_grease_setting</code> | 协议字段 | <code>true</code> | — |
| <code>probes[client:corrupted_server_ciphertext].h2.peer_settings[0].length</code> | 协议字段 | <code>30</code> | <code>24</code> |
| <code>probes[client:corrupted_server_ciphertext].h2.peer_settings[0].settings[0].id</code> | 协议字段 | <code>1</code> | <code>2</code> |
| <code>probes[client:corrupted_server_ciphertext].h2.peer_settings[0].settings[0].name</code> | 协议字段 | <code>HEADER_TABLE_SIZE</code> | <code>ENABLE_PUSH</code> |
| <code>probes[client:corrupted_server_ciphertext].h2.peer_settings[0].settings[0].value</code> | 协议字段 | <code>65536</code> | <code>0</code> |
| <code>probes[client:corrupted_server_ciphertext].h2.peer_settings[0].settings[1].id</code> | 协议字段 | <code>2</code> | <code>4</code> |
| <code>probes[client:corrupted_server_ciphertext].h2.peer_settings[0].settings[1].name</code> | 协议字段 | <code>ENABLE_PUSH</code> | <code>INITIAL_WINDOW_SIZE</code> |
| <code>probes[client:corrupted_server_ciphertext].h2.peer_settings[0].settings[1].value</code> | 协议字段 | <code>0</code> | <code>4194304</code> |
| <code>probes[client:corrupted_server_ciphertext].h2.peer_settings[0].settings[2].id</code> | 协议字段 | <code>4</code> | <code>5</code> |
| <code>probes[client:corrupted_server_ciphertext].h2.peer_settings[0].settings[2].name</code> | 协议字段 | <code>INITIAL_WINDOW_SIZE</code> | <code>MAX_FRAME_SIZE</code> |
| <code>probes[client:corrupted_server_ciphertext].h2.peer_settings[0].settings[2].value</code> | 协议字段 | <code>6291456</code> | <code>1048576</code> |
| <code>probes[client:corrupted_server_ciphertext].h2.peer_settings[0].settings[3].value</code> | 协议字段 | <code>262144</code> | <code>10485760</code> |
| <code>probes[client:corrupted_server_ciphertext].records[0].end_offset</code> | 协议字段 | <code>1751</code> | <code>1719</code> |
| <code>probes[client:corrupted_server_ciphertext].records[0].length</code> | 协议字段 | <code>1746</code> | <code>1714</code> |
| <code>probes[client:corrupted_server_ciphertext].records[1].end_offset</code> | 协议字段 | <code>1757</code> | <code>1725</code> |
| <code>probes[client:corrupted_server_ciphertext].records[1].start_offset</code> | 协议字段 | <code>1751</code> | <code>1719</code> |
| <code>probes[client:corrupted_server_ciphertext].records[2].end_offset</code> | 协议字段 | <code>1815</code> | <code>1783</code> |
| <code>probes[client:corrupted_server_ciphertext].records[2].start_offset</code> | 协议字段 | <code>1757</code> | <code>1725</code> |
| <code>probes[client:corrupted_server_ciphertext].records[3].end_offset</code> | 协议字段 | <code>1913</code> | <code>1875</code> |
| <code>probes[client:corrupted_server_ciphertext].records[3].length</code> | 协议字段 | <code>93</code> | <code>87</code> |
| <code>probes[client:corrupted_server_ciphertext].records[3].start_offset</code> | 协议字段 | <code>1815</code> | <code>1783</code> |
| <code>probes[client:corrupted_server_ciphertext].records[4].end_offset</code> | 协议字段 | <code>1937</code> | <code>1899</code> |
| <code>probes[client:corrupted_server_ciphertext].records[4].start_offset</code> | 协议字段 | <code>1913</code> | <code>1875</code> |
| <code>probes[client:h2_server_goaway_no_error].alerts[0]</code> | 协议字段 | — | <code>{&#34;code&#34;:0,&#34;description&#34;:&#34;close_notify&#34;,&#34;level&#34;:1,&#34;level_name&#34;:&#34;warning&#34;}</code> |
| <code>probes[client:h2_server_goaway_no_error].close</code> | 协议字段 | <code>fin</code> | <code>close_notify</code> |
| <code>probes[client:h2_server_goaway_no_error].h2.peer_errors[0]</code> | 协议字段 | — | <code>{&#34;code&#34;:8,&#34;name&#34;:&#34;CANCEL&#34;,&#34;stream_id&#34;:1,&#34;type&#34;:&#34;RST_STREAM&#34;}</code> |
| <code>probes[client:h2_server_goaway_no_error].h2.peer_headers</code> | 协议字段 | — | <code>1</code> |
| <code>probes[client:h2_server_goaway_no_error].h2.peer_settings[0].end_offset</code> | 协议字段 | <code>63</code> | <code>57</code> |
| <code>probes[client:h2_server_goaway_no_error].h2.peer_settings[0].grease_settings[0]</code> | 协议字段 | <code>{&#34;id&#34;:0,&#34;name&#34;:&#34;&#34;,&#34;slot&#34;:4,&#34;value&#34;:0}</code> | — |
| <code>probes[client:h2_server_goaway_no_error].h2.peer_settings[0].has_grease_setting</code> | 协议字段 | <code>true</code> | — |
| <code>probes[client:h2_server_goaway_no_error].h2.peer_settings[0].length</code> | 协议字段 | <code>30</code> | <code>24</code> |
| <code>probes[client:h2_server_goaway_no_error].h2.peer_settings[0].settings[0].id</code> | 协议字段 | <code>1</code> | <code>2</code> |
| <code>probes[client:h2_server_goaway_no_error].h2.peer_settings[0].settings[0].name</code> | 协议字段 | <code>HEADER_TABLE_SIZE</code> | <code>ENABLE_PUSH</code> |
| <code>probes[client:h2_server_goaway_no_error].h2.peer_settings[0].settings[0].value</code> | 协议字段 | <code>65536</code> | <code>0</code> |
| <code>probes[client:h2_server_goaway_no_error].h2.peer_settings[0].settings[1].id</code> | 协议字段 | <code>2</code> | <code>4</code> |
| <code>probes[client:h2_server_goaway_no_error].h2.peer_settings[0].settings[1].name</code> | 协议字段 | <code>ENABLE_PUSH</code> | <code>INITIAL_WINDOW_SIZE</code> |
| <code>probes[client:h2_server_goaway_no_error].h2.peer_settings[0].settings[1].value</code> | 协议字段 | <code>0</code> | <code>4194304</code> |
| <code>probes[client:h2_server_goaway_no_error].h2.peer_settings[0].settings[2].id</code> | 协议字段 | <code>4</code> | <code>5</code> |
| <code>probes[client:h2_server_goaway_no_error].h2.peer_settings[0].settings[2].name</code> | 协议字段 | <code>INITIAL_WINDOW_SIZE</code> | <code>MAX_FRAME_SIZE</code> |
| <code>probes[client:h2_server_goaway_no_error].h2.peer_settings[0].settings[2].value</code> | 协议字段 | <code>6291456</code> | <code>1048576</code> |
| <code>probes[client:h2_server_goaway_no_error].h2.peer_settings[0].settings[3].value</code> | 协议字段 | <code>262144</code> | <code>10485760</code> |
| <code>probes[client:h2_server_goaway_no_error].records[0].end_offset</code> | 协议字段 | <code>1815</code> | <code>1751</code> |
| <code>probes[client:h2_server_goaway_no_error].records[0].length</code> | 协议字段 | <code>1810</code> | <code>1746</code> |
| <code>probes[client:h2_server_goaway_no_error].records[1].end_offset</code> | 协议字段 | <code>1821</code> | <code>1757</code> |
| <code>probes[client:h2_server_goaway_no_error].records[1].start_offset</code> | 协议字段 | <code>1815</code> | <code>1751</code> |
| <code>probes[client:h2_server_goaway_no_error].records[2].end_offset</code> | 协议字段 | <code>1879</code> | <code>1815</code> |
| <code>probes[client:h2_server_goaway_no_error].records[2].start_offset</code> | 协议字段 | <code>1821</code> | <code>1757</code> |
| <code>probes[client:h2_server_goaway_no_error].records[3].end_offset</code> | 协议字段 | <code>1977</code> | <code>1907</code> |
| <code>probes[client:h2_server_goaway_no_error].records[3].length</code> | 协议字段 | <code>93</code> | <code>87</code> |
| <code>probes[client:h2_server_goaway_no_error].records[3].start_offset</code> | 协议字段 | <code>1879</code> | <code>1815</code> |
| <code>probes[client:h2_server_goaway_no_error].records[4].end_offset</code> | 协议字段 | <code>2008</code> | <code>2399</code> |
| <code>probes[client:h2_server_goaway_no_error].records[4].length</code> | 协议字段 | <code>26</code> | <code>487</code> |
| <code>probes[client:h2_server_goaway_no_error].records[4].start_offset</code> | 协议字段 | <code>1977</code> | <code>1907</code> |
| <code>probes[client:h2_server_goaway_no_error].records[5]</code> | 协议字段 | — | <code>{&#34;end_offset&#34;:2430,&#34;epoch&#34;:&#34;application&#34;,&#34;inner_type&#34;:&#34;application_data&#34;,&#34;length&#34;:26,&#34;start_offset&#34;:2399,&#34;type&#34;:&#34;application_data&#34;,&#34;version&#34;:771}</code> |
| <code>probes[client:h2_server_goaway_no_error].records[6]</code> | 协议字段 | — | <code>{&#34;end_offset&#34;:2465,&#34;epoch&#34;:&#34;application&#34;,&#34;inner_type&#34;:&#34;application_data&#34;,&#34;length&#34;:30,&#34;start_offset&#34;:2430,&#34;type&#34;:&#34;application_data&#34;,&#34;version&#34;:771}</code> |
| <code>probes[client:h2_server_goaway_no_error].records[7]</code> | 协议字段 | — | <code>{&#34;alerts&#34;:[{&#34;code&#34;:0,&#34;description&#34;:&#34;close_notify&#34;,&#34;level&#34;:1,&#34;level_name&#34;:&#34;warning&#34;}],&#34;end_offset&#34;:2489,&#34;epoch&#34;:&#34;application&#34;,&#34;inner_type&#34;:&#34;alert&#34;,&#34;length&#34;:19,&#34;start_offset&#34;:2465,&#34;type&#34;:&#34;application_data&#34;,&#34;version&#34;:771}</code> |
| <code>probes[client:h2_server_invalid_settings].alerts[0]</code> | 协议字段 | — | <code>{&#34;code&#34;:0,&#34;description&#34;:&#34;close_notify&#34;,&#34;level&#34;:1,&#34;level_name&#34;:&#34;warning&#34;}</code> |
| <code>probes[client:h2_server_invalid_settings].close</code> | 协议字段 | <code>timeout</code> | <code>close_notify</code> |
| <code>probes[client:h2_server_invalid_settings].h2.peer_headers</code> | 协议字段 | <code>1</code> | — |
| <code>probes[client:h2_server_invalid_settings].h2.peer_settings[0].end_offset</code> | 协议字段 | <code>63</code> | <code>57</code> |
| <code>probes[client:h2_server_invalid_settings].h2.peer_settings[0].grease_settings[0]</code> | 协议字段 | <code>{&#34;id&#34;:0,&#34;name&#34;:&#34;&#34;,&#34;slot&#34;:4,&#34;value&#34;:0}</code> | — |
| <code>probes[client:h2_server_invalid_settings].h2.peer_settings[0].has_grease_setting</code> | 协议字段 | <code>true</code> | — |
| <code>probes[client:h2_server_invalid_settings].h2.peer_settings[0].length</code> | 协议字段 | <code>30</code> | <code>24</code> |
| <code>probes[client:h2_server_invalid_settings].h2.peer_settings[0].settings[0].id</code> | 协议字段 | <code>1</code> | <code>2</code> |
| <code>probes[client:h2_server_invalid_settings].h2.peer_settings[0].settings[0].name</code> | 协议字段 | <code>HEADER_TABLE_SIZE</code> | <code>ENABLE_PUSH</code> |
| <code>probes[client:h2_server_invalid_settings].h2.peer_settings[0].settings[0].value</code> | 协议字段 | <code>65536</code> | <code>0</code> |
| <code>probes[client:h2_server_invalid_settings].h2.peer_settings[0].settings[1].id</code> | 协议字段 | <code>2</code> | <code>4</code> |
| <code>probes[client:h2_server_invalid_settings].h2.peer_settings[0].settings[1].name</code> | 协议字段 | <code>ENABLE_PUSH</code> | <code>INITIAL_WINDOW_SIZE</code> |
| <code>probes[client:h2_server_invalid_settings].h2.peer_settings[0].settings[1].value</code> | 协议字段 | <code>0</code> | <code>4194304</code> |
| <code>probes[client:h2_server_invalid_settings].h2.peer_settings[0].settings[2].id</code> | 协议字段 | <code>4</code> | <code>5</code> |
| <code>probes[client:h2_server_invalid_settings].h2.peer_settings[0].settings[2].name</code> | 协议字段 | <code>INITIAL_WINDOW_SIZE</code> | <code>MAX_FRAME_SIZE</code> |
| <code>probes[client:h2_server_invalid_settings].h2.peer_settings[0].settings[2].value</code> | 协议字段 | <code>6291456</code> | <code>1048576</code> |
| <code>probes[client:h2_server_invalid_settings].h2.peer_settings[0].settings[3].value</code> | 协议字段 | <code>262144</code> | <code>10485760</code> |
| <code>probes[client:h2_server_invalid_settings].h2.peer_settings_ack</code> | 协议字段 | <code>1</code> | — |
| <code>probes[client:h2_server_invalid_settings].observation_timeout</code> | 协议字段 | <code>true</code> | <code>false</code> |
| <code>probes[client:h2_server_invalid_settings].records[0].end_offset</code> | 协议字段 | <code>1815</code> | <code>1783</code> |
| <code>probes[client:h2_server_invalid_settings].records[0].length</code> | 协议字段 | <code>1810</code> | <code>1778</code> |
| <code>probes[client:h2_server_invalid_settings].records[1].end_offset</code> | 协议字段 | <code>1821</code> | <code>1789</code> |
| <code>probes[client:h2_server_invalid_settings].records[1].start_offset</code> | 协议字段 | <code>1815</code> | <code>1783</code> |
| <code>probes[client:h2_server_invalid_settings].records[2].end_offset</code> | 协议字段 | <code>1879</code> | <code>1847</code> |
| <code>probes[client:h2_server_invalid_settings].records[2].start_offset</code> | 协议字段 | <code>1821</code> | <code>1789</code> |
| <code>probes[client:h2_server_invalid_settings].records[3].end_offset</code> | 协议字段 | <code>1977</code> | <code>1939</code> |
| <code>probes[client:h2_server_invalid_settings].records[3].length</code> | 协议字段 | <code>93</code> | <code>87</code> |
| <code>probes[client:h2_server_invalid_settings].records[3].start_offset</code> | 协议字段 | <code>1879</code> | <code>1847</code> |
| <code>probes[client:h2_server_invalid_settings].records[4].alerts[0]</code> | 协议字段 | — | <code>{&#34;code&#34;:0,&#34;description&#34;:&#34;close_notify&#34;,&#34;level&#34;:1,&#34;level_name&#34;:&#34;warning&#34;}</code> |
| <code>probes[client:h2_server_invalid_settings].records[4].end_offset</code> | 协议字段 | <code>2474</code> | <code>1963</code> |
| <code>probes[client:h2_server_invalid_settings].records[4].inner_type</code> | 协议字段 | <code>application_data</code> | <code>alert</code> |
| <code>probes[client:h2_server_invalid_settings].records[4].length</code> | 协议字段 | <code>492</code> | <code>19</code> |
| <code>probes[client:h2_server_invalid_settings].records[4].start_offset</code> | 协议字段 | <code>1977</code> | <code>1939</code> |
| <code>probes[client:h2_server_invalid_settings].records[5]</code> | 协议字段 | <code>{&#34;end_offset&#34;:2505,&#34;epoch&#34;:&#34;application&#34;,&#34;inner_type&#34;:&#34;application_data&#34;,&#34;length&#34;:26,&#34;start_offset&#34;:2474,&#34;type&#34;:&#34;application_data&#34;,&#34;version&#34;:771}</code> | — |
| <code>probes[client:h2_server_invalid_settings].tcp_end</code> | 协议字段 | <code>unobserved</code> | <code>fin</code> |
| <code>probes[client:h2_server_rst_stream_protocol_error].alerts[0]</code> | 协议字段 | — | <code>{&#34;code&#34;:0,&#34;description&#34;:&#34;close_notify&#34;,&#34;level&#34;:1,&#34;level_name&#34;:&#34;warning&#34;}</code> |
| <code>probes[client:h2_server_rst_stream_protocol_error].close</code> | 协议字段 | <code>timeout</code> | <code>close_notify</code> |
| <code>probes[client:h2_server_rst_stream_protocol_error].h2.peer_settings[0].end_offset</code> | 协议字段 | <code>63</code> | <code>57</code> |
| <code>probes[client:h2_server_rst_stream_protocol_error].h2.peer_settings[0].grease_settings[0]</code> | 协议字段 | <code>{&#34;id&#34;:0,&#34;name&#34;:&#34;&#34;,&#34;slot&#34;:4,&#34;value&#34;:0}</code> | — |
| <code>probes[client:h2_server_rst_stream_protocol_error].h2.peer_settings[0].has_grease_setting</code> | 协议字段 | <code>true</code> | — |
| <code>probes[client:h2_server_rst_stream_protocol_error].h2.peer_settings[0].length</code> | 协议字段 | <code>30</code> | <code>24</code> |
| <code>probes[client:h2_server_rst_stream_protocol_error].h2.peer_settings[0].settings[0].id</code> | 协议字段 | <code>1</code> | <code>2</code> |
| <code>probes[client:h2_server_rst_stream_protocol_error].h2.peer_settings[0].settings[0].name</code> | 协议字段 | <code>HEADER_TABLE_SIZE</code> | <code>ENABLE_PUSH</code> |
| <code>probes[client:h2_server_rst_stream_protocol_error].h2.peer_settings[0].settings[0].value</code> | 协议字段 | <code>65536</code> | <code>0</code> |
| <code>probes[client:h2_server_rst_stream_protocol_error].h2.peer_settings[0].settings[1].id</code> | 协议字段 | <code>2</code> | <code>4</code> |
| <code>probes[client:h2_server_rst_stream_protocol_error].h2.peer_settings[0].settings[1].name</code> | 协议字段 | <code>ENABLE_PUSH</code> | <code>INITIAL_WINDOW_SIZE</code> |
| <code>probes[client:h2_server_rst_stream_protocol_error].h2.peer_settings[0].settings[1].value</code> | 协议字段 | <code>0</code> | <code>4194304</code> |
| <code>probes[client:h2_server_rst_stream_protocol_error].h2.peer_settings[0].settings[2].id</code> | 协议字段 | <code>4</code> | <code>5</code> |
| <code>probes[client:h2_server_rst_stream_protocol_error].h2.peer_settings[0].settings[2].name</code> | 协议字段 | <code>INITIAL_WINDOW_SIZE</code> | <code>MAX_FRAME_SIZE</code> |
| <code>probes[client:h2_server_rst_stream_protocol_error].h2.peer_settings[0].settings[2].value</code> | 协议字段 | <code>6291456</code> | <code>1048576</code> |
| <code>probes[client:h2_server_rst_stream_protocol_error].h2.peer_settings[0].settings[3].value</code> | 协议字段 | <code>262144</code> | <code>10485760</code> |
| <code>probes[client:h2_server_rst_stream_protocol_error].observation_timeout</code> | 协议字段 | <code>true</code> | <code>false</code> |
| <code>probes[client:h2_server_rst_stream_protocol_error].records[3].end_offset</code> | 协议字段 | <code>1913</code> | <code>1907</code> |
| <code>probes[client:h2_server_rst_stream_protocol_error].records[3].length</code> | 协议字段 | <code>93</code> | <code>87</code> |
| <code>probes[client:h2_server_rst_stream_protocol_error].records[4].end_offset</code> | 协议字段 | <code>1944</code> | <code>2399</code> |
| <code>probes[client:h2_server_rst_stream_protocol_error].records[4].length</code> | 协议字段 | <code>26</code> | <code>487</code> |
| <code>probes[client:h2_server_rst_stream_protocol_error].records[4].start_offset</code> | 协议字段 | <code>1913</code> | <code>1907</code> |
| <code>probes[client:h2_server_rst_stream_protocol_error].records[5].end_offset</code> | 协议字段 | <code>2441</code> | <code>2430</code> |
| <code>probes[client:h2_server_rst_stream_protocol_error].records[5].length</code> | 协议字段 | <code>492</code> | <code>26</code> |
| <code>probes[client:h2_server_rst_stream_protocol_error].records[5].start_offset</code> | 协议字段 | <code>1944</code> | <code>2399</code> |
| <code>probes[client:h2_server_rst_stream_protocol_error].records[6]</code> | 协议字段 | — | <code>{&#34;alerts&#34;:[{&#34;code&#34;:0,&#34;description&#34;:&#34;close_notify&#34;,&#34;level&#34;:1,&#34;level_name&#34;:&#34;warning&#34;}],&#34;end_offset&#34;:2454,&#34;epoch&#34;:&#34;application&#34;,&#34;inner_type&#34;:&#34;alert&#34;,&#34;length&#34;:19,&#34;start_offset&#34;:2430,&#34;type&#34;:&#34;application_data&#34;,&#34;version&#34;:771}</code> |
| <code>probes[client:h2_server_rst_stream_protocol_error].tcp_end</code> | 协议字段 | <code>unobserved</code> | <code>fin</code> |
| <code>probes[client:h2_server_unsolicited_ping_ack].close</code> | 协议字段 | <code>rst</code> | <code>timeout</code> |
| <code>probes[client:h2_server_unsolicited_ping_ack].h2.peer_errors[0]</code> | 协议字段 | <code>{&#34;code&#34;:1,&#34;debug_data&#34;:&#34;VW5leHBlY3RlZCBQSU5HIEFDSy4=&#34;,&#34;last_stream_id&#34;:0,&#34;name&#34;:&#34;PROTOCOL_ERROR&#34;,&#34;stream_id&#34;:0,&#34;type&#34;:&#34;GOAWAY&#34;}</code> | — |
| <code>probes[client:h2_server_unsolicited_ping_ack].h2.peer_headers</code> | 协议字段 | — | <code>1</code> |
| <code>probes[client:h2_server_unsolicited_ping_ack].h2.peer_settings[0].end_offset</code> | 协议字段 | <code>63</code> | <code>57</code> |
| <code>probes[client:h2_server_unsolicited_ping_ack].h2.peer_settings[0].grease_settings[0]</code> | 协议字段 | <code>{&#34;id&#34;:0,&#34;name&#34;:&#34;&#34;,&#34;slot&#34;:4,&#34;value&#34;:0}</code> | — |
| <code>probes[client:h2_server_unsolicited_ping_ack].h2.peer_settings[0].has_grease_setting</code> | 协议字段 | <code>true</code> | — |
| <code>probes[client:h2_server_unsolicited_ping_ack].h2.peer_settings[0].length</code> | 协议字段 | <code>30</code> | <code>24</code> |
| <code>probes[client:h2_server_unsolicited_ping_ack].h2.peer_settings[0].settings[0].id</code> | 协议字段 | <code>1</code> | <code>2</code> |
| <code>probes[client:h2_server_unsolicited_ping_ack].h2.peer_settings[0].settings[0].name</code> | 协议字段 | <code>HEADER_TABLE_SIZE</code> | <code>ENABLE_PUSH</code> |
| <code>probes[client:h2_server_unsolicited_ping_ack].h2.peer_settings[0].settings[0].value</code> | 协议字段 | <code>65536</code> | <code>0</code> |
| <code>probes[client:h2_server_unsolicited_ping_ack].h2.peer_settings[0].settings[1].id</code> | 协议字段 | <code>2</code> | <code>4</code> |
| <code>probes[client:h2_server_unsolicited_ping_ack].h2.peer_settings[0].settings[1].name</code> | 协议字段 | <code>ENABLE_PUSH</code> | <code>INITIAL_WINDOW_SIZE</code> |
| <code>probes[client:h2_server_unsolicited_ping_ack].h2.peer_settings[0].settings[1].value</code> | 协议字段 | <code>0</code> | <code>4194304</code> |
| <code>probes[client:h2_server_unsolicited_ping_ack].h2.peer_settings[0].settings[2].id</code> | 协议字段 | <code>4</code> | <code>5</code> |
| <code>probes[client:h2_server_unsolicited_ping_ack].h2.peer_settings[0].settings[2].name</code> | 协议字段 | <code>INITIAL_WINDOW_SIZE</code> | <code>MAX_FRAME_SIZE</code> |
| <code>probes[client:h2_server_unsolicited_ping_ack].h2.peer_settings[0].settings[2].value</code> | 协议字段 | <code>6291456</code> | <code>1048576</code> |
| <code>probes[client:h2_server_unsolicited_ping_ack].h2.peer_settings[0].settings[3].value</code> | 协议字段 | <code>262144</code> | <code>10485760</code> |
| <code>probes[client:h2_server_unsolicited_ping_ack].observation_timeout</code> | 协议字段 | <code>false</code> | <code>true</code> |
| <code>probes[client:h2_server_unsolicited_ping_ack].records[0].end_offset</code> | 协议字段 | <code>1719</code> | <code>1783</code> |
| <code>probes[client:h2_server_unsolicited_ping_ack].records[0].length</code> | 协议字段 | <code>1714</code> | <code>1778</code> |
| <code>probes[client:h2_server_unsolicited_ping_ack].records[1].end_offset</code> | 协议字段 | <code>1725</code> | <code>1789</code> |
| <code>probes[client:h2_server_unsolicited_ping_ack].records[1].start_offset</code> | 协议字段 | <code>1719</code> | <code>1783</code> |
| <code>probes[client:h2_server_unsolicited_ping_ack].records[2].end_offset</code> | 协议字段 | <code>1783</code> | <code>1847</code> |
| <code>probes[client:h2_server_unsolicited_ping_ack].records[2].start_offset</code> | 协议字段 | <code>1725</code> | <code>1789</code> |
| <code>probes[client:h2_server_unsolicited_ping_ack].records[3].end_offset</code> | 协议字段 | <code>1881</code> | <code>1939</code> |
| <code>probes[client:h2_server_unsolicited_ping_ack].records[3].length</code> | 协议字段 | <code>93</code> | <code>87</code> |
| <code>probes[client:h2_server_unsolicited_ping_ack].records[3].start_offset</code> | 协议字段 | <code>1783</code> | <code>1847</code> |
| <code>probes[client:h2_server_unsolicited_ping_ack].records[4].end_offset</code> | 协议字段 | <code>1912</code> | <code>2431</code> |
| <code>probes[client:h2_server_unsolicited_ping_ack].records[4].length</code> | 协议字段 | <code>26</code> | <code>487</code> |
| <code>probes[client:h2_server_unsolicited_ping_ack].records[4].start_offset</code> | 协议字段 | <code>1881</code> | <code>1939</code> |
| <code>probes[client:h2_server_unsolicited_ping_ack].records[5].end_offset</code> | 协议字段 | <code>1971</code> | <code>2462</code> |
| <code>probes[client:h2_server_unsolicited_ping_ack].records[5].length</code> | 协议字段 | <code>54</code> | <code>26</code> |
| <code>probes[client:h2_server_unsolicited_ping_ack].records[5].start_offset</code> | 协议字段 | <code>1912</code> | <code>2431</code> |
| <code>probes[client:h2_server_unsolicited_ping_ack].tcp_end</code> | 协议字段 | <code>rst</code> | <code>unobserved</code> |
| <code>probes[client:h2_server_zero_window_update].alerts[0]</code> | 协议字段 | — | <code>{&#34;code&#34;:0,&#34;description&#34;:&#34;close_notify&#34;,&#34;level&#34;:1,&#34;level_name&#34;:&#34;warning&#34;}</code> |
| <code>probes[client:h2_server_zero_window_update].close</code> | 协议字段 | <code>fin</code> | <code>close_notify</code> |
| <code>probes[client:h2_server_zero_window_update].h2.peer_errors[0]</code> | 协议字段 | <code>{&#34;code&#34;:1,&#34;debug_data&#34;:&#34;UmVjZWl2ZWQgV0lORE9XX1VQREFURSB3aXRoIGFuIGludmFsaWQgZGVsdGFfd2luZG93X3NpemUgMA==&#34;,&#34;last_stream_id&#34;:0,&#34;name&#34;:&#34;PROTOCOL_ERROR&#34;,&#34;stream_id&#34;:0,&#34;type&#34;:&#34;GOAWAY&#34;}</code> | — |
| <code>probes[client:h2_server_zero_window_update].h2.peer_headers</code> | 协议字段 | — | <code>1</code> |
| <code>probes[client:h2_server_zero_window_update].h2.peer_settings[0].end_offset</code> | 协议字段 | <code>63</code> | <code>57</code> |
| <code>probes[client:h2_server_zero_window_update].h2.peer_settings[0].grease_settings[0]</code> | 协议字段 | <code>{&#34;id&#34;:0,&#34;name&#34;:&#34;&#34;,&#34;slot&#34;:4,&#34;value&#34;:0}</code> | — |
| <code>probes[client:h2_server_zero_window_update].h2.peer_settings[0].has_grease_setting</code> | 协议字段 | <code>true</code> | — |
| <code>probes[client:h2_server_zero_window_update].h2.peer_settings[0].length</code> | 协议字段 | <code>30</code> | <code>24</code> |
| <code>probes[client:h2_server_zero_window_update].h2.peer_settings[0].settings[0].id</code> | 协议字段 | <code>1</code> | <code>2</code> |
| <code>probes[client:h2_server_zero_window_update].h2.peer_settings[0].settings[0].name</code> | 协议字段 | <code>HEADER_TABLE_SIZE</code> | <code>ENABLE_PUSH</code> |
| <code>probes[client:h2_server_zero_window_update].h2.peer_settings[0].settings[0].value</code> | 协议字段 | <code>65536</code> | <code>0</code> |
| <code>probes[client:h2_server_zero_window_update].h2.peer_settings[0].settings[1].id</code> | 协议字段 | <code>2</code> | <code>4</code> |
| <code>probes[client:h2_server_zero_window_update].h2.peer_settings[0].settings[1].name</code> | 协议字段 | <code>ENABLE_PUSH</code> | <code>INITIAL_WINDOW_SIZE</code> |
| <code>probes[client:h2_server_zero_window_update].h2.peer_settings[0].settings[1].value</code> | 协议字段 | <code>0</code> | <code>4194304</code> |
| <code>probes[client:h2_server_zero_window_update].h2.peer_settings[0].settings[2].id</code> | 协议字段 | <code>4</code> | <code>5</code> |
| <code>probes[client:h2_server_zero_window_update].h2.peer_settings[0].settings[2].name</code> | 协议字段 | <code>INITIAL_WINDOW_SIZE</code> | <code>MAX_FRAME_SIZE</code> |
| <code>probes[client:h2_server_zero_window_update].h2.peer_settings[0].settings[2].value</code> | 协议字段 | <code>6291456</code> | <code>1048576</code> |
| <code>probes[client:h2_server_zero_window_update].h2.peer_settings[0].settings[3].value</code> | 协议字段 | <code>262144</code> | <code>10485760</code> |
| <code>probes[client:h2_server_zero_window_update].records[0].end_offset</code> | 协议字段 | <code>1751</code> | <code>1815</code> |
| <code>probes[client:h2_server_zero_window_update].records[0].length</code> | 协议字段 | <code>1746</code> | <code>1810</code> |
| <code>probes[client:h2_server_zero_window_update].records[1].end_offset</code> | 协议字段 | <code>1757</code> | <code>1821</code> |
| <code>probes[client:h2_server_zero_window_update].records[1].start_offset</code> | 协议字段 | <code>1751</code> | <code>1815</code> |
| <code>probes[client:h2_server_zero_window_update].records[2].end_offset</code> | 协议字段 | <code>1815</code> | <code>1879</code> |
| <code>probes[client:h2_server_zero_window_update].records[2].start_offset</code> | 协议字段 | <code>1757</code> | <code>1821</code> |
| <code>probes[client:h2_server_zero_window_update].records[3].end_offset</code> | 协议字段 | <code>1913</code> | <code>1971</code> |
| <code>probes[client:h2_server_zero_window_update].records[3].length</code> | 协议字段 | <code>93</code> | <code>87</code> |
| <code>probes[client:h2_server_zero_window_update].records[3].start_offset</code> | 协议字段 | <code>1815</code> | <code>1879</code> |
| <code>probes[client:h2_server_zero_window_update].records[4].end_offset</code> | 协议字段 | <code>1944</code> | <code>2463</code> |
| <code>probes[client:h2_server_zero_window_update].records[4].length</code> | 协议字段 | <code>26</code> | <code>487</code> |
| <code>probes[client:h2_server_zero_window_update].records[4].start_offset</code> | 协议字段 | <code>1913</code> | <code>1971</code> |
| <code>probes[client:h2_server_zero_window_update].records[5].end_offset</code> | 协议字段 | <code>2041</code> | <code>2494</code> |
| <code>probes[client:h2_server_zero_window_update].records[5].length</code> | 协议字段 | <code>92</code> | <code>26</code> |
| <code>probes[client:h2_server_zero_window_update].records[5].start_offset</code> | 协议字段 | <code>1944</code> | <code>2463</code> |
| <code>probes[client:h2_server_zero_window_update].records[6]</code> | 协议字段 | — | <code>{&#34;alerts&#34;:[{&#34;code&#34;:0,&#34;description&#34;:&#34;close_notify&#34;,&#34;level&#34;:1,&#34;level_name&#34;:&#34;warning&#34;}],&#34;end_offset&#34;:2518,&#34;epoch&#34;:&#34;application&#34;,&#34;inner_type&#34;:&#34;alert&#34;,&#34;length&#34;:19,&#34;start_offset&#34;:2494,&#34;type&#34;:&#34;application_data&#34;,&#34;version&#34;:771}</code> |
| <code>probes[client:invalid_server_hello].alerts[0].code</code> | 协议字段 | <code>50</code> | <code>10</code> |
| <code>probes[client:invalid_server_hello].alerts[0].description</code> | 协议字段 | <code>decode_error</code> | <code>unexpected_message</code> |
| <code>probes[client:invalid_server_hello].records[0].end_offset</code> | 协议字段 | <code>1815</code> | <code>1783</code> |
| <code>probes[client:invalid_server_hello].records[0].length</code> | 协议字段 | <code>1810</code> | <code>1778</code> |
| <code>probes[client:invalid_server_hello].records[1].alerts[0].code</code> | 协议字段 | <code>50</code> | <code>10</code> |
| <code>probes[client:invalid_server_hello].records[1].alerts[0].description</code> | 协议字段 | <code>decode_error</code> | <code>unexpected_message</code> |
| <code>probes[client:invalid_server_hello].records[1].end_offset</code> | 协议字段 | <code>1822</code> | <code>1790</code> |
| <code>probes[client:invalid_server_hello].records[1].start_offset</code> | 协议字段 | <code>1815</code> | <code>1783</code> |
| <code>probes[client:key_update_request].h2.peer_settings[0].end_offset</code> | 协议字段 | <code>63</code> | <code>57</code> |
| <code>probes[client:key_update_request].h2.peer_settings[0].grease_settings[0]</code> | 协议字段 | <code>{&#34;id&#34;:0,&#34;name&#34;:&#34;&#34;,&#34;slot&#34;:4,&#34;value&#34;:0}</code> | — |
| <code>probes[client:key_update_request].h2.peer_settings[0].has_grease_setting</code> | 协议字段 | <code>true</code> | — |
| <code>probes[client:key_update_request].h2.peer_settings[0].length</code> | 协议字段 | <code>30</code> | <code>24</code> |
| <code>probes[client:key_update_request].h2.peer_settings[0].settings[0].id</code> | 协议字段 | <code>1</code> | <code>2</code> |
| <code>probes[client:key_update_request].h2.peer_settings[0].settings[0].name</code> | 协议字段 | <code>HEADER_TABLE_SIZE</code> | <code>ENABLE_PUSH</code> |
| <code>probes[client:key_update_request].h2.peer_settings[0].settings[0].value</code> | 协议字段 | <code>65536</code> | <code>0</code> |
| <code>probes[client:key_update_request].h2.peer_settings[0].settings[1].id</code> | 协议字段 | <code>2</code> | <code>4</code> |
| <code>probes[client:key_update_request].h2.peer_settings[0].settings[1].name</code> | 协议字段 | <code>ENABLE_PUSH</code> | <code>INITIAL_WINDOW_SIZE</code> |
| <code>probes[client:key_update_request].h2.peer_settings[0].settings[1].value</code> | 协议字段 | <code>0</code> | <code>4194304</code> |
| <code>probes[client:key_update_request].h2.peer_settings[0].settings[2].id</code> | 协议字段 | <code>4</code> | <code>5</code> |
| <code>probes[client:key_update_request].h2.peer_settings[0].settings[2].name</code> | 协议字段 | <code>INITIAL_WINDOW_SIZE</code> | <code>MAX_FRAME_SIZE</code> |
| <code>probes[client:key_update_request].h2.peer_settings[0].settings[2].value</code> | 协议字段 | <code>6291456</code> | <code>1048576</code> |
| <code>probes[client:key_update_request].h2.peer_settings[0].settings[3].value</code> | 协议字段 | <code>262144</code> | <code>10485760</code> |
| <code>probes[client:key_update_request].records[0].end_offset</code> | 协议字段 | <code>1783</code> | <code>1815</code> |
| <code>probes[client:key_update_request].records[0].length</code> | 协议字段 | <code>1778</code> | <code>1810</code> |
| <code>probes[client:key_update_request].records[1].end_offset</code> | 协议字段 | <code>1789</code> | <code>1821</code> |
| <code>probes[client:key_update_request].records[1].start_offset</code> | 协议字段 | <code>1783</code> | <code>1815</code> |
| <code>probes[client:key_update_request].records[2].end_offset</code> | 协议字段 | <code>1847</code> | <code>1879</code> |
| <code>probes[client:key_update_request].records[2].start_offset</code> | 协议字段 | <code>1789</code> | <code>1821</code> |
| <code>probes[client:key_update_request].records[3].end_offset</code> | 协议字段 | <code>1874</code> | <code>1971</code> |
| <code>probes[client:key_update_request].records[3].inner_type</code> | 协议字段 | <code>handshake</code> | <code>application_data</code> |
| <code>probes[client:key_update_request].records[3].length</code> | 协议字段 | <code>22</code> | <code>87</code> |
| <code>probes[client:key_update_request].records[3].start_offset</code> | 协议字段 | <code>1847</code> | <code>1879</code> |
| <code>probes[client:key_update_request].records[4].end_offset</code> | 协议字段 | <code>1972</code> | <code>2463</code> |
| <code>probes[client:key_update_request].records[4].length</code> | 协议字段 | <code>93</code> | <code>487</code> |
| <code>probes[client:key_update_request].records[4].start_offset</code> | 协议字段 | <code>1874</code> | <code>1971</code> |
| <code>probes[client:key_update_request].records[5].end_offset</code> | 协议字段 | <code>2469</code> | <code>2490</code> |
| <code>probes[client:key_update_request].records[5].inner_type</code> | 协议字段 | <code>application_data</code> | <code>handshake</code> |
| <code>probes[client:key_update_request].records[5].length</code> | 协议字段 | <code>492</code> | <code>22</code> |
| <code>probes[client:key_update_request].records[5].start_offset</code> | 协议字段 | <code>1972</code> | <code>2463</code> |
| <code>probes[client:server_alpn_unsolicited].alerts[0].code</code> | 协议字段 | <code>47</code> | <code>120</code> |
| <code>probes[client:server_alpn_unsolicited].alerts[0].description</code> | 协议字段 | <code>illegal_parameter</code> | <code>no_application_protocol</code> |
| <code>probes[client:server_alpn_unsolicited].close</code> | 协议字段 | <code>fin</code> | <code>rst</code> |
| <code>probes[client:server_alpn_unsolicited].error</code> | 协议字段 | <code>remote error: tls: illegal parameter</code> | <code>remote error: tls: no application protocol</code> |
| <code>probes[client:server_alpn_unsolicited].records[2].alerts[0].code</code> | 协议字段 | <code>47</code> | <code>120</code> |
| <code>probes[client:server_alpn_unsolicited].records[2].alerts[0].description</code> | 协议字段 | <code>illegal_parameter</code> | <code>no_application_protocol</code> |
| <code>probes[client:server_alpn_unsolicited].tcp_end</code> | 协议字段 | <code>fin</code> | <code>rst</code> |
| <code>probes[client:server_hello_retry_request].h2.peer_preface</code> | 协议字段 | — | <code>true</code> |
| <code>probes[client:server_hello_retry_request].h2.peer_settings[0]</code> | 协议字段 | — | <code>{&#34;end_offset&#34;:57,&#34;flags&#34;:0,&#34;length&#34;:24,&#34;settings&#34;:[{&#34;id&#34;:2,&#34;name&#34;:&#34;ENABLE_PUSH&#34;,&#34;value&#34;:0},{&#34;id&#34;:4,&#34;name&#34;:&#34;INITIAL_WINDOW_SIZE&#34;,&#34;value&#34;:4194304},{&#34;id&#34;:5,&#34;name&#34;:&#34;MAX_FRAME_SIZE&#34;,&#34;value&#34;:1048576},{&#34;id&#34;:6,&#34;name&#34;:&#34;MAX_HEADER_LIST_SIZE&#34;,&#34;value&#34;:10485760}],&#34;start_offset&#34;:24,&#34;stream_id&#34;:0,&#34;type&#34;:&#34;SETTINGS&#34;}</code> |
| <code>probes[client:server_hello_retry_request].hello_retry.retry.client_hello_changes.after_length</code> | 协议字段 | <code>582</code> | <code>614</code> |
| <code>probes[client:server_hello_retry_request].hello_retry.retry.client_hello_changes.before_length</code> | 协议字段 | <code>1774</code> | <code>1806</code> |
| <code>probes[client:server_hello_retry_request].records[0].end_offset</code> | 协议字段 | <code>1783</code> | <code>1815</code> |
| <code>probes[client:server_hello_retry_request].records[0].length</code> | 协议字段 | <code>1778</code> | <code>1810</code> |
| <code>probes[client:server_hello_retry_request].records[1].end_offset</code> | 协议字段 | <code>1789</code> | <code>1821</code> |
| <code>probes[client:server_hello_retry_request].records[1].start_offset</code> | 协议字段 | <code>1783</code> | <code>1815</code> |
| <code>probes[client:server_hello_retry_request].records[2].end_offset</code> | 协议字段 | <code>2380</code> | <code>2444</code> |
| <code>probes[client:server_hello_retry_request].records[2].length</code> | 协议字段 | <code>586</code> | <code>618</code> |
| <code>probes[client:server_hello_retry_request].records[2].start_offset</code> | 协议字段 | <code>1789</code> | <code>1821</code> |
| <code>probes[client:server_hello_retry_request].records[3].end_offset</code> | 协议字段 | <code>2438</code> | <code>2502</code> |
| <code>probes[client:server_hello_retry_request].records[3].start_offset</code> | 协议字段 | <code>2380</code> | <code>2444</code> |
| <code>probes[client:server_hello_retry_request].records[4]</code> | 协议字段 | — | <code>{&#34;end_offset&#34;:2594,&#34;epoch&#34;:&#34;application&#34;,&#34;inner_type&#34;:&#34;application_data&#34;,&#34;length&#34;:87,&#34;start_offset&#34;:2502,&#34;type&#34;:&#34;application_data&#34;,&#34;version&#34;:771}</code> |
| <code>probes[client:server_silent_after_ch].records[0].end_offset</code> | 协议字段 | <code>1751</code> | <code>1815</code> |
| <code>probes[client:server_silent_after_ch].records[0].length</code> | 协议字段 | <code>1746</code> | <code>1810</code> |
| <code>probes[client:valid_server_tls13_h2].h2.peer_headers</code> | 协议字段 | <code>2</code> | <code>1</code> |
| <code>probes[client:valid_server_tls13_h2].h2.peer_settings[0].end_offset</code> | 协议字段 | <code>63</code> | <code>57</code> |
| <code>probes[client:valid_server_tls13_h2].h2.peer_settings[0].grease_settings[0]</code> | 协议字段 | <code>{&#34;id&#34;:0,&#34;name&#34;:&#34;&#34;,&#34;slot&#34;:4,&#34;value&#34;:0}</code> | — |
| <code>probes[client:valid_server_tls13_h2].h2.peer_settings[0].has_grease_setting</code> | 协议字段 | <code>true</code> | — |
| <code>probes[client:valid_server_tls13_h2].h2.peer_settings[0].length</code> | 协议字段 | <code>30</code> | <code>24</code> |
| <code>probes[client:valid_server_tls13_h2].h2.peer_settings[0].settings[0].id</code> | 协议字段 | <code>1</code> | <code>2</code> |
| <code>probes[client:valid_server_tls13_h2].h2.peer_settings[0].settings[0].name</code> | 协议字段 | <code>HEADER_TABLE_SIZE</code> | <code>ENABLE_PUSH</code> |
| <code>probes[client:valid_server_tls13_h2].h2.peer_settings[0].settings[0].value</code> | 协议字段 | <code>65536</code> | <code>0</code> |
| <code>probes[client:valid_server_tls13_h2].h2.peer_settings[0].settings[1].id</code> | 协议字段 | <code>2</code> | <code>4</code> |
| <code>probes[client:valid_server_tls13_h2].h2.peer_settings[0].settings[1].name</code> | 协议字段 | <code>ENABLE_PUSH</code> | <code>INITIAL_WINDOW_SIZE</code> |
| <code>probes[client:valid_server_tls13_h2].h2.peer_settings[0].settings[1].value</code> | 协议字段 | <code>0</code> | <code>4194304</code> |
| <code>probes[client:valid_server_tls13_h2].h2.peer_settings[0].settings[2].id</code> | 协议字段 | <code>4</code> | <code>5</code> |
| <code>probes[client:valid_server_tls13_h2].h2.peer_settings[0].settings[2].name</code> | 协议字段 | <code>INITIAL_WINDOW_SIZE</code> | <code>MAX_FRAME_SIZE</code> |
| <code>probes[client:valid_server_tls13_h2].h2.peer_settings[0].settings[2].value</code> | 协议字段 | <code>6291456</code> | <code>1048576</code> |
| <code>probes[client:valid_server_tls13_h2].h2.peer_settings[0].settings[3].value</code> | 协议字段 | <code>262144</code> | <code>10485760</code> |
| <code>probes[client:valid_server_tls13_h2].records[0].end_offset</code> | 协议字段 | <code>1815</code> | <code>1751</code> |
| <code>probes[client:valid_server_tls13_h2].records[0].length</code> | 协议字段 | <code>1810</code> | <code>1746</code> |
| <code>probes[client:valid_server_tls13_h2].records[1].end_offset</code> | 协议字段 | <code>1821</code> | <code>1757</code> |
| <code>probes[client:valid_server_tls13_h2].records[1].start_offset</code> | 协议字段 | <code>1815</code> | <code>1751</code> |
| <code>probes[client:valid_server_tls13_h2].records[2].end_offset</code> | 协议字段 | <code>1879</code> | <code>1815</code> |
| <code>probes[client:valid_server_tls13_h2].records[2].start_offset</code> | 协议字段 | <code>1821</code> | <code>1757</code> |
| <code>probes[client:valid_server_tls13_h2].records[3].end_offset</code> | 协议字段 | <code>1977</code> | <code>1907</code> |
| <code>probes[client:valid_server_tls13_h2].records[3].length</code> | 协议字段 | <code>93</code> | <code>87</code> |
| <code>probes[client:valid_server_tls13_h2].records[3].start_offset</code> | 协议字段 | <code>1879</code> | <code>1815</code> |
| <code>probes[client:valid_server_tls13_h2].records[4].end_offset</code> | 协议字段 | <code>2474</code> | <code>2399</code> |
| <code>probes[client:valid_server_tls13_h2].records[4].length</code> | 协议字段 | <code>492</code> | <code>487</code> |
| <code>probes[client:valid_server_tls13_h2].records[4].start_offset</code> | 协议字段 | <code>1977</code> | <code>1907</code> |
| <code>probes[client:valid_server_tls13_h2].records[5].end_offset</code> | 协议字段 | <code>2505</code> | <code>2430</code> |
| <code>probes[client:valid_server_tls13_h2].records[5].start_offset</code> | 协议字段 | <code>2474</code> | <code>2399</code> |
| <code>probes[client:valid_server_tls13_h2].records[6]</code> | 协议字段 | <code>{&#34;end_offset&#34;:2668,&#34;epoch&#34;:&#34;application&#34;,&#34;inner_type&#34;:&#34;application_data&#34;,&#34;length&#34;:158,&#34;start_offset&#34;:2505,&#34;type&#34;:&#34;application_data&#34;,&#34;version&#34;:771}</code> | — |
