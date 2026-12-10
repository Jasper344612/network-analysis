# TLS / HTTP/2 / QUIC / HTTP/3 差分

对比模式为 <code>full</code>。

共 140 处差异。协议字段 140，时序与流量形态 0，可见性 0。计数按 c2s / s2c 显示。

时间测量容差为 5 ms。字节数和计数按实际值比较。

| 覆盖 | chromium133-probes.json | ctls133-probes.json |
| --- | --- | --- |
| TLS Records | — | — |
| TLS 解密状态 | — | — |
| TCP 读块 | — | — |
| HTTP/2 Frames | — | — |
| 已映射时间的 HTTP/2 帧 | — | — |
| HTTP/2 ACK 配对 | 0 | 0 |
| 探针 | 16 | 16 |

## TLS、HTTP/2 与 QUIC 指纹

| 指纹 | chromium133-probes.json | ctls133-probes.json |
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

| 字段 | 类型 | chromium133-probes.json | ctls133-probes.json |
| --- | --- | --- | --- |
| <code>probes[client:bad_record_mac_alert].records[0].end_offset</code> | 协议字段 | <code>1815</code> | <code>1783</code> |
| <code>probes[client:bad_record_mac_alert].records[0].length</code> | 协议字段 | <code>1810</code> | <code>1778</code> |
| <code>probes[client:cert_expired].records[0].end_offset</code> | 协议字段 | <code>1815</code> | <code>1719</code> |
| <code>probes[client:cert_expired].records[0].length</code> | 协议字段 | <code>1810</code> | <code>1714</code> |
| <code>probes[client:cert_expired].records[1].end_offset</code> | 协议字段 | <code>1821</code> | <code>1725</code> |
| <code>probes[client:cert_expired].records[1].start_offset</code> | 协议字段 | <code>1815</code> | <code>1719</code> |
| <code>probes[client:cert_expired].records[2].end_offset</code> | 协议字段 | <code>1845</code> | <code>1749</code> |
| <code>probes[client:cert_expired].records[2].start_offset</code> | 协议字段 | <code>1821</code> | <code>1725</code> |
| <code>probes[client:cert_unknown_ca].records[0].end_offset</code> | 协议字段 | <code>1783</code> | <code>1815</code> |
| <code>probes[client:cert_unknown_ca].records[0].length</code> | 协议字段 | <code>1778</code> | <code>1810</code> |
| <code>probes[client:cert_unknown_ca].records[1].end_offset</code> | 协议字段 | <code>1789</code> | <code>1821</code> |
| <code>probes[client:cert_unknown_ca].records[1].start_offset</code> | 协议字段 | <code>1783</code> | <code>1815</code> |
| <code>probes[client:cert_unknown_ca].records[2].end_offset</code> | 协议字段 | <code>1813</code> | <code>1845</code> |
| <code>probes[client:cert_unknown_ca].records[2].start_offset</code> | 协议字段 | <code>1789</code> | <code>1821</code> |
| <code>probes[client:corrupted_server_ciphertext].h2.peer_preface</code> | 协议字段 | — | <code>true</code> |
| <code>probes[client:corrupted_server_ciphertext].h2.peer_settings[0]</code> | 协议字段 | — | <code>{&#34;end_offset&#34;:63,&#34;flags&#34;:0,&#34;grease_settings&#34;:[{&#34;id&#34;:0,&#34;name&#34;:&#34;&#34;,&#34;slot&#34;:4,&#34;value&#34;:0}],&#34;has_grease_setting&#34;:true,&#34;length&#34;:30,&#34;settings&#34;:[{&#34;id&#34;:1,&#34;name&#34;:&#34;HEADER_TABLE_SIZE&#34;,&#34;value&#34;:65536},{&#34;id&#34;:2,&#34;name&#34;:&#34;ENABLE_PUSH&#34;,&#34;value&#34;:0},{&#34;id&#34;:4,&#34;name&#34;:&#34;INITIAL_WINDOW_SIZE&#34;,&#34;value&#34;:6291456},{&#34;id&#34;:6,&#34;name&#34;:&#34;MAX_HEADER_LIST_SIZE&#34;,&#34;va…</code> |
| <code>probes[client:corrupted_server_ciphertext].records[0].end_offset</code> | 协议字段 | <code>1719</code> | <code>1815</code> |
| <code>probes[client:corrupted_server_ciphertext].records[0].length</code> | 协议字段 | <code>1714</code> | <code>1810</code> |
| <code>probes[client:corrupted_server_ciphertext].records[1].end_offset</code> | 协议字段 | <code>1725</code> | <code>1821</code> |
| <code>probes[client:corrupted_server_ciphertext].records[1].start_offset</code> | 协议字段 | <code>1719</code> | <code>1815</code> |
| <code>probes[client:corrupted_server_ciphertext].records[2].end_offset</code> | 协议字段 | <code>1783</code> | <code>1879</code> |
| <code>probes[client:corrupted_server_ciphertext].records[2].start_offset</code> | 协议字段 | <code>1725</code> | <code>1821</code> |
| <code>probes[client:corrupted_server_ciphertext].records[3].alerts[0]</code> | 协议字段 | <code>{&#34;code&#34;:20,&#34;description&#34;:&#34;bad_record_mac&#34;,&#34;level&#34;:2,&#34;level_name&#34;:&#34;fatal&#34;}</code> | — |
| <code>probes[client:corrupted_server_ciphertext].records[3].end_offset</code> | 协议字段 | <code>1807</code> | <code>1977</code> |
| <code>probes[client:corrupted_server_ciphertext].records[3].inner_type</code> | 协议字段 | <code>alert</code> | <code>application_data</code> |
| <code>probes[client:corrupted_server_ciphertext].records[3].length</code> | 协议字段 | <code>19</code> | <code>93</code> |
| <code>probes[client:corrupted_server_ciphertext].records[3].start_offset</code> | 协议字段 | <code>1783</code> | <code>1879</code> |
| <code>probes[client:corrupted_server_ciphertext].records[4]</code> | 协议字段 | — | <code>{&#34;alerts&#34;:[{&#34;code&#34;:20,&#34;description&#34;:&#34;bad_record_mac&#34;,&#34;level&#34;:2,&#34;level_name&#34;:&#34;fatal&#34;}],&#34;end_offset&#34;:2001,&#34;epoch&#34;:&#34;application&#34;,&#34;inner_type&#34;:&#34;alert&#34;,&#34;length&#34;:19,&#34;start_offset&#34;:1977,&#34;type&#34;:&#34;application_data&#34;,&#34;version&#34;:771}</code> |
| <code>probes[client:h2_server_goaway_no_error].h2.peer_headers</code> | 协议字段 | — | <code>1</code> |
| <code>probes[client:h2_server_goaway_no_error].records[0].end_offset</code> | 协议字段 | <code>1815</code> | <code>1783</code> |
| <code>probes[client:h2_server_goaway_no_error].records[0].length</code> | 协议字段 | <code>1810</code> | <code>1778</code> |
| <code>probes[client:h2_server_goaway_no_error].records[1].end_offset</code> | 协议字段 | <code>1821</code> | <code>1789</code> |
| <code>probes[client:h2_server_goaway_no_error].records[1].start_offset</code> | 协议字段 | <code>1815</code> | <code>1783</code> |
| <code>probes[client:h2_server_goaway_no_error].records[2].end_offset</code> | 协议字段 | <code>1879</code> | <code>1847</code> |
| <code>probes[client:h2_server_goaway_no_error].records[2].start_offset</code> | 协议字段 | <code>1821</code> | <code>1789</code> |
| <code>probes[client:h2_server_goaway_no_error].records[3].end_offset</code> | 协议字段 | <code>1977</code> | <code>1945</code> |
| <code>probes[client:h2_server_goaway_no_error].records[3].start_offset</code> | 协议字段 | <code>1879</code> | <code>1847</code> |
| <code>probes[client:h2_server_goaway_no_error].records[4].end_offset</code> | 协议字段 | <code>2008</code> | <code>2420</code> |
| <code>probes[client:h2_server_goaway_no_error].records[4].length</code> | 协议字段 | <code>26</code> | <code>470</code> |
| <code>probes[client:h2_server_goaway_no_error].records[4].start_offset</code> | 协议字段 | <code>1977</code> | <code>1945</code> |
| <code>probes[client:h2_server_goaway_no_error].records[5]</code> | 协议字段 | — | <code>{&#34;end_offset&#34;:2451,&#34;epoch&#34;:&#34;application&#34;,&#34;inner_type&#34;:&#34;application_data&#34;,&#34;length&#34;:26,&#34;start_offset&#34;:2420,&#34;type&#34;:&#34;application_data&#34;,&#34;version&#34;:771}</code> |
| <code>probes[client:h2_server_invalid_settings].records[0].end_offset</code> | 协议字段 | <code>1719</code> | <code>1783</code> |
| <code>probes[client:h2_server_invalid_settings].records[0].length</code> | 协议字段 | <code>1714</code> | <code>1778</code> |
| <code>probes[client:h2_server_invalid_settings].records[1].end_offset</code> | 协议字段 | <code>1725</code> | <code>1789</code> |
| <code>probes[client:h2_server_invalid_settings].records[1].start_offset</code> | 协议字段 | <code>1719</code> | <code>1783</code> |
| <code>probes[client:h2_server_invalid_settings].records[2].end_offset</code> | 协议字段 | <code>1783</code> | <code>1847</code> |
| <code>probes[client:h2_server_invalid_settings].records[2].start_offset</code> | 协议字段 | <code>1725</code> | <code>1789</code> |
| <code>probes[client:h2_server_invalid_settings].records[3].end_offset</code> | 协议字段 | <code>1881</code> | <code>1945</code> |
| <code>probes[client:h2_server_invalid_settings].records[3].start_offset</code> | 协议字段 | <code>1783</code> | <code>1847</code> |
| <code>probes[client:h2_server_invalid_settings].records[4].end_offset</code> | 协议字段 | <code>2356</code> | <code>2420</code> |
| <code>probes[client:h2_server_invalid_settings].records[4].start_offset</code> | 协议字段 | <code>1881</code> | <code>1945</code> |
| <code>probes[client:h2_server_invalid_settings].records[5].end_offset</code> | 协议字段 | <code>2387</code> | <code>2451</code> |
| <code>probes[client:h2_server_invalid_settings].records[5].start_offset</code> | 协议字段 | <code>2356</code> | <code>2420</code> |
| <code>probes[client:h2_server_rst_stream_protocol_error].records[0].end_offset</code> | 协议字段 | <code>1751</code> | <code>1783</code> |
| <code>probes[client:h2_server_rst_stream_protocol_error].records[0].length</code> | 协议字段 | <code>1746</code> | <code>1778</code> |
| <code>probes[client:h2_server_rst_stream_protocol_error].records[1].end_offset</code> | 协议字段 | <code>1757</code> | <code>1789</code> |
| <code>probes[client:h2_server_rst_stream_protocol_error].records[1].start_offset</code> | 协议字段 | <code>1751</code> | <code>1783</code> |
| <code>probes[client:h2_server_rst_stream_protocol_error].records[2].end_offset</code> | 协议字段 | <code>1815</code> | <code>1847</code> |
| <code>probes[client:h2_server_rst_stream_protocol_error].records[2].start_offset</code> | 协议字段 | <code>1757</code> | <code>1789</code> |
| <code>probes[client:h2_server_rst_stream_protocol_error].records[3].end_offset</code> | 协议字段 | <code>1913</code> | <code>1945</code> |
| <code>probes[client:h2_server_rst_stream_protocol_error].records[3].start_offset</code> | 协议字段 | <code>1815</code> | <code>1847</code> |
| <code>probes[client:h2_server_rst_stream_protocol_error].records[4].end_offset</code> | 协议字段 | <code>1944</code> | <code>2420</code> |
| <code>probes[client:h2_server_rst_stream_protocol_error].records[4].length</code> | 协议字段 | <code>26</code> | <code>470</code> |
| <code>probes[client:h2_server_rst_stream_protocol_error].records[4].start_offset</code> | 协议字段 | <code>1913</code> | <code>1945</code> |
| <code>probes[client:h2_server_rst_stream_protocol_error].records[5].end_offset</code> | 协议字段 | <code>2419</code> | <code>2451</code> |
| <code>probes[client:h2_server_rst_stream_protocol_error].records[5].length</code> | 协议字段 | <code>470</code> | <code>26</code> |
| <code>probes[client:h2_server_rst_stream_protocol_error].records[5].start_offset</code> | 协议字段 | <code>1944</code> | <code>2420</code> |
| <code>probes[client:h2_server_unsolicited_ping_ack].h2.peer_headers</code> | 协议字段 | — | <code>1</code> |
| <code>probes[client:h2_server_unsolicited_ping_ack].records[4].end_offset</code> | 协议字段 | <code>1976</code> | <code>2420</code> |
| <code>probes[client:h2_server_unsolicited_ping_ack].records[4].length</code> | 协议字段 | <code>26</code> | <code>470</code> |
| <code>probes[client:h2_server_unsolicited_ping_ack].records[5].end_offset</code> | 协议字段 | <code>2035</code> | <code>2451</code> |
| <code>probes[client:h2_server_unsolicited_ping_ack].records[5].length</code> | 协议字段 | <code>54</code> | <code>26</code> |
| <code>probes[client:h2_server_unsolicited_ping_ack].records[5].start_offset</code> | 协议字段 | <code>1976</code> | <code>2420</code> |
| <code>probes[client:h2_server_unsolicited_ping_ack].records[6]</code> | 协议字段 | — | <code>{&#34;end_offset&#34;:2510,&#34;epoch&#34;:&#34;application&#34;,&#34;inner_type&#34;:&#34;application_data&#34;,&#34;length&#34;:54,&#34;start_offset&#34;:2451,&#34;type&#34;:&#34;application_data&#34;,&#34;version&#34;:771}</code> |
| <code>probes[client:h2_server_zero_window_update].h2.peer_headers</code> | 协议字段 | — | <code>1</code> |
| <code>probes[client:h2_server_zero_window_update].records[0].end_offset</code> | 协议字段 | <code>1751</code> | <code>1783</code> |
| <code>probes[client:h2_server_zero_window_update].records[0].length</code> | 协议字段 | <code>1746</code> | <code>1778</code> |
| <code>probes[client:h2_server_zero_window_update].records[1].end_offset</code> | 协议字段 | <code>1757</code> | <code>1789</code> |
| <code>probes[client:h2_server_zero_window_update].records[1].start_offset</code> | 协议字段 | <code>1751</code> | <code>1783</code> |
| <code>probes[client:h2_server_zero_window_update].records[2].end_offset</code> | 协议字段 | <code>1815</code> | <code>1847</code> |
| <code>probes[client:h2_server_zero_window_update].records[2].start_offset</code> | 协议字段 | <code>1757</code> | <code>1789</code> |
| <code>probes[client:h2_server_zero_window_update].records[3].end_offset</code> | 协议字段 | <code>1913</code> | <code>1945</code> |
| <code>probes[client:h2_server_zero_window_update].records[3].start_offset</code> | 协议字段 | <code>1815</code> | <code>1847</code> |
| <code>probes[client:h2_server_zero_window_update].records[4].end_offset</code> | 协议字段 | <code>1944</code> | <code>2420</code> |
| <code>probes[client:h2_server_zero_window_update].records[4].length</code> | 协议字段 | <code>26</code> | <code>470</code> |
| <code>probes[client:h2_server_zero_window_update].records[4].start_offset</code> | 协议字段 | <code>1913</code> | <code>1945</code> |
| <code>probes[client:h2_server_zero_window_update].records[5].end_offset</code> | 协议字段 | <code>2041</code> | <code>2451</code> |
| <code>probes[client:h2_server_zero_window_update].records[5].length</code> | 协议字段 | <code>92</code> | <code>26</code> |
| <code>probes[client:h2_server_zero_window_update].records[5].start_offset</code> | 协议字段 | <code>1944</code> | <code>2420</code> |
| <code>probes[client:h2_server_zero_window_update].records[6]</code> | 协议字段 | — | <code>{&#34;end_offset&#34;:2548,&#34;epoch&#34;:&#34;application&#34;,&#34;inner_type&#34;:&#34;application_data&#34;,&#34;length&#34;:92,&#34;start_offset&#34;:2451,&#34;type&#34;:&#34;application_data&#34;,&#34;version&#34;:771}</code> |
| <code>probes[client:key_update_request].key_update.peer_messages</code> | 协议字段 | <code>1</code> | <code>0</code> |
| <code>probes[client:key_update_request].key_update.peer_requests</code> | 协议字段 | <code>[0]</code> | — |
| <code>probes[client:key_update_request].key_update.replied</code> | 协议字段 | <code>true</code> | <code>false</code> |
| <code>probes[client:key_update_request].records[0].end_offset</code> | 协议字段 | <code>1815</code> | <code>1751</code> |
| <code>probes[client:key_update_request].records[0].length</code> | 协议字段 | <code>1810</code> | <code>1746</code> |
| <code>probes[client:key_update_request].records[1].end_offset</code> | 协议字段 | <code>1821</code> | <code>1757</code> |
| <code>probes[client:key_update_request].records[1].start_offset</code> | 协议字段 | <code>1815</code> | <code>1751</code> |
| <code>probes[client:key_update_request].records[2].end_offset</code> | 协议字段 | <code>1879</code> | <code>1815</code> |
| <code>probes[client:key_update_request].records[2].start_offset</code> | 协议字段 | <code>1821</code> | <code>1757</code> |
| <code>probes[client:key_update_request].records[3].end_offset</code> | 协议字段 | <code>1906</code> | <code>1913</code> |
| <code>probes[client:key_update_request].records[3].inner_type</code> | 协议字段 | <code>handshake</code> | <code>application_data</code> |
| <code>probes[client:key_update_request].records[3].length</code> | 协议字段 | <code>22</code> | <code>93</code> |
| <code>probes[client:key_update_request].records[3].start_offset</code> | 协议字段 | <code>1879</code> | <code>1815</code> |
| <code>probes[client:key_update_request].records[4].end_offset</code> | 协议字段 | <code>2004</code> | <code>2388</code> |
| <code>probes[client:key_update_request].records[4].length</code> | 协议字段 | <code>93</code> | <code>470</code> |
| <code>probes[client:key_update_request].records[4].start_offset</code> | 协议字段 | <code>1906</code> | <code>1913</code> |
| <code>probes[client:key_update_request].records[5]</code> | 协议字段 | <code>{&#34;end_offset&#34;:2479,&#34;epoch&#34;:&#34;application&#34;,&#34;inner_type&#34;:&#34;application_data&#34;,&#34;length&#34;:470,&#34;start_offset&#34;:2004,&#34;type&#34;:&#34;application_data&#34;,&#34;version&#34;:771}</code> | — |
| <code>probes[client:server_alpn_unsolicited].records[0].end_offset</code> | 协议字段 | <code>1719</code> | <code>1751</code> |
| <code>probes[client:server_alpn_unsolicited].records[0].length</code> | 协议字段 | <code>1714</code> | <code>1746</code> |
| <code>probes[client:server_alpn_unsolicited].records[1].end_offset</code> | 协议字段 | <code>1725</code> | <code>1757</code> |
| <code>probes[client:server_alpn_unsolicited].records[1].start_offset</code> | 协议字段 | <code>1719</code> | <code>1751</code> |
| <code>probes[client:server_alpn_unsolicited].records[2].end_offset</code> | 协议字段 | <code>1749</code> | <code>1781</code> |
| <code>probes[client:server_alpn_unsolicited].records[2].start_offset</code> | 协议字段 | <code>1725</code> | <code>1757</code> |
| <code>probes[client:server_hello_retry_request].hello_retry.retry.client_hello_changes.after_length</code> | 协议字段 | <code>614</code> | <code>550</code> |
| <code>probes[client:server_hello_retry_request].hello_retry.retry.client_hello_changes.before_length</code> | 协议字段 | <code>1806</code> | <code>1742</code> |
| <code>probes[client:server_hello_retry_request].records[0].end_offset</code> | 协议字段 | <code>1815</code> | <code>1751</code> |
| <code>probes[client:server_hello_retry_request].records[0].length</code> | 协议字段 | <code>1810</code> | <code>1746</code> |
| <code>probes[client:server_hello_retry_request].records[1].end_offset</code> | 协议字段 | <code>1821</code> | <code>1757</code> |
| <code>probes[client:server_hello_retry_request].records[1].start_offset</code> | 协议字段 | <code>1815</code> | <code>1751</code> |
| <code>probes[client:server_hello_retry_request].records[2].end_offset</code> | 协议字段 | <code>2444</code> | <code>2316</code> |
| <code>probes[client:server_hello_retry_request].records[2].length</code> | 协议字段 | <code>618</code> | <code>554</code> |
| <code>probes[client:server_hello_retry_request].records[2].start_offset</code> | 协议字段 | <code>1821</code> | <code>1757</code> |
| <code>probes[client:server_hello_retry_request].records[3].end_offset</code> | 协议字段 | <code>2502</code> | <code>2374</code> |
| <code>probes[client:server_hello_retry_request].records[3].start_offset</code> | 协议字段 | <code>2444</code> | <code>2316</code> |
| <code>probes[client:valid_server_tls13_h2].h2.peer_headers</code> | 协议字段 | <code>2</code> | <code>1</code> |
| <code>probes[client:valid_server_tls13_h2].records[0].end_offset</code> | 协议字段 | <code>1719</code> | <code>1783</code> |
| <code>probes[client:valid_server_tls13_h2].records[0].length</code> | 协议字段 | <code>1714</code> | <code>1778</code> |
| <code>probes[client:valid_server_tls13_h2].records[1].end_offset</code> | 协议字段 | <code>1725</code> | <code>1789</code> |
| <code>probes[client:valid_server_tls13_h2].records[1].start_offset</code> | 协议字段 | <code>1719</code> | <code>1783</code> |
| <code>probes[client:valid_server_tls13_h2].records[2].end_offset</code> | 协议字段 | <code>1783</code> | <code>1847</code> |
| <code>probes[client:valid_server_tls13_h2].records[2].start_offset</code> | 协议字段 | <code>1725</code> | <code>1789</code> |
| <code>probes[client:valid_server_tls13_h2].records[3].end_offset</code> | 协议字段 | <code>1881</code> | <code>1945</code> |
| <code>probes[client:valid_server_tls13_h2].records[3].start_offset</code> | 协议字段 | <code>1783</code> | <code>1847</code> |
| <code>probes[client:valid_server_tls13_h2].records[4].end_offset</code> | 协议字段 | <code>1912</code> | <code>2420</code> |
| <code>probes[client:valid_server_tls13_h2].records[4].length</code> | 协议字段 | <code>26</code> | <code>470</code> |
| <code>probes[client:valid_server_tls13_h2].records[4].start_offset</code> | 协议字段 | <code>1881</code> | <code>1945</code> |
| <code>probes[client:valid_server_tls13_h2].records[5].end_offset</code> | 协议字段 | <code>2387</code> | <code>2451</code> |
| <code>probes[client:valid_server_tls13_h2].records[5].length</code> | 协议字段 | <code>470</code> | <code>26</code> |
| <code>probes[client:valid_server_tls13_h2].records[5].start_offset</code> | 协议字段 | <code>1912</code> | <code>2420</code> |
| <code>probes[client:valid_server_tls13_h2].records[6]</code> | 协议字段 | <code>{&#34;end_offset&#34;:2548,&#34;epoch&#34;:&#34;application&#34;,&#34;inner_type&#34;:&#34;application_data&#34;,&#34;length&#34;:156,&#34;start_offset&#34;:2387,&#34;type&#34;:&#34;application_data&#34;,&#34;version&#34;:771}</code> | — |
