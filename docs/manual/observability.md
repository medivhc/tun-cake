# 日志与指标（运维）

本文说明**进程日志**和**只读指标端点**。连接级查询（`status` / `flows`）见
[cli.md](cli.md)；启动失败、丢包/时延异常和日志 jq 配方见
[troubleshooting.md](troubleshooting.md)。

## 1. 日志

日志使用 Go 标准库 `log/slog`，默认写 stderr，不引入额外依赖。

| 开关 | 默认 | 取值 |
|---|---|---|
| `-log-level` | `info` | `debug\|info\|warn\|error` |
| `-log-format` | `text` | `text\|json` |

排障时用 `-log-level debug`；接入日志平台时用 `-log-format json`。级别或格式
非法会在启动时直接失败，避免拼写错误静默生效。

```bash
# 人类可读
sudo ./tun-cake -run -log-level debug

# JSON，便于 fluent-bit / vector / journald 采集
sudo ./tun-cake -run -log-format json -log-level info
```

稳定的日志消息：

| msg | 级别 | 关键字段 | 含义 |
|---|---|---|---|
| `config loaded` | info | `path` | 已加载配置文件 |
| `attached` | info | `tun`, `mtu`, `rate_bits` | TUN 已打开 |
| `trace session started` | info | `trace_id`, `dir` | trace 会话开始；`trace_id` 可关联 NDJSON |
| `control socket ready` | info | `path` | Unix 控制面就绪 |
| `metrics listener ready` | info | `addr` | HTTP 指标端点就绪（`addr` 为实际监听地址） |
| `runtime export ready` | info | `path`, `interval` | 运行时 JSONL 导出已打开 |
| `runtime export failed` | warn | `path`, `err` | 运行时 JSONL 写盘失败 |
| `runner error` | error | `stage`, `err` | TUN 读/写或出队失败 |
| `control server` | error | `err` | 控制面 accept 失败 |
| `metrics server` | error | `err` | HTTP 退出/监听失败 |

tracekit 的 NDJSON 事件（`queue.*`、`session.*` 等）与进程日志是两条独立
通道，见 [README](../../README.md#tracing)。

## 2. HTTP 指标端点

`-metrics-listen` 为空时禁用；需要时绑定一个本地地址：

```bash
sudo ./tun-cake -run -metrics-listen 127.0.0.1:9090
```

| 路径 | 内容 |
|---|---|
| `GET /metrics` | Prometheus text exposition（`text/plain; version=0.0.4`） |
| `GET /healthz` | 首份快照发布后返回 `200 ok`，此前 `503` |
| `GET /status` | 与 `tun-cake status -json` 相同的 JSON 对象 |

只允许 `GET`/`HEAD`，其他方法返回 `405` 并带 `Allow: GET, HEAD`。端点只读
最新快照，不进入数据面 goroutine。**默认不开启**；开启时建议只绑
`127.0.0.1` 或内网地址，不要直接暴露到公网。

### 2.1 健康检查语义

- `/healthz` 的 `503` 表示引擎还**没有发布第一份快照**（刚启动，或
  `stats_interval` 过长），不是进程存活探针的替代品。
- `tun_cake_up` 与 `/healthz` 同步：有快照为 `1`，否则为 `0`。
- `tun_cake_snapshot_age_seconds` 可判断指标是否陈旧；持续增大说明引擎
  快照发布停滞。

### 2.2 指标清单

| 指标 | 类型 | 标签 | 说明 |
|---|---|---|---|
| `tun_cake_build_info` | gauge | `version` | 恒为 `1`，用于版本关联 |
| `tun_cake_up` | gauge | — | 是否已有快照 |
| `tun_cake_uptime_seconds` | gauge | — | 进程运行时间 |
| `tun_cake_snapshot_age_seconds` | gauge | — | 最新快照年龄 |
| `tun_cake_packets_total` | counter | — | 已交付包数 |
| `tun_cake_bytes_total` | counter | — | 已交付线上字节 |
| `tun_cake_drops_total` | counter | — | AQM/队列丢弃总数 |
| `tun_cake_ecn_marks_total` | counter | — | CE 标记总数 |
| `tun_cake_drop_ratio` | gauge | — | 累计丢包率，含 ingress：`(drops+ingress)/(packets+drops+ingress)` |
| `tun_cake_aqm_drop_ratio` | gauge | — | 累计 AQM 丢包率，不含 ingress：`drops/(packets+drops)` |
| `tun_cake_queue_depth_packets` | gauge | — | 引擎当前排队包数 |
| `tun_cake_queue_depth_bytes` | gauge | — | 引擎当前排队线上字节 |
| `tun_cake_tun_rx_packets_total` | counter | — | 从 TUN 设备读到的 IP 帧数 |
| `tun_cake_tun_rx_bytes_total` | counter | — | 从 TUN 设备读到的三层字节数（不含 packet-info 前缀） |
| `tun_cake_tun_tx_packets_total` | counter | — | 写入 TUN 设备的 IP 帧数 |
| `tun_cake_tun_tx_bytes_total` | counter | — | 写入 TUN 设备的三层字节数 |
| `tun_cake_tun_rx_errors_total` | counter | — | TUN 读失败次数（短缓冲、设备关闭、驱动错误） |
| `tun_cake_tun_tx_errors_total` | counter | — | TUN 写失败次数（短写、Wintun 环满、驱动错误） |
| `tun_cake_requests_total` | counter | — | W-I 车队别名：等同 `tun_cake_packets_total`，供统一 `requests_total` 探针读取 |
| `tun_cake_errors_total` | counter | — | W-I 车队别名：`drops+ingress_drops+TUN 读写错误`，供统一 `errors_total` 探针读取 |
| `tun_cake_latency_ms_p99` | gauge | — | W-I 车队别名：全局 RTT 直方图 p99（毫秒，取桶上界，不做桶内插值） |
| `tun_cake_drop_reasons_total` | counter | `reason` | `blue\|overlimit\|ack\|buffer\|ingress` |
| `tun_cake_classify_packets_total` | counter | `result` | `hit\|miss` |
| `tun_cake_classify_hit_ratio` | gauge | — | 命中率 0..1 |
| `tun_cake_active_queues` | gauge | — | 非空队列数 |
| `tun_cake_flows` | gauge | `state` | `active\|idle` 连接数 |
| `tun_cake_connections_total` | counter | `event` | 连接生命周期：`new\|closed\|abnormal` |
| `tun_cake_tin_sent_packets_total` | gauge | `tin` | 每 tin 交付包数（名字带 `_total`，类型是 gauge） |
| `tun_cake_tin_sent_bytes_total` | gauge | `tin` | 每 tin 交付字节（名字带 `_total`，类型是 gauge） |
| `tun_cake_tin_dropped_packets_total` | gauge | `tin` | 每 tin 丢弃（名字带 `_total`，类型是 gauge） |
| `tun_cake_tin_ecn_marks_total` | gauge | `tin` | 每 tin CE 标记（名字带 `_total`，类型是 gauge） |
| `tun_cake_tin_drop_ratio` | gauge | `tin` | 每 tin 累计丢包率：`dropped/(sent+dropped)` |
| `tun_cake_tin_backlog_bytes` | gauge | `tin` | 每 tin 排队字节 |
| `tun_cake_tin_queued_packets` | gauge | `tin` | 每 tin 排队包数 |
| `tun_cake_tin_avg_delay_seconds` | gauge | `tin` | 每 tin 平均驻留（来自 RTT 直方图） |
| `tun_cake_tin_peak_delay_seconds` | gauge | `tin` | 每 tin 峰值驻留（自启动累计） |
| `tun_cake_tin_base_delay_seconds` | gauge | `tin` | 每 tin 平滑 RTT 代理（EWMA sojourn，`-rtt-auto` 的输入） |
| `tun_cake_tin_target_seconds` | gauge | `tin` | 每 tin Cobalt target |
| `tun_cake_tin_interval_seconds` | gauge | `tin` | 每 tin Cobalt 控制间隔 |
| `tun_cake_ack_dropped_bytes_total` | counter | — | ACK filter 直接省掉的上行字节数 |
| `tun_cake_tin_ack_dropped_bytes_total` | gauge | `tin` | 每 tin 被 ACK filter 省掉的字节数（名字带 `_total`，类型是 gauge） |
| `tun_cake_tin_classify_packets_total` | counter | `tin`,`result` | 每 tin 命中/未命中 |
| `tun_cake_tin_active_flows` | gauge | `tin`,`state` | `sparse\|bulk\|decaying` |
| `tun_cake_rtt_seconds` | histogram | — | 全局 RTT 代理直方图（入队→出队驻留） |
| `tun_cake_tin_rtt_seconds` | histogram | `tin` | 每 tin RTT 代理直方图 |
| `tun_cake_trace_capacity` | gauge | — | tracekit ring 配置容量（槽位；正值由 tracekit 向上取整到 2 的幂） |
| `tun_cake_trace_ring_len` | gauge | — | tracekit ring 当前保留的事件数 |
| `tun_cake_trace_emitted_total` | counter | — | 已被 ring 接受的事件数（写位置） |
| `tun_cake_trace_dropped_total` | counter | — | ring 覆盖或槽位竞争导致未保留的事件数 |
| `tun_cake_trace_truncated_total` | counter | — | 名称或 kv 负载未完整放入槽位而被截断的事件数 |
| `tun_cake_trace_written_total` | counter | — | 成功写入 NDJSON sink 的事件行数 |
| `tun_cake_trace_write_errors_total` | counter | — | trace sink 的写入与 flush 错误数（`WriteLine` 与 `Flush`） |
| `tun_cake_trace_rejected_total` | counter | — | tracer 关闭后 `Emit` 被拒绝的事件数 |
| `tun_cake_trace_segments_total` | counter | — | tracekit sink 已创建的分段数 |
| `tun_cake_trace_persist` | gauge | — | 是否启用落盘（1=NDJSON sink，0=仅内存） |
| `tun_cake_trace_closed` | gauge | — | tracer 是否已关闭（1=已关闭） |
| `tun_cake_trace_segment_files` | gauge | — | trace 目录中现有 `tracekit-*.ndjson` 常规文件数（仅内存或扫描失败为 0） |
| `tun_cake_trace_segment_bytes` | gauge | — | trace 目录中现有 `tracekit-*.ndjson` 常规文件总字节数（仅内存或扫描失败为 0） |

计数语义与 `status`/`flows` 完全一致：`drops` 是各类丢弃的聚合，
`drop_reasons_total` 是可归因明细；二者不重复相加。`ack` 只有在
`-ack-filter filter|aggressive` 时才可能非 0；`buffer` 从 P11 起在
backlog 超过 `limit`/bufferLimit 时增长（从最长队列丢弃）。

`tun_cake_connections_total` 把连接表生命周期拆成三个事件，JSON 快照的
`connections` 对象使用同名 `new`/`closed`/`abnormal` 字段：

- `new`：新建 flow 表行，或超时关闭后同一五元组再次出现（开始新一代）；
- `closed`：连接空闲超过 `-conn-timeout` 后从连接表退休，或行被复用时队列
  已为空（正常关闭）；
- `abnormal`：行在仍有排队包时被 set-associative way collision 复用/合并，
  连接跟踪身份意外丢失。它不是 TCP RST 计数：TUN 层不解析 TCP 状态。

`connections.new` 按连接代际计数；`flows[]` 的行统计仍是该表项的累计值，
超时后同一五元组返回不会清零。两者口径不同：前者看生命周期事件速率，
后者看当前/最近表项的累计流量。

这些计数与其它引擎累计量一样，在 session 重建生成新 engine 时归零。

> **RTT 代理说明**：`tun_cake_rtt_seconds` 测量的是包在引擎队列内的
> 入队到出队驻留时间（sojourn），**不是端到端 TCP RTT**。它适合发现
> bufferbloat 与队列堆积，桶边界覆盖 100µs..5s。真正的端到端 RTT 仍
> 需在链路对端测量。`_sum` 与 `_count` 可用于 `rate()` 求平均驻留。
>
> **契约**：上表里的指标族名、`TYPE`、必需标签（`tin`/`reason`/`state`/
> `le`）与直方图累计语义由
> [`tests/contract/metrics_contract_test.go`](../../tests/contract/metrics_contract_test.go)
> 固定。重命名或改类型会被契约测试拦截，属于不兼容变更。

### 2.3 Prometheus 抓取与告警资源

```yaml
scrape_configs:
  - job_name: tun-cake
    scrape_interval: 5s
    static_configs:
      - targets: ["127.0.0.1:9090"]

rule_files:
  - /etc/prometheus/tun-cake-alerts.yml
```

仓库内提供可直接导入的资产：

| 文件 | 用途 |
|---|---|
| [`configs/prometheus/tun-cake-alerts.yml`](../../configs/prometheus/tun-cake-alerts.yml) | Prometheus 告警规则：可用性、丢包、队列、时延、分类 |
| [`configs/grafana/tun-cake-dashboard.json`](../../configs/grafana/tun-cake-dashboard.json) | Grafana 面板：吞吐、队列深度、RTT 分位、丢包率、每 tin 视图 |

Grafana 导入时选择 Prometheus 数据源（模板变量 `DS_PROMETHEUS`）。`uid`
为 `tun-cake-observability`，重复导入会覆盖同名面板。

常用 PromQL 起点：

```promql
# 5 分钟内没有成功发布快照
time() - tun_cake_snapshot_age_seconds > 30
# 丢弃率显著升高
rate(tun_cake_drops_total[1m]) > 100
# 某 tin 队列持续积压
tun_cake_tin_backlog_bytes > 1e6
# RTT 代理 P99（秒）
histogram_quantile(0.99, sum by (le) (rate(tun_cake_rtt_seconds_bucket[5m])))
# 平均驻留（秒）
rate(tun_cake_rtt_seconds_sum[5m]) / rate(tun_cake_rtt_seconds_count[5m])
```

完整的指标语义、告警分级、完整 rules 示例和时延/丢包/队列堆积决策树见
[../RUNBOOK.md](../RUNBOOK.md)。

## 3. 运行时 JSONL 导出

需要把队列时延、丢弃、DRR 分配和连接表规模落到文件而不是 Prometheus 时，
用 `-export-json`。导出器每 `-export-interval`（默认等于 `-stats-interval`）
向文件追加一行 JSON；文件以追加模式打开，父目录自动创建，权限 `0640`。
导出由快照发布驱动，实际最小间隔等于 `-stats-interval`；`-export-interval`
小于它时按快照节奏写出。

```bash
sudo ./tun-cake -run \
  -export-json /var/lib/tun-cake/runtime.jsonl \
  -export-interval 5s \
  -stats-interval 1s
```

写盘在独立 goroutine 中完成，Runner 只做非阻塞入队；磁盘长时间卡住时会丢弃
样本而不是阻塞数据面。文件按行追加，进程重启后继续写；用 `trace_id` 和
`sequence` 区分不同会话。

### 3.1 字段

| 字段 | 单位/类型 | 含义 |
|---|---|---|
| `schema` | string | 固定为 `tun-cake.runtime/v1` |
| `ts` | RFC3339 | 采样时刻（UTC） |
| `sequence` | 整数 | 本进程内从 1 开始的行号 |
| `version` | string | 二进制版本 |
| `trace_id` | string | 与 tracekit session 根 span 相同的 `0x...` 十六进制串，用于关联事件 |
| `export_interval_ns` | ns | 配置的导出间隔 |
| `counter_reset` | bool | 任一累计计数器回退时为 `true`，该行 interval 字段全部归零 |
| `global` | 对象 | 累计计数器，语义同 `status`/`/metrics` |
| `delta` | 对象 | 相对上一行的交付/丢弃/ECN/ACK 增量与 `drop_ratio` |
| `queue` | 对象 | 当前队列深度、活跃队列、各 tin backlog 汇总 |
| `latency` | 对象 | 引擎内平均/峰值/EWMA 驻留和 RTT 代理直方图 |
| `drops` | 对象 | 按机制拆分的累计丢弃、`cumulative_ratio`、`aqm_ratio` |
| `conntrack` | 对象 | 连接表行数、`new`/`closed`/`abnormal` 生命周期计数、active/idle、sparse/bulk/decaying、最老年龄/最大空闲 |
| `drr` | 对象 | 本区间每 tin 交付字节及占比、flow/tin quantum、tin deficit |
| `tins` | 数组 | 每 tin 的累计计数与本区间增量；`tin` 从 0 开始 |

第一行的 `delta`/`tins[].interval_*` 为 0，因为没有上一行可比。`drops.total`
不含 `ingress`，与 `tun_cake_drops_total` 一致；需要总丢包率时看
`drops.cumulative_ratio` 或 `delta.drop_ratio`。`overlimit` 是入队事件，
**不是丢包**。`latency` 是引擎内入队→出队 sojourn，不是端到端 TCP RTT。

### 3.2 查询与轮转

```bash
# 最近一条的概览
tail -n 1 /var/lib/tun-cake/runtime.jsonl | jq \
  '{ts, packets: .global.packets, drops: .drops.total, ingress: .drops.ingress,
    conn: .conntrack.rows, tins: [.drr.tins[] | {tin, share}]}'

# 本区间 DRR 分配
tail -n 1 /var/lib/tun-cake/runtime.jsonl | jq '.drr.tins'
```

文件不会自动轮转；用外部 logrotate（`copytruncate`）或定期移动后让进程继续
追加。导出器只在 `-run` 时启动；`-export-json` 为空则完全关闭。

每次成功追加会发出 `runtime.export` tracekit 事件（`debug` 级别，受
`-trace-level` 过滤，包含 `sequence`、`flows`、`queue_depth_bytes`、`drops`）；
写盘失败时同事件以 `warn` 级别带 `err` 发出。这样可以把一行运行时快照和同一
`trace_id` 下的 `queue.*`/`flow.*` 事件对齐。

## 4. 与 tracekit 的分工

| 通道 | 粒度 | 用途 |
|---|---|---|
| 进程日志 | 生命周期/错误 | 运维排障、服务日志 |
| tracekit NDJSON | 每包 + 连接级事件 | 单包轨迹、AQM 状态复现、ACK filter 核对 |
| `/metrics` | 聚合计数 | 长期监控、告警 |
| `status`/`flows` | 聚合 + 连接级快照 | 人工查询、脚本 |
| `tun-cake trace export` | 单事件流或运行时快照（`json-array`/`csv`/`logfmt`） | 只读离线导出 tracekit NDJSON（`--dir`/`--file`），或用 `--runtime` 单独导出 `tun-cake.runtime/v1` JSONL 并按 `trace_id`/时间窗对齐 |

tracekit 事件词汇（与 `internal/trace/kit.go` 一致；`flow`/`tin` 为引擎
事件公共字段，`sojourn`/`uptime`/`age` 以**纳秒整数**写在 `kv`）：

| event | 级别 | 关键字段 | 含义 |
|---|---|---|---|
| `session.start` | info | `trace_id`,`tun`,`mtu`,`rate`,`ecn` | daemon 启动、trace 会话建立 |
| `session.stop` | info | `trace_id`,`uptime` | 退出前 |
| `session.error` | error | `err` | runner 非取消错误 |
| `engine.error` | error | `err` | 引擎构造失败 |
| `control.error` | error | `err` | 控制面 listen/serve 失败 |
| `metrics.error` | error | `err` | metrics listen 失败 |
| `runner.error` | error | `stage`,`err` | TUN 读写/出队失败（`source.read`/`sink.write`/`engine.dequeue`） |
| `runtime.export` | debug/warn/error | `path`,`schema`,`sequence`,`flows`,`queue_depth_bytes`,`drops`,`ingress_drops`；失败时 `err` | 运行时 JSONL 写出一行（debug）、写盘失败（warn）或启动失败（error） |
| `queue.enqueue` | info | `flow`,`tin`,`len`,`deficit` | 包进入队列 |
| `queue.dequeue` | info | `flow`,`tin`,`len`,`sojourn`,`deficit` | 包出队交付 |
| `queue.drop` | warn | `flow`,`tin`,`len`,`reason`,`sojourn` | Cobalt/BLUE/overlimit/buffer 丢弃 |
| `queue.mark` | info | `flow`,`tin`,`len`,`sojourn` | ECN CE 标记 |
| `queue.empty` | info | `flow`（当前实现不填 `tin`，恒为 0） | flow 队列排空 |
| `tin.select` | debug | `flow`,`tin`,`deficit` | DRR++ 选 tin |
| `flow.new` | info | `flow`,`tin`,`proto`,`src`,`dst`,`sport`,`dport`,`packets`,`bytes`,`age`,`state` | 新连接进入 flow 表（`state=sparse`） |
| `flow.close` | info | 同上 | 活跃连接队列排空转 idle（`state=idle`） |
| `ack.filter` | info | `flow`,`tin`,`len`,`sojourn`,`proto`,`src`,`dst`,`sport`,`dport`,`packets`,`bytes`,`age`,`state` | 冗余 ACK 被过滤（`state=ack_filter`） |

`sport`/`dport` 只在 `proto=tcp|udp` 时输出。完整字段、`reason` 取值和 jq
排查示例见
[troubleshooting.md §7](troubleshooting.md#7-trace-接入点核对)。

`ack.filter` 与全局指标 `tun_cake_drop_reasons_total{reason="ack"}` 同源；需要
按连接核对时可先看指标是否增长，再用 tracekit 按 `flow` 查单条轨迹。

> `third_party/tracekit` 是**仅库**的固定副本（便于离线构建）；V05-07 起
> 固定到上游 tag tracekit **v0.5.0**
> (`2b84863672e6506101ecdc40b175b30f8fccb9f3`，见
> `third_party/tracekit/VERSION`/`UPSTREAM`），不含 `cmd/tracekit`。查询 CLI
> 需从 [tracekit 仓库](https://github.com/medivhc/tracekit) 构建或使用发布版；
> tun-cake 自身提供只读离线导出 `tun-cake trace export`，见 §6。既有的 V05-04
> golden 与 V05-05 golden-runtime 输出在 v0.5.0 下保持不变，漂移门禁为
> `scripts/check-vendored-tracekit.sh`。

## 5. trace 缓存配置与磁盘预算

trace 事件有“内存 ring → 可选 NDJSON 分段”两级缓存；配置只在启动时读取一次，
写入不可变的 `tracekit.Config`，不进入 emit/dequeue 热路径。

| flag | 默认 | 取值与校验 | 作用 |
|---|---|---|---|
| `-trace-capacity` | `32768` | `0`=32768；负值或 `>1048576` 启动失败；正值由 tracekit 向上取整到 2 的幂 | 预分配的内存 ring 槽位数；默认与 0.4.0 相同，显式 `65536` 对齐 tracekit SDK 默认 |
| `-trace-flush` | `100ms` | `0`=100ms；负值或 `>10s` 启动失败；非零 `<1ms` 钳到 `1ms` 并告警 | 后台 drain ring 并 flush sink 的周期 |

两个 flag 都支持环境变量 `PLTN_TUNCAKE_TRACE_CAPACITY` /
`PLTN_TUNCAKE_TRACE_FLUSH`，显式 CLI 优先；dry-run 与 `-run` 都在打开 TUN
之前校验，非法值直接以退出码 `1` 失败。

**两级生命周期**

- `-trace-dir ""`：只分配内存 ring；不 `MkdirAll`、不打开文件、不启动后台
  flush goroutine。`Close()` 只停 ring，进程退出即丢失；可查内存 `Snapshot()`。
- `-trace-dir DIR`（默认 `./out`）：启动时 `MkdirAll(DIR)`；后台每
  `-trace-flush` drain ring；关闭时先停后台、drain、flush、关闭当前段。
  非空目录下分段文件名为 `tracekit-<startNS>-<seq>.ndjson`，按名字排序即时间
  顺序。
- ring 满时覆盖最旧槽位并计数丢弃（不阻塞数据面）；磁盘写失败由 tracekit
  累计写错误并继续，不下沉到热路径。

**分段轮转与磁盘预算**

- 分段阈值沿用 tracekit 默认 **8 MiB**，轮转在后台 writer 写入前发生；没有
  `-trace-segment-bytes` 开关。
- **不自动删除旧分段**（KI-09）。运维按“事件速率 × 每行字节 × flush 周期”
  估算单个 flush 批次写入量，按“事件速率 × 每行字节 × 保留时长”估算磁盘
  预算；再配置外部 logrotate（`copytruncate`）或定期移动目录。
- `-trace-dir ""` 是零磁盘占用模式；仅内存 ring 的固定槽位由
  `-trace-capacity` 控制（默认 32768，上限 1048576）。

**容量与内存上限（V05-06）**

vendored tracekit 的 ring 槽位是固定大小槽位（64 位平台实测 360 B，
包含互斥量、时间/位置/ID、事件名与 KV 缓冲）；`Init` 一次性预分配
`capacity` 个槽位，热路径不再扩容。按 `-trace-capacity` 取整后的容量估算：

| `-trace-capacity`（取整后） | 固定槽位预分配 | 约合 | 说明 |
|---:|---:|---:|---|
| `32768`（默认，`0` 同值） | 11,796,480 B | **11.25 MiB** | 0.4.0 起相同默认；仅内存热路径 0 allocs/op |
| `65536` | 23,592,960 B | **22.5 MiB** | 显式对齐 tracekit SDK 默认容量 |
| `1048576`（`1<<20`，上限） | 377,487,360 B | **360 MiB** | 启动校验上限；超过启动失败退出码 `1` |

上述为槽位数组本身，不含 Go runtime/GC、Tracer 小对象与 `lineBuf` 等固定
开销；正值容量由 tracekit 向上取整到 2 的幂，实际占用随取整后容量线性
增长。该上限用于防止误配置耗尽内存，不是推荐生产值：按事件保留窗口选择
容量，磁盘预算仍受 8 MiB 轮转与 KI-09（不自动删除）约束。`-trace-dir ""`
仅内存模式零磁盘、不启动后台 flush goroutine；`-trace-dir DIR` 才打开
sink 并按 `-trace-flush` 后台 drain。V05-06 的 `TestPerfRegressionBudget`
与 `TestTraceCapacityGuard` 固定 32768/65536 热路径 0 allocs/op、回绕
前后计数对账与无 >10% 回退，详见
[`docs/benchmarks.md` §33](../benchmarks.md) 与
[`docs/acceptance/p78-v05-06-performance-capacity.md`](../acceptance/p78-v05-06-performance-capacity.md)。

**可观测口径（V05-02）**

V05-02 已把 trace 缓存计数接入 `status`（含 `status -json` 与 HTTP
`/status` 的 `trace` 对象）和 `/metrics`：

- 数据来源冻结为 `tracekit.Stats()`：`capacity`、`emitted`、`dropped`、
  `truncated`、`written`、`write_errors`、`rejected`、`ring_len`、`segments`、
  `persist`、`closed` 与对应 `tun_cake_trace_*` 指标逐字段对账；`write_errors`
  同时覆盖 `WriteLine` 与 `Flush` 错误。`dropped` 是 ring 覆盖/槽位竞争的
  可观测丢弃，不是数据面丢包。
- `segment_files` / `segment_bytes` 与 `tun_cake_trace_segment_files` /
  `tun_cake_trace_segment_bytes` 由宿侧只读扫描 `-trace-dir` 下
  `tracekit-*.ndjson` 常规文件得到（不创建、不修改、不删除文件），用于补齐
  tracekit API 未直接提供的当前磁盘占用。扫描失败只让这两个磁盘值保持 `0`，
  不阻塞快照发布或数据面。仅内存模式（`tracekit.Stats().Persist=false` 或空
  `-trace-dir`）下磁盘计数恒为 `0`；非空目录中的磁盘计数是当前目录快照，
  与 `tun_cake_trace_segments_total`（sink 累计创建段数）口径不同，目录中
  其它匹配命名文件也会被计入。
- 指标只在首份快照发布后出现；无快照时 `/metrics` 仍只输出
  `tun_cake_build_info` 与 `tun_cake_up 0`。`status` 表格在原有内容后追加
  `trace cache` / `trace disk` 行，不改变既有键、文本输出或 NDJSON/JSONL
  字段；默认值与版本保持 `0.5.0`。
- 磁盘预算仍按上面的公式与 8 MiB/不自动删除（KI-09）口径执行；运维可用
  `tun_cake_trace_segment_bytes` 与 `tun_cake_trace_segment_files` 观察当前
  占用和段数，并据此配置外部 logrotate（`copytruncate`）或定期移动目录。

## 6. 只读 trace 导出（V05-03 / V05-04 / V05-05）

`tun-cake trace export` 是内置的只读离线导出入口，不启动数据面、不打开
TUN，也不依赖外部 `tracekit` CLI 或 shell。它直接复用 tracekit 的
`Files`/`QueryFilter` 语义，并通过 `tracekit.Scan` 单遍流式读取
`tracekit-*.ndjson`，内存只保留当前事件与输出缓冲；从不修改输入文件内容
或 mtime。

```bash
# 默认 json-array，最近 10 分钟的 warn 及以上
tun-cake trace export --dir ./out --last 10m --level warn

# CSV 落盘（表头固定，parent=0 为空串）
tun-cake trace export --dir ./out --event 'queue.*' --format csv -o queue.csv

# logfmt 供终端/日志管道，kv 按 key 排序
tun-cake trace export --dir ./out --trace 0x10 --format logfmt

# 上限与坏行策略
tun-cake trace export --dir ./out --limit 100 --skip-bad

# V05-04 聚合：事件 p95 前 5、按队列计数
tun-cake trace export --dir ./out --agg p95 --agg-field dur --group-by event --top 5
tun-cake trace export --dir ./out --agg count --group-by kv:queue --format csv

# V05-05 运行时 JSONL：按 trace_id/时间窗对齐并批量导出（不混入 NDJSON）
tun-cake trace export --runtime ./runtime.jsonl --trace 0x10 --last 10m --format csv
tun-cake trace export --runtime ./runtime.jsonl --agg sum --agg-field queue.depth_bytes --group-by trace
```

- 输入：`--dir` 默认 `./out`；`--file` 可重复/逗号分隔，显式 `--file` 且
  未显式 `--dir` 时不会混入 `./out`；不支持 stdin `-`。缺失目录/文件或
  `--dir` 非目录是运行错误（退出 `1`）；空目录合法并输出各格式空结果。
- 过滤：`--event` 精确/glob、`--level` 最低级别、`--trace`/`--span` 十进制
  或 `0x` hex、`--kv` 可重复（`=`、`!=`、`~`、`!~`、数值比较、`exists`/
  `!exists`）、`--last` 与 `--from`/`--to` 互斥；`from > to` 报错。
- 输出：`json-array`（默认，紧凑单数组，空 `[]`）、`csv`、`logfmt`；`ts` 为
  UTC RFC3339Nano，数值保持整数，ID 为小写 `0x` hex（0 为 `0`）。完整
  字段顺序见 [cli.md §3.3](cli.md#33-trace-export只读离线导出)。
- 错误：用法/校验错误退出 `2`，运行/IO/解码错误退出 `1`，`-h` 退出 `0`，
  错误前缀 `tun-cake trace export: `。`--skip-bad` 跳过坏行，默认遇坏行失败；
  `--limit` 命中达到上限后停止扫描。
- 聚合：`--agg count|sum|avg|p95`、`--agg-field`（默认 `dur`）、
  `--group-by level|event|trace|span|parent|kv:KEY`、`--top N`；行字段固定
  `agg,field,group_by,group,value,events,samples,skipped`，`p95` 为
  nearest-rank，分组按 value 降序、group 升序并用 `--top` 截断。聚合仍在
  单遍 `tracekit.Scan` 中完成，只保留累加器与（p95）样本。
- golden：`tests/contract/testdata/v05/golden/` 固定三格式与聚合输出，普通
  `go test` 只读比较，更新须显式 `-update`；归一化仅限设计 §4.3 允许的
  LF/末尾换行等，详见 golden README。
- 边界：`-o` 先固定输入分段列表，拒绝覆盖任一输入分段，避免输出文件被
  重新扫入。

**运行时 JSONL 对齐（V05-05）**

`--runtime FILE` 为 `-export-json` 写出的 `tun-cake.runtime/v1` JSONL 增加
独立只读批量导出路径，复用同一 `json-array`/`csv`/`logfmt` 与聚合层，但
不与 `--dir`/`--file` 的 tracekit `.ndjson` 扫描混用；两者按 `trace_id` 与
同一时间窗（`--trace`/`--from`/`--to`/`--last`）对齐。输入文件可重复/逗号
分隔、去重排序、单遍流式读取，不修改内容或 mtime，`-o` 拒绝覆盖任一 runtime
输入文件；`--runtime "-"` 禁用 stdin，`--event`/`--level`/`--span`/`--kv`
不适用于 runtime 输入（退出 `2`）。

- 行校验：必须为 `schema=tun-cake.runtime/v1`，含合法 `ts`、非零
  `sequence`、非负 `export_interval_ns` 与小写/大写可解析的 `trace_id`；
  坏行默认报 `FILE:LINE` 退出 `1`，`--skip-bad` 跳过；`--limit` 达到上限
  即停止扫描。
- 输出顺序固定为 `schema,ts,ts_ns,sequence,version,trace_id,
  export_interval_ns,counter_reset,sequence_gap,sequence_missing,global,
  delta,queue,latency,drops,conntrack,drr,tins`（`csv` 表头与 `json-array`
  键顺序一致；`logfmt` 同序）；`src` 的 `counter_reset` 原样保留。字段完整
  语义见 [cli.md §3.3](cli.md#33-trace-export只读离线导出)。
- 连续性：按 `trace_id` 跨文件（过滤前）比较相邻 `sequence`；
  `sequence > prev+1` 标注 `sequence_gap=true` 与
  `sequence_missing=sequence-prev-1`，重复/倒退序号标注
  `sequence_gap=true`、`sequence_missing=0`。被时间窗/ID 过滤掉的行仍参与
  断档判断，避免过滤后误报连续。
- 聚合：`--agg count|sum|avg|p95` 复用 V05-04；默认字段为
  `global.packets`，支持点分路径（如 `queue.depth_bytes`、
  `delta.delivered_bytes`、`tins.0.sent_bytes`），缺失/非数值字段计入
  `skipped`；`--group-by` 接受 `trace|sequence|version|schema|kv:KEY`，
  缺失字段归入 `(missing)`。
- golden：`tests/contract/testdata/v05/golden-runtime/` 固定三格式字段
  顺序、CSV 表头、空结果、过滤与运行时聚合输出；`manifest.json` 记录
  `tun-cake.runtime/v1` 与输入 SHA-256。普通 `go test` 只读比较，更新须
  显式 `V05_RUNTIME_GOLDEN_UPDATE=1` 或 `-update-v05-runtime-golden`；详见
  golden README。V05-05 不修改运行时 JSONL schema、trace 事件或默认 trace
  行为；当前版本为 `0.5.0`。
