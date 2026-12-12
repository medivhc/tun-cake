# 集成测试（多流并发）

全部使用 `internal/testgen` 合成 IPv4 流量 + `clock.VirtualClock` + 真实
`engine.Engine`，不打开 TUN、不读墙钟，可在 CI/容器内重复运行。

```sh
go test ./tests/integration -count=1 -v
```

## 场景

| 测试 | 覆盖 |
|---|---|
| `TestMultiFlowDRRFairness` | 8 流同时积压，逐流等包、无饥饿、逐流 FIFO |
| `TestMultiFlowByteFairness` | 64/512/1500 B 三流，DRR 按字节而非包数分配 |
| `TestMultiFlowShapedAggregate` | 16 流整形，聚合字节/虚拟秒 = 配置速率 |
| `TestMultiFlowDepartureJitter` | 多流整形下相邻交付间隔稳定 |
| `TestMixedECNFlows` | ECT 流 CE 标记、Not-ECT 流丢弃，标记后校验和正确 |
| `TestECNDisabledDropsEverything` | ECN 关闭时即使 ECT 也只丢不标 |
| `TestMultiTinDiffservConcurrency` | diffserv4 下不同 DSCP 并发进入正确 tin |
| `TestPoissonBurstIntegration` | 突发到达 + 多流，无丢失、逐流有序 |
| `TestMultiClientConcurrency` | 多客户端并发（连接数不均），dual-src 主机公平、无饥饿、逐流 FIFO |
| `TestClientReconnect` | 断连保留/超时过期、同五元组重连复用队列、新 socket 全新连接 |
| `TestACKFilterWithDRR` | ACK 过滤释放队列与 DRR 字节预算，数据流吞吐提升且保持字节公平 |
| `TestW15MixedBulkSparseEndToEnd` | N 条拥塞 + M 条稀疏（TCP/UDP 混合）经完整 engine/shaper：稀疏流 sojourn 优先、聚合速率≈配置带宽、所有 drop 计数为 0 |
| `TestAndroidFDEngineSmoke` | Android fd 路径冒烟：`tunio.OpenFD` → `engine.Runner` → 同一 fd，帧原样返回且计数增长（socketpair 模拟 VpnService fd） |

## 断言方式

`harness_test.go` 记录每个交付包的虚拟时刻、flow、长度、sojourn、CE 位，
并检查：

- 逐流 IP ID 单调（FIFO）与 ID 不重复；
- `Enqueued/Delivered/Dropped` 与引擎 `Snapshot()` 一致；
- CE 标记后 IPv4 头校验和仍然有效。

性能数字（吞吐/时延/抖动）见 [`../../docs/benchmarks.md`](../../docs/benchmarks.md)。
