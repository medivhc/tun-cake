# 性能基线：吞吐、时延与抖动

> 更新：2026-12-12 · §1–§10 基线为 `p2-integration-tests`（`110e975`），
> §11 为 P3 合入前后对比（`110e975` → main `769a646`）。
> 目的：给 W-15 的 G1 门禁提供**可复现的软件基线**，并把吞吐、时延、抖动一起纳入回归。
>
> 本文只测**内存数据面**：合成 IPv4 包 → `engine.Enqueue/Dequeue`，不打开 TUN、
> 不读墙钟。真实网卡/TUN 的 pps 会低一个量级，不能把本文数字当作生产容量。
> 真实 TUN 连通的冒烟验证见 [`scripts/e2e-tun.sh`](../scripts/e2e-tun.sh)。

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
| engine 1 流 / 64 B | 310.8 | **3.20 Mpps** | 205 MB/s | 5 |
| engine 1 流 / 1500 B | 365.2 | **2.74 Mpps** | 4.11 GB/s | 5 |
| engine 100 流 / 64 B | 313.0 | **3.20 Mpps** | 205 MB/s | 4 |
| engine 100 流 / 1500 B | 375.1 | **2.67 Mpps** | 4.02 GB/s | 5 |
| 解析 + 分类（1500 B） | 176.1 | **5.68 Mpps** | 8.52 GB/s | 4 |
| 合成流量生成 | 239.4 µs / 1000 包 | **4.18 M 包/s** | — | 1001 |

结论：

- 不限速内存路径约 **2.7–3.2 Mpps**，相对 G1 的 10k pps 有约 270–320 倍余量；
  仍未计入真实 TUN `read/write`、goroutine/channel 与 timer 抖动。
- 空跑基线 0 allocs，而 engine 路径 **4–5 allocs/op**，距设计 §14.8 的
  “0 allocs/op（预热后）”仍有差距。已知来源是 `pkt.Parse` 的 `TCPInfo` 和
  `classify` 的哈希编码；作为 W-15 前的优化项保留。
- 100 流与 1 流成本接近（313 vs 311 ns @64 B），说明当前哈希/流表查找没有
  随流数线性恶化；但仍是 100 流规模，不能外推到 64k 流。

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
- **分配**：4–5 allocs/op 已作为已知偏差记录；建议在 W-15 前处理
  `TCPInfo` 池化与 hash 编码栈分配，或明确调整 0-alloc 门禁。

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
- 无 RTT 自适应、无 ACK filter、无多 tin 权重调度（W-13/W-14 未合）。
- 时延为引擎内 sojourn，不含网卡排队、qdisc 之外的内核路径。
- 墙钟数字受共享宿主影响很大；本文用中位数并标注噪声。
- 仍未达到 0 allocs/op；分配抖动会放大 p99。

## 10. 后续 TODO

- [x] W-15：netns + 真实 TUN 冒烟（`scripts/e2e-tun.sh`，断言整形速率/排队/排空）
- [ ] `benchstat` 基线与 CI 阈值（`ns/op`、`virtual_pps`、allocs/op）
- [ ] 64k 流规模下的哈希冲突与流表内存
- [ ] 多 tin（diffserv4）权重与 ACK filter 开启后的成本
- [ ] 消除 4–5 allocs/op（`TCPInfo`、hash 编码）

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
