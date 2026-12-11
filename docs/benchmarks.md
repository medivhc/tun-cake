# 性能基线：吞吐、时延与抖动

> 更新：2026-12-12 · 分支 `p2-integration-tests`（main `33c5e64` + W-12 Cobalt + tracekit）
> 目的：给 W-15 的 G1 门禁提供**可复现的软件基线**，并把吞吐、时延、抖动一起纳入回归。
>
> 本文只测**内存数据面**：合成 IPv4 包 → `engine.Enqueue/Dequeue`，不打开 TUN、
> 不读墙钟。真实网卡/TUN 的 pps 会低一个量级，不能把本文数字当作生产容量。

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

- **G1（10k pps）**：内存路径 2.7–3.2 Mpps，余量充足；但真实 TUN 端到端
  仍需 W-15 的 netns 场景验证。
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

- [ ] W-15：netns + 真实 TUN 端到端 pps / RTT / p99 抖动
- [ ] `benchstat` 基线与 CI 阈值（`ns/op`、`virtual_pps`、allocs/op）
- [ ] 64k 流规模下的哈希冲突与流表内存
- [ ] 多 tin（diffserv4）权重与 ACK filter 开启后的成本
- [ ] 消除 4–5 allocs/op（`TCPInfo`、hash 编码）
