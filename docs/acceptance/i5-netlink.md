# W-I5 网络全家桶验收记录（tun-cake 侧）

> 任务：tun-cake issue #14（W-I5）· 分支 `i5-netlink`
> 基线：`origin/main` `d09da8e`（P69 合入后；提交前 rebase 到 P70 `334124c`）
> 版本：`0.4.0`（未变更）
> 集成说明：[`../integration/i5-netlink.md`](../integration/i5-netlink.md)

## 1. 结论

| 范围 | 结果 | 说明 |
|---|---|---|
| tun-cake 构建 / vet / 单测 | **PASS** | `go build ./...`、`go vet ./...`、`go test -count=1 ./...` 全部通过 |
| 契约测试 | **PASS** | `go test ./tests/contract -count=1`，487 个 RUN（含子测试） |
| 版本门禁 | **PASS** | `make verify-version`，版本保持 `0.4.0` |
| `netlink` 契约排练 | **PASS（带边界）** | 真实 tun-cake 跳 + 五个明确标注的契约替身；6/6 跳 PASS，故障检出与重派发 PASS |
| 真实跨仓库全链 E2E | **BLOCKED** | quicktunnel/certmesh/logboat/gopaste 仍是 design-only；certwarden 无车队 JSON 健康面 |
| platoon G-INT 故障注入 | **BLOCKED** | platoon 只有 `docs/INTEGRATION.md` 蓝图，没有 watchtower/故障注入实现 |

**不能把第 4 行当成第 5/6 行的 PASS。** `netlink demo` 的替身只在
tun-cake 仓库内用于契约排练，报告里逐跳标记 `double: true`。

## 2. 交付内容

### 2.1 车队 HTTP 面

- `GET /healthz` 默认正文保持 `ok\n`，首份快照前 `503`。
- 新增 `GET /healthz?format=json` 与 `Accept: application/json`。
- 新增 `GET /health`（JSON 健康别名）与 `GET /version`（服务身份）。
- 所有新端点沿用 `Cache-Control: no-store` 与 `GET, HEAD` 方法约束。

### 2.2 车队指标别名

`GET /metrics` 新增三个无标签投影：

```text
tun_cake_requests_total  <-- packets_total
tun_cake_errors_total    <-- drops + ingress_drops + tun_rx_errors + tun_tx_errors
tun_cake_latency_ms_p99  <-- RTT 直方图 p99（毫秒，桶上界）
```

原有 `tun_cake_*` 指标族、`TYPE`、标签和直方图语义不变；
`tests/contract/metrics_contract_test.go` 已把三个别名纳入必需族。

### 2.3 trace 串联

- 启动支持 `PLTN_TRACE_ID` / `PLTN_PARENT_SPAN_ID` / `PLTN_CHAIN_ID` /
  `PLTN_NODE`（以及 `-trace-id` / `-parent-span` / `-chain-id` / `-node`）。
- `PLTN_PARENT_SPAN_ID` 缺少 trace id 时启动失败，避免断开 trace。
- session start/stop 事件增加 `service=tun-cake`、`node`、`chain_id`。
- 所有守护进程 flag 支持 `PLTN_TUNCAKE_<UPPER_SNAKE_FLAG>` 环境变量覆盖，
  优先级为默认值 < 配置文件 < 环境变量 < 显式 flag。

### 2.4 `netlink` 子命令

```text
tun-cake netlink check [flags]   # 读 registry，检查健康/指标/共享 trace
tun-cake netlink demo  [flags]   # 真实 tun-cake + 五个契约替身的排练
```

`internal/netlink` 提供 registry 解析、健康/指标解析、tracekit NDJSON
扫描、链检查和排练报告。`netlink check` 对每跳要求健康 200、三项车队指标
齐全、共享 trace id 至少一条事件。

## 3. 证据

### 3.1 构建与测试

```sh
go build ./...          # PASS
go vet ./...            # PASS
go test -count=1 ./...  # PASS（全部包 ok，0 FAIL）
go test ./tests/contract -count=1  # PASS
```

契约文件：

- `tests/contract/i5_netlink_contract_test.go`
  - `TestI5HTTPFleetSurfaceContract`
  - `TestI5NetlinkCLIContract`
- `internal/netlink/*_test.go`（健康/指标解析、trace 扫描、链检查、demo）
- `internal/control/health_test.go`（JSON 健康、`/version`、别名）
- `cmd/tun-cake/env_test.go`（环境变量优先级、trace id 校验）

### 3.2 排练输出

命令：

```sh
go run ./cmd/tun-cake netlink demo -keep -dir /tmp/opencode/i5-demo-final \
  -trace-id 0xfeedface
```

实际输出（2026-12-14）：

```text
i5-netlink demo: trace=0xfeedface dir=/tmp/opencode/i5-demo-final real_tun_cake=true
initial chain:
netlink chain i5-netlink trace=0xfeedface PASS (6 hops, 2 ms)
  PASS quicktunnel  double health=ready version=0.1.0-design requests=11 errors=0 p99_ms=18.5 trace_events=2
  PASS tun-cake     health=ready version=0.4.0 requests=7 errors=1 p99_ms=20 trace_events=22
  PASS certwarden   double health=ready version=0.4.0 requests=7 errors=0 p99_ms=42 trace_events=2
  PASS certmesh     double health=ready version=0.1.0-design requests=5 errors=0 p99_ms=33 trace_events=2
  PASS logboat      double health=ready version=0.1.0-design requests=9 errors=0 p99_ms=12 trace_events=2
  PASS gopaste      double health=ready version=0.1.0-design requests=3 errors=0 p99_ms=21 trace_events=2
fault injection: hop=quicktunnel detected=true redispatch=true
  note: tun-cake hop is real: engine queue events and control HTTP handler are exercised
  note: quicktunnel/certwarden/certmesh/logboat/gopaste are contract doubles because those repositories are design-only
  note: platoon G-INT re-dispatch is a simulated trace event; real watchtower-go injection remains BLOCKED
```

解读：

- `tun-cake` 跳没有 `double` 标记，`trace_events=22` 来自真实 engine + 真实
  HTTP handler。
- 其余五跳的 `double` 是诚实标记；它们的 `requests/errors/p99` 是替身
  常量。
- `detected=true` 证明检查器能定位健康失败；`redispatch=true` 只是在
  logboat trace 中写入 `netlink.redispatch`，不代表 platoon 真的重派发。

### 3.3 trace 证据

排练目录 `/tmp/opencode/i5-demo-final/traces/<hop>/*.ndjson` 中，六跳都包含
`0xfeedface` 的事件。logboat 目录额外包含：

```text
audit.chain
audit.fault        fault_hop=quicktunnel fault=healthz_503
netlink.redispatch fault_hop=quicktunnel action=platoon.redispatch result=queued mode=simulated
```

`internal/netlink/demo_test.go` 固定了这三类事件必须存在。

## 4. 未完成与解除条件

| 项 | 状态 | 解除条件 |
|---|---|---|
| quicktunnel 真实隧道跳 | BLOCKED | 仓库提供可运行的 `/healthz`、`/metrics` 与 tracekit 目录 |
| certmesh 真实私网身份跳 | BLOCKED | 同上 |
| logboat 真实审计跳 | BLOCKED | 同上，并写入 `audit.chain`/`audit.fault`/`netlink.redispatch` |
| gopaste 真实分享跳 | BLOCKED | 同上 |
| certwarden 车队面 | 部分 | 服务已实现，但需补 JSON 健康与三项车队指标别名 |
| platoon G-INT 注入/重派发 | BLOCKED | platoon 落地 watchtower 故障注入与重派发 API |

在这些条件满足前，`docs/integration/i5-netlink.md` 的 registry 只能填本地
替身或真实已实现服务；真实跨仓库 E2E 结论保持 `BLOCKED`。

## 5. 复现清单

```sh
git switch i5-netlink
go build ./...
go vet ./...
go test -count=1 ./...
go test ./tests/contract -run 'TestI5' -count=1 -v
make verify-version

go run ./cmd/tun-cake netlink demo -json -dir /tmp/i5-demo
```
