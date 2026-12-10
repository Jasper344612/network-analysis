# TLS / HTTP/2 / QUIC / HTTP/3 差分

对比模式为 <code>full</code>。

共 128 处差异。协议字段 128，时序与流量形态 0，可见性 0。计数按 c2s / s2c 显示。

时间测量容差为 5 ms。字节数和计数按实际值比较。

| 覆盖 | probes-chromium133/profile.json | probes-ctls133/profile.json |
| --- | --- | --- |
| TLS Records | — | — |
| TLS 解密状态 | — | — |
| TCP 读块 | — | — |
| HTTP/2 Frames | — | — |
| 已映射时间的 HTTP/2 帧 | — | — |
| HTTP/2 ACK 配对 | 0 | 0 |
| 探针 | 16 | 16 |

## TLS、HTTP/2 与 QUIC 指纹

| 指纹 | probes-chromium133/profile.json | probes-ctls133/profile.json |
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

| 字段 | 类型 | probes-chromium133/profile.json | probes-ctls133/profile.json |
| --- | --- | --- | --- |
| <code>probes[client:cert_expired].records[0].end_offset</code> | 协议字段 | <code>1783</code> | <code>1815</code> |
| <code>probes[client:cert_expired].records[0].length</code> | 协议字段 | <code>1778</code> | <code>1810</code> |
| <code>probes[client:cert_expired].records[1].end_offset</code> | 协议字段 | <code>1789</code> | <code>1821</code> |
| <code>probes[client:cert_expired].records[1].start_offset</code> | 协议字段 | <code>1783</code> | <code>1815</code> |
| <code>probes[client:cert_expired].records[2].end_offset</code> | 协议字段 | <code>1813</code> | <code>1845</code> |
| <code>probes[client:cert_expired].records[2].start_offset</code> | 协议字段 | <code>1789</code> | <code>1821</code> |
| <code>probes[client:cert_unknown_ca].records[0].end_offset</code> | 协议字段 | <code>1751</code> | <code>1815</code> |
| <code>probes[client:cert_unknown_ca].records[0].length</code> | 协议字段 | <code>1746</code> | <code>1810</code> |
| <code>probes[client:cert_unknown_ca].records[1].end_offset</code> | 协议字段 | <code>1757</code> | <code>1821</code> |
| <code>probes[client:cert_unknown_ca].records[1].start_offset</code> | 协议字段 | <code>1751</code> | <code>1815</code> |
| <code>probes[client:cert_unknown_ca].records[2].end_offset</code> | 协议字段 | <code>1781</code> | <code>1845</code> |
| <code>probes[client:cert_unknown_ca].records[2].start_offset</code> | 协议字段 | <code>1757</code> | <code>1821</code> |
| <code>probes[client:cert_wrong_san].records[0].end_offset</code> | 协议字段 | <code>1783</code> | <code>1719</code> |
| <code>probes[client:cert_wrong_san].records[0].length</code> | 协议字段 | <code>1778</code> | <code>1714</code> |
| <code>probes[client:cert_wrong_san].records[1].end_offset</code> | 协议字段 | <code>1789</code> | <code>1725</code> |
| <code>probes[client:cert_wrong_san].records[1].start_offset</code> | 协议字段 | <code>1783</code> | <code>1719</code> |
| <code>probes[client:cert_wrong_san].records[2].end_offset</code> | 协议字段 | <code>1813</code> | <code>1749</code> |
| <code>probes[client:cert_wrong_san].records[2].start_offset</code> | 协议字段 | <code>1789</code> | <code>1725</code> |
| <code>probes[client:corrupted_server_ciphertext].records[0].end_offset</code> | 协议字段 | <code>1751</code> | <code>1783</code> |
| <code>probes[client:corrupted_server_ciphertext].records[0].length</code> | 协议字段 | <code>1746</code> | <code>1778</code> |
| <code>probes[client:corrupted_server_ciphertext].records[1].end_offset</code> | 协议字段 | <code>1757</code> | <code>1789</code> |
| <code>probes[client:corrupted_server_ciphertext].records[1].start_offset</code> | 协议字段 | <code>1751</code> | <code>1783</code> |
| <code>probes[client:corrupted_server_ciphertext].records[2].end_offset</code> | 协议字段 | <code>1815</code> | <code>1847</code> |
| <code>probes[client:corrupted_server_ciphertext].records[2].start_offset</code> | 协议字段 | <code>1757</code> | <code>1789</code> |
| <code>probes[client:corrupted_server_ciphertext].records[3].end_offset</code> | 协议字段 | <code>1913</code> | <code>1945</code> |
| <code>probes[client:corrupted_server_ciphertext].records[3].start_offset</code> | 协议字段 | <code>1815</code> | <code>1847</code> |
| <code>probes[client:corrupted_server_ciphertext].records[4].end_offset</code> | 协议字段 | <code>1937</code> | <code>1969</code> |
| <code>probes[client:corrupted_server_ciphertext].records[4].start_offset</code> | 协议字段 | <code>1913</code> | <code>1945</code> |
| <code>probes[client:h2_server_goaway_no_error].h2.peer_headers</code> | 协议字段 | — | <code>1</code> |
| <code>probes[client:h2_server_goaway_no_error].records[4].end_offset</code> | 协议字段 | <code>2008</code> | <code>2474</code> |
| <code>probes[client:h2_server_goaway_no_error].records[4].length</code> | 协议字段 | <code>26</code> | <code>492</code> |
| <code>probes[client:h2_server_goaway_no_error].records[5]</code> | 协议字段 | — | <code>{&#34;end_offset&#34;:2505,&#34;epoch&#34;:&#34;application&#34;,&#34;inner_type&#34;:&#34;application_data&#34;,&#34;length&#34;:26,&#34;start_offset&#34;:2474,&#34;type&#34;:&#34;application_data&#34;,&#34;version&#34;:771}</code> |
| <code>probes[client:h2_server_rst_stream_protocol_error].alerts[0]</code> | 协议字段 | — | <code>{&#34;code&#34;:0,&#34;description&#34;:&#34;close_notify&#34;,&#34;level&#34;:1,&#34;level_name&#34;:&#34;warning&#34;}</code> |
| <code>probes[client:h2_server_rst_stream_protocol_error].close</code> | 协议字段 | <code>timeout</code> | <code>close_notify</code> |
| <code>probes[client:h2_server_rst_stream_protocol_error].observation_timeout</code> | 协议字段 | <code>true</code> | <code>false</code> |
| <code>probes[client:h2_server_rst_stream_protocol_error].records[0].end_offset</code> | 协议字段 | <code>1751</code> | <code>1815</code> |
| <code>probes[client:h2_server_rst_stream_protocol_error].records[0].length</code> | 协议字段 | <code>1746</code> | <code>1810</code> |
| <code>probes[client:h2_server_rst_stream_protocol_error].records[1].end_offset</code> | 协议字段 | <code>1757</code> | <code>1821</code> |
| <code>probes[client:h2_server_rst_stream_protocol_error].records[1].start_offset</code> | 协议字段 | <code>1751</code> | <code>1815</code> |
| <code>probes[client:h2_server_rst_stream_protocol_error].records[2].end_offset</code> | 协议字段 | <code>1815</code> | <code>1879</code> |
| <code>probes[client:h2_server_rst_stream_protocol_error].records[2].start_offset</code> | 协议字段 | <code>1757</code> | <code>1821</code> |
| <code>probes[client:h2_server_rst_stream_protocol_error].records[3].end_offset</code> | 协议字段 | <code>1913</code> | <code>1977</code> |
| <code>probes[client:h2_server_rst_stream_protocol_error].records[3].start_offset</code> | 协议字段 | <code>1815</code> | <code>1879</code> |
| <code>probes[client:h2_server_rst_stream_protocol_error].records[4].end_offset</code> | 协议字段 | <code>1944</code> | <code>2474</code> |
| <code>probes[client:h2_server_rst_stream_protocol_error].records[4].length</code> | 协议字段 | <code>26</code> | <code>492</code> |
| <code>probes[client:h2_server_rst_stream_protocol_error].records[4].start_offset</code> | 协议字段 | <code>1913</code> | <code>1977</code> |
| <code>probes[client:h2_server_rst_stream_protocol_error].records[5].end_offset</code> | 协议字段 | <code>2441</code> | <code>2505</code> |
| <code>probes[client:h2_server_rst_stream_protocol_error].records[5].length</code> | 协议字段 | <code>492</code> | <code>26</code> |
| <code>probes[client:h2_server_rst_stream_protocol_error].records[5].start_offset</code> | 协议字段 | <code>1944</code> | <code>2474</code> |
| <code>probes[client:h2_server_rst_stream_protocol_error].records[6]</code> | 协议字段 | — | <code>{&#34;alerts&#34;:[{&#34;code&#34;:0,&#34;description&#34;:&#34;close_notify&#34;,&#34;level&#34;:1,&#34;level_name&#34;:&#34;warning&#34;}],&#34;end_offset&#34;:2529,&#34;epoch&#34;:&#34;application&#34;,&#34;inner_type&#34;:&#34;alert&#34;,&#34;length&#34;:19,&#34;start_offset&#34;:2505,&#34;type&#34;:&#34;application_data&#34;,&#34;version&#34;:771}</code> |
| <code>probes[client:h2_server_rst_stream_protocol_error].tcp_end</code> | 协议字段 | <code>unobserved</code> | <code>fin</code> |
| <code>probes[client:h2_server_unsolicited_ping_ack].h2.peer_headers</code> | 协议字段 | — | <code>1</code> |
| <code>probes[client:h2_server_unsolicited_ping_ack].records[0].end_offset</code> | 协议字段 | <code>1719</code> | <code>1751</code> |
| <code>probes[client:h2_server_unsolicited_ping_ack].records[0].length</code> | 协议字段 | <code>1714</code> | <code>1746</code> |
| <code>probes[client:h2_server_unsolicited_ping_ack].records[1].end_offset</code> | 协议字段 | <code>1725</code> | <code>1757</code> |
| <code>probes[client:h2_server_unsolicited_ping_ack].records[1].start_offset</code> | 协议字段 | <code>1719</code> | <code>1751</code> |
| <code>probes[client:h2_server_unsolicited_ping_ack].records[2].end_offset</code> | 协议字段 | <code>1783</code> | <code>1815</code> |
| <code>probes[client:h2_server_unsolicited_ping_ack].records[2].start_offset</code> | 协议字段 | <code>1725</code> | <code>1757</code> |
| <code>probes[client:h2_server_unsolicited_ping_ack].records[3].end_offset</code> | 协议字段 | <code>1881</code> | <code>1913</code> |
| <code>probes[client:h2_server_unsolicited_ping_ack].records[3].start_offset</code> | 协议字段 | <code>1783</code> | <code>1815</code> |
| <code>probes[client:h2_server_unsolicited_ping_ack].records[4].end_offset</code> | 协议字段 | <code>1912</code> | <code>2410</code> |
| <code>probes[client:h2_server_unsolicited_ping_ack].records[4].length</code> | 协议字段 | <code>26</code> | <code>492</code> |
| <code>probes[client:h2_server_unsolicited_ping_ack].records[4].start_offset</code> | 协议字段 | <code>1881</code> | <code>1913</code> |
| <code>probes[client:h2_server_unsolicited_ping_ack].records[5].end_offset</code> | 协议字段 | <code>1971</code> | <code>2441</code> |
| <code>probes[client:h2_server_unsolicited_ping_ack].records[5].length</code> | 协议字段 | <code>54</code> | <code>26</code> |
| <code>probes[client:h2_server_unsolicited_ping_ack].records[5].start_offset</code> | 协议字段 | <code>1912</code> | <code>2410</code> |
| <code>probes[client:h2_server_unsolicited_ping_ack].records[6]</code> | 协议字段 | — | <code>{&#34;end_offset&#34;:2500,&#34;epoch&#34;:&#34;application&#34;,&#34;inner_type&#34;:&#34;application_data&#34;,&#34;length&#34;:54,&#34;start_offset&#34;:2441,&#34;type&#34;:&#34;application_data&#34;,&#34;version&#34;:771}</code> |
| <code>probes[client:h2_server_zero_window_update].h2.peer_headers</code> | 协议字段 | — | <code>1</code> |
| <code>probes[client:h2_server_zero_window_update].records[0].end_offset</code> | 协议字段 | <code>1751</code> | <code>1783</code> |
| <code>probes[client:h2_server_zero_window_update].records[0].length</code> | 协议字段 | <code>1746</code> | <code>1778</code> |
| <code>probes[client:h2_server_zero_window_update].records[1].end_offset</code> | 协议字段 | <code>1757</code> | <code>1789</code> |
| <code>probes[client:h2_server_zero_window_update].records[1].start_offset</code> | 协议字段 | <code>1751</code> | <code>1783</code> |
| <code>probes[client:h2_server_zero_window_update].records[2].end_offset</code> | 协议字段 | <code>1815</code> | <code>1847</code> |
| <code>probes[client:h2_server_zero_window_update].records[2].start_offset</code> | 协议字段 | <code>1757</code> | <code>1789</code> |
| <code>probes[client:h2_server_zero_window_update].records[3].end_offset</code> | 协议字段 | <code>1913</code> | <code>1945</code> |
| <code>probes[client:h2_server_zero_window_update].records[3].start_offset</code> | 协议字段 | <code>1815</code> | <code>1847</code> |
| <code>probes[client:h2_server_zero_window_update].records[4].end_offset</code> | 协议字段 | <code>1944</code> | <code>2442</code> |
| <code>probes[client:h2_server_zero_window_update].records[4].length</code> | 协议字段 | <code>26</code> | <code>492</code> |
| <code>probes[client:h2_server_zero_window_update].records[4].start_offset</code> | 协议字段 | <code>1913</code> | <code>1945</code> |
| <code>probes[client:h2_server_zero_window_update].records[5].end_offset</code> | 协议字段 | <code>2041</code> | <code>2473</code> |
| <code>probes[client:h2_server_zero_window_update].records[5].length</code> | 协议字段 | <code>92</code> | <code>26</code> |
| <code>probes[client:h2_server_zero_window_update].records[5].start_offset</code> | 协议字段 | <code>1944</code> | <code>2442</code> |
| <code>probes[client:h2_server_zero_window_update].records[6]</code> | 协议字段 | — | <code>{&#34;end_offset&#34;:2570,&#34;epoch&#34;:&#34;application&#34;,&#34;inner_type&#34;:&#34;application_data&#34;,&#34;length&#34;:92,&#34;start_offset&#34;:2473,&#34;type&#34;:&#34;application_data&#34;,&#34;version&#34;:771}</code> |
| <code>probes[client:invalid_server_hello].records[0].end_offset</code> | 协议字段 | <code>1815</code> | <code>1751</code> |
| <code>probes[client:invalid_server_hello].records[0].length</code> | 协议字段 | <code>1810</code> | <code>1746</code> |
| <code>probes[client:invalid_server_hello].records[1].end_offset</code> | 协议字段 | <code>1822</code> | <code>1758</code> |
| <code>probes[client:invalid_server_hello].records[1].start_offset</code> | 协议字段 | <code>1815</code> | <code>1751</code> |
| <code>probes[client:key_update_request].key_update.peer_messages</code> | 协议字段 | <code>1</code> | <code>0</code> |
| <code>probes[client:key_update_request].key_update.peer_requests</code> | 协议字段 | <code>[0]</code> | — |
| <code>probes[client:key_update_request].key_update.replied</code> | 协议字段 | <code>true</code> | <code>false</code> |
| <code>probes[client:key_update_request].records[3].end_offset</code> | 协议字段 | <code>1874</code> | <code>1945</code> |
| <code>probes[client:key_update_request].records[3].inner_type</code> | 协议字段 | <code>handshake</code> | <code>application_data</code> |
| <code>probes[client:key_update_request].records[3].length</code> | 协议字段 | <code>22</code> | <code>93</code> |
| <code>probes[client:key_update_request].records[4].end_offset</code> | 协议字段 | <code>1972</code> | <code>2442</code> |
| <code>probes[client:key_update_request].records[4].length</code> | 协议字段 | <code>93</code> | <code>492</code> |
| <code>probes[client:key_update_request].records[4].start_offset</code> | 协议字段 | <code>1874</code> | <code>1945</code> |
| <code>probes[client:key_update_request].records[5]</code> | 协议字段 | <code>{&#34;end_offset&#34;:2469,&#34;epoch&#34;:&#34;application&#34;,&#34;inner_type&#34;:&#34;application_data&#34;,&#34;length&#34;:492,&#34;start_offset&#34;:1972,&#34;type&#34;:&#34;application_data&#34;,&#34;version&#34;:771}</code> | — |
| <code>probes[client:server_alpn_unsolicited].records[0].end_offset</code> | 协议字段 | <code>1815</code> | <code>1783</code> |
| <code>probes[client:server_alpn_unsolicited].records[0].length</code> | 协议字段 | <code>1810</code> | <code>1778</code> |
| <code>probes[client:server_alpn_unsolicited].records[1].end_offset</code> | 协议字段 | <code>1821</code> | <code>1789</code> |
| <code>probes[client:server_alpn_unsolicited].records[1].start_offset</code> | 协议字段 | <code>1815</code> | <code>1783</code> |
| <code>probes[client:server_alpn_unsolicited].records[2].end_offset</code> | 协议字段 | <code>1845</code> | <code>1813</code> |
| <code>probes[client:server_alpn_unsolicited].records[2].start_offset</code> | 协议字段 | <code>1821</code> | <code>1789</code> |
| <code>probes[client:server_hello_retry_request].hello_retry.retry.client_hello_changes.after_length</code> | 协议字段 | <code>582</code> | <code>518</code> |
| <code>probes[client:server_hello_retry_request].hello_retry.retry.client_hello_changes.before_length</code> | 协议字段 | <code>1774</code> | <code>1710</code> |
| <code>probes[client:server_hello_retry_request].records[0].end_offset</code> | 协议字段 | <code>1783</code> | <code>1719</code> |
| <code>probes[client:server_hello_retry_request].records[0].length</code> | 协议字段 | <code>1778</code> | <code>1714</code> |
| <code>probes[client:server_hello_retry_request].records[1].end_offset</code> | 协议字段 | <code>1789</code> | <code>1725</code> |
| <code>probes[client:server_hello_retry_request].records[1].start_offset</code> | 协议字段 | <code>1783</code> | <code>1719</code> |
| <code>probes[client:server_hello_retry_request].records[2].end_offset</code> | 协议字段 | <code>2380</code> | <code>2252</code> |
| <code>probes[client:server_hello_retry_request].records[2].length</code> | 协议字段 | <code>586</code> | <code>522</code> |
| <code>probes[client:server_hello_retry_request].records[2].start_offset</code> | 协议字段 | <code>1789</code> | <code>1725</code> |
| <code>probes[client:server_hello_retry_request].records[3].end_offset</code> | 协议字段 | <code>2438</code> | <code>2310</code> |
| <code>probes[client:server_hello_retry_request].records[3].start_offset</code> | 协议字段 | <code>2380</code> | <code>2252</code> |
| <code>probes[client:valid_server_tls13_h2].h2.peer_headers</code> | 协议字段 | <code>2</code> | <code>1</code> |
| <code>probes[client:valid_server_tls13_h2].records[0].end_offset</code> | 协议字段 | <code>1815</code> | <code>1751</code> |
| <code>probes[client:valid_server_tls13_h2].records[0].length</code> | 协议字段 | <code>1810</code> | <code>1746</code> |
| <code>probes[client:valid_server_tls13_h2].records[1].end_offset</code> | 协议字段 | <code>1821</code> | <code>1757</code> |
| <code>probes[client:valid_server_tls13_h2].records[1].start_offset</code> | 协议字段 | <code>1815</code> | <code>1751</code> |
| <code>probes[client:valid_server_tls13_h2].records[2].end_offset</code> | 协议字段 | <code>1879</code> | <code>1815</code> |
| <code>probes[client:valid_server_tls13_h2].records[2].start_offset</code> | 协议字段 | <code>1821</code> | <code>1757</code> |
| <code>probes[client:valid_server_tls13_h2].records[3].end_offset</code> | 协议字段 | <code>1977</code> | <code>1913</code> |
| <code>probes[client:valid_server_tls13_h2].records[3].start_offset</code> | 协议字段 | <code>1879</code> | <code>1815</code> |
| <code>probes[client:valid_server_tls13_h2].records[4].end_offset</code> | 协议字段 | <code>2474</code> | <code>2410</code> |
| <code>probes[client:valid_server_tls13_h2].records[4].start_offset</code> | 协议字段 | <code>1977</code> | <code>1913</code> |
| <code>probes[client:valid_server_tls13_h2].records[5].end_offset</code> | 协议字段 | <code>2505</code> | <code>2441</code> |
| <code>probes[client:valid_server_tls13_h2].records[5].start_offset</code> | 协议字段 | <code>2474</code> | <code>2410</code> |
| <code>probes[client:valid_server_tls13_h2].records[6]</code> | 协议字段 | <code>{&#34;end_offset&#34;:2668,&#34;epoch&#34;:&#34;application&#34;,&#34;inner_type&#34;:&#34;application_data&#34;,&#34;length&#34;:158,&#34;start_offset&#34;:2505,&#34;type&#34;:&#34;application_data&#34;,&#34;version&#34;:771}</code> | — |
