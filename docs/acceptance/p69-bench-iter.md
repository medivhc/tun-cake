# P69 基准迭代与 v0.5 已知问题索引

> 分支：`p69-bench-iter` · 基线：`origin/main` `371def4`（P67/P68/tc-next 已合入）·
> 版本：`0.4.0`（未变更）
> 固定用例：`TestP69BenchIterContract`
> 关联：[性能基准 §26](../benchmarks.md#26-p69-基准迭代main-371def4p67p68tc-next-后)、
> [已知问题](../known-issues.md)、[v0.5 规划](../ROADMAP.md#31-v05-规划草案trace-sdk-缓存与批量导出p59-起草--p62-拆解)

P69 做两件事：在最新 `main` 上重跑吞吐 / 时延 / AQM 基准（每个场景 5 次取
均值）并与 `docs/benchmarks.md` 上一轮对比；把 v0.5 的已知问题索引整理成
“KI ↔ 工作包”可复核的对应表。只跑基准、写文档和契约测试，不改引擎、队列、
整形、CLI 默认值、指标名或版本号。

## 1. 基线

| 项 | 值 |
|---|---|
| `origin/main` | `371def4`（`merge: origin/tc-next-platform into main`） |
| 分支 | `p69-bench-iter` |
| 版本 | `0.4.0`（`cmd/tun-cake/main.go`、`mobile/tuncake`、Android `versionName`；`versionCode=7`） |
| 对照 | 真实 TUN §24.3/§24.4（`632df96`，P57）；e2e §25（`d3abb86`） |
| 数据面差异 | `git diff 632df96..371def4 -- internal/engine internal/queue internal/shaper scripts/tunbench scripts/bench-tun.sh` 为空；`internal/tunio` 只有 Android fd 与 Windows Wintun 身份改动 |

## 2. 口径

- 真实 TUN：`BENCH_REPEATS=5 BENCH_DURATION=6 BENCH_LAT_DURATION=10`，
  `taskset -c 0,2,4,6,8,10,12,14 chrt -f 10`，UDP 1200 B，5 次**均值**。
- 发布验收：`E2E_SCENARIOS="shape rtt ecn"` 连跑 5 次，取均值。
- 热路径：`go test ./bench -run TestPerfRegressionBudget -count=1 -v`（best of 3）。
- 测量窗口 load 1.61–1.97；上一轮 §25 为 4.1–10.8。

## 3. 结果

| 场景 | P69（5 次均值） | 上一轮 | Δ | 判定 |
|---|---:|---:|---:|---|
| 真实 TUN 10 Mbit 交付 | 9.700 Mbit | 9.69 Mbit（§24.3） | +0.10% | PASS |
| 真实 TUN 100 Mbit 交付 | 96.948 Mbit | 96.81 Mbit（§24.3） | +0.14% | PASS |
| 真实 TUN 500 Mbit 交付 | 484.288 Mbit | 484.59 Mbit（§24.3） | -0.06% | PASS |
| 真实 TUN 1000 Mbit 交付 | 965.274 Mbit | 967.77 Mbit（§24.3） | -0.26% | PASS |
| 真实 TUN 不限速 | 1962.798 Mbit | 1976.51 Mbit（§24.3） | -0.69% | PASS |
| 10 Mbit 过载 p50 / p99 | 1492.1 / 1607.9 ms | 1504.7 / 1620.7 ms（§24.4） | -0.8% / -0.8% | PASS |
| 100 Mbit 过载 p50 / p99 | 6.36 / 276.7 ms | 6.26 / 279.9 ms（§24.4） | +1.6% / -1.1% | PASS |
| e2e `shape` | 1,003,394 B/s（+0.34%） | 1,004,065 B/s（§25） | -0.07% | PASS |
| e2e `rtt` tin1 | 36 ms；131→72 ms | 36 ms；131→72 ms（§25） | 0 | PASS |
| e2e `ecn` | 124 marks / 0 drops | 124 marks / 0 drops（§25） | 0 | PASS |
| 热路径 6 个用例 | 12.9–305.5 ns/op | 13.2–325.1 ns/op（§25.4） | -2%～-8% | PASS |

- `TestPerfRegressionBudget` 全通过、预算未调整，仍 0 allocs/op。
- 超过 10% 的读数只有轻载 p99（10 Mbit：0.05–14.11 ms，均值 6.20 ms，
  §24.4 为 1.10 ms）；同场景 p50（0.016 ms）、交付（9.70 Mbit）、丢弃
  （0.010%）都不变，按 §24.4 既有口径记为 SCHED_FIFO 调度尾延迟，不是数据面
  回退。该口径已写进 `docs/known-issues.md` §4。
- 原始 5 次日志：`/tmp/opencode/p69-runs/run-1.log` … `run-5.log` 与
  `bench-tun.log`、`results.jsonl`（未入库）。

## 4. v0.5 已知问题索引整理

`docs/known-issues.md` 本轮做了三件事，KI 编号和状态都不变：

1. 基线刷新为 `371def4`，接上 P69 记录；KI-01…KI-04 仍为
   `BLOCKED`/`NOT RUN`，没有目标机证据就不升级。
2. §4 增加数据面/性能门禁命令与三条基准注意事项（KI-08 的测量面、轻载
   p99 尾延迟、不限速吞吐双峰），避免下一轮把宿主噪声当回归。
3. 新增 §5，把 KI-01…KI-14 映射到 v0.5 的 V05-01…V05-08：trace 缓存
   （KI-09）、导出与队列预算（KI-06/KI-08）、性能守卫（KI-08）、迁移与版本
   序列（KI-05/KI-14）、平台闭环（KI-01…KI-04、KI-10…KI-13）。
   V05-08 仍只认目标机原始日志，构建机 PASS 不解除。

刻意不改：KI 编号/状态、`docs/ROADMAP.md` §3.1 的 v0.5 范围、平台矩阵和
`docs/platform-smoke-matrix.md`。

## 5. 验证

```sh
gofmt -l .
bash -n scripts/*.sh
go build ./...
go vet ./...
go test -count=1 ./...
go test ./tests/contract -count=1 -v
go test ./bench -run TestPerfRegressionBudget -count=1
make verify-version
```

结果：`gofmt` 干净，`bash -n` 通过，`go build`/`go vet` 通过；全部 24 个测试
包 `ok`、0 FAIL；契约套件 153/153 PASS（含新增的
`TestP69BenchIterContract`）；`TestPerfRegressionBudget` 全通过；
`make verify-version` 为 `PASS (0 failed of 15 checks)`。文档相对链接与锚点
由 `TestDocsRelativeLinksAndAnchors` 覆盖。

## 6. 结论

最新 `main` 的真实 TUN 吞吐相对 §24 差 **-0.69%～+0.14%**，过载 p50/p99 差
<2%，AQM 的 124 CE 标记与 §25 一致，热路径比 §25.4 快 2%–8%：**没有
>10% 的数据面回退**。v0.5 的已知问题索引已按 KI ↔ V05 工作包整理完成，
W7/A9/A10 仍为 `BLOCKED`/`NOT RUN`/`BLOCKED`，版本仍为 `0.4.0`，只推
`p69-bench-iter`。
