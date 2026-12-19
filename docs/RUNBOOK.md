# tun-cake 运维手册（RUNBOOK）

> 适用版本：`0.4.0`（含 W-15 数据面调优 / W-32 发布工程与 `make dist` / P8 契约测试 / P9 engine-CLI 拆分 / P10 验收 / P11 GA 长稳硬化 / P12 并发压测 / P13 可观测性 / P26 连接级观测 / W-16 一键发布门禁；W-10 TUN 帧统计 / W-12 Cobalt / W-13 连接表 / W-14 RTT+ACK filter / P3 运维产品化 / P5 真实 TUN 基准）
> 面向：部署、值班、故障排查、容量与告警配置
> 配套文档：[cli.md](manual/cli.md) · [configuration.md](manual/configuration.md) ·
> [observability.md](manual/observability.md) · [parameters.md](manual/parameters.md) ·
> [ops-runbook.md](manual/ops-runbook.md)（TUN 权限 / 缓冲 / AQM 调参） ·
> [benchmarks.md](benchmarks.md) · [SOAK.md](SOAK.md) · [DESIGN.md](DESIGN.md)
>
> 当前仍是 MVP：单个 Engine goroutine、单方向、Linux TUN。本文会明确标出
> **哪些指标/保护已经接线、哪些还是保留字段**，避免把“恒为 0”误判成健康。

---

## 0. 五分钟应急卡

| 症状 | 先看 | 最常见原因 | 立即动作 |
|---|---|---|---|
| 服务起不来 / 进程退出 | `journalctl -u tun-cake -n 100`、退出码 | JSON 配置错误、TUN 打开失败、端口/socket 被占用 | 用不带 `-run` 的命令校验配置；检查 `/dev/net/tun`、接口名、权限 |
| `status` 连不上 | `ls -l` socket、进程是否存在 | 守护进程没运行、`-socket` 路径不一致、父目录权限 | 对齐 `-socket`；确认服务用户可访问目录 |
| `/healthz` 返回 503 | 启动日志、`stats_interval` | 还没有发布第一份快照 | 等 1–2 个 `stats_interval`；仍 503 则查 Engine/Runner 是否卡住 |
| 完全没流量 | `tun_cake_packets_total`、`ip -s link` | TUN 没挂上、路由没指向、读写端未接线 | 查 `ip addr`/`ip route`、TUN 计数、`-log-level debug` |
| 时延高 | `backlog_bytes`、`tx` 速率、`snapshot_age` | 队列积压 / 整形速率不匹配 / 主机 CPU 饱和 | 按 §5.2 走决策树；先判断是引擎内排队还是引擎外 |
| 丢包 | `drop_reasons_total`、`drops_total`、`ingress` | AQM 主动丢弃、入口队列溢出、配置速率过低 | 按 §5.3 归因；`ingress` 丢包优先处理 |
| 队列持续堆积 | 每 tin backlog、`flows -sort backlog` | 入口 > 整形速率；单流/哈希集中；`buffer` 丢弃提示已达 `limit`/bufferLimit | 按 §5.4 走决策树；先限流/调 rate，再考虑 flow 模式 |
| 指标陈旧但进程还在 | `tun_cake_snapshot_age_seconds` | Engine 循环卡住、CPU 饥饿、trace 写盘阻塞 | 抓 goroutine/CPU；临时降日志与 trace；准备重启回滚 |

> 值班原则：**先判断“引擎内”还是“引擎外”**。`tun-cake` 只能看到自己
> TUN 与 Engine 之间的排队；网卡 qdisc、驱动、交换机、上游链路的时延和丢包
> 不会出现在本文指标里。

---

## 1. 运行模型与观测面

### 1.1 数据面位置

```text
应用 / 内核路由
      │ write()
      ▼
┌───────────┐  read()   ┌─────────────────────────────────────┐
│  TUN dev  │──────────►│ Runner                              │
└───────────┘           │  Enqueue → classify → flow queue    │
      ▲                 │  Dequeue → AQM(drop/ECN) → DRR++    │
      │ write()         │           → shaper pacing           │
      │                 └──────────────────┬──────────────────┘
      │                                    │ PacketSink
      │                                    ▼
      │                          ┌──────────────────────┐
      └──────────────────────────│ 物理链路 / UDP / raw │
                                 └──────────────────────┘
```

- **一个方向一个 Engine**；出方向与入方向状态独立。当前 MVP 主要验证出方向整形。
- Engine 由**单个 goroutine 独占**，数据面不加锁；控制面只读最新快照。
- Runner 的 TUN 读协程把包放入有界 channel；channel 满时**丢弃新包**并计入
  `ingress`，不会阻塞 TUN 读。
- 时间使用单调时钟；指标中的 uptime/snapshot age 使用墙钟。

### 1.2 观测通道

| 通道 | 开启方式 | 粒度 | 典型用途 |
|---|---|---|---|
| `/metrics` | `-metrics-listen 127.0.0.1:9090` | 聚合计数/每 tin | Prometheus 长期监控、告警 |
| `/healthz` | 同上 | 有/无首份快照 | 启动探针、负载均衡健康检查 |
| `/status` | 同上，或 `tun-cake status -json` | 最新快照 JSON | 人工排障、脚本取配置与全局计数 |
| `/flows` | `tun-cake flows`（Unix socket） | 连接/队列级 | 找大象流、单流丢包、哈希冲突 |
| 进程日志 | 默认 stderr | 生命周期/错误 | 启动失败、Runner 错误 |
| tracekit NDJSON | `-trace-dir ./out` | 每包事件 | 单包轨迹、AQM 状态复现 |
| `tun-cake trace export` | 只读扫描 NDJSON（默认 `--dir ./out`）或 `--runtime FILE` | 单事件流/运行时快照 `json-array`/`csv`/`logfmt` | 离线筛选、导出与脚本消费；不改输入 |
| 运行时 JSONL | `-export-json <path>` | 固定间隔聚合+增量 | 离线分析、无 Prometheus 环境、与 tracekit 对齐；可用 `trace export --runtime` 只读批量导出 |

控制面与指标端点彼此独立：`-socket ""` 只关闭 Unix socket，`-metrics-listen`
仍可工作；两者都为空时不会创建 Publisher。

### 1.3 部署最小检查清单

```bash
# 1) 配置只校验，不碰设备
./tun-cake -config /etc/tun-cake/config.json

# 2) 确认 TUN 与权限
ls -l /dev/net/tun
ip tuntap show

# 3) 启动（前台调试）
sudo ./tun-cake -run \
  -config /etc/tun-cake/config.json \
  -socket /run/tun-cake.sock \
  -metrics-listen 127.0.0.1:9090 \
  -log-level info

# 4) 另一个终端验证
curl -fsS 127.0.0.1:9090/healthz
curl -fsS 127.0.0.1:9090/metrics | grep -E 'tun_cake_(up|packets_total|drops_total|active_queues)'
./tun-cake status -socket /run/tun-cake.sock
./tun-cake flows  -socket /run/tun-cake.sock -active -sort backlog
```

生产建议：

- 配置文件放在只读位置（如 `/etc/tun-cake/config.json`），由配置管理下发。
- `-metrics-listen` 只绑 `127.0.0.1` 或内网管理地址；端点没有认证/TLS。
- 控制 socket 目录权限决定谁可查询；socket 本身是 `0600`。
- 当前**不支持热更新**；改配置需要重启，先校验再滚动。
- `tracekit` 默认写 `./out`；高 pps 下长期开启会增加磁盘与 CPU 开销，排障后关闭或降级。
- `-export-json` 由独立 goroutine 追加写；用 logrotate `copytruncate` 或定期移动，字段见
  [manual/observability.md §3](manual/observability.md#3-运行时-jsonl-导出)。

### 1.4 只读离线导出（`tun-cake trace export`）

不启动守护进程、不打开 TUN，只读扫描 `-trace-dir` 下的 `tracekit-*.ndjson`：

```bash
# 默认 json-array；也可 --format csv 或 --format logfmt
./tun-cake trace export --dir ./out --last 10m --level warn --format logfmt

# 最多 100 条；坏行默认失败退出 1，显式 --skip-bad 跳过
./tun-cake trace export --dir ./out --limit 100 --skip-bad

# 导出到文件（拒绝覆盖任一输入分段，避免被扫入）
./tun-cake trace export --dir ./out --event 'queue.drop' --format csv -o drops.csv

# V05-04 聚合：p95 前 5 / 按队列 count（输出 csv/logfmt/json-array）
./tun-cake trace export --dir ./out --agg p95 --agg-field dur --group-by event --top 5
./tun-cake trace export --dir ./out --agg count --group-by kv:queue --format csv

# V05-05 运行时 JSONL：单独 --runtime 输入，按 trace_id/时间窗对齐
./tun-cake trace export --runtime ./runtime.jsonl --trace 0x10 --last 10m --format csv
./tun-cake trace export --runtime ./runtime.jsonl --agg sum --agg-field queue.depth_bytes --group-by trace
```

- `--dir` 默认 `./out`；`--file` 可重复/逗号分隔；格式为 `json-array`/
  `csv`/`logfmt`；`--trace`/`--span`/`--kv`/`--event`/`--level`/`--from`/
  `--to`/`--last` 复用 tracekit 过滤语义。
- 聚合：`--agg count/sum/avg/p95`、`--agg-field/--group-by/--top`，固定列
  `agg,field,group_by,group,value,events,samples,skipped`，p95 为 nearest-rank；
  事件 golden 位于 `tests/contract/testdata/v05/golden/`，更新需显式
  `-update-v05-golden`。
- 运行时 JSONL（V05-05）：`--runtime FILE` 只读导出 `tun-cake.runtime/v1`，
  单独选择 schema、不与 `--dir`/`--file` 混扫；按 `trace_id` 与时间窗对齐，
  保留 `counter_reset` 并标注 `sequence_gap`/`sequence_missing`（跨文件、
  过滤前按 `trace_id` 计算）。支持 `--limit`/`--skip-bad`/`-o` 与
  `--agg`（默认字段 `global.packets`，`--group-by trace|sequence|version|schema|kv:KEY`）；
  runtime golden 位于 `tests/contract/testdata/v05/golden-runtime/`，更新用
  `-update-v05-runtime-golden` 或 `V05_RUNTIME_GOLDEN_UPDATE=1`。
- 只读：不修改输入文件或 mtime；用法/校验错误退出 `2`，运行/IO/解码错误
  退出 `1`，`-h` 退出 `0`；错误前缀 `tun-cake trace export: `。详见
  [manual/cli.md §3.3](manual/cli.md#33-trace-export只读离线导出) 与
  [manual/observability.md §6](manual/observability.md#6-只读-trace-导出v05-03--v05-04--v05-05)。

---

## 2. Prometheus 指标含义

### 2.1 抓取配置

```yaml
scrape_configs:
  - job_name: tun-cake
    scrape_interval: 5s
    static_configs:
      - targets: ["127.0.0.1:9090"]
```

- 建议 `scrape_interval <= 3 × stats_interval`。默认 `stats_interval=1s`，
  5s 抓取足够；抓取更慢会错过快照，但 counter 仍会累积。
- 多实例部署时用 `instance`/`job` 区分；所有计数器都是**进程生命周期**，
  重启后归零，告警必须用 `rate`/`increase`，不要用绝对值。

### 2.2 端点

| 路径 | 内容 | 语义 |
|---|---|---|
| `GET /metrics` | Prometheus text `0.0.4` | 最新快照；只读 |
| `GET /healthz` | `200 ok` / `503 no snapshot published yet` | 只表示“是否已有快照” |
| `GET /status` | 与 `tun-cake status -json` 相同 | 包含配置、全局/每 tin 计数；不含连接明细 |

只允许 `GET`/`HEAD`；其他方法返回 `405` 与 `Allow: GET, HEAD`。

### 2.3 全局指标

| 指标 | 类型 | 标签 | 含义 | 备注 |
|---|---|---|---|---|
| `tun_cake_build_info` | gauge | `version` | 恒为 `1` | 用于版本关联/升级核对 |
| `tun_cake_up` | gauge | — | 是否已有至少一份快照 | 启动初期为 `0` 正常；长期 `0` 见 §5.5 |
| `tun_cake_uptime_seconds` | gauge | — | 守护进程运行秒数 | 从 Publisher 创建开始 |
| `tun_cake_snapshot_age_seconds` | gauge | — | 最新快照年龄 | 持续增大 = 快照发布停滞 |
| `tun_cake_packets_total` | counter | — | **已交付**包数 | 不含入队后被 AQM 丢弃的包 |
| `tun_cake_bytes_total` | counter | — | 已交付线上字节 | 原始 `b.Len`，不是 overhead/MPU 修正后的计费长度 |
| `tun_cake_drops_total` | counter | — | 引擎丢弃总数 | 主要来自 AQM；也含分类/入队错误路径和启用后的 ACK filter；**不含 ingress** |
| `tun_cake_ecn_marks_total` | counter | — | CE 标记总数 | 标记不等于丢弃；需要发送端支持 ECN |
| `tun_cake_drop_reasons_total` | counter | `reason` | 可归因丢弃/事件 | 见 §2.4；不是所有 reason 都计入 `drops_total` |
| `tun_cake_classify_packets_total` | counter | `result=hit\|miss` | 流表查找结果 | 命中=复用已有表项；未命中=新建 |
| `tun_cake_classify_hit_ratio` | gauge | — | 命中率 **0..1** | 注意 `status` 的 `classify_hit_rate` 是 0..100 |
| `tun_cake_active_queues` | gauge | — | 有排队包的 flow 数 | 与 `active_flows` 同源 |
| `tun_cake_flows` | gauge | `state=active\|idle` | 连接表行数 | `idle` 受 `conn_timeout` 影响；`0` 表示不保留 |
| `tun_cake_connections_total` | counter | `event=new\|closed\|abnormal` | 连接生命周期 | `new`=新行/新代际；`closed`=空闲超时或空闲行复用；`abnormal`=有排队包的行被碰撞复用 |

### 2.4 丢弃归因

| `reason` | 何时增加 | 是否真丢包 | 是否计入 `drops_total` | 说明 |
|---|---|---:|---:|---|
| `blue` | Dequeue 时 Cobalt/BLUE 判定丢弃 | ✅ | ✅ | 主动 AQM 丢弃；过载时出现是预期行为 |
| `overlimit` | 队列为空、但全局整形器尚未到期时又收到包 | ❌ | ❌ | 只是“整形门未开”的事件计数；包仍入队。突发/速率偏低时会出现 |
| `ack` | ACK filter 丢弃 | ✅ | ✅ | **W-14 已接线**；`ack_filter=none`（默认）时不产生 |
| `buffer` | 超过 `limit` 包数或 bufferLimit 字节上限 | ✅ | ✅ | **P11 起已接线**：从最长队列丢包；持续过载时会增长 |
| `ingress` | Runner 入口 channel 满，读协程丢新包 | ✅ | ❌ | **最重要的隐性丢包**；不计入 `drops_total` |

补充：

- `drops_total` 还会在分类失败、tin 越界、找不到 flow 等入队错误路径递增；
  这些路径没有对应的 `reason` 标签。因此 `drops_total` 与
  `sum(drop_reasons_total)` 不保证严格相等。
- 计算“总丢包率”时至少要同时考虑 `drops_total` 与 `ingress`：
  `(Δdrops_total + Δingress) / (Δpackets_total + Δdrops_total + Δingress)`。
- `ecn_marks_total` 是“标记”不是“丢弃”；只看 `drops_total` 会低估拥塞。

### 2.5 分类与流表

| 指标 | 说明 |
|---|---|
| `tun_cake_classify_packets_total{result="hit"}` | 复用已有 flow-table 项的包数 |
| `tun_cake_classify_packets_total{result="miss"}` | 新建表项的包数；短连接/端口扫描会推高 |
| `tun_cake_classify_hit_ratio` | `hits / (hits + misses)`，范围 **0..1** |
| `tun_cake_active_queues` | 当前有排队包的 flow 数 |
| `tun_cake_flows{state="active"}` | 有排队或仍在调度状态的连接 |
| `tun_cake_flows{state="idle"}` | 保留中的空闲连接（`conn_timeout` 内） |

命中率低不一定是故障：大量短连接、DNS/HTTP 小流、扫描流量都会产生 miss。
它的主要用途是观察**流表抖动**和**哈希/容量压力**，不适合单独做分页告警。

### 2.6 每 tin 指标

`tin` 标签是 `0..N-1` 的数字；`besteffort` 只有 tin 0。每 tin 指标用于判断
DSCP 映射、优先级和 tin 间权重是否符合预期。

| 指标 | 类型 | 标签 | 含义 |
|---|---|---|---|
| `tun_cake_tin_sent_packets_total` | **gauge** | `tin` | 该 tin 已交付包数 |
| `tun_cake_tin_sent_bytes_total` | **gauge** | `tin` | 该 tin 已交付线上字节 |
| `tun_cake_tin_dropped_packets_total` | **gauge** | `tin` | 该 tin 被丢弃包数（AQM） |
| `tun_cake_tin_ecn_marks_total` | **gauge** | `tin` | 该 tin CE 标记数 |
| `tun_cake_tin_backlog_bytes` | gauge | `tin` | 该 tin 当前排队字节 |
| `tun_cake_tin_queued_packets` | gauge | `tin` | 该 tin 当前排队包数 |
| `tun_cake_tin_avg_delay_seconds` | gauge | `tin` | 每 tin 平均 sojourn（来自 RTT 直方图） |
| `tun_cake_tin_peak_delay_seconds` | gauge | `tin` | 每 tin 峰值 sojourn（自启动累计） |
| `tun_cake_tin_target_seconds` | gauge | `tin` | 每 tin Cobalt target |
| `tun_cake_tin_interval_seconds` | gauge | `tin` | 每 tin Cobalt 控制间隔 |
| `tun_cake_tin_classify_packets_total` | counter | `tin`,`result` | 每 tin 命中/未命中 |
| `tun_cake_tin_active_flows` | gauge | `tin`,`state=sparse\|bulk\|decaying` | 每 tin 活跃流状态分布 |
| `tun_cake_rtt_seconds` | histogram | — | 全局 RTT 代理（入队→出队 sojourn） |
| `tun_cake_tin_rtt_seconds` | histogram | `tin` | 每 tin RTT 代理 |

> **类型陷阱**：四个 `tun_cake_tin_*_total`（sent/dropped/ecn）在代码里以
> `gauge` 暴露，尽管名字带 `_total`。它们仍然单调递增（进程生命周期内），
> `rate()`/`increase()` 通常可用，但不要依赖类型元数据做自动推断。
>
> **延迟说明**：`avg_delay_seconds` / `peak_delay_seconds` 与
> `tun_cake_rtt_seconds` 都是引擎内**入队到出队 sojourn**（RTT 代理），不是
> 端到端 TCP RTT。它们反映队列堆积/bufferbloat；端到端时延仍需在对端测量。
> `peak` 是进程生命周期内的最大值，重启归零。

### 2.7 常用 PromQL

```promql
# 交付包速率（pps）
sum(rate(tun_cake_packets_total[1m]))

# 交付吞吐（bit/s；bytes_total 是线上字节）
sum(rate(tun_cake_bytes_total[1m])) * 8

# AQM 丢弃比例（当前主要就是 blue）
sum(rate(tun_cake_drop_reasons_total{reason="blue"}[5m]))
/
clamp_min(
  sum(rate(tun_cake_packets_total[5m]))
  + sum(rate(tun_cake_drop_reasons_total{reason="blue"}[5m])),
  1
)

# 入口丢包比例（runner channel 满）——最需要关注的隐性丢包
sum(rate(tun_cake_drop_reasons_total{reason="ingress"}[5m]))
/
clamp_min(
  sum(rate(tun_cake_packets_total[5m]))
  + sum(rate(tun_cake_drop_reasons_total{reason="ingress"}[5m])),
  1
)

# ECN 标记比例（标记/交付；不是丢包率）
sum(rate(tun_cake_ecn_marks_total[5m]))
/
clamp_min(sum(rate(tun_cake_packets_total[5m])), 1)

# 总排队字节
sum(tun_cake_tin_backlog_bytes)

# 每 tin 交付占比（按字节）
sum by (tin) (rate(tun_cake_tin_sent_bytes_total[5m]))
/
scalar(sum(rate(tun_cake_bytes_total[5m])))

# 估算引擎内排队时延（秒；假设所有 backlog 以配置速率排空）
# 把 100000000 换成实际 rate_bits；rate_bits=0（不限速）时不能这样估算。
sum(tun_cake_tin_backlog_bytes) * 8 / 100000000

# 快照是否新鲜
tun_cake_snapshot_age_seconds
```

`besteffort` 只有 tin 0；`diffserv4` 的 tin 0..3 分别承载不同 DSCP。
做 tin 间对比时，先确认 `-tin`/`wash` 与上游 DSCP 标记是否符合预期。

### 2.8 指标与 `status` 的映射

| `/metrics` | `status -json` |
|---|---|
| `tun_cake_up` | 有 `snapshot_at` 即 1 |
| `tun_cake_uptime_seconds` | `uptime_ns / 1e9` |
| `tun_cake_packets_total` | `global.packets` |
| `tun_cake_bytes_total` | `global.bytes` |
| `tun_cake_drops_total` | `global.drops` |
| `tun_cake_ecn_marks_total` | `global.ecn_marks` |
| `tun_cake_drop_reasons_total{reason="blue"}` | `global.blue_drops` |
| `tun_cake_drop_reasons_total{reason="overlimit"}` | `global.overlimits` |
| `tun_cake_drop_reasons_total{reason="ack"}` | `global.ack_drops` |
| `tun_cake_drop_reasons_total{reason="buffer"}` | `global.buffer_drops` |
| `tun_cake_drop_reasons_total{reason="ingress"}` | `global.ingress_drops` |
| `tun_cake_classify_hit_ratio` | `classify_hit_rate / 100` |
| `tun_cake_active_queues` | `active_queues` |
| `tun_cake_flows{state="active"}` | `active_flows` |
| `tun_cake_flows{state="idle"}` | `flow_count - active_flows` |
| `tun_cake_connections_total{event="new"}` | `connections.new` |
| `tun_cake_connections_total{event="closed"}` | `connections.closed` |
| `tun_cake_connections_total{event="abnormal"}` | `connections.abnormal` |
| `tun_cake_tin_backlog_bytes` | `tins[i].backlog_bytes` |
| `tun_cake_tin_sent_packets_total` | `tins[i].sent_packets` |
| `tun_cake_tin_dropped_packets_total` | `tins[i].dropped` |
| `tun_cake_tin_ecn_marks_total` | `tins[i].ecn_marked` |
| `tun_cake_trace_capacity` | `trace.capacity` |
| `tun_cake_trace_ring_len` | `trace.ring_len` |
| `tun_cake_trace_emitted_total` | `trace.emitted` |
| `tun_cake_trace_dropped_total` | `trace.dropped` |
| `tun_cake_trace_truncated_total` | `trace.truncated` |
| `tun_cake_trace_written_total` | `trace.written` |
| `tun_cake_trace_write_errors_total` | `trace.write_errors` |
| `tun_cake_trace_rejected_total` | `trace.rejected` |
| `tun_cake_trace_segments_total` | `trace.segments` |
| `tun_cake_trace_persist` | `trace.persist`（1/0） |
| `tun_cake_trace_closed` | `trace.closed`（1/0） |
| `tun_cake_trace_segment_files` | `trace.segment_files` |
| `tun_cake_trace_segment_bytes` | `trace.segment_bytes` |

trace 指标与 `tracekit.Stats()` 逐字段对账（`write_errors` 覆盖 `WriteLine`
与 `Flush` 错误）；`segment_files`/`segment_bytes` 由宿侧只读扫描
`-trace-dir` 下 `tracekit-*.ndjson` 得到，仅内存模式（`-trace-dir ""`）或扫描
失败时为 `0`，不阻塞快照或数据面。无快照时 `/metrics` 仍只输出
`build_info` 与 `up 0`；`status` 表格追加 `trace cache`/`trace disk` 行。
KI-09 的“旧段不自动删除”不变，用 `tun_cake_trace_segment_bytes`/
`segment_files` 观察占用，并配置外部 logrotate（`copytruncate`）或定期移动。

`status` 里的 `config.rate_bits`、`config.interval_ns`、`config.target_ns`
是**配置值**；Engine 可能按 MTU/速率自动抬高实际 target/interval（见
`internal/aqm` 的 `Params.Configure`）。判断真实控制律时以代码/基准为准。

---

## 3. 告警阈值建议

### 3.1 分级原则

- **P1/严重**：服务不可用、持续入口丢包、快照停滞、长时间高丢包且业务受损。
- **P2/警告**：AQM 丢包/ECN 标记持续升高、backlog 超过预期、流表/连接数异常增长。
- **P3/观察**：分类命中率下降、单个 tin 占比异常、版本/配置漂移。

阈值不是 SLO。下面给的是**起点**，必须结合链路速率、业务可接受丢包率、
`target` 和实测基线调整。所有表达式都假设单实例；多实例用 `sum by (instance)`
或保留 `instance` 标签。

### 3.2 建议规则

| 告警 | 建议表达式（起点） | `for` | 级别 | 说明/动作 |
|---|---|---|---:|---|
| 抓取失败 | `up{job="tun-cake"} == 0` | `1m` | P1 | 端点/进程/网络不可达；看进程与监听地址 |
| 无快照 | `tun_cake_up == 0` | `2m` | P1 | 进程在但 Engine 未发布快照；看启动日志与 `stats_interval` |
| 快照陈旧 | `tun_cake_snapshot_age_seconds > 30 and tun_cake_up == 1` | `2m` | P1 | 默认 1s 快照，30s 已异常；查 CPU/卡死/trace 写盘 |
| 入口丢包 | `sum(rate(tun_cake_drop_reasons_total{reason="ingress"}[5m])) / clamp_min(sum(rate(tun_cake_packets_total[5m])), 1) > 0.0001` | `5m` | P1 | >0.01% 就值得查；消费端跟不上或 `ingress_queue` 太小 |
| AQM 丢包率偏高 | `sum(rate(tun_cake_drop_reasons_total{reason="blue"}[5m])) / clamp_min(sum(rate(tun_cake_packets_total[5m])) + sum(rate(tun_cake_drop_reasons_total{reason="blue"}[5m])), 1) > 0.01` | `10m` | P2 | >1%；确认是过载还是 `rate/target` 配置过激 |
| AQM 丢包率严重 | 同上，阈值 `0.05` | `10m` | P1 | >5%；业务很可能已受损，先降入口/提 rate/查 ECN |
| ECN 标记比例高 | `sum(rate(tun_cake_ecn_marks_total[5m])) / clamp_min(sum(rate(tun_cake_packets_total[5m])), 1) > 0.10` | `10m` | P2 | >10%；拥塞信号，检查链路利用率与 target |
| 单 tin backlog 高 | `max(tun_cake_tin_backlog_bytes) > 1e6` | `5m` | P2 | 1 MB 是 100 Mbit/5ms 预期队列（约 62.5 KB）的 ~16 倍；按站点改 |
| 总 backlog 严重 | `sum(tun_cake_tin_backlog_bytes) > 8e6` | `5m` | P1 | 8 MB 在 100 Mbit 下约 0.64s 排空；先限流/降载 |
| 无交付流量 | `sum(rate(tun_cake_packets_total[5m])) == 0` | `10m` | P2 | 仅在“本应有流量”的接口启用；否则会误报 |
| 空闲连接过多 | `tun_cake_flows{state="idle"} > 50000` | `15m` | P3 | 连接表/内存压力；调小 `conn_timeout` 或查短连接洪峰 |
| 分类命中率骤降 | `avg_over_time(tun_cake_classify_hit_ratio[15m]) < 0.5` | `15m` | P3 | 流表抖动/扫描/短连接；结合 `flows` 与业务判断 |

**关于 backlog 阈值**：更稳妥的做法是按站点速率算预期队列：

```text
预期队列字节 ≈ rate_bits / 8 × target_seconds
告警阈值       ≈ 10 × 预期队列字节
```

例如 100 Mbit、target 5 ms：预期 ≈ 62.5 KB，10 倍 ≈ 625 KB；1 Gbit、
target 5 ms：预期 ≈ 625 KB，10 倍 ≈ 6.25 MB。上表的 1 MB/8 MB 只是
100 Mbit 站点的保守起点。

### 3.3 完整 Prometheus rules 示例

```yaml
groups:
  - name: tun-cake
    rules:
      - alert: TunCakeScrapeDown
        expr: up{job="tun-cake"} == 0
        for: 1m
        labels:
          severity: critical
        annotations:
          summary: "tun-cake metrics endpoint is down"
          description: "{{ $labels.instance }} 连续 1 分钟无法抓取。"

      - alert: TunCakeNoSnapshot
        expr: tun_cake_up == 0
        for: 2m
        labels:
          severity: critical
        annotations:
          summary: "tun-cake has not published a snapshot"
          description: "{{ $labels.instance }} 的 Engine 尚未发布首份快照。"

      - alert: TunCakeSnapshotStale
        expr: tun_cake_snapshot_age_seconds > 30 and tun_cake_up == 1
        for: 2m
        labels:
          severity: critical
        annotations:
          summary: "tun-cake snapshot is stale"
          description: "{{ $labels.instance }} 快照年龄 {{ $value }}s，Engine 可能停滞。"

      - alert: TunCakeIngressDrops
        expr: |
          sum by (instance) (rate(tun_cake_drop_reasons_total{reason="ingress"}[5m]))
          /
          clamp_min(sum by (instance) (rate(tun_cake_packets_total[5m])), 1)
          > 0.0001
        for: 5m
        labels:
          severity: critical
        annotations:
          summary: "tun-cake ingress queue is dropping packets"
          description: "入口丢包率超过 0.01%；检查 CPU、ingress_queue、batch_size。"

      - alert: TunCakeAQMDropRatioHigh
        expr: |
          sum by (instance) (rate(tun_cake_drop_reasons_total{reason="blue"}[5m]))
          /
          clamp_min(
            sum by (instance) (rate(tun_cake_packets_total[5m]))
            + sum by (instance) (rate(tun_cake_drop_reasons_total{reason="blue"}[5m])),
            1
          )
          > 0.01
        for: 10m
        labels:
          severity: warning
        annotations:
          summary: "tun-cake AQM drop ratio is elevated"
          description: "AQM 丢包率超过 1%；确认是否过载或 target/rate 过激。"

      - alert: TunCakeECNMarkRatioHigh
        expr: |
          sum by (instance) (rate(tun_cake_ecn_marks_total[5m]))
          /
          clamp_min(sum by (instance) (rate(tun_cake_packets_total[5m])), 1)
          > 0.10
        for: 10m
        labels:
          severity: warning
        annotations:
          summary: "tun-cake ECN marking is high"
          description: "CE 标记比例超过 10%，链路接近拥塞。"

      - alert: TunCakeBacklogHigh
        expr: max by (instance) (tun_cake_tin_backlog_bytes) > 1e6
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "tun-cake tin backlog is high"
          description: "单 tin 排队超过 1 MB；按站点速率调整阈值。"

      - alert: TunCakeBacklogCritical
        expr: sum by (instance) (tun_cake_tin_backlog_bytes) > 8e6
        for: 5m
        labels:
          severity: critical
        annotations:
          summary: "tun-cake aggregate backlog is critical"
          description: "总排队超过 8 MB；先限流/降载，再查 rate 与 flow 模式。"
```

> 若站点把 `stats_interval` 调到 `30s` 以上，请把 `TunCakeNoSnapshot` /
> `TunCakeSnapshotStale` 的 `for` 和阈值同步放大到至少 `3 × stats_interval`，
> 否则启动/低刷新率会造成误报。滚动重启时可用维护窗口静默这些规则。

### 3.4 不建议单独分页的指标

| 指标 | 原因 |
|---|---|
| `tun_cake_active_queues` | 有流量就非 0；高低本身不代表故障 |
| `tun_cake_flows{state="idle"}` | 受 `conn_timeout` 影响，短连接场景天然高 |
| `tun_cake_classify_hit_ratio` | 短连接/扫描会天然低；适合观察，不适合单独分页 |
| `tun_cake_tin_avg_delay_seconds` / `peak` | 反映引擎内 sojourn；峰值重启归零，适合趋势不适合单点分页 |
| `tun_cake_tin_sent_*` 绝对值 | 重启归零；只看 `rate`/占比 |
| `tun_cake_ecn_marks_total` 绝对值 | 标记是正常拥塞信号，应看比例和趋势 |

---

## 4. JSON 配置样例全集

### 4.1 加载与优先级

```text
内置默认值  <  JSON 配置文件  <  显式命令行开关
```

- `-config` 也可写 `--config`、`-config=path`。
- 文件不存在、JSON 语法错误、未知键、类型/枚举/duration 非法都会**启动失败**，
  不会静默回退默认值。
- 文件中未出现的键保留内置默认值；因此“最小配置”是合法的。
- 文件里的值会成为 flag 默认值，所以只有**显式写出的 CLI 开关**才覆盖文件。
- duration 接受 Go 字符串（`"100ms"`、`"1s"`、`"1m"`）或整数纳秒；生产推荐字符串。

启动前校验：

```bash
./tun-cake -config /etc/tun-cake/config.json
# 输出最终 Config、内部 B/s、控制 socket、metrics 监听地址；确认后再加 -run
```

### 4.2 全字段模板（与默认值一致）

JSON 不支持注释；把所有键列在这里，按需删减。默认值见 §4.3。

```json
{
  "tun": "tun-cake0",
  "mtu": 0,
  "rate_bits": 0,

  "flow_mode": "triple",
  "tin_mode": "besteffort",

  "interval": "100ms",
  "target": "5ms",

  "ecn": true,
  "wash": false,
  "fwmark": 0,
  "priority": 0,

  "overhead": 0,
  "mpu": 0,
  "atm_mode": "none",
  "ack_filter": "none",

  "memory_limit": 0,
  "limit": 10240,
  "batch_size": 64,
  "ingress_queue": 1024,

  "seed": 0,
  "stats_interval": "1s",
  "conn_timeout": "30s"
}
```

### 4.3 字段速查（全集）

| JSON 键 | 类型 | 默认 | 约束/取值 | 作用与注意事项 | CLI |
|---|---|---|---|---|---|
| `tun` | string | `tun-cake0` | 接口名；空=默认名 | TUN 设备名 | `-tun` |
| `mtu` | int | `0` | `0` 或 `>=68` | 0=从设备读取；影响 MTU time 与 AQM 自动 target | `-mtu` |
| `rate_bits` | uint | `0` | `0` 或 `>=8` | **bit/s**；0=不限速；内部 ÷8 变 B/s；`1..7` 拒绝；`<512` 由 shaper 钳到 64 B/s | `-rate` |
| `flow_mode` | string | `triple` | `none\|src\|dst\|hosts\|flows\|dual-src\|dual-dst\|triple` | 流隔离粒度；`triple` 是 CAKE 默认 | `-flow` |
| `tin_mode` | string | `besteffort` | `besteffort\|diffserv3\|diffserv4\|diffserv8\|precedence` | Diffserv 布局；`besteffort` 只有 1 个 tin | `-tin` |
| `interval` | duration | `100ms` | `>0` | Cobalt 控制律窗口；Engine 可能自动抬高 | `-interval` |
| `rtt` | duration | `100ms` | `>0` | `interval` 的别名；**不要与 `interval` 同时写** | `-rtt` |
| `target` | duration | `5ms` | `>0` 且 `<= interval` | 允许的持续 sojourn；越小越激进 | `-target` |
| `ecn` | bool | `true` | true/false | true：ECT 包标记 CE 而非丢弃；false：一律丢 | `-ecn` |
| `wash` | bool | `false` | true/false | 入队清零 DSCP，保留 ECN；不信任上游标记时用 | `-wash` |
| `fwmark` | uint | `0` | uint32 | 模拟 `skb->mark`；0=按 DSCP | — |
| `priority` | uint | `0` | uint32 | 模拟 `skb->priority`；低 16 位为 minor | — |
| `overhead` | int | `0` | 有符号字节 | 计费修正；TUN 常设 `-14` 或正数；影响整形精度 | — |
| `mpu` | uint | `0` | 字节 | 最小计费包长；以太网场景常设 `64` | — |
| `atm_mode` | string | `none` | `none\|atm\|ptm` | ATM/PTM 开销补偿模型 | — |
| `ack_filter` | string | `none` | `none\|filter\|aggressive` | 已生效（W-14）；默认关闭，启用前先观察 `ack` 丢弃与重传 | `-ack-filter` |
| `memory_limit` | uint | `0` | 字节；`0` 名义上自动 | **保留字段，当前未参与任何内存限制** | — |
| `limit` | int | `10240` | `>0` | 全局包数上限；与 bufferLimit 一起执行，超限从最长队列丢包 | `-limit` |
| `batch_size` | int | `64` | `>0` | Runner 每次 Dequeue 批上限 | — |
| `ingress_queue` | int | `1024` | `>0` | 入口 channel 容量；满则丢新包并计 `ingress` | — |
| `seed` | uint | `0` | uint64 | `0`=哈希随机、BLUE PRNG 回退为 `1`；实验建议固定 | `-seed` |
| `stats_interval` | duration | `1s` | `>=0` | 快照发布间隔；0 时 Runner 回退 1s；不建议 <200ms | `-stats-interval` |
| `conn_timeout` | duration | `30s` | `>=0` | 空闲连接保留；0=只显示活动连接 | `-conn-timeout` |

`rtt` 可作为 `interval` 的别名；但**不要在同一个文件里同时写 `interval` 和
`rtt`**，因为 JSON 对象按 map 遍历，最终值不确定。

不是 JSON 键、只能走 CLI 的运维开关：

| 开关 | 作用 |
|---|---|
| `-run` | 真正打开 TUN；不加只打印配置 |
| `-socket` | 控制 socket 路径；空=禁用查询接口 |
| `-metrics-listen` | `/metrics` `/healthz` `/status` 监听地址；空=禁用 |
| `-log-level` | `debug\|info\|warn\|error` |
| `-log-format` | `text\|json` |
| `-trace-dir` | tracekit NDJSON 目录；空=仅内存 |
| `-trace-level` | `trace\|debug\|info\|warn\|error\|fatal` |
| `-trace-capacity` | 内存 ring 槽位；默认 `32768`，`0`=32768，上限 `1048576`，正值向上取整到 2 的幂 |
| `-trace-flush` | 后台 drain/flush 周期；默认 `100ms`，`0`=100ms，`1ms…10s`，非零 `<1ms` 钳到 `1ms` 并告警 |
| `-version` | 打印版本后退出 |

### 4.4 场景样例

#### A. 最小配置：只改速率

```json
{
  "tun": "cake0",
  "rate_bits": 100000000
}
```

其余保持默认：`triple`、`besteffort`、`ecn=true`、`interval=100ms`、
`target=5ms`、`limit=10240`、`ingress_queue=1024`。适合第一次联调。

#### B. 100 Mbit 边缘出口（推荐起点）

```json
{
  "tun": "cake0",
  "mtu": 1500,
  "rate_bits": 95000000,

  "flow_mode": "triple",
  "tin_mode": "diffserv4",

  "interval": "100ms",
  "target": "5ms",

  "ecn": true,
  "wash": false,

  "overhead": -14,
  "mpu": 64,
  "atm_mode": "none",
  "ack_filter": "none",

  "limit": 10240,
  "batch_size": 64,
  "ingress_queue": 1024,

  "seed": 0,
  "stats_interval": "1s",
  "conn_timeout": "30s"
}
```

- `rate_bits` 取链路的 ~95%，给突发和二层开销留余量；不要超过真实上行。
- `diffserv4` 需要上游 DSCP 可信；不信任时保持 `besteffort` 或开 `wash`。
- `overhead=-14`/`mpu=64` 是常见 TUN/以太网计费起点，按实际封装校准。
- `ack_filter` 默认 `none`；确认上游 ACK 可被合并后再启用 `filter`/`aggressive`，并观察重传。

#### C. 1 Gbit 骨干/POP

```json
{
  "tun": "cake0",
  "mtu": 1500,
  "rate_bits": 950000000,

  "flow_mode": "triple",
  "tin_mode": "diffserv4",

  "interval": "100ms",
  "target": "5ms",

  "ecn": true,
  "wash": false,
  "overhead": -14,
  "mpu": 64,

  "limit": 40960,
  "batch_size": 128,
  "ingress_queue": 4096,

  "seed": 0,
  "stats_interval": "1s",
  "conn_timeout": "30s"
}
```

- 1 Gbit 下 5ms 预期队列约 625 KB；`limit=40960` 与 `bufferLimit` 一起
  **强制执行**（P11）。1 Gbit/100ms 的字节预算约 50 MB，`limit=40960` 在
  MTU 1500 下允许 61.4 MB，因此实际由 50 MB 公式值约束；不要把 `limit`
  单独当成内存保护。
- `batch_size/ingress_queue` 放大可降低入口丢包，但会增加单次处理延迟；
  先在压测/灰度验证。
- 高 pps 场景确认单核 CPU 余量；Engine 是单 goroutine。

#### D. 纯 AQM / 不限速

```json
{
  "tun": "cake0",
  "mtu": 1500,
  "rate_bits": 0,

  "flow_mode": "triple",
  "tin_mode": "besteffort",

  "interval": "100ms",
  "target": "5ms",

  "ecn": true,
  "wash": false,

  "limit": 10240,
  "batch_size": 64,
  "ingress_queue": 1024,

  "seed": 0,
  "stats_interval": "1s",
  "conn_timeout": "30s"
}
```

`rate_bits=0` 表示不做令牌整形，只保留 AQM/DRR。适合“上游已经限速，
只想压 bufferbloat”的场景；此时 `backlog/rate` 不能用来估算时延。

#### E. 低时延（游戏/语音/交互）

```json
{
  "tun": "cake0",
  "mtu": 1500,
  "rate_bits": 95000000,

  "flow_mode": "triple",
  "tin_mode": "diffserv4",

  "interval": "50ms",
  "target": "2ms",

  "ecn": true,
  "wash": false,
  "overhead": -14,
  "mpu": 64,

  "limit": 4096,
  "batch_size": 64,
  "ingress_queue": 2048,

  "seed": 0,
  "stats_interval": "500ms",
  "conn_timeout": "10s"
}
```

- `target` 越小，Cobalt 越早标记/丢弃；如果业务对丢包敏感，先确认 ECN
  端到端可用，或接受更高标记率。
- `interval` 必须 `>= target`；Engine 还会按 MTU/速率自动抬高实际值。
- 更小的 `stats_interval` 让指标更灵敏，但增加快照复制开销；不建议 <200ms。

#### F. 实验/复现（固定 seed）

```json
{
  "tun": "cake0",
  "mtu": 1500,
  "rate_bits": 10000000,

  "flow_mode": "triple",
  "tin_mode": "besteffort",

  "interval": "100ms",
  "target": "5ms",

  "ecn": true,
  "wash": false,
  "overhead": -14,
  "mpu": 64,

  "limit": 10240,
  "batch_size": 64,
  "ingress_queue": 1024,

  "seed": 12345,
  "stats_interval": "200ms",
  "conn_timeout": "5s"
}
```

固定 `seed` 便于复现哈希/BLUE 行为；生产保持 `0`。实验时建议同时固定
CPU 亲和性、关闭无关 trace，并记录 `docs/benchmarks.md` 的方法。

### 4.5 变更、校验与回滚

```bash
# 1) 写新文件，不要原地覆盖
sudo install -m 0644 config.new.json /etc/tun-cake/config.json.new

# 2) 只校验，不碰设备
sudo ./tun-cake -config /etc/tun-cake/config.json.new

# 3) 灰度/维护窗口内替换并重启
sudo mv /etc/tun-cake/config.json.new /etc/tun-cake/config.json
sudo systemctl restart tun-cake

# 4) 观察 5–10 分钟
curl -fsS 127.0.0.1:9090/healthz
./tun-cake status -socket /run/tun-cake.sock
./tun-cake flows  -socket /run/tun-cake.sock -active -sort backlog -limit 20

# 5) 回滚：恢复上一版文件 + restart
sudo mv /etc/tun-cake/config.json.bak /etc/tun-cake/config.json
sudo systemctl restart tun-cake
```

当前**没有热更新**。不要用 `kill -HUP` 期待重载；信号只用于优雅退出。

### 4.6 当前版本的配置能力边界

| 能力 | 状态 | 运维含义 |
|---|---|---|
| `limit` / `bufferLimit` | 已执行（P11） | backlog 超限时从最长队列丢包；按内存/RTT 预算设置 |
| `memory_limit` | 保留字段 | 配置不会改变内存上限 |
| `ack_filter` | 已接线（W-14） | 默认 `none`；启用后按 ACK filter 规则丢弃并计入 `ack` |
| `avg_delay` / `peak_delay` | 已接线 | 引擎内 sojourn（RTT 代理）；同时提供 `_rtt_seconds` 直方图 |
| `tin` 权重/每 tin 速率 | 部分接线 | diffserv4 设了每 tin 速率；不要假设完整 CAKE 调度 |
| 热更新 | 不支持 | 改配置必须重启 |
| 真实 TUN pps/RTT | 冒烟已覆盖，容量基准有限 | `scripts/e2e-tun.sh` 验证真实 TUN 读写；p99/队列丢弃基准仍需按站点自测 |

---

## 5. 故障排查决策树

### 5.1 总入口

> TUN 权限/命名空间、缓冲预算与 AQM 调参的专项步骤见
> [manual/ops-runbook.md](manual/ops-runbook.md)。

```text
故障
├─ 进程/服务不可用？
│  ├─ 退出码 1 → 配置/TUN/control/engine/run 错误（§5.5）
│  ├─ 退出码 2 → flag 语法错误
│  ├─ /healthz 503 → 还没有首份快照（§5.5）
│  └─ status 连不上 → 进程/ socket 路径/权限（§5.5）
├─ 有流量，但时延高？
│  ├─ backlog 高 → 队列堆积（§5.4）
│  ├─ backlog 低 → 引擎外时延（链路/驱动/主机调度，§5.2）
│  └─ 配置 target/interval/rate/MTU/overhead 可疑（§5.2）
├─ 有丢包？
│  ├─ ingress > 0 → 入口队列溢出（§5.3，优先）
│  ├─ blue > 0 → AQM 主动丢弃（§5.3）
│  ├─ overlimit > 0 → 整形门未开，包未丢（§5.3）
│  ├─ drops_total 与 reasons 不一致 → 分类/入队错误（§5.3）
│  └─ 某 tin 集中丢包 → DSCP/tin 权重（§5.3）
└─ 队列堆积？
   ├─ 单流 backlog 大 → flow 模式/大象流/哈希（§5.4）
   ├─ 全 tin backlog 大 → 入口 > 整形速率（§5.4）
   └─ rate/limit/ingress_queue 配置（§5.4）
```

### 5.2 时延高

```text
时延高
├─ 先看 backlog
│  ├─ sum(tun_cake_tin_backlog_bytes) 高
│  │  └─ 走 §5.4“队列堆积”，时延是排队的结果
│  └─ backlog 低
│     ├─ 引擎内 sojourn 低 → 问题在引擎外
│     │  ├─ 网卡 qdisc/驱动/交换机/上游
│     │  ├─ 主机 CPU 调度/IRQ/软中断
│     │  └─ 应用自身 RTT/重传
│     └─ 用户报“时延”但指标正常 → 用 tracekit/抓包确认路径
├─ 配置检查
│  ├─ rate 是否高于真实链路？→ 队列跑到设备/驱动，引擎看不到
│  ├─ rate 是否明显低于链路？→ 人为制造排队
│  ├─ target 是否过大？→ AQM 允许更长 sojourn
│  ├─ interval 是否过大？→ 控制律反应慢
│  ├─ MTU/overhead/mpu 是否与实际封装不符？→ 整形时间估算偏差
│  └─ tin/flow 模式是否符合流量结构？
└─ 运行环境
   ├─ snapshot_age 是否持续增大？→ Engine 卡住/CPU 饥饿
   ├─ ingress drop 是否 >0？→ 消费端跟不上（也会表现为丢包）
   └─ tracekit 是否长期开在高 pps？→ 写盘/CPU 开销
```

排障命令：

```bash
# 队列与吞吐
curl -fsS 127.0.0.1:9090/metrics | grep -E \
  'tun_cake_(packets_total|bytes_total|tin_backlog_bytes|snapshot_age_seconds|up)'

# 配置与实际速率
./tun-cake status -json -socket /run/tun-cake.sock | jq \
  '{rate_bits:.config.rate_bits, interval_ns:.config.interval_ns,
    target_ns:.config.target_ns, tin:.config.tin_mode, flow:.config.flow_mode}'

# 每 tin backlog
./tun-cake status -json -socket /run/tun-cake.sock | jq '.tins[] | {tin: .backlog_bytes}'

# 单流积压 Top
./tun-cake flows -active -sort backlog -limit 20 -socket /run/tun-cake.sock

# 估算引擎内排队：backlog_bytes * 8 / rate_bits（rate_bits>0）
```

判断要点：

- 引擎内时延主要来自**队列积压**，不是单包 CPU 时间。单包处理时间在
  `docs/benchmarks.md` 是百纳秒级；几十毫秒的时延只能来自排队/外部路径。
- `target` 是“允许的持续 sojourn”，不是硬上限；`interval` 是控制律窗口。
  Engine 可能按 MTU/速率把实际 target 抬高到 `1.5 × MTU time`。
- 如果 `rate_bits` 高于真实链路，包会在 TUN 之后的设备 qdisc 排队，
  tun-cake 的 backlog 反而很低；此时要查 `tc -s qdisc`、网卡队列和上游。
- 如果 `rate_bits=0`（不限速），不能用 `backlog/rate` 估算；时延由下游
  链路与 AQM 决定。

### 5.3 丢包

```text
丢包
├─ 先分 reason
│  ├─ ingress > 0
│  │  ├─ 入口 channel 满：消费端（Engine/Runner）跟不上
│  │  ├─ 查 CPU 饱和、GC、trace 写盘、单核瓶颈
│  │  ├─ 临时增大 ingress_queue / batch_size（会增加延迟）
│  │  └─ 仍丢 → 降低入口速率或扩容
│  ├─ blue > 0
│  │  ├─ AQM 主动丢：过载/持续 sojourn 超 target
│  │  ├─ ECN 可用？ecn=true 且流量是 ECT → 应优先标记而不是丢
│  │  ├─ Not-ECT 流量在拥塞时仍会被丢，这是预期
│  │  ├─ target 太小/rate 太低 → 更早丢
│  │  └─ 业务可接受？否则提 rate/调 target/限流
│  ├─ overlimit > 0
│  │  ├─ 只是整形门未开时收到包，包仍入队，不是丢包
│  │  ├─ 突发/到达速率 > 配置速率时常见
│  │  └─ 持续增长 → 检查 rate 是否偏低/入口是否突发
│  └─ ack / buffer
│     ├─ ack：W-14 已接线；默认 ack_filter=none 所以通常为 0
│     └─ buffer：P11 起接线，backlog 超 limit/bufferLimit 时增长（真丢包）
├─ drops_total 与 reason 之和不一致
│  ├─ 分类失败/畸形包/tin 越界/找不到 flow
│  ├─ 查 -log-level debug 与 tracekit queue.drop/runner.error
│  └─ 检查包格式、MTU、GSO/分片
└─ 某 tin 集中丢包
   ├─ DSCP 映射是否符合预期？tin_mode/wash/fwmark
   ├─ diffserv4 每 tin 速率是否成为瓶颈？
   └─ 该 tin 是否承载了不该有的突发？
```

排障命令：

```bash
# 丢弃归因（一秒粒度不够时看 5m rate）
curl -fsS 127.0.0.1:9090/metrics | grep tun_cake_drop_reasons_total

# 全局丢弃与入口丢弃
./tun-cake status -json -socket /run/tun-cake.sock | jq \
  '.global | {drops, blue_drops, overlimits, ack_drops, buffer_drops, ingress_drops}'

# 每 tin 丢弃/标记
./tun-cake status -json -socket /run/tun-cake.sock | jq \
  '.tins | to_entries[] | {tin: .key, dropped: .value.dropped, ecn: .value.ecn_marked}'

# 单流丢包 Top
./tun-cake flows -sort drops -limit 20 -socket /run/tun-cake.sock

# 单包丢弃事件
/tmp/tracekit query --dir ./out --event 'queue.drop' --level warn
```

判断要点：

- **`ingress` 是隐性丢包**：它不在 `drops_total` 里，也不进每 tin dropped。
  只看 `tun_cake_drops_total` 会漏掉最严重的一类丢包。
- `blue` 是 AQM 的“主动管理”；过载时出现不一定是 bug。关键是丢包率是否
  超出业务 SLO，以及 ECN 是否按预期把丢包转成标记。
- `overlimit` 不是丢包。它的语义是“队列空但整形器未到期时又来了包”，
  更像“到达节拍与整形节拍不一致”的计数器。
- `ack` 在 `-ack-filter none`（默认）时恒 0；启用 `filter`/`aggressive` 后会计入
  `drops_total`，同时有独立的 `ack_drops`。上线前先在灰度观察重传率。
- `buffer` 从 P11 起真实生效：backlog 超过 `limit` 包数或 `bufferLimit` 字节
  上限时从最长队列丢包。它增长说明限长在工作，先核对 backlog 是否符合
  预期，再考虑调 rate/target 或上游限流。

### 5.4 队列堆积

```text
backlog 高
├─ 看范围
│  ├─ 单流/少数流 backlog 大
│  │  ├─ 大象流：flow 模式太粗（none/hosts/src/dst）
│  │  ├─ 切到 flows/triple 提升隔离
│  │  ├─ 哈希冲突：多个五元组共享一个 hash
│  │  └─ 用 flows -hash 0x... 确认
│  └─ 所有 tin backlog 大
│     ├─ 入口到达 > 整形速率
│     ├─ 检查 rate_bits 是否低于实际入口
│     ├─ 检查上游是否突发/超发
│     └─ AQM 是否在丢/标记？没有 → target/interval 可能过大
├─ 配置
│  ├─ rate_bits 单位是 bit/s，不是 B/s；100mbit 要写 100000000
│  ├─ rate_bits=0 不限速，backlog 由下游决定
│  ├─ target/interval 过大 → 队列允许更长
│  ├─ limit/bufferLimit 已执行 → 超限从最长队列丢包（buffer_drops 增长）
│  └─ ingress_queue 只影响入口丢包，不影响整形队列
└─ 资源
   ├─ RSS 是否随 backlog 增长？→ backlog 有上界，仍涨则查入口缓冲/泄漏
   ├─ snapshot_age 是否变大？→ Engine 卡住
   └─ CPU 是否饱和？→ 单 goroutine 瓶颈
```

排障命令：

```bash
# 总/每 tin backlog
curl -fsS 127.0.0.1:9090/metrics | grep tun_cake_tin_backlog_bytes

# 活跃流按 backlog 排序
./tun-cake flows -active -sort backlog -limit 20 -socket /run/tun-cake.sock

# 指定 hash 深挖
./tun-cake flows -hash 0x89abcdef -json -socket /run/tun-cake.sock

# 进程内存与 CPU
ps -o pid,rss,pcpu,cmd -p "$(pgrep -f 'tun-cake -run' | head -1)"
```

判断要点：

- 单流积压优先怀疑 **flow 模式太粗**（`none`/`hosts`）或哈希冲突；`flows`
  查询里的 `hash`/`FLOW` 列可以确认多个五元组是否共享队列。
- 全 tin 积压通常是**入口大于整形速率**。先确认 `rate_bits` 与真实链路，
  再考虑提高 rate（不能超过链路）或在上游限流。
- 从 P11 起 `limit`/`bufferLimit` **会被执行**：超出上限时从最长队列丢包，
  `buffer_drops` 会增长。看到 `buffer` 增长说明队列已达预算上界，应结合
  业务 RTT 与内存规划调整 `limit`/`-interval`，而不是把它当异常。
- diffserv4 的 tin 有各自速率；某个 tin 积压可能不是全局过载，而是该 tin
  的权重/速率或 DSCP 映射问题。

### 5.5 无流量 / 服务不可用

```text
服务不可用
├─ 进程退出
│  ├─ 退出码 2 → flag 语法错误、多余位置参数或查询参数非法；看 usage / `tun-cake help`
│  ├─ 退出码 1 → 配置/TUN/control/engine/run 错误
│  │  ├─ config: ... → JSON/枚举/duration/校验
│  │  ├─ open TUN: ... → /dev/net/tun、权限、接口名
│  │  ├─ control: ... → socket 路径/权限/占用
│  │  ├─ engine: ... → 配置推导失败
│  │  └─ run: ... → Reader/Sink 运行期错误
│  └─ 被 OOM/信号杀死 → dmesg、systemd、内存
├─ 进程在但 status 连不上
│  ├─ -socket 路径不一致
│  ├─ 父目录不存在/无权限
│  ├─ socket 被删除/替换
│  └─ 守护进程启动时 -socket "" 禁用了控制面
├─ /healthz 503
│  ├─ 刚启动，等 1–2 个 stats_interval
│  ├─ stats_interval 过长
│  ├─ Runner 没有进入循环/Engine 卡住
│  └─ metrics 端点绑错地址/端口
└─ status 有快照但 packets=0
   ├─ TUN 没收到包：路由/策略路由/接口 down
   ├─ TUN 读写端未接线/对端未发包
   ├─ MTU/分片导致包被丢在更早路径
   └─ 用 ip -s link、tcpdump、tracekit 确认
```

排障命令：

```bash
# 进程与监听
pgrep -af 'tun-cake'
ss -ltnp | grep 9090
ls -l /run/tun-cake.sock

# 健康与状态
curl -i 127.0.0.1:9090/healthz
curl -fsS 127.0.0.1:9090/metrics | head
./tun-cake status -json -socket /run/tun-cake.sock

# TUN 计数与路由
ip -s link show cake0
ip addr show cake0
ip route get 192.0.2.1

# 日志
journalctl -u tun-cake -n 100 --no-pager
```

### 5.6 指标陈旧 / Engine 卡住

```text
snapshot_age 持续增大
├─ tun_cake_up=1 但 age 增长
│  ├─ CPU 饱和/被限流 → 查 cgroup、ps、负载
│  ├─ Engine 循环卡在 Dequeue/AQM/输出
│  ├─ tracekit 写盘阻塞/磁盘满
│  ├─ TUN 读写阻塞（对端不读/设备异常）
│  └─ 死锁/panic 前的最后日志
├─ tun_cake_up=0 且从未变 1
│  ├─ 刚启动 → 等 stats_interval
│  ├─ stats_interval=0 回退 1s；确认 Runner 在跑
│  └─ metrics publisher 未接上 OnSnapshot
└─ 抓取失败
   ├─ 端口/防火墙/监听地址
   ├─ 进程退出
   └─ Prometheus 目标配置
```

处理：

```bash
# 看最后日志与退出原因
journalctl -u tun-cake -n 200 --no-pager
systemctl status tun-cake

# 看 CPU/内存/IO
ps -o pid,rss,pcpu,stat,wchan:24,cmd -p "$(pgrep -f 'tun-cake -run' | head -1)"
cat /proc/$(pgrep -f 'tun-cake -run' | head -1)/status | grep -E 'VmRSS|Threads'

# 临时降低观测开销（需要重启）
# -log-level warn、-trace-dir ""、增大 stats_interval
```

如果是 tracekit 磁盘写满或 CPU 过高，先关闭 `-trace-dir`（设为空字符串）
或提高 `-trace-level`，再重启验证。若是 Engine 卡死，保留现场（日志、
`SIGQUIT` goroutine dump、trace 文件）后按回滚流程重启。

### 5.7 命令速查

| 目的 | 命令 |
|---|---|
| 校验配置 | `./tun-cake -config /etc/tun-cake/config.json` |
| 看全局状态 | `./tun-cake status -socket /run/tun-cake.sock` |
| 看状态 JSON | `./tun-cake status -json -socket /run/tun-cake.sock` |
| 看活跃队列 | `./tun-cake flows -active -sort backlog -limit 20 -socket /run/tun-cake.sock` |
| 看丢包 Top | `./tun-cake flows -sort drops -limit 20 -socket /run/tun-cake.sock` |
| 看某 hash | `./tun-cake flows -hash 0x89abcdef -json -socket /run/tun-cake.sock` |
| 看指标 | `curl -fsS 127.0.0.1:9090/metrics` |
| 看健康 | `curl -i 127.0.0.1:9090/healthz` |
| 看单包丢弃 | `/tmp/tracekit query --dir ./out --event 'queue.drop' --level warn` |
| 看 trace 统计 | `/tmp/tracekit stats --dir ./out --by event --top 10` |

### 5.8 用 tracekit 定位单包

适合“指标看不出、但用户报特定流量异常”的场景：

```bash
# 启动时记录 trace id（日志中的 session.start/ trace 0x...）
sudo ./tun-cake -run -config /etc/tun-cake/config.json -trace-level debug

# 查丢弃/标记/出队事件
/tmp/tracekit query --dir ./out --event 'queue.drop' --level warn
/tmp/tracekit query --dir ./out --event 'queue.mark'
/tmp/tracekit query --dir ./out --event 'queue.dequeue'

# 按事件统计，找异常集中的 flow/tin
/tmp/tracekit stats --dir ./out --by event --top 10
```

注意：

- `/tmp/tracekit` 需从 [tracekit 仓库](https://github.com/medivhc/tracekit)
  构建（或使用发布版）；`third_party/tracekit` 是仅库副本（固定 tracekit
  v0.3.0，见 `third_party/tracekit/VERSION`），不含
  `cmd/tracekit`。本仓库的完整事件/字段表见
  [manual/troubleshooting.md §7](manual/troubleshooting.md#7-trace-接入点核对)。
- tracekit 使用预分配 ring + 后台写线程；ring 满会丢事件并计数，不阻塞
  Engine。不要因为“trace 里没有”就断定事件没发生。
- 高 pps 下长期开启会增加 CPU/磁盘开销；排障后恢复 `-trace-dir ""` 或
  `-trace-level info`。
- trace 事件字段与 `queue.drop` 的 `reason` 可对应 `drop_reasons_total`
  的 label；但聚合指标仍是长期监控的首选。

---

## 6. 变更、重启与回滚

### 6.1 标准变更流程

1. **评估**：确认目标（降时延/降丢包/提吞吐）、当前 `rate_bits`、`target`、
   `tin_mode`、`flow_mode` 和真实链路。
2. **写新配置**：不要原地改；保留上一版 `.bak`。
3. **静态校验**：不带 `-run` 跑一次，确认输出与预期一致。
4. **维护窗口/灰度**：单实例重启；多实例逐台滚动。
5. **观察**：至少覆盖一个业务高峰或 10 分钟，检查：
   - `tun_cake_up`、`snapshot_age_seconds`
   - `ingress` 丢包
   - `blue` 丢包率、`ecn_marks` 比例
   - 每 tin backlog
   - `status`/`flows` 与业务指标
6. **回滚条件**：入口丢包持续、AQM 丢包率超 SLO、backlog 不回落、
   Engine 卡住/CPU 打满、业务 RTT 恶化。

### 6.2 systemd 示例

```ini
[Unit]
Description=tun-cake userspace CAKE qdisc
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
ExecStart=/usr/local/bin/tun-cake -run \
  -config /etc/tun-cake/config.json \
  -socket /run/tun-cake.sock \
  -metrics-listen 127.0.0.1:9090 \
  -log-level info \
  -log-format json
Restart=on-failure
RestartSec=2s
LimitNOFILE=65536
# TUN 需要 CAP_NET_ADMIN；优先用 AmbientCapabilities，避免整进程 root
AmbientCapabilities=CAP_NET_ADMIN
CapabilityBoundingSet=CAP_NET_ADMIN
NoNewPrivileges=true
ProtectSystem=full
ProtectHome=true
# 如需 trace，在 ExecStart 显式加 -trace-dir /var/lib/tun-cake/trace；
# 不需要时传 -trace-dir "" 关闭。

[Install]
WantedBy=multi-user.target
```

> `-socket /run/tun-cake.sock` 要求 `/run` 可写；示例用 `ProtectSystem=full`
> 保留 `/run` 的可写性。若改用 `ProtectSystem=strict`，需要把 socket 放进
> `RuntimeDirectory` 并同步修改所有查询命令的 `-socket` 路径。
> 所有守护进程 flag（`-config` 除外）都可用 `PLTN_TUNCAKE_<UPPER_SNAKE_FLAG>`
> 覆盖，例如 `PLTN_TUNCAKE_TRACE_CAPACITY=65536`、
> `PLTN_TUNCAKE_TRACE_FLUSH=250ms`、`PLTN_TUNCAKE_TRACE_DIR=/var/lib/tun-cake/trace`；
> 显式 CLI 参数优先于环境变量。

### 6.3 回滚

```bash
# 保留上一版配置
sudo cp -a /etc/tun-cake/config.json /etc/tun-cake/config.json.bak

# 回滚
sudo cp -a /etc/tun-cake/config.json.bak /etc/tun-cake/config.json
sudo systemctl restart tun-cake

# 验证
curl -fsS 127.0.0.1:9090/healthz
./tun-cake status -socket /run/tun-cake.sock
```

如果新版本二进制本身有问题，回滚到上一版二进制并保留配置；当前版本号
可通过 `tun-cake -version` 和 `tun_cake_build_info{version=...}` 核对。

### 6.4 日志与 trace 保留

- 进程日志：交给 journald/日志平台；生产用 `-log-format json`。
- tracekit NDJSON：按天/会话分文件；默认每 8 MiB 分段，但**不会自动删除旧
  段**。高 pps 下体积大，建议只在排障窗口开启，并配置外部轮转
  （`copytruncate`）或定期移动目录的保留策略。
- 缓存配置：`-trace-capacity` 默认 `32768`（保持 0.4.0；显式 `65536` 对齐
  tracekit SDK 默认，上限 `1048576`），`-trace-flush` 默认 `100ms`（范围
  `1ms…10s`，`0` 表示默认）。非法值或负值在打开 TUN 前直接失败；非零
  `<1ms` 的 flush 会钳到 `1ms` 并告警。
- 磁盘预算：每个 flush 周期写入量约为“事件速率 × 每行字节 × flush 周期”，
  保留总量约为“事件速率 × 每行字节 × 保留时长”；flush 周期不改变事件总量，
  但会影响后台落盘批次。高 pps 链路先估算日增量再加外部保留，绝不依赖进程
  自动清理旧段。
- 仅内存：`-trace-dir ""` 不建目录、不写文件、不启动后台 flush，只保留
  `-trace-capacity` 个固定槽位（热路径零分配）；ring 满时 tracekit 丢弃并计数，
  不阻塞数据面。soak、基准和 CI 一律使用该模式，避免把磁盘写满误判成内存
  问题。
- 指标：Prometheus 保留至少覆盖一个业务周期；告警规则与 dashboard 随版本
  管理。
- 变更记录：配置版本、二进制版本、rate/target/tin/flow 变更、观察结果、
  回滚点。

### 6.5 长稳（soak）与发布前验证

P11 起，正式发布必须通过 24 小时真实 TUN soak；每次合入至少跑 quick：

```bash
# 约 2 分钟：每次合入
sudo scripts/soak-tun.sh

# 24 小时：正式发布门槛（可先用 SOAK_DURATION=3600 缩短验证流程）
sudo SOAK_PROFILE=full scripts/soak-tun.sh

# 复用发布 tarball 内二进制
sudo TUNCAKE_BIN=/usr/local/bin/tun-cake scripts/soak-tun.sh
```

脚本在一次性 netns 内启动 daemon，按 warmup/steady/overload/burst/buffer/
idle/reconnect 分阶段注入流量，采样 `/proc/<pid>` 和控制面 `status`。失败时
`KEEP=1` 保留 `soak-summary.txt`、`soak-samples.jsonl` 和 `daemon.log`。
判据、阈值、泄漏定位和完整发布检查清单见 [SOAK.md](SOAK.md)。

发布前也可以直接跑一键门禁（会生成 markdown 报告）：

```bash
# 静态检查 + tarball 校验（不需要 root）
scripts/release-checklist.sh

# 加上真实 TUN 验收 + RUNBOOK 演练（需要 root）
sudo scripts/release-checklist.sh --full

# 再加 quick soak
sudo scripts/release-checklist.sh --all
```

报告分别写到 `dist/release-checklist-report.md` 和
`dist/runbook-drill-report.md`。静态检查里的 `vendor-pin` 会对照
`third_party/tracekit/VERSION`/`UPSTREAM` 校验 vendored 副本；本机没有
tracekit checkout 时记为 WARN（`--strict` 发布模式则要求 checkout，可克隆
`medivhc/tracekit` 到同级目录或设置 `TRACEKIT_SRC`），CI 的
`vendored-tracekit` job 会把同一比对作为硬门禁。只想演练运维路径时运行
`sudo scripts/runbook-drill.sh`；它覆盖配置拒绝、status/flows、HTTP 观测、
过载计数、陈旧 socket 恢复、SIGTERM 退出和带配置重启。

用户视角验收（P16）单独运行，结果写到
`dist/user-acceptance-report.md`：

```bash
sudo TUNCAKE_BIN=/usr/local/bin/tun-cake scripts/user-acceptance.sh
```

三个场景（`call`/`fair`/`bloat`）覆盖拥塞下的语音时延、多客户端公平性和
CoDel 时延上界；口径、阈值和实测数字见
[docs/acceptance/README.md](acceptance/README.md)。

值班关注点：`tun_cake_up`/`snapshot age` 是否新鲜、`flow_count` 是否在
`-conn-timeout` 后归零、`backlog` 是否在 idle 后排空、`buffer_drops` 是否
按限长出现。若 SIGTERM 后 15s 内未退出，用 `kill -QUIT <pid>` 抓栈并保留
现场。

---

## 7. 已知限制与升级注意

以下限制来自当前 `0.4.0` + P11 的实现，不是配置错误。升级后请重新核对
指标语义和本文阈值。

| 限制 | 影响 | 运维建议 |
|---|---|---|
| `tun_cake_tin_avg_delay_seconds` / `peak` 可用了 | 反映引擎内 sojourn（RTT 代理），峰值重启归零 | 用 `tun_cake_rtt_seconds` 分位数与 `target_seconds` 对比；端到端 RTT 仍在对端测 |
| `buffer` 丢弃与限长联动 | `buffer` 只在 backlog 超过 `bufferLimit` 或 `limit` 时增长 | 看到 `buffer` 增长说明限长生效；先核对 backlog 是否符合预期 |
| `ack` 过滤默认关闭 | 默认 `ack_filter=none`，`ack` 恒 0 | 需要时显式启用并观察重传 |
| `limit` 与 rate×interval 共同决定队列上限 | 超出后从最长队列丢包，可能影响吞吐/时延 | 按业务 RTT 和内存预算设置 `limit`/`-interval`；监控 `buffer_drops` |
| `memory_limit` 保留字段 | 配置不改变内存上限 | 不要依赖 |
| `tun_cake_tin_*_total` 以 gauge 暴露 | 类型元数据不严谨 | 仍可按单调递增用 `rate`/`increase`，但不要自动推断 |
| `classify_hit_ratio` 是 0..1，`status` 是 0..100 | 两处尺度不同 | dashboard/告警统一用一个来源 |
| `ingress` 不计入 `drops_total` | 只看 `drops_total` 会漏掉入口丢包 | 总丢包率同时算两者 |
| `overlimit` 不是丢包 | 容易被误读为丢包 | 看语义：整形门未开事件 |
| DRR 极端 host 负载下份额近似 | 单 host 大量 bulk 流时选择循环有扫描上限，服务轮转但 per-host 份额不精确 | 监控 CPU、`snapshot_age` 与 p99 |
| tracekit 不自动清理旧段 | 长时间开启 NDJSON 会占满磁盘；`-trace-capacity`/`-trace-flush` 只调缓存与落盘节奏，不提供保留策略 | soak/基准用 `-trace-dir ""`；用 `tun_cake_trace_segment_bytes`/`trace.segment_bytes` 观察占用，生产按事件速率×行字节估算日增量并加外部轮转 |
| HTTP `/metrics` 60s 空闲超时 | keep-alive 连接会被回收 | 抓取客户端自动重连即可 |
| 不支持热更新 | 改配置必须重启 | 维护窗口/滚动重启 |
| Engine 单 goroutine | 单核瓶颈；高 pps 可能入口丢包 | 监控 CPU/`ingress`；必要时分方向/分实例 |
| 真实 TUN 容量基准有限 | 文档 pps 不是生产容量 | 先用 `scripts/e2e-tun.sh` 验证路径，再按站点 netns/真实链路压测 |
| MVP 单方向优先 | 入方向可能未整形 | 确认部署方向与设计一致 |

### 升级检查清单

- [ ] 读新版本 `docs/RUNBOOK.md`、`docs/manual/observability.md` 和
      `docs/SOAK.md` 的指标/阈值差异。
- [ ] 确认 `tun_cake_build_info{version=...}` 与预期一致。
- [ ] 重新核对 `avg/peak delay`、`ack`、`buffer`、`limit` 语义：P11 起
      `limit`/bufferLimit 会实际丢包，`buffer_drops` 不再是恒 0。
- [ ] 按新预算复核 `limit`、`-interval` 与入口队列，确认 backlog 上界符合
      内存规划。
- [ ] 跑一次 `sudo scripts/soak-tun.sh` quick，确认站点环境无 FD/连接/队列
      异常。
- [ ] 用 `docs/benchmarks.md` 的方法复跑基线，更新站点阈值。
- [ ] 在维护窗口验证回滚路径与配置兼容性。
- [ ] 更新 dashboard/告警规则中的指标类型、尺度和标签。

---

## 8. 附：一页纸排障顺序

```text
1. 进程在吗？          pgrep -af tun-cake
2. 端点通吗？          curl -i 127.0.0.1:9090/healthz
3. 快照新吗？          tun_cake_up / tun_cake_snapshot_age_seconds
4. 有流量吗？          rate(tun_cake_packets_total[1m])
5. 丢什么？            ingress / blue / overlimit / drops_total
6. 排多少？            tun_cake_tin_backlog_bytes
7. 谁在排？            tun-cake flows -active -sort backlog
8. 配置对吗？          status -json 的 config + 真实链路
9. 引擎外？            ip -s link / tc -s qdisc / 上游 / CPU
10. 要不要回滚？       入口丢包/高丢包/卡死 → 先回滚再定位
```

> 记住三个最容易误判的点：
> **`ingress` 不在 `drops_total` 里**、
> **`avg/peak delay` 当前恒 0**、
> **`limit`/bufferLimit 从 P11 起会实际丢包（`buffer`）**。
