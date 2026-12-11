# 性能基线（P1 脚手架）

> 日期：2026-12-12 · 分支：`p1-docs-bench`（基于 main `33c5e64`，不含 W-12/W-13 未合并改动）
> 目的：先建立**可复现的空跑/数据面基线**，为 W-15 的 G1 门禁提供对照。

## 1. 脚手架组成

| 文件 | 作用 |
|---|---|
| `bench/traffic.go` | 确定性合成流量：IPv4 TCP/UDP、多流、CBR/Poisson、多包长、ECT(0) |
| `bench/harness.go` | VirtualClock + `engine.Engine` 压测：enqueue→dequeue，统计 pps/字节/丢弃 |
| `bench/bench_test.go` | Go benchmark：空跑、Engine、解析/分类、流量生成 |
| `bench/cmd/tun-cake-bench` | 独立命令行，输出人类可读或 JSON 结果 |
| `bench/*_test.go` | 生成确定性、包解析、整形时序、空跑计数断言 |

设计要点：

- **不碰 TUN、不读墙钟**：Engine 使用 `VirtualClock`，结果可复现，CI 可跑。
- 生成器按 `seed` 确定性；`-seed` 同时固定分类 hash。
- `RunPackets` 只测数据面；流量生成耗时单独记录（`GenerateWall`）。
- `delivered_pps` 是**墙钟**处理速率；`virtual_pps` 是合成流量的目标到达率。
- `throughput_MBps` 是“线上字节 / 墙钟”，会被虚拟时间压缩，**不是**整形速率。

## 2. 复现命令

```sh
# Go benchmark（单核、2s、5 次取中位数）
go test ./bench -run '^$' -bench . -benchmem -benchtime=2s -count=5 -cpu=1

# 命令行：空跑基线（pool + copy）
go run ./bench/cmd/tun-cake-bench -mode noop -n 500000 -size 512

# Engine：100 流、混合包长、不限速
go run ./bench/cmd/tun-cake-bench -mode engine -n 500000 -flows 100 -sizes 64,512,1500

# Engine：1 流 1500B
go run ./bench/cmd/tun-cake-bench -mode engine -n 500000 -flows 1 -sizes 1500

# Engine：100Mbit 整形（虚拟时间，不真的等 50s）
go run ./bench/cmd/tun-cake-bench -mode engine -n 500000 -flows 100 -sizes 64,512,1500 -rate 100000000

# 机器可读
go run ./bench/cmd/tun-cake-bench -mode engine -n 100000 -json
```

## 3. 测试环境

| 项 | 值 |
|---|---|
| CPU | 12th Gen Intel(R) Core(TM) i7-12700（12C/20T，4.5 GHz） |
| OS/Arch | Linux / amd64 |
| Go | go1.23.1 |
| 基准设置 | `-cpu=1`、`-benchtime=2s`、`-count=5`，取中位数 |
| 隔离方式 | 本地 clone 的 `p1-docs-bench`，避免并行 worker 未提交改动污染 |

## 4. 空跑基线（baseline）

`BenchmarkBaselineNoop` = `pkt.Pool.Get → Buffer.SetData(copy) → Put`，不含分类/队列/AQM。

| 包长 | ns/op（中位数） | pps | 处理带宽 |
|---|---:|---:|---:|
| 64 B | 11.57 | **86.4 Mpps** | 5.5 GB/s |
| 512 B | 14.01 | **71.4 Mpps** | 36.6 GB/s |
| 1500 B | 16.80 | **59.5 Mpps** | 89.2 GB/s |

- **空 Engine 构造/销毁**：约 **13–32 µs**（5 次：32.3/12.8/13.3/20.1/12.5 µs，主要是一次性分配 8 个 tin 的流表）。
- 空跑基线 0 allocs/op；说明后续 4–5 allocs/op 来自分类/解析而非缓冲池。

> “空跑”这里有两层：零流量的 `-mode empty`（测固定开销）和 noop 包循环
> （测 pool+copy 上限）。两者都跑通。

## 5. Engine 数据面基线

`BenchmarkEngineEnqueueDequeue`：每 op 一次 Enqueue + 一次 Dequeue，不限速。

| 场景 | ns/op（中位数） | pps | 处理带宽 | allocs/op |
|---|---:|---:|---:|---:|
| 1 流 / 64 B | 310.0 | **3.23 Mpps** | 207 MB/s | 5 |
| 1 流 / 1500 B | 393.5 | **2.54 Mpps** | 3.81 GB/s | 5 |
| 100 流 / 64 B | 314.4 | **3.18 Mpps** | 204 MB/s | 4 |
| 100 流 / 1500 B | 377.9 | **2.65 Mpps** | 3.97 GB/s | 5 |

命令行端到端（含 enqueue/dequeue，流量预生成）：

| 场景 | 运行墙钟 | delivered pps（中位数） | 处理带宽 |
|---|---:|---:|---:|
| 500k 包 / 100 流 / 混合包长 | ~160 ms | **3.07 Mpps** | 2.12 GB/s |
| 500k 包 / 1 流 / 1500 B | ~194 ms | **2.58 Mpps** | 3.86 GB/s |
| 500k 包 / 100 流 / 混合 / 100 Mbit 整形 | ~170 ms | **2.95 Mpps** | 2.00 GB/s |

整形开启后处理速率与不限速接近，说明当前 shaper 的固定点时间计算不是瓶颈。

## 6. 分解：解析/分类与生成

| 基准 | 结果（中位数） | 说明 |
|---|---|---|
| `BenchmarkParseClassify` | **182.4 ns/op** ≈ **5.48 Mpps** | IPv4 解析 + 五元组/双 host hash |
| `BenchmarkGenerate` | **244 µs / 1000 包** ≈ **4.10 M gen-pps** | 构造 IPv4 头、payload、校验和 |

解析/分类约占 Engine 单包成本的 **~59%**（182/310 ns，64B 场景），是后续
0-alloc / 性能优化的第一优先。

## 7. 与 G1 的关系

- G1 要求“单进程 10k pps”。当前**不限速**数据面单核约 **2.5–3.2 Mpps**，
  即约 **250–320 倍余量**；但这是无 AQM 状态机、无真实 TUN I/O 的内存路径，
  **不能直接当作 G1 结论**。
- 当前每包 **4–5 allocs**，与设计 §14.8 的 “0 allocs/op（预热后）” 目标不符。
  已知来源：`pkt.Parse` 的 `TCPInfo` 指针、`classify.encodeFlow/encodeHost`
  的切片逃逸。建议 W-15 前处理，或由协调者调整 G1 门槛。
- 真实 TUN 场景还需叠加 `read/write` 系统调用、入队 channel、Go timer 抖动，
  pps 会显著低于本基线。

## 8. 后续扩展（TODO）

- [ ] 加入 AQM 命中场景（sojourn > target、ECN mark、BLUE drop）后的 pps
- [ ] 真实 TUN/netns 端到端 pps（W-15，CI 无权限时跳过）
- [ ] `benchstat` 对比脚本与 CI 回归阈值
- [ ] p99 调度抖动（VirtualClock 无法覆盖，需要 SystemClock + timerfd）
- [ ] 多 tin（diffserv4）与 ACK filter 的额外成本
- [ ] 修正 4–5 allocs/op（`TCPInfo` 池化/内联、hash 编码栈分配）
