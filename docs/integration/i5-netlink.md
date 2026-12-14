# W-I5 网络全家桶：tun-cake 集成面

> 任务：tun-cake issue #14（W-I5）· 分支 `i5-netlink`
> 适用代码：`cmd/tun-cake`、`internal/control`、`internal/netlink`、`internal/trace`
> 固定用例：[`tests/contract/i5_netlink_contract_test.go`](../../tests/contract/i5_netlink_contract_test.go)
> 验收记录：[`../acceptance/i5-netlink.md`](../acceptance/i5-netlink.md)

W-I5 的目标链路是：

```text
quicktunnel 隧道 -> tun-cake 分流 -> certwarden/certmesh 证书 -> logboat 审计 -> gopaste 分享
                                  \____ 全链 tracekit 串联 ____/
                                  \____ platoon G-INT 注入故障演示 ____/
```

tun-cake 负责其中的**整形/分流跳**。本文只描述 tun-cake 已经实现并可被车队
调用的接口，以及如何用 `netlink check` 验证整条链。其他服务的真实实现状态
单独列出，避免把契约替身当成端到端 PASS。

## 1. 诚实状态

| 跳 | 角色 | 当前状态 | tun-cake 侧如何对接 |
|---|---|---|---|
| quicktunnel | 隧道 | 设计阶段（W-01），无可运行服务 | 读取 `/healthz`、`/metrics`、tracekit 目录 |
| tun-cake | 分流/整形 | **已实现** | 本文第 2–5 节 |
| certwarden | 公网证书 | **已实现**（独立仓库） | 同上；tun-cake 不直接调用其私有 API |
| certmesh | 私网身份 | 设计阶段（W-01） | 同上 |
| logboat | 审计 | 设计阶段（W-01） | 审计事件用同一 `PLTN_TRACE_ID` 落 tracekit NDJSON |
| gopaste | 分享 | 设计阶段（W-01） | 同上 |
| platoon G-INT | 故障注入/重派发 | **BLOCKED**：仅有 `docs/INTEGRATION.md` 蓝图，无 watchtower 实现 | tun-cake 提供可探测的失败面与重派发事件词汇 |

因此本轮能给出的真实证据只有：

- tun-cake 自身的 HTTP/指标/trace 接口与 `netlink` 子命令；
- 用真实 tun-cake 引擎 + 五个**明确标注的契约替身**跑通的链路检查与故障
  排练；
- 真实跨仓库端到端与 platoon G-INT 注入仍为 `BLOCKED`。

## 2. 车队 HTTP 面

`-metrics-listen <addr>` 暴露的只读路由（完整矩阵见
[`docs/contract.md` §3](../contract.md#3-http-契约)）：

| 路由 | 用途 |
|---|---|
| `GET /healthz` | 默认仍是文本 `ok\n`；首份快照前 `503` |
| `GET /healthz?format=json` | JSON 健康形状（也可用 `Accept: application/json`） |
| `GET /health` | JSON 健康别名，供统一探针使用 |
| `GET /version` | `service`/`version`/`pid` 身份 |
| `GET /metrics` | Prometheus 文本，含三个车队别名 |
| `GET /status` | 完整快照，排障用 |

JSON 健康形状：

```json
{
  "ok": true,
  "status": "ready",
  "uptime": 12.5,
  "uptime_ns": 12500000000,
  "version": "0.4.0",
  "service": "tun-cake",
  "pid": 4242,
  "snapshot": true,
  "snapshot_age_seconds": 0.2
}
```

`status` 在首份快照前是 `starting`，之后是 `ready`；`ok` 与 HTTP 状态码
一致。`/version` 不依赖快照，适合在启动早期做身份校验。

## 3. 车队指标别名

platoon 的统一探针只需要三个名字。tun-cake 不重命名既有指标，而是增加
无标签投影：

| 统一名字 | tun-cake 指标 | 语义 |
|---|---|---|
| `requests_total` | `tun_cake_requests_total` | 等同于 `tun_cake_packets_total`（已交付 L3 包） |
| `errors_total` | `tun_cake_errors_total` | `drops + ingress_drops + tun_rx_errors + tun_tx_errors` |
| `latency_ms_p99` | `tun_cake_latency_ms_p99` | 全局 RTT 代理直方图 p99，毫秒，取桶上界 |

`latency_ms_p99` 是**引擎内 enqueue→dequeue 驻留**的 p99 代理，不是端到端
TCP RTT；需要精确分位时继续用
`histogram_quantile(0.99, tun_cake_rtt_seconds_bucket)`。别名只读快照，不增加
数据面开销，也不改变原有指标名。

## 4. trace 串联

### 4.1 上游传入 trace

tun-cake 启动时读取以下环境变量（也可用同名 flag）：

| 环境变量 | flag | 含义 |
|---|---|---|
| `PLTN_TRACE_ID` | `-trace-id` | 加入上游 trace；接受十进制或 `0x` 十六进制 |
| `PLTN_PARENT_SPAN_ID` | `-parent-span` | 上游父 span；必须同时提供 trace id |
| `PLTN_CHAIN_ID` | `-chain-id` | 链标识，写入 session 事件（默认空） |
| `PLTN_NODE` | `-node` | 节点名，写入 session 事件（默认主机名） |

`PLTN_PARENT_SPAN_ID` 单独出现会启动失败，避免拼错后静默新建一条断开的
trace。session 事件（`tun-cake.session` 的 start/stop）现在带
`service=tun-cake`、`node`、`chain_id`，队列事件继续沿用同一个 trace id。

### 4.2 全链事件词汇

`netlink` 排练使用以下事件名，真实服务可以复用：

| 事件 | 产生者 | 关键字段 |
|---|---|---|
| `netlink.hop.start` | 任意跳 | `chain_id`、`hop`、`service` |
| `netlink.hop.end` | 任意跳 | `chain_id`、`hop`、计数 |
| `audit.chain` | logboat | `chain_id`、`hop`、`result` |
| `audit.fault` | logboat | `fault_hop`、`fault` |
| `netlink.redispatch` | platoon/logboat | `fault_hop`、`action`、`result`、`mode` |

验证时按 `PLTN_TRACE_ID` 在每一跳的 tracekit NDJSON 目录里至少找到一条事件。
tracekit 的 wire id 是 `0x` 十六进制；`netlink check` 同时接受十进制。

### 4.3 守护进程环境变量

除上面的 trace 变量外，所有守护进程 flag 都可写成
`PLTN_TUNCAKE_<UPPER_SNAKE_FLAG>`，例如：

```sh
export PLTN_TUNCAKE_METRICS_LISTEN=127.0.0.1:9090
export PLTN_TUNCAKE_RATE=8000000
export PLTN_TUNCAKE_ECN=true
```

优先级保持：内置默认值 < `-config` JSON < `PLTN_TUNCAKE_*` < 显式 CLI flag。
`-config` 本身不从环境读取。

## 5. 链注册表

`tun-cake netlink check` 读取一个 JSON registry。示例见
[`examples/netlink/registry.example.json`](../../examples/netlink/registry.example.json)。

```json
{
  "chain": "i5-netlink",
  "trace_id": "0x1234",
  "allow_partial": false,
  "hops": [
    {
      "name": "tun-cake",
      "role": "shaper",
      "url": "http://127.0.0.1:9090",
      "health_path": "/healthz",
      "metrics_path": "/metrics",
      "trace_dir": "/var/lib/platoon/traces/tun-cake",
      "required": true
    }
  ]
}
```

字段规则：

- `hops` 按链路顺序排列；`name` 必须唯一。
- 每跳至少要有一个 `url` 或 `trace_dir`。
- `health_path`/`metrics_path` 默认 `/healthz`/`/metrics`。
- 相对 `trace_dir` 相对 registry 文件解析。
- `allow_partial=false` 时六个必需跳必须齐全；预集成排练可设为 `true`，
  缺失项会进入 `failed`，不会被静默忽略。
- `trace_id` 也可以用 `-trace-id` 或 `PLTN_TRACE_ID` 覆盖。

检查判定：健康 200 + 三项车队指标齐全 + 共享 trace id 至少一条事件，三者
同时满足才算该跳 PASS。

```sh
tun-cake netlink check -registry examples/netlink/registry.example.json
tun-cake netlink check -registry ./registry.json -json
```

## 6. 契约排练 `netlink demo`

`tun-cake netlink demo` 不需要任何外部服务：

1. 启动真实 tun-cake engine（虚拟时钟、无速率限制），写入真实队列事件；
2. 启动真实 `control.NewHTTPHandler`，暴露健康/指标/版本；
3. 为 quicktunnel/certwarden/certmesh/logboat/gopaste 启动契约替身；
4. 用同一个 trace id 检查六跳；
5. 把指定跳切成 `503`，确认被检出；
6. 在 logboat trace 里写入 `audit.fault` 与 `netlink.redispatch`。

```sh
tun-cake netlink demo
tun-cake netlink demo -keep -dir ./out/i5-demo -json
tun-cake netlink demo -fault-hop certmesh
```

报告中的 `double: true` 只出现在五个替身上；tun-cake 跳永远是
`double: false`。`notes` 明确写出哪些仓库仍是 design-only，以及 platoon
重派发只是模拟事件。

> **边界**：demo 的 PASS 证明的是 tun-cake 接口、注册表检查器、trace 关联
> 和故障检测逻辑可用；它**不**证明 quicktunnel/certmesh/logboat/gopaste
> 真实实现可用，也**不**证明 platoon G-INT 能在真实集群注入故障。

## 7. 复现

```sh
go build ./...
go vet ./...
go test -count=1 ./...
go test ./tests/contract -run 'TestI5' -count=1 -v

go run ./cmd/tun-cake netlink demo -dir /tmp/i5-demo -json
```

真实跨仓库联调前，先把每个服务的 `/healthz`、`/metrics`、tracekit 目录填进
registry，再运行 `netlink check`。在那些服务落地之前，真实 E2E 状态保持
`BLOCKED`。
