# P74 V05-02 trace 缓存可观测（2026-12-19）

> 分支：`p74-v05-02-trace-cache-observability` · 基线：`origin/main` `51fb7b0`
> （P73 平台基线合入、P73 V05-01 记录恢复后）· 版本：`0.4.0`（未变更）
> 固定用例：`TestP74V0502TraceCacheObservabilityContract`
> 设计依据：[`docs/design/v05-m0.md`](../design/v05-m0.md) V05-02、
> [`docs/ROADMAP.md`](../ROADMAP.md) §3.1 V05-02、issue #15
> 关联：[V05-01 记录](p73-v05-01-trace-cache-config.md)、
> [可观测性手册](../manual/observability.md)、[已知问题](../known-issues.md)

P74 实现 v0.5 V05-02 **trace 缓存可观测面**：在不改变数据面、既有
`status` 字段/表格文本、既有指标、事件词汇、NDJSON/运行时 JSONL 字段、
CLI dry-run 输出、0.4.0 默认值和版本的前提下，把 tracekit ring 与落盘计数
暴露到 `status`（含 `status -json` 与 HTTP `/status`）和 `/metrics`。

**结论：V05-02 的 `status` `trace` 对象、13 个 `tun_cake_trace_*` 指标、
与 `tracekit.Stats()` 对账、仅内存磁盘计数恒 0、无快照旧行为与契约测试全部
通过；W7/A9/A10 仍为 `BLOCKED`/`NOT RUN`/`BLOCKED`，本轮未运行目标机。**
构建机单元/契约测试 PASS 不等于目标机 PASS。

## 1. 基线与范围

| 项 | 值 |
|---|---|
| `origin/main` | `51fb7b0`（P73 Windows/Android 契约与基准基线） |
| 分支 | `p74-v05-02-trace-cache-observability` |
| 设计基线 | M0 定稿 V05-02（数据来源冻结为 `tracekit.Stats()`） |
| 版本 | `0.4.0`；Android `versionName=0.4.0`、`versionCode=7` |
| 运行时改动 | `internal/control/{control.go,http.go,render.go,trace.go}`、`cmd/tun-cake/main.go` |
| 测试改动 | `internal/control/trace_test.go`、`cmd/tun-cake/trace_observability_test.go`、`tests/contract/metrics_contract_test.go`、`tests/contract/p74_v05_02_trace_cache_observability_contract_test.go` |
| 文档改动 | observability / troubleshooting / cli / parameters / RUNBOOK / contract / README，CHANGELOG / RELEASE / ROADMAP / known-issues / 验收索引 / 契约测试索引 |
| 未触碰 | `third_party/tracekit`（vendored v0.3.0）、分类/队列/整形/ACK 过滤/RTT、事件词汇、NDJSON 与运行时 JSONL schema、版本号 |

## 2. 暴露面

### 2.1 `status` 的 `trace` 对象

`control.Status` 新增 `trace` 对象（`status -json` 与 HTTP `/status` 同源；
表格在既有行后追加 `trace cache` / `trace disk` 两行，不改既有键/文本）：

| 字段 | 来源 | 说明 |
|---|---|---|
| `capacity` | `Stats().Capacity` | ring 配置容量（tracekit 将正值取整到 2 的幂） |
| `emitted` | `Stats().Emitted` | 已被 ring 接受的事件数 |
| `dropped` | `Stats().Dropped` | ring 覆盖/槽位竞争丢弃事件数（不是数据面丢包） |
| `truncated` | `Stats().Truncated` | 放不进槽位而被截断的事件数 |
| `written` | `Stats().Written` | 成功交给 NDJSON sink 的事件行数 |
| `write_errors` | `Stats().WriteErrors` | 写入与 flush 错误（`WriteLine` 与 `Flush`） |
| `rejected` | `Stats().Rejected` | tracer 关闭后 `Emit` 被拒绝的事件数 |
| `ring_len` | `Stats().RingLen` | ring 当前保留事件数 |
| `segments` | `Stats().Segments` | sink 累计创建分段数 |
| `persist` | `Stats().Persist` | 是否启用落盘（false=仅内存） |
| `closed` | `Stats().Closed` | tracer 是否已关闭 |
| `segment_files` | 宿侧只读扫描 | `-trace-dir` 下现有 `tracekit-*.ndjson` 常规文件数；仅内存/扫描失败为 0 |
| `segment_bytes` | 宿侧只读扫描 | 上述文件总字节数；仅内存/扫描失败为 0 |

- 快照发布时通过 `Publisher.SetTraceProvider` 采样进不可变快照；无 provider
  时 `trace` 为零值对象，既有 `NewPublisher` 调用兼容，新指标仍输出。
- 目录扫描为只读（`os.ReadDir` + `Info`），不创建/修改/删除文件；扫描失败
  仅让磁盘计数为 0，不阻塞快照发布或数据面。仅内存模式
  （`-trace-dir ""` / `Stats().Persist=false`）不扫描且磁盘计数恒为 0。
- 磁盘计数是目录当前快照（同目录中其他匹配命名的常规文件也计入），与
  `segments`（sink 累计创建段数）口径不同；文档已明确。

### 2.2 `/metrics` 新增指标族

指标追加在既有直方图之后，均为无标签族，类型与 HELP 由契约测试固定：

| 指标 | 类型 | 含义 |
|---|---|---|
| `tun_cake_trace_capacity` | gauge | ring 配置容量 |
| `tun_cake_trace_ring_len` | gauge | ring 当前保留事件数 |
| `tun_cake_trace_emitted_total` | counter | 已接受进 ring 的事件数 |
| `tun_cake_trace_dropped_total` | counter | ring 覆盖/槽位竞争丢弃数 |
| `tun_cake_trace_truncated_total` | counter | 截断事件数 |
| `tun_cake_trace_written_total` | counter | 成功写入 NDJSON 的事件行数 |
| `tun_cake_trace_write_errors_total` | counter | `WriteLine` 与 `Flush` 错误数 |
| `tun_cake_trace_rejected_total` | counter | 关闭后被拒绝的 Emit 数 |
| `tun_cake_trace_segments_total` | counter | sink 累计创建分段数 |
| `tun_cake_trace_persist` | gauge | 是否落盘（1=NDJSON sink，0=仅内存） |
| `tun_cake_trace_closed` | gauge | 是否已关闭（1=已关闭） |
| `tun_cake_trace_segment_files` | gauge | 目录中 `tracekit-*.ndjson` 常规文件数 |
| `tun_cake_trace_segment_bytes` | gauge | 上述文件总字节数 |

- 既有指标名/类型/标签/顺序与 `tun_cake_build_info`、`tun_cake_up` 语义
  不变；仅新增这 13 个族。
- 无快照时 `/metrics` 仍返回 200，只输出 `tun_cake_build_info` 与
  `tun_cake_up 0`，不提前暴露 trace 指标族（provider 存在也不泄漏）。
- 所有 trace 字段/指标与 `tracekit.Stats()` 逐字段对账；`write_errors`
  覆盖 `WriteLine` 与 `Flush` 错误（含 command flush 失败场景）。

## 3. 磁盘预算与日志口径

- `-trace-dir ""` 为零磁盘占用模式，磁盘计数恒为 0；非空目录仍按
  tracekit 默认 **8 MiB** 分段轮转，**不自动删除旧段**（KI-09）。
- 运维用 `tun_cake_trace_segment_bytes` / `tun_cake_trace_segment_files`
  （或 `status` 的 `trace.segment_bytes` / `trace.segment_files`）观察当前
  占用与段数，并按“事件速率 × 每行字节 × flush 周期”估算写入量、按“事件
  速率 × 每行字节 × 保留时长”估算磁盘预算；外部使用 logrotate
  （`copytruncate`）或定期移动目录。
- ring 满时丢弃是 tracekit 可观测行为（`dropped`/`tun_cake_trace_dropped_total`），
  不是数据面丢包；写盘失败只累计 `write_errors` 并继续，不阻塞热路径。
- `docs/manual/observability.md` §5 已把旧的“V05-02 尚未新增指标”表述替换为
  已实现指标/对账/磁盘预算说明；同步 troubleshooting/cli/parameters/RUNBOOK/
  contract/README 与验收/契约索引，并恢复被 `51fb7b0` 覆盖的 P73 V05-01
  文档条目；P73 合并后最终编号为 V05-01 §3.30/§1.40、P73 平台基线
  §3.31/§1.41、V05-02 §3.32/§1.42、P74 平台基线 §3.33/§1.43。

## 4. 测试与验证

- `internal/control/trace_test.go`：`TraceStatusFromStats` 映射与只读扫描
  （匹配 `tracekit-*.ndjson` 常规文件、忽略其它命名与目录、仅内存/空目录/
  不存在目录为 0）、`Publisher.SetTraceProvider`（nil/清除/快照不可变）、
  `/metrics` 13 族值与无快照不泄漏、`WriteStatus` 追加 `trace cache`/
  `trace disk` 行。
- `cmd/tun-cake/trace_observability_test.go`：仅内存 4 槽容量 ring 丢弃、
  关闭后 rejected、落盘 256 B 轮转的分段文件数/总字节与磁盘对账、
  `WriteLine` 与 `Flush`（含仅 Flush）错误计数与 `tracekit.Stats()` 全字段
  对账；无 TUN 依赖。
- `tests/contract/p74_v05_02_trace_cache_observability_contract_test.go`：
  `/status` 与 `WriteStatus` JSON 的 `trace` 键/值、`/metrics` 新族 TYPE/
  HELP/值/无标签、无 provider 零值与无快照旧行为、真实 tracekit 仅内存/落盘
  与 `Stats()` 对账、表格追加行、文档/索引/版本/平台状态不变式。
- 更新 `tests/contract/metrics_contract_test.go` 的必需指标表并断言无快照时
  不出现 `tun_cake_trace_capacity`。

验证命令与结果：

```sh
gofmt -l .
go build ./...
go vet ./...
go test -count=1 ./...
go test -count=1 ./tests/contract
make verify-version
```

- `gofmt -l .`：空输出。
- `go build ./...`、`go vet ./...`：通过。
- `go test -count=1 ./...`：全包通过（含 `cmd/tun-cake`、
  `internal/control`、`tests/contract`）。
- `go test -count=1 ./tests/contract`：通过（含
  `TestP74V0502TraceCacheObservabilityContract`、既有
  `TestP73PlatformContractsBenchContract` 与
  `TestP73V0501TraceCacheConfigContract`）。
- `make verify-version`：版本保持 `0.4.0`，Android `versionCode=7`、
  `versionName=0.4.0`。

## 5. 边界与后续

- 本轮只交付 V05-02；V05-03（导出入口/流式扫描）、V05-04（格式/聚合
  golden）、V05-05（运行时 JSONL 对齐）、V05-06（性能与容量守卫）、
  V05-07（文档/迁移/发布）、V05-08（平台闭环证据）尚未开始。
- 数据面分类、队列、整形、ACK 过滤、RTT、tracekit vendored 副本、事件词汇、
  NDJSON/JSONL 字段与 0.4.0 默认 trace 行为未改动；`third_party/tracekit`
  仍受 vendored 双 ref 校验与 `TestVendorPinGates` 保护。
- Windows/wintun（issue #10）与 Android/VpnService（issue #11）支持未被
  修改；W7/A9/A10 保持 `BLOCKED`/`NOT RUN`/`BLOCKED`，不把构建机/模拟器
  PASS 写成目标机 PASS；本轮未重跑真实 TUN/soak。
- 版本仍为 `0.4.0`；KI-09 的“不自动删除旧段”仍是运维限制。
