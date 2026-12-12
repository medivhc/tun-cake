# tun-cake 路线图（ROADMAP）

> 更新：2026-12-12 · 当前迭代 `p16-product-deepening`
>
> 本文件记录已交付阶段、当前迭代的目标清单和后续候选。每个迭代在独立分支
> 完成，验收后合入 `main`；条目完成即勾选，未完成保持 `[ ]`。

## 1. 已交付

| 阶段 | 内容 | 状态 |
|---|---|---|
| 阶段 0 | W-01 设计评审、W-02 模块骨架与契约桩 | 完成 |
| 阶段 1 数据面 | W-10 TUN 收发、W-11 分类、W-12 Cobalt AQM、W-13 DRR 整形、W-14 RTT/sparse/ACK filter、W-15 端到端集成 | 完成 |
| 阶段 2 产品化 | P3 配置/日志/指标、P4 真实 TUN 冒烟、P5 基准、P6 并发与重连、P7 发布验收、P9 engine/CLI 拆分、P10 发布 tarball 验收、P11 GA 长稳硬化、P12 并发梯度压测、P13 可观测性、P14 指标契约、P15 文档迭代、W-16 一键发布门禁 | 完成 |

release：`1.2.0`（W-16）已打包并验证 `linux/amd64`、`linux/arm64`。

本轮 P16 已在 `p16-product-deepening` 完成目标清单并通过三场景验收；
实测数字见 [docs/acceptance/2026-12-12-p16.md](acceptance/2026-12-12-p16.md)。

## 2. 当前迭代：P16 产品深化

派工要求二选一，本迭代选择「用户视角端到端验收」：把已有的模块级/发布级
验收，提升为可复述的用户故事（通话、多人共享、满载时延），并留下可复现的
验收报告。性能基准再上探（原选项 2）留到后续迭代，见 §3。

### 目标清单

- [x] 新增 `scripts/user-acceptance.sh`：真实 TUN + 一次性 netns，覆盖
      `call`（拥塞下载下的语音优先）、`fair`（三客户端公平共享）、
      `bloat`（满载下 CoDel 限时延）三个用户故事
- [x] 脚本自动断言并生成 Markdown 报告（吞吐、per-tin sojourn、丢包归因、
      队列排空），默认输出 `dist/user-acceptance-report.md`
- [x] 新增 `docs/acceptance/README.md` 与本期验收报告
      `docs/acceptance/2026-12-12-p16.md`，记录方法、阈值、实测数字和限制
- [x] README 增加用户验收入口；RUNBOOK 增加一键命令
- [x] 验证：`bash -n`、`gofmt`、`go build ./...`、`go vet ./...`、
      `go test -count=1 ./...` 全绿；本机三场景 PASS

### 验收口径

- 场景必须走真实 TUN（不是只跑 `engine.Enqueue/Dequeue`），全程在一次性
  network namespace 内，退出时清理，不改宿主路由。
- 断言必须能区分「AQM 有意丢弃」和「不可解释丢包」：报告分别给出
  `drops`、`buffer_drops`、`ingress_drops`，`buffer_drops`/`ingress_drops`
  非零即失败。
- 延迟使用引擎内 enqueue→dequeue sojourn（per-tin 直方图），报告明确标注
  它不是端到端 TCP RTT。
- 报告必须包含可复现命令、主机/版本信息和失败时的日志位置。

## 3. 后续候选

- **P16-2 基准再上探**：在 P12 的 1/8/64/256 连接梯度之上，补充更高 pps /
  更大包长矩阵、观测（trace/metrics）开启前后的开销对比，更新
  `docs/benchmarks.md`。需要独占机器以降低墙钟噪声。
- **P17 数据面扩展**：IPv6 五元组分类、多队列 TUN、转发模式（当前是
  in-place qdisc 语义），需要先补契约测试再改热路径。
- **P18 运维闭环**：配置热更新/回滚、Prometheus 告警规则演练、长期 soak
  的 CI 化。

## 4. 通用完成定义（DoD）

1. 变更只落在迭代分支，`main` 不被直接推送。
2. 新增行为有测试或可执行验收脚本；文档给出复现命令。
3. `gofmt` 干净，`go build ./...`、`go vet ./...`、`go test -count=1 ./...`
   全绿；脚本通过 `bash -n`。
4. 涉及发布物的改动同步 `CHANGELOG.md` 与 `docs/RELEASE.md`。
