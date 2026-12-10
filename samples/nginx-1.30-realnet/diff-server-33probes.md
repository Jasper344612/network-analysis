# TLS / HTTP/2 / QUIC / HTTP/3 差分

对比模式为 <code>full</code>。

共 55 处差异。协议字段 55，时序与流量形态 0，可见性 0。计数按 c2s / s2c 显示。

时间测量容差为 5 ms。字节数和计数按实际值比较。

| 覆盖 | nginx-probes.json | ctls-probes.json |
| --- | --- | --- |
| TLS Records | — | — |
| TLS 解密状态 | — | — |
| TCP 读块 | — | — |
| HTTP/2 Frames | — | — |
| 已映射时间的 HTTP/2 帧 | — | — |
| HTTP/2 ACK 配对 | 0 | 0 |
| 探针 | 33 | 33 |

## TLS、HTTP/2 与 QUIC 指纹

| 指纹 | nginx-probes.json | ctls-probes.json |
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

| 字段 | 类型 | nginx-probes.json | ctls-probes.json |
| --- | --- | --- | --- |
| <code>probes[server:h1_malformed_request_line].records[6].end_offset</code> | 协议字段 | <code>2737</code> | <code>2721</code> |
| <code>probes[server:h1_malformed_request_line].records[6].length</code> | 协议字段 | <code>282</code> | <code>266</code> |
| <code>probes[server:h1_malformed_request_line].records[7].end_offset</code> | 协议字段 | <code>3008</code> | <code>2992</code> |
| <code>probes[server:h1_malformed_request_line].records[7].start_offset</code> | 协议字段 | <code>2737</code> | <code>2721</code> |
| <code>probes[server:h1_malformed_request_line].records[8].end_offset</code> | 协议字段 | <code>3339</code> | <code>3323</code> |
| <code>probes[server:h1_malformed_request_line].records[8].start_offset</code> | 协议字段 | <code>3008</code> | <code>2992</code> |
| <code>probes[server:h1_malformed_request_line].records[9].end_offset</code> | 协议字段 | <code>3363</code> | <code>3347</code> |
| <code>probes[server:h1_malformed_request_line].records[9].start_offset</code> | 协议字段 | <code>3339</code> | <code>3323</code> |
| <code>probes[server:h1_missing_host].records[6].end_offset</code> | 协议字段 | <code>2737</code> | <code>2721</code> |
| <code>probes[server:h1_missing_host].records[6].length</code> | 协议字段 | <code>282</code> | <code>266</code> |
| <code>probes[server:h1_missing_host].records[7].end_offset</code> | 协议字段 | <code>3024</code> | <code>2992</code> |
| <code>probes[server:h1_missing_host].records[7].length</code> | 协议字段 | <code>282</code> | <code>266</code> |
| <code>probes[server:h1_missing_host].records[7].start_offset</code> | 协议字段 | <code>2737</code> | <code>2721</code> |
| <code>probes[server:h1_missing_host].records[8].end_offset</code> | 协议字段 | <code>3355</code> | <code>3323</code> |
| <code>probes[server:h1_missing_host].records[8].start_offset</code> | 协议字段 | <code>3024</code> | <code>2992</code> |
| <code>probes[server:h1_missing_host].records[9].end_offset</code> | 协议字段 | <code>3379</code> | <code>3347</code> |
| <code>probes[server:h1_missing_host].records[9].start_offset</code> | 协议字段 | <code>3355</code> | <code>3323</code> |
| <code>probes[server:h1_valid_get].records[6].end_offset</code> | 协议字段 | <code>2737</code> | <code>2721</code> |
| <code>probes[server:h1_valid_get].records[6].length</code> | 协议字段 | <code>282</code> | <code>266</code> |
| <code>probes[server:h1_valid_get].records[7].end_offset</code> | 协议字段 | <code>3008</code> | <code>2992</code> |
| <code>probes[server:h1_valid_get].records[7].start_offset</code> | 协议字段 | <code>2737</code> | <code>2721</code> |
| <code>probes[server:h1_valid_get].records[8].end_offset</code> | 协议字段 | <code>3194</code> | <code>3178</code> |
| <code>probes[server:h1_valid_get].records[8].start_offset</code> | 协议字段 | <code>3008</code> | <code>2992</code> |
| <code>probes[server:h2_window_overflow].records[8].end_offset</code> | 协议字段 | <code>3048</code> | <code>3074</code> |
| <code>probes[server:h2_window_overflow].records[8].length</code> | 协议字段 | <code>57</code> | <code>83</code> |
| <code>probes[server:h2_window_overflow].records[9].alerts[0]</code> | 协议字段 | — | <code>{&#34;code&#34;:0,&#34;description&#34;:&#34;close_notify&#34;,&#34;level&#34;:1,&#34;level_name&#34;:&#34;warning&#34;}</code> |
| <code>probes[server:h2_window_overflow].records[9].end_offset</code> | 协议字段 | <code>3096</code> | <code>3098</code> |
| <code>probes[server:h2_window_overflow].records[9].inner_type</code> | 协议字段 | <code>application_data</code> | <code>alert</code> |
| <code>probes[server:h2_window_overflow].records[9].length</code> | 协议字段 | <code>43</code> | <code>19</code> |
| <code>probes[server:h2_window_overflow].records[9].start_offset</code> | 协议字段 | <code>3048</code> | <code>3074</code> |
| <code>probes[server:h2_window_overflow].records[10]</code> | 协议字段 | <code>{&#34;alerts&#34;:[{&#34;code&#34;:0,&#34;description&#34;:&#34;close_notify&#34;,&#34;level&#34;:1,&#34;level_name&#34;:&#34;warning&#34;}],&#34;end_offset&#34;:3120,&#34;epoch&#34;:&#34;application&#34;,&#34;inner_type&#34;:&#34;alert&#34;,&#34;length&#34;:19,&#34;start_offset&#34;:3096,&#34;type&#34;:&#34;application_data&#34;,&#34;version&#34;:771}</code> | — |
| <code>probes[server:h2_zero_window_update].records[8].end_offset</code> | 协议字段 | <code>3048</code> | <code>3074</code> |
| <code>probes[server:h2_zero_window_update].records[8].length</code> | 协议字段 | <code>57</code> | <code>83</code> |
| <code>probes[server:h2_zero_window_update].records[9].alerts[0]</code> | 协议字段 | — | <code>{&#34;code&#34;:0,&#34;description&#34;:&#34;close_notify&#34;,&#34;level&#34;:1,&#34;level_name&#34;:&#34;warning&#34;}</code> |
| <code>probes[server:h2_zero_window_update].records[9].end_offset</code> | 协议字段 | <code>3096</code> | <code>3098</code> |
| <code>probes[server:h2_zero_window_update].records[9].inner_type</code> | 协议字段 | <code>application_data</code> | <code>alert</code> |
| <code>probes[server:h2_zero_window_update].records[9].length</code> | 协议字段 | <code>43</code> | <code>19</code> |
| <code>probes[server:h2_zero_window_update].records[9].start_offset</code> | 协议字段 | <code>3048</code> | <code>3074</code> |
| <code>probes[server:h2_zero_window_update].records[10]</code> | 协议字段 | <code>{&#34;alerts&#34;:[{&#34;code&#34;:0,&#34;description&#34;:&#34;close_notify&#34;,&#34;level&#34;:1,&#34;level_name&#34;:&#34;warning&#34;}],&#34;end_offset&#34;:3120,&#34;epoch&#34;:&#34;application&#34;,&#34;inner_type&#34;:&#34;alert&#34;,&#34;length&#34;:19,&#34;start_offset&#34;:3096,&#34;type&#34;:&#34;application_data&#34;,&#34;version&#34;:771}</code> | — |
| <code>probes[server:invalid_record_type].response</code> | 协议字段 | <code>HTTP/1.1 400 Bad Request\r\nServer: nginx/1.30.9\r\nDate: Thu, 10 Dec 2026 07:56:32 GMT\r\nContent-Type: text/html\r\nContent-Length: 157\r\nConnection: close\r\n\r\n&lt;html&gt;\r\n&lt;head&gt;&lt;title&gt;400 Bad Request&lt;/title&gt;&lt;/head&gt;\r\n&lt;body&gt;\r\n&lt;center&gt;&lt;h1&gt;400 Bad Request&lt;/h1&gt;&lt;/center&gt;\r\n&lt;hr&gt;&lt;center&gt;nginx/1.30.9&lt;/center&gt;\r\n&lt;/body&gt;\r\n&lt;/html&gt;\r\n</code> | <code>HTTP/1.1 400 Bad Request\r\nServer: nginx/1.30.9\r\nDate: Thu, 10 Dec 2026 07:56:35 GMT\r\nContent-Type: text/html\r\nContent-Length: 157\r\nConnection: close\r\n\r\n&lt;html&gt;\r\n&lt;head&gt;&lt;title&gt;400 Bad Request&lt;/title&gt;&lt;/head&gt;\r\n&lt;body&gt;\r\n&lt;center&gt;&lt;h1&gt;400 Bad Request&lt;/h1&gt;&lt;/center&gt;\r\n&lt;hr&gt;&lt;center&gt;nginx/1.30.9&lt;/center&gt;\r\n&lt;/body&gt;\r\n&lt;/html&gt;\r\n</code> |
| <code>probes[server:missing_sni].records[6].end_offset</code> | 协议字段 | <code>2695</code> | <code>2711</code> |
| <code>probes[server:missing_sni].records[6].length</code> | 协议字段 | <code>250</code> | <code>266</code> |
| <code>probes[server:missing_sni].records[7].end_offset</code> | 协议字段 | <code>2950</code> | <code>2982</code> |
| <code>probes[server:missing_sni].records[7].length</code> | 协议字段 | <code>250</code> | <code>266</code> |
| <code>probes[server:missing_sni].records[7].start_offset</code> | 协议字段 | <code>2695</code> | <code>2711</code> |
| <code>probes[server:missing_sni].records[8].end_offset</code> | 协议字段 | <code>3038</code> | <code>3070</code> |
| <code>probes[server:missing_sni].records[8].start_offset</code> | 协议字段 | <code>2950</code> | <code>2982</code> |
| <code>probes[server:plaintext_http].response</code> | 协议字段 | <code>HTTP/1.1 400 Bad Request\r\nServer: nginx/1.30.9\r\nDate: Thu, 10 Dec 2026 07:56:32 GMT\r\nContent-Type: text/html\r\nContent-Length: 255\r\nConnection: close\r\n\r\n&lt;html&gt;\r\n&lt;head&gt;&lt;title&gt;400 The plain HTTP request was sent to HTTPS port&lt;/title&gt;&lt;/head&gt;\r\n&lt;body&gt;\r\n&lt;center&gt;&lt;h1&gt;400 Bad Request&lt;/h1&gt;&lt;/center&gt;\r\n&lt;center&gt;The plain HTTP request…</code> | <code>HTTP/1.1 400 Bad Request\r\nServer: nginx/1.30.9\r\nDate: Thu, 10 Dec 2026 07:56:35 GMT\r\nContent-Type: text/html\r\nContent-Length: 255\r\nConnection: close\r\n\r\n&lt;html&gt;\r\n&lt;head&gt;&lt;title&gt;400 The plain HTTP request was sent to HTTPS port&lt;/title&gt;&lt;/head&gt;\r\n&lt;body&gt;\r\n&lt;center&gt;&lt;h1&gt;400 Bad Request&lt;/h1&gt;&lt;/center&gt;\r\n&lt;center&gt;The plain HTTP request…</code> |
| <code>probes[server:unknown_sni].records[6].end_offset</code> | 协议字段 | <code>2731</code> | <code>2715</code> |
| <code>probes[server:unknown_sni].records[6].length</code> | 协议字段 | <code>282</code> | <code>266</code> |
| <code>probes[server:unknown_sni].records[7].end_offset</code> | 协议字段 | <code>3018</code> | <code>2986</code> |
| <code>probes[server:unknown_sni].records[7].length</code> | 协议字段 | <code>282</code> | <code>266</code> |
| <code>probes[server:unknown_sni].records[7].start_offset</code> | 协议字段 | <code>2731</code> | <code>2715</code> |
| <code>probes[server:unknown_sni].records[8].end_offset</code> | 协议字段 | <code>3106</code> | <code>3074</code> |
| <code>probes[server:unknown_sni].records[8].start_offset</code> | 协议字段 | <code>3018</code> | <code>2986</code> |
