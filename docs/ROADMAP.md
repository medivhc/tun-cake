# tun-cake 路线图（ROADMAP）

> 更新：2026-12-13 · 当前迭代 `p33-post-release-docs`（0.2.1 发布后文档同步）
>
> 本文件记录已交付阶段、当前迭代的目标清单和后续候选。每个迭代在独立分支
> 完成，验收后合入 `main`；条目完成即勾选，未完成保持 `[ ]`。

## 1. 已交付

| 阶段 | 内容 | 状态 |
|---|---|---|
| 阶段 0 | W-01 设计评审、W-02 模块骨架与契约桩 | 完成 |
| 阶段 1 数据面 | W-10 TUN 收发、W-11 分类、W-12 Cobalt AQM、W-13 DRR 整形、W-14 RTT/sparse/ACK filter、W-15 端到端集成 | 完成 |
| 阶段 2 产品化 | P3 配置/日志/指标、P4 真实 TUN 冒烟、P5 基准、P6 并发与重连、P7 发布验收、P9 engine/CLI 拆分、P10 发布 tarball 验收、P11 GA 长稳硬化、P12 并发梯度压测、P13 可观测性、P14 指标契约、P15 文档迭代、W-16 一键发布门禁 | 完成 |
| P16 产品深化 | 用户视角端到端验收（`call`/`fair`/`bloat`）、`docs/acceptance/` 报告与一键脚本 | 完成 |
| 平台扩展 | W-30 Windows/amd64 Wintun 数据面、QPC 单调时钟、windows/amd64 CI 与 `docs/PLATFORMS.md` | 完成 |
| 平台扩展 | W-31 Android/arm64 `VpnService` fd 路径、`session` 重建、gomobile AAR 与 android/ CI | 完成 |
| P23 跨平台验收 | README/PLATFORMS 平台矩阵与构建路径复核、Wintun/Android fd 冒烟测试 | 完成 |
| P25 契约与平台验收准备 | 平台矩阵/CI/build tag/OpenFD/Wintun/session 注入契约测试、Android 真机脚本与 Windows/Android Evidence runbook | 完成 |
| P26 可观测性迭代 | 连接级 `connections` new/closed/abnormal 计数、`/metrics` 与 `status` 命名对齐、runtime JSONL 同步、契约与文档更新 | 完成 |
| W-32 发布工程 | `make dist` 一键构建 Linux/macOS/Windows/Android 产物、版本统一到 0.2.0、产物启动/交叉校验与 CI 上传 | 完成 |
| P27 Android E2E | VpnService 启动/隧道/转发/重建/停止脚本化，主机关键路径测试与 Evidence 模板 | 完成（真机待环境） |
| P29 Android / Windows | 断流/重连 E2E、Windows 构建/打包冒烟、Windows zip 契约 | 完成（真机待目标环境） |
| P30 性能基准 | `docs/benchmarks.md` §22：Go/CLI/真实 TUN 复测，同机 A/B 与 W-12 策略取舍 | 完成 |
| P31 tracekit | 同步 vendored tracekit v0.3.0，更新版本校验、文档与契约 | 完成 |
| P33 发布后文档 | 0.2.1 版本引用核对、release notes 与升级说明、release-notes 契约测试 | 完成（本分支） |

release：`0.2.1`（P32 补丁发布演练）在 0.2.0 打包契约上汇总 P29-P31，
统一版本并重新验证 `linux/amd64`、`linux/arm64`、`darwin/amd64`、
`darwin/arm64`、`windows/amd64` 与 Android `arm64` AAR；macOS 包目前仅验证
CLI/tunbench 可启动，TUN 数据面尚未支持。历史基准/验收数字仍以 `1.2.0`
包为准，P30 的当前基线见 `docs/benchmarks.md` §22。

P16 在 `p16-product-deepening` 完成用户视角验收；实测数字见
[docs/acceptance/2026-12-12-p16.md](acceptance/2026-12-12-p16.md)。

## 1.1 P29 Android 连接 / 断流 / 重连 E2E（已合入）

在 P27 的「启动 → 隧道 → 转发 → 重建 → 停止」基础上，对应 issue #11 补上
连接生命周期中的断流与重连，目标是让 Android 侧的网络中断恢复也能脚本化
复现，而不是只验证“第一次连上”。

- [x] facade/session 断流模拟：`Tuncake.disconnect()` 关闭当前 device、失效
  fd，supervisor 保持运行并暴露 `last_error`；`Tuncake.rebuild(newFd)` 恢复。
- [x] 主机重连 E2E：`TestReconnectAfterStreamLoss` 覆盖断流 → 错误可见 →
  新 fd 回环；`TestDisconnectReconnectLifecycle` 覆盖 Stop → Start。
- [x] 真机脚本新增 Disconnect → Traffic(`forwarded=false`) → Reconnect →
  Traffic(`forwarded=true`) 阶段，固定 `disconnected` / `reconnected` /
  `reconnect=true` logcat token，并提供 `--no-reconnect`。
- [x] 文档与 Evidence 模板同步（`docs/acceptance/android-e2e.md`、
  `android/README.md`、`docs/PLATFORMS.md`）。
- [ ] 真机执行并回填 Evidence；当前 runner 无 Android SDK/NDK 与 adb 设备，
  结论为“主机路径 PASS，真机待环境”。

## 1.2 当前迭代：P32 0.2.x 补丁发布演练

在 `0.2.0` 打包契约上汇总 P29-P31，验证一个补丁版本可以从干净 worktree
完成版本对齐、CHANGELOG、发布清单与 Windows/Android 产物冒烟。

- [x] CHANGELOG 新增 `0.2.1`，汇总 P29 Android/Windows、P30 基准和 P31
  tracekit v0.3.0；保留 `Unreleased` 供下一轮使用。
- [x] 版本对齐：`cmd/tun-cake`、`mobile/tuncake`、Android `versionName`
  与 `versionCode`、README、RELEASE、平台矩阵、runbook 和契约测试。
- [x] `scripts/release-checklist.sh` 在带 Android SDK/NDK 的环境跑通，
  生成 Linux/macOS/Windows 归档与 Android AAR；Windows zip 通过 PE 头、
  内容和 `wintun.dll` 排除检查。
- [x] `go build ./...`、`go vet ./...`、`go test ./... -count=1` 全绿。
- [x] 只推 `p32-release-iter`，不直接修改 `main`。

## 1.3 当前迭代：P33 发布后文档同步

0.2.1 已由 P32 合入 `main`；本轮只做发布后的版本引用核对、release notes
与升级说明，不改数据面、配置或发布产物。

- [x] 核对 `main.go`/mobile/Android/CHANGELOG/README/RELEASE/manual/PLATFORMS
      的版本引用，全部为 `0.2.1`；把 RELEASE/Makefile/release.sh 里遗留的
      `1.3.1` 示例改为 `0.2.2`。
- [x] 新增 `docs/release-notes/0.2.1.md`（亮点、产物、升级/回滚、已知限制）
      与 `docs/release-notes/README.md` 索引；README、RELEASE 和用户手册链接到它。
- [x] `docs/ops.md` 增加 §3.1.1 0.2.1 补丁升级要点；`docs/RELEASE.md`
      §3.10 记录本轮核对结果。
- [x] `tests/contract/release_notes_contract_test.go` 固定 release notes
      版本与链接，防止后续版本号漂移。
- [x] 只推 `p33-post-release-docs`，不直接修改 `main`。

## 2. 当前迭代：P17 RTT 自适应 + ACK 过滤

对应 issue #7（W-14 的后续深化）。W-14 已把 `rtt` 参数静态展开为 per-tin
Cobalt target/interval，并交付 ACK filter；本迭代补上**运行期平滑 RTT 估计
驱动队列目标**，并把 ACK 过滤的收益（丢弃包数/字节数、吞吐改善）量化成
可回归的测试与基准。

### 目标清单

- [x] 新增 RTT 平滑估计器：per-tin EWMA（首个样本初始化，后续 alpha=1/8），
      记录样本数并在 `status`/metrics 暴露 `base_delay_ns`
- [x] 新增 `-rtt-auto`（配置键 `rtt_auto`）：平滑 RTT 高于 per-tin 静态
      target 时按比例收紧 target/interval，下限为静态 target 的 1/4；
      低于静态 target 时回到静态值。默认关闭，保持 CAKE 静态语义
- [x] engine 接线：dequeue 路径采样 sojourn、周期性重算 per-tin
      `CParams`，`Reconfigure` 重置估计器和基准参数；不改变包/流记账
- [x] ACK filter 量化：全局/tin/flow 增加 `ack_drop_bytes`，指标
      `tun_cake_ack_dropped_bytes_total`；保持 `ack_drops` 语义不变
- [x] 单元测试：`rtt=200ms` 时静态 target/interval 缩放；EWMA 收敛与
      target/interval 上下界；ACK 丢包计数、字节数、吞吐改善断言
- [x] 集成测试：真实 engine 路径下比较静态 vs `-rtt-auto` 的 sojourn
      峰值/p99、交付字节与丢弃；ACK 过滤在双向流量下减少队列包数并
      提高截止时间内交付的数据
- [x] 基准对比：新增 RTT 自适应 static/adaptive 场景与 ACK filter A/B
      列，实测数字追加到 `docs/benchmarks.md`
- [x] 文档：README、manual（参数/CLI/可观测性）、CHANGELOG 同步；
      `bash -n`、`gofmt`、`go build ./...`、`go vet ./...`、
      `go test -count=1 ./...` 全绿；`scripts/e2e-tun.sh rtt ackfilter`
      通过

### 验收口径

- 静态路径必须保持逐值不变：`rtt=200ms`、`diffserv4`、8 Mbit/s 时，
  tin1 仍是 target=36 ms、interval=231 ms（P16 回归基线）。
- `-rtt-auto` 只能在 `[baseTarget/4, baseTarget]` 内调整 target，
  interval 随 target 等比收紧且不低于 `2*target`；不得引入新的丢包路径。
- 平滑估计使用引擎内 enqueue→dequeue sojourn（RTT proxy），文档必须明确
  它不是端到端 TCP RTT；空闲样本不参与估计，避免把 0 拉低基线。
- ACK filter 仍只丢同向冗余纯 ACK，`ack_drop_bytes` 必须与
  `ack_drops * 丢弃包长` 对账；默认 `ack_filter=none` 时恒为 0。
- 基准使用确定性虚拟时钟；报告同时给出交付量、丢弃和时延，避免只优化
  单一指标。

## 3. 后续候选

- **P17-2 基准再上探**：在 P12 的 1/8/64/256 连接梯度之上，补充更高 pps /
  更大包长矩阵、观测（trace/metrics）开启前后的开销对比，更新
  `docs/benchmarks.md`。需要独占机器以降低墙钟噪声。
- **P18 数据面扩展**：IPv6 五元组分类、多队列 TUN、转发模式（当前是
  in-place qdisc 语义），需要先补契约测试再改热路径。
- **P19 运维闭环**：配置热更新/回滚、Prometheus 告警规则演练、长期 soak
  的 CI 化。

## 4. 通用完成定义（DoD）

1. 变更只落在迭代分支，`main` 不被直接推送。
2. 新增行为有测试或可执行验收脚本；文档给出复现命令。
3. `gofmt` 干净，`go build ./...`、`go vet ./...`、`go test -count=1 ./...`
   全绿；脚本通过 `bash -n`。
4. 涉及发布物的改动同步 `CHANGELOG.md` 与 `docs/RELEASE.md`。
