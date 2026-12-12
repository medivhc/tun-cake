# 并行基准矩阵：多客户端、长跑与内存画像

> 更新：2026-12-12 · 分支 `tc-parallel-bench`（基于 `w15-bench-tuning` `d5c74ef`）。
> 本文补充 [`benchmarks.md`](benchmarks.md) §1–§13 的单流矩阵：新增**多客户端并发**、
> **≥5 分钟长跑**与**内存/分配画像**，并给出与 `p9-refactor`、公共基线
> `9fe52e9` 的同负载 A/B。
>
> 目标不是复测真实网卡容量，而是把“并发公平性、长跑泄漏、每包分配”纳入
> 可复现门禁。真实 TUN 的吞吐 / 单向 p99 仍以
> [`scripts/bench-tun.sh`](../scripts/bench-tun.sh) 与 `benchmarks.md` §12 为准。

## 1. 对比对象与口径

| 代号 | 提交 | 说明 |
|---|---|---|
| `base` | `9fe52e9` | `p9-refactor` 与 `w15-bench-tuning` 的公共父提交 |
| `p9` | `ef8a4d3` | P9 engine/CLI 拆分与错误路径测试 |
| `tc` | `d5c74ef` + 本分支 bench 扩展 | W-15 数据面调优后的当前分支 |

A/B 使用同一台主机、同一 Go 版本、同一参数。为保证旧树也能运行新矩阵，
测量时把本分支的 `bench/multiclient.go`、`bench/soak.go` 与一个临时
`abbench` 驱动覆盖到 `base` / `p9` 工作区；这些覆盖**不提交**，只用于测量。

指标仍遵循 `benchmarks.md` §1：

- `virtual_pps` / `virtual span` 只由 seed、包长、到达间隔与整形速率决定，
  三棵树应完全一致；不一致说明负载不等价。
- `delivered_pps` / `throughput_MBps` 是墙钟数字，受宿主负载、GC、频率影响，
  用于同机相对比较，不作为生产容量。
- `sojourn` / `jitter` 是虚拟时钟下的引擎排队时延。

环境：

| 项 | 值 |
|---|---|
| CPU | 12th Gen Intel(R) Core(TM) i7-12700（12C/20T） |
| OS/Arch | Linux / amd64 |
| Go | go1.23.1 |
| 运行身份 | root（仅内存数据面，不打开 TUN） |
| 重复 | Go benchmark 交错 5 轮；CLI 场景 5 次取中位数；长跑 1 次 300 s |

## 2. 新增矩阵

### 2.1 多客户端并发（`-mode multiclient`）

每个客户端拥有不同数量的连接，但发包数按客户端**轮转均分**，因此
“连接多的客户端”不能靠 fan-out 抢占份额。结果同时给出每客户端
交付包/字节与 `fairness_min_max = min(delivered_bytes) / max(delivered_bytes)`。

```sh
go run ./bench/cmd/tun-cake-bench \
  -mode multiclient -n 90000 -clients 1,4,2 -sizes 512 \
  -interval 10us -rate 50000000 -target 90ms -limit 200000
```

连接数用 `-clients` 逗号分隔；客户端源地址自动分配为 `10.<i>.0.1`，
目的地址统一为 `172.16.0.1`，端口按连接展开。

### 2.2 长跑（`-mode soak`）

`-duration` 按**墙钟**计时；到达间隔仍由虚拟时钟决定，因此整形与调度语义
不变。包按块生成并复用 payload，避免把整段流量预分配进内存。

```sh
go run ./bench/cmd/tun-cake-bench \
  -mode soak -duration 5m -flows 256 -sizes 64,512,1500 \
  -interval 100us -rate 0
```

可选：

- `-soak-batch`：每块包数，默认 4096。
- `-max-packets`：安全上限，0 表示只按时间停止。
- `-soak-sample`：每 N 个交付包保留 1 个 sojourn 样本，默认 4096，避免长跑
  的延迟切片无限增长。

输出在普通 `Result` 之外增加：

- `duration_ns`、`processed_packets`
- `memory.heap_alloc_start/end_bytes`、`heap_inuse_end_bytes`
- `memory.total_alloc_delta_bytes`、`mallocs_delta`、`frees_delta`
- `memory.num_gc`、`gc_pause_total_ns`
- `memory.rss_start/end_bytes`、`rss_high_water_bytes`（读 `/proc/self/status`）

### 2.3 内存 / 分配画像

两条路径：

1. Go benchmark 的 `-benchmem` 给出 `B/op` 与 `allocs/op`；`tc` 的数据面
   目标仍是 **0 allocs/op**。
2. CLI 的 `-cpuprofile` / `-memprofile` 直接写 pprof：

```sh
go run ./bench/cmd/tun-cake-bench \
  -mode soak -duration 2m -flows 256 \
  -cpuprofile /tmp/tun-cake-cpu.pprof \
  -memprofile /tmp/tun-cake-heap.pprof
go tool pprof -top /tmp/tun-cake-heap.pprof
```

长跑矩阵另用 `scripts/bench-matrix.sh` 一键生成 JSON：

```sh
BENCH_SOAK=300 BENCH_OUT=/tmp/tun-cake-bench scripts/bench-matrix.sh
```

## 3. A/B 结果

### 3.1 单包路径（Go benchmark，交错 5 轮中位数）

命令：

```sh
go test ./bench -run '^$' -bench . -benchmem -benchtime=1s -count=1 -cpu=1
```

| 基准 | base ns/op | p9 ns/op | tc ns/op | p9 vs base | tc vs base | allocs base/p9/tc |
|---|---:|---:|---:|---:|---:|---:|
| engine 1 流 / 64 B | 393.7 | 385.8 | **271.5** | -2.0% | **-31.0%** | 6 / 6 / **0** |
| engine 1 流 / 1500 B | 464.7 | 461.8 | **289.0** | -0.6% | **-37.8%** | 6 / 6 / **0** |
| engine 100 流 / 64 B | 405.1 | 413.8 | **280.5** | +2.1% | **-30.8%** | 5 / 5 / **0** |
| engine 100 流 / 1500 B | 473.8 | 485.6 | **301.3** | +2.5% | **-36.4%** | 6 / 6 / **0** |
| 解析 + 分类（1500 B） | 188.3 | 187.4 | **192.6** | -0.5% | +2.3% | 4 / 4 / **0** |

结论：

- P9 重构在单流上持平或略快，100 流上约 +2% 的差异落在本轮
  宿主噪声范围内；`B/op` 与 `allocs/op` 未变化。
- 本分支保留 W-15 的 0-alloc 数据面，engine 单包成本比 base/P9 低约 31–38%。
- 解析 + 分类的 `ns/op` 在 tc 上高约 2%，但 `allocs/op` 从 4 降到 0；
  这是 W-15 已知的取舍，端到端 engine 仍显著更快。

### 3.2 端到端合成流量（CLI，5 次中位数）

| 场景 | 参数 | base | p9 | tc |
|---|---|---|---:|---:|---:|
| 不限速 100 流混合包长 | `n=300000 flows=100 sizes=64,512,1500 interval=10us rate=0` | 2.00 Mpps / 1386 MB/s | 1.94 Mpps / 1345 MB/s | **2.86 Mpps / 1979 MB/s** |
| 100 Mbit/s 整形 | 同上，`rate=100000000 target=5ms` | 0.480 Mpps / 332 MB/s | 0.507 Mpps / 351 MB/s | **0.528 Mpps / 365 MB/s** |
| 多客户端 50 Mbit/s | `n=90000 clients=1,4,2 sizes=512 interval=10us rate=50M target=90ms` | 0.446 Mpps / 229 MB/s | 0.462 Mpps / 237 MB/s | **0.481 Mpps / 246 MB/s** |

三棵树的确定性指标完全一致：

| 场景 | 交付包 | virtual span | virtual_pps |
|---|---:|---:|---:|
| 不限速 | 300000 | 3.000 s | 100000 |
| 100 Mbit/s | 300000 | 16.608 s | 18064 |
| 多客户端 | 90000 | 7.373 s | 12207 |

因此墙钟差异来自实现成本，而不是 workload 漂移。

### 3.3 多客户端公平性

无丢包场景（`rate=50M target=90ms limit=200000`）：

| 客户端 | 连接数 | 提供包 | 交付包 | 交付字节 | fairness |
|---|---:|---:|---:|---:|---:|
| client-1 | 1 | 30000 | 30000 | 15,360,000 | |
| client-2 | 4 | 30000 | 30000 | 15,360,000 | |
| client-3 | 2 | 30000 | 30000 | 15,360,000 | **1.0000** |

有丢包场景（关闭 ECN，`rate=10M target=5ms limit=10240`）：

| 客户端 | 连接数 | 交付包 | 说明 |
|---|---:|---:|---|
| client-1 | 1 | 18,838 | 单连接客户端没有被四连接客户端压垮 |
| client-2 | 4 | 16,112 | |
| client-3 | 2 | 16,055 | |
| 合计 | 7 | 51,005 / 90,000 | `drops=38995`，`fairness_min_max=0.8523` |

这组结果用于回归“连接数 fan-out 不应决定客户端份额”。它不宣称
0.8523 是理想公平值；不同 `flow`/`tin` 模式会改变分母。

### 3.4 5 分钟长跑（300 s，256 流）

命令（三棵树同参数）：

```sh
go run ./bench/cmd/tun-cake-bench -mode soak -duration 5m \
  -flows 256 -sizes 64,512,1500 -interval 100us -rate 0
```

| 指标 | base | p9 | tc |
|---|---:|---:|---:|
| 实际时长 | 300.0 s | 300.0 s | 300.0 s |
| 处理/交付包 | 286,064,640 | 314,265,600 | **1,080,877,056** |
| 交付吞吐 | 0.954 Mpps / 660 MB/s | 1.048 Mpps / 725 MB/s | **3.603 Mpps / 2493 MB/s** |
| `heap_alloc` start → end | 1,081,520 → 461,696 B | 1,081,504 → 456,416 B | 1,092,432 → 466,016 B |
| `total_alloc` 增量 | 113.9 GB | 126.6 GB | **26.0 MB** |
| `mallocs` / `frees` | 1.921 B / 1.921 B | 2.128 B / 2.128 B | **674 / 1,237** |
| GC 次数 / 停顿 | 48,127 / 2.441 s | 52,642 / 2.487 s | **6 / 0.164 ms** |
| RSS start → end | 5.36 → 13.08 MB | 5.35 → 11.65 MB | 5.25 → 23.86 MB |
| RSS high-water | 27.12 MB | 26.26 MB | 23.86 MB |

结论：

- P9 相对 base 的长跑吞吐为 **+9.9%**，分配画像基本持平（每包约 400 B），
  没有引入保留内存增长。
- tc 在相同 300 s 内处理 **3.44×** 于 P9 的包量；每包分配从约 400 B 降到
  **0.024 B/包**（主要是启动期与采样器），GC 从 5 万次降到 6 次。
- 三棵树的 `heap_alloc` 结束时都低于开始值，RSS 增长来自 Go runtime
  arena/采样器，不是队列或流表泄漏；tc 的 RSS 高水位反而最低。
- 长跑是墙钟限时，因此不同实现的“处理包数”不同，这是预期结果；
  `virtual_pps` 仍由 `interval` 固定为 10k。

## 4. 回归判断与最小修复

本轮**没有为本分支引入的生产代码回归**：bench 扩展只新增 `bench/` 模式与
CLI 开关，不改变 engine、flowset、AQM 或 shaper。W-15 的 0-alloc 路径保持
不变，长跑无保留内存增长。

观察到的唯一波动是 P9 在 100 流 / 64 B 上相对 base 约 +2% 的 `ns/op`。
交错复测中该差异在 405–414 ns 之间波动，且 `B/op`、`allocs/op` 完全一致；
它没有跨过本机 ±3–5% 的噪声带，因此不满足“需要修复”的门槛。若后续在更
稳定的机器上确认，优先检查 P9 在 `internal/flowset` 热路径新增的
`eachHost` 闭包与 `HostLoadFor` 间接调用是否被内联；预期最小修复是把
src/dst host 计数恢复为直接分支，而不是改数据结构。

## 5. 复现与 CI 边界

- 快速矩阵（CI 可跑）：`go test ./bench ./tests/contract`。
  `multiclient` 用 300–20k 包，`soak` 单测只用 40–80 ms；不会在 CI 里跑 5 分钟。
- 完整矩阵（本机/夜间）：

  ```sh
  BENCH_N=300000 BENCH_SOAK=300 scripts/bench-matrix.sh
  ```

- A/B：

  ```sh
  git worktree add --detach /tmp/tc-ab-base 9fe52e9
  git worktree add --detach /tmp/tc-ab-p9 ef8a4d3
  # 将本分支 bench/multiclient.go、bench/soak.go 与临时 abbench 驱动
  # 覆盖到两个工作区后，用相同命令跑第 3 节的三组参数。
  ```

- 已知限制：
  - 合成包不经过真实 TUN、网卡、softirq 与内核 qdisc，不能替代
    `scripts/bench-tun.sh`。
  - `delivered_pps` 对宿主负载敏感；表中使用同机交错中位数，不跨机器比较。
  - 多客户端公平性是单进程确定性场景，不覆盖多队列 RSS 或 XPS。
  - `p9` 不含 W-15 调优，因此 `tc vs p9` 同时包含 P9 重构与 W-15 数据面
    改动；纯重构对比看 `p9 vs base`。
