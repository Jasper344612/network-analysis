# TLS / HTTP/2 / QUIC / HTTP/3 差分

对比模式为 <code>external</code>。

共 85 处差异。协议字段 60，时序与流量形态 25，可见性 0。计数按 c2s / s2c 显示。

时间测量容差为 5 ms。字节数和计数按实际值比较。

| 覆盖 | psk-chromium133/conn-002.profile.json | psk-ctls133/conn-002.profile.json |
| --- | --- | --- |
| TLS Records | 6 / 9 | 6 / 9 |
| TCP 读块 | 5 / 4 | 5 / 4 |

## TLS 与 QUIC 指纹

| 指纹 | psk-chromium133/conn-002.profile.json | psk-ctls133/conn-002.profile.json |
| --- | --- | --- |
| JA3 字符串 | <code>771,4865-4866-4867-49195-49199-49196-49200-52393-52392-49171-49172-156-157-47-53,65281-17613-45-18-0-35-43-65037-27-10-5-11-16-23-51-13-41,4588-29-23-24,0</code> | <code>771,4865-4866-4867-49195-49199-49196-49200-52393-52392-49171-49172-156-157-47-53,5-65281-43-23-13-10-11-65037-51-17613-18-45-35-27-0-16-41,4588-29-23-24,0</code> |
| JA3 MD5 | <code>cef1c927734969d79700e59744cb347c</code> | <code>8170b29d90379be39f1b3fc1b9769faa</code> |
| JA4 | <code>t13d1517h2_8daaf6152771_b6f405a00624</code> | <code>t13d1517h2_8daaf6152771_b6f405a00624</code> |
| JA4S | <code>t130300_1301_0ee26285a86f</code> | <code>t130300_1301_0ee26285a86f</code> |
| QUIC JA4 | — | — |

| 字段 | 类型 | psk-chromium133/conn-002.profile.json | psk-ctls133/conn-002.profile.json |
| --- | --- | --- | --- |
| <code>tls.ja3.md5</code> | 协议字段 | <code>cef1c927734969d79700e59744cb347c</code> | <code>8170b29d90379be39f1b3fc1b9769faa</code> |
| <code>tls.ja3.string</code> | 协议字段 | <code>771,4865-4866-4867-49195-49199-49196-49200-52393-52392-49171-49172-156-157-47-53,65281-17613-45-18-0-35-43-65037-27-10-5-11-16-23-51-13-41,4588-29-23-24,0</code> | <code>771,4865-4866-4867-49195-49199-49196-49200-52393-52392-49171-49172-156-157-47-53,5-65281-43-23-13-10-11-65037-51-17613-18-45-35-27-0-16-41,4588-29-23-24,0</code> |

## TLS 明文握手与 Record 外层

| 字段 | 类型 | psk-chromium133/conn-002.profile.json | psk-ctls133/conn-002.profile.json |
| --- | --- | --- | --- |
| <code>tls.c2s.handshakes[0].end_offset</code> | 协议字段 | <code>1871</code> | <code>1903</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[1].id</code> | 协议字段 | <code>65281</code> | <code>5</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[1].length</code> | 协议字段 | <code>1</code> | <code>5</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[1].name</code> | 协议字段 | <code>renegotiation_info</code> | <code>status_request</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[2].id</code> | 协议字段 | <code>17613</code> | <code>65281</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[2].length</code> | 协议字段 | <code>5</code> | <code>1</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[2].name</code> | 协议字段 | <code>application_settings</code> | <code>renegotiation_info</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[3].id</code> | 协议字段 | <code>45</code> | <code>43</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[3].length</code> | 协议字段 | <code>2</code> | <code>7</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[3].name</code> | 协议字段 | <code>psk_key_exchange_modes</code> | <code>supported_versions</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[4].id</code> | 协议字段 | <code>18</code> | <code>23</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[4].name</code> | 协议字段 | <code>signed_certificate_timestamp</code> | <code>extended_master_secret</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[5].id</code> | 协议字段 | <code>0</code> | <code>13</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[5].length</code> | 协议字段 | <code>14</code> | <code>18</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[5].name</code> | 协议字段 | <code>server_name</code> | <code>signature_algorithms</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[6].id</code> | 协议字段 | <code>35</code> | <code>10</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[6].length</code> | 协议字段 | <code>0</code> | <code>12</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[6].name</code> | 协议字段 | <code>session_ticket</code> | <code>supported_groups</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[7].id</code> | 协议字段 | <code>43</code> | <code>11</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[7].length</code> | 协议字段 | <code>7</code> | <code>2</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[7].name</code> | 协议字段 | <code>supported_versions</code> | <code>ec_point_formats</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[8].length</code> | 协议字段 | <code>186</code> | <code>218</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[9].id</code> | 协议字段 | <code>27</code> | <code>51</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[9].length</code> | 协议字段 | <code>3</code> | <code>1263</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[9].name</code> | 协议字段 | <code>compress_certificate</code> | <code>key_share</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[10].id</code> | 协议字段 | <code>10</code> | <code>17613</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[10].length</code> | 协议字段 | <code>12</code> | <code>5</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[10].name</code> | 协议字段 | <code>supported_groups</code> | <code>application_settings</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[11].id</code> | 协议字段 | <code>5</code> | <code>18</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[11].length</code> | 协议字段 | <code>5</code> | <code>0</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[11].name</code> | 协议字段 | <code>status_request</code> | <code>signed_certificate_timestamp</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[12].id</code> | 协议字段 | <code>11</code> | <code>45</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[12].name</code> | 协议字段 | <code>ec_point_formats</code> | <code>psk_key_exchange_modes</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[13].id</code> | 协议字段 | <code>16</code> | <code>35</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[13].length</code> | 协议字段 | <code>14</code> | <code>0</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[13].name</code> | 协议字段 | <code>alpn</code> | <code>session_ticket</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[14].id</code> | 协议字段 | <code>23</code> | <code>27</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[14].length</code> | 协议字段 | <code>0</code> | <code>3</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[14].name</code> | 协议字段 | <code>extended_master_secret</code> | <code>compress_certificate</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[15].id</code> | 协议字段 | <code>51</code> | <code>0</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[15].length</code> | 协议字段 | <code>1263</code> | <code>14</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[15].name</code> | 协议字段 | <code>key_share</code> | <code>server_name</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[16].id</code> | 协议字段 | <code>13</code> | <code>16</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[16].length</code> | 协议字段 | <code>18</code> | <code>14</code> |
| <code>tls.c2s.handshakes[0].hello.extensions[16].name</code> | 协议字段 | <code>signature_algorithms</code> | <code>alpn</code> |
| <code>tls.c2s.handshakes[0].length</code> | 协议字段 | <code>1862</code> | <code>1894</code> |
| <code>tls.c2s.records[0].end_offset</code> | 协议字段 | <code>1871</code> | <code>1903</code> |
| <code>tls.c2s.records[0].length</code> | 协议字段 | <code>1866</code> | <code>1898</code> |
| <code>tls.c2s.records[1].end_offset</code> | 协议字段 | <code>1877</code> | <code>1909</code> |
| <code>tls.c2s.records[1].start_offset</code> | 协议字段 | <code>1871</code> | <code>1903</code> |
| <code>tls.c2s.records[2].end_offset</code> | 协议字段 | <code>1935</code> | <code>1967</code> |
| <code>tls.c2s.records[2].start_offset</code> | 协议字段 | <code>1877</code> | <code>1909</code> |
| <code>tls.c2s.records[3].end_offset</code> | 协议字段 | <code>2033</code> | <code>2065</code> |
| <code>tls.c2s.records[3].start_offset</code> | 协议字段 | <code>1935</code> | <code>1967</code> |
| <code>tls.c2s.records[4].end_offset</code> | 协议字段 | <code>2530</code> | <code>2562</code> |
| <code>tls.c2s.records[4].start_offset</code> | 协议字段 | <code>2033</code> | <code>2065</code> |
| <code>tls.c2s.records[5].end_offset</code> | 协议字段 | <code>2561</code> | <code>2593</code> |
| <code>tls.c2s.records[5].start_offset</code> | 协议字段 | <code>2530</code> | <code>2562</code> |

## 读块分片、握手里程碑与关闭时间线

| 字段 | 类型 | psk-chromium133/conn-002.profile.json | psk-ctls133/conn-002.profile.json |
| --- | --- | --- | --- |
| <code>timing.directions.c2s.chunk_lengths</code> | 时序 / 形态 | <code>[1871,64,98,497,31]</code> | <code>[1903,64,98,497,31]</code> |
| <code>timing.directions.c2s.chunks[0].byte_end</code> | 时序 / 形态 | <code>1871</code> | <code>1903</code> |
| <code>timing.directions.c2s.chunks[1].byte_end</code> | 时序 / 形态 | <code>1935</code> | <code>1967</code> |
| <code>timing.directions.c2s.chunks[1].byte_start</code> | 时序 / 形态 | <code>1871</code> | <code>1903</code> |
| <code>timing.directions.c2s.chunks[2].byte_end</code> | 时序 / 形态 | <code>2033</code> | <code>2065</code> |
| <code>timing.directions.c2s.chunks[2].byte_start</code> | 时序 / 形态 | <code>1935</code> | <code>1967</code> |
| <code>timing.directions.c2s.chunks[3].byte_end</code> | 时序 / 形态 | <code>2530</code> | <code>2562</code> |
| <code>timing.directions.c2s.chunks[3].byte_start</code> | 时序 / 形态 | <code>2033</code> | <code>2065</code> |
| <code>timing.directions.c2s.chunks[3].chunk_index</code> | 时序 / 形态 | <code>4</code> | <code>5</code> |
| <code>timing.directions.c2s.chunks[3].event_index</code> | 时序 / 形态 | <code>4</code> | <code>5</code> |
| <code>timing.directions.c2s.chunks[4].byte_end</code> | 时序 / 形态 | <code>2561</code> | <code>2593</code> |
| <code>timing.directions.c2s.chunks[4].byte_start</code> | 时序 / 形态 | <code>2530</code> | <code>2562</code> |
| <code>timing.directions.s2c.chunks[1].chunk_index</code> | 时序 / 形态 | <code>5</code> | <code>4</code> |
| <code>timing.directions.s2c.chunks[1].event_index</code> | 时序 / 形态 | <code>5</code> | <code>4</code> |
| <code>timing.events[4].direction</code> | 时序 / 形态 | <code>c2s</code> | <code>s2c</code> |
| <code>timing.events[5].direction</code> | 时序 / 形态 | <code>s2c</code> | <code>c2s</code> |

## 流量形态与到达间隔

| 字段 | 类型 | psk-chromium133/conn-002.profile.json | psk-ctls133/conn-002.profile.json |
| --- | --- | --- | --- |
| <code>timing.traffic_shape.direction_runs[0].bytes</code> | 时序 / 形态 | <code>1871</code> | <code>1903</code> |
| <code>timing.traffic_shape.direction_runs[2].bytes</code> | 时序 / 形态 | <code>659</code> | <code>162</code> |
| <code>timing.traffic_shape.direction_runs[2].chunks</code> | 时序 / 形态 | <code>3</code> | <code>2</code> |
| <code>timing.traffic_shape.direction_runs[4].bytes</code> | 时序 / 形态 | <code>31</code> | <code>528</code> |
| <code>timing.traffic_shape.direction_runs[4].chunks</code> | 时序 / 形态 | <code>1</code> | <code>2</code> |
| <code>timing.traffic_shape.directions.c2s.chunk_lengths.max</code> | 时序 / 形态 | <code>1871</code> | <code>1903</code> |
| <code>timing.traffic_shape.directions.c2s.chunk_lengths.mean</code> | 时序 / 形态 | <code>512.2</code> | <code>518.6</code> |
| <code>timing.traffic_shape.directions.c2s.chunk_lengths.p90</code> | 时序 / 形态 | <code>1321.4</code> | <code>1340.6000000000001</code> |
| <code>timing.traffic_shape.initial_burst.bytes</code> | 时序 / 形态 | <code>1871</code> | <code>1903</code> |

## QUIC Initial 与传输参数

缺少可比较的数据。
