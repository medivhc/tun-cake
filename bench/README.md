# bench — 合成流量与性能基线

不依赖真实 TUN；使用 VirtualClock 驱动 `internal/engine`，可在 CI 与容器内
复现。只有 `-mode soak` 用墙钟限定长跑时长，其余场景不读墙钟。合成流量
生成器已移到 `internal/testgen`，由基准命令与集成测试共用。

```sh
# 空跑（pool + copy）
go run ./bench/cmd/tun-cake-bench -mode noop -n 500000 -size 512

# 100 流混合包长，不限速
go run ./bench/cmd/tun-cake-bench -mode engine -n 500000 -flows 100 -sizes 64,512,1500

# 100 流混合包长，100 Mbit/s 整形（虚拟时间，不等待）
go run ./bench/cmd/tun-cake-bench -mode engine -n 500000 -flows 100 \
  -sizes 64,512,1500 -rate 100000000

# 并发梯度：1/8/64/256 连接，按连接记账并输出公平性
go run ./bench/cmd/tun-cake-bench -mode connsweep -conns 1,8,64,256 \
  -n 200000 -sizes 64,512,1500 -rate 100000000 -json

# 饱和排队：关闭 AQM，只看队列时延/抖动
go run ./bench/cmd/tun-cake-bench -mode engine -n 100000 -flows 100 \
  -sizes 64,512,1500 -interval 0 -rate 100000000 -target 1h -aqm-interval 1h

# 多客户端并发：1/4/2 条连接，每客户端发包数相同
go run ./bench/cmd/tun-cake-bench -mode multiclient -n 90000 \
  -clients 1,4,2 -sizes 512 -interval 10us -rate 50000000

# 长跑：按墙钟至少 5 分钟，输出吞吐与 heap/RSS/GC 画像
go run ./bench/cmd/tun-cake-bench -mode soak -duration 5m \
  -flows 256 -sizes 64,512,1500 -interval 100us

# 可选：写 pprof（可与任意模式组合）
go run ./bench/cmd/tun-cake-bench -mode soak -duration 2m \
  -cpuprofile /tmp/tun-cake-cpu.pprof -memprofile /tmp/tun-cake-heap.pprof

# Go benchmark
go test ./bench -run '^$' -bench . -benchmem -benchtime=2s -count=5 -cpu=1

# 防回退阈值门禁（0 alloc + 宽松 ns/op 预算；约 0.5s）
go test ./bench -run TestPerfRegressionBudget -v -count=1
# 慢速/高负载宿主可整体放宽预算
TUNCAKE_BENCH_BUDGET_SCALE=2 go test ./bench -run TestPerfRegressionBudget -v
```

输出同时包含吞吐与 `sojourn` / `jitter` 的 p50/p90/p99/max/mean；完整方法与
本次基线数字见 [`../docs/benchmarks.md`](../docs/benchmarks.md)。

输出口径提醒：顶层 `Dropped` 只统计 `Enqueue` 返回 `Queued=false` 的入口失败；
AQM 丢弃、`-limit`/`bufferLimit` 丢弃都在 `Snapshot.global.drops`，其中限长
丢弃另计 `buffer_drops`。过载场景请以 snapshot 为准，§19/§20 的表格就是这样
取数。自 P11 起 `-limit` 会真正执行（默认 10240 包 + 4 MiB buffer），所以过载
时的交付数会小于包数，这是有界队列的预期行为，不是吞吐回退。

真实 TUN 的吞吐 / 单向 p99 / 队列丢弃率不在本目录，而是用
[`../scripts/bench-tun.sh`](../scripts/bench-tun.sh)：

```sh
sudo BENCH_REPEATS=3 BENCH_DURATION=6 BENCH_LAT_DURATION=10 \
  scripts/bench-tun.sh
```

脚本在独立 network namespace 内创建 TUN + veth，用 iperf3 测吞吐、
`scripts/tunbench` 测单向时延，并从 daemon 的 `/status` 快照差读取
`drops`/`ingress_drops`。每个场景还会读 `/proc/<pid>/status` 记录 daemon 的
空闲/峰值/结束 RSS，并打印二进制字节数。数字与限制见 benchmarks §12。

常用开关：`-n`、`-flows`、`-conns`、`-sizes`、`-pattern cbr|poisson`、`-interval`、
`-burst`、`-burst-gap`、`-rate`（bit/s）、`-target`、`-aqm-interval`、`-flow`、
`-tin`、`-json`、`-repeat`、`-clients`（multiclient）、`-duration` /
`-soak-batch` / `-max-packets` / `-soak-sample`（soak）、`-cpuprofile`、`-memprofile`。

完整矩阵与 A/B 数字见 [`../docs/bench-parallel.md`](../docs/bench-parallel.md)；
一键运行：

```sh
BENCH_SOAK=300 BENCH_OUT=/tmp/tun-cake-bench scripts/bench-matrix.sh
```

注意：

- `delivered_pps` 是墙钟处理速率；`virtual_pps` 才是合成流量的目标到达率。
- `throughput_MBps` 是“线上字节 / 墙钟”，会被虚拟时间压缩，不是整形速率。
- `-target 1h -aqm-interval 1h` 可关闭 Cobalt，用于观察纯队列时延。
