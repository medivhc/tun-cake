# tun-cake 协调者总览（00-overview）

> 状态：2026-12-11 建仓。目标：TUN 层用户态 CAKE。

## 阶段与门槛

**阶段 0**：W-01 设计评审 ─▶ W-02 骨架（全部接口 + xfail 基线）

**阶段 1 数据面（串行）**
- W-10 TUN 帧收发（open/attach、MTU、IPv4/6 解析最小化）
- W-11 流分类（5 元组 + dual-dsthost 主机对 key、flow→set 哈希桶）
- W-12 FQ-CoDel AQM（per-flow codel 状态机、ECN 标记、drop）
- W-13 DRR++ 整形与带宽控制（deficit、quantum、令牌速率）
- W-14 RTT 自适应 + sparse flow 优先 + ACK 过滤
- W-15 端到端集成测试（合成 TCP/UDP 流、时序断言）

**门槛 G1**：W-10..W-15 测试全绿，单进程 10k pps 无丢包（除 AQM 有意丢弃）。

**阶段 2**：性能与真实流量（基准、并发 set、配置热更新）——G1 后拆分。

## Worker 分配约定

- platoon 仍占用 cl-w01（阶段 1 串行链）
- tun-cake 用空闲 worker（cl-w02 起），每 W 一分支 `wNN-<slug>`
- 合并规则同 platoon：CI 绿 + 协调者 squash merge + 标题带 W-xx

## 语言与依赖决策记录

- D1：Go（理由：TUN 生态、无 cgo、单二进制分发；用户态算法重 IO，GC 开销可接受——
  如评审认为需要 Rust，在 W-01 提出）
- D2：MVP 不做 Windows/macOS TUN，先 Linux
- D3：不依赖内核 sch_cake；算法逻辑以 Linux `sch_cake.c` / `fq_codel` 文档为蓝本重写
