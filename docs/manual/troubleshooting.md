# 部署排障手册

本文面向**已经部署或准备上线**的运维/集成同学，把启动失败、数据面异常、
控制面/指标不可用和日志排查集中到一处。指标全量定义见
[observability.md](observability.md)，参数单位见
[parameters.md](parameters.md)，告警阈值与决策树见
[../RUNBOOK.md](../RUNBOOK.md)。

> 版本：与 `main` 0.5.0 同步（含 V05-01…V05-07 trace 缓存/可观测/导出/运行时
> JSONL/性能容量工作包与 vendored tracekit `v0.5.0`；P13 指标 + P14 指标契约 +
> W-10 TUN 帧统计）。指标族名、类型、必需标签由
> [`tests/contract/metrics_contract_test.go`](../../tests/contract/metrics_contract_test.go)
> 固定；trace 事件名由 `internal/trace/kit.go` 的常量和
> `internal/trace/kit_test.go` 固定。

## 1. 五分钟分诊

按顺序做，最多 5 分钟就能判断问题在**进程、数据面、控制面还是观测面**：

```sh
# 1) 进程在不在、版本对不对
pgrep -a tun-cake
tun-cake -version

# 2) 最近的进程日志（text 或 json）
journalctl -u tun-cake --since '-10 min' --no-pager | tail -100

# 3) 控制面还能不能查（默认 ./out/tun-cake.sock）
tun-cake status -json | jq '{uptime_ns, snapshot_at, queue_depth_packets, queue_depth_bytes, flow_count}'

# 4) 指标/健康检查（仅在开了 -metrics-listen 时）
curl -s 127.0.0.1:9090/healthz
curl -s 127.0.0.1:9090/metrics | grep -E '^tun_cake_(up|snapshot_age_seconds|queue_depth|drop_ratio)'

# 5) trace 是否在落盘（默认 ./out/tracekit-*.ndjson）
ls -l out/tracekit-*.ndjson 2>/dev/null | tail -3
```

判读：

| 观察 | 结论 | 下一步 |
|---|---|---|
| 进程不存在 | 启动失败或已退出 | 看 §2；`journalctl` 里找退出前的最后一条 error |
| 进程在，控制面 `connect ... is tun-cake -run active?` | `-run` 未开或 `-socket` 不匹配 | 核对 `-run`、`-socket`、运行用户权限 |
| `/healthz` 503 | 还没有发布第一份快照 | 等一个 `-stats-interval`（默认 1s）；看 `snapshot_age_seconds` |
| `/metrics` 连不上 | `-metrics-listen` 未开或 bind 失败 | 看日志 `metrics listener ready` / `metrics server` |
| `snapshot_age_seconds` 持续增大 | 引擎快照发布停滞 | 看 `runner error`、引擎 goroutine 是否卡住 |
| 有流量但 `packets_total` 不涨 | 包没进数据面（路由/TUN/方向） | 检查路由、`ip -s link show`、ingress 丢包 |

## 2. 启动失败

启动阶段的错误都会以 `tun-cake: <原因>` 打到 stderr，退出码 `1`（flag
解析失败为 `2`）。常见原因：

| 现象 / 日志 | 可能原因 | 处理 |
|---|---|---|
| `open TUN: ... operation not permitted`（含 `failed to set MTU of TUN device`） | 非 root 或缺 `CAP_NET_ADMIN`；附着已有 TUN 时还需改 MTU 的权限 | 用 root，或给二进制/单元补 `CAP_NET_ADMIN` |
| `open TUN: ... /dev/net/tun does not exist` | 主机/容器没有 TUN 设备节点 | `modprobe tun` 并创建 `/dev/net/tun`；容器用 `--device /dev/net/tun` |
| `open TUN: device or resource busy` | 同名 TUN 已被占用 | 换名字或停掉占用进程 |
| `attached` 成功但 netns 内计数不动 | TUN 与守护进程不在同一 netns；进程会在自己的 netns 新建同名设备 | 用 `ip netns exec` 启动；`ip netns identify <pid>` 核对 |
| `config: ...` / `invalid value ...` | 配置校验失败、枚举拼错、`target > interval` | 按报错修；`-config` 文件与 flag 冲突时注意优先级 |
| `tracekit: invalid level "..."` | `-trace-level` 拼写错误 | 用 `trace\|debug\|info\|warn\|error\|fatal` |
| `trace-capacity must be >= 0` / `<= 1048576` | `-trace-capacity` 越界 | 用 `0`（默认 32768）或 `1…1048576`；正值由 tracekit 向上取整到 2 的幂 |
| `trace-flush must be >= 0` / `<= 10s` | `-trace-flush` 越界 | 用 `0`（默认 100ms）或 `1ms…10s`；非零 `<1ms` 会钳到 `1ms` 并告警 |
| `tracekit: ... permission denied` | `-trace-dir` 不可写 | 改目录权限，或 `-trace-dir ''` 只保留内存环 |
| `metrics listen ...: address already in use` | 端口被占用 | 换端口；看是否已有实例 |
| `control: listen ...: address already in use` | socket 残留或已有实例 | 停旧实例或换 `-socket` |
| `control: connect ... is tun-cake -run active?` | 查询时守护进程没开 | 先 `-run`，并确认 `-socket` 一致 |
| 启动即退出但无日志 | stderr 被 systemd 吞掉 / 前台重定向 | `journalctl -u tun-cake -o cat`；或前台直接跑一次 |

最小启动自检（不碰数据面）：

```sh
tun-cake -config /etc/tun-cake/config.json      # 只校验配置并回显
sudo tun-cake -run -tun tun-cake0 -metrics-listen 127.0.0.1:9090
```

## 3. 运行期症状

### 3.1 吞吐与丢包

| 症状 | 先看什么 | 常见原因 | 处理 |
|---|---|---|---|
| 实际吞吐远高于 `-rate` | `rate(tun_cake_bytes_total[1m])` | 内部是 B/s 还是 bit/s 弄反；底层还有 qdisc | 核对 `-rate` 单位；底层改 `noqueue` |
| 吞吐上不去，`overlimit` 增长 | `drop_reasons_total{reason="overlimit"}` | 整形速率低于业务需求 | 提高 `-rate` 或降低上游 |
| `blue` 丢弃为主 | `drop_reasons_total{reason="blue"}`、`drop_ratio` | 持续拥塞，Cobalt/BLUE 在控队列 | 正常 AQM 行为；结合队列深度看是否需要扩容 |
| `buffer` 增长 | `drop_reasons_total{reason="buffer"}`、`queue_depth_bytes` | backlog 超过 `-limit`/bufferLimit，从最长队列丢包 | 提高 `-limit` 或降速；先看内存预算 |
| `ingress` 增长 | `drop_reasons_total{reason="ingress"}` | TUN reader 比引擎快，入口 channel 满 | 配置文件调大 `ingress_queue`/`batch_size`，或降低上游突发 |
| 大量丢包但 `drops_total` 为 0 | `ingress` | ingress 丢包**不进入** `drops_total` | 同上；这是独立计数 |
| `ack` 非 0 | `drop_reasons_total{reason="ack"}` | 只有 `-ack-filter filter\|aggressive` 才会出现 | 正常去重；确认业务重传没有异常 |

> `drops_total` 是 `blue+overlimit+ack+buffer` 的聚合，**不含 ingress**；
> 不要把 `drops_total` 与 `drop_reasons_total` 相加。

### 3.2 时延与队列

| 症状 | 先看什么 | 常见原因 | 处理 |
|---|---|---|---|
| `queue_depth_bytes` 持续升高 | `tun_cake_queue_depth_*`、`tin_backlog_bytes` | 上游持续超速，AQM 来不及排空 | 降速或扩容；结合 `drop_ratio` |
| RTT 分位高 | `histogram_quantile(0.99, ...tun_cake_rtt_seconds_bucket...)` | bufferbloat；target 相对 RTT 过大 | 降 target/速率；看 `tin_target_seconds` |
| 平均驻留高但无丢包 | `tun_cake_rtt_seconds_sum/_count` | 队列刚开始堆积，AQM 还未触发 | 提前告警，不要等丢包 |
| 单 tin 积压 | `tun_cake_tin_backlog_bytes`、`tin_drop_ratio` | 某类流量挤占，DRR 权重/分类不均 | 调整 `-tin`/DSCP 分类或限速 |
| `avg_delay`/`peak_delay` 为 0 | 是否有交付包 | 没有 dequeue 样本；或刚重启 | 先确认 `packets_total` 增长；峰值重启归零 |

> RTT 指标是**引擎内入队→出队 sojourn**，不是端到端 TCP RTT；端到端时延
> 需在对端测量。`peak_delay` 是进程生命周期内最大值。

### 3.3 ECN 与分类

| 症状 | 先看什么 | 常见原因 | 处理 |
|---|---|---|---|
| ECN 标记为 0 | `tun_cake_ecn_marks_total` | 包未带 ECT，或 `-ecn=false` | 确认两端 ECN 能力；检查 `-ecn` |
| ECN 标记高、丢包低 | `ecn_marks_total` vs `drops_total` | ECN 正在替代丢包 | 通常是健康信号；看接收端是否降速 |
| 分类命中率低 | `tun_cake_classify_hit_ratio` | 短连接/扫描/五元组频繁变化 | 观察为主；确认业务是否符合预期 |
| `active_flows{state="idle"}` 很高 | `tun_cake_flows` | `-conn-timeout` 长，短连接多 | 缩短 `-conn-timeout`；idle 不代表故障 |

## 4. 控制面与指标面

| 症状 | 检查 | 处理 |
|---|---|---|
| `status`/`flows` 连不上 | `-socket` 路径、运行用户、socket 权限 | 用同一用户执行；必要时 `-socket /run/tun-cake.sock` |
| `/metrics` 404 | 路径拼错（只支持 `/metrics`、`/healthz`、`/status`） | 用正确路径；只允许 GET/HEAD |
| `/metrics` 405 | 用了 POST | 改 GET |
| `/healthz` 503 | 首份快照未发布 | 等 `-stats-interval`；确认 `runner` 已启动 |
| `snapshot_age_seconds` 变大 | `-stats-interval`、引擎阻塞、发布失败 | 看 `runner error`；确认没有长时间 stop-the-world |
| `tun_cake_up 0` | 从未 publish | 同 `/healthz`；检查控制面/指标是否真的挂上 |
| Grafana 面板全空 | 数据源/实例标签 | 导入时选 Prometheus 数据源；核对 scrape target |

`-metrics-listen` 默认关闭；开启后建议只绑 `127.0.0.1` 或内网，**不要直接
暴露公网**。`/metrics` 返回的是**最新快照**，抓取间隔小于
`-stats-interval` 不会得到更新的数字。

需要把队列时延、丢弃、DRR 分配和连接表规模留成文件时，用
`-export-json <path>`（见
[observability.md §3](observability.md#3-运行时-jsonl-导出)）。它按固定间隔
追加一行 JSON，并发出 `runtime.export` trace 事件，适合和 `queue.*` 事件按
`trace_id` 对齐。

## 5. 日志排查

### 5.1 开关

```sh
sudo ./tun-cake -run -log-level debug        # 文本，排障
sudo ./tun-cake -run -log-format json        # JSON，接入日志平台
```

级别/格式非法会在启动时直接失败。进程日志（`log/slog`）和 tracekit 的
NDJSON 是两条独立通道：日志回答“进程发生了什么”，trace 回答“每个包/连接
发生了什么”。

### 5.2 稳定日志消息

| msg | 级别 | 关键字段 | 含义 |
|---|---|---|---|
| `config loaded` | info | `path` | 已加载配置文件 |
| `attached` | info | `tun`、`mtu`、`rate_bits` | TUN 已打开 |
| `trace session started` | info | `trace_id`、`dir` | trace 会话开始，`trace_id` 用于关联 NDJSON |
| `control socket ready` | info | `path` | 控制面就绪 |
| `metrics listener ready` | info | `addr` | HTTP 指标端点就绪（实际监听地址） |
| `runtime export ready` | info | `path`、`interval` | 运行时 JSONL 导出已打开 |
| `runtime export failed` | warn | `path`、`err` | 运行时 JSONL 写盘失败，样本被丢弃 |
| `runner error` | error | `stage`、`err` | 数据面读写/出队失败；`stage` 为 `source.read`、`sink.write`、`engine.dequeue` |
| `control server` | error | `err` | 控制面 accept/serve 失败 |
| `metrics server` | error | `err` | HTTP 退出/监听失败 |

### 5.3 JSON 日志常用 jq

以下配方要求 `-log-format json`（默认是 text）：

```sh
# 只看 error
journalctl -u tun-cake -o cat | jq -c 'select(.level=="ERROR")'

# 按 msg 统计最近日志
journalctl -u tun-cake -o cat --since '-1 hour' | jq -r '.msg' | sort | uniq -c | sort -rn

# runner error 的 stage 分布
journalctl -u tun-cake -o cat | jq -r 'select(.msg=="runner error") | .stage' | sort | uniq -c

# 抓 trace_id 后去 NDJSON 里按 trace 关联
journalctl -u tun-cake -o cat | jq -r 'select(.msg=="trace session started") | .trace_id'
```

常见 `runner error`：

| stage | 含义 | 处理 |
|---|---|---|
| `source.read` | TUN 读失败 | 设备被删/权限/驱动问题；看内核日志 |
| `engine.dequeue` | 引擎出队失败 | 通常是内部状态或内存问题；保留 trace 复现 |
| `sink.write` | TUN 写失败 | MTU/帧长、对端关闭、设备消失 |

## 6. metrics 含义表

> 完整清单与 PromQL 见 [observability.md §2.2](observability.md#22-指标清单)。
> 本表按“排障时怎么读”组织；指标名/类型/标签受 P14 契约测试保护。

| 指标 | 类型 | 含义 | 排障判读 |
|---|---|---|---|
| `tun_cake_build_info` | gauge | 恒为 1，带 `version` | 确认线上版本 |
| `tun_cake_up` | gauge | 是否有快照 | 0 = 引擎未发布，等同 `/healthz` 503 |
| `tun_cake_uptime_seconds` | gauge | 进程运行时间 | 突然变小 = 重启 |
| `tun_cake_snapshot_age_seconds` | gauge | 最新快照年龄 | 持续增大 = 发布停滞/引擎卡住 |
| `tun_cake_packets_total` | counter | 已交付包数 | `rate()` 看 pps；不涨先查路由/TUN |
| `tun_cake_bytes_total` | counter | 已交付线上字节 | `rate()` 看吞吐 |
| `tun_cake_drops_total` | counter | AQM/队列丢弃总数（不含 ingress） | 看 `rate()`，按 `drop_reasons_total` 归因 |
| `tun_cake_ack_dropped_bytes_total` | counter | ACK filter 省掉的上行字节 | 与 `drop_reasons_total{reason="ack"}` 包数×ACK 长度对账 |
| `tun_cake_ecn_marks_total` | counter | CE 标记数 | 高而丢包低通常是健康信号 |
| `tun_cake_drop_ratio` | gauge | 累计丢包率（含 ingress） | >5% 警告，>20% 严重（见告警规则） |
| `tun_cake_aqm_drop_ratio` | gauge | 累计 AQM 丢包率（不含 ingress） | 与 `drop_ratio` 差值 = ingress 占比 |
| `tun_cake_queue_depth_packets` | gauge | 当前排队包数 | 持续升高 = 上游超速/排空慢 |
| `tun_cake_queue_depth_bytes` | gauge | 当前排队字节 | 结合 `-limit` 与内存预算 |
| `tun_cake_tun_rx_packets_total` | counter | 从 TUN 读到的帧数 | 与 `packets_total` 对比，判断入口是否在丢包前就停了 |
| `tun_cake_tun_rx_bytes_total` | counter | 从 TUN 读到的三层字节 | `rate()` 与链路/策略带宽对照 |
| `tun_cake_tun_tx_packets_total` | counter | 写入 TUN 的帧数 | 与 `packets_total` 对照，定位出口写入问题 |
| `tun_cake_tun_tx_bytes_total` | counter | 写入 TUN 的三层字节 | 与接收侧/上游速率对照 |
| `tun_cake_tun_rx_errors_total` | counter | TUN 读失败次数 | 持续增长 = 设备关闭/缓冲/驱动异常 |
| `tun_cake_tun_tx_errors_total` | counter | TUN 写失败次数 | Wintun 环满或设备异常；结合 `runner.error` 日志 |
| `tun_cake_requests_total` | counter | W-I 车队别名：已交付包数 | 等同 `tun_cake_packets_total`，统一探针读这一族 |
| `tun_cake_errors_total` | counter | W-I 车队别名：丢弃 + TUN 错误 | 增长时再拆 `drop_reasons_total` 与 TUN 错误定位 |
| `tun_cake_latency_ms_p99` | gauge | W-I 车队别名：RTT 代理 p99（ms） | 桶上界，和 `histogram_quantile` 交叉核对 |
| `tun_cake_drop_reasons_total` | counter | `blue/overlimit/ack/buffer/ingress` 明细 | 逐项 `rate()` 定位丢弃机制 |
| `tun_cake_classify_packets_total` | counter | 分类 `hit/miss` | miss 高 = 新流/五元组变化 |
| `tun_cake_classify_hit_ratio` | gauge | 命中率 0..1 | 短连接场景天然低，不宜单独分页 |
| `tun_cake_active_queues` | gauge | 非空队列数 | 高低本身不代表故障 |
| `tun_cake_flows` | gauge | `active/idle` 连接数 | idle 受 `-conn-timeout` 影响 |
| `tun_cake_connections_total` | counter | `new/closed/abnormal` 连接生命周期 | `new` 与 `closed+abnormal` 的差 = 当前未退休代际；`abnormal` 增长看流表碰撞 |
| `tun_cake_tin_sent_packets_total` | gauge | 每 tin 交付包数 | 名字带 `_total` 但是 gauge，重启归零 |
| `tun_cake_tin_sent_bytes_total` | gauge | 每 tin 交付字节 | 同上 |
| `tun_cake_tin_dropped_packets_total` | gauge | 每 tin 丢弃 | 定位哪类流量被丢 |
| `tun_cake_tin_ecn_marks_total` | gauge | 每 tin CE 标记 | 定位哪类流量在拥塞 |
| `tun_cake_tin_drop_ratio` | gauge | 每 tin 丢包率 | 突增的 tin 优先排查 |
| `tun_cake_tin_backlog_bytes` | gauge | 每 tin 排队字节 | 单 tin 积压 = 分类/权重问题 |
| `tun_cake_tin_queued_packets` | gauge | 每 tin 排队包数 | 与 backlog 对照看包大小 |
| `tun_cake_tin_avg_delay_seconds` | gauge | 每 tin 平均 sojourn | 累计平均；新样本会继续拉平 |
| `tun_cake_tin_peak_delay_seconds` | gauge | 每 tin 峰值 sojourn | 自启动累计，重启归零 |
| `tun_cake_tin_base_delay_seconds` | gauge | 每 tin 平滑 RTT 代理（EWMA sojourn） | `-rtt-auto` 的输入；明显低于峰值属正常 |
| `tun_cake_tin_target_seconds` | gauge | Cobalt target | 与实测驻留对比判断 bufferbloat |
| `tun_cake_tin_interval_seconds` | gauge | Cobalt 控制间隔 | 与 `-interval`/`-rtt` 对照 |
| `tun_cake_tin_ack_dropped_bytes_total` | gauge | 每 tin 被 ACK filter 省掉的字节 | 名字带 `_total` 但是 gauge，重启归零 |
| `tun_cake_tin_classify_packets_total` | counter | 每 tin `hit/miss` | 定位分类问题 |
| `tun_cake_tin_active_flows` | gauge | 每 tin `sparse/bulk/decaying` | 看调度状态分布 |
| `tun_cake_rtt_seconds` | histogram | 全局 sojourn 直方图 | `histogram_quantile()` 看 p50/p90/p99 |
| `tun_cake_tin_rtt_seconds` | histogram | 每 tin sojourn 直方图 | 定位是哪个 tin 的时延 |
| `tun_cake_trace_capacity` | gauge | tracekit ring 配置容量（槽位） | 对照 `-trace-capacity`；正值由 tracekit 取整到 2 的幂 |
| `tun_cake_trace_ring_len` | gauge | ring 当前保留事件数 | 接近容量说明消费跟不上或流量高；满时看 `dropped_total` |
| `tun_cake_trace_emitted_total` | counter | 已被 ring 接受的事件数 | 事件产生速率；与 `written_total`/`dropped_total` 对账 |
| `tun_cake_trace_dropped_total` | counter | ring 覆盖/槽位竞争丢弃事件数 | 持续增长 = 事件被覆盖；不是数据面丢包，可降 trace 级别或容量 |
| `tun_cake_trace_truncated_total` | counter | 放不进槽位而被截断的事件数 | 大 kv 字段导致；检查事件字段长度 |
| `tun_cake_trace_written_total` | counter | 成功写入 NDJSON 的事件行数 | 与 `emitted_total` 对比看落盘进度 |
| `tun_cake_trace_write_errors_total` | counter | sink 写入/Flush 错误数 | 增长 = 磁盘满/权限/IO 错误；查 `trace-dir` 与磁盘空间 |
| `tun_cake_trace_rejected_total` | counter | tracer 关闭后被拒绝的 Emit 数 | 关闭阶段出现属正常；持续增长检查生命周期 |
| `tun_cake_trace_segments_total` | counter | tracekit sink 已创建分段数 | 按 8 MiB 轮转累计；不自动删除旧段（KI-09） |
| `tun_cake_trace_persist` | gauge | 是否启用落盘（1/0） | 0 = `-trace-dir ""` 仅内存；此时磁盘计数恒 0 |
| `tun_cake_trace_closed` | gauge | tracer 是否已关闭（1/0） | 1 = 已关闭；进程退出前可观察 |
| `tun_cake_trace_segment_files` | gauge | 目录中 `tracekit-*.ndjson` 文件数 | 宿侧只读扫描；仅内存或扫描失败为 0 |
| `tun_cake_trace_segment_bytes` | gauge | 目录中 `tracekit-*.ndjson` 总字节 | 宿侧只读扫描；估算磁盘预算/配置外部轮转 |

读法要点：

- counter 用 `rate()`/`increase()`；gauge 直接看当前值。
- `tun_cake_tin_*_total` 实际类型是 gauge（历史原因），仍单调递增，但重启
  会归零，不要依赖类型元数据自动推断。
- 直方图用 `_bucket` + `histogram_quantile`，不要对 `_sum` 直接求分位；
  平均驻留用 `rate(_sum)/rate(_count)`。
- 所有数字都来自最新快照；`snapshot_age_seconds` 比 scrape 间隔大时，
  先解决发布问题再看业务指标。

## 7. trace 接入点核对

trace 默认写到 `./out/tracekit-<时间戳>-<分段>.ndjson`，`-trace-dir ''`
时只在内存环中保留。每行固定带 `v`、`ts`、`ts_ns`、`level`、`trace`、
`span`、`parent`、`event`、`kv`；duration 字段（如 `sojourn`、`uptime`、
`age`）以**纳秒整数**写入 `kv`。缓存默认 `-trace-capacity 32768`、
`-trace-flush 100ms`，仅在非法值启动时失败；配置与磁盘预算见
[observability.md §5](observability.md#5-trace-缓存配置与磁盘预算)。

### 7.1 事件词汇（与 `internal/trace/kit.go` 一致）

| event | 级别 | `kv` 字段 | 触发点 / 含义 |
|---|---|---|---|
| `session.start` | info | `trace_id`、`tun`、`mtu`、`rate`、`ecn` | daemon 启动、trace 会话建立 |
| `session.stop` | info | `trace_id`、`uptime` | 正常或异常退出前 |
| `session.error` | error | `err` | runner 返回非取消错误 |
| `engine.error` | error | `err` | `engine.New` 失败 |
| `control.error` | error | `err` | 控制面 listen/serve 失败 |
| `metrics.error` | error | `err` | metrics listen 失败 |
| `runner.error` | error | `stage`、`err` | TUN 读/写或出队失败；与同名日志同源 |
| `runtime.export` | debug / warn / error | `path`、`schema`、`sequence`、`flows`、`queue_depth_bytes`、`drops`、`ingress_drops`；失败时 `err` | 运行时 JSONL 成功追加一行（debug）、写盘失败（warn）或启动失败（error） |
| `queue.enqueue` | info | `flow`、`tin`、`len`、`deficit` | 包进入引擎队列 |
| `queue.dequeue` | info | `flow`、`tin`、`len`、`sojourn`、`deficit` | 包出队交付 |
| `queue.drop` | warn | `flow`、`tin`、`len`、`reason`、`sojourn` | Cobalt/BLUE/overlimit/buffer 丢弃 |
| `queue.mark` | info | `flow`、`tin`、`len`、`sojourn` | ECN CE 标记 |
| `queue.empty` | info | `flow`（当前实现不填 `tin`，恒为 0） | 某 flow 队列排空 |
| `tin.select` | debug | `flow`、`tin`、`deficit` | DRR++ 选 tin |
| `flow.new` | info | `flow`、`tin`、`proto`、`src`、`dst`、`sport`、`dport`、`packets`、`bytes`、`age`、`state` | 新连接进入 flow 表（`state=sparse`） |
| `flow.close` | info | 同上 | 活跃连接队列排空并转 idle（`state=idle`） |
| `ack.filter` | info | `flow`、`tin`、`len`、`sojourn`、`proto`、`src`、`dst`、`sport`、`dport`、`packets`、`bytes`、`age`、`state` | 冗余 ACK 被过滤（`state=ack_filter`） |

说明：

- `sport`/`dport` 只在 `proto=tcp|udp` 时输出；`proto` 取值为
  `tcp/udp/icmp/icmpv6/other`。
- `queue.empty` 只带 `flow`，当前实现不填 `tin`（恒为 0），不要用它区分 tin。
- `queue.drop` 的 `reason` 取值：`congested/blue/overlimit/ack_filter/buffer/none`。
- `flow.close` 不等于连接表过期删除，它表示“活跃 flow 的队列排空”；真正的
  idle 保留由 `-conn-timeout` 控制。

### 7.2 用 NDJSON 排查

```sh
# 事件计数
jq -r '.event' out/tracekit-*.ndjson | sort | uniq -c | sort -rn

# 所有 warn/error（含丢包原因）
jq -c 'select(.level=="warn" or .level=="error") | {event, trace, kv}' out/tracekit-*.ndjson

# 某个 trace 的完整轨迹
jq -c 'select(.trace=="0x...")' out/tracekit-*.ndjson

# dequeue sojourn（ns）分布
jq -r 'select(.event=="queue.dequeue") | .kv.sojourn' out/tracekit-*.ndjson \
  | sort -n | awk '{a[NR]=$1} END{if(NR) printf "p50=%dns p99=%dns n=%d\n", a[int(NR*0.5)], a[int(NR*0.99)], NR}'
```

事件名与日志字段如果对不上，优先以
`internal/trace/kit.go`、`internal/trace/kit_test.go` 和 P14 的指标契约为准；
文档变更请同步更新本节与 [observability.md §4](observability.md#4-与-tracekit-的分工)。

### 7.3 内置只读导出（`tun-cake trace export`）

优先用内置只读子命令导出 NDJSON 分段，无需外部 tracekit CLI 或 shell：

```sh
# 默认 json-array，按事件/级别过滤
tun-cake trace export --dir ./out --event 'queue.*' --level warn

# CSV / logfmt
tun-cake trace export --dir ./out --last 10m --format csv -o recent.csv
tun-cake trace export --dir ./out --trace 0x10 --format logfmt

# 遇到坏行默认失败退出 1；确认可忽略坏行时显式跳过
tun-cake trace export --dir ./out --skip-bad --limit 100

# 聚合：p95 / count / avg，按字段分组并取前 N
tun-cake trace export --dir ./out --agg p95 --agg-field dur --group-by event --top 5
tun-cake trace export --dir ./out --agg count --group-by kv:queue --format logfmt

# V05-05 运行时 JSONL：单独 --runtime 输入，按 trace_id/时间窗对齐
tun-cake trace export --runtime ./runtime.jsonl --trace 0x10 --last 10m --format csv
tun-cake trace export --runtime ./runtime.jsonl --agg sum --agg-field queue.depth_bytes --group-by trace
```

- 三种格式：`json-array`（默认，单数组，空 `[]`）、`csv`（固定表头
  `ts,ts_ns,level,event,trace,span,parent,kv`，`parent=0` 输出空串）、
  `logfmt`（`kv` 按 key 排序，`parent=0` 省略）。
- 用法/校验错误退出 `2`，运行/IO/解码错误退出 `1`，`-h` 退出 `0`；错误前缀
  `tun-cake trace export: `。缺失 `--dir`/`--file` 或 `--dir` 非目录属运行
  错误；空目录合法。
- 聚合：`--agg count|sum|avg|p95`，`--agg-field` 默认 `dur`，
  `--group-by level|event|trace|span|parent|kv:KEY`，`--top N`；输出固定
  `agg,field,group_by,group,value,events,samples,skipped`，`p95` 为
  nearest-rank；缺少 `--agg` 却传 `--agg-field`/`--group-by`/`--top` 退出 2。
- 运行时 JSONL：`--runtime FILE` 只读取 `tun-cake.runtime/v1`，不能与
  `--dir`/`--file` 混用，也不支持 `--event`/`--level`/`--span`/`--kv`。
  按 `trace_id` 与 `--from`/`--to`/`--last` 对齐；保留 `counter_reset` 并
  标注 `sequence_gap`/`sequence_missing`（按 `trace_id` 跨文件、过滤前计算）。
  坏行报 `FILE:LINE`（`--skip-bad` 跳过），schema 不匹配/缺失文件/目录来源
  退出 1；`-o` 拒绝覆盖 runtime 输入。聚合默认字段 `global.packets`，支持
  `queue.depth_bytes` 等点分路径，`--group-by trace|sequence|version|schema|kv:KEY`。
- golden：事件导出固定在 `tests/contract/testdata/v05/golden/`（更新
  `-update-v05-golden`），运行时导出固定在
  `tests/contract/testdata/v05/golden-runtime/`（更新
  `-update-v05-runtime-golden` 或 `V05_RUNTIME_GOLDEN_UPDATE=1`）；普通
  `go test` 只读比较，归一化规则见各自 golden README。
- 导出只读：不修改输入内容或 mtime，`-o` 拒绝覆盖任一输入分段或 runtime
  输入文件。完整 flag 见
  [cli.md §3.3](cli.md#33-trace-export只读离线导出)。
- 版本口径：0.5.0 的 `third_party/tracekit` 固定到上游 tag `v0.5.0`
  (library-only)；NDJSON 事件词汇与 schema 与 0.4.0 相同，既有导出命令
  无需改动。既有 V05-04/V05-05 golden 输出不变，漂移由
  `scripts/check-vendored-tracekit.sh` 检查。

## 8. 收集诊断包

报障时请附上（注意先确认配置里没有敏感信息）：

```sh
{
  tun-cake -version
  echo '--- status ---'; tun-cake status -json 2>&1
  echo '--- healthz ---'; curl -s 127.0.0.1:9090/healthz
  echo '--- metrics ---'; curl -s 127.0.0.1:9090/metrics
  echo '--- link ---'; ip -s link show dev tun-cake0
  echo '--- logs ---'; journalctl -u tun-cake --since '-30 min' --no-pager
  echo '--- trace dir ---'; ls -l out/tracekit-*.ndjson 2>/dev/null
} > tun-cake-diag.txt 2>&1
```

## 9. 相关文档

- TUN 权限/命名空间、缓冲预算与 AQM 调参： [ops-runbook.md](ops-runbook.md)
- 指标/日志/健康检查全量： [observability.md](observability.md)
- 部署模型、systemd、检查清单： [deployment.md](deployment.md)
- 参数单位与默认值： [parameters.md](parameters.md)
- 告警分级、决策树、JSON 样例： [../RUNBOOK.md](../RUNBOOK.md)
- 性能基线与复现： [../benchmarks.md](../benchmarks.md)
- 集成/契约测试覆盖： `tests/integration/README.md`、`tests/contract/README.md`
