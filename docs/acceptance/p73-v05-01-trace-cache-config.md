# P73 V05-01 trace 缓存配置面（2026-12-19）

> 分支：`p73-v05-01-trace-cache-config` · 基线：`origin/main` `e144388`
> （P72 合入后）· 版本：`0.4.0`（未变更）
> 固定用例：`TestP73V0501TraceCacheConfigContract`
> 设计依据：[`docs/design/v05-m0.md`](../design/v05-m0.md) §2、
> [`docs/ROADMAP.md`](../ROADMAP.md) §3.1 V05-01、issue #15
> 关联：[V05-01 所在路线图](../ROADMAP.md#31-v05-规划草案trace-sdk-缓存与批量导出p59-起草--p62-拆解)、
> [已知问题](../known-issues.md)、[平台覆盖台账](platform-coverage-ledger.md)

P73 实现 v0.5 M0 定稿中的 **V05-01 缓存配置面**：新增可选 daemon flag
`-trace-capacity` 与 `-trace-flush`，在打开 TUN 之前完成数值校验，并固定仅
内存/落盘两级生命周期、默认 8 MiB 分段轮转与磁盘预算文档。本轮不实现
V05-02 的 `status`/`/metrics` 计数、V05-03 的导出入口或 V05-04 的 golden，
也不改数据面、事件词汇、NDJSON 字段、运行时 JSONL schema、dry-run 输出、
版本或目标机状态。

**结论：V05-01 的 flag、默认值、校验、环境变量覆盖与生命周期测试全部
通过；0.4.0 默认行为（32768 槽 / 100ms / `./out` / 8 MiB 轮转）保持不变，
W7/A9/A10 仍为 `BLOCKED`/`NOT RUN`/`BLOCKED`。**

## 1. 基线与范围

| 项 | 值 |
|---|---|
| `origin/main` | `e144388`（P72 合入后） |
| 分支 | `p73-v05-01-trace-cache-config` |
| 设计基线 | M0 定稿（P72，`docs/design/v05-m0.md`） |
| 版本 | `0.4.0`；Android `versionName=0.4.0`、`versionCode=7` |
| 运行时改动 | `cmd/tun-cake/main.go`（仅 trace 配置解析与启动校验） |
| 测试改动 | `cmd/tun-cake/trace_config_test.go`、`cmd/tun-cake/env_test.go`、`tests/contract/p73_v05_01_trace_cache_config_contract_test.go` |
| 未触碰 | 分类/队列/整形/ACK 过滤/RTT、事件词汇、NDJSON/JSONL schema、指标、Win/Android 适配器 |

## 2. Flag 默认值与校验

| flag | 类型 | 默认 | 取值与行为 |
|---|---|---|---|
| `-trace-capacity` | int | `32768` | `0`=进程默认 `32768`；负值失败；正值传给 tracekit 并向上取整到 2 的幂；上限 `1048576`（`1<<20`） |
| `-trace-flush` | duration | `100ms` | `0`=进程默认 `100ms`；负值失败；`>10s` 失败；非零 `<1ms` 钳到 `1ms` 并输出 WARN 日志 |

- 默认容量保持 `32768`，与 0.4.0 `initTrace` 固定值一致；显式
  `-trace-capacity 65536` 才对齐 tracekit SDK 的 `65536` 默认容量。
- `-trace-flush` 默认 `100ms` 同时满足 0.4.0 与 tracekit SDK。
- 两个 flag 均由 `applyEnvDefaults` 支持
  `PLTN_TUNCAKE_TRACE_CAPACITY` / `PLTN_TUNCAKE_TRACE_FLUSH`；优先级为
  默认值 < 环境变量 < 显式 CLI。
- dry-run（不加 `-run`）与 `-run` 共用 `resolveTraceConfig`，校验发生在
  `tunio.Open` 之前；校验失败不回退默认值。

实际 dry-run 输出（`go build ./cmd/tun-cake` 后复跑）：

| 输入 | 退出码 | stderr / 行为 |
|---|---|---|
| `-trace-capacity -1` | 1 | `tun-cake: trace-capacity must be >= 0` |
| `-trace-capacity 1048577` | 1 | `tun-cake: trace-capacity must be <= 1048576` |
| `-trace-flush -1ms` | 1 | `tun-cake: trace-flush must be >= 0` |
| `-trace-flush 11s` | 1 | `tun-cake: trace-flush must be <= 10s` |
| `-trace-level nonsense` | 1 | `tun-cake: tracekit: invalid level "nonsense"`（现在 dry-run 同样失败） |
| `-trace-capacity 0 -trace-flush 0` | 0 | 使用 `32768` / `100ms` |
| `-trace-capacity 1000 -trace-flush 1ms` | 0 | 启动成功；`initTrace` 实测容量取整为 `1024` |
| `-trace-capacity 65536 -trace-flush 10s` | 0 | 边界值接受 |
| `-trace-flush 500us` | 0 | 输出 `msg="trace flush interval clamped" requested=500µs effective=1ms min=1ms` |
| `-trace-dir <不存在目录>`（dry-run） | 0 | 不创建目录，不打开 TUN |
| `PLTN_TUNCAKE_TRACE_CAPACITY=-1` | 1 | 环境变量覆盖同样走校验 |
| `PLTN_TUNCAKE_TRACE_CAPACITY=65536 PLTN_TUNCAKE_TRACE_FLUSH=250ms` | 0 | 环境变量生效，显式 CLI 可再覆盖 |

## 3. 生命周期、轮转与磁盘预算

`cmd/tun-cake/trace_config_test.go` 直接调用 `resolveTraceConfig` +
`initTrace` 验证（不依赖 root/TUN）：

| 场景 | 结果 |
|---|---|
| 默认与零值 | capacity `32768`；flush `100ms`；`0` 不落到 SDK 的 `65536` |
| 仅内存 `-trace-dir ""` | `Stats().Persist=false`、`Segments=0`、`Written=0`；`Emit` 后可 `Snapshot()`；`Close()` 不写文件 |
| 落盘目录 | `Init` 时创建目录并打开 NDJSON；capacity `1000` 由 tracekit 取整为 `1024`；`Emit` 后 `Close()` 得 `Written=1`、`Segments=1`，分段文件包含事件 |
| 默认 8 MiB 轮转 | 40,000 条含 200 B 字段的事件：`Emitted=40000`、`Written=40000`、`Dropped=0`、`Truncated=0`、`Segments=2` |
| `<1ms` flush | `500µs` 归一化为 `1ms` 并返回 `clamped=true`；`1ms` 不告警 |
| 校验边界 | 负容量、`1048577`、负 flush、`11s`、非法 level 全部拒绝且文案匹配 |

磁盘预算与轮转已写入
[`docs/manual/observability.md` §5](../manual/observability.md#5-trace-缓存配置与磁盘预算)、
[`docs/RUNBOOK.md`](../RUNBOOK.md) 与 CLI/manual 文档：

- 分段阈值仍为 tracekit 默认 **8 MiB**，不新增 `-trace-segment-bytes`；
- 旧段**不自动删除**（KI-09）；单个 flush 批次写入量约
  `事件速率 × 每行字节 × flush 周期`，保留总量约
  `事件速率 × 每行字节 × 保留时长`，需要外部 logrotate（`copytruncate`）或
  定期移动目录；
- `-trace-dir ""` 为零磁盘占用模式，仅保留 `-trace-capacity` 个固定槽位；
  ring 满时丢弃并计数，不阻塞数据面；
- 容量/已用/丢弃/写错误/分段的 `status` 与 `/metrics` 暴露属于 V05-02，
  本轮未新增指标或 JSON 字段。

## 4. 契约与文档更新

- 新增 `TestP73V0501TraceCacheConfigContract`：真实构建二进制后验证 help
  默认值、非法值退出码 `1` 与文案、dry-run 合法边界、`500us` 钳制告警、
  `-trace-dir` dry-run 不落盘、环境变量覆盖与 CLI 优先，并固定本验收记录、
  CHANGELOG/RELEASE/ROADMAP/known-issues/验收与契约索引以及 0.4.0 版本不变式。
- 更新用户文档：`docs/manual/cli.md`、`docs/manual/parameters.md`、
  `docs/manual/observability.md`、`docs/manual/troubleshooting.md`、
  `docs/manual/README.md`、`README.md`、`docs/RUNBOOK.md`。
- 更新记录入口：`CHANGELOG.md`、`docs/RELEASE.md` §3.30、
  `docs/ROADMAP.md` §1.40 与 §3.1、`docs/known-issues.md`、
  `docs/acceptance/README.md`、`tests/contract/README.md`。
- 未修改 `docs/design/v05-m0.md` 的冻结设计内容；平台状态 W7/A9/A10 与
  issue #10/#11 证据口径保持不变。

## 5. 验证命令与结果

```bash
gofmt -l .
go build ./...
go vet ./...
go test ./cmd/tun-cake -count=1 -v
go test -count=1 ./tests/contract
go test -count=1 ./...
bash -n scripts/*.sh
make verify-version
```

- `gofmt -l .`：空输出。
- `go build ./...`、`go vet ./...`：通过。
- `cmd/tun-cake`：单元测试全绿（含 `TestResolveTraceConfigDefaultsAndValidation`、
  `TestInitTraceLifecycle`、`TestApplyEnvDefaultsTraceCacheFlags`）。
- `tests/contract`：全部通过（含 `TestP73V0501TraceCacheConfigContract`）。
- `go test -count=1 ./...`：全包通过；`tests/integration`、`mobile/tuncake`
  与数据面包无回归。
- `make verify-version`：版本保持 `0.4.0`、Android `versionCode=7`、
  `versionName=0.4.0`。

## 6. 边界与后续

- 本轮只交付 V05-01；V05-02（缓存可观测指标）、V05-03（`trace export`）、
  V05-04（格式/聚合 golden）、V05-05（运行时 JSONL 对齐）、V05-06（性能与
  容量守卫）、V05-07（迁移/发布文档）尚未开始。
- 数据面分类、队列、整形、ACK 过滤、RTT 与热路径零分配实现未改动；新增
  flag 只在启动时读取一次并写入不可变 `tracekit.Config`。
- Windows/wintun（issue #10）与 Android/VpnService（issue #11）支持未被
  修改；本轮不运行目标机验收，W7/A9/A10 保持
  `BLOCKED`/`NOT RUN`/`BLOCKED`，不把构建机结果写成目标机 PASS。
- 版本仍为 `0.4.0`；`-trace-dir ""` 仍为零磁盘模式，KI-09 的“不自动删除
  旧段”仍是运维限制。
