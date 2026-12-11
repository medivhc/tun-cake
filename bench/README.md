# bench — 合成流量与性能基线

不依赖真实 TUN、不读墙钟；使用 VirtualClock 驱动 `internal/engine`，可在 CI
与容器内复现。

```sh
# 空跑（pool + copy）
go run ./bench/cmd/tun-cake-bench -mode noop -n 500000 -size 512

# 100 流混合包长，不限速
go run ./bench/cmd/tun-cake-bench -mode engine -n 500000 -flows 100 -sizes 64,512,1500

# 1 流 1500B，100 Mbit/s 整形（虚拟时间，不等待）
go run ./bench/cmd/tun-cake-bench -mode engine -n 500000 -flows 1 -sizes 1500 -rate 100000000

# Go benchmark
go test ./bench -run '^$' -bench . -benchmem -benchtime=2s -count=5 -cpu=1
```

完整方法与本次基线数字见 [`../docs/benchmark.md`](../docs/benchmark.md)。

常用开关：`-n`、`-flows`、`-sizes`、`-pattern cbr|poisson`、`-interval`、
`-burst`、`-rate`（bit/s）、`-flow`、`-tin`、`-json`、`-repeat`。

注意：`delivered_pps` 是墙钟处理速率；`virtual_pps` 才是合成流量的目标到达率。
