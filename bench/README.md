# bench — 合成流量与性能基线

不依赖真实 TUN、不读墙钟；使用 VirtualClock 驱动 `internal/engine`，可在 CI
与容器内复现。合成流量生成器已移到 `internal/testgen`，由基准命令与集成测试
共用。

```sh
# 空跑（pool + copy）
go run ./bench/cmd/tun-cake-bench -mode noop -n 500000 -size 512

# 100 流混合包长，不限速
go run ./bench/cmd/tun-cake-bench -mode engine -n 500000 -flows 100 -sizes 64,512,1500

# 100 流混合包长，100 Mbit/s 整形（虚拟时间，不等待）
go run ./bench/cmd/tun-cake-bench -mode engine -n 500000 -flows 100 \
  -sizes 64,512,1500 -rate 100000000

# 饱和排队：关闭 AQM，只看队列时延/抖动
go run ./bench/cmd/tun-cake-bench -mode engine -n 100000 -flows 100 \
  -sizes 64,512,1500 -interval 0 -rate 100000000 -target 1h -aqm-interval 1h

# Go benchmark
go test ./bench -run '^$' -bench . -benchmem -benchtime=2s -count=5 -cpu=1
```

输出同时包含吞吐与 `sojourn` / `jitter` 的 p50/p90/p99/max/mean；完整方法与
本次基线数字见 [`../docs/benchmarks.md`](../docs/benchmarks.md)。

常用开关：`-n`、`-flows`、`-sizes`、`-pattern cbr|poisson`、`-interval`、
`-burst`、`-burst-gap`、`-rate`（bit/s）、`-target`、`-aqm-interval`、`-flow`、
`-tin`、`-json`、`-repeat`。

注意：

- `delivered_pps` 是墙钟处理速率；`virtual_pps` 才是合成流量的目标到达率。
- `throughput_MBps` 是“线上字节 / 墙钟”，会被虚拟时间压缩，不是整形速率。
- `-target 1h -aqm-interval 1h` 可关闭 Cobalt，用于观察纯队列时延。
