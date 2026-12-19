# P78 V05-06 性能与容量守卫验收记录（2026-12-19）

> 记录：`p78-v05-06-performance-capacity` · 分支：`p78-next` · 基线：
> `origin/main` `57fbf0e`（P77 V05-05 运行时 JSONL 合入后）· 版本：`0.4.0`
> （未变更）
> 固定用例：`TestP78V0506PerformanceCapacityContract`
> (`tests/contract/p78_v05_06_performance_capacity_contract_test.go`)；
> 热路径守卫：`TestPerfRegressionBudget`、`TestTraceCapacityGuard`、
> `BenchmarkTraceHotPath`
> 设计依据：[`docs/design/v05-m0.md`](../design/v05-m0.md) §2.5/§5、
> [`docs/ROADMAP.md`](../ROADMAP.md) §3.1 V05-06、issue #15
> 关联：[V05-01 记录](p73-v05-01-trace-cache-config.md)、
> [V05-02 记录](p74-v05-02-trace-cache-observability.md)、
> [可观测性手册](../manual/observability.md)、
> [基准汇总 §33](../benchmarks.md)

P78 实现 v0.5 的 **V05-06 性能与容量守卫**：在既有 `TestPerfRegressionBudget`
上补齐 trace 开/关与 32768/65536 两种容量的热路径基准，验证 ring 回绕前后
热路径保持 0 allocs/op，并把仅内存/落盘两级缓存与容量/内存上限写入文档。
为了让 trace 热路径真正满足零分配，本轮同时消除 `KitObserver` 字段拼接、
地址格式化和引擎连接事件快照的堆分配；数据面分类/队列/整形/ACK 过滤/RTT
语义、事件词汇、CLI 默认值、NDJSON/运行时 JSONL schema 与版本均不变。

**结论：trace 关/开（32768、65536）与后台 flush 开关前后基准均通过；§26
既有 6 项热路径用例相对基线最大变化 +7.8%（<10%），无 >10% 回退；全部热路径
用例 0 allocs/op。容量与内存上限已写明（32768=11.25 MiB、65536=22.5 MiB、
上限 1048576=360 MiB，固定预分配槽位；仅内存模式零磁盘、不启动后台 flush
goroutine）。W7/A9/A10 仍为 `BLOCKED`/`NOT RUN`/`BLOCKED`，版本 `0.4.0`、
Android `versionCode=7` 未变更，本轮未运行目标机。** 构建机单元/契约/基准
结果 PASS 不等于目标机 PASS。

## 1. 基线与范围

| 项 | 值 |
|---|---|
| `origin/main` | `57fbf0e`（P77 V05-05 运行时 JSONL 已合入） |
| 分支 | `p78-next` |
| 设计基线 | M0 定稿 §2.5 热路径约束、§5 V05-06 接口（容量/flush/0 allocs/op） |
| 版本 | `0.4.0`；Android `versionName=0.4.0`、`versionCode=7` |
| 修改代码 | `internal/trace/kit.go`（字段内联拼接、`addrText` 零分配地址格式化）、`internal/trace/trace.go`（`Recorder` 克隆 `ConnInfo`）、`internal/engine/engine.go` / `snapshot.go` / `accounting.go`（`connScratch` + `emitWithConn`） |
| 测试/基准 | `bench/trace_test.go`（新增 `BenchmarkTraceHotPath`、`TestTraceCapacityGuard`）、`bench/regression_test.go`（新增 trace 32768/65536 预算用例）、`bench/bench_test.go`（trace observer 注入）、`internal/trace/trace_test.go`（快照克隆回归） |
| 文档改动 | `docs/manual/observability.md` §5 容量/内存上限；`docs/benchmarks.md` §33；本记录；CHANGELOG/RELEASE/ROADMAP/known-issues/验收与契约索引；`docs/design/v05-m0.md` §5 进度注记 |
| 未触碰 | `third_party/tracekit`（vendored v0.3.0）、数据面分类/队列/整形/ACK 过滤/RTT、事件词汇、NDJSON 与运行时 JSONL schema、0.4.0 默认 trace 行为、CLI 默认值 |

> 基线修复：`57fbf0e` 的 P77 V05-05 squash 合入覆盖了 P77 Windows/Android
> 平台文档条目；本分支按干净提交 `a10c467` 恢复 P77 平台记录（`RELEASE`
> §3.37 / `ROADMAP` §1.47），P77 V05-05 顺延为 §3.38 / §1.48，P78 V05-06
> 使用 §3.39 / §1.49；P79 V05-07 因恢复 P78 平台记录，把 P78 V05-06
> 顺延为 §3.40 / §1.50（benchmarks §33），并同步更新本记录与契约标题断言。
> 恢复只涉及文档与契约标题，不改变运行时、版本或平台状态。

## 2. 热路径零分配改动

- **`KitObserver.OnEvent`**：保留固定 `[16]tk.Field` 数组；连接字段在
  `EvFlowNew`/`EvFlowClose`/`EvAckDrop` 分支内联追加，避免 helper 导致
  地址缓冲区逃逸；源/目的地址用栈上 `[2][64]byte` + `addrText`
  （`netip.Addr.AppendTo` + `unsafe.String`）格式化。`unsafe.String` 的结果
  只被 `EmitSpan` 同步消费到 tracekit 固定 ring 槽位，`OnEvent` 返回前完成，
  不保留到调用方之外。
- **引擎连接事件**：`Engine.connScratch trace.ConnInfo` 复用连接快照，
  `emitWithConn` 填充后同步调用 observer 并清零；不再为每次
  `EvFlowNew`/`EvFlowClose`/`EvAckDrop` 新分配 `ConnInfo`。`connInfo` 辅助
  函数保留给需要独立快照的测试/调用方。
- **`Recorder` 值语义**：`Recorder.OnEvent` 克隆 `ConnInfo`，保证测试记录
  在引擎复用 scratch 后仍保留独立快照；`trace.ConnInfo` 注释明确“observer
  需在同步 `OnEvent` 内复制保留值”的契约。
- **语义不变**：事件名称、字段顺序/取值、ring 覆盖与计数语义不变；
  未新增 `sync.Pool` 或锁；`third_party/tracekit` 未修改。

## 3. 容量与内存上限

vendored tracekit 的 ring 槽位是固定大小 `ringSlot`（含 `sync.Mutex`、
位置/时间/ID 字段、`name[48]`、`kv[256]`）。在 `linux/amd64` 实测
`unsafe.Sizeof(ringSlot{}) = 360 B`，`Init` 一次性 `make([]ringSlot, capacity)`
预分配，热路径不再增长：

| `-trace-capacity`（取整后） | 槽位预分配字节数 | 约合 | 说明 |
|---:|---:|---:|---|
| `32768`（默认） | 11,796,480 B | **11.25 MiB** | 保持 0.4.0 默认行为，`0` 也落到 32768 |
| `65536` | 23,592,960 B | **22.5 MiB** | 显式设置时对齐 tracekit SDK 默认容量 |
| `1048576`（`1<<20`，上限） | 377,487,360 B | **360 MiB** | 启动校验允许的最大值；超过即退出码 `1` |

说明：

- 正值容量由 tracekit 向上取整到 2 的幂，实际内存随取整后容量线性增长；
  上述为槽位数组本身（64 位布局），不含 Go runtime/GC、Tracer 小对象与
  `lineBuf`（初始约 1 KiB）等固定开销。该上限用于防止误配置耗尽内存，
  不是推荐生产值；高 pps 链路按事件保留窗口选择容量，并优先用
  `-trace-dir ""` 避免磁盘增长。
- `-trace-dir ""`（仅内存）：只分配 ring，不 `MkdirAll`、不打开文件、不启动
  后台 flush goroutine；`Close()` 只停 ring，磁盘相关 `status`/`/metrics`
  计数恒为 0（`Persist=false`、`Segments=0`、`Written=0`）。ring 满后覆盖
  最旧槽位并累计 `Dropped`，不阻塞数据面；`Snapshot()` 仍可读内存事件。
- `-trace-dir DIR`（落盘）：启动 `NDJSONBackend` 与后台 flush goroutine，
  按 `-trace-flush`（默认 100ms）drain；分段阈值仍为 tracekit 默认 8 MiB，
  旧段不自动删除（KI-09），需外部保留策略。后台 drain/编码产生的分配不
  进入热路径（见 §4 的 flush 基准说明）。

## 4. 基准与回归结果

环境：`12th Gen Intel(R) Core(TM) i7-12700`，Linux 5.15.0-139 x86_64，
`go1.23.1 linux/amd64`，`-cpu=1`、`-benchmem`、`-benchtime=2s`、
`-count=5`（`BenchmarkTraceHotPath`）；预算测试为 `TestPerfRegressionBudget`
的 best-of-3（100,000–200,000 ops/round）。两个场景均为 100 流、
1500 B 包长的内存虚拟时钟 path；trace on 为 `KitObserver` +
`-trace-dir ""` 仅内存 ring（flush 变体使用丢弃 sink 的后台 drain）。

### 4.1 trace 开/关与容量（`BenchmarkTraceHotPath`，5 次中位数/范围）

| 用例 | 中位 ns/op | 范围 ns/op | 中位 pps | 内存分配 | 判定 |
|---|---:|---:|---:|---|---|
| `off`（`trace.Noop`） | 318.8 | 317.4–335.7 | 3,136,887 | 0 B/op，0 allocs/op | 基线 |
| `on/capacity=32768` | 1306 | 1298–1483 | 765,696 | 0 B/op，0 allocs/op | PASS |
| `on/capacity=65536` | 1298 | 1276–1380 | 770,364 | 0 B/op，0 allocs/op | PASS |
| `on/capacity=32768/flush` | 1340 | 1327–1367 | 747,992 | 13–14 B/op，0 allocs/op | PASS（后台 drain 编码分配） |

- trace 开启后全事件路径约 1.3 µs/包（约 4.1 倍于 off），32768 与 65536
  差异在共享宿主噪声内；flush 变体相对仅内存的 ns/op 差异 <3%，说明后台
  每 100ms drain/flush 不改变热路径量级。`flush` 行的 13–14 B/op 来自后台
  NDJSON 编码 goroutine 的时间格式化（`time.Time.Format`）等，属于热路径
  之外的统计；热路径 `AllocsPerRun` 与预算测试仍为 0 allocs/op。
- 与 §26 的 6 项既有单包预算用例对照（本轮预算测试实测）：noop/64B
  13.9 ns（§26 `12.9`，+7.8%）、noop/1500B 18.4 ns（`18.7`，-1.6%）、
  engine/1flow/64B 283.9 ns（`278.0`，+2.1%）、engine/100flows/1500B
  308.2 ns（`298.3`，+3.3%）、engine/256conns/1500B 319.5 ns（`305.5`，
  +4.6%）、parse-classify/1500B 186.6 ns（`183.0`，+2.0%）；全部仍
  0 allocs/op，最大变化 +7.8% 且均低于 10% 与各自预算（250/350/2500/3000/
  3500/1500 ns/op）。新增 trace 预算用例 32768=1254.3 ns、65536=1238.6 ns，
  预算 6000 ns/op，均 PASS 且 0 allocs/op。
- 墙钟数字来自共享开发机，单次运行会有波动；回归判据以
  `TestPerfRegressionBudget` 的预算（含 `TUNCAKE_BENCH_BUDGET_SCALE` 放宽
  入口）与 0 allocs/op 为准，不把本表单次差值解释为跨机型容量承诺。

### 4.2 容量守卫（`TestTraceCapacityGuard`）

对 `capacity=32768` 与 `65536` 分别初始化仅内存 `tk.Init` + `KitObserver`：

- 初始 `Stats()`：`Capacity` 为配置值，`Persist=false`、`Segments=0`、
  `Written=0`；不创建磁盘文件/分段。
- 回绕前 `testing.AllocsPerRun(1000, ...)` 为 0 allocs/op。
- 连续写入 `capacity+64` 条连接事件后精确对账：`Emitted` 增加
  `capacity+64`、`RingLen == capacity`、`Dropped == 64`（覆盖最旧槽位），
  `Persist/Segments/Written` 仍为 0。
- 回绕后再次 `AllocsPerRun(1000, ...)` 仍为 0 allocs/op；`Close()` 后
  `Closed=true` 且仍为仅内存（`Persist=false`、`Segments=0`）。

`TestPerfRegressionBudget` 新增的 `engine/100flows/1500B+trace/32768` 与
`engine/100flows/1500B+trace/65536` 两项同样断言 `AllocsPerRun(100) == 0`。

## 5. 验证命令与证据

```sh
gofmt -l .
go build ./...
go vet ./...
go test ./bench -run TestPerfRegressionBudget -count=1 -v
go test ./bench -run '^$' -bench 'BenchmarkTraceHotPath' -benchmem -benchtime=2s -count=5 -cpu=1
go test -count=1 ./...
go test ./tests/contract -count=1
```

- `gofmt -l .`：空输出；`go build ./...`、`go vet ./...`：通过。
- `TestPerfRegressionBudget`：8 项全部 PASS（§26 既有 6 项 + trace
  32768/65536 两项），均 0 allocs/op，预算未调整。
- `TestTraceCapacityGuard`：32768/65536 均 PASS。
- `BenchmarkTraceHotPath`：off / 32768 / 65536 / 32768+flush 四组均
  0 allocs/op（见 §4.1）。
- `go test -count=1 ./...`（含契约测试与 `TestP78V0506PerformanceCapacityContract`）：
  全绿；版本仍为 `0.4.0`、Android `versionCode=7`，W7/A9/A10 仍为
  `BLOCKED`/`NOT RUN`/`BLOCKED`。

## 6. 边界与后续

- 本轮只交付 V05-06；V05-07（文档/迁移/发布与 vendored tracekit 重新固定）
  与 V05-08（Windows 真实 Wintun、Android arm64 真机 Doze/性能 Evidence）
  尚未开始。V05-07 需要把容量/内存上限口径汇总进 0.5.0 迁移与发布说明，
  本轮不修改 vendored tracekit 版本。
- 数据面分类、队列、整形、ACK 过滤、RTT 与事件词汇未改；`unsafe.String`
  仅用于同步消费的地址格式化，不把字符串逃逸出 `OnEvent`，且已由
  `AllocsPerRun` 与预算测试固定。
- W7/A9/A10 目标机阻塞未解除；本轮不重跑真实 TUN/soak，数据面性能仍以
  `docs/benchmarks.md` §26 的真实 TUN 结果和本轮的 Go 热路径守卫为准。
