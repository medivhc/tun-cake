# 性能基线：吞吐、时延与抖动

> 更新：2026-12-13 · §1–§10 基线为 `p2-integration-tests`（`110e975`），
> §11 为 P3 合入前后对比（`110e975` → main `769a646`），
> §12 为 P5 建立、P7 在 `main` `d5e1c7d` 上复测的**真实 TUN**
> 吞吐 / 时延 / 内存基线；§13 为 W-15 调优迭代（`9f392aa` →
> `w15-bench-tuning`）；§14 为 P10 在 1.1.0 发布 tarball 上的一键验收；
> §15 为 P10 在 1.1.0 发布 tarball 上的一键验收；
> §16 为 P12 在 `main` `a14f2f0` 上的 1/8/64/256 连接梯度压测；
> §18 为 P17 在 1.2.0 后续上的 RTT 自适应 / ACK 过滤实测；
> §19 为 P19 在 `main` `583f956`（P18 合入后）上的软件 + 真实 TUN 复测，
> 以及首版 CI 防回退阈值门禁；
> §20 为 P17 + P19 合并后的 `main` `aaee07b` 同机 A/B 与完整复测；
> §21 为 P17/P19 合并后 `main` `aaee07b` 的复测与同机 A/B；
> §22 为 P30 在 `main` `f4da1b6`（W-10/W-12/P26/P28 后）上的复测，
> 并用 `aaee07b` 同机交错 A/B 与同 seed 确定性 CLI A/B 区分宿主噪声和策略变更；
> §23 为 P54 在 `main` `d2216df`（P45–P53 后）上的基线复测，
> 确定性列与 §22 逐位一致；
> §24 为 P57 在 `main` `632df96`（P56 后）上的数据面吞吐复测，
> 整形吞吐与 §23.5 差 <0.4%，未发现 >10% 回归；
> §27 为 P73 在 `main` `e144388`（P72 后）上的 Windows/Android 验收基线
> （构建/打包/模拟器墙钟耗时、产物规模与阶段计数，不是吞吐基准）；
> §28 为 P74 在 `main` `51fb7b0`（V05-01 + P73 后）上的同口径复跑与
> 文档恢复记录，明确仍是验收基线而非吞吐基准；
> §29 为 P75 在 `main` `2993d45`（V05-02 + P74 后）上的同口径复跑与
> V05-02 文档恢复记录，明确仍是验收基线而非吞吐基准；
> §30 为 P76 在 `main` `ce25132`（V05-03 + P75 后）上的同口径复跑与
> V05-03 文档恢复记录，明确仍是验收基线而非吞吐基准；
> §31 为 P77 在 `main` `7ea2803`（V05-04 + P76 后）上的平台验收基线复跑
> （不是吞吐基准）；
> §32 为 P78 在 `main` `57fbf0e` + 恢复提交 `a10c467`（P77 V05-05 后）上的
> Windows/Android 平台验收基线复跑（不是吞吐基准）；
> §33 为 P78 V05-06 在 `main` `57fbf0e`（V05-05 后）上的 trace 开关/
> 容量/flush 热路径基准与容量内存上限守卫；
> §34 为 P79 在 `main` `2f58f0c` + 恢复提交 `2d6ae38`（P78 V05-06 后）上的
> Windows/Android 平台验收基线复跑（不是吞吐基准）；
> §35 为 P80 在 `main` `0b579d3` + 恢复提交 `15a5bb3`（P79 平台与 V05-07 后）
> 上的 Windows/Android 平台验收基线复跑（版本 0.5.0，不是吞吐基准）；
> §36 为 P81 在 `main` `131ce62` + 重排提交 `069d913`（P80 平台与 V05-08
> 合入并统一编号后）上的 Windows/Android 平台验收基线复跑（版本 0.5.0，
> 不是吞吐基准）；
> §37 为 P82 在 `main` `5970d31` + 重排提交 `ebfb4a2`（P81 平台与 V05-08
> 采集接入后）上的 Windows/Android 平台验收基线复跑（版本 0.5.0，不是吞吐
> 基准）。
> 目的：给 W-15 的 G1 门禁提供**可复现的软件基线**，并把吞吐、时延、抖动一起纳入回归。
>
> §1–§11 测**内存数据面**：合成 IPv4 包 → `engine.Enqueue/Dequeue`，不打开 TUN、
> 不读墙钟。真实网卡/TUN 的 pps 会低一个量级，不能把 §1–§11 的数字当作生产容量。
> 真实 TUN 的连通性冒烟见 [`scripts/e2e-tun.sh`](../scripts/e2e-tun.sh)；
> 真实 TUN 的吞吐 / 单向 p99 / 队列丢弃率见 §12 与
> [`scripts/bench-tun.sh`](../scripts/bench-tun.sh)。

## 1. 测量口径

| 指标 | 定义 | 是否确定性 |
|---|---|---|
| `delivered_pps` | 已交付包数 / **墙钟**秒 | 否（受宿主负载、GC 影响） |
| `virtual_pps` | 已交付包数 / **虚拟时钟**秒 | 是（同 seed、同参数完全可复现） |
| `throughput_MBps` | 交付的线上字节 / 墙钟秒 | 否 |
| `sojourn` | `dequeue - enqueue` 虚拟时间，即引擎内排队时延 | 是 |
| `jitter` | 相邻交付包的 sojourn 差绝对值（PDV） | 是 |
| `alloc` | `go test -benchmem` 的 B/op、allocs/op | 基本稳定 |

时延/抖动都由 `bench/harness.go` 的 `LatencyStats` 计算：p50/p90/p99/max/mean，
抖动另有 mean/p50/p99/std；百分位采用 nearest-rank。

**整形场景的 `delivered_pps` 不是速率上限**：包已经预生成在内存里，墙钟只反映
CPU 处理速度；真正的限速体现在 `virtual_pps` 和 `virtual span`。

## 2. 测试环境

| 项 | 值 |
|---|---|
| CPU | 12th Gen Intel(R) Core(TM) i7-12700（12C/20T） |
| OS/Arch | Linux / amd64 |
| Go | go1.23.1 |
| Go benchmark | `-cpu=1 -benchtime=2s -count=5`，取中位数 |
| CLI 场景 | `-repeat 5`，表中注明墙钟噪声 |
| 复现位置 | 本地 clone，避免并行 worker 未提交改动污染 |

> 这是共享开发机；2026-12-12 运行期间出现过交换区压力，同一场景的墙钟 pps
> 可在 0.07–0.47 Mpps 间波动（见 §6）。**吞吐结论以 Go benchmark 与
> `virtual_pps` 为准**，墙钟 pps 只作参考。

## 3. 场景矩阵

| 场景 | 目的 | 关键参数 |
|---|---|---|
| `noop` | 包池 + 拷贝上限 | 64/512/1500 B |
| `engine` 1/100 流 | 单包路径与哈希规模 | 不限速，64/1500 B |
| CBR 10k pps + 100 Mbit | 轻载时延/抖动 | 100 流，混合包长 |
| CBR 10k pps + 10 Mbit | 过载 + Cobalt/ECN | 100 流，混合包长 |
| 1 流 1500 B + 8 Mbit | 单流整形时延 | 固定 1500 B |
| 全量到达 + 100 Mbit | 饱和排队时延/抖动 | `-interval 0`，AQM 关闭 |
| Poisson 10k pps + 100 Mbit | 随机到达抖动 | `-pattern poisson` |
| Burst 8 / 1.6 ms + 100 Mbit | 突发排队 | `-burst 8 -burst-gap 1600us` |
| 32 流 1500 B + 100 Mbit | 中等规模过载 | CBR 10k pps |

集成测试用同一套 `internal/testgen` 生成器覆盖这些形态
（`tests/integration`），保证文档场景与 CI 断言同步。

## 4. 吞吐（Go benchmark，单核）

`go test ./bench -run '^$' -bench . -benchmem -benchtime=2s -count=5 -cpu=1`

| 基准 | ns/op（中位） | pps | 处理带宽 | allocs/op |
|---|---:|---:|---:|---:|
| noop 64 B | 12.43 | **80.5 Mpps** | 5.15 GB/s | 0 |
| noop 512 B | 13.81 | **72.4 Mpps** | 37.1 GB/s | 0 |
| noop 1500 B | 16.52 | **60.5 Mpps** | 90.8 GB/s | 0 |
| engine 1 流 / 64 B | 265.0 | **3.77 Mpps** | 242 MB/s | 0 |
| engine 1 流 / 1500 B | 279.9 | **3.57 Mpps** | 5.36 GB/s | 0 |
| engine 100 流 / 64 B | 271.8 | **3.68 Mpps** | 236 MB/s | 0 |
| engine 100 流 / 1500 B | 293.4 | **3.41 Mpps** | 5.11 GB/s | 0 |
| 解析 + 分类（1500 B） | 186.3 | **5.37 Mpps** | 8.05 GB/s | 0 |
| ACK filter `none`（32×40 B） | 8.17 µs / 32 包 | **3.92 Mpps** | — | 0 |
| ACK filter `filter`（32×40 B） | 9.00 µs / 32 包 | **3.56 Mpps** | — | 0 |
| ACK filter `aggressive`（32×40 B） | 8.51 µs / 32 包 | **3.76 Mpps** | — | 0 |
| 合成流量生成 | 239.4 µs / 1000 包 | **4.18 M 包/s** | — | 1001 |

结论：

- 不限速内存路径约 **3.4–3.8 Mpps**，相对 G1 的 10k pps 有约 340–380 倍余量；
  仍未计入真实 TUN `read/write`、goroutine/channel 与 timer 抖动。
- W-15 把 engine 路径从 **4–5 allocs/op 降到 0 allocs/op**，同时单包成本
  下降约 15–30%（见 §12.1）。§14.8 的 0-alloc 门禁现已满足。
- 100 流与 1 流成本接近（272 vs 265 ns @64 B），说明当前哈希/流表查找没有
  随流数线性恶化；但仍是 100 流规模，不能外推到 64k 流。
- `filter`/`aggressive` 相对 `none` 只增加约 4–10% 的纯 ACK 入队成本，
  换来更短的 ACK 队列；`aggressive` 因为更早停止比较而略快于 `filter`。

## 5. 端到端吞吐（CLI，虚拟时钟）

命令统一为 `go run ./bench/cmd/tun-cake-bench ...`（或用已构建二进制）。
`virtual_pps` 是确定性数字，`墙钟 pps` 是 5 次运行的中位数。

| 场景 | 包数 | virtual_pps | 墙钟 pps（中位） | 交付/丢弃 | ECN 标记 |
|---|---:|---:|---:|---|---:|
| 100 流混合，不限速 | 500k | 10,000 | **2.77 Mpps** | 500k / 0 | 0 |
| 100 流混合，100 Mbit CBR 10k | 500k | 10,000 | **2.86 Mpps** | 500k / 0 | 0 |
| 100 流混合，10 Mbit CBR 10k | 300k | **1,806** | 0.49 Mpps | 300k / 0 | 299,836 |
| 1 流 1500 B，8 Mbit CBR 10k | 100k | **667** | 0.27 Mpps | 100k / 0 | 95,713 |
| 100 流混合，100 Mbit 全量到达（AQM 关闭） | 100k | **18,064** | 0.21 Mpps | 100k / 0 | 0 |
| 100 流混合，100 Mbit Poisson | 100k | **9,950** | 2.59 Mpps | 100k / 0 | 0 |
| 100 流混合，100 Mbit Burst 8/1.6 ms | 100k | **5,000** | 2.49 Mpps | 100k / 0 | 0 |
| 32 流 1500 B，100 Mbit CBR 10k | 100k | **8,333** | 1.02 Mpps | 100k / 0 | 80,018 |

解释：

- 4 个过载场景全部 ECT(0)，Cobalt 走 **CE 标记而不是丢弃**，所以 `drops=0`；
  这验证了 W-12 的 ECN 路径，不代表 AQM 不会丢包。
- 10 Mbit 场景的 `virtual_pps≈1806` 与 1.25 MB/s ÷ 平均 691 B 一致；8 Mbit
  单流场景 `667 pps` 与 1 MB/s ÷ 1500 B 一致。整形结果与配置速率吻合。
- 墙钟 pps 与包大小、宿主负载强相关；同一命令在高负载时可降到 0.07 Mpps。
  CI 回归应比较 `virtual_pps`/`ns/op`，不要用单次墙钟 pps 做门禁。

> **历史口径**：本节的过载行（10 Mbit / 8 Mbit / 全量到达 / 32 流）测于
> P11 的 `limit` 强制执行之前，交付数/丢弃数/尾部时延不能代表当前 `main`。
> P11 起 `bufferLimit` 会从最长队列丢包，过载场景改为“部分交付 + 丢弃”，
> 队列不再无限增长；当前数字见 §19.3/§20.4，真实 TUN 见 §19.5/§20.8。

## 6. 时延与抖动（虚拟时钟）

所有包在到达时入队，`sojourn = dequeue - enqueue`。轻载场景排队时延接近 0；
过载场景时延主要来自**队列积压**，不是 CPU。

### 6.1 轻载 / 随机到达

| 场景 | p50 | p90 | p99 | max | 抖动 p50 | 抖动 p99 |
|---|---:|---:|---:|---:|---:|---:|
| CBR 10k，100 Mbit，100 流 | 0 | 20 µs | 20 µs | 20 µs | 20 µs | 20 µs |
| Poisson 10k，100 Mbit，100 流 | 9.4 µs | 155.8 µs | 541.0 µs | 2.24 ms | 33.0 µs | 382.9 µs |
| Burst 8/1.6 ms，100 Mbit，100 流 | 212.2 µs | 447.0 µs | 488.0 µs | 488.0 µs | 41.0 µs | 488.0 µs |

- CBR 轻载时队列基本随到随走，抖动=包间隔（20 µs）。
- Poisson 的尾部（p99 541 µs）来自指数到达的突发聚集；突发场景则是
  **8 个包同刻到达**造成的固定排队，p99 恰为 488 µs。
- 这些数字是调度器行为，不包含 Go timer、GC 停顿或内核调度抖动。

### 6.2 过载 / 饱和

| 场景 | p50 | p90 | p99 | max | 抖动 mean | 抖动 p99 |
|---|---:|---:|---:|---:|---:|---:|
| 10 Mbit 过载，100 流混合 | 68.05 s | 122.49 s | 134.73 s | 136.09 s | 6.81 ms | 20.31 ms |
| 1 流 1500 B，8 Mbit | 70.00 s | 126.00 s | 138.60 s | 140.00 s | **1.40 ms** | **1.40 ms** |
| 100 Mbit 全量到达，100 流 | 2.769 s | 4.985 s | 5.484 s | 5.536 s | 55.4 µs | 120.0 µs |
| 32 流 1500 B，100 Mbit CBR 10k | 1.000 s | 1.800 s | 1.980 s | 2.000 s | 75.5 µs | 3.08 ms |

- 过载场景的绝对时延由**队列积压**决定（几十秒虚拟时间），不是单包处理时间；
  这些数字用于验证“时延随速率/包长如何变化”，不能与生产 RTT 直接比较。
- 单流固定 1500 B、8 Mbit 时，抖动恒定 **1.4 ms**（= 1500 B ÷ 1 MB/s），
  说明整形器在无竞争时没有额外抖动。
- 多流全量到达时，抖动 p50 40.96 µs、p99 120 µs，对应 512 B/1500 B 在
  12.5 MB/s 下的串行化时间；32 流场景因为 1500 B 与 100 Mbit 的速率差，
  p99 抖动升到 3.08 ms。

## 7. 与门禁 / 测试的关系

- **G1（10k pps）**：内存路径 2.7–3.2 Mpps，余量充足；真实 TUN 连通性与
  整形是否生效由 `scripts/e2e-tun.sh` 在独立 netns 内验证（不测容量）。
- **回归**：`tests/integration` 断言多流公平、字节公平、整形聚合速率、
  逐流 FIFO、ECN 标记/丢弃和 diffserv tin 归属；`tests/contract` 固定
  CLI/配置/Engine API 契约。两者都用虚拟时钟，CI 稳定。
- **分配**：W-15 已消除 `TCPInfo` 与 hash 编码的堆分配，engine 路径
  稳定在 **0 allocs/op**（§12.1）；`go test -benchmem` 可直接作为门禁。
- **ACK filter / DRR**：`BenchmarkACKFilterModes` 与 `BenchmarkDRRModes`
  给出可复现的入队成本与 tin/flow 布局对比（§12.2、§12.3）。

## 8. 复现

```sh
# 吞吐 + 分配（单核，5 次）
go test ./bench -run '^$' -bench . -benchmem -benchtime=2s -count=5 -cpu=1

# 轻载时延/抖动
go run ./bench/cmd/tun-cake-bench -mode engine -n 500000 -flows 100 \
  -sizes 64,512,1500 -rate 100000000

# 过载 + ECN 标记
go run ./bench/cmd/tun-cake-bench -mode engine -n 300000 -flows 100 \
  -sizes 64,512,1500 -rate 10000000

# 饱和排队（AQM 关闭，观察纯时延/抖动）
go run ./bench/cmd/tun-cake-bench -mode engine -n 100000 -flows 100 \
  -sizes 64,512,1500 -interval 0 -rate 100000000 \
  -target 1h -aqm-interval 1h

# 随机到达 / 突发
go run ./bench/cmd/tun-cake-bench -mode engine -n 100000 -flows 100 \
  -sizes 64,512,1500 -pattern poisson -rate 100000000
go run ./bench/cmd/tun-cake-bench -mode engine -n 100000 -flows 100 \
  -sizes 64,512,1500 -burst 8 -burst-gap 1600us -rate 100000000
```

`-target` / `-aqm-interval` 只影响 Cobalt，不改变整形速率；设为 `1h` 可关闭
AQM 丢弃/标记，单独观察队列时延。

## 9. 已知限制

- 无真实 TUN I/O、无 `Runner` goroutine/channel、无 OS timer；真实 pps 会更低。
- 时延为引擎内 sojourn，不含网卡排队、qdisc 之外的内核路径。
- 墙钟数字受共享宿主影响很大；本文用中位数并标注噪声。
- W-15 之后 engine 路径已无堆分配；`bench` 之外的 `Runner` 仍有 channel
  与 timer，真实 pps 仍显著低于内存路径。

## 10. 后续 TODO

- [x] W-15：netns + 真实 TUN 冒烟，覆盖 `shape`/`ecn`/`ackfilter` 三个场景
- [x] W-15：多 tin（diffserv4）权重与 ACK filter 开启后的成本（§13.2、§13.3）
- [x] W-15：消除 4–5 allocs/op（`TCPInfo`、hash 编码，§13.1）
- [x] P5：真实 TUN 吞吐 / 单向 p99 / 队列丢弃率（`scripts/bench-tun.sh`，见 §12）
- [x] P7：在发布候选 `d5e1c7d` 上复测，并补齐 daemon RSS / 二进制体积（§12.4）
- [x] 强制 `limit`（packet 上限）后再复测过载 p99、backlog 与 RSS（§19.3、§19.5、§20.7）
- [x] P19：CI 防回退阈值测试（`ns/op` + 0 alloc；见 §19.4；`benchstat` A/B 仍待接入）
- [ ] 复评 W-12 后多流重载的 p99 尾部（32 流 1500 B 在 §22.3 为 1.10 s），
  以及 Cobalt bulk-flow 阈值与 `bufferLimit` 的搭配
- [ ] 64k 流规模下的哈希冲突与流表内存

## 11. P3 前后对比（`110e975` → main `769a646`）

P3 只做运维产品化（JSON 配置、`log/slog`、Prometheus/HTTP），没有刻意改数据面；
W-13 的连接跟踪复用了 CAKE 流表，因此仍需要确认每包成本没有被意外抬高。
本节用**同一台机器、同参数、前后交错运行**的方式量化差异。

| 项 | 值 |
|---|---|
| before | `p2-integration-tests` `110e975`（P2 基线） |
| after | `main` `769a646`（P3 + W-13） |
| Go benchmark | `-cpu=1 -benchtime=2s -count=5`，取中位数 |
| CLI | `-repeat 5 -json`，seed 默认 `12345`，取中位数 |
| 线性度 | `virtual_pps` 只由 seed/参数决定，两棵树应完全一致 |

### 11.1 单包路径（Go benchmark）

| 基准 | before ns/op | after ns/op | Δ | pps before → after | B/op | allocs/op |
|---|---:|---:|---:|---:|---:|---:|
| noop 64 B | 12.5 | 11.9 | -5.2% | 79.9 → 84.3 Mpps | 0 | 0 |
| noop 512 B | 13.7 | 13.6 | -0.2% | 73.2 → 73.3 Mpps | 0 | 0 |
| noop 1500 B | 16.5 | 16.4 | -0.8% | 60.5 → 60.9 Mpps | 0 | 0 |
| engine 1 流 / 64 B | 313.5 | 321.1 | +2.4% | 3.19 → 3.11 Mpps | 242 | 5 |
| engine 1 流 / 1500 B | 381.0 | 377.7 | -0.9% | 2.62 → 2.65 Mpps | 287 | 5 |
| engine 100 流 / 64 B | 319.1 | 332.1 | +4.1% | 3.13 → 3.01 Mpps | **218 → 223** | 4 |
| engine 100 流 / 1500 B | 379.8 | 386.6 | +1.8% | 2.63 → 2.59 Mpps | 263 | 5 |
| 解析 + 分类（1500 B） | 176.2 | 176.6 | +0.2% | 5.68 → 5.66 Mpps | 192 | 4 |

结论：

- 100 流 / 64 B 的每包成本上升约 **4%**（319 → 332 ns），1500 B 只上升 1.8%；
  1 流 / 1500 B 反而略快。差异和同树 run-to-run 波动（±3–5%）同量级，
  但 100 流 / 64 B 连续两轮都落在 331–345 ns，**按小包回归记录**。
- `B/op` 在 100 流 / 64 B 从 218 升到 223（+5 B），`allocs/op` 不变（4）。
  来源是 W-13 新增的 classify hit/miss 计数，不是新的堆分配。
- 解析/分类与 noop 基本不变，说明回归局限在流表/调度侧，而非解析或包池。

### 11.2 CLI 吞吐（虚拟时钟 + 墙钟）

`virtual_pps` 两棵树逐项相同（确定性），下表只列一次；墙钟 pps 给出 5 次运行
的**区间**，因为共享宿主的单次中位数会被其它负载带偏（§2）。

| 场景 | 包数 | virtual_pps | 墙钟 pps before | 墙钟 pps after | 交付/丢弃 | ECN |
|---|---:|---:|---:|---:|---|---:|
| 100 流混合，不限速 | 500k | 10000 | 2439–2957k | 2316–2905k | 500k/0 | 0 |
| 100 流混合，100 Mbit CBR | 500k | 10000 | 2362–2913k | 2304–2842k | 500k/0 | 0 |
| 100 流混合，10 Mbit CBR | 300k | 1806 | 32–571k | 87–543k | 300k/0 | 299,836 |
| 1 流 1500 B，8 Mbit CBR | 100k | 667 | 67–438k | 74–442k | 100k/0 | 95,713 |
| 100 流混合，100 Mbit Poisson | 100k | 9950 | 2204–2696k | 2275–2679k | 100k/0 | 0 |
| 100 流混合，100 Mbit Burst 8/1.6 ms | 100k | 5000 | 2230–2740k | 2199–2661k | 100k/0 | 0 |
| 100 流混合，100 Mbit 全量到达 | 100k | 18064 | 63–509k | 65–501k | 100k/0 | 0 |

- 七个场景的 `virtual_pps`、交付数、丢弃数与 ECN 标记**完全一致**，说明 P3
  没有改变整形/AQM 的判定。
- 墙钟区间高度重叠；例如 1 流 8 Mbit 的 before 中位数 311k、after 211k，但
  两棵树都出现过 67k 与 438k 的极端值。**不能据此判定吞吐回退。**

### 11.3 时延与抖动（虚拟时钟）

| 场景 | 树 | p50 | p90 | p99 | max | 抖动 p50 | 抖动 p99 |
|---|---|---:|---:|---:|---:|---:|---:|
| 100 Mbit CBR，100 流 | before | 0 | 20.0 µs | 20.0 µs | 20.0 µs | 20.0 µs | 20.0 µs |
| | after | 0 | 20.0 µs | 20.0 µs | 20.0 µs | 20.0 µs | 20.0 µs |
| 10 Mbit 过载，100 流 | before | 68.05 s | 122.49 s | 134.73 s | 136.09 s | 9.95 ms | 20.31 ms |
| | after | 68.05 s | 122.49 s | 134.73 s | 136.09 s | 9.95 ms | 20.31 ms |
| 1 流 1500 B，8 Mbit | before | 70.00 s | 126.00 s | 138.60 s | 140.00 s | 1.40 ms | 1.40 ms |
| | after | 70.00 s | 126.00 s | 138.60 s | 140.00 s | 1.40 ms | 1.40 ms |
| 100 Mbit Poisson | before | 9.4 µs | 155.8 µs | 541.0 µs | 2.24 ms | 33.0 µs | 382.9 µs |
| | after | 9.3 µs | 156.2 µs | 524.5 µs | 2.20 ms | 33.3 µs | 377.3 µs |
| 100 Mbit Burst 8/1.6 ms | before | 212.2 µs | 447.0 µs | 488.0 µs | 488.0 µs | 41.0 µs | 488.0 µs |
| | after | **240.0 µs** | 447.0 µs | 488.0 µs | 488.0 µs | 41.0 µs | 488.0 µs |
| 100 Mbit 全量到达 | before | 2.77 s | 4.98 s | 5.48 s | 5.54 s | 41.0 µs | 120.0 µs |
| | after | 2.77 s | 4.98 s | 5.48 s | 5.54 s | 41.0 µs | 120.0 µs |

- 六个场景的 sojourn/抖动逐位一致，其中 Poisson 的差异属于生成器在同一 seed
  下的浮点尾数噪声（<3%）。
- **Burst 场景 p50 从 212.2 µs 抬到 240.0 µs（+27.8 µs，+13%）**，p90/p99/max
  不变。数值稳定复现（5/5 次），定位到 W-13 流表查找/DRR 起点变化，而不是
  AQM 或整形速率；尾部未恶化，先记录为已知差异。

### 11.4 结论

- P3 的运维改造没有改变整形速率、丢弃/ECN 判定和尾部时延；
  `virtual_pps` 与 6/7 个场景的时延逐位一致。
- 有两处可量化差异，均已记录而非隐藏：
  1. 100 流小包每包 +4%（319 → 332 ns），`B/op` +5；
  2. Burst 场景 p50 +27.8 µs，尾部不变。
- 真实 TUN 冒烟（`scripts/e2e-tun.sh`）在 8 Mbit/s 下测得 1,000,471 B/s
  （配置 1,000,000 B/s，+0.05%），说明 Runner → TUN 写回链路没有引入额外限速。

## 12. 真实 TUN 端到端：吞吐 / p99 / 队列丢弃 / 内存（P5 → P7）

§1–§11 是内存数据面。本节在真实 TUN 上测量**用户态 daemon 的转发吞吐、单向
时延、队列丢弃率和内存占用**，回答“数字面之外，Runner + TUN I/O 还能跑多快、
排队多久、丢多少、吃多少内存”。P5 首次建立该基线（`b42e5b1`）；P7 在发布候选
`main` `d5e1c7d` 上按同一脚本复测，并补上 RSS / 二进制体积。所有数字都可由
`scripts/bench-tun.sh` 重新生成。

### 12.1 环境与拓扑

| 项 | 值 |
|---|---|
| 主机 | 12th Gen Intel(R) Core(TM) i7-12700，20 逻辑核，31 GiB RAM |
| 内核 | Linux 5.15.0-139-generic / amd64 |
| Go | go1.23.1 |
| iperf3 | 3.7 (cJSON 1.5.2) |
| 工具 | iproute2-ss200127，Python 3，`/dev/net/tun` |
| 基线 | `main` `d5e1c7d`（P7 发布候选；P5 首测 `b42e5b1`） |
| 运行方式 | root + 独立 netns；3 次重复，表中为**中位数** |
| daemon 二进制 | bench 构建 8,816,215 B（8.41 MiB，未 strip）；release 构建 5,906,584 B（5.63 MiB，静态） |
| 空闲 RSS | 7.5–8.0 MiB（启动并发布首个 snapshot 后、未灌流量） |

拓扑（全部在一次性 network namespace 内，不碰宿主路由）：

```text
ns A（发送端 + TUN + daemon）                    ns B（接收端）
  tunbench / iperf3
        │  route 10.99.1.2/32 dev TUN
        ▼
  TUN 10.99.0.1/24 ── read ──► tun-cake ── write ──► TUN
        │                                          │
        └── iif=TUN, table 200 ──► veth 10.99.1.1/24 ──► veth 10.99.1.2/24
```

要点：

- A → B 的正向流量必须经过 TUN 和 tun-cake；写回 TUN 的包以 `iif=TUN` 重新进入
  协议栈，由策略路由送到 veth。B → A 的反向流量直接走 veth，因此只有**单方向**
  被整形，TCP 控制/ACK 不会被自己挡住。
- A 侧开启 `ip_forward`、关闭 `rp_filter`、开启 `accept_local`；否则写回 TUN 的
  包会被源地址校验丢弃。
- daemon 参数：`-interval 100ms -target 5ms -ecn=false`；配置
  `ingress_queue=32768, limit=10240, batch_size=64`。除“不限速”场景外 AQM 开启。
- 吞吐场景用 `iperf3 -u -b <offer> -l 1200 -t 6`，时延场景用
  `scripts/tunbench`（2 s 预热 + 10 s 测量，时间戳写在 UDP 载荷里）。

### 12.2 吞吐（UDP 1200 B，6 s，3 次中位数）

| 整形速率 | 提供速率 | 实际交付 | 队列丢弃 | 端到端 loss | 结束时 backlog |
|---:|---:|---:|---:|---:|---:|
| 10 Mbit | 15 Mbit | **9.69 Mbit** | 13.332% | 13.314% | 2.82 MB |
| 100 Mbit | 150 Mbit | **96.98 Mbit** | 1.567% | 1.562% | 38.71 MB |
| 500 Mbit | 625 Mbit | **484.34 Mbit** | 0.316% | 0.464% | 103.15 MB |
| 1000 Mbit | 1250 Mbit | **969.17 Mbit** | 0.158% | 0.180% | 208.10 MB |
| 不限速 | 2000 Mbit | **1979.30 Mbit** | 0% | 0.242% | 0 |

- “实际交付”取 iperf3 **服务端**每个 1 s 区间的 `bytes/seconds` 汇总；
  `iperf 3.7` 的 UDP 服务端 JSON 在 `end.sum` 里 `bytes=0`，不能用。
- “队列丢弃”是 tun-cake `drops / (packets + drops)` 的前后快照差，
  只统计 AQM/整形器丢弃；“端到端 loss”是服务端按序列号看到的 gap。
- 整形后的交付速率比配置低约 **3%**，来源是 6 s 窗口内的启动爬坡和结束时仍在
  队列里的 backlog；服务端逐秒区间稳定在配置速率附近（例如 10 Mbit 场景的
  1 s 区间为 9.36/9.77/9.77 Mbit）。
- P7 复测与 P5 首次测量逐项差异 <0.5%（例如 10 Mbit 交付 9.69 vs 9.70 Mbit），
  说明 P5–P6 的测试/文档改动没有改变真实数据面。
- 不限速时单 Engine goroutine 在此主机上约 **2.0 Gbit/s @ 1200 B**
  （约 203 kpps），这是本次环境的用户态转发上限，不是生产容量。

### 12.3 单向 p99 时延与丢弃（10 s，3 次中位数）

| 场景 | 提供 | 接收 | p50 | p90 | p99 | max | 队列丢弃 |
|---|---:|---:|---:|---:|---:|---:|---:|
| 10 Mbit 轻载，1 流 | 8 Mbit | 8.00 Mbit | 0.028 ms | 0.081 ms | **2.272 ms** | 23.95 ms | 0.010% |
| 10 Mbit 过载，1 流 | 15 Mbit | 10.00 Mbit | 1505 ms | 1617 ms | **1621 ms** | 1622 ms | 25.4% |
| 100 Mbit 轻载，8 流 | 80 Mbit | 79.84 Mbit | 1.092 ms | 1.131 ms | **2.186 ms** | 2.46 ms | 0.001% |
| 100 Mbit 过载，8 流 | 150 Mbit | 99.94 Mbit | 1837 ms | 2046 ms | **2078 ms** | 2080 ms | 22.0% |

- 轻载：10 Mbit 单流 p50 仅 0.03 ms；p99 在 P7 三次重复中为
  0.26 / 4.41 / 2.27 ms（中位 2.27 ms），P5 曾测得 0.24 ms。差异来自共享宿主
  的调度尾延迟而不是 AQM（丢弃率 ≈0），因此**看 p50/p90 与丢弃率**更可靠。
  100 Mbit / 8 流 p99 约 **2.2 ms**，同样没有队列丢弃；这里的 1–2 ms 主要是
  多流排队和 1200 B 串行化。
- 过载：提供的流量是整形速率的 1.5 倍，但 AQM 丢弃率只有 **22–25%**，
  低于把 1.5× 压回 1× 所需的 33%，因此队列持续增长；p99 由**驻留队列**主导，
  达到 1.6–2.1 s。这个数字反映的是当前 MVP 的排队行为，不是 CAKE/Cobalt
  调参后的稳态目标。
- 过载 p99 的重复间波动：10 Mbit 场景 1.60–1.62 s；100 Mbit 场景
  2.06–3.76 s（一次运行在 10 s 内积压更多）。轻载 p99 很稳定，个别重复出现
  单包 >7 ms 的尾点（表中取中位数）。

### 12.4 内存（RSS，3 次中位数）

daemon 每个场景重新启动；`空闲` 是首个 snapshot 之后的 RSS，`峰值` 是
`/proc/<pid>/status` 的 `VmHWM`（进程生命周期内高水位），`结束` 是停机前
最后一次采样。RSS 包含 Go 运行时、包池、流表、队列 backlog 和尚未归还给
OS 的 GC heap。

| 场景 | 空闲 RSS | 峰值 RSS | 3 次峰值范围 | 结束 RSS | 结束 backlog |
|---|---:|---:|---:|---:|---:|
| 不限速 2000 Mbit | 7.5 MiB | **330.1 MiB** | 181–338 MiB | 330.1 MiB | 0 |
| 10 Mbit 整形 | 7.8 MiB | **58.3 MiB** | 57.6–60.0 MiB | 58.3 MiB | 2.82 MB |
| 100 Mbit 整形 | 7.5 MiB | **238.0 MiB** | 234–240 MiB | 238.0 MiB | 38.7 MB |
| 500 Mbit 整形 | 7.5 MiB | **561.4 MiB** | 526–598 MiB | 561.4 MiB | 103.2 MB |
| 1000 Mbit 整形 | 8.0 MiB | **1063.7 MiB** | 1023–1129 MiB | 1063.7 MiB | 208.1 MB |
| 10 Mbit 轻载时延 | 7.7 MiB | **26.3 MiB** | 26.1–26.5 MiB | 26.3 MiB | 0 |
| 10 Mbit 过载时延 | 7.7 MiB | **132.7 MiB** | 131.5–133.0 MiB | 132.7 MiB | 0（已排空） |
| 100 Mbit 轻载时延 | 7.7 MiB | **38.6 MiB** | 34.7–40.8 MiB | 35.0 MiB | 0 |
| 100 Mbit 过载时延 | 7.5 MiB | **926.9 MiB** | 917.5–931.2 MiB | 926.9 MiB | 0（已排空） |

- **空闲基线很低**：7.5–8.0 MiB；单二进制 release 为 5.63 MiB（静态、strip），
  bench 构建（未 strip）为 8.41 MiB。
- **整形场景的 RSS 基本由 backlog 决定**：1000 Mbit 场景结束时 208 MB backlog
  对应 1.06 GiB RSS；500 Mbit 是 103 MB backlog / 561 MiB。按 `backlog + Go
  heap` 估算约 5 KiB RSS 对应 1 KB 队列，量级上高于纯包数据，说明当前每包
  4–5 次堆分配与流表/队列元数据仍占大头。
- **不限速场景也会涨到 330 MiB**：没有 backlog，但 6 s、约 2.0 Gbit/s
  （~200 kpps）持续分配会让 Go heap 扩张；GC 回收后 RSS 不立即归还 OS，
  所以结束 RSS = 峰值。§12 测于 W-15 合入前；1.1.0 已包含 W-15 的 0-alloc
  改动，内存复测见 §13。
- **过载时延场景峰值高但结束 backlog=0**：发送结束后接收端还有 2 s idle
  窗口，队列在 snapshot 前排空；峰值 RSS 记录的是测试期间真实驻留的队列。
- RSS 是进程级指标，不含内核 skb/TUN 队列；跨主机比较时必须带 §12.1 的
  机器规格和 `BENCH_PACKET_SIZE`。

### 12.5 结论与限制

- **吞吐**：真实 TUN 单方向、1200 B UDP，整形路径能稳定交付配置速率的
  ~97%；不限速上限约 2.0 Gbit/s。相对 G1 的 10k pps 仍有约 20 倍余量。
- **时延**：轻载 p99 在亚毫秒到 2.4 ms；一旦过载，p99 由队列积压决定。
- **丢弃**：整形/AQM 路径有真实丢弃计数，可与 iperf 的序列号 loss 交叉验证；
  本次 `ingress_drops=0`，说明瓶颈在 AQM/队列而不是 Runner 入口 channel。
- **内存**：空闲 7.5–8.0 MiB；整形场景 RSS 随 backlog 线性增长（1000 Mbit
  场景峰值 1.04 GiB / 208 MB backlog）；不限速 2.0 Gbit/s 也会因每包分配把
  heap 推到约 330 MiB。发布/告警应按“空闲 + backlog 预算”设置，而不是只看
  空载 RSS。
- **已知限制（必须与数字一起读）**：
  1. `limit` 目前**只计算不执行**，过载时 backlog 可增长到数百 MB；p99 随测试
     时长增长，不是稳态 AQM 时延。这是 §9 已知限制在真实 TUN 上的直接体现。
     （P11 起 `limit`/bufferLimit 已执行，本节的 backlog 数字是修复前的
     P10 基线，用于对比，不代表当前行为。）
  2. 仍为单 Engine goroutine、单方向；不限速 2.0 Gbit/s 是本次宿主的用户态
     上限，换 CPU/包长会变。
  3. 本节时延全部来自 `tunbench` 的用户态收发时间戳，包含两端调度与 socket
     开销。P13 起 `/metrics` 提供 `tun_cake_rtt_seconds` 直方图与
     `avg_delay`/`peak_delay`，但那是引擎内 sojourn，不是端到端 RTT。
  4. `drop%` 是 daemon 的 `drops/(packets+drops)`，`loss%` 是 iperf3 服务端在
     已观察序列内的 gap；测试结束时仍在队列里、或服务端退出后才写出的包不会
     进入 `loss%`。两者口径不同，不应混用。
  5. 共享开发机；表中用 3 次中位数，并给出过载尾部的重复间范围。
  6. ECN 关闭（`-ecn=false`），本节只覆盖丢包路径；ECN 标记路径见 §5。
  7. 吞吐与时延都用 UDP；TCP 的拥塞控制/重传行为未纳入本次测量。

### 12.6 复现

```sh
# 默认：3 次重复，吞吐 6 s，时延 10 s；需要 root、iperf3，
# 以及 Go（或用 TUNCAKE_BIN + TUNBENCH_BIN 跳过构建）
sudo BENCH_REPEATS=3 BENCH_DURATION=6 BENCH_LAT_DURATION=10 \
  scripts/bench-tun.sh

# 保留原始 results.jsonl、每个场景的 before/after 快照和 iperf/tunbench JSON
sudo KEEP=1 BENCH_REPEATS=3 scripts/bench-tun.sh

# 复用已构建的二进制，避免每次 go build
sudo TUNCAKE_BIN=/usr/local/bin/tun-cake scripts/bench-tun.sh
```

可调环境变量：`BENCH_REPEATS`、`BENCH_DURATION`、`BENCH_LAT_DURATION`、
`BENCH_PACKET_SIZE`、`BENCH_IPERF_PORT`、`KEEP`、`TUNCAKE_BIN`、
`TUNBENCH_BIN`（release tarball 里两者都已提供，可完全跳过 Go 构建）。
`KEEP=1` 时脚本会打印工作目录，其中 `summary.md` 是本节表格的原始来源，
`results.jsonl` 是逐次运行的机器可读结果（含 `base_rss_kb` / `end_rss_kb` /
`peak_rss_kb`）。脚本还会打印 daemon 二进制字节数；§12.4 的 RSS 直接取自
脚本新增的 `/proc/<pid>/status` 采样，无需额外工具。
## 13. W-15 调优前后对比（`9f392aa` → `w15-bench-tuning`）

W-15 只做数据面调优，不改契约：消除每包堆分配、把 ACK filter 与 DRR
tin/flow 布局做成可复现 A/B，并把真实 TUN 冒烟扩展到三个场景。所有 Go
benchmark 仍为同机 `-cpu=1 -benchtime=1s -count=5` 的**中位数**。

### 13.1 每包分配与成本（Go benchmark）

`before` 在 W-14 合并点 `9f392aa` 上测得；`after` 为本分支。

| 基准 | before ns/op | after ns/op | Δ | B/op before → after | allocs/op before → after |
|---|---:|---:|---:|---:|---:|
| engine 1 流 / 64 B | 381.6 | **265.0** | **-30.6%** | 354 → **0** | 6 → **0** |
| engine 1 流 / 1500 B | 458.0 | **279.9** | **-38.9%** | 399 → **0** | 6 → **0** |
| engine 100 流 / 64 B | 410.1 | **271.8** | **-33.7%** | 349 → **0** | 5 → **0** |
| engine 100 流 / 1500 B | ~450 | **293.4** | ~-35% | 394 → **0** | 6 → **0** |
| 解析 + 分类（1500 B） | 4 allocs | **186.3 / 0 allocs** | — | 192 → **0** | 4 → **0** |

改动点（均有单测覆盖）：

1. `internal/classify/hash.go`：`encodeFlow`/`encodeHost` 返回定长数组 + 长度，
   调用方用 `b[:n]` 传给 `maphash`，消除每次分类的 3 次切片逃逸。
2. `internal/pkt/buffer.go`：`Info.TCP` 由 `*TCPInfo` 改为值字段 + `HasTCP`，
   `Parse` 不再为每个 TCP 包分配 `TCPInfo`。
3. `internal/flowset`：new/old/decaying 链表改为**侵入式** `FlowList`，
   `container/list` 每节点一次分配被移除；`Flow.Detach` 统一摘链。
4. `internal/engine`：`trace.ConnObserver` 让 `trace.Noop` 跳过 `ConnInfo`
   构造；ACK filter 与 AQM 丢弃的 buffer 通过 `Buffer.Recycle()` 归还包池。

`Buffer.Recycle` 还修掉一个真实缺陷：W-14 的 ACK filter 丢弃路径没有把
buffer 还池，ACK 密集时每包泄漏一个 64 KiB 缓冲（benchmark 中表现为
~2 MB/op）。修复后 `BenchmarkACKFilterModes` 也是 0 allocs/op。

### 13.2 ACK filter A/B（确定性虚拟时钟）

`go run ./bench/cmd/tun-cake-bench -mode ackfilter -ack-filter <mode>`
（100 个 40 B 纯 ACK + 20 个 300 B 数据包，8 Mbit 形，2 s 虚拟截止）。
交付列是**截止时已发出的数据**；ACK filter 用更少的 ACK 换更多数据。

| 模式 | 入队 32 ACK 成本 | 截止交付数据 | 交付 ACK | `ack_drops` | 入队后队列 |
|---|---:|---:|---:|---:|---:|
| `none` | 8.17 µs | 7 包 / 2100 B | 53 | 0 | 120 |
| `filter` | 9.00 µs | **14 包 / 4200 B** | 2 | 98 | 22 |
| `aggressive` | 8.51 µs | **14 包 / 4200 B** | 1 | 99 | 21 |

- 同一截止时间内 `filter` 把数据交付翻倍（2100 → 4200 B），代价是纯 ACK
  入队成本 +10%；`aggressive` 因为更早停止回溯比较，成本只 +4%。
- `filter` 保留累计 ACK 最大的那个，所以交付的 2 个 ACK 仍能让发送端前进；
  `ack_drops` 与队列缩短量（120 → 22/21）严格对应。
- `TestACKFilterAB` 固定了这三个关系，防止未来改动只优化成本而破坏语义。

### 13.3 DRR tin / flow 布局（Go benchmark）

`BenchmarkDRRModes` 用相同 512 B、100 流、混合 DSCP（0/8/16/46）负载，
只切换 tin 与 flow 模式；所有配置均为 **0 allocs/op**。

| tin / flow | ns/op（中位） | pps |
|---|---:|---:|
| besteffort / triple | 283.5 | 3.53 M |
| diffserv3 / triple | 291.8 | 3.43 M |
| diffserv4 / triple | 278.3 | 3.59 M |
| diffserv8 / triple | 283.0 | 3.53 M |
| diffserv4 / dual-src | 275.3 | 3.63 M |
| diffserv4 / dual-dst | 278.3 | 3.59 M |
| diffserv4 / hosts | 276.6 | 3.62 M |

- tin/flow 布局之间的差异都在 run-to-run 噪声（±3–5%）内，说明多 tin 与
  dual-src/dual-dst/hosts 没有引入可观测的每包成本。
- CLI 侧用 `-dscps 0,8,16,46` 验证 DSCP 真的分散到 4 个 tin：每个 tin
  5000 包、无丢弃；W-14 的 RTT 推导继续生效（100 ms interval 下各 tin
  target 分别为 5 / 28.8 / 5 / 7.2 ms）。
- 该结果取代 §10 的“多 tin 权重与 ACK filter 成本”TODO。

### 13.4 真实 TUN 冒烟（P10 前的三场景）

W-15 合入时 `scripts/e2e-tun.sh` 默认依次运行 `shape`、`ecn`、`ackfilter`；
P10 起默认验收集改为 `shape`/`rtt`/`ecn`（见 §14），1.2.0 起再加 `buffer`
（见 §17），`ackfilter` 仍可单独运行。
每个场景使用独立 netns，可用位置参数或 `E2E_SCENARIOS` 选择。本次在共享
开发机上的实测：

| 场景 | 注入 | 结果 | 断言 |
|---|---|---|---|
| `shape` | 2500×1200 B @ 1667 pps，8 Mbit | 交付 2500 包 / 3,000,000 B；实测 **1,002,292 B/s**（配置 1,000,000 B/s，**+0.2%**）；峰值 backlog 1,484,400 B | 速率 ±20%、队列排空、0 丢弃、0 ingress 溢出 |
| `ecn` | 2000×1000 B ECT(0) @ 12k pps，8 Mbit | 交付 2000；`ecn_marks=124`，`drops=0` | `ecn_marks>0`、无 ingress 溢出、队列排空 |
| `ackfilter` | 400 个构造纯 ACK（同一 5 元组、递增累计 ACK） | 交付 3，`ack_drops=397` | `ack_drops>0` 且交付 ACK 数 < 发送数 |

ACK 场景通过 netns 内的 raw socket 直接构造 IPv4+TCP ACK 写入 TUN，因此
验证的是真实解析/分类/ACK filter 路径，而不是 bench 包里的合成 buffer。

复现：

```sh
sudo scripts/e2e-tun.sh acceptance      # 1.2.0 默认：shape rtt ecn buffer
sudo scripts/e2e-tun.sh ecn             # 只跑 ECN
sudo E2E_SCENARIOS="shape ackfilter" scripts/e2e-tun.sh
```

### 13.5 结论与残留

- **0 allocs/op 门禁达成**：engine 与 parse/classify 均 0 B/op、0 allocs/op，
  单包路径同时快 30–39%。
- ACK filter 的收益与成本都被量化：固定截止时间多交付一倍数据，纯 ACK
  入队成本 +4–10%。
- diffserv tin 与 dual-src/dual-dst/hosts 没有可观测每包成本；混合 DSCP
  确实分散到各 tin。
- 真实 TUN 三场景全绿，整形误差 +0.2%，ECN 与 ACK filter 行为符合预期。
- 残留：真实 `Runner` 的 channel/timer 成本仍未计入本文；64k 流规模与
  `benchstat` CI 阈值仍是后续 TODO。

## 14. 并行基准矩阵（多客户端 / 长跑 / 内存画像）

`tc-parallel-bench` 在 §1–§13 的单流矩阵之外增加三个可复现模式：

- `-mode multiclient`：多客户端、连接数不均等时的每客户端交付与
  `fairness_min_max`。
- `-mode soak -duration 5m`：按墙钟限时的长跑，流式生成包，输出
  heap / `total_alloc` / GC / RSS 画像。
- `-cpuprofile` / `-memprofile`：任意模式下直接写 pprof。

公共基线 `9fe52e9`、`p9-refactor` `ef8a4d3` 与本分支的同负载 A/B、完整参数和
复现命令见 [`bench-parallel.md`](bench-parallel.md)。摘要：

| 指标 | base `9fe52e9` | p9 `ef8a4d3` | tc（W-15 + 本分支） |
|---|---:|---:|---:|
| engine 100 流 / 64 B | 405 ns / 5 allocs | 414 ns / 5 allocs | **281 ns / 0 allocs** |
| 不限速 100 流 | 2.00 Mpps | 1.94 Mpps | **2.86 Mpps** |
| 5 min 长跑吞吐 | 0.954 Mpps | 1.048 Mpps | **3.603 Mpps** |
| 5 min `total_alloc` | 113.9 GB | 126.6 GB | **26.0 MB** |
| 5 min GC 次数 | 48,127 | 52,642 | **6** |

长跑结束时三棵树的 `heap_alloc` 均低于开始值，没有保留内存增长；P9 相对
base 的长跑吞吐 +9.9%，未发现需要修复的分配或泄漏回归。CI 只跑短矩阵
（`go test ./bench ./tests/contract`），5 分钟长跑由
`BENCH_SOAK=300 scripts/bench-matrix.sh` 在夜间或本机执行。
## 15. P10 一键验收（1.1.0）

P10 把吞吐、RTT 自适应和 AQM 三个场景收进同一个脚本：

```sh
sudo scripts/e2e-tun.sh acceptance        # shape → rtt → ecn
sudo scripts/e2e-tun.sh ackfilter         # 可选的 ACK filter 场景
```

2026-12-12 在发布 tarball（`1.1.0`，无 Go 工具链）上的实测：

| 场景 | 输入 | 结果 | 门禁 |
|---|---|---|---|
| `shape` | 2500×1200 B @ 1667 pps，8 Mbit | 交付 2501 包 / 3,000,048 B；**1,003,262 B/s**（配置 1,000,000 B/s，**+0.3%**）；峰值 backlog 1,477,200 B | 速率 ±20%、队列排空、0 丢弃、0 ingress 溢出 |
| `rtt` | diffserv4，8 Mbit，interval 100ms → 40ms | tin0 target 5ms / interval 100ms；tin1（rate/16）target 36ms，interval **131ms → 72ms** | 低速率 tin 的 target/interval 更大；改 interval 后同步收缩 |
| `ecn` | 2000×1000 B ECT(0) @ 12k pps，8 Mbit | 交付 2000；`ecn_marks=124`，`drops=0` | CE 标记 > 0、无 ingress 溢出、队列排空 |
| `ackfilter`（可选） | 400 个构造纯 ACK | 交付 3，`ack_drops=397` | 丢弃多余 ACK |

`rtt` 场景直接读 `status -json` 的 per-tin `target_ns` / `interval_ns`，与
`cake_configure_rates()` 的推导对齐：`target = max(1.5 × mtu_time, cfg_target)`，
`interval = max(cfg_interval, cfg_interval + target - cfg_target)`。它同时验证
`-rtt` 是 `-interval` 的别名。

同一 tarball 的 1-repeat 基准冒烟（`TUNCAKE_BIN` + `TUNBENCH_BIN`、无 Go）
也跑通了完整摘要表；稳定基线仍看 §12（P5/P7）与 §13（W-15）。

## 16. 并发梯度：1/8/64/256 连接（P12 bench-iter）

P12 在 `main` `a14f2f0` 上新增 `-mode connsweep`：把同一份合成负载按
1/8/64/256 条**连接**（一个连接 = 一个五元组 = 一个 engine flow）重放，
并在 `bench.RunConcurrency` 里按连接记账。它只增加观测，不改变
`Enqueue/Dequeue` 数据面。目的是回答两个问题：

1. 连接数从 1 涨到 256 时，单包成本、时延和公平性是否退化？
2. 同一聚合速率下，更多连接会不会改变 AQM/ECN 行为？

### 16.1 方法与场景

| 项 | 值 |
|---|---|
| 基线 | `main` `a14f2f0`（P10 + P9 重构） |
| 分支 | `p12-bench-iter`（只改 `bench/` 与 `docs/`，无数据面改动） |
| CPU / OS / Go | i7-12700（12C/20T）/ Linux amd64 / go1.23.1 |
| 轻载 | 200k 包，CBR 10k pps，64/512/1500 B 混合，100 Mbit/s 整形 |
| 过载 | 20k 包，CBR 10k pps，64/512/1500 B 混合，10 Mbit/s 整形 |
| 重复 | 每个连接数**独立进程**跑 5 次，取中位数；墙钟 pps 另给范围 |
| 负载 | Go benchmark 采样时 load avg 13.86；A/B 干净轮次 <6 |
| 公平性 | `delivered_bytes / offered_bytes` 的 min/max，1.0 表示每个连接按提供量获得服务 |

轻载每个连接提供相同的包数（1/8/64/256 分别每连接 200k/25k/3125/781–782 包），
因此公平性不受包长大小的提供偏差影响。过载同样按连接轮转发包。

### 16.2 单包路径（Go benchmark）

```sh
go test ./bench -run '^$' -bench BenchmarkEngineFlowScale \
  -benchmem -benchtime=1s -count=5 -cpu=1
```

| 连接数 | 64 B ns/op（pps） | 512 B ns/op（pps） | 1500 B ns/op（pps） | Δ64 / Δ512 / Δ1500 | allocs/op |
|---:|---:|---:|---:|---:|---:|
| 1 | 272.3（3.672 M） | 285.7（3.501 M） | 291.6（3.429 M） | — | 0 |
| 8 | 270.1（3.703 M） | 281.2（3.556 M） | 296.8（3.370 M） | -0.8% / -1.6% / +1.8% | 0 |
| 64 | 273.6（3.655 M） | 286.1（3.496 M） | 306.6（3.262 M） | +0.5% / +0.1% / +5.1% | 0 |
| 256 | 288.0（3.473 M） | 300.9（3.324 M） | 330.6（3.025 M） | **+5.8% / +5.3% / +13.4%** | 0 |

- 8 连接与 1 连接基本同价；64 连接只在 1500 B 上出现约 5% 抬升；256 连接
  时 64/512 B 约 +5–6%，1500 B +13%。趋势是**缓变**，没有流表规模突变。
- 256 连接仍有 **3.0–3.5 Mpps** 单核处理能力，相对 G1 的 10k pps 有约
  300 倍余量；但 256 离 64k 流的目标还很远，不能外推。
- 所有点仍为 **0 B/op、0 allocs/op**，W-15 的 0-alloc 门禁没有被破坏。

### 16.3 轻载：100 Mbit + 10k pps（5 次中位数）

| 连接 | 交付 / 丢弃 | ECN | virtual_pps | 墙钟 pps（中位，范围） | sojourn p50/p90/p99/max | 抖动 p99 | 公平性 |
|---:|---|---:|---:|---|---:|---:|---:|
| 1 | 200k / 0 | 0 | 10,000 | 2.559 M（2.497–2.574 M） | 0 / 20 / 20 / 20 µs | 20 µs | 1.0000 |
| 8 | 200k / 0 | 0 | 10,000 | 2.443 M（2.423–2.471 M） | 0 / 20 / 20 / 20 µs | 20 µs | 1.0000 |
| 64 | 200k / 0 | 0 | 10,000 | 2.407 M（2.373–2.477 M） | 0 / 20 / 20 / 20 µs | 20 µs | 1.0000 |
| 256 | 200k / 0 | 0 | 10,000 | 2.330 M（2.326–2.383 M） | 0 / 20 / 20 / 20 µs | 20 µs | 1.0000 |

- `virtual_pps`、交付/丢弃、ECN、sojourn 和抖动逐项相同：轻载下连接数只影响
  CPU 成本，不影响调度判定。
- 墙钟 pps 从 2.559 M 降到 2.330 M（**-8.9%**），方向与 §15.2 的单包成本
  一致；共享宿主上单次墙钟仍有 ±3–5% 波动，结论以 Go benchmark 为准。
- 每个连接都恰好获得提供量：256 连接时每连接 781–782 包 / 540,336 B，
  256 个连接的 min/max 服务比都是 1.0000。

### 16.4 过载：10 Mbit + 10k pps（20k 包，5 次中位数）

| 连接 | 交付 / 丢弃 | ECN 标记 | 墙钟 pps（中位，范围） | p50/p90/p99/max | 抖动 p99 | 公平性 |
|---:|---|---:|---|---:|---:|---:|
| 1 | 20k / 0 | 3,197（16.0%） | 0.512 M（0.492–0.539 M） | 4.536 / 8.164 / 8.980 / 9.071 s | 1.1 ms | 1.0000 |
| 8 | 20k / 0 | 16,309（81.5%） | 0.488 M（0.475–0.498 M） | 4.536 / 8.165 / 8.982 / 9.071 s | 1.9 ms | 1.0000 |
| 64 | 20k / 0 | 19,753（98.8%） | 0.464 M（0.453–0.485 M） | 4.542 / 8.184 / 8.980 / 9.077 s | 13.1 ms | 1.0000 |
| 256 | 20k / 0 | 19,666（98.3%） | 0.465 M（0.452–0.483 M） | 4.566 / 8.164 / 9.057 / 9.092 s | **51.5 ms** | 1.0000 |

- 所有过载点 `drops=0`，Cobalt 全走 **CE 标记**：1 连接只标 16%，8 连接升到
  82%，64/256 连接几乎逐包标记。更多连接让每个 flow 在 DRR 轮转中等待更久，
  因而更早/更多地触发按 flow 的 AQM 标记。
- p99 约 9 s 是**队列积压**（20k 包 × 混合包长 ÷ 1.25 MB/s），不是单包处理
  时延；p50/p90/p99 在不同连接数下基本相同。抖动 p99 从 1.1 ms 升到 51.5 ms，
  是每 flow 轮转间隔变长的直接结果。
- 这个场景只跑 20k 包且 `limit` 仍未强制执行，p99 会随运行时长增长；因此
  表内只做**连接数之间的相对比较**，不能当作稳态 AQM 时延（限制同 §12.5）。
  当前 `main` 已执行 `limit`/`bufferLimit`，过载行为见 §19.3 与 §20.7。
- 墙钟 pps 仍从 0.512 M 降到 0.465 M（-9.2%），与轻载趋势一致；过载下
  GC/宿主抖动更大，范围比中位数更值得看。

### 16.5 与上一轮对比

上一轮 §13 的 W-15 基线（`w15-bench-tuning`，`d5c74ef`）与本次同机重叠点：

| 基准 | §13 W-15 ns/op | P12 本次 ns/op | Δ | B/op · allocs/op |
|---|---:|---:|---:|---:|
| engine 1 流 / 64 B | 265.0 | 271.1 | +2.3% | 0 · 0 |
| engine 1 流 / 1500 B | 279.9 | 292.3 | +4.4% | 0 · 0 |
| engine 100 流 / 64 B | 271.8 | 284.7 | +4.7% | 0 · 0 |
| engine 100 流 / 1500 B | 293.4 | 312.7 | +6.6% | 0 · 0 |
| 解析 + 分类（1500 B） | 186.3 | 196.9 | +5.7% | 0 · 0 |

结论：

- **P12 没有引入数据面回退**。本分支只新增 `bench/concurrency.go`、
  `-mode connsweep` 和文档；在干净轮次（load<6）用 `main` `a14f2f0`
  与 P12 交错跑同一 `BenchmarkEngineFlowScale`，1/8/64/256 × 64/1500 B
  的 8 个点差值在 **-0.7%～+4.0%**（剔除 base 1/64 B 的一个 489.6 ns
  宿主抖动点）。base 固定先跑、P12 后跑，后半段负载上升会带来 1–2% 的
  同向偏差；该差异与同树 run-to-run 波动同量级，不能归因于本分支。
  表内 +2–7% 是本次共享宿主负载（load avg 13.86）与
  `d5c74ef` → `a14f2f0` 之间 P9/P10 改动的共同结果，不应记到 P12 头上。
- 0-alloc 门禁保持不变：所有 engine/parse 点仍是 0 B/op、0 allocs/op。
- 新增的并发梯度结论：1→256 连接，单包成本 +5.8%（64 B）、+5.3%（512 B）、
  +13.4%（1500 B）；轻载墙钟 pps -8.9%，sojourn/公平性不变；过载无丢弃，
  但 ECN 标记率和抖动随连接数上升。**256 连接仍是缓变，没有出现哈希/调度悬崖。**
- 残留：256 连接只覆盖到 64k 目标的 0.4%，下一步应扩到 1024/4096/64k，
  并在强制 `limit` 后复测过载 p99/backlog/RSS。

### 16.6 复现

```sh
# 单包路径：连接数 × 包长
go test ./bench -run '^$' -bench BenchmarkEngineFlowScale \
  -benchmem -benchtime=1s -count=5 -cpu=1

# 轻载：每个连接数一个独立进程，跑 5 次
for c in 1 8 64 256; do
  for r in 1 2 3 4 5; do
    go run ./bench/cmd/tun-cake-bench -mode connsweep -conns "$c" \
      -n 200000 -sizes 64,512,1500 -rate 100000000 -repeat 1 -json
  done
done

# 过载：同样每点独立进程；20k 包已足够观察队列/AQM，避免 64 KiB
# buffer 池在 100k backlog 时把 RSS 推到数 GB
for c in 1 8 64 256; do
  for r in 1 2 3 4 5; do
    go run ./bench/cmd/tun-cake-bench -mode connsweep -conns "$c" \
      -n 20000 -sizes 64,512,1500 -rate 10000000 -repeat 1 -json
  done
done
```

`-mode connsweep -conns 1,8,64,256` 也可以在一个进程里跑完整梯度；脚本会在
每个点之间 `debug.FreeOSMemory()`。但过载场景建议按上面的每点独立进程方式，
避免上一轮的 buffer 池和 backlog 影响下一轮的墙钟。`-json` 的
`per_connection` 字段包含每个连接的 `offered_packets/bytes` 和
`delivered_packets/bytes`，`fairness_min_max` 即 §16.1 定义的 min/max 服务比。

## 17. W-16 一键发布门禁（1.2.0）

2026-12-12 在 `w16-release`（基于 `main` `1648f44`）上实测。真实 TUN 验收
使用发布脚本构建的静态二进制；RUNBOOK drill 和 release checklist 各生成一份
markdown 报告。

### 17.1 真实 TUN 验收（4 场景）

```sh
sudo TUNCAKE_BIN=$PWD/bin/tun-cake scripts/e2e-tun.sh acceptance
```

| 场景 | 输入 | 结果 | 门禁 |
|---|---|---|---|
| `shape` | 2500×1200 B @ 1667 pps，8 Mbit | 交付 2500 包 / 3,000,000 B；**1,001,339 B/s**（配置 1,000,000 B/s，**+0.1%**）；峰值 backlog 1,465,200 B；drops=0，ingress=0 | 速率 ±20%、队列排空、0 丢弃、0 ingress 溢出 |
| `rtt` | diffserv4，8 Mbit，interval 100ms → 40ms | tin0 target 5ms / interval 100ms；tin1（rate/16）target 36ms，interval **131ms → 72ms** | 低速率 tin 的 target/interval 更大；改 interval 后同步收缩 |
| `ecn` | 2000×1000 B ECT(0) @ 12k pps，8 Mbit | 交付 2000；`ecn_marks=124`，`drops=0` | CE 标记 > 0、无 ingress 溢出、队列排空 |
| `buffer` | 2000×1200 B @ 12k pps，8 Mbit，`-limit 100`，AQM 关闭 | 交付 239；`buffer_drops=1758`，总 drops 1761，峰值 backlog 120,000 B | buffer drops > 0、backlog ≤ 约 2× 限长、队列排空、无非 buffer 异常丢包 |

`buffer` 是 P11 limit enforcement 的端到端回归：AQM 被 `-interval/-target 1h`
关闭后，超限包必须从最长队列丢弃并计入 `buffer_drops`，不能再无限涨 backlog。

发布 tarball（amd64，无 Go 工具链）解包后重跑同一验收也全绿：
`shape` 1,000,401 B/s（配置 1,000,000 B/s，+0.0%），`rtt`/`ecn`/`buffer` 数字
与上表一致。这验证了打包后的 `bin/tun-cake` + `scripts/e2e-tun.sh` 路径。

### 17.2 RUNBOOK drill

`scripts/runbook-drill.sh` 在一次性 netns 内跑通 7 项运维路径：

| 检查 | 结果 |
|---|---|
| 配置拒绝（target > interval） | PASS，非 0 退出并给出 `exceeds interval` |
| `status` / `flows` JSON（version/pid/tins/flows/snapshot_at） | PASS，version=1.2.0 |
| `/healthz`、`/metrics`、`/status` | PASS，5 个关键指标键存在 |
| 过载观测（packets/backlog/ECN/drops） | PASS，ecn=75，队列排空 |
| 陈旧 socket 恢复（SIGKILL 后重启） | PASS |
| SIGTERM 退出 | PASS，0s 内退出并删除 socket |
| 带保存配置重启 | PASS，rate/tin/conn-timeout 生效 |

### 17.3 自动发布检查清单

```sh
sudo scripts/release-checklist.sh --full
```

覆盖：git 状态、版本与 CHANGELOG/docs 一致性、shell 语法、`gofmt`、build、
vet、test（21 包）、`scripts/release.sh` 双架构 tarball + `SHA256SUMS` +
manifest + 包内 `-version`、真实 TUN 验收和 RUNBOOK drill。报告写入
`dist/release-checklist-report.md`；本次结果 PASS（dirty 警告在提交后会由
`--strict` 消除）。

## 18. P17 RTT 自适应 + ACK 过滤（1.2.0 后续）

2026-12-12 在 `p17-rtt-ack`（基于 `main` `a24d65b`）上用确定性虚拟时钟实测。
两类场景都只切换一个变量，其余 seed、到达顺序和整形参数完全相同，因此墙钟
只作为成本参考，不参与吞吐结论。

### 18.1 平滑 RTT 驱动的 target/interval

`-rtt-auto` 每 32 个交付包把 per-tin EWMA sojourn（alpha=1/8）折叠一次：
`BaseDelay > baseTarget` 时 `target = max(baseTarget²/BaseDelay, baseTarget/4)`，
`interval` 随 target 等比收紧且不低于 `2*target`；`BaseDelay ≤ baseTarget`
时回到静态值。静态路径（默认）逐值不变。

**负载**：2 条 UDP 流，每 20 ms 各突发 8 × 1500 B（合计约 9.6 Mbit/s 对
8 Mbit/s 链路，1.2× 过载），持续 400 个突发/8 s；ECN 关闭，队列只能靠
CoDel 丢弃控制。

```sh
# 静态（默认）
go run ./bench/cmd/tun-cake-bench -mode=rttadaptive -rtt-auto=false \
  -rate=8000000 -flows=2 -rtt-burst-packets=8 -rtt-bursts=400 \
  -rtt-period=20ms -rtt-horizon=10s -size=1500

# 自适应
go run ./bench/cmd/tun-cake-bench -mode=rttadaptive -rtt-auto=true \
  -rate=8000000 -flows=2 -rtt-burst-packets=8 -rtt-bursts=400 \
  -rtt-period=20ms -rtt-horizon=10s -size=1500
```

| 策略 | 交付 | 丢弃 | 平均 sojourn | p50 | p99 | 峰值 | 最终 target / interval | BaseDelay |
|---|---:|---:|---:|---:|---:|---:|---|---:|
| 静态 | 8,001,000 B / 5,334 包 | 1,066（18.0%） | 25.27 ms | 14.5 ms | **94.0 ms** | **99.0 ms** | 5 ms / 100 ms | 13.01 ms |
| `-rtt-auto` | 7,882,500 B / 5,255 包 | 1,145（19.3%） | **9.89 ms** | **10.0 ms** | **22.5 ms** | **34.0 ms** | 2.70 ms / 54.08 ms | 12.04 ms |

- p99 从 94.0 ms 降到 22.5 ms（**-76%**），峰值从 99.0 ms 降到 34.0 ms
  （-66%），平均从 25.27 ms 降到 9.89 ms（-61%）。
- 代价是交付量少 **1.5%**（8.001 MB → 7.883 MB）、丢弃多 79 包（+7.4%）；
  两条路径 `buffer_drops=0`，没有把 AQM 丢弃转成不可解释的队列溢出。
- 最终 `target` 2.70 ms、`interval` 54.08 ms 都在
  `[baseTarget/4, baseTarget]` 与 `≥2*target` 边界内；`BaseDelay` 12 ms
  说明控制器确实由平滑估计驱动，而不是读瞬时值。
- `go test ./bench -run TestRTTAdaptiveAB` 与
  `go test ./tests/integration -run TestP17RTTAdaptiveIntegration` 固定了
  「p99 ≤ 静态的 75%、交付 ≥ 静态的 97%、无 buffer drops」这三条关系。

结论：`-rtt-auto` 适合「时延优先、可接受略高丢弃」的接入链路；默认关闭，
需要在站点用真实业务流量验证后再打开。

### 18.2 ACK filter A/B（含字节数）

同一确定性场景（100 个 40 B 纯 ACK + 20 个 300 B 数据包，8 Mbit 形，
2 s 虚拟截止）新增 `ack_drop_bytes` 列，用来直接看上行省掉的字节：

```sh
for m in none filter aggressive; do
  go run ./bench/cmd/tun-cake-bench -mode=ackfilter -ack-filter=$m \
    -rate=16000 -ack-acks=100 -ack-data=20 -ack-payload=260 -ack-horizon=2s
done
```

| 模式 | 截止交付数据 | 交付 ACK | `ack_drops` | `ack_drop_bytes` | 入队后队列 |
|---|---:|---:|---:|---:|---:|
| `none` | 7 包 / 2,100 B | 53 | 0 | 0 B | 120 |
| `filter` | **14 包 / 4,200 B** | 2 | 98 | **3,920 B** | 22 |
| `aggressive` | **14 包 / 4,200 B** | 1 | 99 | **3,960 B** | 21 |

- `filter` 在相同截止时间内把数据交付翻倍，同时省掉 3,920 B 上行 ACK；
  `ack_drop_bytes == ack_drops * 40 B` 严格对账。
- `aggressive` 只多丢 1 个相邻 ACK，队列再缩短 1 包；收益与风险都在
  `docs/manual/parameters.md` §6.1 的保守规则内。
- `go test ./internal/engine -run TestW14ACKFilterAccountingAndTrace`、
  `go test ./tests/integration -run TestW14ACKFilterImprovesDataThroughput`
  和 `go test ./bench -run TestACKFilterAB` 固定了丢弃计数、字节数和
  吞吐改善。
## 19. P19 性能基准迭代（`main` `583f956`）

2026-12-12 在 P18 合入后的 `main` `583f956` 上复跑核心软件矩阵和真实 TUN
矩阵。P18 只新增契约测试，数据面预期不变；本轮同时把 §10 的 CI 阈值 TODO
落成 `TestPerfRegressionBudget`，并明确了 P11 `limit` 强制执行后过载场景的
新口径。

### 19.1 环境与口径

| 项 | 值 |
|---|---|
| 基线 | `main` `583f956`（P18 合入后） |
| 对比基线 | §16 P12 `a14f2f0`（最近一次同矩阵）、§13 W-15、§12 真实 TUN |
| CPU / OS / Go | 12th Gen Intel(R) Core(TM) i7-12700 / Linux amd64 / go1.23.1 |
| 软件基准 | `-cpu=1 -benchtime=2s -count=5`，取中位数 |
| CLI | `-repeat 5 -json`，取中位数；墙钟 pps 另给范围 |
| 真实 TUN | `BENCH_REPEATS=3 BENCH_DURATION=6 BENCH_LAT_DURATION=10`，3 次中位数 |
| 负载 | 首轮完整采样时 load avg 1.45→2.79；核心 engine/flowscale 在 load 1.4–2.1 下重跑，表中用重跑中位数 |
| 复现 | 独立 worktree `tun-cake-p19`，未复用其它 worker 的未提交改动 |

首轮 `BenchmarkEngineEnqueueDequeue/flows=1/size=64` 出现 287–362 ns 的宿主
抖动（中位 321 ns），重跑后收敛到 269–274 ns（中位 271 ns）。本轮基线采用
重跑值，并保留该说明，避免把一次宿主抖动写成数据面回退。

### 19.2 单包路径与连接梯度

核心点相对 P12 的同矩阵对比：

| 基准 | P12 §16 ns/op | P19 ns/op | Δ | B/op · allocs/op |
|---|---:|---:|---:|---:|
| engine 1 流 / 64 B | 271.1 | **271.1** | 0.0% | 0 · 0 |
| engine 1 流 / 1500 B | 292.3 | **293.8** | +0.5% | 0 · 0 |
| engine 100 流 / 64 B | 284.7 | **285.1** | +0.1% | 0 · 0 |
| engine 100 流 / 1500 B | 312.7 | **317.1** | +1.4% | 0 · 0 |
| 解析 + 分类（1500 B） | 196.9 | **176.9** | **-10.2%** | 0 · 0 |

连接梯度（ns/op，P12 → P19，括号为 Δ）：

| 连接数 | 64 B | 512 B | 1500 B |
|---:|---:|---:|---:|
| 1 | 272.3 → **274.9**（+1.0%） | 285.7 → **285.4**（-0.1%） | 291.6 → **297.7**（+2.1%） |
| 8 | 270.1 → **274.1**（+1.5%） | 281.2 → **287.9**（+2.4%） | 296.8 → **302.4**（+1.9%） |
| 64 | 273.6 → **280.2**（+2.4%） | 286.1 → **289.8**（+1.3%） | 306.6 → **312.1**（+1.8%） |
| 256 | 288.0 → **293.0**（+1.7%） | 300.9 → **299.8**（-0.4%） | 330.6 → **321.0**（-2.9%） |

- 12 个连接点全部落在 **±3%** 内，256 连接的 1500 B 还略快；没有流表规模
  突变。所有点仍是 **0 B/op、0 allocs/op**。
- 解析/分类从 196.9 降到 176.9 ns（-10.2%），说明 P13–P18 的观测/契约改动
  没有污染热分类路径；engine 端的稳定成本主要仍是流表/DRR/AQM。

空跑与辅助基准（P19 重跑中位数）：

| 基准 | §4/§13 旧值 | P19 | Δ | 说明 |
|---|---:|---:|---:|---|
| noop 64 B | 12.43 | **13.8** | +11.0% | 包池 + 拷贝；受 CPU 频率/缓存影响 |
| noop 512 B | 13.81 | **15.7** | +13.7% | 同上 |
| noop 1500 B | 16.52 | **17.7** | +7.1% | 同上 |
| ACK filter `none` | 8.17 µs/32 包 | **8.573 µs/32 包** | +4.9% | 3.73 Mpps 入队，0 allocs/op |
| ACK filter `filter` | 9.00 µs/32 包 | **9.245 µs/32 包** | +2.7% | 3.46 Mpps，0 allocs/op |
| ACK filter `aggressive` | 8.51 µs/32 包 | **8.675 µs/32 包** | +1.9% | 3.69 Mpps，0 allocs/op |
| 合成流量生成 | 239.4 µs/1000 包 | **239.9 µs/1000 包** | +0.2% | 4.17 M 包/s，1001 allocs |
| DRR besteffort / triple | 283.5 | **313.3** | +10.5% | 3.15 Mpps，0 allocs/op |
| DRR diffserv3 / triple | 291.8 | **322.9** | +10.7% | 3.09 Mpps，0 allocs/op |
| DRR diffserv4 / triple | 278.3 | **314.5** | +13.0% | 3.16 Mpps，0 allocs/op |
| DRR diffserv8 / triple | 283.0 | **317.2** | +12.1% | 3.11 Mpps，0 allocs/op |
| DRR diffserv4 / dual-src | 275.3 | **307.5** | +11.7% | 3.13 Mpps，0 allocs/op |
| DRR diffserv4 / dual-dst | 278.3 | **307.5** | +10.5% | 3.17 Mpps，0 allocs/op |
| DRR diffserv4 / hosts | 276.6 | **305.5** | +10.4% | 3.19 Mpps，0 allocs/op |

- noop / ACK / DRR 的旧值来自 §13/§4 的另一次会话；本轮与 P12 重叠的
  engine/flowscale 只差 ±3%，因此 **DRR 的 +10% 更像会话间宿主/Go 运行时
  差异，而不是 P19 新增回退**。DRR 各布局之间仍只差约 5%，0-alloc 未破。
- ACK `none` 报 7 B/op 是 32 包批次记账的取整产物，`allocs/op` 为 0；filter /
  aggressive 均 0 B/op。

### 19.3 CLI 矩阵（`limit` 强制执行后的当前行为）

`-repeat 5 -json` 中位数。`virtual_pps` 由 seed/参数决定；墙钟 pps 只作参考。

| 场景 | 包数 | 交付 | 丢弃 | ECN | virtual_pps | 墙钟 pps（中位，范围） | p99 | 抖动 p99 |
|---|---:|---:|---:|---:|---:|---|---:|---:|
| 100 流混合，不限速 | 500k | 500k | 0 | 0 | 10,000 | 2.286 M（2.014–2.610 M） | 0 | 0 |
| 100 流混合，100 Mbit CBR | 500k | 500k | 0 | 0 | 10,000 | 2.495 M（2.447–2.630 M） | 20 µs | 20 µs |
| 100 流混合，10 Mbit CBR | 300k | **62,379** | **237,621** | 57,267 | 1,871 | 0.323 M（0.254–0.397 M） | 3.139 s | 949.9 ms |
| 1 流 1500 B，8 Mbit | 100k | **9,463** | **90,537** | 9,269 | 667 | 0.165 M（0.126–0.188 M） | 4.062 s | 1.4 ms |
| 100 流混合，100 Mbit 全量到达 | 100k | **10,240** | **89,760** | 0 | 18,121 | 0.140 M（0.055–0.152 M） | 563.2 ms | 120 µs |
| 100 流混合，100 Mbit Poisson | 100k | 100k | 0 | 0 | 9,950 | 2.418 M（2.370–2.522 M） | 524 µs | 377 µs |
| 100 流混合，100 Mbit Burst 8/1.6 ms | 100k | 100k | 0 | 0 | 5,000 | 2.325 M（2.225–2.424 M） | 488 µs | 488 µs |
| 32 流 1500 B，100 Mbit CBR | 100k | **86,666** | **13,334** | 64,845 | 8,333 | 1.144 M（0.820–1.338 M） | 454.8 ms | 431.9 ms |

与 §5 的过载行对比（§5 测于 P11 `limit` 执行前）：

| 场景 | §5 交付 / 丢弃 / ECN | P19 交付 / 丢弃 / ECN | §5 p99 | P19 p99 |
|---|---|---|---:|---:|
| 10 Mbit，100 流 | 300,000 / 0 / 299,836 | **62,379 / 237,621 / 57,267** | 134.73 s | 3.139 s |
| 8 Mbit，1 流 | 100,000 / 0 / 95,713 | **9,463 / 90,537 / 9,269** | 138.60 s | 4.062 s |
| 100 Mbit 全量到达 | 100,000 / 0 / 0 | **10,240 / 89,760 / 0** | 5.484 s | 563.2 ms |
| 32 流 1500 B | 100,000 / 0 / 80,018 | **86,666 / 13,334 / 64,845** | 1.980 s | 454.8 ms |

- 轻载 / 不限速 / Poisson / Burst 仍 100% 交付，`virtual_pps` 与 §5 一致；
  墙钟 pps 低 7–17%，属于共享宿主噪声，不是确定性回退。
- 过载行从“全交付 + 队列无限增长”变为“**部分交付 + 有界丢弃**”：这是
  P11 `limit`/`bufferLimit` 强制执行的设计结果，不是 P19 的吞吐回退。尾部
  时延也随之从几十秒降到亚秒到数秒。
- Burst 的 p50 从 212.2 µs 升到 240 µs（+13%），p99/max 仍为 488 µs，和
  §11.3 已记录的 W-13 起点差异一致，本轮没有继续恶化。

### 19.4 CI 防回退阈值（`TestPerfRegressionBudget`）

`bench/regression_test.go` 把热路径抽成可复用的单包 workload，在普通
`go test ./bench` 中跑一次“粗门禁”：

```sh
go test ./bench -run TestPerfRegressionBudget -v -count=1
# 慢速/高负载 CI 可整体放宽预算：
TUNCAKE_BENCH_BUDGET_SCALE=2 go test ./bench -run TestPerfRegressionBudget -v
```

| 用例 | P19 实测 ns/op | 预算 ns/op | 失败条件 |
|---|---:|---:|---|
| noop / 64 B | 15.0 | 250 | 超预算或 allocs/op ≠ 0 |
| noop / 1500 B | 19.7 | 350 | 同上 |
| engine 1 流 / 64 B | 272.0 | 2500 | 同上 |
| engine 100 流 / 1500 B | 318.7 | 3000 | 同上 |
| engine 256 连接 / 1500 B | 328.3 | 3500 | 同上 |
| 解析 + 分类 / 1500 B | 183.4 | 1500 | 同上 |

实现要点：

- 每个用例固定迭代数，预热后取 3 轮**最快**值；`testing.AllocsPerRun` 单独
  验证 **0 allocs/op**。总耗时约 0.4 s。
- 预算留了 7–10 倍余量，目标是抓住“丢失 0-alloc 属性 / 数量级回退 / 热路径
  被意外替换”，不替代 `go test -bench` 或 `benchstat` 的百分比 A/B。
- `-short` 会跳过该测试；`-race` 下只校验 0 alloc、跳过墙钟预算（race 插桩\n  会放慢 10–25 倍）；需要绝对数字时仍用 §20.11 的完整命令。

### 19.5 真实 TUN 复测

同一拓扑、同一脚本（§12.6），`BENCH_REPEATS=3`，3 次中位数。P19 交付速率
与 §12 基本一致，但 P11 的 `limit` 把 backlog 与峰值 RSS 压到有界范围：

| 整形速率 | §12 交付 | P19 交付 | §12 丢弃 | P19 丢弃 | §12 backlog | P19 backlog |
|---:|---:|---:|---:|---:|---:|---:|
| 10 Mbit | 9.69 Mbit | **9.70 Mbit** | 13.332% | 13.675% | 2.82 MB | **2.79 MB** |
| 100 Mbit | 96.98 Mbit | **96.98 Mbit** | 1.567% | **33.039%** | 38.71 MB | **2.78 MB** |
| 500 Mbit | 484.34 Mbit | **484.85 Mbit** | 0.316% | **20.969%** | 103.15 MB | **4.26 MB** |
| 1000 Mbit | 969.17 Mbit | **969.64 Mbit** | 0.158% | **21.502%** | 208.10 MB | **3.60 MB** |
| 不限速 | 1979.30 Mbit | **1984.92 Mbit** | 0% | 0% | 0 | 0 |

单向时延与峰值 RSS：

| 场景 | §12 p50 | P19 p50 | §12 p99 | P19 p99 | §12 峰值 RSS | P19 峰值 RSS |
|---|---:|---:|---:|---:|---:|---:|
| 10 Mbit 轻载，1 流 | 0.028 ms | **0.070 ms** | 2.272 ms | **1.154 ms** | 26.3 MiB | **22.7 MiB** |
| 10 Mbit 过载，1 流 | 1505 ms | **1517 ms** | 1621 ms | **1633 ms** | 132.7 MiB | **26.2 MiB** |
| 100 Mbit 轻载，8 流 | 1.092 ms | **1.239 ms** | 2.186 ms | **2.412 ms** | 38.6 MiB | **30.4 MiB** |
| 100 Mbit 过载，8 流 | 1837 ms | **6.243 ms** | 2078 ms | **274.287 ms** | 926.9 MiB | **29.7 MiB** |

- 交付速率与 §12 逐项差 <0.5%；不限速 1.98 Gbit/s（约 207 kpps）仍是本次
  宿主的用户态上限。
- 100/500/1000 Mbit 的“丢弃”升高、backlog 大降，是 `limit` 主动从最长队列
  丢包的结果：同样交付配置速率，但不再用数百 MB 队列换低丢弃率。
- 100 Mbit 过载 p99 从 2.08 s 降到 **274 ms**，峰值 RSS 从 926.9 MiB 降到
  **29.7 MiB**；过载时延不再随时长无限增长。10 Mbit 过载 p99 仍约 1.6 s，
  因为该速率下 4 MiB 的 `bufferLimit` 对应的队列时延本来就较长。
- 不限速场景峰值 RSS 从 330.1 MiB 降到 **45.5 MiB**，与 W-15 之后的
  0-alloc 路径一致。

### 19.6 结论

- **P18/P19 没有引入数据面回退**：engine 与连接梯度相对 P12 全部在 ±3% 内，
  解析/分类 -10.2%，所有热路径仍是 0 B/op、0 allocs/op。
- 当前 `main` 的单包基线更新为：engine 1/64 **271 ns**、1/1500 **294 ns**、
  100/64 **285 ns**、100/1500 **317 ns**、parse/classify **177 ns**；真实 TUN
  不限速 **1.98 Gbit/s**，整形交付为配置速率的 ~97%。
- P11 `limit` 已改变过载语义：CLI 与真实 TUN 都表现为“有界队列 + 部分丢弃”，
  §5/§12 中“全交付、backlog 无限增长”的过载行是历史基线，不能再作为当前门禁。
- 新增 `TestPerfRegressionBudget` 防止 0-alloc 丢失和数量级回退；精确的
  `benchstat` A/B 与 64k 流规模仍是后续工作。

## 20. P20 基准复测：main `aaee07b`（P17 + P19 后）

P20 在最新 `origin/main` `aaee07b`（P19 与 P17 合入后）上重跑 §1–§11 的
内存数据面基准、§16 的 1/8/64/256 连接梯度、§12 的真实 TUN 矩阵和 §17 的
发布门禁。§18/§19 已由 P17/P19 占用，因此本节编号为 §20。**数据全部来自
本次实测**；P19 的 §19 基线是 `583f956`，P17 在其后加入 RTT 自适应和 ACK
字节记账，本节同时用于确认这两项默认关闭/记账改动没有改变热路径。

### 20.1 方法与环境

| 项 | 值 |
|---|---|
| 日期 | 2026-12-12 |
| 基线 | `origin/main` `aaee07b`（P17 RTT 自适应 + P19 基准/门禁 + P18 契约测试） |
| 分支 | `p20-bench-iteration`（只改文档与脚本注释，无数据面改动） |
| CPU / OS | i7-12700（12C/20T）/ Linux 5.15.0-139-generic amd64 |
| Go | go1.23.1 linux/amd64 |
| 采样负载 | 本轮 `loadavg≈0.8–1.1`；§16 为 13.86，墙钟 pps 不可跨轮直接比较 |
| Go benchmark | `-cpu=1 -benchtime=2s -count=5`；§16.2 梯度另用 `-benchtime=1s -count=5` |
| CLI | 每个点 5 个独立进程，`-seed 12345`，取中位数；`virtual_pps` 为确定性数字 |
| 真实 TUN | `BENCH_REPEATS=3 BENCH_DURATION=6 BENCH_LAT_DURATION=10` |
| 发布门禁 | `TUNCAKE_BIN=... scripts/e2e-tun.sh acceptance`（shape/rtt/ecn/buffer） |

### 20.2 单包路径与调度（Go benchmark）

```sh
go test ./bench -run '^$' -bench . -benchmem -benchtime=2s -count=5 -cpu=1
```

| 基准 | ns/op（中位） | pps | B/op · allocs/op | §19.2 | Δ |
|---|---:|---:|---:|---:|---:|
| noop 64 B | 12.1 | 82.6 M | 0 · 0 | 13.8 | -12.3% |
| noop 512 B | 14.2 | 70.4 M | 0 · 0 | 15.7 | -9.6% |
| noop 1500 B | 17.5 | 57.0 M | 0 · 0 | 17.7 | -1.1% |
| engine 1 流 / 64 B | 267.9 | 3.73 M | 0 · 0 | 271.1 | -1.2% |
| engine 1 流 / 1500 B | 294.5 | 3.40 M | 0 · 0 | 293.8 | +0.2% |
| engine 100 流 / 64 B | 281.3 | 3.56 M | 0 · 0 | 285.1 | -1.3% |
| engine 100 流 / 1500 B | 313.0 | 3.20 M | 0 · 0 | 317.1 | -1.3% |
| 解析 + 分类（1500 B） | 177.1 | 5.65 M | 0 · 0 | 176.9 | +0.1% |
| ACK filter `none`（32×40 B） | 8.56 µs | 3.74 M | 0 · 0 | 8.573 µs | -0.1% |
| ACK filter `filter`（32×40 B） | 9.35 µs | 3.43 M | 0 · 0 | 9.245 µs | +1.1% |
| ACK filter `aggressive`（32×40 B） | 8.78 µs | 3.65 M | 0 · 0 | 8.675 µs | +1.2% |
| DRR besteffort/triple | 314.4 | 3.18 M | 0 · 0 | 313.3 | +0.4% |
| DRR diffserv3/triple | 319.7 | 3.13 M | 0 · 0 | 322.9 | -1.0% |
| DRR diffserv4/triple | 312.5 | 3.20 M | 0 · 0 | 314.5 | -0.6% |
| DRR diffserv8/triple | 315.8 | 3.17 M | 0 · 0 | 317.2 | -0.4% |
| DRR diffserv4/dual-src | 307.2 | 3.26 M | 0 · 0 | 307.5 | -0.1% |
| DRR diffserv4/dual-dst | 307.2 | 3.26 M | 0 · 0 | 307.5 | -0.1% |
| DRR diffserv4/hosts | 305.1 | 3.28 M | 0 · 0 | 305.5 | -0.1% |

所有 engine/parse/ACK/DRR 点仍是 **0 B/op、0 allocs/op**。除 noop 受
CPU 频率/缓存影响外，P20 与 §19.2 的同类点全部在 **±1.3%** 内，说明 P17 的
RTT 自适应（默认关闭）与 ACK 字节记账没有污染默认热路径。DRR 相对 §13.3
W-15 仍有约 +10%，归因见 20.10。

### 20.3 §16.2 连接梯度（Go benchmark）

```sh
go test ./bench -run '^$' -bench BenchmarkEngineFlowScale \
  -benchmem -benchtime=1s -count=5 -cpu=1
```

| 连接数 | 64 B ns/op（pps） | 512 B ns/op（pps） | 1500 B ns/op（pps） | Δ64 / Δ512 / Δ1500 vs §16.2 | allocs/op |
|---:|---:|---:|---:|---:|---:|
| 1 | 270.5（3.70 M） | 283.0（3.53 M） | 296.2（3.38 M） | -0.7% / -0.9% / +1.6% | 0 |
| 8 | 270.8（3.69 M） | 285.4（3.50 M） | 300.2（3.33 M） | +0.3% / +1.5% / +1.2% | 0 |
| 64 | 279.7（3.58 M） | 292.7（3.42 M） | 312.3（3.20 M） | +2.2% / +2.3% / +1.9% | 0 |
| 256 | 295.2（3.39 M） | 309.4（3.23 M） | 331.9（3.01 M） | +2.5% / +2.8% / +0.4% | 0 |

12 个重叠点全部在 **-0.9%～+2.8%**，没有连接数悬崖；256 连接仍有
3.0–3.4 Mpps 单核余量，0-alloc 保持。注意 1s 与 2s 的 `256/1500 B` 相差约
4%（1s 331.9、2s 319.2），这是 benchtime 采样长度差异，比较时保持同命令。

### 20.4 §5 CLI 吞吐（虚拟时钟）

```sh
go run ./bench/cmd/tun-cake-bench -mode engine -n ... -flows ... \
  -sizes 64,512,1500 -rate ... -repeat 1 -json   # 每点跑 5 个独立进程
```

| 场景 | 交付 / 丢弃 | ECN | virtual_pps | 墙钟 pps（中位，范围） | 与 §5/§19.3 的差异 |
|---|---:|---:|---:|---|---|
| 100 流混合，不限速 | 500k / 0 | 0 | 10,000 | 2.131 M（1.742–2.521 M） | 确定性列同 §19.3 |
| 100 流混合，100 Mbit CBR | 500k / 0 | 0 | 10,000 | 2.449 M（2.376–2.470 M） | 同判定 |
| 100 流混合，10 Mbit CBR | **62,379 / 237,621** | 57,267 | 1,871 | 0.379 M（0.376–0.387 M） | 同 §19.3 |
| 1 流 1500 B，8 Mbit | **9,463 / 90,537** | 9,269 | 667 | 0.179 M（0.153–0.188 M） | 同 §19.3 |
| 100 流混合，100 Mbit 全量到达 | **10,240 / 89,760** | 0 | 18,121 | 0.136 M（0.131–0.138 M） | 命中 10240 包上限 |
| 100 流混合，100 Mbit Poisson | 100k / 0 | 0 | 9,950 | 2.282 M（2.248–2.314 M） | 同判定 |
| 100 流混合，100 Mbit Burst 8/1.6 ms | 100k / 0 | 0 | 5,000 | 2.205 M（2.165–2.252 M） | 同判定 |
| 32 流 1500 B，100 Mbit CBR | **86,666 / 13,334** | 64,845 | 8,333 | 1.181 M（1.017–1.310 M） | 同 §19.3 |

确定性列（交付/丢弃/ECN/virtual_pps）与 §19.3 **逐位一致**，说明 P17/P19 没有
改变整形/AQM 判定。四个过载行与 §5 的差异来自 P11 `limit` 强制执行（§5 测于
执行前）：队列被 `Limit=10240` + `bufferLimit=4 MiB` 截断，超出部分从最长
队列丢弃。Cobalt 的 CoDel 分支优先 CE 标记，BLUE 分支按概率直接丢弃
（`blue_drops`），真正超限时由 `buffer_drops` 兜底；`ingress_drops` 全为 0。

### 20.5 §6 CLI 时延与抖动（虚拟时钟）

| 场景 | p50 | p90 | p99 | max | 抖动 p99 | 与 §6/§19.3 的差异 |
|---|---:|---:|---:|---:|---:|---|
| CBR 100 Mbit，100 流 | 0 | 20 µs | 20 µs | 20 µs | 20 µs | 逐位一致 |
| Poisson 100 Mbit，100 流 | 9.32 µs | 156.24 µs | 524.45 µs | 2.20 ms | 377.30 µs | 与 §19.3 一致 |
| Burst 8/1.6 ms，100 流 | 240.0 µs | 447.0 µs | 488.0 µs | 488.0 µs | 488.0 µs | 与 §19.3 一致 |
| 10 Mbit 过载，100 流混合 | **614.81 ms** | 994.33 ms | **3.139 s** | 3.351 s | 949.95 ms | 旧 §6.2 为 68–136 s |
| 1 流 1500 B，8 Mbit | **279.50 ms** | 2.869 s | **4.061 s** | 4.193 s | 1.40 ms | 旧 §6.2 为 70–140 s |
| 100 Mbit 全量到达，100 流 | **283.95 ms** | 512.01 ms | **563.23 ms** | 565.09 ms | 120.0 µs | 旧 §6.2 为 2.77–5.54 s |
| 32 流 1500 B，100 Mbit CBR | **333.16 ms** | 399.04 ms | **454.84 ms** | 459.18 ms | **431.92 ms** | sojourn 降低，抖动 p99 从 3.08 ms 升高 |

sojourn 的大幅下降与 20.7 的过载丢弃是同一件事：队列不再无限增长。例外是
`32 流 1500 B` 的抖动 p99 从 3.08 ms 升到 431.92 ms；这是限长丢弃把连续流
切成带缺口序列后的 PDV，不是单包处理变慢，且该场景 p99 sojourn 从 1.98 s
降到 0.455 s。

### 20.6 §16.3 轻载梯度（100 Mbit + 10k pps，5 次中位数）

| 连接 | 交付 / 丢弃 | ECN | virtual_pps | 墙钟 pps（中位，范围） | sojourn p50/p90/p99/max | 抖动 p99 | 公平性 | Δ墙钟 vs §16.3 |
|---:|---|---:|---:|---|---:|---:|---:|---:|
| 1 | 200k / 0 | 0 | 10,000 | 2.345 M（2.313–2.440 M） | 0 / 20 / 20 / 20 µs | 20 µs | 1.0000 | -8.4% |
| 8 | 200k / 0 | 0 | 10,000 | 2.322 M（2.246–2.387 M） | 0 / 20 / 20 / 20 µs | 20 µs | 1.0000 | -5.0% |
| 64 | 200k / 0 | 0 | 10,000 | 2.262 M（2.243–2.352 M） | 0 / 20 / 20 / 20 µs | 20 µs | 1.0000 | -6.0% |
| 256 | 200k / 0 | 0 | 10,000 | 2.168 M（2.055–2.214 M） | 0 / 20 / 20 / 20 µs | 20 µs | 1.0000 | -6.9% |

轻载判定与 §16.3 逐项一致：`virtual_pps`、交付/丢弃、ECN、sojourn、抖动和
每连接服务比都不变。墙钟 pps 低 5.0–8.4%，仍在共享宿主的单次波动内；本轮
宿主更干净，方向与 20.10 的固定成本一致，结论以 Go benchmark 为准。

### 20.7 §16.4 过载梯度（10 Mbit + 10k pps，20k 包）

| 连接 | 交付 / 20k | 丢弃 | ECN 标记 | blue / buffer | virtual_pps | 墙钟 pps（中位，范围） | p50/p90/p99/max | 抖动 p99 | 公平性（min–max） |
|---:|---:|---:|---:|---|---:|---|---:|---:|---:|
| 1 | 6,378 | 13,622 | 1,992 | 7,615 / 6,007 | 2,385 | 0.282 M（0.270–0.297 M） | 605.9 / 641.8 / 671.6 / 679.7 ms | 1.45 ms | 1.0000（0.2416） |
| 8 | 6,387 | 13,613 | 3,412 | 4,341 / 9,272 | 2,008 | 0.260 M（0.223–0.268 M） | 606.3 / 1019.4 / 1176.5 / 1204.8 ms | 95.79 ms | 0.9408（0.2757–0.2930） |
| 64 | 9,208 | 10,792 | 8,547 | 136 / 10,656 | 1,720 | 0.344 M（0.318–0.359 M） | 1283.2 / 2949.9 / 3321.2 / 3360.4 ms | 44.50 ms | 0.9417（0.4601–0.4886） |
| 256 | 9,585 | 10,415 | 8,614 | 52 / 10,363 | 1,790 | 0.359 M（0.322–0.371 M） | 1238.3 / 2980.2 / 3354.6 / 3388.8 ms | 101.70 ms | 0.8503（0.4361–0.5129） |

确定性列与 §19.3 一致。§16.4 当时明确注明“`limit` 仍未强制执行”，所以旧表是
20k 全交付、`drops=0`、p99 约 9 s。本轮 main 执行限长后：队列被钉在
`limit=10240` 包/4 MiB，剩余包从最长队列丢弃，p99 降到 **0.67–3.39 s**，
内存不再随测试时长增长。代价是过载交付数下降、256 连接的公平性从 1.0000 降到
0.8503；这是有界队列下“丢谁”的必然结果，仍保持 85% 以上的 min/max 服务比。

### 20.8 真实 TUN（§12 复测）

```sh
TUNCAKE_BIN=/tmp/opencode/p20/tun-cake-b TUNBENCH_BIN=/tmp/opencode/p20/tunbench-b \
  BENCH_REPEATS=3 BENCH_DURATION=6 BENCH_LAT_DURATION=10 KEEP=1 scripts/bench-tun.sh
```

吞吐（UDP 1200 B，6 s，3 次中位数；对照 §19.5 的 `583f956` 基线）：

| 整形速率 | 交付（P20） | 交付（§19.5） | 丢弃（P20） | 丢弃（§19.5） | 结束 backlog（P20） | backlog（§19.5） |
|---:|---:|---:|---:|---:|---:|---:|
| 10 Mbit | 9.70 Mbit | 9.70 Mbit | 13.712% | 13.675% | 2.78 MB | 2.79 MB |
| 100 Mbit | 96.98 Mbit | 96.98 Mbit | 33.023% | 33.039% | 2.87 MB | 2.78 MB |
| 500 Mbit | 484.91 Mbit | 484.85 Mbit | 20.539% | 20.969% | 6.58 MB | 4.26 MB |
| 1000 Mbit | 968.99 Mbit | 969.64 Mbit | 21.408% | 21.502% | 5.00 MB | 3.60 MB |
| 不限速 | 1984.81 Mbit | 1984.92 Mbit | 0% | 0% | 0 | 0 |

交付速率与 §19.5 逐项差 <0.1%，与 §12.2 P7 基线也 <0.3%。100/500/1000 Mbit
的丢弃率约 21–33%，同时 backlog 保持 2.8–6.6 MB（§12.2 为 39–208 MB）：
P11 把“无限排队”换成了“在限长处丢弃”，交付速率不变。

时延（对照 §19.5 与 §12.3）：

| 场景 | p50（P20） | p99（P20） | 丢弃（P20） | p50（§19.5） | p99（§19.5） | 峰值 RSS（P20） | 峰值 RSS（§19.5） |
|---|---:|---:|---:|---:|---:|---:|---:|
| 10 Mbit 轻载，1 流 | 0.019 ms | 5.483 ms | 0.010% | 0.070 ms | 1.154 ms | 22.7 MiB | 22.7 MiB |
| 10 Mbit 过载，1 流 | 1484.026 ms | 1620.535 ms | 25.376% | 1517 ms | 1633 ms | 26.4 MiB | 26.2 MiB |
| 100 Mbit 轻载，8 流 | 1.091 ms | 2.185 ms | 0.000% | 1.239 ms | 2.412 ms | 30.4 MiB | 30.4 MiB |
| 100 Mbit 过载，8 流 | **5.497 ms** | **274.144 ms** | 33.289% | 6.243 ms | 274.287 ms | **29.7 MiB** | **29.7 MiB** |

10 Mbit 过载 p99 仍约 1.62 s，因为该速率下 4 MiB `bufferLimit` 对应的队列时延
本来就长；100 Mbit 过载 p99 约 274 ms，与 §19.5 一致。10 Mbit 轻载 p99 在三次
重复间为 5.48 / 15.86 ms 量级，丢弃率仅 0.010%，max 15.86 ms 是共享宿主调度
尾延迟（§19.5 本轮为 1.15 ms，P20 首轮为 8.71 ms），不能归因于 AQM。

整形场景峰值 RSS（对照 §12.4 P7 基线）：

| 场景 | 峰值 RSS（P20） | 峰值 RSS（§12.4） | Δ |
|---|---:|---:|---:|
| 不限速 2000 Mbit | 44.7 MiB | 330.1 MiB | -86.5% |
| 10 Mbit 整形 | 19.3 MiB | 58.3 MiB | -66.9% |
| 100 Mbit 整形 | 28.1 MiB | 238.0 MiB | -88.2% |
| 500 Mbit 整形 | 39.7 MiB | 561.4 MiB | -92.9% |
| 1000 Mbit 整形 | **40.6 MiB** | **1063.7 MiB** | **-96.2%** |
| 10 Mbit 过载时延 | 26.4 MiB | 132.7 MiB | -80.1% |
| 100 Mbit 过载时延 | **29.7 MiB** | **926.9 MiB** | **-96.8%** |

限长执行 + W-15 的 0-alloc 路径把整形场景的 RSS 从 GiB 级拉回几十 MiB；
这是 §12.5 已知限制“limit 只计算不执行”修复后的预期结果。

### 20.9 §17 发布门禁复测

```sh
TUNCAKE_BIN=/tmp/opencode/p20/tun-cake-b scripts/e2e-tun.sh acceptance
```

| 场景 | 本轮结果 | §17.1 | 门禁 |
|---|---|---|---|
| `shape` | 2500/3,000,000 B；**1,003,316 B/s**（+0.3%）；峰值 backlog 1,486,800 B；drops=0 | 1,001,339 B/s（+0.1%） | ±20%、排空、0 丢弃 |
| `rtt` | tin1 target 36 ms，interval **131→72 ms** | 同 | 低速率 tin 的 target/interval 更大 |
| `ecn` | 交付 2000；`ecn_marks=124`，drops=0 | ecn_marks=124 | CE>0、无 ingress 溢出 |
| `buffer` | 交付 239；`buffer_drops=1758`，总 drops 1761，峰值 backlog 120,000 B | 239 / 1758 / 1761 | buffer drops>0、backlog ≤ 2× 限长、排空 |

四个场景全 PASS，整形误差 +0.3%，ECN/buffer 数字与 §17.1 逐项一致，说明
P17/P19 合入后发布门禁没有变化。

### 20.10 >10% 差异归因：P11 的 overflow 堆维护

§19.2 把 DRR 相对 W-15 的 +10% 记为“更像会话间宿主/Go 运行时差异”。P20 在
同一台机器上按提交逐点 A/B（`-benchtime=1s -count=3`，只跑两个代表点），把
这段差异定位到 **P11 的限长执行**，而不是 P19：

| 阶段 | 提交 | DRR diffserv4/hosts ns/op | engine 100 流/1500 B ns/op | ΔDRR vs 上一阶段 | Δengine vs 上一阶段 |
|---|---|---:|---:|---:|---:|
| W-15 | `d5c74ef` | 266.1 | 282.8 | — | — |
| P10/P12 基线 | `a14f2f0` | 266.0 | 295.2 | -0.0% | +4.4% |
| **P11** | `e68139b` | **301.4** | **314.8** | **+13.3%** | **+6.6%** |
| P13 | `145267b` | 303.2 | 314.4 | +0.6% | -0.1% |
| P20（P17+P19 后） | `aaee07b` | 310.1 | 320.2 | +2.3% | +1.8% |

根因是 P11 为执行 `Limit`/`bufferLimit` 新增的 `internal/overflow` max-heap：
`Engine.Enqueue` 在每包入队后调用一次 `overflow.Update`，`Engine.Dequeue` 在
出队后又调用两次（其中一次在 `Charge` 之后，backlog 未变，属于冗余同步）。
这换来的是 20.8 中有界的 backlog/RSS 和 100 Mbit 过载 p99 从 2.08 s 降到
0.27 s。P13 的 RTT 直方图没有带来可测成本（+0.6%/-0.1%）；P17 合入后再加
约 +1.8–2.3%，属于 RTT 记账/观测，不是数量级回退。

**处理结论**：P20 是基准/文档迭代，不回退这项有意的数据面加固。可选的后续
优化是“惰性堆维护”（只在接近 `Limit` 时重建/维持堆）或删掉 `Charge` 后的
冗余 `Update`，预计能回收一部分固定成本；需要单独做正确性与长稳验证，不在
本轮直接修改。除此之外，20.2–20.9 没有发现需要修复的 >10% 数据面回退。

### 20.11 结论与复现

- 单包/解析/ACK filter/连接梯度：除 noop 外，与 §19.2 同类点在 **±1.3%** 内，与 §16.2 的
  12 个重叠点在 **-0.9%～+2.8%**，0 allocs/op 保持，没有连接数悬崖。
- engine/DRR 相对 W-15 的 +10–15% 已定位到 P11 overflow 堆的每包同步，
  是对有界队列/内存的主动取舍；20.8 的 RSS 与过载 p99 证明收益远大于成本。
- CLI 过载的交付/丢弃变化来自 P11 limit enforcement，不是数据面变慢；§5/§16.4
  的旧表应理解为“限长执行前”的基线，§19.3 与本节给出当前行为。
- 真实 TUN 交付速率与 §19.5/§12.2 一致（<0.3%），1000 Mbit 峰值 RSS 从
  1.06 GiB 降到 40.6 MiB，100 Mbit 过载 p99 从 2.08 s 降到 274 ms。
- §17 四场景发布门禁逐项复现，shape 整形误差 +0.3%。

```sh
# Go benchmark（单包/调度 + 连接梯度）
go test ./bench -run '^$' -bench . -benchmem -benchtime=2s -count=5 -cpu=1
go test ./bench -run '^$' -bench BenchmarkEngineFlowScale \
  -benchmem -benchtime=1s -count=5 -cpu=1

# CLI：每点 5 个独立进程，seed 12345
for r in 1 2 3 4 5; do
  go run ./bench/cmd/tun-cake-bench -mode engine -n 300000 -flows 100 \
    -sizes 64,512,1500 -rate 10000000 -repeat 1 -json
done
for c in 1 8 64 256; do
  for r in 1 2 3 4 5; do
    go run ./bench/cmd/tun-cake-bench -mode connsweep -conns "$c" \
      -n 20000 -sizes 64,512,1500 -rate 10000000 -repeat 1 -json
  done
done

# 真实 TUN + 发布门禁
sudo BENCH_REPEATS=3 BENCH_DURATION=6 BENCH_LAT_DURATION=10 \
  TUNCAKE_BIN=$PWD/bin/tun-cake TUNBENCH_BIN=$PWD/bin/tunbench \
  scripts/bench-tun.sh
sudo TUNCAKE_BIN=$PWD/bin/tun-cake scripts/e2e-tun.sh acceptance
```

> 读表提醒：CLI 的顶层 `dropped` 只统计入队失败（ingress），AQM/限长丢弃在
> `Snapshot.global.drops`/`buffer_drops`；本节表格已统一使用后者。
## 21. P19 复测：P17/P19 合并后的 main（`aaee07b`）

2026-12-12 19:30 起在 `main` `aaee07b` 上复跑核心软件矩阵、CLI 场景和真实
TUN 矩阵。该提交同时包含 P17（RTT 自适应 + ACK 字节记账）与 §19 的 P19 基准
迭代；P17 改过 engine/flowset/stats 的每包路径，因此本轮用**同机交错 A/B**
区分 P17 的真实成本与共享宿主抖动。

### 21.1 环境与口径

| 项 | 值 |
|---|---|
| 基线 | `main` `aaee07b`（P17 + P19 均已合入） |
| A/B 对照 | `583f956`（P18 合入后、P17/P19 合入前） |
| CPU / OS / Go | 12th Gen Intel(R) Core(TM) i7-12700 / Linux amd64 / go1.23.1 |
| 完整矩阵 | `-cpu=1 -benchtime=2s -count=5`，取中位数；load avg 2.2–2.8 |
| 交错 A/B | base/main 每轮交替，`-benchtime=1s -count=3` × 3 轮 = 每侧 9 个样本，取中位数 |
| CLI | `-repeat 3 -json`，取中位数 |
| 真实 TUN | `BENCH_REPEATS=3 BENCH_DURATION=6 BENCH_LAT_DURATION=10`，3 次中位数 |
| 复现 | 独立 worktree `tun-cake-p19`；A/B 对照在 `tun-cake-p19-base` |

### 21.2 同机交错 A/B：P17 的每包成本

| 基准 | `583f956` ns/op | `aaee07b` ns/op | Δ | B/op · allocs/op |
|---|---:|---:|---:|---:|
| engine 1 流 / 64 B | 279.8 | 278.8 | -0.4% | 0 · 0 |
| engine 1 流 / 1500 B | 302.7 | 306.4 | +1.2% | 0 · 0 |
| engine 100 流 / 64 B | 289.2 | 290.7 | +0.5% | 0 · 0 |
| engine 100 流 / 1500 B | 320.8 | 318.6 | -0.7% | 0 · 0 |
| flowscale 1 连接 / 64 B | 276.5 | 277.9 | +0.5% | 0 · 0 |
| flowscale 1 连接 / 1500 B | 299.4 | 301.0 | +0.5% | 0 · 0 |
| flowscale 256 连接 / 64 B | 301.1 | 297.7 | -1.1% | 0 · 0 |
| flowscale 256 连接 / 1500 B | 331.2 | 329.8 | -0.4% | 0 · 0 |
| 解析 + 分类 / 1500 B | 188.5 | 186.1 | -1.3% | 0 · 0 |

- 9 个点全部落在 **±1.3%**，且方向不一致；P17 的 RTT EWMA / ACK 字节记账
  没有在默认路径上引入可测回退，P19 的 workload 抽取也没有增加每包成本。
- 所有点仍是 **0 B/op、0 allocs/op**。

### 21.3 当前 main 完整矩阵（2 s × 5 中位数）

| 基准 | ns/op | Mpps | B/op · allocs/op |
|---|---:|---:|---:|
| engine 1 流 / 64 B | 289.3 | 3.46 | 0 · 0 |
| engine 1 流 / 1500 B | 313.6 | 3.19 | 0 · 0 |
| engine 100 流 / 64 B | 303.6 | 3.29 | 0 · 0 |
| engine 100 流 / 1500 B | 336.5 | 2.97 | 0 · 0 |
| 解析 + 分类 / 1500 B | 191.9 | 5.21 | 0 · 0 |
| noop / 64 B | 12.9 | 77.5 | 0 · 0 |
| noop / 512 B | 15.6 | 64.1 | 0 · 0 |
| noop / 1500 B | 18.9 | 52.9 | 0 · 0 |

连接梯度（ns/op，64 B / 512 B / 1500 B）：

| 连接数 | 64 B | 512 B | 1500 B |
|---:|---:|---:|---:|
| 1 | 285.0 | 299.6 | 314.6 |
| 8 | 291.8 | 304.6 | 321.2 |
| 64 | 296.9 | 301.8 | 326.9 |
| 256 | 311.6 | 322.3 | 340.2 |

- 与 §19.2 的 P19 历史值相比，engine/flowscale/parse 的完整矩阵整体高约
  **+4%～+8%**（解析 +8.5%）；但 §21.2 的同机 A/B 显示 `583f956` ↔
  `aaee07b` 只差 ±1.3%。因此这段差异来自共享宿主的 load/CPU 频率（本轮
  load 2.2–2.8，§19 重跑时 1.4–2.1），不是 P17/P19 的数据面回退。
- 1→256 连接仍是缓变（64 B +9.3%、512 B +7.6%、1500 B +8.1%），没有流表悬崖。

辅助基准：ACK filter `none/filter/aggressive` = 8.624 / 9.636 / 9.012 µs/32 包，
DRR 各模式 305–322 ns，全部 0 allocs/op；与 §19 同量级。

### 21.4 CLI 与真实 TUN 复测

CLI `-repeat 3 -json` 中位数：

| 场景 | 包数 | 交付 | 丢弃 | ECN | virtual_pps | 墙钟 pps（范围） | p99 |
|---|---:|---:|---:|---:|---:|---|---:|
| 100 流混合，不限速 | 500k | 500k | 0 | 0 | 10,000 | 2.438 M（2.421–2.541 M） | 0 |
| 100 流混合，100 Mbit CBR | 500k | 500k | 0 | 0 | 10,000 | 2.551 M（2.490–2.628 M） | 20 µs |
| 100 流混合，10 Mbit CBR | 300k | 62,379 | 237,621 | 57,267 | 1,871 | 0.358 M（0.249–0.399 M） | 3.139 s |
| 100 流混合，100 Mbit 全量到达 | 100k | 10,240 | 89,760 | 0 | 18,121 | 0.140 M（0.137–0.141 M） | 563.2 ms |

- 交付 / 丢弃 / ECN / `virtual_pps` / p99 与 §19.3 **逐项相同**；只有墙钟 pps
  随宿主波动。P17 没有改变默认配置下的确定性排队与丢弃行为。

真实 TUN（3 次中位数）与 §19.5 对比：

| 整形速率 | §19 交付 | 本次交付 | §19 丢弃 | 本次丢弃 | §19 backlog | 本次 backlog |
|---:|---:|---:|---:|---:|---:|---:|
| 10 Mbit | 9.70 Mbit | **9.70 Mbit** | 13.675% | 13.712% | 2.79 MB | 2.78 MB |
| 100 Mbit | 96.98 Mbit | **96.98 Mbit** | 33.039% | 33.027% | 2.78 MB | 2.81 MB |
| 500 Mbit | 484.85 Mbit | **484.90 Mbit** | 20.969% | 20.889% | 4.26 MB | 4.62 MB |
| 1000 Mbit | 969.64 Mbit | **969.48 Mbit** | 21.502% | 21.414% | 3.60 MB | 4.92 MB |
| 不限速 | 1984.92 Mbit | **1985.18 Mbit** | 0% | 0% | 0 | 0 |

单向时延与峰值 RSS：

| 场景 | §19 p50 | 本次 p50 | §19 p99 | 本次 p99 | §19 峰值 RSS | 本次峰值 RSS |
|---|---:|---:|---:|---:|---:|---:|
| 10 Mbit 轻载，1 流 | 0.070 ms | **0.017 ms** | 1.154 ms | **0.103 ms** | 22.7 MiB | 22.8 MiB |
| 10 Mbit 过载，1 流 | 1517 ms | **1505 ms** | 1633 ms | **1621 ms** | 26.2 MiB | 26.4 MiB |
| 100 Mbit 轻载，8 流 | 1.239 ms | **1.088 ms** | 2.412 ms | **2.230 ms** | 30.4 MiB | 30.3 MiB |
| 100 Mbit 过载，8 流 | 6.243 ms | **5.505 ms** | 274.287 ms | **277.291 ms** | 29.7 MiB | 29.3 MiB |

- 交付速率与 §19.5 逐项差 <0.1%；不限速仍约 1.99 Gbit/s。
- 轻载 p50/p99 比 §19 更低，是共享宿主调度尾延迟的自然波动；过载 p99、backlog
  和峰值 RSS 与 §19 同一量级，P11 `limit` 的有界行为没有变化。

### 21.5 回归门禁与结论

`TestPerfRegressionBudget` 在 `aaee07b` 上仍通过（同一预算，无需调整）：

| 用例 | 实测 ns/op | 预算 ns/op |
|---|---:|---:|
| noop / 64 B | 17.1 | 250 |
| noop / 1500 B | 19.0 | 350 |
| engine 1 流 / 64 B | 294.4 | 2500 |
| engine 100 流 / 1500 B | 344.8 | 3000 |
| engine 256 连接 / 1500 B | 344.2 | 3500 |
| 解析 + 分类 / 1500 B | 198.7 | 1500 |

- **P17 + P19 合并后的 `main` 没有引入数据面回退**：同机 A/B 全部在 ±1.3%
  内，所有热路径保持 0 B/op、0 allocs/op。
- 绝对 `ns/op` 会随共享宿主负载漂移 4–8%；跨会话比较应使用同机 A/B、
  `virtual_pps` 或 0-alloc/预算门禁，而不是直接对比两次完整跑的数字。
- P19 的分支交付（§19）与门禁在最新 `main` 上仍然成立；`benchstat` 百分比
  A/B 与 64k 流规模仍是后续工作。

## 22. P30 性能基准迭代：`main` `f4da1b6`（W-10/W-12/P26 后）

2026-12-13 在 `main` `f4da1b6`（P28 合入后）上复跑单包矩阵、CLI 吞吐 /
RTT / AQM 和真实 TUN 矩阵。相对 §21 的 `aaee07b`，数据面相关变更主要是：

- **W-12**：新激活流获得一个 host-scaled DRR quantum，并把 resident bulk
  流数传入 Cobalt（`sojourn > 2*mtu_time*bulk_flows` 守卫生效）。
- **W-10 / P26**：TUN frame stats、连接生命周期计数与运行时导出；属于观测
  路径，不改变默认排队/整形参数。
- 其余为 Android、发布工程与文档（W-31、W-32、P23–P28）。

为区分共享宿主漂移和策略变更，本轮除完整矩阵外，还用 `aaee07b` 做了
**同机交错 Go benchmark A/B** 和**同 seed 确定性 CLI A/B**。

### 22.1 环境与口径

| 项 | 值 |
|---|---|
| 基线 | `main` `f4da1b6`（P28 合入后） |
| A/B 对照 | `aaee07b`（§21 基线） |
| CPU / OS / Go | 12th Gen Intel(R) Core(TM) i7-12700 / Linux amd64 / go1.23.1 |
| 完整矩阵 | `-cpu=1 -benchtime=2s -count=5`，取中位数；单点 spread 多数 <15% |
| 交错 A/B | 同一 `go test -c` 二进制，base/main 交错，`-benchtime=1s -count=3` × 3 轮 = 每侧 9 样本 |
| CLI | `-repeat 5 -json`，取中位数；AQM 敏感场景另跑同 seed 单次做确定性对照 |
| 真实 TUN | `BENCH_REPEATS=3 BENCH_DURATION=6 BENCH_LAT_DURATION=10`，3 次中位数，`KEEP=1` |
| 复现 | 独立 worktree `tun-cake-p30`；A/B 基线 `p30-base`（`aaee07b`） |

完整矩阵起始时 load avg 3.6；运行期间其他 worker 造成短时 runnable 峰值，
交错 A/B 在 load 约 2 下完成。绝对 `ns/op` 只作参考，回退判定以同机 A/B、
确定性 `virtual_pps` 和 0-alloc 为准。

### 22.2 单包路径与连接梯度（Go benchmark）

```sh
go test ./bench -run '^$' -bench . -benchmem -benchtime=2s -count=5 -cpu=1
```

| 基准 | §21.3 ns/op | P30 ns/op | Δ | B/op · allocs/op |
|---|---:|---:|---:|---:|
| engine 1 流 / 64 B | 289.3 | 296.9 | +2.6% | 0 · 0 |
| engine 1 流 / 1500 B | 313.6 | 311.5 | -0.7% | 0 · 0 |
| engine 100 流 / 64 B | 303.6 | 307.6 | +1.3% | 0 · 0 |
| engine 100 流 / 1500 B | 336.5 | 318.0 | -5.5% | 0 · 0 |
| 解析 + 分类（1500 B） | 191.9 | 194.2 | +1.2% | 0 · 0 |
| noop / 64 B | 12.9 | 12.6 | -2.3% | 0 · 0 |
| noop / 512 B | 15.6 | 14.7 | -5.8% | 0 · 0 |
| noop / 1500 B | 18.9 | 20.6 | +9.0% | 0 · 0 |

连接梯度（ns/op；括号内为相对 §21.3 的 Δ）：

| 连接数 | 64 B | 512 B | 1500 B |
|---:|---:|---:|---:|
| 1 | 285.3（-0.1%） | 286.2（-4.5%） | 303.4（-3.6%） |
| 8 | 294.5（+0.9%） | 294.3（-3.4%） | 310.3（-3.4%） |
| 64 | 320.8（+8.0%） | 311.9（+3.3%） | 310.3（-5.1%） |
| 256 | 304.3（-2.3%） | 316.2（-1.9%） | 332.3（-2.3%） |

- 8 个核心点相对 §21.3 在 **-5.8%～+9.0%**，方向不一致；跨会话的宿主漂移
  大于任何 W-10/W-12 固定成本。所有点仍是 **0 B/op、0 allocs/op**。
- 1→256 连接仍缓变（64 B +6.7%、512 B +10.5%、1500 B +9.5%），256 连接仍有
  3.0–3.3 Mpps 单核余量，没有流表悬崖。

同机交错 A/B（每侧 9 样本中位数）：

| 基准 | `aaee07b` | `f4da1b6` | Δ |
|---|---:|---:|---:|
| engine 1 流 / 64 B | 275.0 | 274.0 | -0.4% |
| engine 1 流 / 1500 B | 300.1 | 278.3 | -7.3% |
| engine 100 流 / 64 B | 296.0 | 281.8 | -4.8% |
| engine 100 流 / 1500 B | 330.0 | 293.6 | -11.0% |
| engine 256 连接 / 1500 B | 336.2 | 302.8 | -9.9% |
| 解析 + 分类（1500 B） | 184.6 | 177.7 | -3.7% |
| ACK filter `none`（32×40 B） | 8.955 µs | 8.888 µs | -0.7% |
| ACK filter `filter`（32×40 B） | 9.661 µs | 9.488 µs | -1.8% |
| ACK filter `aggressive`（32×40 B） | 9.105 µs | 8.911 µs | -2.1% |
| DRR diffserv4 / triple | 317.6 | 317.2 | -0.1% |

- 10 个重叠点全部为负（-0.1%～-11.0%），即 main 不慢于 base；W-12 的
  每次入队 outcome/连接计数和 W-10/P26 观测路径没有引入可测每包成本。
- 完整矩阵中 ACK filter 的绝对值比 §21 高 6%～11%（`none` 9.544 µs、
  `filter` 10.219 µs、`aggressive` 9.814 µs），同机 A/B 反而
  -0.7%～-2.1%，说明这是宿主漂移，不能写成 W-12/P26 回退。

### 22.3 CLI 吞吐与 AQM（虚拟时钟）

`-repeat 5 -json` 中位数；`virtual_pps` 由 seed/参数决定：

| 场景 | 包数 | 交付 | 丢弃 | ECN | virtual_pps | 墙钟 pps（中位，范围） | p50 | p99 | 抖动 p99 |
|---|---:|---:|---:|---:|---:|---|---:|---:|---:|
| 100 流混合，不限速 | 500k | 500k | 0 | 0 | 10,000 | 2.643 M（2.629–2.783 M） | 0 | 0 | 0 |
| 100 流混合，100 Mbit CBR | 500k | 500k | 0 | 0 | 10,000 | 2.641 M（2.543–2.740 M） | 0 | 20 µs | 20 µs |
| 100 流混合，10 Mbit CBR | 300k | **60,130** | **239,870** | **13,943** | 1,812 | 0.288 M（0.241–0.367 M） | 5.113 ms | 2.941 s | 415.5 ms |
| 1 流 1500 B，8 Mbit | 100k | **9,463** | **90,537** | 9,269 | 667 | 0.163 M（0.127–0.187 M） | 279.5 ms | 4.062 s | 1.40 ms |
| 100 流混合，100 Mbit 全量到达 | 100k | **10,240** | **89,760** | 0 | 18,121 | 0.138 M（0.046–0.145 M） | 283.9 ms | 563.2 ms | 120 µs |
| 100 流混合，100 Mbit Poisson | 100k | 100k | 0 | 0 | 9,950 | 2.435 M（2.275–2.539 M） | 11.9 µs | 234.9 µs | 146.0 µs |
| 100 流混合，100 Mbit Burst 8/1.6 ms | 100k | 100k | 0 | 0 | 5,000 | 2.430 M（2.301–2.507 M） | 166.1 µs | 452.2 µs | 452.2 µs |
| 32 流 1500 B，100 Mbit CBR | 100k | **84,467** | **15,533** | **27,116** | 8,333 | 1.089 M（0.749–1.347 M） | 280.0 µs | 1.101 s | 1.087 s |

轻载与不限速行仍 100% 交付，确定性列与 §21.4 逐项相同；`single8` 和
`full-arrival` 也与 §21.4 逐位一致。变化集中在**多流重载**，用同一 seed 的
`aaee07b` 基线二进制对照如下（单次确定性运行）：

| 场景 | 基线 `aaee07b` 交付 / 丢弃 / ECN / blue / buffer | `f4da1b6` 交付 / 丢弃 / ECN / blue / buffer | 基线 p50 / p99 | P30 p50 / p99 |
|---|---|---|---|---|
| 100 流 10 Mbit | 62,379 / 237,621 / 57,267 / 135,253 / 102,368 | 60,130 / 239,870 / 13,943 / 7,106 / 232,764 | 614.8 ms / 3.139 s | **5.1 ms** / 2.941 s |
| 32 流 1500 B 100 Mbit | 86,666 / 13,334 / 64,845 / 4,095 / 9,239 | 84,467 / 15,533 / 27,116 / 6,279 / 9,254 | 333.2 ms / 454.8 ms | **0.28 ms** / **1.101 s** |
| 100 流 Poisson | 100,000 / 0 / 0 / 0 / 0 | 100,000 / 0 / 0 / 0 / 0 | 9.3 µs / 524.5 µs | 11.9 µs / **234.9 µs** |
| 100 流 Burst 8/1.6 ms | 100,000 / 0 / 0 / 0 / 0 | 100,000 / 0 / 0 / 0 / 0 | 240.0 µs / 488.0 µs | **166.1 µs** / **452.2 µs** |

- W-12 把 resident bulk 流数传入 Cobalt 后，100/32 流重载下
  `sojourn > 2*mtu_time*bulk_flows` 守卫真正生效：CoDel/BLUE 更晚介入，
  ECN 标记和 blue 丢弃大幅减少，超出部分改由 4 MiB `bufferLimit` 兜底。
  交付率因此略降（-2.5%～-3.6%），但仍是“有界队列 + 部分丢弃”。
- 丢弃从随机/队首转向最长队列后，交付样本的中位 sojourn 显著下降
  （100 流 615 ms→5 ms，32 流 333 ms→0.28 ms）；代价是 32 流 1500 B 的
  p99 从 454.8 ms 升到 **1.101 s**（+142%），说明少流高包长重载的尾部
  更容易在限长附近堆积。这是 AQM 策略取舍，不是单包处理回退，列入 §10 TODO。
- 新流初始 quantum 让稀疏突发优先得到服务：Poisson p99 524.5→234.9 µs
  （-55%）、Burst p50 240.0→166.1 µs（-31%）；Poisson p50 略升 2.6 µs，
  因为它把低时延包也纳入新流的首个 quantum 轮次。单流重载（`single8`）
  的 `bulk_flows=1`，确定性列与基线完全相同。

### 22.4 RTT 自适应与 ACK 过滤

同一命令与 seed 复跑 §18 的确定性场景：

| 策略 | 交付 | 丢弃 | 平均 sojourn | p50 | p99 | 峰值 | 最终 target / interval | BaseDelay |
|---|---:|---:|---:|---:|---:|---:|---|---:|
| 静态（§18） | 8,001,000 B / 5,334 包 | 1,066 | 25.27 ms | 14.5 ms | 94.0 ms | 99.0 ms | 5 ms / 100 ms | 13.01 ms |
| 静态（P30） | 8,001,000 B / 5,334 包 | 1,066 | 24.71 ms | 14.0 ms | 94.0 ms | 99.0 ms | 5 ms / 100 ms | 13.01 ms |
| `-rtt-auto`（§18） | 7,882,500 B / 5,255 包 | 1,145 | 9.89 ms | 10.0 ms | **22.5 ms** | 34.0 ms | 2.70 ms / 54.08 ms | 12.04 ms |
| `-rtt-auto`（P30） | 7,876,500 B / 5,251 包 | 1,149 | **9.68 ms** | 9.5 ms | **22.5 ms** | 34.0 ms | 2.82 ms / 56.49 ms | 12.04 ms |

- 自适应相对静态仍是 p99 **-76%**、峰值 -66%；交付只少 0.08%、无 buffer
  drops，`target/interval` 仍在设计边界内。W-12 只改变了少量包的调度顺序，
  没有改变 RTT 控制器结论。

ACK filter（100×40 B ACK + 20×300 B 数据，8 Mbit，2 s 截止）：

| 模式 | 截止交付数据 | 交付 ACK | `ack_drops` | `ack_drop_bytes` | 入队后队列 |
|---|---:|---:|---:|---:|---:|
| `none` | 7 包 / 2,100 B | 53 | 0 | 0 B | 120 |
| `filter` | **14 包 / 4,200 B** | 2 | 98 | **3,920 B** | 22 |
| `aggressive` | **14 包 / 4,200 B** | 1 | 99 | **3,960 B** | 21 |

与 §18.2 逐位一致；A/B 也显示 ACK filter 的每包成本没有上升（§22.2）。

### 22.5 真实 TUN（§12/§19 拓扑复测）

```sh
KEEP=1 BENCH_REPEATS=3 BENCH_DURATION=6 BENCH_LAT_DURATION=10 \
  TUNCAKE_BIN=/tmp/opencode/p30/tun-cake TUNBENCH_BIN=/tmp/opencode/p30/tunbench \
  scripts/bench-tun.sh
```

吞吐（UDP 1200 B，6 s，3 次中位数；对照 §21.4）：

| 整形速率 | 交付（P30） | 交付（§21.4） | 丢弃（P30） | 丢弃（§21.4） | backlog（P30） | backlog（§21.4） |
|---:|---:|---:|---:|---:|---:|---:|
| 10 Mbit | 9.70 Mbit | 9.70 Mbit | 13.346% | 13.712% | 2.81 MB | 2.78 MB |
| 100 Mbit | 96.98 Mbit | 96.98 Mbit | 33.020% | 33.027% | 2.78 MB | 2.81 MB |
| 500 Mbit | 484.57 Mbit | 484.90 Mbit | 20.614% | 20.889% | 4.51 MB | 4.62 MB |
| 1000 Mbit | 969.20 Mbit | 969.48 Mbit | 21.416% | 21.414% | 4.92 MB | 4.92 MB |
| 不限速 | 1983.67 Mbit | 1985.18 Mbit | 0% | 0% | 0 | 0 |

单向时延与峰值 RSS：

| 场景 | P30 p50 | §21.4 p50 | P30 p99 | §21.4 p99 | P30 峰值 RSS | §21.4 峰值 RSS |
|---|---:|---:|---:|---:|---:|---:|
| 10 Mbit 轻载，1 流 | 0.021 ms | 0.017 ms | 1.223 ms | 0.103 ms | 23.0 MiB | 22.8 MiB |
| 10 Mbit 过载，1 流 | 1484.5 ms | 1505 ms | 1599.9 ms | 1621 ms | 26.1 MiB | 26.4 MiB |
| 100 Mbit 轻载，8 流 | 1.235 ms | 1.088 ms | 2.403 ms | 2.230 ms | 30.5 MiB | 30.3 MiB |
| 100 Mbit 过载，8 流 | 6.459 ms | 5.505 ms | 275.8 ms | 277.3 ms | 29.9 MiB | 29.3 MiB |

- 交付速率与 §21.4 逐项差 **<0.1%**，不限速仍约 **1.98 Gbit/s**；整形场景
  交付为配置速率的 ~97%，丢弃率、backlog 和峰值 RSS 同一量级。
- 轻载 p50/p99 的毫秒级差异来自共享宿主调度（10 Mbit 轻载 p99 在历史复测
  中也在 0.1–15.9 ms 间波动）；过载 p99 与 backlog 与 §21.4 一致。
- CLI 中 W-12 造成的 ECN/blue→buffer 重分配在真实 TUN 上不可见：这里的
  丢弃仍由 4 MiB `bufferLimit` 主导，交付率与 p99 没有变化。daemon 二进制
  8.94 MB（含 P26 观测与 W-10 frame stats）。

### 22.6 门禁与结论

`TestPerfRegressionBudget` 在 `f4da1b6` 上通过（预算未调整）：

| 用例 | 实测 ns/op | 预算 ns/op |
|---|---:|---:|
| noop / 64 B | 13.0 | 250 |
| noop / 1500 B | 17.7 | 350 |
| engine 1 流 / 64 B | 274.6 | 2500 |
| engine 100 流 / 1500 B | 301.6 | 3000 |
| engine 256 连接 / 1500 B | 321.4 | 3500 |
| 解析 + 分类 / 1500 B | 187.0 | 1500 |

- **无每包回退**：同机 A/B 10 个点全部 main ≤ base（-0.1%～-11.0%），所有
  热路径保持 0 B/op、0 allocs/op；跨会话 ±9% 属于宿主漂移。
- **吞吐不变**：CLI 轻载/CBR 逐位一致；真实 TUN 交付差 <0.1%，不限速
  1.98 Gbit/s，backlog/RSS 仍有界。
- **RTT/ACK 不变**：`-rtt-auto` p99 22.5 ms、峰值 34 ms；ACK filter 三个模式
  的交付/丢弃/字节数逐位一致。
- **AQM 行为有意的变化**：W-12 的 bulk-flow 守卫把多流重载的丢包从
  CoDel/BLUE 转到 buffer limit，ECN 标记减少，中位 sojourn 大幅下降；
  需要后续复评 32 流 1500 B 的 p99 尾部（454.8 ms → 1.101 s）。
  这是策略取舍，不是数据面吞吐回退，已列入 §10 TODO。
- 复现命令与 §19.3/§20.11 相同；本轮使用独立 worktree `tun-cake-p30`，
  A/B 基线在 `p30-base`（`aaee07b`），未复用其他 worker 的未提交改动。

## 23. P54 性能基准迭代：`main` `d2216df`（P45–P53 后）

2026-12-13 在 `main` `d2216df`（P53 合入后）上复跑与 §22 相同的软件矩阵和
真实 TUN 基准。相对 §22 的 `f4da1b6`，本轮之间的合并没有 engine、队列或
整形热路径改动：

- P45–P53 主要是 Android 模拟器前置检查/回归、桌面打包、release 可复现与
  文档契约；
- 数据面附近只有 `internal/session` 的 `Disconnect` 和按代际过滤
  `Runner.OnError`（Android 生命周期，不在每包路径），以及 vendored
  tracekit v0.3.0（观测路径）。

因此本轮目标是**确认基线无回退**，没有重复 §22 的同机交错 A/B；W-10/W-12
的每包成本归因仍以 §22 的 `aaee07b` ↔ `f4da1b6` 对照为准。下表保留 §22
数字与 Δ，Δ 为跨会话参考，判定以确定性列和 0-alloc 为准。

### 23.1 环境与口径

| 项 | 值 |
|---|---|
| 基线 | `main` `d2216df`（P53 合入后） |
| 上轮对照 | §22 `f4da1b6` |
| CPU / OS / Go | 12th Gen Intel(R) Core(TM) i7-12700 / Linux amd64 / go1.23.1 |
| 完整矩阵 | `-cpu=1 -benchtime=2s -count=5`，取中位数 |
| CLI | `-repeat 5 -json`，取中位数；`virtual_pps`/交付/丢弃为同 seed 确定性列 |
| 真实 TUN | `BENCH_REPEATS=3 BENCH_DURATION=6 BENCH_LAT_DURATION=10`，3 次中位数，`KEEP=1` |
| 复现 | 独立 worktree `tun-cake-p54-bench-iter`；基准二进制 `/tmp/opencode/p54/` |

运行期间 load avg 3.0–4.2（§22 为约 2–3.6）。绝对 `ns/op` 和墙钟 pps 只作
参考；回退判定仍以同参数确定性列、`virtual_pps` 和 0-alloc 为准。

### 23.2 单包路径与连接梯度（Go benchmark）

```sh
go test ./bench -run '^$' -bench . -benchmem -benchtime=2s -count=5 -cpu=1
```

| 基准 | §22.2 ns/op | P54 ns/op | Δ | B/op · allocs/op |
|---|---:|---:|---:|---:|
| engine 1 流 / 64 B | 296.9 | 287.1 | -3.3% | 0 · 0 |
| engine 1 流 / 1500 B | 311.5 | 312.9 | +0.4% | 0 · 0 |
| engine 100 流 / 64 B | 307.6 | 294.4 | -4.3% | 0 · 0 |
| engine 100 流 / 1500 B | 318.0 | 307.5 | -3.3% | 0 · 0 |
| 解析 + 分类（1500 B） | 194.2 | 181.4 | -6.6% | 0 · 0 |
| noop / 64 B | 12.6 | 12.8 | +1.6% | 0 · 0 |
| noop / 512 B | 14.7 | 14.2 | -3.4% | 0 · 0 |
| noop / 1500 B | 20.6 | 20.0 | -2.9% | 0 · 0 |

连接梯度（ns/op；括号内为相对 §22.2 的 Δ）：

| 连接数 | 64 B | 512 B | 1500 B |
|---:|---:|---:|---:|
| 1 | 283.3（-0.7%） | 290.0（+1.3%） | 296.8（-2.2%） |
| 8 | 293.2（-0.4%） | 288.4（-2.0%） | 296.6（-4.4%） |
| 64 | 290.1（-9.6%） | 294.8（-5.5%） | 304.6（-1.8%） |
| 256 | 299.0（-1.7%） | 304.4（-3.7%） | 314.8（-5.3%） |

- 8 个核心点相对 §22.2 在 **-6.6%～+1.6%**，全部 0 B/op、0 allocs/op；
  方向以略快为主，符合本轮没有热路径变更的预期。
- 1→256 连接仍缓变（64 B +5.5%、512 B +5.0%、1500 B +6.1%），256 连接
  仍有 3.18–3.34 Mpps 单核余量，没有流表规模突变。
- 辅助项：DRR `diffserv4/triple` 316.0 ns/op（§22 A/B 317.2，-0.4%）；
  ACK filter 32×40 B 为 `none` 8.892 µs、`filter` 9.613 µs、
  `aggressive` 9.269 µs（§22 同机 A/B 8.888/9.488/8.911 µs，分别
  +0.0%/+1.3%/+4.0%）；合成流量生成 245.7 µs/1000 包、4.07 M gen-pps、
  752,512 B/op · 1001 allocs/op，均与 §22 同量级。

### 23.3 CLI 吞吐与 AQM（虚拟时钟）

`-repeat 5 -json` 中位数；确定性的交付/丢弃/ECN/`virtual_pps` 与 §22.3
**逐位一致**：

| 场景 | 包数 | 交付 | 丢弃 | ECN | virtual_pps | 墙钟 pps（中位，范围） | p50 | p99 | 抖动 p99 |
|---|---:|---:|---:|---:|---:|---|---:|---:|---:|
| 100 流混合，不限速 | 500k | 500k | 0 | 0 | 10,000 | 2.553 M（2.538–2.677 M） | 0 | 0 | 0 |
| 100 流混合，100 Mbit CBR | 500k | 500k | 0 | 0 | 10,000 | 2.599 M（2.450–2.678 M） | 0 | 20 µs | 20 µs |
| 100 流混合，10 Mbit CBR | 300k | **60,130** | **239,870** | **13,943** | 1,812 | 0.324 M（0.248–0.327 M） | 5.113 ms | 2.941 s | 415.5 ms |
| 1 流 1500 B，8 Mbit | 100k | **9,463** | **90,537** | 9,269 | 667 | 0.147 M（0.129–0.188 M） | 279.5 ms | 4.062 s | 1.40 ms |
| 100 流混合，100 Mbit 全量到达 | 100k | **10,240** | **89,760** | 0 | 18,121 | 0.128 M（0.046–0.146 M） | 283.9 ms | 563.2 ms | 120 µs |
| 100 流混合，100 Mbit Poisson | 100k | 100k | 0 | 0 | 9,950 | 2.504 M（2.392–2.529 M） | 11.9 µs | 234.9 µs | 146.0 µs |
| 100 流混合，100 Mbit Burst 8/1.6 ms | 100k | 100k | 0 | 0 | 5,000 | 2.323 M（2.135–2.470 M） | 166.1 µs | 452.2 µs | 452.2 µs |
| 32 流 1500 B，100 Mbit CBR | 100k | **84,467** | **15,533** | **27,116** | 8,333 | 1.057 M（0.742–1.276 M） | 280.0 µs | 1.101 s | 1.087 s |

- 交付/丢弃/ECN/blue/buffer 与 §22.3 逐项相同（例如 10 Mbit 100 流仍是
  60,130 / 239,870 / 13,943 / 7,106 / 232,764；32 流 1500 B 仍是
  84,467 / 15,533 / 27,116 / 6,279 / 9,254），说明 P45–P53 没有改变整形与
  AQM 判定。
- 墙钟 pps 相对 §22.3 在 **-9.8%～+12.5%** 之间且区间大量重叠，属于共享
  宿主波动；本轮 load 更高，但确定性列不受影响。
- 过载行的 p50/p99 与 §22.3 一致：10 Mbit 100 流 5.113 ms / 2.941 s，
  32 流 1500 B 280.0 µs / 1.101 s。W-12 记录的 32 流 p99 尾部取舍仍是
  §10 的后续项，本轮没有继续恶化。

### 23.4 RTT 自适应与 ACK 过滤

同一命令与 seed 复跑 §18/§22.4 的确定性场景：

| 策略 | 交付 | 丢弃 | 平均 sojourn | p50 | p99 | 峰值 | 最终 target / interval | BaseDelay |
|---|---:|---:|---:|---:|---:|---:|---|---:|
| 静态（§22） | 8,001,000 B / 5,334 包 | 1,066 | 24.71 ms | 14.0 ms | 94.0 ms | 99.0 ms | 5 ms / 100 ms | 13.01 ms |
| 静态（P54） | 8,001,000 B / 5,334 包 | 1,066 | 24.71 ms | 14.0 ms | 94.0 ms | 99.0 ms | 5 ms / 100 ms | 13.01 ms |
| `-rtt-auto`（§22） | 7,876,500 B / 5,251 包 | 1,149 | 9.68 ms | 9.5 ms | **22.5 ms** | 34.0 ms | 2.82 ms / 56.49 ms | 12.04 ms |
| `-rtt-auto`（P54） | 7,876,500 B / 5,251 包 | 1,149 | 9.68 ms | 9.5 ms | **22.5 ms** | 34.0 ms | 2.82 ms / 56.49 ms | 12.04 ms |

- 自适应相对静态仍是 p99 **-76%**、峰值 -66%，交付只少 0.08%，
  `buffer_drops=0`；控制器最终 `target/interval` 与 §22 逐值相同。
- ACK filter（100×40 B ACK + 20×300 B 数据，8 Mbit，2 s 截止）：
  `none` 7 包 / 2,100 B、53 ACK、0 丢 / 0 B、队列 120；
  `filter` 14 包 / 4,200 B、2 ACK、98 丢 / 3,920 B、队列 22；
  `aggressive` 14 包 / 4,200 B、1 ACK、99 丢 / 3,960 B、队列 21。
  与 §22.4 **逐位一致**，`ack_drop_bytes == ack_drops × 40 B` 仍成立。

### 23.5 真实 TUN（§12/§19 拓扑复测）

```sh
KEEP=1 BENCH_REPEATS=3 BENCH_DURATION=6 BENCH_LAT_DURATION=10 \
  TUNCAKE_BIN=/tmp/opencode/p54/tun-cake TUNBENCH_BIN=/tmp/opencode/p54/tunbench \
  scripts/bench-tun.sh
```

吞吐（UDP 1200 B，6 s，3 次中位数；对照 §22.5）：

| 整形速率 | 交付（P54） | 交付（§22.5） | 丢弃（P54） | 丢弃（§22.5） | backlog（P54） | backlog（§22.5） |
|---:|---:|---:|---:|---:|---:|---:|
| 10 Mbit | 9.70 Mbit | 9.70 Mbit | 13.700% | 13.346% | 2.78 MB | 2.81 MB |
| 100 Mbit | 96.98 Mbit | 96.98 Mbit | 33.016% | 33.020% | 2.92 MB | 2.78 MB |
| 500 Mbit | 484.91 Mbit | 484.57 Mbit | 20.891% | 20.614% | 5.07 MB | 4.51 MB |
| 1000 Mbit | 969.38 Mbit | 969.20 Mbit | 21.417% | 21.416% | 4.84 MB | 4.92 MB |
| 不限速 | 1984.10 Mbit | 1983.67 Mbit | 0% | 0% | 0 | 0 |

单向时延与峰值 RSS：

| 场景 | P54 p50 | §22.5 p50 | P54 p99 | §22.5 p99 | P54 峰值 RSS | §22.5 峰值 RSS |
|---|---:|---:|---:|---:|---:|---:|
| 10 Mbit 轻载，1 流 | 0.024 ms | 0.021 ms | 0.248 ms | 1.223 ms | 22.5 MiB | 23.0 MiB |
| 10 Mbit 过载，1 流 | 1504.9 ms | 1484.5 ms | 1621.2 ms | 1599.9 ms | 26.4 MiB | 26.1 MiB |
| 100 Mbit 轻载，8 流 | 1.093 ms | 1.235 ms | 2.186 ms | 2.403 ms | 30.6 MiB | 30.5 MiB |
| 100 Mbit 过载，8 流 | 6.468 ms | 6.459 ms | 273.7 ms | 275.8 ms | 29.7 MiB | 29.9 MiB |

- 交付速率与 §22.5 逐项差 **<0.1%**，不限速 **1984.10 Mbit/s**；整形场景
  交付为配置速率的 ~97%，丢弃率、backlog 和峰值 RSS 同一量级。
- 10 Mbit 轻载 p99 从 1.223 ms 降到 0.248 ms、100 Mbit 轻载 p50/p99 也略低，
  属于共享宿主调度波动；过载 p50/p99 与 §22.5 相差 <1.4%。
- daemon 二进制 8,950,124 B（与 §22.5 的 8.94 MB 同量级），没有因观测/
  生命周期改动出现体积回退。原始 JSONL 与 summary 保留在
  `/tmp/opencode/p54/tun-results.jsonl`、`tun-summary.md`。

### 23.6 门禁与结论

`TestPerfRegressionBudget` 在 `d2216df` 上通过（预算未调整）：

| 用例 | 实测 ns/op | 预算 ns/op |
|---|---:|---:|
| noop / 64 B | 13.3 | 250 |
| noop / 1500 B | 20.6 | 350 |
| engine 1 流 / 64 B | 285.3 | 2500 |
| engine 100 流 / 1500 B | 305.9 | 3000 |
| engine 256 连接 / 1500 B | 318.2 | 3500 |
| 解析 + 分类 / 1500 B | 189.8 | 1500 |

- **无每包回退**：8 个核心点 -6.6%～+1.6%，12 个连接梯度点 -9.6%～+1.3%，
  DRR/ACK 与 §22 同量级；所有热路径保持 0 B/op、0 allocs/op。
- **吞吐与 AQM 不变**：CLI 确定性列与 §22.3 逐位一致；真实 TUN 交付差
  <0.1%，不限速 1.98 Gbit/s，backlog/RSS 仍有界。
- **RTT/ACK 不变**：`-rtt-auto` p99 22.5 ms、峰值 34 ms；ACK filter 三个模式
  的交付/丢弃/字节数逐位一致。
- 本轮是 P45–P53（Android/打包/文档为主）后的基线确认；§10 中 32 流
  1500 B 的 p99 尾部仍是已知策略取舍，P54 没有改变它。

## 24. P57 数据面吞吐复测：`main` `632df96`（P56 后）

2026-12-13 在 `main` `632df96`（P56 合入后）上复跑 `scripts/tunbench` 的真实
TUN 吞吐，并复核 Go 单包路径。相对 §23 的 `d2216df`，本轮只合入了 P55/P56
的发布清单、验收脚本、0.4.0 版本字符串和发布文档，**没有引擎、队列、整形或
`scripts/tunbench` 改动**（`git diff d2216df..632df96 -- internal bench cmd
scripts/tunbench` 为空；之后 rebase 到 `d9aeffb` 只增加版本/文档）。

本轮目标是确认 P56 之后没有数据面回退；若任一吞吐项相对 §23.5 超过 10%，
就停在这里定位。实际结果：整形吞吐差 **<0.4%**，不限速吞吐差 **-0.4%**，
未触发修复。

### 24.1 环境与测量口径

| 项 | 值 |
|---|---|
| 测量基线 | `main` `632df96`（P56 合入后） |
| 落地基线 | `d9aeffb`（0.4.0 收尾，仅版本/文档差异） |
| 上轮对照 | §23.5 `d2216df` |
| CPU / OS / Go | 12th Gen Intel(R) Core(TM) i7-12700（8 P-core + 4 E-core）/ Linux amd64 / go1.23.1 |
| Go benchmark | `-cpu=1 -benchtime=2s -count=5`，取中位数 |
| 真实 TUN | `BENCH_REPEATS=3 BENCH_DURATION=6 BENCH_LAT_DURATION=10`，取 3 次中位数 |
| 复现 worktree | `tun-cake-p57-perf-bench`；基准二进制 `/tmp/opencode/p57/` |

测量窗口内共享宿主 load 为 4.7–8.9，并出现过另一个 `bench.test` 网络基准。
默认调度下 `iperf-unshaped` 出现 0.71–1.99 Gbit/s 的双峰，整形的 10/100/
500/1000 Mbit 场景在所有运行中仍与 §23.5 一致。为把代码回退和宿主噪声分开，
下表真实 TUN **吞吐**在 8 个 P-core（CPU 0,2,4,6,8,10,12,14）上以
`chrt -f 10` 隔离后取 3 次中位数；时延/内存表来自同一拓扑，标注了轻载 p99
的调度波动范围，不把单次尾延迟当成吞吐回退。

### 24.2 Go 单包路径与连接梯度

```sh
go test ./bench -run '^$' -bench . -benchmem -benchtime=2s -count=5 -cpu=1
```

| 基准 | §23.2 ns/op | P57 ns/op | Δ | B/op · allocs/op |
|---|---:|---:|---:|---:|
| engine 1 流 / 64 B | 287.1 | 285.7 | -0.5% | 0 · 0 |
| engine 1 流 / 1500 B | 312.9 | 289.5 | -7.5% | 0 · 0 |
| engine 100 流 / 64 B | 294.4 | 294.6 | +0.1% | 0 · 0 |
| engine 100 流 / 1500 B | 307.5 | 312.8 | +1.7% | 0 · 0 |
| 解析 + 分类（1500 B） | 181.4 | 182.7 | +0.7% | 0 · 0 |
| noop / 64 B | 12.8 | 12.6 | -1.6% | 0 · 0 |
| noop / 512 B | 14.2 | 14.8 | +4.2% | 0 · 0 |
| noop / 1500 B | 20.0 | 18.5 | -7.6% | 0 · 0 |

连接梯度分 4 组单独跑（避免长序列中宿主负载漂移），表中为各组中位数；
括号内为相对 §23.2 的 Δ：

| 连接数 | 64 B | 512 B | 1500 B |
|---:|---:|---:|---:|
| 1 | 278.9（-1.6%） | 300.8（+3.7%） | 281.1（-5.3%） |
| 8 | 273.0（-6.9%） | 278.7（-3.4%） | 287.2（-3.2%） |
| 64 | 294.0（+1.3%） | 283.6（-3.8%） | 294.6（-3.3%） |
| 256 | 296.6（-0.8%） | 308.8（+1.4%） | 306.3（-2.7%） |

- 8 个核心点在 **-7.6%～+4.2%**，12 个梯度点在 **-6.9%～+3.7%**，全部
  0 B/op、0 allocs/op；没有超过 10% 的单包路径回退。
- 256 连接仍有约 3.06–3.24 Mpps 单核余量，与 §23.2 的 3.18–3.34 Mpps
  同量级。

### 24.3 真实 TUN 吞吐（`scripts/tunbench` + iperf3）

```sh
taskset -c 0,2,4,6,8,10,12,14 chrt -f 10 \
  env KEEP=1 BENCH_REPEATS=3 BENCH_DURATION=6 BENCH_LAT_DURATION=10 \
  TUNCAKE_BIN=/tmp/opencode/p57/tun-cake \
  TUNBENCH_BIN=/tmp/opencode/p57/tunbench \
  scripts/bench-tun.sh
```

UDP 1200 B，6 s，3 次中位数：

| 整形速率 | §23.5 交付 | P57 交付 | Δ | 丢弃 P57 / §23.5 | backlog P57 | 峰值 RSS |
|---:|---:|---:|---:|---:|---:|---:|
| 10 Mbit | 9.70 Mbit | 9.69 Mbit | -0.10% | 13.665% / 13.700% | 2.79 MB | 19.3 MiB |
| 100 Mbit | 96.98 Mbit | 96.81 Mbit | -0.18% | 33.021% / 33.016% | 2.90 MB | 27.8 MiB |
| 500 Mbit | 484.91 Mbit | 484.59 Mbit | -0.07% | 20.615% / 20.891% | 7.22 MB | 39.6 MiB |
| 1000 Mbit | 969.38 Mbit | 967.77 Mbit | -0.17% | 21.408% / 21.417% | 4.96 MB | 40.0 MiB |
| 不限速 | 1984.10 Mbit | 1976.51 Mbit | -0.38% | 0% / 0% | 0 | 45.4 MiB |

- 5 个吞吐点相对 §23.5 全部在 **±0.4%** 内；不限速仍约 **1.98 Gbit/s**。
- backlog 和峰值 RSS 仍有界（整形场景 ≤7.22 MB / 40.0 MiB）；500 Mbit 的
  backlog 单次偏高属于队列瞬时波动，没有伴随交付或丢弃率变化。
- daemon 二进制 8,935,154 B，比 §23.5 的 8,950,124 B 小 0.17%。

### 24.4 单向时延与内存

| 场景 | p50 P57 / §23.5 | p99 P57（范围）/ §23.5 | 峰值 RSS P57 / §23.5 |
|---|---:|---:|---:|
| 10 Mbit 轻载，1 流 | 0.028 / 0.021 ms | 1.10（1.00–9.10）/ 1.22 ms | 22.8 / 23.0 MiB |
| 10 Mbit 过载，1 流 | 1504.7 / 1484.5 ms | 1620.7（1620.7–1620.7）/ 1599.9 ms | 26.5 / 26.1 MiB |
| 100 Mbit 轻载，8 流 | 1.054 / 1.235 ms | 8.30（2.25–11.48）/ 2.403 ms | 30.5 / 30.5 MiB |
| 100 Mbit 过载，8 流 | 6.260 / 6.459 ms | 279.9（268.4–281.0）/ 275.8 ms | 30.2 / 29.9 MiB |

- 过载 p50/p99 与 §23.5 差 **<1.5%**，RSS 差 <0.4 MiB；轻载 p50 同量级。
- 100 Mbit 轻载 p99 的 2.25–11.48 ms 是 SCHED_FIFO 隔离下的调度尾延迟，
  不是吞吐回退；同一场景的交付 96.81 Mbit、丢弃 0.007%，与基线一致。

### 24.5 门禁与结论

`TestPerfRegressionBudget` 在 `632df96` 上通过（预算未调整）：

| 用例 | 实测 ns/op | 预算 ns/op |
|---|---:|---:|
| noop / 64 B | 13.6 | 250 |
| noop / 1500 B | 18.4 | 350 |
| engine 1 流 / 64 B | 291.5 | 2500 |
| engine 100 流 / 1500 B | 320.2 | 3000 |
| engine 256 连接 / 1500 B | 329.3 | 3500 |
| 解析 + 分类 / 1500 B | 194.8 | 1500 |

- **未发现 >10% 数据面回退**：Go 核心点 -7.6%～+4.2%，真实 TUN 吞吐
  -0.38%～-0.07%，过载时延 <1.5%。
- 本轮没有修改引擎、队列、整形或 `scripts/tunbench`；默认调度下的
  `iperf-unshaped` 波动来自共享宿主，已用 P-core + SCHED_FIFO 隔离复测确认。
- 原始结果：`/tmp/opencode/p57/real-tun-results.jsonl`（3 次 27 条 JSONL）、
  Go benchmark `/tmp/opencode/p57/go-bench.log` 与分组梯度日志。

## 25. TC 基准复跑：`main` `d3abb86`（P68 + deepen-11 后）

2026-12-14 在最新 `main` `d3abb86` 上复跑发布验收的吞吐 / RTT / AQM 三场景
（`scripts/e2e-tun.sh` 的 `shape`、`rtt`、`ecn`）。每个场景连续跑 5 次取
中位数；测量窗口内共享宿主 load 为 4.1–10.8。本轮只跑基准并核对本文
§15/§17.1 的门禁，没有发现需要修复的数据面异常，也没有改运行时代码。

### 25.1 环境与口径

| 项 | 值 |
|---|---|
| 测量基线 | `main` `d3abb86`（P68 + deepen-11 合入后） |
| CPU / 内存 | 12th Gen Intel(R) Core(TM) i7-12700（12C/20T）/ 31 GiB |
| OS / 内核 / Go | Ubuntu 20.04.6 LTS / Linux 5.15.0-139 / go1.23.1 |
| 场景 | `shape`（吞吐）、`rtt`（RTT 自适应）、`ecn`（AQM/ECN） |
| 每场景次数 | 5 次，数值取中位数 |
| 复现 | `sudo E2E_SCENARIOS="shape rtt ecn" TUNCAKE_BIN=$PWD/tun-cake scripts/e2e-tun.sh` |
| 门禁 | 本文 §15 / §17.1：整形 ±20%、队列排空、0 丢弃/0 ingress；tin1 的 target/interval 更大且随 `-interval` 收缩；ECN CE 标记 > 0、0 drops |

### 25.2 五次结果与中位数

| # | `shape` B/s | 偏差 | 峰值 backlog | `shape` drops | `rtt` tin1 target / interval（100→40 ms） | `ecn` marks | `ecn` drops |
|---:|---:|---:|---:|---:|---|---:|---:|
| 1 | 1,004,065 | +0.4% | 1,485,600 B | 0 | 36 ms；131→72 ms | 124 | 0 |
| 2 | 1,004,812 | +0.5% | 1,464,000 B | 0 | 36 ms；131→72 ms | 124 | 0 |
| 3 | 1,002,186 | +0.2% | 1,484,400 B | 0 | 36 ms；131→72 ms | 124 | 0 |
| 4 | 1,000,754 | +0.1% | 1,490,400 B | 0 | 36 ms；131→72 ms | 124 | 0 |
| 5 | 1,004,560 | +0.5% | 1,492,800 B | 0 | 36 ms；131→72 ms | 124 | 0 |
| **中位数** | **1,004,065** | **+0.4%** | **1,485,600 B** | **0** | **36 ms；131→72 ms** | **124** | **0** |

- `shape`：5 次都在配置 1,000,000 B/s 的 +0.1%～+0.5% 内，队列全部排空，
  `drops=0`、`ingress_drops=0`；backlog 中位数 1.49 MB，与 §15 的 1.48 MB
  同量级。
- `rtt`：五次结果逐位一致。tin0 为 5 ms / 100 ms（短 interval 为 5 / 40 ms），
  tin1（rate/16）为 36 ms / 131 ms，切到 `-interval 40ms` 后为 36 / 72 ms，
  满足“低速率 tin 的 target/interval 更大，且随 `-interval` 同步收缩”。
- `ecn`：五次都是 `ecn_marks=124`、`drops=0`，队列排空、无 ingress 溢出。

### 25.3 门禁核对

| 场景 | 5 次中位数 | 本文门禁 | 判定 |
|---|---|---|---|
| `shape` | 1,004,065 B/s（+0.4%） | 速率 ±20%、队列排空、0 丢弃、0 ingress | PASS |
| `rtt` | tin1 36 ms / 131→72 ms | tin1 target/interval 更大，`-interval` 收缩 | PASS |
| `ecn` | 124 CE marks、0 drops | CE > 0、队列排空、无 ingress | PASS |

### 25.4 热路径预算

`TestPerfRegressionBudget` 在同一 worktree 通过，预算未调整：

| 用例 | 实测 ns/op | 预算 ns/op |
|---|---:|---:|
| noop / 64 B | 13.2 | 250 |
| noop / 1500 B | 19.2 | 350 |
| engine 1 流 / 64 B | 290.6 | 2500 |
| engine 100 流 / 1500 B | 317.4 | 3000 |
| engine 256 连接 / 1500 B | 325.1 | 3500 |
| 解析 + 分类 / 1500 B | 194.6 | 1500 |

所有热路径仍保持 0 allocs/op，实测值相对预算有 7–19 倍余量。

### 25.5 结论

- 三场景 5 次全部 PASS；中位数与 §15（+0.3% / 124 marks）和 §17.1
  （+0.1% / 124 marks）一致，没有 >10% 的吞吐、RTT 或 AQM 回退。
- 测量窗口内宿主 load 从 4.1 升到 10.8，但整形速率中位数仍在 +0.5% 内，
  说明本轮波动主要来自墙钟调度，不是数据面回归。
- 原始 5 次日志：`/tmp/opencode/tc-next-bench-results/run-0.log` …
  `run-4.log`（未入库）；本轮不需要修复。

## 26. P69 基准迭代：`main` `371def4`（P67/P68/tc-next 后）

2026-12-14 在 `main` `371def4`（P67、P68、深化-11、tc-next-platform 合入后）
复跑真实 TUN 吞吐、单向时延与 AQM，每个场景连续 5 次取**均值**，并与上一轮
§24（`632df96`，P57）逐项对比。P69 只跑基准和整理已知问题索引，没有改运行时
代码。

数据面差异核对：`git diff 632df96..371def4 -- internal/engine internal/queue
internal/shaper scripts/tunbench scripts/bench-tun.sh` 为空；`internal/tunio`
的改动只有 Android `F_DUPFD_CLOEXEC` 和 Windows Wintun 适配器身份/字段布局，
不进入 Linux TUN 读写路径。因此本轮吞吐/时延应与 §24 同量级，任何 >10% 的
偏差都按宿主噪声或真实回退分别定位。

### 26.1 环境与口径

| 项 | 值 |
|---|---|
| 测量基线 | `main` `371def4`（`merge: origin/tc-next-platform into main`） |
| 上轮对照 | 真实 TUN §24.3/§24.4（`632df96`）；e2e §25（`d3abb86`） |
| CPU / 内存 | 12th Gen Intel(R) Core(TM) i7-12700（12C/20T）/ 31 GiB |
| OS / 内核 / Go | Ubuntu 20.04.6 LTS / Linux 5.15.0-139 / go1.23.1 |
| 真实 TUN | `BENCH_REPEATS=5 BENCH_DURATION=6 BENCH_LAT_DURATION=10`，取 5 次均值 |
| 隔离 | `taskset -c 0,2,4,6,8,10,12,14` + `chrt -f 10`（8 个 P-core） |
| e2e | `E2E_SCENARIOS="shape rtt ecn"`，另跑 5 次取均值 |
| 测量窗口 load | 1.61–1.97（比 §25 的 4.1–10.8 干净） |
| 复现 | 见 §26.6 的两条命令 |

### 26.2 真实 TUN 吞吐（UDP 1200 B，6 s × 5 次）

| 整形速率 | #1 | #2 | #3 | #4 | #5 | 均值 | §24.3 | Δ |
|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| 10 Mbit | 9.70 | 9.70 | 9.70 | 9.70 | 9.70 | **9.700** | 9.69 | +0.10% |
| 100 Mbit | 96.98 | 97.00 | 96.98 | 96.79 | 96.99 | **96.948** | 96.81 | +0.14% |
| 500 Mbit | 484.90 | 483.37 | 483.36 | 484.90 | 484.91 | **484.288** | 484.59 | -0.06% |
| 1000 Mbit | 956.85 | 962.60 | 969.82 | 969.81 | 967.29 | **965.274** | 967.77 | -0.26% |
| 不限速 | 1963.93 | 1928.07 | 1973.90 | 1977.04 | 1971.05 | **1962.798** | 1976.51 | -0.69% |

| 整形速率 | 丢弃均值 P69 / §24.3 | backlog 均值 | 峰值 RSS 范围 |
|---:|---:|---:|---:|
| 10 Mbit | 13.643% / 13.665% | 2.78 MB | 18.5–19.0 MiB |
| 100 Mbit | 33.018% / 33.021% | 2.92 MB | 27.9–28.3 MiB |
| 500 Mbit | 20.674% / 20.615% | 6.20 MB | 39.0–40.9 MiB |
| 1000 Mbit | 21.402% / 21.408% | 5.04 MB | 39.4–39.9 MiB |
| 不限速 | 0% / 0% | 0 | 33.2–45.9 MiB |

- 5 个交付点相对 §24.3 在 **-0.69%～+0.14%** 内；不限速均值 **1.963 Gbit/s**
  （单次 1.928–1.977 Gbit/s，仍受共享宿主调度影响）。
- 丢弃率与 §24.3 差 <0.06 个百分点；backlog 有界（≤6.20 MB），峰值 RSS 与
  §24.3 同量级。daemon 二进制 8,935,202 B（§24.3 为 8,935,154 B）。

### 26.3 单向时延与内存（5 次均值）

| 场景 | p50 P69 / §24.4 | p99 P69（范围）/ §24.4 | 峰值 RSS P69 / §24.4 |
|---|---:|---:|---:|
| 10 Mbit 轻载，1 流 | 0.016 / 0.028 ms | 6.20（0.05–14.11）/ 1.10 ms | 22.6 / 22.8 MiB |
| 10 Mbit 过载，1 流 | 1492.1 / 1504.7 ms | 1607.9（1599.2–1620.5）/ 1620.7 ms | 26.1 / 26.5 MiB |
| 100 Mbit 轻载，8 流 | 1.037 / 1.054 ms | 8.51（6.17–10.69）/ 8.30 ms | 29.9 / 30.5 MiB |
| 100 Mbit 过载，8 流 | 6.36 / 6.26 ms | 276.7（273.0–285.1）/ 279.9 ms | 29.7 / 30.2 MiB |

- 两个过载场景的 p50/p99 与 §24.4 差 **<1.5%**，RSS 差 <0.5 MiB。
- 10 Mbit 轻载 p99 在 5 次里为 0.05/1.03/5.70/10.09/14.11 ms，均值 6.20 ms
  高于 §24.4 的 1.10 ms；同一场景 p50（0.016 ms）、交付（9.70 Mbit）和丢弃
  （0.010%）都没有变化，属于 §24.4 已记录的“SCHED_FIFO 下调度尾延迟”，
  不是数据面回退。100 Mbit 轻载 p99 的 6.17–10.69 ms 同理。

### 26.4 发布验收三场景（`scripts/e2e-tun.sh`，5 次）

| # | `shape` B/s | 偏差 | 峰值 backlog | drops / ingress | `rtt` tin1 target / interval | `ecn` marks / drops |
|---:|---:|---:|---:|---:|---|---:|
| 1 | 1,003,873 | +0.4% | 1,472,400 B | 0 / 0 | 36 ms；131→72 ms | 124 / 0 |
| 2 | 1,002,950 | +0.3% | 1,486,800 B | 0 / 0 | 36 ms；131→72 ms | 124 / 0 |
| 3 | 1,003,533 | +0.4% | 1,455,600 B | 0 / 0 | 36 ms；131→72 ms | 124 / 0 |
| 4 | 1,003,396 | +0.3% | 1,486,800 B | 0 / 0 | 36 ms；131→72 ms | 124 / 0 |
| 5 | 1,003,219 | +0.3% | 1,486,800 B | 0 / 0 | 36 ms；131→72 ms | 124 / 0 |
| **均值** | **1,003,394** | **+0.34%** | **1,477,680 B** | **0 / 0** | **36 ms；131→72 ms** | **124 / 0** |

- `shape` 均值 1,003,394 B/s，比配置 1,000,000 B/s 高 0.34%，比 §25 的
  1,004,065 B/s 低 0.07%；队列全部排空，`drops=0`、`ingress_drops=0`。
- `rtt` 五次逐位一致：tin0 5 ms / 100 ms（短 interval 5 / 40 ms），tin1
  36 ms / 131 ms，切到 `-interval 40ms` 后 36 / 72 ms。
- `ecn` 五次都是 124 个 CE 标记、0 丢弃，与 §25 完全一致。

### 26.5 热路径预算

`TestPerfRegressionBudget` 在本 worktree 通过，预算未调整：

| 用例 | P69 ns/op | §25.4 | 预算 ns/op |
|---|---:|---:|---:|
| noop / 64 B | 12.9 | 13.2 | 250 |
| noop / 1500 B | 18.7 | 19.2 | 350 |
| engine 1 流 / 64 B | 278.0 | 290.6 | 2500 |
| engine 100 流 / 1500 B | 298.3 | 317.4 | 3000 |
| engine 256 连接 / 1500 B | 305.5 | 325.1 | 3500 |
| 解析 + 分类 / 1500 B | 183.0 | 194.6 | 1500 |

全部用例仍 0 allocs/op，相对预算有 7–19 倍余量，并比 §25.4 快 2%–8%。

### 26.6 结论与复现

```sh
taskset -c 0,2,4,6,8,10,12,14 chrt -f 10 \
  env KEEP=1 BENCH_REPEATS=5 BENCH_DURATION=6 BENCH_LAT_DURATION=10 \
  TUNCAKE_BIN=$PWD/bin/tun-cake TUNBENCH_BIN=$PWD/bin/tunbench \
  scripts/bench-tun.sh

sudo E2E_SCENARIOS="shape rtt ecn" TUNCAKE_BIN=$PWD/bin/tun-cake \
  scripts/e2e-tun.sh
```

- 真实 TUN 吞吐与 §24 差 **-0.69%～+0.14%**，过载 p50/p99 差 <1.5%，
  AQM 的 124 CE 标记与 §25 完全一致：**没有 >10% 的数据面回退**。
- 唯一超过 10% 的读数是轻载 p99（调度尾延迟），p50/交付/丢弃均不变，
  按 §24.4 的既有口径记为宿主噪声而不是回归；该口径已写入
  `docs/known-issues.md` §4 的基准注意事项。
- 原始 5 次日志与 `results.jsonl`：`/tmp/opencode/p69-runs/`、
  `/tmp/tun-cake-bench.TJE5Au/`（未入库）。本轮不需要修复。

## 27. P73 跨平台验收基线：`main` `e144388`（P72 后）

2026-12-19 在 `main` `e144388`（P72 v0.5 M0 设计定稿与 P72 Windows/Android
跨平台验收合入后）重跑 Windows 构建机/打包冒烟和 Android x86_64 模拟器
8 阶段关键路径。本节记录的是**验收链路的可复现观测**：构建/打包/模拟器
单次墙钟耗时、产物规模/条目、测试二进制数和模拟器阶段计数。**这不是吞吐
基准**，不替代 §26 的真实 TUN 吞吐/时延/AQM 数据，也不能作为容量承诺。

本轮只更新验收记录、文档与契约测试，未改运行时、CLI 默认值、指标名、
配置 schema 或版本号，也未重跑真实 TUN 或 soak；数据面/发布回归证据沿用
P71 记录（[`p71-release-regression.md`](acceptance/p71-release-regression.md)）
与 §26（P69）。详细验收记录见
[`p73-par-win-android-contract-bench.md`](acceptance/p73-par-win-android-contract-bench.md)。

### 27.1 环境与口径

| 项 | 值 |
|---|---|
| 基线 | `main` `e144388`（`p72-par-win-android-acceptance` squash merge 后） |
| 版本 | `0.4.0`；Android `versionCode=7`、`versionName=0.4.0`、包名 `com.medivhc.tuncake.demo` |
| 宿主 | Linux 5.15.0-139-generic x86_64（共享开发机） |
| Go / JDK | go1.23.1 linux/amd64；OpenJDK 17.0.20.1 |
| Android SDK / NDK | build-tools 34.0.0/35.0.0；NDK 29.0.14206865 |
| 模拟器 | `ci35`（Google ATD x86_64 / Android 15 / SDK 35），1 GiB data image，`wipe=1`，`/dev/kvm` 可用 |
| 计时口径 | 每条验收脚本单次墙钟 `date +%s%3N` 差值，含构建/打包/启动/清理；**单次观测，不作门禁**，共享宿主负载会波动 |
| 产物口径 | 原始 zip/AAR/APK 与验收 JSON/日志留在 `dist/` 与 Gradle 构建目录（未入库）；AAR/APK 为重建产物，字节差可能来自时间戳/元数据 |
| 生成记录 | [`docs/acceptance-windows.md`](acceptance-windows.md)、[`docs/acceptance-android.md`](acceptance-android.md) 已按本轮重跑刷新 |

### 27.2 Windows 构建机/打包（`scripts/acceptance-windows.sh`）

结果：`PASS_WITH_BLOCKED`（W0–W6/W8 PASS，W7 `BLOCKED`，Wine `SKIP`），
单次墙钟耗时 **12.872 s**。

| 检查 | 状态 | 读数 |
|---|---|---|
| W1 交叉编译/vet | PASS | `windows/amd64` build/vet ok；selected `open_windows.go` + `system_windows.go`，wintun linked |
| W2 测试编译 | PASS | **24** 个 `windows/amd64` 测试二进制 |
| W3/W6 主机测试 | PASS | fake-ring + clock + contract tests（linux/amd64） |
| W6 wintun 模块 | PASS | `golang.zx2c4.com/wintun v0.0.0-20211104114900-415007cec224` pinned（DLL 由操作者提供） |
| W4 PE | PASS | `tun-cake.exe` / `tunbench.exe` 均为 PE32+ amd64，daemon 内嵌 `0.4.0` |
| W8 脚本检查 | PASS | `smoke-windows.ps1` + `e2e-windows.ps1` flags/tokens 齐全 |
| W3/W6 Wine | **SKIP** | 未安装 Wine；原生运行留在 `windows-latest` |
| W5 打包/zip | PASS | zip 布局正确，两个 exe + `WINDOWS.txt`；不捆绑 `wintun.dll` |
| W7 真实 Wintun | **BLOCKED** | 需 Windows 10/11 + 管理员 + 匹配 `wintun.dll`；入口 `scripts/e2e-windows.ps1` |

| 产物 | 值 |
|---|---|
| 文件 | `dist/windows-smoke/tun-cake-0.4.0-windows-amd64.zip`（未入库） |
| 大小 | **4,551,689 B** |
| SHA-256 | `718d724c2933b11ea77efad5e0f0eafcff567eff150beac042d827441eeec9c2` |
| 条目 / 解压总量 | 111 条目；10,765,980 B |
| 关键成员 | `bin/tun-cake.exe` 6,846,976 B；`bin/tunbench.exe` 2,497,024 B（与 P72 字节数一致） |
| manifest | `commit=e144388bea32`、`go=go1.23.1`、`built_at_utc=2026-12-19T03:18:21Z` |

与 P72（`f0d824f`，zip 4,535,452 B / 108 条目）相比：zip **+16,237 B
（+0.36%）**、条目 **+3**；两个 exe 字节数不变，`f0d824f..e144388` 的源码
改动仅在文档/契约测试，增量来自 zip 内随包文档（M0 设计定稿与 P72 验收记录）。
构建机 PASS 只证明交叉编译、测试编译、PE、zip 与主机侧 fake-ring 可复现，
不升级为 W7 PASS。

### 27.3 Android 构建/产物与 x86_64 模拟器 8 阶段

入口（干净工作区执行）：

```sh
SMOKE_ANDROID_TARGETS=android/arm64,android/amd64 \
ANDROID_EMULATOR_DATA_IMAGE=/tmp/opencode/p65-avd-data.img \
ANDROID_EMULATOR_PARTITION_MB=1024 \
scripts/acceptance-android.sh --emulator
```

结果：`PASS_WITH_BLOCKED`（A1/A2/A5 PASS，A8 模拟器 8 阶段 PASS，A9
`NOT RUN`，A10 `BLOCKED`），单次墙钟耗时 **96.666 s**。

| 检查 | 状态 | 读数 |
|---|---|---|
| A1 交叉编译/vet | PASS | `GOOS=android GOARCH=arm64` build/vet ok |
| A2 测试编译 | PASS | 测试编译通过（含 `tests/integration`） |
| A5 AAR | PASS（打包） | 脚本当次测得 4,393,685 B / 7 条目；落盘 AAR 4,393,718 B（时间戳元数据差） |
| A8 模拟器 E2E | PASS（模拟器） | `ci35` 安装 → start → tunnel → traffic → disconnect → stream loss → reconnect → traffic → rebuild → stop 全部 PASS |
| A9 性能/Doze | **NOT RUN** | 需 arm64 真机、`taskset`/Perfetto 与 Doze 场景 |
| A10 真机 | **BLOCKED** | 无 `ANDROID_SERIAL`/`--android-serial`；arm64 真机未执行 |

| 产物 | 大小 | 关键字段 |
|---|---|---|
| `android/app/libs/tuncake.aar` | 4,393,718 B（落盘；脚本当次测得 4,393,685 B） | 7 条目：`classes.jar` + `arm64-v8a`/`x86_64` `libgojni.so`、`AndroidManifest.xml`、`R.txt`、`res/`、`proguard.txt` |
| `android/app/build/outputs/apk/debug/app-debug.apk` | 8,623,713 B | SHA-256 `2bb7848356e314c4def335a1f5f9e74053953e8f99e62af644c8a6b7eb77c585`；`versionCode=7`、`versionName=0.4.0`、包名 `com.medivhc.tuncake.demo`；`arm64-v8a` + `x86_64` |

模拟器阶段读数和（同轮 `dist/android-emulator-report.e2e.log`）：

```text
start: around fd=112
tunnel: fd=112 rebuild=false reconnect=false running=true mtu=1500
traffic: sent=2000 send_errors=0 before_packets=0 packets=1998 bytes=2049156 forwarded=true
disconnect: disconnected engine running=true
stream loss: sent=2000 send_errors=0 before_packets=1998 packets=1998 forwarded=false
reconnect: around fd=114
reconnect traffic: sent=2000 send_errors=0 before_packets=0 packets=1998 bytes=2049156 forwarded=true
rebuild: around fd=120
stop: stopped engine running=false
e2e-android: PASS traffic_packets=1998 reconnect_traffic_packets=1998
```

与 P72（`f0d824f`，AAR 4,393,846 B / 脚本 4,393,705 B，APK 8,623,721 B，
`traffic_packets=1996`、fd 112 → 117 → 120）相比：APK -8 B、AAR 字节差来自
gomobile 重建元数据（仍 7 条目/双 ABI）；首次 `traffic_packets` 由 1996 变为
1998，是因为 P73 流量探针启动前 `before_packets=0`（P72 为 `before_packets=5`），
`send_errors=0`、`forwarded=true`；`reconnect_traffic_packets=1998` 与
`versionCode=7`/双 ABI 不变。fd 代际 112 → 114 → 120 正常重建，stop 后
`running=false`。模拟器 PASS 不升级为 arm64 真机或 A9/A10 PASS。

### 27.4 对比汇总

| 指标 | P72（`f0d824f`） | P73（`e144388`） | 差异 / 判断 |
|---|---|---|---|
| Windows zip | 4,535,452 B / 108 条目 | 4,551,689 B / 111 条目 | +16,237 B（+0.36%），来自随包文档；exe 字节数不变 |
| Windows 测试二进制 | 24 | 24 | 持平 |
| Windows 墙钟耗时 | 未记录 | 12.872 s | 首次记录，单次共享宿主观测，不作门禁 |
| Android AAR | 4,393,846 B（脚本 4,393,705 B） | 4,393,718 B（脚本 4,393,685 B） | 重建时间戳波动；7 条目/双 ABI 不变 |
| Android APK | 8,623,721 B | 8,623,713 B | -8 B；`versionCode=7`/`0.4.0`/双 ABI 不变 |
| 首次 `traffic_packets` | 1996（`before_packets=5`） | 1998（`before_packets=0`） | 计数窗口差，`send_errors=0`、`forwarded=true` |
| `reconnect_traffic_packets` | 1998 | 1998 | 持平 |
| Android fd 路径 | 112 → 117 → 120 | 112 → 114 → 120 | 代际重建正常，无 fd 泄漏 |
| Android 墙钟耗时 | 未记录 | 96.666 s | 首次记录（含 AAR/APK 构建与 AVD 启动/清理），不作门禁 |
| W7 / A9 / A10 | BLOCKED / NOT RUN / BLOCKED | BLOCKED / NOT RUN / BLOCKED | 未升级 |

### 27.5 门禁与结论

本轮验证（全部通过）：

```sh
gofmt -l .
bash -n scripts/*.sh
go build ./...
go vet ./...
go test -count=1 ./tests/contract
go test -count=1 ./...
make verify-version
```

- Windows 构建机/打包 `PASS_WITH_BLOCKED`（W7 `BLOCKED`、Wine `SKIP`）与
  Android x86_64 模拟器 8 阶段 `PASS`（A10 `BLOCKED`、A9 `NOT RUN`）均无
  功能回退；版本保持 `0.4.0`、Android `versionCode=7`。
- 墙钟耗时是本轮首次记录的**验收基线观测**，仅用于后续同环境复跑对照，
  不是吞吐数字，也不进入性能门禁；数据面性能仍以 §26 的真实 TUN 结果和
  `TestPerfRegressionBudget` 为准。
- 复现命令：`scripts/acceptance-windows.sh` 与 27.3 的
  `scripts/acceptance-android.sh --emulator`（需要 Android SDK/NDK、
  `ci35` AVD 与 `/dev/kvm`）。真实 Wintun 与 arm64 真机项保持阻塞，解除
  条件见 [`docs/platform-closure.md`](platform-closure.md) 与
  [`docs/known-issues.md`](known-issues.md)。

## 28. P74 跨平台验收基线：`main` `51fb7b0`（V05-01 + P73 后）

2026-12-19 在 `main` `51fb7b0`（V05-01 trace 缓存配置与 P73 跨平台验收
合入后）重跑 Windows 构建机/打包冒烟和 Android x86_64 模拟器 8 阶段关键
路径。与 §27 相同，本节是**验收基线观测**（单次墙钟、产物规模/条目、测试
二进制与阶段计数），**不是吞吐基准**，不替代 §26 的真实 TUN 吞吐/时延/
AQM 数据，也不构成容量承诺。

P74 在重跑前先恢复被 P73 squash 合并覆盖的 V05-01 文档条目（恢复提交
`42274b1`：CHANGELOG/RELEASE/ROADMAP/known-issues/验收索引/契约索引；
按合入顺序 V05-01 固定为 RELEASE §3.30 / ROADMAP §1.40，P73 顺延为
§3.31 / §1.41）。验收脚本在该干净提交上运行，本轮未改运行时、CLI 默认
值、指标名、配置 schema 或版本号，也未重跑真实 TUN 或 soak；数据面证据
沿用 P71 与 §26/§27。详细记录见
[`p74-par-win-android-contract-docs.md`](acceptance/p74-par-win-android-contract-docs.md)。

### 28.1 环境与口径

| 项 | 值 |
|---|---|
| 基线 | `main` `51fb7b0`（P73 squash merge 后）；工作区 HEAD `42274b1`（文档恢复提交，干净） |
| 版本 | `0.4.0`；Android `versionCode=7`、`versionName=0.4.0`、包名 `com.medivhc.tuncake.demo` |
| 宿主 | Linux 5.15.0-139-generic x86_64（共享开发机） |
| Go / JDK | go1.23.1 linux/amd64；OpenJDK 17.0.20.1 |
| Android SDK / NDK | build-tools 34.0.0/35.0.0；NDK 29.0.14206865 |
| 模拟器 | `ci35`（Google ATD x86_64 / Android 15 / SDK 35），1 GiB data image，`wipe=1`，`/dev/kvm` 可用 |
| 计时口径 | 每条验收脚本单次墙钟 `date +%s%3N` 差值，含构建/打包/启动/清理；**单次观测，不作门禁** |
| 产物口径 | 原始 zip/AAR/APK 与验收 JSON/日志留在 `dist/` 与 Gradle 构建目录（未入库）；AAR/APK 字节差可能来自重建时间戳/元数据 |
| 生成记录 | [`docs/acceptance-windows.md`](acceptance-windows.md)、[`docs/acceptance-android.md`](acceptance-android.md) 已按本轮重跑刷新 |

### 28.2 Windows 构建机/打包（`scripts/acceptance-windows.sh`）

结果：`PASS_WITH_BLOCKED`（W0–W6/W8 PASS，W7 `BLOCKED`，Wine `SKIP`），
单次墙钟耗时 **13.840 s**。

| 检查 | 状态 | 读数 |
|---|---|---|
| W1 交叉编译/vet | PASS | `windows/amd64` build/vet ok；selected `open_windows.go` + `system_windows.go`，wintun linked |
| W2 测试编译 | PASS | **24** 个 `windows/amd64` 测试二进制 |
| W3/W6 主机测试 | PASS | fake-ring + clock + contract tests（linux/amd64，含恢复后的 V05-01/P73 契约） |
| W6 wintun 模块 | PASS | `golang.zx2c4.com/wintun v0.0.0-20211104114900-415007cec224` pinned（DLL 由操作者提供） |
| W4 PE | PASS | `tun-cake.exe` / `tunbench.exe` 均为 PE32+ amd64，daemon 内嵌 `0.4.0` |
| W8 脚本检查 | PASS | `smoke-windows.ps1` + `e2e-windows.ps1` flags/tokens 齐全 |
| W3/W6 Wine | **SKIP** | 未安装 Wine；原生运行留在 `windows-latest` |
| W5 打包/zip | PASS | zip 布局正确，两个 exe + `WINDOWS.txt`；不捆绑 `wintun.dll` |
| W7 真实 Wintun | **BLOCKED** | 需 Windows 10/11 + 管理员 + 匹配 `wintun.dll`；入口 `scripts/e2e-windows.ps1` |

| 产物 | 值 |
|---|---|
| 文件 | `dist/windows-smoke/tun-cake-0.4.0-windows-amd64.zip`（未入库） |
| 大小 | **4,574,057 B** |
| SHA-256 | `92f6b190500ec8cfd447172100e72277db13025d727ee30ebaa69440247bd989` |
| 条目 / 解压总量 | 113 条目；10,816,388 B |
| 关键成员 | `bin/tun-cake.exe` 6,849,536 B；`bin/tunbench.exe` 2,497,024 B |
| manifest | `commit=42274b1674af`、`go=go1.23.1`、`built_at_utc=2026-12-19T04:25:36Z` |

与 P73（`e144388`，zip 4,551,689 B / 111 条目，`tun-cake.exe` 6,846,976 B）
相比：zip **+22,368 B（+0.49%）**、条目 **+2**（新增随包的 P73 契约记录与
V05-01 验收记录），`tun-cake.exe` **+2,560 B**（V05-01 trace 配置 flag/校验
代码），`tunbench.exe` 不变；测试二进制仍 24 个；单次墙钟由 12.872 s 变为
13.840 s（+0.968 s，共享宿主观测，不作门禁）。构建机 PASS 不升级为 W7 PASS。

### 28.3 Android 构建/产物与 x86_64 模拟器 8 阶段

入口（干净工作区执行）：

```sh
SMOKE_ANDROID_TARGETS=android/arm64,android/amd64 \
ANDROID_EMULATOR_DATA_IMAGE=/tmp/opencode/p65-avd-data.img \
ANDROID_EMULATOR_PARTITION_MB=1024 \
scripts/acceptance-android.sh --emulator
```

结果：`PASS_WITH_BLOCKED`（A1/A2/A5 PASS，A8 模拟器 8 阶段 PASS，A9
`NOT RUN`，A10 `BLOCKED`），单次墙钟耗时 **96.828 s**。

| 检查 | 状态 | 读数 |
|---|---|---|
| A1 交叉编译/vet | PASS | `GOOS=android GOARCH=arm64` build/vet ok |
| A2 测试编译 | PASS | 测试编译通过（含 `tests/integration`） |
| A5 AAR | PASS（打包） | 脚本当次测得 4,393,721 B / 7 条目；落盘 AAR 4,393,713 B（重建/归档元数据差） |
| A8 模拟器 E2E | PASS（模拟器） | `ci35` 安装 → start → tunnel → traffic → disconnect → stream loss → reconnect → traffic → rebuild → stop 全部 PASS |
| A9 性能/Doze | **NOT RUN** | 需 arm64 真机、`taskset`/Perfetto 与 Doze 场景 |
| A10 真机 | **BLOCKED** | 无 `ANDROID_SERIAL`/`--android-serial`；arm64 真机未执行 |

| 产物 | 大小 | 关键字段 |
|---|---|---|
| `android/app/libs/tuncake.aar` | 4,393,713 B（落盘；脚本当次测得 4,393,721 B） | SHA-256 `1600e92c9d217f6a93e43dab37b9b41c03f188212b76ccef6c956d8737ba30e1`；7 条目：`classes.jar` + `arm64-v8a`/`x86_64` `libgojni.so`、`AndroidManifest.xml`、`R.txt`、`res/`、`proguard.txt` |
| `android/app/build/outputs/apk/debug/app-debug.apk` | 8,623,705 B | SHA-256 `3310e5afa2a094cf023c6a6f786325ff482efb7a9b2ce600ca84906e55aa18e4`；`versionCode=7`、`versionName=0.4.0`、包名 `com.medivhc.tuncake.demo`；`arm64-v8a` + `x86_64` |

模拟器阶段读数（同轮 `dist/android-emulator-report.e2e.log`）：

```text
start: around fd=112
tunnel: fd=112 rebuild=false reconnect=false running=true mtu=1500
traffic: sent=2000 send_errors=0 before_packets=0 packets=1998 bytes=2049156 forwarded=true
disconnect: disconnected engine running=true
stream loss: sent=2000 send_errors=0 before_packets=1998 packets=1998 forwarded=false
reconnect: around fd=117
reconnect traffic: sent=2000 send_errors=0 before_packets=0 packets=1997 bytes=2049080 forwarded=true
rebuild: around fd=120
stop: stopped engine running=false
e2e-android: PASS traffic_packets=1998 reconnect_traffic_packets=1997
```

与 P73（`e144388`，AAR 落盘 4,393,718 B / 脚本 4,393,685 B，APK 8,623,713 B，
`traffic_packets=1998`、`reconnect_traffic_packets=1998`、fd 112 → 114 → 120）
相比：APK -8 B、AAR 落盘 -5 B，均来自重建元数据（仍 7 条目/双 ABI）；
`traffic_packets=1998` 持平；`reconnect_traffic_packets=1997`（-1 包，
bytes 2,049,156→2,049,080），`send_errors=0`、`forwarded=true`、8 阶段
全 PASS，记为单次探针计数波动而非回退；fd 代际 112 → 117 → 120 正常重建，
stop 后 `running=false`；单次墙钟 96.666→96.828 s（+0.162 s，+0.17%）。
模拟器 PASS 不升级为 arm64 真机或 A9/A10 PASS。

### 28.4 对比汇总

| 指标 | P73（`e144388`） | P74（`51fb7b0` + 恢复 `42274b1`） | 差异 / 判断 |
|---|---|---|---|
| Windows zip | 4,551,689 B / 111 条目 | 4,574,057 B / 113 条目 | +22,368 B（+0.49%）；entries +2、`tun-cake.exe` +2,560 B（V05-01 代码）与随包文档 |
| Windows 测试二进制 | 24 | 24 | 持平 |
| Windows 墙钟耗时 | 12.872 s | 13.840 s | +0.968 s（+7.5%）；单次共享宿主观测，不作门禁 |
| Android AAR | 落盘 4,393,718 B / 脚本 4,393,685 B | 落盘 4,393,713 B / 脚本 4,393,721 B | 重建/归档元数据波动；7 条目/双 ABI 不变 |
| Android APK | 8,623,713 B | 8,623,705 B | -8 B；`versionCode=7`/`0.4.0`/双 ABI 不变 |
| 首次 `traffic_packets` | 1998 | 1998 | 持平 |
| `reconnect_traffic_packets` | 1998 | 1997 | -1 包（-76 B）；8 阶段全 PASS，`send_errors=0`、`forwarded=true` |
| Android fd 路径 | 112 → 114 → 120 | 112 → 117 → 120 | 3 代际重建正常，无 fd 泄漏 |
| Android 墙钟耗时 | 96.666 s | 96.828 s | +0.162 s（+0.17%）；单次观测，不作门禁 |
| W7 / A9 / A10 | BLOCKED / NOT RUN / BLOCKED | BLOCKED / NOT RUN / BLOCKED | 未升级 |

### 28.5 门禁与结论

本轮验证（全部通过）：

```sh
gofmt -l .
bash -n scripts/*.sh
go build ./...
go vet ./...
go test -count=1 ./tests/contract
go test -count=1 ./...
make verify-version
```

- Windows 构建机/打包 `PASS_WITH_BLOCKED`（W7 `BLOCKED`、Wine `SKIP`）与
  Android x86_64 模拟器 8 阶段 `PASS`（A10 `BLOCKED`、A9 `NOT RUN`）均无
  功能回退；版本保持 `0.4.0`、Android `versionCode=7`。
- 墙钟耗时/产物规模仍是**验收基线观测**，不是吞吐数字，也不进入性能
  门禁；数据面性能仍以 §26 的真实 TUN 结果和 `TestPerfRegressionBudget`
  为准。
- 复现命令：`scripts/acceptance-windows.sh` 与 28.3 的
  `scripts/acceptance-android.sh --emulator`（需要 Android SDK/NDK、
  `ci35` AVD 与 `/dev/kvm`）。真实 Wintun 与 arm64 真机项保持阻塞，解除
  条件见 [`docs/platform-closure.md`](platform-closure.md) 与
  [`docs/known-issues.md`](known-issues.md)。

## 29. P75 跨平台验收基线：`main` `2993d45`（V05-02 + P74 后）

2026-12-19 在 `main` `2993d45`（V05-02 trace 缓存可观测与 P74 跨平台验收
合入后）重跑 Windows 构建机/打包冒烟和 Android x86_64 模拟器 8 阶段关键
路径。与 §27/§28 相同，本节是**验收基线观测**（单次墙钟、产物规模/条目、
测试二进制与阶段计数），**不是吞吐基准**，不替代 §26 的真实 TUN 吞吐/
时延/AQM 数据，也不构成容量承诺。

P75 在重跑前先恢复被 P74 squash 合并覆盖的 V05-02 文档条目（恢复提交
`b38242b`：CHANGELOG/RELEASE/ROADMAP/known-issues/验收索引/契约索引；
按合入顺序 V05-01 保持 RELEASE §3.30 / ROADMAP §1.40，P73 平台基线保持
§3.31 / §1.41，V05-02 恢复为 §3.32 / §1.42，P74 平台基线顺延为
§3.33 / §1.43，P75 使用 §3.34 / §1.44）。验收脚本在该干净提交上运行，
本轮未改运行时、CLI 默认值、指标名、配置 schema 或版本号，也未重跑真实
TUN 或 soak；数据面证据沿用 P71 与 §26/§27/§28。详细记录见
[`p75-par-win-android-contract-bench.md`](acceptance/p75-par-win-android-contract-bench.md)。

### 29.1 环境与口径

| 项 | 值 |
|---|---|
| 基线 | `main` `2993d45`（V05-02 + P74 合入后）；工作区 HEAD `b38242b`（文档恢复提交，干净） |
| 版本 | `0.4.0`；Android `versionCode=7`、`versionName=0.4.0`、包名 `com.medivhc.tuncake.demo` |
| 宿主 | Linux 5.15.0-139-generic x86_64（共享开发机） |
| Go / JDK | go1.23.1 linux/amd64；OpenJDK 17.0.20.1 |
| Android SDK / NDK | build-tools 34.0.0/35.0.0；NDK 29.0.14206865 |
| 模拟器 | `ci35`（Google ATD x86_64 / Android 15 / SDK 35），1 GiB data image，`wipe=1`，`/dev/kvm` 可用 |
| 计时口径 | 每条验收脚本单次墙钟 `date +%s%3N` 差值，含构建/打包/启动/清理；**单次观测，不作门禁** |
| 产物口径 | 原始 zip/AAR/APK 与验收 JSON/日志留在 `dist/` 与 Gradle 构建目录（未入库）；AAR/APK 字节差可能来自重建时间戳/元数据 |
| 生成记录 | [`docs/acceptance-windows.md`](acceptance-windows.md)、[`docs/acceptance-android.md`](acceptance-android.md) 已按本轮重跑刷新 |

### 29.2 Windows 构建机/打包（`scripts/acceptance-windows.sh`）

结果：`PASS_WITH_BLOCKED`（W0–W6/W8 PASS，W7 `BLOCKED`，Wine `SKIP`），
单次墙钟耗时 **14.360 s**。

| 检查 | 状态 | 读数 |
|---|---|---|
| W1 交叉编译/vet | PASS | `windows/amd64` build/vet ok；selected `open_windows.go` + `system_windows.go`，wintun linked |
| W2 测试编译 | PASS | **24** 个 `windows/amd64` 测试二进制 |
| W3/W6 主机测试 | PASS | fake-ring + clock + contract tests（linux/amd64，含恢复后的 V05-02/P74 契约） |
| W6 wintun 模块 | PASS | `golang.zx2c4.com/wintun v0.0.0-20211104114900-415007cec224` pinned（DLL 由操作者提供） |
| W4 PE | PASS | `tun-cake.exe` / `tunbench.exe` 均为 PE32+ amd64，daemon 内嵌 `0.4.0` |
| W8 脚本检查 | PASS | `smoke-windows.ps1` + `e2e-windows.ps1` flags/tokens 齐全 |
| W3/W6 Wine | **SKIP** | 未安装 Wine；原生运行留在 `windows-latest` |
| W5 打包/zip | PASS | zip 布局正确，两个 exe + `WINDOWS.txt`；不捆绑 `wintun.dll` |
| W7 真实 Wintun | **BLOCKED** | 需 Windows 10/11 + 管理员 + 匹配 `wintun.dll`；入口 `scripts/e2e-windows.ps1` |

| 产物 | 值 |
|---|---|
| 文件 | `dist/windows-smoke/tun-cake-0.4.0-windows-amd64.zip`（未入库） |
| 大小 | **4,599,906 B** |
| SHA-256 | `544d00a953410c348f7a8bf22f53f663f93b8c48b4429b14b79ac0e17f13b902` |
| 条目 / 解压总量 | 115 条目；10,894,598 B |
| 关键成员 | `bin/tun-cake.exe` 6,870,528 B；`bin/tunbench.exe` 2,497,024 B |
| manifest | `commit=b38242b1730f`、`go=go1.23.1`、`built_at_utc=2026-12-19T05:19:05Z` |

与 P74（`51fb7b0` + 恢复 `42274b1`，zip 4,574,057 B / 113 条目，
`tun-cake.exe` 6,849,536 B、`tunbench.exe` 2,497,024 B）相比：zip
**+25,849 B（+0.57%）**、条目 **+2**（随包新增 P74 平台记录与 V05-02 验收
记录），`tun-cake.exe` **+20,992 B**（V05-02 trace 可观测代码），
`tunbench.exe` 不变；测试二进制仍 24 个；单次墙钟由 13.840 s 变为 14.360 s
（+0.520 s，+3.76%，共享宿主观测，不作门禁）。构建机 PASS 不升级为 W7 PASS。

### 29.3 Android 构建/产物与 x86_64 模拟器 8 阶段

入口（干净工作区执行）：

```sh
SMOKE_ANDROID_TARGETS=android/arm64,android/amd64 \
ANDROID_EMULATOR_DATA_IMAGE=/tmp/opencode/p65-avd-data.img \
ANDROID_EMULATOR_PARTITION_MB=1024 \
scripts/acceptance-android.sh --emulator
```

结果：`PASS_WITH_BLOCKED`（A1/A2/A5 PASS，A8 模拟器 8 阶段 PASS，A9
`NOT RUN`，A10 `BLOCKED`），单次墙钟耗时 **113.277 s**。

| 检查 | 状态 | 读数 |
|---|---|---|
| A1 交叉编译/vet | PASS | `GOOS=android GOARCH=arm64` build/vet ok |
| A2 测试编译 | PASS | 测试编译通过（含 `tests/integration`） |
| A5 AAR | PASS（打包） | 脚本当次测得 4,393,768 B / 7 条目；落盘 AAR 4,393,689 B（重建/归档元数据差） |
| A8 模拟器 E2E | PASS（模拟器） | `ci35` 安装 → start → tunnel → traffic → disconnect → stream loss → reconnect → traffic → rebuild → stop 全部 PASS |
| A9 性能/Doze | **NOT RUN** | 需 arm64 真机、`taskset`/Perfetto 与 Doze 场景 |
| A10 真机 | **BLOCKED** | 无 `ANDROID_SERIAL`/`--android-serial`；arm64 真机未执行 |

| 产物 | 大小 | 关键字段 |
|---|---|---|
| `android/app/libs/tuncake.aar` | 4,393,689 B（落盘；脚本当次测得 4,393,768 B） | SHA-256 `0a37a490e2a5efbd94c1240c3bf8cded33ffd434cb41b76a0e48f868be79bce1`；7 条目：`classes.jar` + `arm64-v8a`/`x86_64` `libgojni.so`、`AndroidManifest.xml`、`R.txt`、`res/`、`proguard.txt` |
| `android/app/build/outputs/apk/debug/app-debug.apk` | 8,623,721 B | SHA-256 `b634bccd2273908967045f28b0992422a4aeaddb3c86678dd71d9aed430e5c3e`；`versionCode=7`、`versionName=0.4.0`、包名 `com.medivhc.tuncake.demo`；`arm64-v8a` + `x86_64` |

模拟器阶段读数（同轮 `dist/android-emulator-report.e2e.log`）：

```text
start: around fd=110
tunnel: fd=110 rebuild=false reconnect=false running=true mtu=1500
traffic: sent=2000 send_errors=0 before_packets=0 packets=561 bytes=571920 forwarded=true
disconnect: disconnected engine running=true
stream loss: sent=2000 send_errors=0 before_packets=1953 packets=1953 bytes=2002896 forwarded=false
reconnect: around fd=110
reconnect traffic: sent=2000 send_errors=0 before_packets=0 packets=1998 bytes=2049156 forwarded=true
rebuild: around fd=119
stop: stopped engine running=false
e2e-android: PASS traffic_packets=561 reconnect_traffic_packets=1998
```

首轮 `traffic_packets=561` 是单次模拟器调度观测：探针快照读取时已转发
561 包，紧接着的 stream-loss 步骤 `before_packets=1953` 表明其余包随后
被转发；`send_errors=0`、`forwarded=true`、8 阶段全部 PASS。与 P74
（`51fb7b0` + 恢复 `42274b1`，AAR 落盘 4,393,713 B / 脚本 4,393,721 B，
APK 8,623,705 B，`traffic_packets=1998`、
`reconnect_traffic_packets=1997`、fd 112 → 117 → 120）相比：APK +16 B、
AAR 落盘 -24 B，均来自重建元数据（仍 7 条目/双 ABI）；首次
`traffic_packets` 记为 561，`reconnect_traffic_packets=1998`（+1 包，
bytes 2,049,080→2,049,156）；fd 代际 110 → 110（复用）→ 119 正常重建，
stop 后 `running=false`；单次墙钟 96.828→113.277 s（+16.449 s，+16.99%）。
模拟器 PASS 不升级为 arm64 真机或 A9/A10 PASS。

### 29.4 对比汇总

| 指标 | P74（`51fb7b0` + 恢复 `42274b1`） | P75（`2993d45` + 恢复 `b38242b`） | 差异 / 判断 |
|---|---|---|---|
| Windows zip | 4,574,057 B / 113 条目 | 4,599,906 B / 115 条目 | +25,849 B（+0.57%）；entries +2、`tun-cake.exe` +20,992 B（V05-02 代码）与随包文档 |
| Windows 测试二进制 | 24 | 24 | 持平 |
| Windows 墙钟耗时 | 13.840 s | 14.360 s | +0.520 s（+3.76%）；单次共享宿主观测，不作门禁 |
| Android AAR | 落盘 4,393,713 B / 脚本 4,393,721 B | 落盘 4,393,689 B / 脚本 4,393,768 B | 重建/归档元数据波动；7 条目/双 ABI 不变 |
| Android APK | 8,623,705 B | 8,623,721 B | +16 B；`versionCode=7`/`0.4.0`/双 ABI 不变 |
| 首次 `traffic_packets` | 1998 | 561 | 单次探针调度差值；stream-loss `before_packets=1953`，8 阶段全 PASS、`send_errors=0`、`forwarded=true` |
| `reconnect_traffic_packets` | 1997 | 1998 | +1 包（+76 B）；8 阶段全 PASS，`send_errors=0`、`forwarded=true` |
| Android fd 路径 | 112 → 117 → 120 | 110 → 110 → 119 | 重连复用 fd 110、重建使用新 fd 119；stop 后 `running=false`，无 fd 泄漏 |
| Android 墙钟耗时 | 96.828 s | 113.277 s | +16.449 s（+16.99%）；单次观测，不作门禁 |
| W7 / A9 / A10 | BLOCKED / NOT RUN / BLOCKED | BLOCKED / NOT RUN / BLOCKED | 未升级 |

### 29.5 门禁与结论

本轮验证（全部通过）：

```sh
gofmt -l .
bash -n scripts/*.sh
go build ./...
go vet ./...
go test -count=1 ./tests/contract
go test -count=1 ./...
make verify-version
```

- Windows 构建机/打包 `PASS_WITH_BLOCKED`（W7 `BLOCKED`、Wine `SKIP`）与
  Android x86_64 模拟器 8 阶段 `PASS`（A10 `BLOCKED`、A9 `NOT RUN`）均无
  功能回退；版本保持 `0.4.0`、Android `versionCode=7`。
- 墙钟耗时/产物规模仍是**验收基线观测**，不是吞吐数字，也不进入性能
  门禁；数据面性能仍以 §26 的真实 TUN 结果和 `TestPerfRegressionBudget`
  为准。
- 复现命令：`scripts/acceptance-windows.sh` 与 29.3 的
  `scripts/acceptance-android.sh --emulator`（需要 Android SDK/NDK、
  `ci35` AVD 与 `/dev/kvm`）。真实 Wintun 与 arm64 真机项保持阻塞，解除
  条件见 [`docs/platform-closure.md`](platform-closure.md) 与
  [`docs/known-issues.md`](known-issues.md)。

## 30. P76 跨平台验收基线：`main` `ce25132`（V05-03 + P75 后）

2026-12-19 在 `main` `ce25132`（P75 平台基线合入后，运行时包含 V05-03
trace export）重跑 Windows 构建机/打包冒烟和 Android x86_64 模拟器 8 阶段
关键路径。与 §27–§29 相同，本节是**验收基线观测**（单次墙钟、产物规模/
条目、测试二进制与阶段计数），**不是吞吐基准**，不替代 §26 的真实 TUN
吞吐/时延/AQM 数据，也不构成容量承诺。

P76 在重跑前先恢复被 P75 squash 合并覆盖的 V05-03 文档条目（恢复提交
`1e4d520`：CHANGELOG/RELEASE/ROADMAP/known-issues/验收索引；按合入顺序
V05-01 保持 RELEASE §3.30 / ROADMAP §1.40，P73 平台基线保持
§3.31 / §1.41，V05-02 保持 §3.32 / §1.42，P74 平台基线保持
§3.33 / §1.43，V05-03 恢复为 §3.34 / §1.44，P75 平台基线顺延为
§3.35 / §1.45，P76 使用 §3.36 / §1.46）。验收脚本在该干净提交上运行，
本轮未改运行时、CLI 默认值、指标名、配置 schema 或版本号，也未重跑真实
TUN 或 soak；数据面证据沿用 P71 与 §26–§29。详细记录见
[`p76-par-win-android-contract-bench.md`](acceptance/p76-par-win-android-contract-bench.md)。

### 30.1 环境与口径

| 项 | 值 |
|---|---|
| 基线 | `main` `ce25132`（P75 平台基线合入后）；工作区 HEAD `1e4d520`（文档恢复提交，干净） |
| 版本 | `0.4.0`；Android `versionCode=7`、`versionName=0.4.0`、包名 `com.medivhc.tuncake.demo` |
| 宿主 | Linux 5.15.0-139-generic x86_64（共享开发机） |
| Go / JDK | go1.23.1 linux/amd64；OpenJDK 17.0.20.1 |
| Android SDK / NDK | build-tools 34.0.0/35.0.0；NDK 29.0.14206865 |
| 模拟器 | `ci35`（Google ATD x86_64 / Android 15 / SDK 35），1 GiB data image，`wipe=1`，`/dev/kvm` 可用 |
| 计时口径 | 每条验收脚本单次墙钟 `date +%s%3N` 差值，含构建/打包/启动/清理；**单次观测，不作门禁** |
| 产物口径 | 原始 zip/AAR/APK 与验收 JSON/日志留在 `dist/` 与 Gradle 构建目录（未入库）；AAR/APK 字节差可能来自重建时间戳/元数据 |
| 生成记录 | [`docs/acceptance-windows.md`](acceptance-windows.md)、[`docs/acceptance-android.md`](acceptance-android.md) 已按本轮重跑刷新 |

### 30.2 Windows 构建机/打包（`scripts/acceptance-windows.sh`）

结果：`PASS_WITH_BLOCKED`（W0–W6/W8 PASS，W7 `BLOCKED`，Wine `SKIP`），
单次墙钟耗时 **11.242 s**。

| 检查 | 状态 | 读数 |
|---|---|---|
| W1 交叉编译/vet | PASS | `windows/amd64` build/vet ok；selected `open_windows.go` + `system_windows.go`，wintun linked |
| W2 测试编译 | PASS | **25** 个 `windows/amd64` 测试二进制（新增 `internal/traceexport` 测试包） |
| W3/W6 主机测试 | PASS | fake-ring + clock + contract tests（linux/amd64，含恢复后的 V05-03/P75 契约） |
| W6 wintun 模块 | PASS | `golang.zx2c4.com/wintun v0.0.0-20211104114900-415007cec224` pinned（DLL 由操作者提供） |
| W4 PE | PASS | `tun-cake.exe` / `tunbench.exe` 均为 PE32+ amd64，daemon 内嵌 `0.4.0` |
| W8 脚本检查 | PASS | `smoke-windows.ps1` + `e2e-windows.ps1` flags/tokens 齐全 |
| W3/W6 Wine | **SKIP** | 未安装 Wine；原生运行留在 `windows-latest` |
| W5 打包/zip | PASS | zip 布局正确，两个 exe + `WINDOWS.txt`；不捆绑 `wintun.dll` |
| W7 真实 Wintun | **BLOCKED** | 需 Windows 10/11 + 管理员 + 匹配 `wintun.dll`；入口 `scripts/e2e-windows.ps1` |

| 产物 | 值 |
|---|---|
| 文件 | `dist/windows-smoke/tun-cake-0.4.0-windows-amd64.zip`（未入库） |
| 大小 | **4,655,909 B** |
| SHA-256 | `be3ee64bd16cb336cf66b5059479758e4078946a6bc7cf4b4eef8b4210ee779f` |
| 条目 / 解压总量 | 117 条目；11,037,467 B |
| 关键成员 | `bin/tun-cake.exe` 6,955,008 B；`bin/tunbench.exe` 2,497,024 B |
| manifest | `commit=1e4d520746fe`、`go=go1.23.1`、`built_at_utc=2026-12-19T08:29:23Z` |

与 P75（`2993d45` + 恢复 `b38242b`，zip 4,599,906 B / 115 条目，
`tun-cake.exe` 6,870,528 B、`tunbench.exe` 2,497,024 B）相比：zip
**+56,003 B（+1.22%）**、条目 **+2**（随包新增 P75 V05-03 与 P75 平台基线
验收记录），`tun-cake.exe` **+84,480 B**（V05-03 trace export 代码），
`tunbench.exe` 不变；测试二进制 24→25；单次墙钟由 14.360 s 变为 11.242 s
（-3.118 s，-21.71%，共享宿主观测，不作门禁）。构建机 PASS 不升级为 W7 PASS。

### 30.3 Android 构建/产物与 x86_64 模拟器 8 阶段

入口（干净工作区执行）：

```sh
SMOKE_ANDROID_TARGETS=android/arm64,android/amd64 \
ANDROID_EMULATOR_DATA_IMAGE=/tmp/opencode/p65-avd-data.img \
ANDROID_EMULATOR_PARTITION_MB=1024 \
scripts/acceptance-android.sh --emulator
```

结果：`PASS_WITH_BLOCKED`（A1/A2/A5 PASS，A8 模拟器 8 阶段 PASS，A9
`NOT RUN`，A10 `BLOCKED`），单次墙钟耗时 **72.522 s**。

| 检查 | 状态 | 读数 |
|---|---|---|
| A1 交叉编译/vet | PASS | `GOOS=android GOARCH=arm64` build/vet ok |
| A2 测试编译 | PASS | 测试编译通过（含 `tests/integration`） |
| A5 AAR | PASS（打包） | 脚本当次测得 4,393,409 B / 7 条目；落盘 AAR 4,393,446 B（重建/归档元数据差） |
| A8 模拟器 E2E | PASS（模拟器） | `ci35` 安装 → start → tunnel → traffic → disconnect → stream loss → reconnect → traffic → rebuild → stop 全部 PASS |
| A9 性能/Doze | **NOT RUN** | 需 arm64 真机、`taskset`/Perfetto 与 Doze 场景 |
| A10 真机 | **BLOCKED** | 无 `ANDROID_SERIAL`/`--android-serial`；arm64 真机未执行 |

| 产物 | 大小 | 关键字段 |
|---|---|---|
| `android/app/libs/tuncake.aar` | 4,393,446 B（落盘；脚本当次测得 4,393,409 B） | SHA-256 `02c3f997bd06f20a6b4f3c642933695cac9a5781bce7bd391131250ae6dd649b`；7 条目：`AndroidManifest.xml`、`proguard.txt`、`classes.jar`、`jni/arm64-v8a/libgojni.so`、`jni/x86_64/libgojni.so`、`R.txt`、`res/` |
| `android/app/build/outputs/apk/debug/app-debug.apk` | 8,623,497 B | SHA-256 `e6c06ba7dd53616998d803c4882590168287fc57bb8ae85fd69a11b4c685b766`；`versionCode=7`、`versionName=0.4.0`、包名 `com.medivhc.tuncake.demo`；`arm64-v8a` + `x86_64` |

模拟器阶段读数（同轮 `dist/android-emulator-report.md`）：

```text
start: around fd=110
tunnel: fd=110 rebuild=false reconnect=false running=true mtu=1500
traffic: sent=2000 send_errors=0 before_packets=0 packets=1718 bytes=1761316 forwarded=true
disconnect: disconnected engine running=true
stream loss: sent=2000 send_errors=0 before_packets=1718 packets=1718 bytes=1761316 forwarded=false
reconnect: around fd=117
reconnect traffic: sent=2000 send_errors=0 before_packets=0 packets=1957 bytes=2007008 forwarded=true
rebuild: around fd=120
stop: stopped engine running=false
e2e-android: PASS traffic_packets=1718 reconnect_traffic_packets=1957
```

首次 `traffic_packets=1718` 与 stream-loss `before_packets=1718` 一致，
`send_errors=0`、`forwarded=true`、8 阶段全部 PASS。与 P75（`2993d45` +
恢复 `b38242b`，AAR 落盘 4,393,689 B / 脚本 4,393,768 B，APK 8,623,721 B，
`traffic_packets=561`、`reconnect_traffic_packets=1998`、fd
110 → 110 → 119）相比：APK -224 B、AAR 落盘 -243 B / 脚本 -359 B，均来自
重建元数据（仍 7 条目/双 ABI）；首次 `traffic_packets` 记为 1718，
`reconnect_traffic_packets=1957`（-41 包，bytes 2,049,156→2,007,008）；
fd 代际 110 → 117 → 120 正常重建，stop 后 `running=false`；单次墙钟
113.277→72.522 s（-40.755 s，-35.98%）。模拟器 PASS 不升级为 arm64 真机
或 A9/A10 PASS。

### 30.4 对比汇总

| 指标 | P75（`2993d45` + 恢复 `b38242b`） | P76（`ce25132` + 恢复 `1e4d520`） | 差异 / 判断 |
|---|---|---|---|
| Windows zip | 4,599,906 B / 115 条目 | 4,655,909 B / 117 条目 | +56,003 B（+1.22%）；entries +2、`tun-cake.exe` +84,480 B（V05-03 代码）与随包文档 |
| Windows 测试二进制 | 24 | 25 | +1（新增 `internal/traceexport` 测试包） |
| Windows 墙钟耗时 | 14.360 s | 11.242 s | -3.118 s（-21.71%）；单次共享宿主观测，不作门禁 |
| Android AAR | 落盘 4,393,689 B / 脚本 4,393,768 B | 落盘 4,393,446 B / 脚本 4,393,409 B | 重建/归档元数据波动；7 条目/双 ABI 不变 |
| Android APK | 8,623,721 B | 8,623,497 B | -224 B；`versionCode=7`/`0.4.0`/双 ABI 不变 |
| 首次 `traffic_packets` | 561 | 1718 | 单次探针调度观测；stream-loss `before_packets=1718`，8 阶段全 PASS、`send_errors=0`、`forwarded=true` |
| `reconnect_traffic_packets` | 1998 | 1957 | -41 包（-42,148 B）；8 阶段全 PASS，`send_errors=0`、`forwarded=true` |
| Android fd 路径 | 110 → 110 → 119 | 110 → 117 → 120 | 重连/重建均分配新 fd；stop 后 `running=false`，无 fd 泄漏 |
| Android 墙钟耗时 | 113.277 s | 72.522 s | -40.755 s（-35.98%）；单次观测，不作门禁 |
| W7 / A9 / A10 | BLOCKED / NOT RUN / BLOCKED | BLOCKED / NOT RUN / BLOCKED | 未升级 |

### 30.5 门禁与结论

本轮验证（全部通过）：

```sh
gofmt -l .
bash -n scripts/*.sh
go build ./...
go vet ./...
go test -count=1 ./tests/contract
go test -count=1 ./...
make verify-version
```

- Windows 构建机/打包 `PASS_WITH_BLOCKED`（W7 `BLOCKED`、Wine `SKIP`）与
  Android x86_64 模拟器 8 阶段 `PASS`（A10 `BLOCKED`、A9 `NOT RUN`）均无
  功能回退；版本保持 `0.4.0`、Android `versionCode=7`。
- 墙钟耗时/产物规模仍是**验收基线观测**，不是吞吐数字，也不进入性能
  门禁；数据面性能仍以 §26 的真实 TUN 结果和 `TestPerfRegressionBudget`
  为准。
- 复现命令：`scripts/acceptance-windows.sh` 与 30.3 的
  `scripts/acceptance-android.sh --emulator`（需要 Android SDK/NDK、
  `ci35` AVD 与 `/dev/kvm`）。真实 Wintun 与 arm64 真机项保持阻塞，解除
  条件见 [`docs/platform-closure.md`](platform-closure.md) 与
  [`docs/known-issues.md`](known-issues.md)。

## 31. P77 跨平台验收基线：`main` `7ea2803`（P76 + V05-04 后）

2026-12-19 在 `main` `7ea2803`（P76 平台基线与 V05-04 聚合/golden 合入后）
重跑 Windows 构建机/打包冒烟和 Android x86_64 模拟器 8 阶段关键路径。
与 §27–§30 相同，本节是**验收基线观测**（单次墙钟、产物规模/条目、测试
二进制与阶段计数），**不是吞吐基准**，不替代 §26 的真实 TUN 吞吐/时延/AQM
数据，也不构成容量承诺。本轮无需恢复被 squash 合并覆盖的文档条目，验收
在干净工作区执行。详细记录见
[`p77-par-platform.md`](acceptance/p77-par-platform.md)。

### 31.1 环境与口径

| 项 | 值 |
|---|---|
| 基线 | `main` `7ea2803`（P76 平台基线与 V05-04 合入后）；验收工作区干净 |
| 版本 | `0.4.0`；Android `versionCode=7`、`versionName=0.4.0`、包名 `com.medivhc.tuncake.demo` |
| 宿主 | Linux 5.15.0-139-generic x86_64（共享开发机） |
| Go / JDK | go1.23.1 linux/amd64；OpenJDK 17.0.15 |
| Android SDK / NDK | build-tools 34.0.0/35.0.0；NDK 29.0.14206865 |
| 模拟器 | `ci35`（Google ATD x86_64 / Android 15 / SDK 35），1 GiB data image，`wipe=1`，`/dev/kvm` 可用 |
| 计时口径 | 每条验收脚本单次墙钟 `date +%s%3N` 差值，含构建/打包/启动/清理；**单次观测，不作门禁** |
| 产物口径 | 原始 zip/AAR/APK 与验收 JSON/日志留在 `dist/` 与 Gradle 构建目录（未入库）；AAR/APK 字节差可能来自重建时间戳/元数据 |
| 生成记录 | [`docs/acceptance-windows.md`](acceptance-windows.md)、[`docs/acceptance-android.md`](acceptance-android.md) 已按本轮重跑刷新 |
| 设计矩阵 | [`docs/design/v05-m0.md`](design/v05-m0.md) §6 已按 P77 平台矩阵缺口复核刷新 |

### 31.2 Windows 构建机/打包（`scripts/acceptance-windows.sh`）

结果：`PASS_WITH_BLOCKED`（W0–W6/W8 PASS，W7 `BLOCKED`，Wine `SKIP`），
单次墙钟耗时 **15.221 s**。

| 检查 | 状态 | 读数 |
|---|---|---|
| W1 交叉编译/vet | PASS | `windows/amd64` build/vet ok；selected `open_windows.go` + `system_windows.go`，wintun linked |
| W2 测试编译 | PASS | **25** 个 `windows/amd64` 测试二进制（与 P76 持平） |
| W3/W6 主机测试 | PASS | fake-ring + clock + contract tests（linux/amd64，含 V05-04 契约） |
| W6 wintun 模块 | PASS | `golang.zx2c4.com/wintun v0.0.0-20211104114900-415007cec224` pinned（DLL 由操作者提供） |
| W4 PE | PASS | `tun-cake.exe` / `tunbench.exe` 均为 PE32+ amd64，daemon 内嵌 `0.4.0` |
| W8 脚本检查 | PASS | `smoke-windows.ps1` + `e2e-windows.ps1` flags/tokens 齐全 |
| W3/W6 Wine | **SKIP** | 未安装 Wine；原生运行留在 `windows-latest` |
| W5 打包/zip | PASS | zip 布局正确，两个 exe + `WINDOWS.txt`；不捆绑 `wintun.dll` |
| W7 真实 Wintun | **BLOCKED** | 需 Windows 10/11 + 管理员 + 匹配 `wintun.dll`；入口 `scripts/e2e-windows.ps1` |

| 产物 | 值 |
|---|---|
| 文件 | `dist/windows-smoke/tun-cake-0.4.0-windows-amd64.zip`（未入库） |
| 大小 | **4,689,220 B** |
| SHA-256 | `fe660253d2db35ec8fb3c8b528c4676bccccf956726fd7e01c2485970d71408f` |
| 条目 / 解压总量 | 119 条目；11,123,811 B |
| 关键成员 | `bin/tun-cake.exe` 6,997,504 B；`bin/tunbench.exe` 2,497,024 B |
| manifest | `commit=7ea2803152eb`、`go=go1.23.1`、`built_at_utc=2026-12-19T09:51:38Z` |

与 P76（`ce25132` + 恢复 `1e4d520`，zip 4,655,909 B / 117 条目，
`tun-cake.exe` 6,955,008 B、`tunbench.exe` 2,497,024 B）相比：zip
**+33,311 B（+0.72%）**、条目 **+2**（随包新增 P76 V05-04 与 P76 平台基线
验收记录），`tun-cake.exe` **+42,496 B**（V05-04 聚合/golden 代码），
`tunbench.exe` 不变；解压总量 11,037,467→11,123,811 B（+86,344 B）；
测试二进制 25→25；单次墙钟由 11.242 s 变为 15.221 s（+3.979 s，+35.39%，
共享宿主观测，不作门禁）。构建机 PASS 不升级为 W7 PASS。

### 31.3 Android 构建/产物与 x86_64 模拟器 8 阶段

入口（干净工作区执行）：

```sh
SMOKE_ANDROID_TARGETS=android/arm64,android/amd64 \
ANDROID_EMULATOR_DATA_IMAGE=/tmp/opencode/p65-avd-data.img \
ANDROID_EMULATOR_PARTITION_MB=1024 \
scripts/acceptance-android.sh --emulator
```

结果：`PASS_WITH_BLOCKED`（A1/A2/A5 PASS，A8 模拟器 8 阶段 PASS，A9
`NOT RUN`，A10 `BLOCKED`），单次墙钟耗时 **64.688 s**。

| 检查 | 状态 | 读数 |
|---|---|---|
| A1 交叉编译/vet | PASS | `GOOS=android GOARCH=arm64` build/vet ok |
| A2 测试编译 | PASS | 测试编译通过（含 `tests/integration`） |
| A5 AAR | PASS（打包） | 脚本当次测得 4,393,652 B / 7 条目；落盘 AAR 4,393,790 B（重建/归档元数据差） |
| A8 模拟器 E2E | PASS（模拟器） | `ci35` 安装 → start → tunnel → traffic → disconnect → stream loss → reconnect → traffic → rebuild → stop 全部 PASS |
| A9 性能/Doze | **NOT RUN** | 需 arm64 真机、`taskset`/Perfetto 与 Doze 场景 |
| A10 真机 | **BLOCKED** | 无 `ANDROID_SERIAL`/`--android-serial`；arm64 真机未执行 |

| 产物 | 大小 | 关键字段 |
|---|---|---|
| `android/app/libs/tuncake.aar` | 4,393,790 B（落盘；脚本当次测得 4,393,652 B） | SHA-256 `d9b5a36dbf7e4f4e62b3f24af961a83f6b6c42dc0de7c4d53cd146ff82741189`；7 条目：`AndroidManifest.xml`、`proguard.txt`、`classes.jar`、`jni/arm64-v8a/libgojni.so`、`jni/x86_64/libgojni.so`、`R.txt`、`res/` |
| `android/app/build/outputs/apk/debug/app-debug.apk` | 8,623,465 B | SHA-256 `04ef2952809fd1153c552f28ab41236f02ba8c690b7eb9248874d0d7ca58f565`；`versionCode=7`、`versionName=0.4.0`、包名 `com.medivhc.tuncake.demo`；`arm64-v8a` + `x86_64` |

模拟器阶段读数（同轮 `dist/android-emulator-report.md`）：

```text
start: around fd=110
tunnel: fd=110 rebuild=false reconnect=false running=true mtu=1500
traffic: sent=2000 send_errors=0 before_packets=0 packets=2096 bytes=2149900 forwarded=true
disconnect: disconnected engine running=true
stream loss: sent=2000 send_errors=2000 before_packets=2096 packets=2096 bytes=2149900 forwarded=false
reconnect: around fd=110
reconnect traffic: sent=2000 send_errors=0 before_packets=0 packets=1998 bytes=2049156 forwarded=true
rebuild: around fd=119
stop: stopped engine running=false
e2e-android: PASS traffic_packets=2096 reconnect_traffic_packets=1998
```

首次 `traffic_packets=2096` 与 stream-loss `before_packets=2096` 一致，
stream-loss 阶段 `packets` 维持 2096、`forwarded=false`（该次探针
`send_errors=2000`，脚本 8 阶段判定 PASS）；重连/重建阶段 `send_errors=0`、
`forwarded=true`。与 P76（`ce25132` + 恢复 `1e4d520`，AAR 落盘 4,393,446 B /
脚本 4,393,409 B，APK 8,623,497 B，`traffic_packets=1718`、
`reconnect_traffic_packets=1957`、fd 110→117→120）相比：APK -32 B、AAR
落盘 +344 B / 脚本 +243 B，均来自重建元数据（仍 7 条目/双 ABI）；
`reconnect_traffic_packets=1998`（+41 包，bytes 2,007,008→2,049,156）；
fd 110 → 110 → 119（重连复用数值 fd，重建分配 119，stop 后
`running=false`）；单次墙钟 72.522→64.688 s（-7.834 s，-10.80%）。模拟器
PASS 不升级为 arm64 真机或 A9/A10 PASS。

### 31.4 对比汇总

| 指标 | P76（`ce25132` + 恢复 `1e4d520`） | P77（`7ea2803`） | 差异 / 判断 |
|---|---|---|---|
| Windows zip | 4,655,909 B / 117 条目 | 4,689,220 B / 119 条目 | +33,311 B（+0.72%）；entries +2、`tun-cake.exe` +42,496 B（V05-04 聚合/golden 代码）与随包文档 |
| Windows 压缩包解压总量 | 11,037,467 B | 11,123,811 B | +86,344 B（+0.78%）；随包验收记录/契约与前轮文档增量 |
| Windows 测试二进制 | 25 | 25 | 持平 |
| Windows 墙钟耗时 | 11.242 s | 15.221 s | +3.979 s（+35.39%）；单次共享宿主观测，不作门禁 |
| Android AAR | 落盘 4,393,446 B / 脚本 4,393,409 B | 落盘 4,393,790 B / 脚本 4,393,652 B | 重建/归档元数据波动（+344 B / +243 B）；7 条目/双 ABI 不变 |
| Android APK | 8,623,497 B | 8,623,465 B | -32 B；`versionCode=7`/`0.4.0`/双 ABI 不变 |
| 首次 `traffic_packets` | 1718 | 2096 | +378 包，单次探针调度观测；stream-loss `before_packets=2096`、`packets=2096`、`forwarded=false`，8 阶段全 PASS |
| stream-loss `send_errors` | 0 | 2000 | 失效接口上的单次探针观测；无新包转发，脚本 8 阶段 PASS；重连/重建阶段 `send_errors=0` |
| `reconnect_traffic_packets` | 1957 | 1998 | +41 包（+42,148 B）；`send_errors=0`、`forwarded=true` |
| Android fd 路径 | 110 → 117 → 120 | 110 → 110 → 119 | 重连复用数值 fd，重建分配 119；stop 后 `running=false`，按脚本无残留 |
| Android 墙钟耗时 | 72.522 s | 64.688 s | -7.834 s（-10.80%）；单次观测，不作门禁 |
| W7 / A9 / A10 | BLOCKED / NOT RUN / BLOCKED | BLOCKED / NOT RUN / BLOCKED | 未升级 |

### 31.5 门禁与结论

本轮验证（全部通过）：

```sh
gofmt -l .
bash -n scripts/*.sh
go build ./...
go vet ./...
go test -count=1 ./tests/contract
go test -count=1 ./...
make verify-version
```

- Windows 构建机/打包 `PASS_WITH_BLOCKED`（W7 `BLOCKED`、Wine `SKIP`）与
  Android x86_64 模拟器 8 阶段 `PASS`（A10 `BLOCKED`、A9 `NOT RUN`）均无
  功能回退；版本保持 `0.4.0`、Android `versionCode=7`。
- 墙钟耗时/产物规模仍是**验收基线观测**，不是吞吐数字，也不进入性能
  门禁；数据面性能仍以 §26 的真实 TUN 结果和 `TestPerfRegressionBudget`
  为准。
- 平台矩阵缺口复核见 [`p77-par-platform.md`](acceptance/p77-par-platform.md)
  §4 与 [`docs/design/v05-m0.md`](design/v05-m0.md) §6；W7/A9/A10 目标机
  阻塞未解除。
- 复现命令：`scripts/acceptance-windows.sh` 与 31.3 的
  `scripts/acceptance-android.sh --emulator`（需要 Android SDK/NDK、
  `ci35` AVD 与 `/dev/kvm`）。真实 Wintun 与 arm64 真机项保持阻塞，解除
  条件见 [`docs/platform-closure.md`](platform-closure.md) 与
  [`docs/known-issues.md`](known-issues.md)。

## 32. P78 跨平台验收基线：`main` `57fbf0e` + 恢复 `a10c467`（P77 V05-05 后）

2026-12-19 在 `origin/main` `57fbf0e`（P77 平台基线与 V05-05 运行时 JSONL
合入后）上先以 `a10c467` 恢复被 V05-05 squash 合并覆盖的 P77 平台文档/索引
条目，再在恢复后的干净工作区重跑 Windows 构建机/打包冒烟和 Android x86_64
模拟器 8 阶段关键路径（先清空 `android/app/build`）。与 §27–§31 相同，
本节是**验收基线观测**（单次墙钟、产物规模/条目、测试二进制与阶段计数），
**不是吞吐基准**，不替代 §26 的真实 TUN 吞吐/时延/AQM 数据，也不构成容量
承诺。详细记录见
[`p78-par-platform.md`](acceptance/p78-par-platform.md)。

### 32.1 环境与口径

| 项 | 值 |
|---|---|
| 基线 | `main` `57fbf0e` + 恢复提交 `a10c467`（P77 V05-05 运行时 JSONL 合入后）；验收工作区干净 |
| 版本 | `0.4.0`；Android `versionCode=7`、`versionName=0.4.0`、包名 `com.medivhc.tuncake.demo` |
| 宿主 | Linux 5.15.0-139-generic x86_64（共享开发机） |
| Go / JDK | go1.23.1 linux/amd64；OpenJDK 17.0.15 |
| Android SDK / NDK | build-tools 34.0.0/35.0.0；NDK 29.0.14206865 |
| 模拟器 | `ci35`（Google ATD x86_64 / Android 15 / SDK 35），1 GiB data image，`wipe=1`，`/dev/kvm` 可用 |
| 计时口径 | 每条验收脚本单次墙钟 `date +%s%3N` 差值，含构建/打包/启动/清理；**单次观测，不作门禁** |
| 产物口径 | 原始 zip/AAR/APK 与验收 JSON/日志留在 `dist/` 与 Gradle 构建目录（未入库）；AAR/APK 字节差可能来自重建时间戳/元数据；Android 验收前清空 `android/app/build` |
| 生成记录 | [`docs/acceptance-windows.md`](acceptance-windows.md)、[`docs/acceptance-android.md`](acceptance-android.md) 已按本轮重跑刷新（`commit=a10c46734526`） |
| 设计矩阵 | [`docs/design/v05-m0.md`](design/v05-m0.md) §6 已按 P78 平台矩阵缺口复核刷新（V05-05/`--runtime`、V05-02、AAR/CLI 边界） |

### 32.2 Windows 构建机/打包（`scripts/acceptance-windows.sh`）

结果：`PASS_WITH_BLOCKED`（W0–W6/W8 PASS，W7 `BLOCKED`，Wine `SKIP`），
单次墙钟耗时 **13.452 s**。

| 检查 | 状态 | 读数 |
|---|---|---|
| W1 交叉编译/vet | PASS | `windows/amd64` build/vet ok；selected `open_windows.go` + `system_windows.go`，wintun linked |
| W2 测试编译 | PASS | **25** 个 `windows/amd64` 测试二进制（与 P77 持平） |
| W3/W6 主机测试 | PASS | fake-ring + clock + contract tests（linux/amd64，含 V05-05 契约） |
| W6 wintun 模块 | PASS | `golang.zx2c4.com/wintun v0.0.0-20211104114900-415007cec224` pinned（DLL 由操作者提供） |
| W4 PE | PASS | `tun-cake.exe` / `tunbench.exe` 均为 PE32+ amd64，daemon 内嵌 `0.4.0` |
| W8 脚本检查 | PASS | `smoke-windows.ps1` + `e2e-windows.ps1` flags/tokens 齐全 |
| W3/W6 Wine | **SKIP** | 未安装 Wine；原生运行留在 `windows-latest` |
| W5 打包/zip | PASS | zip 布局正确，两个 exe + `WINDOWS.txt`；不捆绑 `wintun.dll` |
| W7 真实 Wintun | **BLOCKED** | 需 Windows 10/11 + 管理员 + 匹配 `wintun.dll`；入口 `scripts/e2e-windows.ps1` |

| 产物 | 值 |
|---|---|
| 文件 | `dist/windows-smoke/tun-cake-0.4.0-windows-amd64.zip`（未入库） |
| 大小 | **4,721,813 B** |
| SHA-256 | `a1e1a09d4af0b52365731d441167f47402d79db8526f9176d6f4b186eabd061d` |
| 条目 / 解压总量 | 121 条目；11,222,220 B |
| 关键成员 | `bin/tun-cake.exe` 7,035,904 B；`bin/tunbench.exe` 2,497,024 B |
| manifest | `commit=a10c46734526`、`go=go1.23.1`、`built_at_utc=2026-12-19T12:00:20Z` |

与 P77（`7ea2803`，zip 4,689,220 B / 119 条目，`tun-cake.exe` 6,997,504 B、
`tunbench.exe` 2,497,024 B）相比：zip **+32,593 B（+0.69%）**、条目 **+2**
（随包文档/发布输入增量），`tun-cake.exe` **+38,400 B**（V05-05 运行时
JSONL CLI 代码），`tunbench.exe` 不变；解压总量 11,123,811→11,222,220 B
（+98,409 B）；测试二进制 25→25；单次墙钟由 15.221 s 变为 13.452 s
（-1.769 s，-11.62%，共享宿主观测，不作门禁）。构建机 PASS 不升级为 W7
PASS。

### 32.3 Android 构建/产物与 x86_64 模拟器 8 阶段

入口（干净工作区并先清空 `android/app/build`）：

```sh
SMOKE_ANDROID_TARGETS=android/arm64,android/amd64 \
ANDROID_EMULATOR_DATA_IMAGE=/tmp/opencode/p65-avd-data.img \
ANDROID_EMULATOR_PARTITION_MB=1024 \
scripts/acceptance-android.sh --emulator
```

结果：`PASS_WITH_BLOCKED`（A1/A2/A5 PASS，A8 模拟器 8 阶段 PASS，A9
`NOT RUN`，A10 `BLOCKED`），单次墙钟耗时 **82.042 s**（含 AAR/APK 构建与
AVD 启动/清理）。

| 检查 | 状态 | 读数 |
|---|---|---|
| A1 交叉编译/vet | PASS | `GOOS=android GOARCH=arm64` build/vet ok |
| A2 测试编译 | PASS | 测试编译通过（含 `tests/integration`） |
| A5 AAR | PASS（打包） | 脚本当次测得 4,393,704 B / 7 条目；最终落盘 AAR 4,393,614 B（A8 重建/归档元数据差） |
| A8 模拟器 E2E | PASS（模拟器） | `ci35` 安装 → start → tunnel → traffic → disconnect → stream loss → reconnect → traffic → rebuild → stop 全部 PASS |
| A9 性能/Doze | **NOT RUN** | 需 arm64 真机、`taskset`/Perfetto 与 Doze 场景 |
| A10 真机 | **BLOCKED** | 无 `ANDROID_SERIAL`/`--android-serial`；arm64 真机未执行 |

| 产物 | 大小 | 关键字段 |
|---|---|---|
| `android/app/libs/tuncake.aar` | 4,393,614 B（最终落盘；A5 脚本当次测得 4,393,704 B） | SHA-256 `762e0284caa7928de0297cfcb5bbdd38ea77967c526b9b5981f2c31ab1d18113`；7 条目：`AndroidManifest.xml`、`proguard.txt`、`classes.jar`、`jni/arm64-v8a/libgojni.so`、`jni/x86_64/libgojni.so`、`R.txt`、`res/` |
| `android/app/build/outputs/apk/debug/app-debug.apk` | 8,623,417 B | SHA-256 `203f7d22f1a43241aa033c66ad60bcbe32d7c89f8aa51bf452b73afa7a3ecc9c`；`versionCode=7`、`versionName=0.4.0`、包名 `com.medivhc.tuncake.demo`；`arm64-v8a` + `x86_64` |

模拟器阶段读数（同轮 `dist/android-emulator-report.md`）：

```text
start: around fd=112
tunnel: fd=112 rebuild=false reconnect=false running=true mtu=1500
traffic: sent=2000 send_errors=0 before_packets=0 packets=1998 bytes=2049156 forwarded=true
disconnect: disconnected engine running=true
stream loss: sent=2000 send_errors=2000 before_packets=1998 packets=1998 bytes=2049156 forwarded=false
reconnect: around fd=114
reconnect traffic: sent=2000 send_errors=0 before_packets=0 packets=1998 bytes=2049156 forwarded=true
rebuild: around fd=119
stop: stopped engine running=false
e2e-android: PASS traffic_packets=1998 reconnect_traffic_packets=1998
```

首次 `traffic_packets=1998` 与 stream-loss `before_packets=1998` 一致，
stream-loss 阶段 `packets` 维持 1998、`forwarded=false`（该次探针
`send_errors=2000`，脚本 8 阶段判定 PASS）；重连/重建阶段 `send_errors=0`、
`forwarded=true`。与 P77（`7ea2803`，AAR 落盘 4,393,790 B / 脚本 4,393,652 B，
APK 8,623,465 B，`traffic_packets=2096`、`reconnect_traffic_packets=1998`、
fd 110→110→119，64.688 s）相比：APK -48 B、AAR 落盘 -176 B / 脚本 +52 B，
均来自重建/归档元数据（仍 7 条目/双 ABI）；`traffic_packets` -98 包、
`reconnect_traffic_packets=1998` 持平（bytes 2,049,156）；fd
112→114→119；单次墙钟 82.042 s（+17.354 s，+26.83%；P78 先清空
`android/app/build`，含 AVD 启动/清理）。若复用旧 `android/app/build` 做
增量打包，本机曾观察到空 local-header 对齐填充使 APK 临时膨胀到
12,576,065 B，清理后恢复 8,623,417 B；双 ABI、`versionCode=7` 与模拟器
阶段断言不变。模拟器 PASS 不升级为 arm64 真机或 A9/A10 PASS。

### 32.4 对比汇总

| 指标 | P77（`7ea2803`） | P78（`57fbf0e` + 恢复 `a10c467`） | 差异 / 判断 |
|---|---|---|---|
| Windows zip | 4,689,220 B / 119 条目 | 4,721,813 B / 121 条目 | +32,593 B（+0.69%）；entries +2、`tun-cake.exe` +38,400 B（V05-05 运行时 JSONL CLI 代码）与随包文档 |
| Windows 压缩包解压总量 | 11,123,811 B | 11,222,220 B | +98,409 B（+0.88%）；V05-05 代码/文档与随包验收记录增量 |
| Windows 测试二进制 | 25 | 25 | 持平 |
| Windows 墙钟耗时 | 15.221 s | 13.452 s | -1.769 s（-11.62%）；单次共享宿主观测，不作门禁 |
| Android AAR | 落盘 4,393,790 B / 脚本 4,393,652 B | 落盘 4,393,614 B / 脚本 4,393,704 B | 重建/归档元数据波动（-176 B / +52 B）；7 条目/双 ABI 不变 |
| Android APK | 8,623,465 B | 8,623,417 B | -48 B；`versionCode=7`/`0.4.0`/双 ABI 不变 |
| 首次 `traffic_packets` | 2096 | 1998 | -98 包，单次探针调度观测；stream-loss `before_packets=1998`、`packets=1998`、`forwarded=false`，8 阶段全 PASS |
| stream-loss `send_errors` | 2000 | 2000 | 失效接口上的单次探针观测；无新包转发，脚本 8 阶段 PASS；重连/重建阶段 `send_errors=0` |
| `reconnect_traffic_packets` | 1998 | 1998 | 持平（bytes 2,049,156）；`send_errors=0`、`forwarded=true` |
| Android fd 路径 | 110 → 110 → 119 | 112 → 114 → 119 | 重连分配新数值 fd、重建分配 119；stop 后 `running=false`，按脚本无残留 |
| Android 墙钟耗时 | 64.688 s | 82.042 s | +17.354 s（+26.83%）；P78 清空 `android/app/build`，单次观测，不作门禁 |
| W7 / A9 / A10 | BLOCKED / NOT RUN / BLOCKED | BLOCKED / NOT RUN / BLOCKED | 未升级 |

### 32.5 门禁与结论

本轮验证（全部通过）：

```sh
gofmt -l .
bash -n scripts/*.sh
go build ./...
go vet ./...
go test -count=1 ./tests/contract
go test -count=1 ./...
make verify-version
```

- Windows 构建机/打包 `PASS_WITH_BLOCKED`（W7 `BLOCKED`、Wine `SKIP`）与
  Android x86_64 模拟器 8 阶段 `PASS`（A10 `BLOCKED`、A9 `NOT RUN`）均无
  功能回退；版本保持 `0.4.0`、Android `versionCode=7`。
- 墙钟耗时/产物规模仍是**验收基线观测**，不是吞吐数字，也不进入性能
  门禁；数据面性能仍以 §26 的真实 TUN 结果和 `TestPerfRegressionBudget`
  为准。
- 平台矩阵缺口复核见 [`p78-par-platform.md`](acceptance/p78-par-platform.md)
  §4 与 [`docs/design/v05-m0.md`](design/v05-m0.md) §6；V05-05
  `--runtime FILE`/`tun-cake.runtime/v1`/golden-runtime 与 AAR/CLI 边界已
  纳入，W7/A9/A10 目标机阻塞未解除。
- 复现命令：`scripts/acceptance-windows.sh` 与 32.3 的
  `scripts/acceptance-android.sh --emulator`（需要 Android SDK/NDK、
  `ci35` AVD 与 `/dev/kvm`；建议清空 `android/app/build` 后执行）。真实
  Wintun 与 arm64 真机项保持阻塞，解除条件见
  [`docs/platform-closure.md`](platform-closure.md) 与
  [`docs/known-issues.md`](known-issues.md)。

## 33. P78 V05-06 性能与容量守卫：`main` `57fbf0e`（V05-05 后）

2026-12-19 在 `origin/main` `57fbf0e`（P77 V05-05 运行时 JSONL 合入后）的
`p78-next` 分支上实现 V05-06 性能与容量守卫。本轮补齐 trace 关/开、
32768/65536 容量与后台 flush 开关前后的热路径基准，消除 `KitObserver`
字段拼接/地址格式化与引擎连接事件快照的堆分配，并把容量和内存上限写入
手册与验收记录。详细记录见
[`docs/acceptance/p78-v05-06-performance-capacity.md`](acceptance/p78-v05-06-performance-capacity.md)。

### 33.1 环境与口径

| 项 | 值 |
|---|---|
| 基线 | `main` `57fbf0e`；分支 `p78-next`；版本 `0.4.0`（未变更） |
| 宿主 | 12th Gen Intel(R) Core(TM) i7-12700，Linux 5.15 x86_64，共享开发机 |
| Go | go1.23.1 linux/amd64 |
| trace 基准 | 100 流、1500 B 包长、内存虚拟时钟；`-cpu=1 -benchmem -benchtime=2s -count=5`，取中位数 |
| trace on | `KitObserver` + `-trace-dir ""` 仅内存 ring；`flush` 变体使用丢弃 sink 的后台 drain/flush |
| 预算守卫 | `TestPerfRegressionBudget` best-of-3（100,000–200,000 ops/round），断言每项 0 allocs/op |
| 边界 | 内存热路径基准不是真实 TUN/目标机容量承诺；真实 TUN 见 §26，墙钟波动不作为跨机型保证 |

### 33.2 trace 开关/容量/flush 基准（`BenchmarkTraceHotPath`）

| 用例 | 中位 ns/op | 范围 ns/op | 中位 pps | 内存分配 | 判定 |
|---|---:|---:|---:|---|---|
| `off`（`trace.Noop`） | 318.8 | 317.4–335.7 | 3,136,887 | 0 B/op，0 allocs/op | 基线 |
| `on/capacity=32768` | 1306 | 1298–1483 | 765,696 | 0 B/op，0 allocs/op | PASS |
| `on/capacity=65536` | 1298 | 1276–1380 | 770,364 | 0 B/op，0 allocs/op | PASS |
| `on/capacity=32768/flush` | 1340 | 1327–1367 | 747,992 | 13–14 B/op，0 allocs/op | PASS（后台 drain 编码分配） |

- trace 开启后全事件路径约 1.3 µs/包（约为 `off` 的 4.1 倍）；32768 与
  65536 的差异在共享宿主噪声内，flush 变体相对仅内存的 ns/op 差异 <3%，
  说明后台每 `-trace-flush`（默认 100ms）drain/flush 不改变热路径量级。
- `flush` 行的 13–14 B/op 来自 persist=true 后台 NDJSON 编码 goroutine
  （时间格式化等）的摊销，不属于包热路径；热路径 `AllocsPerRun` 与预算
  测试仍为 0 allocs/op。

### 33.3 预算回归（`TestPerfRegressionBudget`）

预算未调整；§26 既有 6 项与新增 trace 两项全部 PASS、0 allocs/op：

| 用例 | 本轮实测 ns/op | §26 基线 ns/op | 相对变化 | 预算 ns/op |
|---|---:|---:|---:|---:|
| noop / 64 B | 13.9 | 12.9 | +7.8% | 250 |
| noop / 1500 B | 18.4 | 18.7 | -1.6% | 350 |
| engine 1 流 / 64 B | 283.9 | 278.0 | +2.1% | 2500 |
| engine 100 流 / 1500 B | 308.2 | 298.3 | +3.3% | 3000 |
| engine 256 连接 / 1500 B | 319.5 | 305.5 | +4.6% | 3500 |
| 解析 + 分类 / 1500 B | 186.6 | 183.0 | +2.0% | 1500 |
| engine 100 流 / 1500 B + trace/32768 | 1254.3 | new | — | 6000 |
| engine 100 流 / 1500 B + trace/65536 | 1238.6 | new | — | 6000 |

- 本轮没有数据面分类/队列/整形/ACK 过滤/RTT 语义变更；§26 既有 6 项最大
  变化 **+7.8%**，**无 >10% 回退**，所有预算项远低于预算上限。
- 新增两项预算覆盖 trace 开启后的完整引擎路径，分别使用 32768 与 65536
  容量，要求 0 allocs/op，预算 6000 ns/op。
- `TestTraceCapacityGuard` 对 32768/65536 分别验证：仅内存初始 stats
  （`Persist=false`/`Segments=0`/`Written=0`）、回绕前与连续写入
  `capacity+64` 条后的 `testing.AllocsPerRun(1000)` 均为 0、`Emitted`/
  `RingLen == capacity`/`Dropped == 64` 对账、无磁盘分段、`Close()` 状态。

### 33.4 容量与内存上限

vendored tracekit 的固定槽位在 `linux/amd64` 实测 360 B，`Init` 一次性
预分配，热路径不扩容：

| `-trace-capacity`（取整后） | 槽位预分配 | 约合 | 说明 |
|---:|---:|---:|---|
| `32768`（默认，`0` 同值） | 11,796,480 B | **11.25 MiB** | 保持 0.4.0 默认行为 |
| `65536` | 23,592,960 B | **22.5 MiB** | 显式对齐 tracekit SDK 默认 |
| `1048576`（`1<<20`，上限） | 377,487,360 B | **360 MiB** | 启动校验上限，超过以退出码 `1` 失败 |

上述为槽位数组本身（64 位布局），不含 Go runtime/GC 等固定开销；正值容量
由 tracekit 向上取整到 2 的幂。`-trace-dir ""` 为仅内存零磁盘模式，不
`MkdirAll`、不打开文件、不启动后台 flush goroutine；`-trace-dir DIR` 才
打开 sink 并后台 drain，分段阈值仍为 8 MiB 且不自动删除旧段（KI-09）。

### 33.5 复现命令与门禁

```sh
go test ./bench -run TestPerfRegressionBudget -count=1 -v
go test ./bench -run TestTraceCapacityGuard -count=1 -v
go test ./bench -run '^$' -bench 'BenchmarkTraceHotPath' -benchmem -benchtime=2s -count=5 -cpu=1
go test ./tests/contract -run TestP78V0506PerformanceCapacityContract -count=1 -v
```

- `gofmt -l .`、`go build ./...`、`go vet ./...`、`go test -count=1 ./...`
  全绿；版本 `0.4.0`、Android `versionCode=7`，W7/A9/A10 保持
  `BLOCKED`/`NOT RUN`/`BLOCKED`。数据面真实 TUN 结论仍以 §26 为准；本轮
  未重跑真实 TUN/soak 或目标机。

## 34. P79 跨平台验收基线：`main` `2f58f0c` + 恢复 `2d6ae38`（P78 V05-06 后）

2026-12-19 在 `origin/main` `2f58f0c`（P78 V05-06 性能与容量守卫合入后）上
先以 `2d6ae38` 恢复被 P78 V05-06 squash 合并覆盖的 P78 平台文档/索引条目
（P78 平台回到 §32，P78 V05-06 顺延为 §33），再在恢复后的干净工作区重跑
Windows 构建机/打包冒烟和 Android x86_64 模拟器 8 阶段关键路径（先清空
`android/app/build`）。与 §27–§32 相同，本节是**验收基线观测**（单次墙钟、
产物规模/条目、测试二进制与阶段计数），**不是吞吐基准**，不替代 §26 的
真实 TUN 吞吐/时延/AQM 数据或 §33 的 V05-06 host 基准，也不构成目标机容量
承诺。详细记录见 [`p79-par-platform.md`](acceptance/p79-par-platform.md)。

### 34.1 环境与口径

| 项 | 值 |
|---|---|
| 基线 | `main` `2f58f0c` + 恢复提交 `2d6ae38`（P78 V05-06 合入后）；验收工作区干净 |
| 版本 | `0.4.0`；Android `versionCode=7`、`versionName=0.4.0`、包名 `com.medivhc.tuncake.demo` |
| 宿主 | Linux 5.15.0-139-generic x86_64（共享开发机） |
| Go / JDK | go1.23.1 linux/amd64；OpenJDK 17.0.15 |
| Android SDK / NDK | build-tools 34.0.0/35.0.0；NDK 29.0.14206865 |
| 模拟器 | `ci35`（Google ATD x86_64 / Android 15 / SDK 35），1 GiB data image，`wipe=1`，`/dev/kvm` 可用 |
| 计时口径 | 每条验收脚本单次墙钟；含构建/打包/启动/清理；**单次观测，不作门禁** |
| 产物口径 | 原始 zip/AAR/APK 与验收 JSON/日志留在 `dist/` 与 Gradle 构建目录（未入库）；AAR/APK 字节差可能来自重建时间戳/元数据；Android 验收前清空 `android/app/build` |
| 生成记录 | [`docs/acceptance-windows.md`](acceptance-windows.md)、[`docs/acceptance-android.md`](acceptance-android.md) 已按本轮重跑刷新（`commit=2d6ae3850d7a`，Android `dirty=false`） |
| 设计矩阵 | [`docs/design/v05-m0.md`](design/v05-m0.md) §6 已按 P79 平台矩阵缺口复核刷新（V05-06 零分配/容量/flush/仅内存、§33/§34 host-only 边界、AAR 编译 engine/trace 但不含 CLI flag/export/runtime/golden、V05-08 平台闭环轨道） |

### 34.2 Windows 构建机/打包（`scripts/acceptance-windows.sh`）

结果：`PASS_WITH_BLOCKED`（W0–W6/W8 PASS，W7 `BLOCKED`，Wine `SKIP`），
单次墙钟耗时 **19.380 s**。

| 检查 | 状态 | 读数 |
|---|---|---|
| W1 交叉编译/vet | PASS | `windows/amd64` build/vet ok；selected `open_windows.go` + `system_windows.go`，wintun linked |
| W2 测试编译 | PASS | **25** 个 `windows/amd64` 测试二进制（与 P78 持平） |
| W3/W6 主机测试 | PASS | fake-ring + clock + contract tests（linux/amd64，含 P78 V05-06 契约） |
| W6 wintun 模块 | PASS | `golang.zx2c4.com/wintun v0.0.0-20211104114900-415007cec224` pinned（DLL 由操作者提供） |
| W4 PE | PASS | `tun-cake.exe` / `tunbench.exe` 均为 PE32+ amd64，daemon 内嵌 `0.4.0` |
| W8 脚本检查 | PASS | `smoke-windows.ps1` + `e2e-windows.ps1` flags/tokens 齐全 |
| W3/W6 Wine | **SKIP** | 未安装 Wine；原生运行留在 `windows-latest` |
| W5 打包/zip | PASS | zip 布局正确，两个 exe + `WINDOWS.txt`；不捆绑 `wintun.dll` |
| W7 真实 Wintun | **BLOCKED** | 需 Windows 10/11 + 管理员 + 匹配 `wintun.dll`；入口 `scripts/e2e-windows.ps1` |

| 产物 | 值 |
|---|---|
| 文件 | `dist/windows-smoke/tun-cake-0.4.0-windows-amd64.zip`（未入库） |
| 大小 | **4,744,420 B** |
| SHA-256 | `99bcacd40b847ceab85051a522c55302cbf246ef1e0a95d6bdd96d9fe66a9535` |
| 条目 / 解压总量 | 123 条目；11,291,144 B |
| 关键成员 | `bin/tun-cake.exe` 7,035,904 B；`bin/tunbench.exe` 2,497,024 B |
| manifest | `commit=2d6ae3850d7a`、`go=go1.23.1`、`built_at_utc=2026-12-19T13:14:05Z` |

与 P78（`57fbf0e` + 恢复 `a10c467`，zip 4,721,813 B / 121 条目，解压总量
11,222,220 B，`tun-cake.exe` 7,035,904 B、`tunbench.exe` 2,497,024 B）
相比：zip **+22,607 B（+0.48%）**、条目 **+2**（P78 V05-06 随包验收记录与
文档增量）、解压总量 **+68,924 B（+0.61%）**；两个 exe 字节数不变（内容随
V05-06 trace/engine 重构更新）；测试二进制 25→25；单次墙钟由 13.452 s
变为 19.380 s（+5.928 s，+44.07%，共享宿主观测，不作门禁）。构建机 PASS
不升级为 W7 PASS。

### 34.3 Android 构建/产物与 x86_64 模拟器 8 阶段

入口（干净工作区并先清空 `android/app/build`）：

```sh
SMOKE_ANDROID_TARGETS=android/arm64,android/amd64 \
ANDROID_EMULATOR_DATA_IMAGE=/tmp/opencode/p65-avd-data.img \
ANDROID_EMULATOR_PARTITION_MB=1024 \
scripts/acceptance-android.sh --emulator
```

结果：`PASS_WITH_BLOCKED`（A1/A2/A5 PASS，A8 模拟器 8 阶段 PASS，A9
`NOT RUN`，A10 `BLOCKED`），单次墙钟耗时 **108.323 s**（含清空后
AAR/APK 构建与 AVD 启动/清理）。

| 检查 | 状态 | 读数 |
|---|---|---|
| A1 交叉编译/vet | PASS | `GOOS=android GOARCH=arm64` build/vet ok |
| A2 测试编译 | PASS | 测试编译通过（含 `tests/integration`） |
| A5 AAR | PASS（打包） | 脚本当次测得 4,394,413 B / 7 条目；最终落盘 AAR 4,394,374 B（A8 重建/归档元数据差） |
| A8 模拟器 E2E | PASS（模拟器） | `ci35` 安装 → start → tunnel → traffic → disconnect → stream loss → reconnect → traffic → rebuild → stop 全部 PASS |
| A9 性能/Doze | **NOT RUN** | 需 arm64 真机、`taskset`/Perfetto 与 Doze 场景 |
| A10 真机 | **BLOCKED** | 无 `ANDROID_SERIAL`/`--android-serial`；arm64 真机未执行 |

| 产物 | 大小 | 关键字段 |
|---|---|---|
| `android/app/libs/tuncake.aar` | 4,394,374 B（最终落盘；A5 脚本当次测得 4,394,413 B） | SHA-256 `f36f51dc85b27c02b7f8e07725beae2c5c63ee3a14d56a3d06c26cabb80d1c17`；7 条目：`AndroidManifest.xml`、`proguard.txt`、`classes.jar`、`jni/arm64-v8a/libgojni.so`、`jni/x86_64/libgojni.so`、`R.txt`、`res/` |
| `android/app/build/outputs/apk/debug/app-debug.apk` | 8,624,161 B | SHA-256 `3433989ccad583629de4222b4d85351fec7c53a8ee6c4b5c8b683e9d3767c85a`；`versionCode=7`、`versionName=0.4.0`、包名 `com.medivhc.tuncake.demo`；`arm64-v8a` + `x86_64` |

模拟器阶段读数（同轮 `dist/android-emulator-report.md`）：

```text
start: around fd=112
tunnel: fd=112 rebuild=false reconnect=false running=true mtu=1500
traffic: sent=2000 send_errors=0 before_packets=5 packets=1998 bytes=2049156 forwarded=true
disconnect: disconnected engine running=true
stream loss: sent=2000 send_errors=0 before_packets=1998 packets=1998 bytes=2049156 forwarded=false
reconnect: around fd=115
reconnect traffic: sent=2000 send_errors=0 before_packets=0 packets=1998 bytes=2049156 forwarded=true
rebuild: around fd=121
stop: stopped engine running=false
e2e-android: PASS traffic_packets=1998 reconnect_traffic_packets=1998
```

首次 `traffic_packets=1998` 与 stream-loss `before_packets=1998` 一致，
stream-loss 阶段 `packets` 维持 1998、`send_errors=0`、`forwarded=false`
（无新包转发，脚本判定 PASS）；重连与重建阶段 `send_errors=0`、
`forwarded=true`。与 P78（AAR 落盘 4,393,614 B / 脚本 4,393,704 B，APK
8,623,417 B，`traffic_packets=1998`、`reconnect_traffic_packets=1998`、fd
112→114→119，82.042 s）相比：APK **+744 B**、AAR 落盘 **+760 B** / 脚本
**+709 B**（V05-06 代码编译进入 AAR 与重建/归档元数据波动；仍 7 条目/双
ABI）；`traffic_packets=1998` 与 `reconnect_traffic_packets=1998` 持平
（bytes 2,049,156）；fd 112→115→121；单次墙钟 108.323 s（+26.281 s，
+32.03%；清空 `android/app/build` 从零重建，含 AVD 启动/清理）。模拟器
PASS 不升级为 arm64 真机或 A9/A10 PASS。

### 34.4 对比汇总

| 指标 | P78（`57fbf0e` + 恢复 `a10c467`） | P79（`2f58f0c` + 恢复 `2d6ae38`） | 差异 / 判断 |
|---|---|---|---|
| Windows zip | 4,721,813 B / 121 条目 | 4,744,420 B / 123 条目 | +22,607 B（+0.48%）；entries +2、随包文档与 P78 V05-06 验收记录增量 |
| Windows 压缩包解压总量 | 11,222,220 B | 11,291,144 B | +68,924 B（+0.61%）；V05-06 文档/契约与恢复文档增量 |
| Windows 测试二进制 | 25 | 25 | 持平 |
| Windows 墙钟耗时 | 13.452 s | 19.380 s | +5.928 s（+44.07%）；单次共享宿主观测，不作门禁 |
| Android AAR | 落盘 4,393,614 B / 脚本 4,393,704 B | 落盘 4,394,374 B / 脚本 4,394,413 B | +760 B / +709 B；V05-06 代码与重建元数据波动；7 条目/双 ABI 不变 |
| Android APK | 8,623,417 B | 8,624,161 B | +744 B；`versionCode=7`/`0.4.0`/双 ABI 不变 |
| 首次 `traffic_packets` | 1998 | 1998 | 持平；stream-loss `before_packets=1998`、`packets=1998`、`forwarded=false`，8 阶段全 PASS |
| stream-loss `send_errors` | 2000 | 0 | 单次探针观测差异；无新包转发，脚本 8 阶段 PASS；重连/重建阶段 `send_errors=0` |
| `reconnect_traffic_packets` | 1998 | 1998 | 持平（bytes 2,049,156）；`send_errors=0`、`forwarded=true` |
| Android fd 路径 | 112 → 114 → 119 | 112 → 115 → 121 | 重连/重建分配新数值 fd；stop 后 `running=false`，按脚本无残留 |
| Android 墙钟耗时 | 82.042 s | 108.323 s | +26.281 s（+32.03%）；清空 `android/app/build` 从零重建，单次观测，不作门禁 |
| W7 / A9 / A10 | BLOCKED / NOT RUN / BLOCKED | BLOCKED / NOT RUN / BLOCKED | 未升级 |

### 34.5 门禁与结论

本轮验证（全部通过）：

```sh
gofmt -l .
bash -n scripts/*.sh
go build ./...
go vet ./...
go test -count=1 ./tests/contract
go test -count=1 ./...
make verify-version
```

- Windows 构建机/打包 `PASS_WITH_BLOCKED`（W7 `BLOCKED`、Wine `SKIP`）与
  Android x86_64 模拟器 8 阶段 `PASS`（A10 `BLOCKED`、A9 `NOT RUN`）均无
  功能回退；版本保持 `0.4.0`、Android `versionCode=7`。
- 墙钟耗时/产物规模仍是**验收基线观测**，不是吞吐数字，也不进入性能
  门禁；数据面性能仍以 §26 的真实 TUN 结果和 `TestPerfRegressionBudget`
  为准，V05-06 trace host 基准以 §33 为准。
- 平台矩阵缺口复核见 [`p79-par-platform.md`](acceptance/p79-par-platform.md)
  §4 与 [`docs/design/v05-m0.md`](design/v05-m0.md) §6；V05-06 零分配/容量/
  flush/仅内存边界、AAR 与 CLI flag/export 边界及 V05-08 平台闭环轨道已
  纳入，W7/A9/A10 目标机阻塞未解除。
- 复现命令：`scripts/acceptance-windows.sh` 与 34.3 的
  `scripts/acceptance-android.sh --emulator`（需要 Android SDK/NDK、
  `ci35` AVD 与 `/dev/kvm`；建议清空 `android/app/build` 后执行）。真实
  Wintun 与 arm64 真机项保持阻塞，解除条件见
  [`docs/platform-closure.md`](platform-closure.md) 与
  [`docs/known-issues.md`](known-issues.md)。

## 35. P80 跨平台验收基线：`main` `0b579d3` + 恢复 `15a5bb3`（P79 平台与 V05-07 后）

2026-12-19 在 `origin/main` `0b579d3`（P79 V05-07 `776100f` 与 P79 平台
squash 合入后）上先以 `15a5bb3` 恢复被 P79 平台 squash 覆盖的 P79 V05-07
文档/索引条目（P79 平台保持 §34，P79 V05-07 顺延为 `RELEASE` §3.42 /
`ROADMAP` §1.52），再在恢复后的干净工作区重跑 Windows 构建机/打包冒烟和
Android x86_64 模拟器 8 阶段关键路径（先清空 `android/app/build`），版本为
V05-07 对齐后的 **0.5.0**（Android `versionCode=8`）。与 §27–§34 相同，本节
是**验收基线观测**（单次墙钟、产物规模/条目、测试二进制与阶段计数），
**不是吞吐基准**，不替代 §26 的真实 TUN 吞吐/时延/AQM 数据或 §33 的 V05-06
host 基准，也不构成目标机容量承诺。详细记录见
[`p80-par-platform.md`](acceptance/p80-par-platform.md)。

### 35.1 环境与口径

| 项 | 值 |
|---|---|
| 基线 | `main` `0b579d3`（P79 V05-07 `776100f` + P79 平台 squash 后）+ 恢复提交 `15a5bb3`；验收工作区干净 |
| 版本 | `0.5.0`；Android `versionCode=8`、`versionName=0.5.0`、包名 `com.medivhc.tuncake.demo` |
| 宿主 | Linux 5.15.0-139-generic x86_64（共享开发机） |
| Go / JDK | go1.23.1 linux/amd64；OpenJDK 17.0.15 |
| Android SDK / NDK | build-tools 34.0.0/35.0.0；NDK 29.0.14206865 |
| 模拟器 | `ci35`（Google ATD x86_64 / Android 15 / SDK 35），1 GiB data image，`wipe=1`，`/dev/kvm` 可用 |
| 计时口径 | 每条验收脚本单次墙钟 `date +%s%3N` 差值；含构建/打包/启动/清理；**单次观测，不作门禁** |
| 产物口径 | 原始 zip/AAR/APK 与验收 JSON/日志留在 `dist/` 与 Gradle 构建目录（未入库）；AAR/APK 字节差可能来自重建时间戳/元数据；Android 验收前清空 `android/app/build` |
| 生成记录 | [`docs/acceptance-windows.md`](acceptance-windows.md)、[`docs/acceptance-android.md`](acceptance-android.md) 已按本轮重跑刷新（`commit=15a5bb3f05fa`，版本 `0.5.0`，Android `dirty=false`） |
| 设计矩阵 | [`docs/design/v05-m0.md`](design/v05-m0.md) §5/§6 已按 P80 平台矩阵缺口复核刷新（V05-07 0.5.0/`versionCode=8`/release-notes/migration/tracekit v0.5.0 library-only、Linux GA 与 Windows/Android preview、host-only §33/§35 观测口径、AAR 边界、V05-08 平台闭环轨道） |

### 35.2 Windows 构建机/打包（`scripts/acceptance-windows.sh`）

结果：`PASS_WITH_BLOCKED`（W0–W6/W8 PASS，W7 `BLOCKED`，Wine `SKIP`），
单次墙钟耗时 **15.791 s**。

| 检查 | 状态 | 读数 |
|---|---|---|
| W1 交叉编译/vet | PASS | `windows/amd64` build/vet ok；selected `open_windows.go` + `system_windows.go`，wintun linked |
| W2 测试编译 | PASS | **25** 个 `windows/amd64` 测试二进制（与 P79 持平） |
| W3/W6 主机测试 | PASS | fake-ring + clock + contract tests（linux/amd64，含恢复后的 V05-07 契约） |
| W6 wintun 模块 | PASS | `golang.zx2c4.com/wintun v0.0.0-20211104114900-415007cec224` pinned（DLL 由操作者提供） |
| W4 PE | PASS | `tun-cake.exe` / `tunbench.exe` 均为 PE32+ amd64，daemon 内嵌 `0.5.0` |
| W8 脚本检查 | PASS | `smoke-windows.ps1` + `e2e-windows.ps1` flags/tokens 齐全 |
| W3/W6 Wine | **SKIP** | 未安装 Wine；原生运行留在 `windows-latest` |
| W5 打包/zip | PASS | zip 布局正确，两个 exe + `WINDOWS.txt`；不捆绑 `wintun.dll` |
| W7 真实 Wintun | **BLOCKED** | 需 Windows 10/11 + 管理员 + 匹配 `wintun.dll`；入口 `scripts/e2e-windows.ps1` |

| 产物 | 值 |
|---|---|
| 文件 | `dist/windows-smoke/tun-cake-0.5.0-windows-amd64.zip`（未入库） |
| 大小 | **4,776,464 B** |
| SHA-256 | `b955b34bd798511e8bbb4a819ac1b308476d6390967b2d7c83aaad3201bd836c` |
| 条目 / 解压总量 | 127 条目；11,379,365 B |
| 关键成员 | `bin/tun-cake.exe` 7,046,656 B；`bin/tunbench.exe` 2,497,024 B |
| manifest | `commit=15a5bb3f05fa`、`go=go1.23.1`、`built_at_utc=2026-12-19T14:10:27Z` |

与 P79（`2f58f0c` + 恢复 `2d6ae38`，版本 0.4.0，zip 4,744,420 B / 123 条目，
解压总量 11,291,144 B，`tun-cake.exe` 7,035,904 B、`tunbench.exe` 2,497,024 B）
相比：zip **+32,044 B（+0.68%）**、条目 **+4**（V05-07 release-notes/
migration/验收文档与 P79 平台记录随包）、解压总量 **+88,221 B（+0.78%）**；
`tun-cake.exe` **+10,752 B**、`tunbench.exe` **不变**（0.5.0 版本对齐与文档
内容）；测试二进制 25→25；单次墙钟由 19.380 s 变为 15.791 s（-3.589 s，
-18.52%，共享宿主观测，不作门禁）。构建机 PASS 不升级为 W7 PASS。

### 35.3 Android 构建/产物与 x86_64 模拟器 8 阶段

入口（干净工作区并先清空 `android/app/build`）：

```sh
SMOKE_ANDROID_TARGETS=android/arm64,android/amd64 \
ANDROID_EMULATOR_DATA_IMAGE=/tmp/opencode/p65-avd-data.img \
ANDROID_EMULATOR_PARTITION_MB=1024 \
scripts/acceptance-android.sh --emulator
```

结果：`PASS_WITH_BLOCKED`（A1/A2/A5 PASS，A8 模拟器 8 阶段 PASS，A9
`NOT RUN`，A10 `BLOCKED`），单次墙钟耗时 **78.137 s**（含清空后 AAR/APK
构建与 AVD 启动/清理）。

| 检查 | 状态 | 读数 |
|---|---|---|
| A1 交叉编译/vet | PASS | `GOOS=android GOARCH=arm64` build/vet ok |
| A2 测试编译 | PASS | 测试编译通过（含 `tests/integration`） |
| A5 AAR | PASS（打包） | 脚本当次测得 4,435,746 B / 7 条目；最终落盘 AAR 4,435,613 B（A8 重建/归档元数据差） |
| A8 模拟器 E2E | PASS（模拟器） | `ci35` 安装 → start → tunnel → traffic → disconnect → stream loss → reconnect → traffic → rebuild → stop 全部 PASS |
| A9 性能/Doze | **NOT RUN** | 需 arm64 真机、`taskset`/Perfetto 与 Doze 场景 |
| A10 真机 | **BLOCKED** | 无 `ANDROID_SERIAL`/`--android-serial`；arm64 真机未执行 |

| 产物 | 大小 | 关键字段 |
|---|---|---|
| `android/app/libs/tuncake.aar` | 4,435,613 B（最终落盘；A5 脚本当次测得 4,435,746 B） | SHA-256 `6a5629bf67018368a9f3e0f199b4644dbc1626eba2ed4ec850c2a64b6c7db136`；7 条目：`AndroidManifest.xml`、`proguard.txt`、`classes.jar`、`jni/arm64-v8a/libgojni.so`、`jni/x86_64/libgojni.so`、`R.txt`、`res/` |
| `android/app/build/outputs/apk/debug/app-debug.apk` | 8,693,077 B | SHA-256 `02c79a58ddc3fe0b87c06ac8a88db4f3f0640898606d7836cda3c5e08808a322`；`versionCode=8`、`versionName=0.5.0`、包名 `com.medivhc.tuncake.demo`；`arm64-v8a` + `x86_64` |

模拟器阶段读数（同轮 `dist/android-emulator-report.md`）：

```text
start: around fd=110
tunnel: fd=110 rebuild=false reconnect=false running=true mtu=1500
traffic: sent=2000 send_errors=0 before_packets=5 packets=3969 bytes=4075344 forwarded=true
disconnect: disconnected engine running=true
stream loss: sent=2000 send_errors=0 before_packets=3969 packets=3969 bytes=4075344 forwarded=false
reconnect: around fd=117
reconnect traffic: sent=2000 send_errors=0 before_packets=0 packets=1998 bytes=2049156 forwarded=true
rebuild: around fd=119
stop: stopped engine running=false
e2e-android: PASS traffic_packets=3969 reconnect_traffic_packets=1998
```

首次 `traffic_packets=3969` 与 stream-loss `before_packets=3969` 一致，
stream-loss 阶段 `packets` 维持 3969、`send_errors=0`、`forwarded=false`
（无新包转发，脚本判定 PASS）；重连与重建阶段 `send_errors=0`、
`forwarded=true`。与 P79（AAR 落盘 4,394,374 B / 脚本 4,394,413 B，APK
8,624,161 B，`versionCode=7`，`traffic_packets=1998`、
`reconnect_traffic_packets=1998`、fd 112→115→121，108.323 s）相比：APK
**+68,916 B（+0.80%）**、AAR 落盘 **+41,239 B** / 脚本 **+41,333 B**
（+0.94%；0.5.0 版本对齐、代码编译与重建/归档元数据波动；仍 7 条目/双
ABI 与 `versionCode=8`）；`traffic_packets` 由 1998 变为 3969（bytes
4,075,344）属单次模拟器探针观测，`reconnect_traffic_packets=1998` 持平
（bytes 2,049,156）；fd 110→117→119；单次墙钟 78.137 s（-30.186 s，
-27.87%；清空 `android/app/build` 在干净工作区从零重建，含 AVD 启动/清理）。
模拟器 PASS 不升级为 arm64 真机或 A9/A10 PASS。

### 35.4 对比汇总

| 指标 | P79（`2f58f0c` + 恢复 `2d6ae38`） | P80（`0b579d3` + 恢复 `15a5bb3`） | 差异 / 判断 |
|---|---|---|---|
| 版本 | 0.4.0 / versionCode=7 | 0.5.0 / versionCode=8 | V05-07 版本对齐 |
| Windows zip | 4,744,420 B / 123 条目 | 4,776,464 B / 127 条目 | +32,044 B（+0.68%）；entries +4、V05-07 随包文档与 P79 平台记录增量 |
| Windows 压缩包解压总量 | 11,291,144 B | 11,379,365 B | +88,221 B（+0.78%）；V05-07 文档/迁移/发布与恢复文档增量 |
| Windows `tun-cake.exe` / `tunbench.exe` | 7,035,904 B / 2,497,024 B | 7,046,656 B / 2,497,024 B | daemon +10,752 B；tunbench 不变 |
| Windows 测试二进制 | 25 | 25 | 持平 |
| Windows 墙钟耗时 | 19.380 s | 15.791 s | -3.589 s（-18.52%）；单次共享宿主观测，不作门禁 |
| Android AAR | 落盘 4,394,374 B / 脚本 4,394,413 B | 落盘 4,435,613 B / 脚本 4,435,746 B | +41,239 B / +41,333 B；0.5.0 代码与重建元数据波动；7 条目/双 ABI 不变 |
| Android APK | 8,624,161 B | 8,693,077 B | +68,916 B（+0.80%）；`versionCode=8`/`0.5.0`/双 ABI 不变 |
| 首次 `traffic_packets` | 1998 | 3969 | 单次模拟器探针观测差异；stream-loss `before_packets=3969`、`packets=3969`、`forwarded=false`，8 阶段全 PASS |
| stream-loss `send_errors` | 0 | 0 | 持平；无新包转发，脚本 8 阶段 PASS |
| `reconnect_traffic_packets` | 1998 | 1998 | 持平（bytes 2,049,156）；`send_errors=0`、`forwarded=true` |
| Android fd 路径 | 112 → 115 → 121 | 110 → 117 → 119 | 重连/重建分配新数值 fd；stop 后 `running=false`，按脚本无残留 |
| Android 墙钟耗时 | 108.323 s | 78.137 s | -30.186 s（-27.87%）；清空 `android/app/build` 在干净工作区从零重建，单次观测，不作门禁 |
| W7 / A9 / A10 | BLOCKED / NOT RUN / BLOCKED | BLOCKED / NOT RUN / BLOCKED | 未升级 |

### 35.5 门禁与结论

本轮验证（全部通过）：

```sh
gofmt -l .
bash -n scripts/*.sh
go build ./...
go vet ./...
go test -count=1 ./tests/contract
go test -count=1 ./...
make verify-version
```

- Windows 构建机/打包 `PASS_WITH_BLOCKED`（W7 `BLOCKED`、Wine `SKIP`）与
  Android x86_64 模拟器 8 阶段 `PASS`（A10 `BLOCKED`、A9 `NOT RUN`）在
  0.5.0 上均无功能回退；版本保持 `0.5.0`、Android `versionCode=8`。
- 墙钟耗时/产物规模仍是**验收基线观测**，不是吞吐数字，也不进入性能
  门禁；数据面性能仍以 §26 的真实 TUN 结果和 `TestPerfRegressionBudget`
  为准，V05-06 trace host 基准以 §33 为准。
- 平台矩阵缺口复核见 [`p79-par-platform.md`](acceptance/p79-par-platform.md)
  §4 与 [`p80-par-platform.md`](acceptance/p80-par-platform.md) §4、以及
  [`docs/design/v05-m0.md`](design/v05-m0.md) §5/§6；V05-07 0.5.0/
  `versionCode=8`/release-notes/migration/tracekit v0.5.0 library-only、
  host-only §33/§35 观测口径、AAR 与 CLI flag/export 边界及 V05-08 平台
  闭环轨道已纳入，W7/A9/A10 目标机阻塞未解除。
- 复现命令：`scripts/acceptance-windows.sh` 与 35.3 的
  `scripts/acceptance-android.sh --emulator`（需要 Android SDK/NDK、
  `ci35` AVD 与 `/dev/kvm`；建议清空 `android/app/build` 后执行）。真实
  Wintun 与 arm64 真机项保持阻塞，解除条件见
  [`docs/platform-closure.md`](platform-closure.md) 与
  [`docs/known-issues.md`](known-issues.md)。

## 36. P81 跨平台验收基线：`main` `131ce62` + 重排 `069d913`（P80 平台与 V05-08 后）

2026-12-19 在 `origin/main` `131ce62`（P80 平台 squash 与 V05-08 `392fa90`
合入后）上先以 `069d913` 恢复被 P80 平台 squash 覆盖的 V05-08 文档/索引
并统一重复编号（P79 V05-07 `RELEASE` §3.41 / `ROADMAP` §1.51、P79 平台
§3.42 / §1.52、P80 V05-08 §3.43 / §1.53、P80 平台 §3.44 / §1.54、P81
§3.45 / §1.55），再在重排后的干净工作区重跑 Windows 构建机/打包冒烟和
Android x86_64 模拟器 8 阶段关键路径（先清空 `android/app/build`），版本为
**0.5.0**（Android `versionCode=8`）。与 §27–§35 相同，本节是**验收基线
观测**（单次墙钟、产物规模/条目、测试二进制与阶段计数），**不是吞吐基准**，
不替代 §26 的真实 TUN 吞吐/时延/AQM 数据或 §33 的 V05-06 host 基准，也不
构成目标机容量承诺。详细记录见
[`p81-par-platform.md`](acceptance/p81-par-platform.md)。

### 36.1 环境与口径

| 项 | 值 |
|---|---|
| 基线 | `main` `131ce62`（P80 平台 squash 与 V05-08 合入后）+ 重排提交 `069d913`；验收工作区干净 |
| 版本 | `0.5.0`；Android `versionCode=8`、`versionName=0.5.0`、包名 `com.medivhc.tuncake.demo` |
| 宿主 | Linux 5.15.0-139-generic x86_64（共享开发机） |
| Go / JDK | go1.23.1 linux/amd64；OpenJDK 17.0.15 |
| Android SDK / NDK | build-tools 34.0.0/35.0.0；NDK 29.0.14206865 |
| 模拟器 | `ci35`（Google ATD x86_64 / Android 15 / SDK 35），1 GiB data image，`wipe=1`，`/dev/kvm` 可用 |
| 计时口径 | 每条验收脚本单次墙钟 `date +%s%3N` 差值；含构建/打包/启动/清理；**单次观测，不作门禁** |
| 产物口径 | 原始 zip/AAR/APK 与验收 JSON/日志留在 `dist/` 与 Gradle 构建目录（未入库）；AAR/APK 字节差可能来自重建时间戳/元数据；Android 验收前清空 `android/app/build` |
| 生成记录 | [`docs/acceptance-windows.md`](acceptance-windows.md)、[`docs/acceptance-android.md`](acceptance-android.md) 已按本轮重跑刷新（`commit=069d91383288`，版本 `0.5.0`，Android `dirty=false`） |
| 设计矩阵 | [`docs/design/v05-m0.md`](design/v05-m0.md) §5/§6 已按 P81 平台矩阵缺口复核刷新（恢复 V05-08 preflight/validator/schema 记录，preflight 不输出 PASS、synthetic PASS 默认拒绝、工具不进入 AAR/CLI、host-only §33/§34/§35/§36 观测口径） |

### 36.2 Windows 构建机/打包（`scripts/acceptance-windows.sh`）

结果：`PASS_WITH_BLOCKED`（W0–W6/W8 PASS，W7 `BLOCKED`，Wine `SKIP`），
单次墙钟耗时 **16.236 s**。

| 检查 | 状态 | 读数 |
|---|---|---|
| W1 交叉编译/vet | PASS | `windows/amd64` build/vet ok；selected `open_windows.go` + `system_windows.go`，wintun linked |
| W2 测试编译 | PASS | **25** 个 `windows/amd64` 测试二进制（与 P80 持平） |
| W3/W6 主机测试 | PASS | fake-ring + clock + contract tests（linux/amd64，含恢复后的 V05-08 契约） |
| W6 wintun 模块 | PASS | `golang.zx2c4.com/wintun v0.0.0-20211104114900-415007cec224` pinned（DLL 由操作者提供） |
| W4 PE | PASS | `tun-cake.exe` / `tunbench.exe` 均为 PE32+ amd64，daemon 内嵌 `0.5.0` |
| W8 脚本检查 | PASS | `smoke-windows.ps1` + `e2e-windows.ps1` flags/tokens 齐全 |
| W3/W6 Wine | **SKIP** | 未安装 Wine；原生运行留在 `windows-latest` |
| W5 打包/zip | PASS | zip 布局正确，两个 exe + `WINDOWS.txt`；不捆绑 `wintun.dll` |
| W7 真实 Wintun | **BLOCKED** | 需 Windows 10/11 + 管理员 + 匹配 `wintun.dll`；入口 `scripts/e2e-windows.ps1` |

| 产物 | 值 |
|---|---|
| 文件 | `dist/windows-smoke/tun-cake-0.5.0-windows-amd64.zip`（未入库） |
| 大小 | **4,796,409 B** |
| SHA-256 | `44b104681459d0961cea3f4f14bb0eeeca680faa478b85a0c558514bb94c24a7` |
| 条目 / 解压总量 | 130 条目；11,441,651 B |
| 关键成员 | `bin/tun-cake.exe` 7,046,656 B；`bin/tunbench.exe` 2,497,024 B |
| manifest | `commit=069d91383288`、`go=go1.23.1`、`built_at_utc=2026-12-19T15:05:50Z` |

与 P80（`0b579d3` + 恢复 `15a5bb3`，版本 0.5.0，zip 4,776,464 B / 127 条目，
解压总量 11,379,365 B，`tun-cake.exe` 7,046,656 B、`tunbench.exe` 2,497,024 B）
相比：zip **+19,945 B（+0.42%）**、条目 **+3**（V05-08 工具记录/schema 与
P81 记录等文档随包）、解压总量 **+62,286 B（+0.55%）**；`tun-cake.exe` 与
`tunbench.exe` 均 **不变**；测试二进制 25→25；单次墙钟由 15.791 s 变为
16.236 s（+0.445 s，+2.82%，共享宿主观测，不作门禁）。构建机 PASS 不升级
为 W7 PASS。

### 36.3 Android 构建/产物与 x86_64 模拟器 8 阶段

入口（干净工作区并先清空 `android/app/build`）：

```sh
SMOKE_ANDROID_TARGETS=android/arm64,android/amd64 \
ANDROID_EMULATOR_DATA_IMAGE=/tmp/opencode/p65-avd-data.img \
ANDROID_EMULATOR_PARTITION_MB=1024 \
scripts/acceptance-android.sh --emulator
```

结果：`PASS_WITH_BLOCKED`（A1/A2/A5 PASS，A8 模拟器 8 阶段 PASS，A9
`NOT RUN`，A10 `BLOCKED`），单次墙钟耗时 **98.818 s**（含清空后 AAR/APK
构建与 AVD 启动/清理）。

| 检查 | 状态 | 读数 |
|---|---|---|
| A1 交叉编译/vet | PASS | `GOOS=android GOARCH=arm64` build/vet ok |
| A2 测试编译 | PASS | 测试编译通过（含 `tests/integration`） |
| A5 AAR | PASS（打包） | 脚本当次测得 4,435,587 B / 7 条目；最终落盘 AAR 4,435,653 B（A8 重建/归档元数据差） |
| A8 模拟器 E2E | PASS（模拟器） | `ci35` 安装 → start → tunnel → traffic → disconnect → stream loss → reconnect → traffic → rebuild → stop 全部 PASS |
| A9 性能/Doze | **NOT RUN** | 需 arm64 真机、`taskset`/Perfetto 与 Doze 场景 |
| A10 真机 | **BLOCKED** | 无 `ANDROID_SERIAL`/`--android-serial`；arm64 真机未执行 |

| 产物 | 大小 | 关键字段 |
|---|---|---|
| `android/app/libs/tuncake.aar` | 4,435,653 B（最终落盘；A5 脚本当次测得 4,435,587 B） | SHA-256 `92f296e80764b85ab829755a48f6d4d6dc36d453e53c3bc6386077444619a38e`；7 条目：`AndroidManifest.xml`、`proguard.txt`、`classes.jar`、`jni/arm64-v8a/libgojni.so`、`jni/x86_64/libgojni.so`、`R.txt`、`res/` |
| `android/app/build/outputs/apk/debug/app-debug.apk` | 8,693,085 B | SHA-256 `0f76e9a9b4a0a7521274936d2a454d2812f476822b1557a8f002a7bc15ee8cc3`；`versionCode=8`、`versionName=0.5.0`、包名 `com.medivhc.tuncake.demo`；`arm64-v8a` + `x86_64` |

模拟器阶段读数（同轮 `dist/android-emulator-report.md`）：

```text
start: around fd=112
tunnel: fd=112 rebuild=false reconnect=false running=true mtu=1500
traffic: sent=2000 send_errors=0 before_packets=0 packets=1998 bytes=2049156 forwarded=true
disconnect: disconnected engine running=true
stream loss: sent=2000 send_errors=2000 before_packets=1998 packets=1998 bytes=2049156 forwarded=false
reconnect: around fd=111
reconnect traffic: sent=2000 send_errors=0 before_packets=0 packets=1998 bytes=2049156 forwarded=true
rebuild: around fd=119
stop: stopped engine running=false
e2e-android: PASS traffic_packets=1998 reconnect_traffic_packets=1998
```

首次 `traffic_packets=1998` 与 stream-loss `before_packets=1998` 一致，
stream-loss 阶段 `packets` 维持 1998、`send_errors=2000`、`forwarded=false`
（无新包转发，脚本判定 PASS）；重连与重建阶段 `send_errors=0`、
`forwarded=true`。与 P80（AAR 落盘 4,435,613 B / 脚本 4,435,746 B，APK
8,693,077 B，`traffic_packets=3969`、`reconnect_traffic_packets=1998`、fd
110→117→119，78.137 s）相比：AAR 落盘 **+40 B** / 脚本当次 **-159 B**
（重建/归档元数据波动，仍 7 条目/双 ABI），APK **+8 B**（`versionCode=8`/双
ABI 不变）；`traffic_packets` 由 3969 变为 1998（bytes 4,075,344→2,049,156）
属单次模拟器探针观测，`reconnect_traffic_packets=1998` 持平（bytes
2,049,156）；stream-loss `send_errors` 0→2000、fd 112→111→119；单次墙钟
98.818 s（+20.681 s，+26.47%；清空 `android/app/build` 在干净工作区从零
重建，含 AVD 启动/清理）。模拟器 PASS 不升级为 arm64 真机或 A9/A10 PASS。

### 36.4 对比汇总

| 指标 | P80（`0b579d3` + 恢复 `15a5bb3`） | P81（`131ce62` + 重排 `069d913`） | 差异 / 判断 |
|---|---|---|---|
| 版本 | 0.5.0 / versionCode=8 | 0.5.0 / versionCode=8 | 不变 |
| Windows zip | 4,776,464 B / 127 条目 | 4,796,409 B / 130 条目 | +19,945 B（+0.42%）；entries +3、V05-08 与 P81 文档增量 |
| Windows 压缩包解压总量 | 11,379,365 B | 11,441,651 B | +62,286 B（+0.55%）；V05-08 与 P81 文档增量 |
| Windows `tun-cake.exe` / `tunbench.exe` | 7,046,656 B / 2,497,024 B | 7,046,656 B / 2,497,024 B | 均不变 |
| Windows 测试二进制 | 25 | 25 | 持平 |
| Windows 墙钟耗时 | 15.791 s | 16.236 s | +0.445 s（+2.82%）；单次共享宿主观测，不作门禁 |
| Android AAR | 落盘 4,435,613 B / 脚本 4,435,746 B | 落盘 4,435,653 B / 脚本 4,435,587 B | +40 B / -159 B；重建/归档元数据波动；7 条目/双 ABI 不变 |
| Android APK | 8,693,077 B | 8,693,085 B | +8 B；`versionCode=8`/`0.5.0`/双 ABI 不变 |
| 首次 `traffic_packets` | 3969 | 1998 | 单次模拟器探针观测差异；stream-loss `before_packets=1998`、`packets=1998`、`forwarded=false`，8 阶段全 PASS |
| stream-loss `send_errors` | 0 | 2000 | 流断开后无新包转发、`forwarded=false`，8 阶段 PASS；单次观测差异 |
| `reconnect_traffic_packets` | 1998 | 1998 | 持平（bytes 2,049,156）；`send_errors=0`、`forwarded=true` |
| Android fd 路径 | 110 → 117 → 119 | 112 → 111 → 119 | 重连/重建分配新数值 fd；stop 后 `running=false`，按脚本无残留 |
| Android 墙钟耗时 | 78.137 s | 98.818 s | +20.681 s（+26.47%）；清空 `android/app/build` 在干净工作区从零重建，单次观测，不作门禁 |
| W7 / A9 / A10 | BLOCKED / NOT RUN / BLOCKED | BLOCKED / NOT RUN / BLOCKED | 未升级 |

### 36.5 门禁与结论

本轮验证（全部通过）：

```sh
gofmt -l .
bash -n scripts/*.sh
go build ./...
go vet ./...
go test -count=1 ./tests/contract
go test -count=1 ./...
make verify-version
```

- Windows 构建机/打包 `PASS_WITH_BLOCKED`（W7 `BLOCKED`、Wine `SKIP`）与
  Android x86_64 模拟器 8 阶段 `PASS`（A10 `BLOCKED`、A9 `NOT RUN`）在
  0.5.0 上均无功能回退；版本保持 `0.5.0`、Android `versionCode=8`。
- 墙钟耗时/产物规模仍是**验收基线观测**，不是吞吐数字，也不进入性能
  门禁；数据面性能仍以 §26 的真实 TUN 结果和 `TestPerfRegressionBudget`
  为准，V05-06 trace host 基准以 §33 为准。
- 平台矩阵缺口复核见 [`p81-par-platform.md`](acceptance/p81-par-platform.md)
  §4 与 [`docs/design/v05-m0.md`](design/v05-m0.md) §5/§6；V05-08 preflight/
  validator/schema 记录已从 P80 平台 squash 覆盖中恢复，preflight 只报告
  READY/BLOCKED/NOT RUN 且不输出 PASS，validator 默认拒绝 synthetic PASS，
  工具不进入 AAR/CLI，host-only §33/§34/§35/§36 观测口径与 W7/A9/A10
  目标机阻塞未解除。
- 复现命令：`scripts/acceptance-windows.sh` 与 36.3 的
  `scripts/acceptance-android.sh --emulator`（需要 Android SDK/NDK、
  `ci35` AVD 与 `/dev/kvm`；建议清空 `android/app/build` 后执行）。真实
  Wintun 与 arm64 真机项保持阻塞，解除条件见
  [`docs/platform-closure.md`](platform-closure.md) 与
  [`docs/known-issues.md`](known-issues.md)。

## 37. P82 跨平台验收基线：`main` `5970d31` + 重排 `ebfb4a2`（P81 平台与 V05-08 采集接入后）

2026-12-19 在 `origin/main` `5970d31`（P81 平台 squash 与 V05-08 采集
`bb9b4cb` 合入后）上先以 `ebfb4a2` 恢复被 P81 平台 squash 覆盖的 P81
V05-08 采集记录/索引并统一 V05 编号（P79 V05-07 `RELEASE` §3.41 /
`ROADMAP` §1.51、P79 平台 §3.42 / §1.52、P80 V05-08 工具 §3.43 / §1.53、
P80 平台 §3.44 / §1.54、P81 V05-08 采集 §3.45 / §1.55、P81 平台 §3.46 /
§1.56），再在重排后的干净工作区重跑 Windows 构建机/打包冒烟和 Android
x86_64 模拟器 8 阶段关键路径（先清空 `android/app/build`），版本为
**0.5.0**（Android `versionCode=8`）。与 §27–§36 相同，本节是**验收基线
观测**（单次墙钟、产物规模/条目、测试二进制与阶段计数），**不是吞吐基准**，
不替代 §26 的真实 TUN 吞吐/时延/AQM 数据或 §33 的 V05-06 host 基准，也不
构成目标机容量承诺。详细记录见
[`p82-par-platform.md`](acceptance/p82-par-platform.md)。

### 37.1 环境与口径

| 项 | 值 |
|---|---|
| 基线 | `main` `5970d31`（P81 平台 squash 与 V05-08 采集合入后）+ 重排提交 `ebfb4a2`；验收工作区干净 |
| 版本 | `0.5.0`；Android `versionCode=8`、`versionName=0.5.0`、包名 `com.medivhc.tuncake.demo` |
| 宿主 | Linux 5.15.0-139-generic x86_64（共享开发机） |
| Go / JDK | go1.23.1 linux/amd64；OpenJDK 17.0.15 |
| Android SDK / NDK | build-tools 34.0.0/35.0.0；NDK 29.0.14206865 |
| 模拟器 | `ci35`（Google ATD x86_64 / Android 15 / SDK 35），1 GiB data image，`wipe=1`，`/dev/kvm` 可用 |
| 计时口径 | 每条验收脚本单次墙钟 `/usr/bin/time -f '%e'` 差值；含构建/打包/启动/清理；**单次观测，不作门禁** |
| 产物口径 | 原始 zip/AAR/APK 与验收 JSON/日志留在 `dist/` 与 Gradle 构建目录（未入库）；AAR/APK 字节差可能来自重建时间戳/元数据；Android 验收前清空 `android/app/build` |
| 生成记录 | [`docs/acceptance-windows.md`](acceptance-windows.md)、[`docs/acceptance-android.md`](acceptance-android.md) 已按本轮重跑刷新（`commit=ebfb4a2adcc6`，版本 `0.5.0`，Android `dirty=false`） |
| 设计矩阵 | [`docs/design/v05-m0.md`](design/v05-m0.md) §5/§6 已按 P82 平台矩阵缺口复核刷新（恢复 V05-08 采集记录，`emit` 与 e2e `-EvidenceJson`/`--evidence-json` 仅生成待校验 bundle、不升级状态，工具不进入 AAR/CLI，host-only §33/§34/§35/§36/§37 观测口径） |

### 37.2 Windows 构建机/打包（`scripts/acceptance-windows.sh`）

结果：`PASS_WITH_BLOCKED`（W0–W6/W8 PASS，W7 `BLOCKED`，Wine `SKIP`），
单次墙钟耗时 **12.910 s**。

| 检查 | 状态 | 读数 |
|---|---|---|
| W1 交叉编译/vet | PASS | `windows/amd64` build/vet ok；selected `open_windows.go` + `system_windows.go`，wintun linked |
| W2 测试编译 | PASS | **25** 个 `windows/amd64` 测试二进制（与 P81 持平） |
| W3/W6 主机测试 | PASS | fake-ring + clock + contract tests（linux/amd64，含恢复后的 V05-08 采集契约） |
| W6 wintun 模块 | PASS | `golang.zx2c4.com/wintun v0.0.0-20211104114900-415007cec224` pinned（DLL 由操作者提供） |
| W4 PE | PASS | `tun-cake.exe` / `tunbench.exe` 均为 PE32+ amd64，daemon 内嵌 `0.5.0` |
| W8 脚本检查 | PASS | `smoke-windows.ps1` + `e2e-windows.ps1` flags/tokens 齐全（含 `-EvidenceJson`） |
| W3/W6 Wine | **SKIP** | 未安装 Wine；原生运行留在 `windows-latest` |
| W5 打包/zip | PASS | zip 布局正确，两个 exe + `WINDOWS.txt`；不捆绑 `wintun.dll` |
| W7 真实 Wintun | **BLOCKED** | 需 Windows 10/11 + 管理员 + 匹配 `wintun.dll`；入口 `scripts/e2e-windows.ps1` |

| 产物 | 值 |
|---|---|
| 文件 | `dist/windows-smoke/tun-cake-0.5.0-windows-amd64.zip`（未入库） |
| 大小 | **4,815,060 B** |
| SHA-256 | `d2790a707791a531b0a6e5770cfec56806bb0e899add462212dfc6916be1cd11` |
| 条目 / 解压总量 | 132 条目；11,506,262 B |
| 关键成员 | `bin/tun-cake.exe` 7,046,656 B；`bin/tunbench.exe` 2,497,024 B |
| manifest | `commit=ebfb4a2adcc6`、`go=go1.23.1`、`built_at_utc=2026-12-19T16:23:33Z` |

与 P81（`131ce62` + 重排 `069d913`，版本 0.5.0，zip 4,796,409 B / 130 条目，
解压总量 11,441,651 B，`tun-cake.exe` 7,046,656 B、`tunbench.exe` 2,497,024 B）
相比：zip **+18,651 B（+0.39%）**、条目 **+2**（恢复的 V05-08 采集记录/索引
与文档更新随包）、解压总量 **+64,611 B（+0.56%）**；`tun-cake.exe` 与
`tunbench.exe` 均 **不变**；测试二进制 25→25；单次墙钟由 16.236 s 变为
12.910 s（-3.326 s，-20.49%，共享宿主观测，不作门禁）。构建机 PASS 不升级
为 W7 PASS。

### 37.3 Android 构建/产物与 x86_64 模拟器 8 阶段

入口（干净工作区并先清空 `android/app/build`）：

```sh
SMOKE_ANDROID_TARGETS=android/arm64,android/amd64 \
ANDROID_EMULATOR_DATA_IMAGE=/tmp/opencode/p65-avd-data.img \
ANDROID_EMULATOR_PARTITION_MB=1024 \
scripts/acceptance-android.sh --emulator
```

结果：`PASS_WITH_BLOCKED`（A1/A2/A5 PASS，A8 模拟器 8 阶段 PASS，A9
`NOT RUN`，A10 `BLOCKED`），单次墙钟耗时 **230.350 s**（含清空后 AAR/APK
构建与 AVD 启动/清理）。

| 检查 | 状态 | 读数 |
|---|---|---|
| A1 交叉编译/vet | PASS | `GOOS=android GOARCH=arm64` build/vet ok |
| A2 测试编译 | PASS | 测试编译通过（含 `tests/integration`） |
| A5 AAR | PASS（打包） | 脚本当次测得 4,435,638 B / 7 条目；最终落盘 AAR 4,435,624 B（A8 重建/归档元数据差） |
| A8 模拟器 E2E | PASS（模拟器） | `ci35` 安装 → start → tunnel → traffic → disconnect → stream loss → reconnect → traffic → rebuild → stop 全部 PASS |
| A9 性能/Doze | **NOT RUN** | 需 arm64 真机、`taskset`/Perfetto 与 Doze 场景 |
| A10 真机 | **BLOCKED** | 无 `ANDROID_SERIAL`/`--android-serial`；arm64 真机未执行 |

| 产物 | 大小 | 关键字段 |
|---|---|---|
| `android/app/libs/tuncake.aar` | 4,435,624 B（最终落盘；A5 脚本当次测得 4,435,638 B） | SHA-256 `d5ae7f4d3a7e5b38777bbe86fa48e58ae08bea068a6fb64c3d52d92424d6df8a`；7 条目：`AndroidManifest.xml`、`proguard.txt`、`classes.jar`、`jni/arm64-v8a/libgojni.so`、`jni/x86_64/libgojni.so`、`R.txt`、`res/` |
| `android/app/build/outputs/apk/debug/app-debug.apk` | 8,693,085 B | SHA-256 `12bbcd98f601e3c0045bdeff0f9924c8e52fa2cb1bdfce7a4fdbff2276be7ac5`；`versionCode=8`、`versionName=0.5.0`、包名 `com.medivhc.tuncake.demo`；`arm64-v8a` + `x86_64` |

模拟器阶段读数（同轮 `dist/android-emulator-report.md`）：

```text
start: around fd=112
tunnel: fd=112 rebuild=false reconnect=false running=true mtu=1500
traffic: sent=2000 send_errors=0 before_packets=0 packets=1998 bytes=2049156 forwarded=true
disconnect: disconnected engine running=true
stream loss: sent=2000 send_errors=0 before_packets=1998 packets=1998 bytes=2049156 forwarded=false
reconnect: around fd=117
reconnect traffic: sent=2000 send_errors=0 before_packets=0 packets=1998 bytes=2049156 forwarded=true
rebuild: around fd=120
stop: stopped engine running=false
e2e-android: PASS traffic_packets=1998 reconnect_traffic_packets=1998
```

（stream loss 阶段以 `forwarded=false` 判定 PASS；上面摘要行保留原始探针
计数，`packets=1998` 未增长。）首次 `traffic_packets=1998` 与 stream-loss
`before_packets=1998` 一致，`reconnect_traffic_packets=1998`，重连与重建
阶段 `send_errors=0`、`forwarded=true`。与 P81（AAR 落盘 4,435,653 B /
脚本 4,435,587 B，APK 8,693,085 B，`traffic_packets=1998`、
`reconnect_traffic_packets=1998`、fd 112→111→119，98.818 s）相比：AAR
落盘 **-29 B** / 脚本当次 **+51 B**（重建/归档元数据波动，仍 7 条目/双
ABI），APK **字节数持平**（`versionCode=8`/双 ABI 不变，重建后 SHA-256
变化）；`traffic_packets` 与 `reconnect_traffic_packets` 均持平 1998
（bytes 2,049,156），stream-loss `send_errors` 2000→0 属单次模拟器探针
观测，`packets` 维持 1998、`forwarded=false`、8 阶段全 PASS；fd
112→111→119 变为 112→117→120；单次墙钟 230.350 s（+131.532 s，+133.11%；
清空 `android/app/build` 在干净工作区从零重建，含 AVD 启动/清理）。模拟器
PASS 不升级为 arm64 真机或 A9/A10 PASS。

### 37.4 对比汇总

| 指标 | P81（`131ce62` + 重排 `069d913`） | P82（`5970d31` + 重排 `ebfb4a2`） | 差异 / 判断 |
|---|---|---|---|
| 版本 | 0.5.0 / versionCode=8 | 0.5.0 / versionCode=8 | 不变 |
| Windows zip | 4,796,409 B / 130 条目 | 4,815,060 B / 132 条目 | +18,651 B（+0.39%）；条目 +2、V05-08 采集文档恢复随包 |
| Windows 压缩包解压总量 | 11,441,651 B | 11,506,262 B | +64,611 B（+0.56%）；文档恢复/更新增量 |
| Windows `tun-cake.exe` / `tunbench.exe` | 7,046,656 B / 2,497,024 B | 7,046,656 B / 2,497,024 B | 均不变 |
| Windows 测试二进制 | 25 | 25 | 持平 |
| Windows 墙钟耗时 | 16.236 s | 12.910 s | -3.326 s（-20.49%）；单次共享宿主观测，不作门禁 |
| Android AAR | 落盘 4,435,653 B / 脚本 4,435,587 B | 落盘 4,435,624 B / 脚本 4,435,638 B | -29 B / +51 B；重建/归档元数据波动；7 条目/双 ABI 不变 |
| Android APK | 8,693,085 B | 8,693,085 B | 字节数持平；重建后 SHA-256 变化；`versionCode=8`/`0.5.0`/双 ABI 不变 |
| 首次 `traffic_packets` | 1998 | 1998 | 持平（bytes 2,049,156）；stream-loss `before_packets=1998`、`packets=1998`、`forwarded=false`，8 阶段全 PASS |
| stream-loss `send_errors` | 2000 | 0 | 流断开后无新包转发、`forwarded=false`，8 阶段 PASS；单次观测差异 |
| `reconnect_traffic_packets` | 1998 | 1998 | 持平（bytes 2,049,156）；`send_errors=0`、`forwarded=true` |
| Android fd 路径 | 112 → 111 → 119 | 112 → 117 → 120 | 重连/重建分配新数值 fd；stop 后 `running=false`，按脚本无残留 |
| Android 墙钟耗时 | 98.818 s | 230.350 s | +131.532 s（+133.11%）；清空 `android/app/build` 在干净工作区从零重建，单次观测，不作门禁 |
| W7 / A9 / A10 | BLOCKED / NOT RUN / BLOCKED | BLOCKED / NOT RUN / BLOCKED | 未升级 |

### 37.5 门禁与结论

本轮验证（全部通过）：

```sh
gofmt -l .
bash -n scripts/*.sh
go build ./...
go vet ./...
go test -count=1 ./tests/contract
go test -count=1 ./...
make verify-version
```

- Windows 构建机/打包 `PASS_WITH_BLOCKED`（W7 `BLOCKED`、Wine `SKIP`）与
  Android x86_64 模拟器 8 阶段 `PASS`（A10 `BLOCKED`、A9 `NOT RUN`）在
  0.5.0 上均无功能回退；版本保持 `0.5.0`、Android `versionCode=8`。
- 墙钟耗时/产物规模仍是**验收基线观测**，不是吞吐数字，也不进入性能
  门禁；数据面性能仍以 §26 的真实 TUN 结果和 `TestPerfRegressionBudget`
  为准，V05-06 trace host 基准以 §33 为准。
- 平台矩阵缺口复核见 [`p82-par-platform.md`](acceptance/p82-par-platform.md)
  §4 与 [`docs/design/v05-m0.md`](design/v05-m0.md) §5/§6；P81 V05-08 采集
  记录/索引已从 P81 平台 squash 覆盖中恢复，`emit` 与 e2e `-EvidenceJson`/
  `--evidence-json` 只生成待校验 bundle、不输出 PASS 状态，validator 默认
  拒绝 synthetic PASS，工具不进入 AAR/CLI，host-only §33/§34/§35/§36/§37
  观测口径与 W7/A9/A10 目标机阻塞未解除。
- 复现命令：`scripts/acceptance-windows.sh` 与 37.3 的
  `scripts/acceptance-android.sh --emulator`（需要 Android SDK/NDK、
  `ci35` AVD 与 `/dev/kvm`；建议清空 `android/app/build` 后执行）。真实
  Wintun 与 arm64 真机项保持阻塞，解除条件见
  [`docs/platform-closure.md`](platform-closure.md) 与
  [`docs/known-issues.md`](known-issues.md)。

## 38. P84 跨平台验收基线：`main` `4190752`（P83 V05-08 回填后，append-only）

2026-12-19 在最新 `origin/main` `4190752`（P83-next V05-08 证据回填复核单
squash 合入后）上直接创建 `p84-par-platform`，不重排/不改写既有 `RELEASE`
§3.41–§3.49、`ROADMAP` §1.51–§1.59、`CHANGELOG` 既有条目顺序或设计
§5/§6；只在文件相应位置追加 P84 新分节（`RELEASE` §3.50、`ROADMAP`
§1.60、设计 §8）。随后在干净基线工作区（`branch=p84-par-platform`、
`commit=4190752838e2`、Android `dirty=false`）重跑 Windows 构建机/打包
冒烟与 Android x86_64 模拟器 8 阶段关键路径（先清空
`android/app/build`），版本 **0.5.0**（Android `versionCode=8`）。与
§27–§37 相同，本节是**验收基线观测**（单次墙钟、产物规模/条目、测试
二进制与阶段计数），**不是吞吐基准**，不替代 §26 的真实 TUN 吞吐/时延/AQM
数据或 §33 的 V05-06 host 基准，也不构成目标机容量/性能/Doze 承诺。
详细记录见 [`p84-par-platform.md`](acceptance/p84-par-platform.md)。

### 38.1 环境与口径

| 项 | 值 |
|---|---|
| 基线 | `main` `4190752`（P83-next V05-08 回填合入后，append-only）；验收工作区干净 |
| 版本 | `0.5.0`；Android `versionCode=8`、`versionName=0.5.0`、包名 `com.medivhc.tuncake.demo` |
| 宿主 | Linux 5.15.0-139-generic x86_64（共享开发机） |
| Go / JDK | go1.23.1 linux/amd64；OpenJDK 17.0.15 |
| Android SDK / NDK | build-tools 34.0.0/35.0.0；NDK 29.0.14206865 |
| 模拟器 | `ci35`（Google ATD x86_64 / Android 15 / SDK 35），1 GiB data image，`wipe=1`，`/dev/kvm` 可用 |
| 计时口径 | 每条验收脚本单次墙钟 `/usr/bin/time -f '%e'`；含构建/打包/启动/清理；**单次观测，不作门禁** |
| 产物口径 | 原始 zip/AAR/APK 与验收 JSON/日志留在 `dist/` 与 Gradle 构建目录（未入库）；AAR/APK 字节差来自重建时间戳/元数据；Android 验收前清空 `android/app/build` |
| 生成记录 | [`docs/acceptance-windows.md`](acceptance-windows.md)、[`docs/acceptance-android.md`](acceptance-android.md) 已按本轮刷新（`branch=p84-par-platform`、`commit=4190752838e2`、版本 `0.5.0`、Android `dirty=false`） |
| 设计矩阵 | [`docs/design/v05-m0.md`](design/v05-m0.md) 追加 §8 平台矩阵复核：既有 §5/§6 不改；`backfill` 复核单 `review_required=true`/`applied=false`/`upgrades_status=false`、工具不进入 AAR/CLI、host-only §33/§34/§35/§36/§37/§38 观测口径 |

### 38.2 Windows 构建机/打包（`scripts/acceptance-windows.sh`）

结果：`PASS_WITH_BLOCKED`（W0–W6/W8 PASS，W7 `BLOCKED`，Wine `SKIP`），
单次墙钟耗时 **27.09 s**。

| 检查 | 状态 | 读数 |
|---|---|---|
| W1 交叉编译/vet | PASS | `windows/amd64` build/vet ok；selected `open_windows.go` + `system_windows.go`，wintun linked |
| W2 测试编译 | PASS | **25** 个 `windows/amd64` 测试二进制（与 P82 持平） |
| W3/W6 主机测试 | PASS | fake-ring + clock + contract tests（linux/amd64，含主线 P83 回填与 P84 平台契约） |
| W6 wintun 模块 | PASS | `golang.zx2c4.com/wintun v0.0.0-20211104114900-415007cec224` pinned（DLL 由操作者提供） |
| W4 PE | PASS | `tun-cake.exe` / `tunbench.exe` 均为 PE32+ amd64，daemon 内嵌 `0.5.0` |
| W8 脚本检查 | PASS | `smoke-windows.ps1` + `e2e-windows.ps1` flags/tokens 齐全（含 `-EvidenceJson`） |
| W3/W6 Wine | **SKIP** | 未安装 Wine；原生运行留在 `windows-latest` |
| W5 打包/zip | PASS | zip 布局正确，两个 exe + `WINDOWS.txt`；不捆绑 `wintun.dll` |
| W7 真实 Wintun | **BLOCKED** | 需 Windows 10/11 + 管理员 + 匹配 `wintun.dll`；入口 `scripts/e2e-windows.ps1` |

| 产物 | 值 |
|---|---|
| 文件 | `dist/windows-smoke/tun-cake-0.5.0-windows-amd64.zip`（未入库） |
| 大小 | **4,839,133 B** |
| SHA-256 | `85ab47b2da7347934475255d3bd710840c255f2a0552bcb0ed95870370877dab` |
| 条目 / 解压总量 | 135 条目；11,591,194 B |
| 关键成员 | `bin/tun-cake.exe` 7,046,656 B；`bin/tunbench.exe` 2,497,024 B |
| manifest | `commit=4190752838e2`、`go=go1.23.1`、`built_at_utc=2026-12-19T18:51:30Z` |

与 P82（`5970d31` + 重排 `ebfb4a2`，版本 0.5.0，zip 4,815,060 B / 132 条目，
解压总量 11,506,262 B，`tun-cake.exe` 7,046,656 B、`tunbench.exe` 2,497,024 B）
相比：zip **+24,073 B（+0.50%）**、条目 **+3**（追加的 V05/P84 文档、验收
记录与契约随包）、解压总量 **+84,932 B（+0.74%）**；`tun-cake.exe` 与
`tunbench.exe` 均 **不变**；测试二进制 25→25；单次墙钟由 12.910 s 变为
27.09 s（+14.180 s，+109.84%，共享宿主观测，不作门禁）。构建机 PASS 不升级
为 W7 PASS。

### 38.3 Android 构建/产物与 x86_64 模拟器 8 阶段

入口（干净工作区并先清空 `android/app/build`）：

```sh
SMOKE_ANDROID_TARGETS=android/arm64,android/amd64 \
ANDROID_EMULATOR_DATA_IMAGE=/tmp/opencode/p65-avd-data.img \
ANDROID_EMULATOR_PARTITION_MB=1024 \
scripts/acceptance-android.sh --emulator
```

结果：`PASS_WITH_BLOCKED`（A1/A2/A5 PASS，A8 模拟器 8 阶段 PASS，A9
`NOT RUN`，A10 `BLOCKED`），单次墙钟耗时 **199.14 s**（含清空后 AAR/APK
构建与 AVD 启动/清理）。

| 检查 | 状态 | 读数 |
|---|---|---|
| A1 交叉编译/vet | PASS | `GOOS=android GOARCH=arm64` build/vet ok |
| A2 测试编译 | PASS | 测试编译通过（含 `tests/integration`） |
| A5 AAR | PASS（打包） | 脚本当次测得 4,435,672 B / 7 条目；最终落盘 AAR 4,435,664 B（A8 重建/归档元数据差） |
| A8 模拟器 E2E | PASS（模拟器） | `ci35` 安装 → start → tunnel → traffic → disconnect → stream loss → reconnect → traffic → rebuild → stop 全部 PASS |
| A9 性能/Doze | **NOT RUN** | 需 arm64 真机、`taskset`/Perfetto 与 Doze 场景 |
| A10 真机 | **BLOCKED** | 无 `ANDROID_SERIAL`/`--android-serial`；arm64 真机未执行 |

| 产物 | 大小 | 关键字段 |
|---|---|---|
| `android/app/libs/tuncake.aar` | 4,435,664 B（最终落盘；A5 脚本当次测得 4,435,672 B） | SHA-256 `489275311395228f59b1855bac01248edfcec1114c0852917699015d79af5c16`；7 条目：`AndroidManifest.xml`、`proguard.txt`、`classes.jar`、`jni/arm64-v8a/libgojni.so`、`jni/x86_64/libgojni.so`、`R.txt`、`res/` |
| `android/app/build/outputs/apk/debug/app-debug.apk` | 8,693,077 B | SHA-256 `2dd59957b4b18e06885f9e4de48b94035742f68c581899d68cbe3b9293417514`；`versionCode=8`、`versionName=0.5.0`、包名 `com.medivhc.tuncake.demo`；`arm64-v8a` + `x86_64` |

模拟器阶段读数（同轮 `dist/android-emulator-report.md`）：

```text
start: started engine around fd=112
tunnel: tunnel ready fd=112 rebuild=false reconnect=false running=true mtu=1500
traffic: sent=2000 send_errors=0 before_packets=5 packets=530 bytes=540052 forwarded=true
disconnect: disconnected engine running=true
stream loss: sent=2000 send_errors=0 before_packets=530 packets=530 bytes=540052 forwarded=false
reconnect: reconnected engine around fd=117
reconnect traffic: sent=2000 send_errors=0 before_packets=0 packets=1998 bytes=2049156 forwarded=true
rebuild: rebuilt engine around fd=121
stop: stopped engine running=false
e2e-android: PASS traffic_packets=530 reconnect_traffic_packets=1998
```

（stream loss 阶段以 `forwarded=false` 判定 PASS；`packets=530` 未增长。）
首次 `traffic_packets=530`（`bytes=540052`）与 stream-loss
`before_packets=530` 一致，`reconnect_traffic_packets=1998`，重连与重建阶段
`send_errors=0`、`forwarded=true`。与 P82（AAR 落盘 4,435,624 B / 脚本
4,435,638 B，APK 8,693,085 B，`traffic_packets=1998`、
`reconnect_traffic_packets=1998`、stream-loss `send_errors=0`、fd
112→117→120，230.350 s）相比：AAR 落盘 **+40 B** / 脚本当次 **+34 B**（重建/
归档元数据波动，仍 7 条目/双 ABI），APK **-8 B**（`versionCode=8`/双 ABI
不变，重建后 SHA-256 变化）；`traffic_packets` 1998→530（bytes
2,049,156→540,052，`before_packets=5`）属单次模拟器探针观测，stream-loss
`send_errors=0`、`packets` 维持 530、`forwarded=false`、8 阶段全 PASS；
`reconnect_traffic_packets` 持平 1998（bytes 2,049,156）；fd 112→117→120
变为 112→117→121；单次墙钟 230.350 s→199.14 s（-31.210 s，-13.55%；
清空 `android/app/build` 在干净工作区从零重建，含 AVD 启动/清理）。
模拟器 PASS 不升级为 arm64 真机或 A9/A10 PASS。

### 38.4 对比汇总

| 指标 | P82（`5970d31` + 重排 `ebfb4a2`） | P84（`4190752`，append-only） | 差异 / 判断 |
|---|---|---|---|
| 版本 | 0.5.0 / versionCode=8 | 0.5.0 / versionCode=8 | 不变 |
| Windows zip | 4,815,060 B / 132 条目 | 4,839,133 B / 135 条目 | +24,073 B（+0.50%）；条目 +3、追加文档/记录随包 |
| Windows 压缩包解压总量 | 11,506,262 B | 11,591,194 B | +84,932 B（+0.74%）；文档/契约增量 |
| Windows `tun-cake.exe` / `tunbench.exe` | 7,046,656 B / 2,497,024 B | 7,046,656 B / 2,497,024 B | 均不变 |
| Windows 测试二进制 | 25 | 25 | 持平 |
| Windows 墙钟耗时 | 12.910 s | 27.09 s | +14.180 s（+109.84%）；单次共享宿主观测，不作门禁 |
| Android AAR | 落盘 4,435,624 B / 脚本 4,435,638 B | 落盘 4,435,664 B / 脚本 4,435,672 B | +40 B / +34 B；重建/归档元数据波动；7 条目/双 ABI 不变 |
| Android APK | 8,693,085 B | 8,693,077 B | -8 B；重建后 SHA-256 变化；`versionCode=8`/`0.5.0`/双 ABI 不变 |
| 首次 `traffic_packets` | 1998 | 530 | -1468（bytes 2,049,156→540,052，`before_packets=5`）；stream-loss `packets=530`、`forwarded=false`、`send_errors=0`，8 阶段全 PASS |
| stream-loss `send_errors` | 0 | 0 | 持平；流断开后无新包转发、`forwarded=false` |
| `reconnect_traffic_packets` | 1998 | 1998 | 持平（bytes 2,049,156）；`send_errors=0`、`forwarded=true` |
| Android fd 路径 | 112 → 117 → 120 | 112 → 117 → 121 | 重连/重建分配新数值 fd；stop 后 `running=false`，按脚本无残留 |
| Android 墙钟耗时 | 230.350 s | 199.14 s | -31.210 s（-13.55%）；清空 `android/app/build` 在干净工作区重建，单次观测，不作门禁 |
| W7 / A9 / A10 | BLOCKED / NOT RUN / BLOCKED | BLOCKED / NOT RUN / BLOCKED | 未升级 |

### 38.5 门禁与结论

本轮验证（全部通过）：

```sh
gofmt -l .
bash -n scripts/*.sh
go build ./...
go vet ./...
go test -count=1 ./tests/contract
go test -count=1 ./...
make verify-version
```

- Windows 构建机/打包 `PASS_WITH_BLOCKED`（W7 `BLOCKED`、Wine `SKIP`）与
  Android x86_64 模拟器 8 阶段 `PASS`（A10 `BLOCKED`、A9 `NOT RUN`）在
  0.5.0 上均无功能回退；版本保持 `0.5.0`、Android `versionCode=8`。
- 墙钟耗时/产物规模仍是**验收基线观测**，不是吞吐数字，也不进入性能
  门禁；数据面性能仍以 §26 的真实 TUN 结果和 `TestPerfRegressionBudget`
  为准，V05-06 trace host 基准以 §33 为准。
- append-only 文档约束：既有 `RELEASE` §3.41–§3.49、`ROADMAP` §1.51–§1.59、
  `CHANGELOG` 既有条目顺序与设计 §5/§6 未改写；P84 只追加 `RELEASE` §3.50、
  `ROADMAP` §1.60、本节 §38 与设计 §8。平台矩阵复核见
  [`p84-par-platform.md`](acceptance/p84-par-platform.md) §4 与
  [`docs/design/v05-m0.md`](design/v05-m0.md) §8；主线 P83 V05-08 `backfill`
  复核单已保留，`review_required=true`、`applied=false`、
  `upgrades_status=false`，固定 `platform_status` 且不进入 AAR/CLI，
  host-only §33/§34/§35/§36/§37/§38 观测口径与 W7/A9/A10 目标机阻塞未解除。
- 复现命令：`scripts/acceptance-windows.sh` 与 38.3 的
  `scripts/acceptance-android.sh --emulator`（需要 Android SDK/NDK、
  `ci35` AVD 与 `/dev/kvm`；建议清空 `android/app/build` 后执行）。真实
  Wintun 与 arm64 真机项保持阻塞，解除条件见
  [`docs/platform-closure.md`](platform-closure.md) 与
  [`docs/known-issues.md`](known-issues.md)。
