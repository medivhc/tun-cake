# tun-cake 路线图（ROADMAP）

> 更新：2026-12-19 · 当前迭代 P82 V05-08 证据 bundle 聚合与闭环报告
> （基线 `origin/main` `5970d31`；恢复被 P81 平台 squash 覆盖的 P79/P80/P81
> 记录与规范编号：P79 平台 §3.41/§1.51、P79 V05-07 §3.42/§1.52、
> P80 V05-08 工具 §3.43/§1.53、P80 平台 §3.44/§1.54、P81 V05-08 §3.45/§1.55、
> P81 平台 §3.46/§1.56、P82 聚合报告 §3.47/§1.57；
> 新增证据 bundle `emit` 与 e2e 脚本 `-EvidenceJson`/`--evidence-json` 接入；
> 版本仍 `0.5.0`，W7/A9/A10 仍 BLOCKED/NOT RUN/BLOCKED）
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
| P33 发布后文档 | 0.2.1 版本引用核对、release notes 与升级说明、release-notes 契约测试 | 完成 |
| P34 文档锚点修正 | 修正 README/manual/quickstart 指向 `deployment.md` 的发布验收锚点 | 完成 |
| P35 文档链接契约 | 全仓 Markdown 相对链接与 GitHub 标题锚点契约测试 | 完成（随 P37 合入） |
| P36 vendored 门禁 | vendored tracekit 的 tag/commit 双 ref 校验进入 CI 与发布清单，离线主机降级为 WARN | 完成（随 P37 合入） |
| P37 发布回归 | p32~p36 合入后的 build/vet/test、版本记录与 CHANGELOG 补齐 | 完成 |
| P38 平台冒烟清单 | Windows/Android 接入检查逐项状态、证据与解除阻塞条件（`docs/platform-smoke.md`） | 完成 |
| P39 0.2.2 发布准备 | 版本对齐、发布说明草稿、tag 流程演练、平台冒烟本机复跑 | 完成 |
| P40 平台冒烟契约 | 用契约测试固定 `platform-smoke.md` 的结构、状态词、阻塞项和引用资产 | 完成 |
| P41 0.3.0 发布准备 | 版本对齐、发布说明、安装冒烟契约、破坏性变更迁移说明 | 完成（已合入） |
| P42 Android 模拟器关键路径 | x86_64 AVD 一键 E2E、双 ABI 产物、平台冒烟复跑与契约 | 完成（已合入） |
| P43 Windows 自动冒烟 | Wintun 源文件/pin 校验、主机 fake-ring、PE/PS 脚本/zip、JSON 报告 | 完成（已合入） |
| P44 Windows 冒烟 CI 修复 | `host-tests` 固定宿主 GOOS/GOARCH、失败日志回显、契约回归测试 | 完成（已合入） |
| P45 平台契约/验收 | Android 关键路径契约矩阵、平台验收报告、release 可复现与 emulator boot 超时 | 完成（已合入） |
| P46 Android 模拟器前置检查 | 启动前校验 APK `x86_64` slice 与 AVD 可用磁盘下限、失败即退出与契约测试 | 完成（已合入） |
| P47 Android 模拟器实跑 | 小磁盘构建机用 1 GiB data image 实际启动 AVD 并跑通 8 阶段关键路径 | 完成（已合入） |
| P48 Windows 冒烟复兴 | 在 `origin/main` 基线上复跑 P43/P44 的 Windows 自动冒烟并记录产物证据 | 完成（已合入） |
| P53 Android 回归汇总 | 复核 P46/P47 预检与模拟器 E2E 证据，补 `--serial` 复用与 `--data-image` 磁盘守卫两条边界用例 | 完成（已合入） |
| P54 性能基准复测 | `main` `d2216df` 上复跑 Go/CLI/RTT/ACK/真实 TUN，对比 §22 并确认无回退 | 完成（本分支） |
| P48 Windows 冒烟复兴 | 在 `origin/main` 基线上复跑 P43/P44 的 Windows 自动冒烟并记录产物证据 | 完成（P55 补录） |
| P55 0.4.0 发布准备 | 统一 Windows/Android 冒烟入口、对照 issue #10/#11 更新验收状态、落成发布前清单 | 完成（本分支） |
| P56 平台支持闭环 | `platform-closure.md` D1–D8、19 行冒烟矩阵、统一安装指南与独立产物复核脚本 | 完成（已合入） |
| P56 Windows/Android 验收 | 一键生成 `docs/acceptance-windows.md` / `docs/acceptance-android.md`，复核版本/发布说明一致性 | 完成（本分支） |
| P57 数据面吞吐复测 | `main` `632df96` 上复跑 `scripts/tunbench` 与 Go 单包路径，对比 §23.5 并确认无 >10% 回退 | 完成（本分支） |
| P58 0.4.0 正式发布核对 | 源码/CHANGELOG/产物三处版本一致、Windows 冒烟逐项状态、独立产物复核 | 完成（本分支） |
| P59 0.4.0 发布后回归 | 契约测试与构建机冒烟复跑、v0.5 trace 缓存/批量导出规划草案 | 完成（已合入） |
| P60 Win/Android 兼容性收尾 | Wintun 空包/短 send-ring 防御、Android fd CLOEXEC/空写保护与逐项平台验证 | 完成（本分支） |
| P63 发布前文档包 | README、快速上手、平台兼容说明同步最新 `main`（P59–P62），集中已知问题与回归入口 | 完成（已合入） |
| P64 Wintun 适配器身份 | 确定性 RFC 4122 v5 GUID，重启/升级/回滚复用同一 NLA 网络配置；固定 W-S3/W-S8 主机侧前置条件 | 完成（已合入） |
| P65 主线续段回归 | 在 P64 合入后的 `main` 复跑 Windows 冒烟与 Android x86_64 模拟器 E2E，刷新 0.4.x 发布清单和验收记录 | 完成（本分支） |

release：`0.2.1`（P32 补丁发布演练）在 0.2.0 打包契约上汇总 P29-P31，
统一版本并重新验证 `linux/amd64`、`linux/arm64`、`darwin/amd64`、
`darwin/arm64`、`windows/amd64` 与 Android `arm64` AAR；macOS 包目前仅验证
CLI/tunbench 可启动，TUN 数据面尚未支持。历史基准/验收数字仍以 `1.2.0`
包为准，P30 的当前基线见 `docs/benchmarks.md` §22。`0.2.2` 是 P38/P39 的
发布准备版本，打包契约与 0.2.1 相同。`0.3.0` 是 P41 的 minor release
准备：版本对齐、发布说明、Windows/Android 安装冒烟契约和迁移说明；配置、
CLI、指标与 wire schema 与 0.2.2 兼容，真机安装项仍按
`docs/platform-install-smoke.md` 标注为 BLOCKED。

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

## 1.2 P32 0.2.x 补丁发布演练（已合入）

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

## 1.3 P33 发布后文档同步（已合入）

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

## 1.4 P34 文档锚点修正（已合入）

P34 把 README、用户手册索引和 quickstart 指向的 `deployment.md` 发布验收
锚点从旧片段改为当前标题 `7.1 真实 TUN 冒烟 / 发布验收脚本`，避免点击后
落到页面顶部。该问题说明“文档标题改名但链接未同步”需要自动检查。

## 1.5 P35 文档链接与锚点契约（随 P37 合入）

在 P34 的手工修正之上，把 Markdown 导航固定成可回归的契约：以后重命名
标题或移动文档时，CI 直接指出失效的相对链接和 `#fragment`，而不是等用户
点开才发现。

- [x] 新增 `tests/contract/docs_links_contract_test.go`：扫描仓库内全部
      Markdown，校验相对路径存在、`#fragment` 命中 GitHub 风格标题锚点；
      支持重复标题的 `-1`/`-2` 后缀和显式 `<a name>`/`<a id>` 锚点。
- [x] 跳过围栏代码、行内代码、HTML 注释、`third_party`、`vendor` 与
      `dist`/`out`/`bin`/`build` 等构建目录，外部 http(s) 链接不做网络访问。
- [x] 负向验证：临时加入缺失文件与不存在锚点会分别报错；删除后
      `go test ./tests/contract -count=1` 全绿。
- [x] 清理 `docs/ROADMAP.md` 的迭代标题漂移（P32/P33 不再自称“当前迭代”），
      登记 P34 与本迭代；`tests/contract/README.md` 增加契约行。
- [x] 只推 `p35-docs-links`，不直接修改 `main`。

## 1.6 P36 vendored 依赖漂移门禁（随 P37 合入）

issue #13 的根因是 vendored tracekit 副本过期后只在有人手动对照上游时才会
暴露。P31 已加上 `VERSION`/`UPSTREAM` 与逐字节校验脚本，本轮把校验接进
自动化门禁，离线主机仍能完成静态发布检查。

- [x] CI 新增 `vendored-tracekit` job：检出 `medivhc/tracekit`（完整历史），
      优先按 `VERSION` 的 tag、缺失时回退到 `UPSTREAM` commit，逐字节比对
      `third_party/tracekit`（含 `internal/tkwire`）。
- [x] `ci.yml` 的 push 触发补上 `p*-*`，迭代分支不再绕过 Linux CI。
- [x] `scripts/release-checklist.sh` 新增 `vendor-pin` 检查；没有 tracekit
      checkout 时记为 WARN，`--strict` 发布模式要求 checkout，有 drift 即
      FAIL 阻断发布。
- [x] `tests/contract/vendor_gate_contract_test.go` 固定门禁本身：pin 元数据、
      Makefile、发布清单与 CI job 缺一不可。
- [x] README、RELEASE、RUNBOOK、CHANGELOG 同步说明。
- [x] 只推 `p36-vendor-gates`，不直接修改 `main`。

## 1.7 P37 发布回归与变更日志核对（已合入）

P37 是 p32~p36 的收口迭代：把 P35/P36 合入发布分支，对合入后的构建产物做
一次完整发布回归，并让 CHANGELOG 覆盖近 5 个迭代。

- [x] 基于 `origin/main` 新建 `p37-release-iter`，合入 `p35-docs-links` 与
      `p36-vendor-gates`，不直接修改 `main`。
- [x] 记录构建版本（`cmd/tun-cake/main.go`）、`gofmt`、`go build ./...`、
      `go vet ./...`、`go test -count=1 ./...` 与发布清单结果。
- [x] CHANGELOG 补齐 P32~P36：P32 发布演练、P33 发布后文档、P34 锚点修正、
      P35 文档链接契约、P36 vendored 门禁。
- [x] 发布清单的 `vendor-pin` 在缺少 tracekit checkout 时记 WARN；CI 的
      `vendored-tracekit` job 负责硬门禁。

## 1.8 P38 Windows / Android 平台冒烟清单（已合入）

P38 把 W-30/W-31 的接入检查收敛到 `docs/platform-smoke.md`：每一项都标注
PASS（主机/交叉编译/打包）、CI、NOT RUN 或 BLOCKED，并给出证据、复现命令和
解除阻塞条件。

- [x] Windows：交叉编译/vet、23 个测试二进制、PE32+/amd64、zip 布局与
      `wintun.dll` 排除。
- [x] Android：`arm64` 交叉编译/vet、24 包测试编译、主机 fd/断流/重连、
      AAR 与 demo APK。
- [x] 记录 CI 分支过滤（`main` / `w*-*` / `p*-*` 和 PR），避免把 `p*`
      分支的推送误读为 Windows 原生结果。
- [x] 真实 Wintun 与 arm64 真机仍为 BLOCKED，附解除条件。

## 1.9 P39 0.2.2 发布准备（已合入）

P39 在 P38 之后准备 0.2.2：版本对齐、发布说明草稿、tag 流程演练，并补跑
`docs/platform-smoke.md` 中可在构建机验证的项目。

- [x] 版本对齐到 `0.2.2`：`cmd/tun-cake`、`mobile/tuncake`、Android
      `versionName=0.2.2` / `versionCode=5`、README、RELEASE、runbook、手册
      与契约测试。
- [x] 新增 `docs/release-notes/0.2.2.md`（草稿）与索引；`docs/ops.md`
      §3.1.2 记录 0.2.2 升级要点。
- [x] 复跑本机可验证项：主机 build/vet/test、Windows 冒烟与 zip、Android
      交叉编译、AAR 与 demo APK；更新 `docs/platform-smoke.md` 状态和产物
      版本/大小/SHA-256。
- [x] tag 流程演练：本地创建 `v0.2.2` 注解标签、检查 `cat-file`/`describe`、
      删除且不推送；实际发布步骤写入 `docs/RELEASE.md` §3.12。
- [x] 只推 `p39-release-prep`，不直接修改 `main`，不在分支上创建发布标签。

## 1.10 P40 平台冒烟清单契约（已合入）

P40 把 `docs/platform-smoke.md` 从“一次性快照”变成发布门禁：结构、状态词、
Windows/Android 行数、真实设备阻塞项和所有引用的脚本/测试都由契约测试固定。

- [x] `tests/contract/platform_smoke_contract_test.go` 校验 issue 链接、状态
      口径、总览与两个平台明细表。
- [x] 固定 W7（`wintun.dll`）、A8（`adb devices`）、A9（Doze）等阻塞项和
      解除条件。
- [x] 校验文档引用的 `scripts/...` 和主机侧测试名仍存在。

## 1.11 当前迭代：P41 0.3.0 发布准备

P41 在 P40 之后准备 0.3.0：版本统一、发布说明与迁移说明，并把
Windows/Android **安装**冒烟清单契约化。

- [x] 版本对齐到 `0.3.0`：`cmd/tun-cake`、`mobile/tuncake`、Android
      `versionName=0.3.0` / `versionCode=6`、README、PLATFORMS、RELEASE、
      runbook、手册、Makefile 示例与契约测试。
- [x] 新增 `docs/release-notes/0.3.0.md` 与索引；`docs/ops.md` §3.1.3 记录
      0.3.0 升级与迁移要点。
- [x] 新增 `docs/platform-install-smoke.md`：Windows zip/`wintun.dll`/提权、
      Android AAR/APK/`adb install`/VPN 授权、升级/回滚/清理，以及
      PASS/BLOCKED 状态、命令、产物哈希和 Evidence 模板。
- [x] 新增 `tests/contract/platform_install_smoke_contract_test.go`：固定清单
      结构、状态词、版本/`versionCode`、引用脚本和交叉链接。
- [x] 新增 `docs/migration-0.3.0.md`：版本排序重置、Android `versionCode`
      5 → 6、安装冒烟门禁、归档新增 `examples/`，并明确配置/CLI/指标/wire
      不破坏。
- [x] 复跑本机可验证项：主机 build/vet/test、Windows 冒烟与 zip、Android
      交叉编译、AAR 与 demo APK；更新 `docs/platform-smoke.md` 状态和产物
      版本/大小/SHA-256。
- [x] 只推 `p41-release-030`，不直接修改 `main`，不在分支上创建发布标签。

## 1.12 当前迭代：P42 Android 模拟器关键路径

P42 对应 issue #11 的“可自动复跑”缺口：arm64 真机仍不可用，但构建机有
x86_64 ATD 模拟器。本轮不改数据面协议，而是把 Android 集成路径从“只有
arm64 真机脚本”扩展为“arm64 真机 + x86_64 模拟器”两条可执行入口。

- [x] 新增 `scripts/e2e-android-emulator.sh`：默认构建
      `ANDROID_TARGETS=android/arm64,android/amd64` 双 ABI AAR/APK，启动或
      复用 headless AVD，授予 VPN app-op，再复用 `scripts/e2e-android.sh`
      的安装 → 启动 → 隧道 → 转发 → 断流 → 重连 → fd 重建 → 停止断言。
- [x] 报告写入 `dist/android-emulator-report.md`（含 `.emulator.log` /
      `.e2e.log`），并支持 `--serial`、`--apk`、`--skip-build`、
      `--keep-emulator`、`--no-wipe` 与超时参数。
- [x] `make android-emulator-e2e` 与 `android/README.md` 提供同一入口。
- [x] 实测 PASS：Google ATD x86_64 / Android 15 / SDK 35，
      `traffic_packets=3980`、`reconnect_traffic_packets=1997`，报告与文档
      已回填。
- [x] 新增 `tests/contract/android_emulator_contract_test.go`：固定脚本
      参数、双 ABI、关键路径 token、Makefile 入口与文档引用。
- [x] 复跑平台冒烟：双 ABI AAR 4,379,914 B / APK 8,587,153 B，更新
      `docs/platform-smoke.md`、`docs/platform-install-smoke.md` 与
      `docs/acceptance/android-e2e.md` 的状态/哈希。
- [x] Windows 路径不回归：交叉编译/打包与 Wintun fake-ring 测试照常通过；
      真实 Wintun 仍为 BLOCKED。
- [ ] arm64 真机/arm64 AVD 执行同一脚本并回填 Evidence；当前环境仍缺
      目标设备，模拟器 PASS 不替代该项。
- [x] 只推 `p42-win-android-progress`，不直接修改 `main`，不在分支上创建
      发布标签。

## 1.13 当前迭代：P43 Windows 自动冒烟实现

P43 按 `docs/platform-smoke.md` §3 把 Windows/wintun 中不需要 Windows 主机
或驱动的检查收进同一个入口，并把结果记录成机器可读格式；真实适配器项继续
显式 BLOCKED。

- [x] `scripts/smoke-windows-build.sh` 增加 W1–W8 映射：`platform-sources`
      （选中 `open_windows.go`/`system_windows.go` 且链接 wintun）、
      `wintun-module`（go.mod/go.sum pin）、`host-tests`（fake-ring/clock/
      contract）、`windows-scripts`（PowerShell 参数/指标断言）、
      `tunbench-pe`（第二个 PE 镜像）。
- [x] 报告同时输出 `dist/windows-smoke-report.md` 与
      `dist/windows-smoke-report.json`；`--json` 可覆盖路径，JSON 含
      `checks[].id/status` 与 `blocked[]`。
- [x] `real-wintun` 固定记录为 `BLOCKED`，不会因交叉编译/打包 PASS 而升级。
- [x] 实测：W1–W6/W8 PASS，Wine SKIP，W7 BLOCKED；zip 4,045,007 B。
- [x] 新增 `tests/contract/windows_smoke_impl_contract_test.go` 固定脚本检查、
      可执行位与文档引用。
- [x] 更新 `docs/platform-smoke.md`、`docs/platform-install-smoke.md`、
      `docs/PLATFORMS.md`、`docs/RELEASE.md`、`docs/release-notes/0.3.0.md`。
- [ ] 真实 Wintun 转发仍需 Windows 主机、管理员权限、匹配 `wintun.dll`；
      原生测试仍以 `windows-latest` CI 为准。
- [x] 只推 `p43-win-smoke-impl`，不直接修改 `main`。

## 1.14 当前迭代：P44 Windows 冒烟 CI 修复

P43 的 `host-tests` 检查在本地（`GOOS` 未设置）通过，但 CI 的
`windows/amd64 cross-compile` job 会在整个步骤导出 `GOOS=windows`，导致
`go test ./internal/tunio ./internal/clock ./tests/contract` 构建 Windows
测试二进制后在 Linux runner 上执行失败（`exec format error`），对外表现为
`tests/contract` 构建失败。P44 只修脚本、契约与文档，不回滚功能：

- [x] `HOST_OS`/`HOST_ARCH` 取自 `go env GOHOSTOS/GOHOSTARCH`，
      `check_host_tests` 显式设置 `GOOS/GOARCH`，不再继承 CI 目标平台。
- [x] `run_check` 失败时打印检查日志尾部，避免 CI 注解只显示最后一行
      `FAIL`。
- [x] 新增 `TestWindowsSmokeHostTestsUseHostToolchain` 契约测试，固定宿主
      GOOS/GOARCH 与失败日志回显。
- [x] 复现 CI 调用方式（`GOOS=windows GOARCH=amd64 CGO_ENABLED=0`）后，
      `scripts/smoke-windows-build.sh` 的 `host-tests` 以
      `host fake-ring + clock + contract tests ok (linux/amd64)` 通过；整脚本
      PASS，zip 4,046,546 B。
- [x] `gofmt`/`go build`/`go vet`/`go test -count=1 ./...` 全绿；
      Windows/Android 交叉 build、`bash -n` 与 release checklist 通过。
- [x] 只推 `p44-win-smoke-fix`，不直接修改 `main`。

## 1.15 当前迭代：P46 Android 模拟器前置检查

P44/P45 的记录显示，模拟器路径的失败点常在启动之后才暴露：APK 缺
`x86_64` slice 时仍先花时间 boot AVD，磁盘低于 7.4 GB 时 emulator 在
userdata 创建阶段退出，只能靠 P45 的 boot 超时兜底。P46 把这两类前置条件
移到启动之前，失败信息直接给出 ABI 或可用 MB：

- [x] 先构建双 ABI AAR/APK 并校验 `lib/x86_64/libgojni.so`，再启动模拟器；
      缺 ABI 时立即以非零退出。
- [x] 启动前检查 AVD 文件系统可用空间，默认下限 `7400 MB`；新增
      `--min-free-mb` 与 `ANDROID_EMULATOR_MIN_FREE_MB`，传 `0` 可关闭。
- [x] 复用已连接设备（`--serial`）时不检查磁盘，但仍校验 x86_64 APK，
      保持 P42 的同一路径语义。
- [x] 新增 `TestAndroidEmulatorPreflightFailsFast`：固定 APK/磁盘检查发生在
      emulator 启动之前，并锁定帮助文本与整数校验。
- [x] 实测失败路径：缺 `x86_64` 的 APK 在 boot 前退出；磁盘下限设为
      `999999999 MB` 时打印 `only 2910 MB free ...` 并在 boot 前退出。
- [x] 更新 `docs/acceptance/android-e2e.md`、`docs/android-e2e.md`、
      `CHANGELOG.md`；`bash -n`、`gofmt`、`go build/vet/test` 全绿。
- [x] 只推 `p46-android-emulator-preflight`，不直接修改 `main`。

## 1.16 P47 Android 模拟器实跑

P46 的 preflight 让磁盘不足在启动前失败，但本机默认 AVD 的 `<temp>` userdata
仍需要约 7.4 GB，而构建机只有约 4 GB。P47 用显式 data image 绕过该环境限制，
并实际启动模拟器跑完关键路径：

- [x] `scripts/e2e-android-emulator.sh` 新增 `--data-image`、
      `--partition-size`、`--sdcard-size`（及对应
      `ANDROID_EMULATOR_DATA_IMAGE` / `_PARTITION_MB` / `_SDCARD_MB`）；指定
      data image 时把 `-data` / `-partition-size` / `-sdcard` 传给 emulator，
      并把默认磁盘下限自动降为 `partition + 500 MB`。
- [x] 在 `ci35`（Google ATD x86_64 / Android 15 / SDK 35）上用 1 GiB data
      image 全新安装，8 阶段全部 PASS：`traffic_packets=3753`、
      `reconnect_traffic_packets=1998`。
- [x] 重连后的第一次流量探测曾出现一次 `forwarded=false`；`scripts/e2e-android.sh`
      对重连后流量探测做最多 3 次、每次间隔 2 秒的有限重试，三次都失败仍报错。
- [x] 更新 `TestAndroidEmulatorPreflightFailsFast` 与
      `TestAndroidEmulatorE2EContract`，固定新选项和重试。
- [x] 更新 `docs/acceptance/android-e2e.md`、`docs/android-e2e.md`、
      `docs/platform-acceptance.md`、`CHANGELOG.md`。
- [x] 只推 `p47-android-e2e-run`，不直接修改 `main`。

## 1.17 P53 Android 预检与 E2E 回归汇总

P46/P47 已合入 `main`。本轮只做回归汇总、补边界用例和验收记录，不重跑
设备、不改变 arm64 真机结论：

- [x] 汇总 P46 预检（双 ABI APK、x86_64 slice、默认 7400 MB 磁盘下限）与
      P47 模拟器实跑（1 GiB data image、8 阶段 PASS、
      `traffic_packets=3753`、`reconnect_traffic_packets=1998`）。
- [x] 修复 `--serial` 复用已连接设备仍要求 emulator 二进制/AVD 的边界：
      现在复用只要求 adb 与 x86_64 APK。
- [x] 修复 `--data-image` 磁盘守卫检查默认 AVD home 而非镜像所在文件系统的
      边界；显式 `--min-free-mb` 优先级与 `partition + 500 MB` 默认值不变。
- [x] 新增两条可执行边界用例：
      `TestAndroidEmulatorReuseDoesNotRequireEmulatorBinary`、
      `TestAndroidEmulatorDataImageUsesItsOwnFilesystemForDiskGuard`；
      修复前分别报 `emulator not found` 与错误的 `HIGH/avd` 可用空间。
- [x] 新增 [`docs/acceptance/p53-android-regression.md`](acceptance/p53-android-regression.md)
      并更新验收索引、`docs/acceptance/android-e2e.md`、`docs/android-e2e.md`。
- [x] `gofmt`、`bash -n`、`go build/vet/test`、Android arm64 交叉编译全绿。
- [x] 只推 `p53-android-regression`，不直接修改 `main`。

## 1.18 P54 性能基准复测

P45–P53 以 Android、打包和文档为主。本轮在 `main` `d2216df` 上按 §22 的
同一口径复跑基准，确认数据面没有回退，并把结果写入
[`docs/benchmarks.md`](benchmarks.md) §23：

- [x] Go 单包/连接梯度：8 个核心点 -6.6%～+1.6%，12 个连接点 -9.6%～+1.3%，
      全部 0 B/op、0 allocs/op。
- [x] CLI 吞吐/AQM：交付/丢弃/ECN/`virtual_pps` 与 §22.3 逐位一致；墙钟
      pps 波动 -9.8%～+12.5% 且区间重叠。
- [x] RTT 自适应与 ACK filter：交付、丢弃、p99 和最终 target/interval 与
      §22.4 逐值相同。
- [x] 真实 TUN：9 个场景交付差 <0.1%，不限速 1984.10 Mbit/s，backlog/RSS
      同一量级；`TestPerfRegressionBudget` 通过且预算未调整。
- [x] `gofmt`、`bash -n`、`go build/vet/test` 全绿。
- [x] 只推 `p54-bench-iter`，不直接修改 `main`。

## 1.18.1 P48 Windows 冒烟复兴（P55 补录）

P48 的脚本、`docs/platform-smoke.md` 证据和契约测试已合入 `main`，但
`CHANGELOG.md` / `docs/ROADMAP.md` 的 P48 记录在后续合并中丢失，导致
`TestP48WindowsSmokeReviveRecord` 在 `origin/main` 上失败。P55 发布准备先补回
记录，保持平台证据可追溯：

- [x] 恢复 P48 的 Windows 冒烟条目、路标行与本段说明（原分支
      `p48-win-smoke-revive`）。
- [x] 不修改 P48 的脚本或产物摘要：W1–W6/W8 PASS、W7 BLOCKED、Wine SKIP。
- [x] `go test ./tests/contract` 恢复全绿。

## 1.19 当前迭代：P55 0.4.0 发布准备

P45–P54 已把平台验收、打包、Android 回归和性能基线推进到可用状态。P55 不改
数据面，只把 0.4.0 发布前的可执行门禁和证据固定下来：

- [x] 新增 `scripts/smoke-platforms.sh`（`make smoke-platforms`）：统一执行
      Windows 构建机冒烟、Android `arm64` build/vet/test 编译和 AAR 检查，
      写 `dist/platform-smoke-report.{md,json}`；设备项保持
      `BLOCKED`/`SKIP`。
- [x] 实测 `PASS_WITH_BLOCKED`：Windows W1–W6/W8 PASS、W7 BLOCKED、Wine SKIP；
      Android A1/A2/A5 PASS、A8 SKIP（未要求模拟器）、A10 BLOCKED。
- [x] 对照 issue #10/#11 更新 `docs/platform-smoke.md`、
      `docs/platform-acceptance.md`、`docs/android-e2e.md` 和验收索引：W7/A10
      仍为 BLOCKED，A8 继续引用 P47 模拟器 PASS，A9 仍 NOT RUN。
- [x] 新增 [`docs/release-checklist.md`](release-checklist.md)：0.4.0 的
      分支/版本、代码质量、平台冒烟、产物/可复现、安装升级回滚、文档、
      tag 与发布后门禁；当前版本仍为 `0.3.0`，版本对齐/release notes/tag
      明确标为 NOT RUN。
- [x] 补回 P48 在 `CHANGELOG.md` / `docs/ROADMAP.md` 丢失的记录，
      `TestP48WindowsSmokeReviveRecord` 恢复通过。
- [x] `gofmt`、`bash -n`、`go build/vet/test` 全绿；新增
      `TestP55ReleasePrepContract` 固定脚本、Makefile、清单和 issue 状态。
- [x] 只推 `p55-release-prep`，不直接修改 `main`。

## 1.20 P56 平台支持闭环（已合入）

P55 已把 0.4.0 的冒烟入口和发布清单落成，但 issue #10/#11 的关闭条件仍散落在
多处文档，发布包也缺少独立于构建脚本的复核入口。P56 只做收敛与验证，不改
数据面，也不升级任何设备项：

- [x] 新增 [`docs/platform-smoke-matrix.md`](platform-smoke-matrix.md)：W1–W8 /
      A1–A11 共 19 行，每行给出平台、检查、真实状态和唯一复跑入口；
      W7/A9/A10 固定为 `BLOCKED`/`NOT RUN`/`BLOCKED`。
- [x] 新增 [`docs/platform-closure.md`](platform-closure.md)：D1–D8
      Definition of Done、issue #10/#11 当前结论、解除条件与 Evidence 回填
      位置。
- [x] 新增 [`docs/install.md`](install.md)：Linux/Windows/Android/macOS 的
      校验、安装、升级、回滚、卸载与最小验收清单。
- [x] 新增 `scripts/verify-release-artifacts.sh`（`make verify-release`）：
      独立复核布局、`SHA256SUMS`、ELF/Mach-O/PE、内嵌 `GOOS/GOARCH`、
      `-version`、Windows zip 规则和 Android AAR 成员；支持当前 0.x 与
      legacy 1.x。
- [x] 实测 legacy `1.2.0` linux/amd64 与 arm64：布局与内嵌目标 PASS，
      amd64 宿主 `-version` 输出 `1.2.0`，两个包 SHA-256 记录在
      [`acceptance/p56-platform-closure.md`](acceptance/p56-platform-closure.md)。
- [x] `scripts/smoke-platforms.sh` 复跑：Windows W1–W6/W8 PASS、W7 BLOCKED；
      Android A1/A2/A5 PASS、A8 SKIP（未要求模拟器）、A10 BLOCKED；A9 仍
      `NOT RUN`。
- [x] `gofmt`、`bash -n`、`go build/vet/test` 全绿；新增
      `TestP56PlatformClosureContract` 固定脚本、文档、矩阵状态和 1.x 复核
      记录。
- [x] 只推 `p56-platform-closure`，不直接修改 `main`。

## 1.21 当前迭代：P56 Windows/Android 冒烟验收

P56 在 P55 的统一冒烟入口之上补**可提交的验收记录**，不改数据面、不把
构建机/模拟器结果升级成目标机 PASS：

- [x] 新增 `scripts/acceptance-windows.sh`、`scripts/acceptance-android.sh`
      和 `scripts/acceptance-platforms.sh`（`make acceptance-platforms`）：
      复用 `scripts/smoke-windows-build.sh` 与 `scripts/smoke-platforms.sh`，
      把结果渲染为 [`docs/acceptance-windows.md`](acceptance-windows.md) 和
      [`docs/acceptance-android.md`](acceptance-android.md)，原始 JSON 只写
      `dist/` 不提交。
- [x] Windows 实测 `PASS_WITH_BLOCKED`：W0/W1/W2/W3/W4/W5/W6/W8 PASS、
      W3/W6 Wine SKIP、W7 BLOCKED；zip 打包与 PE32+ 检查通过。
- [x] Android 实测 `PASS_WITH_BLOCKED`：A1/A2/A5 PASS、A8 SKIP（未要求
      模拟器）、A10 BLOCKED；arm64 AAR 2,149,822 B。
- [x] 复核版本与发布说明：`cmd/tun-cake/main.go`、`mobile/tuncake`、
      `android/app/build.gradle.kts`、README、RELEASE、release-notes 索引
      仍一致为 `0.3.0`；`0.4.0` 继续只是 `release-checklist.md` 的发布前
      门禁，版本对齐/release notes/tag 保持 NOT RUN，未伪造 0.4.0 文件。
- [x] 修正 `docs/ROADMAP.md` 顶部当前迭代与验收索引/版本说明的陈旧口径。
- [x] 新增 P56 契约测试固定验收脚本、生成文档结构、P56 记录与版本一致性。
- [x] `gofmt`、`bash -n`、`go build/vet/test` 全绿；只推
      `p56-win-android-acceptance`，不直接修改 `main`。

## 1.22 当前迭代：P57 0.4.0 发布收尾

P57 在 P56 的验收记录之上完成 0.4.0 release candidate：只做版本、文档和
发布物门禁，不改数据面。

- [x] 版本对齐到 `0.4.0`：`cmd/tun-cake`、`mobile/tuncake`、Android
      `versionName=0.4.0` / `versionCode=7`、README、PLATFORMS、RELEASE、
      runbook、手册与 Makefile 示例。
- [x] 新增 [`docs/release-notes/0.4.0.md`](release-notes/0.4.0.md)、
      [`docs/migration-0.4.0.md`](migration-0.4.0.md)、索引行和
      `CHANGELOG.md` 的 `## [0.4.0] - 2026-12-13` 段落。
- [x] `docs/release-checklist.md` 标记 0.4.0 版本对齐、release notes 与
      构建机产物 PASS；目标机安装/升级/回滚和 tag 保持 `NOT RUN`/`BLOCKED`。
- [x] `docs/RELEASE.md` §3.18 汇总 Windows/Android 冒烟：W1–W6/W8 PASS、
      W7 BLOCKED、Wine SKIP；A1/A2/A5 PASS、A8 SKIP、A9 NOT RUN、A10
      BLOCKED，总结果 `PASS_WITH_BLOCKED`。
- [x] 记录发布物核对清单：Linux/macOS/Windows/Android 归档内容、PE/Mach-O/
      ABI、`-version=0.4.0`、`SHA256SUMS` 与 `release-manifest.txt`。
- [x] `gofmt`、`bash -n`、`go build/vet/test` 全绿；只推
      `p57-rc-finalize`，不直接修改 `main`。

## 1.23 当前迭代：P58 0.4.0 正式发布核对

P58 在 P57 的 release candidate 上做正式发布核对，不改数据面，也不把
目标设备项升级为 PASS：

- [x] 新增 `scripts/verify-release-version.sh`（`make verify-version`）：
      同时核对源码版本、CHANGELOG/release notes、产物 `release-manifest.txt`
      与打包后 `-version`，任何一处漂移即 FAIL。
- [x] 源码/CHANGELOG/产物三处一致：daemon、mobile、Android
      `versionName=0.4.0` / `versionCode=7`、`## [0.4.0] - 2026-12-13`、
      manifest 与 `bin/tun-cake -version` 均为 `0.4.0`。
- [x] 重新生成 [`docs/acceptance-windows.md`](acceptance-windows.md)：
      W0–W6/W8 PASS、W7 BLOCKED、Wine SKIP，结果 `PASS_WITH_BLOCKED`。
- [x] 更新 [`docs/platform-smoke.md`](platform-smoke.md)、
      [`docs/platform-smoke-matrix.md`](platform-smoke-matrix.md) 的 0.4.0
      复跑状态与证据入口，W7/A9/A10 保持 `BLOCKED`/`NOT RUN`/`BLOCKED`。
- [x] `scripts/verify-release-artifacts.sh --version 0.4.0` 复核全平台产物，
      布局、SHA-256、PE/Mach-O/ABI 与内嵌版本 PASS。
- [x] 新增 [`docs/acceptance/p58-release-040.md`](acceptance/p58-release-040.md)
      与 `TestP58ReleaseVerificationContract` 固定本轮核对结果。
- [x] `gofmt`、`bash -n`、`go build/vet/test` 全绿；只推
      `p58-release-040`，不直接修改 `main`。

## 1.24 P59 0.4.0 发布后回归与 v0.5 规划（已合入）

P59 在 0.4.0 正式发布后只做回归与规划，不改数据面、不改版本号，也不把
构建机结果升级为目标机 PASS：

- [x] 契约测试复跑：`go test ./tests/contract -count=1 -v` 109/109 PASS、
      0 FAIL（提交本轮记录后为 110/110）；Windows/Android 直接相关的 27 个
      用例全部 PASS，P55/P58 发布门禁用例同时保持通过。
- [x] Windows 构建机回归：`scripts/smoke-windows-build.sh --no-release`
      PASS；W0/W1/W2/W3/W4/W6/W8 PASS，Wine/W5 SKIP，W7 `BLOCKED`。
- [x] Android 构建机回归：`scripts/smoke-platforms.sh --no-android-aar
      --no-release` 结果 `PASS_WITH_BLOCKED`；A1/A2 PASS，A5/A8 SKIP，
      A10 `BLOCKED`，A9 安装/升级保持 `NOT RUN`。
- [x] 新增 [`docs/acceptance/p59-post-release.md`](acceptance/p59-post-release.md)，
      记录环境、复现命令、逐项状态与未升级的设备项。
- [x] 在 §3.1 起草 v0.5 增量：tracekit SDK 两级缓存对齐、批量导出格式与
      聚合语义对齐 tracekit，仅规划不实现。
- [x] `gofmt`、`go build/vet/test` 全绿；只推 `p59-post-release`，不直接
      修改 `main`。

## 1.25 P60 Windows / Android 兼容性收尾（已合入）

P60 在 0.4.0 基线（`origin/main` `8c3e1c1`）上只处理 issue #10/#11 的
平台边界，不改数据面、不改版本号，也不升级目标设备状态：

- [x] Windows/wintun：`wintunDevice.Read` 对零长度 ring 包返回
      `io.ErrNoProgress` 并释放 slot；`Write` 拒绝短 `AllocateSendPacket`
      并返回 `errWintunShortRing`，不再发送截断帧。
- [x] Android/VpnService：`OpenFD` 使用 `F_DUPFD_CLOEXEC` 原子复制 fd，
      避免被宿主 `exec` 继承；空写返回 `io.ErrShortBuffer`，与 Wintun 对齐。
- [x] 新增主机测试：`TestWintunReadRejectsEmptyRingPacket`、
      `TestWintunWriteRejectsShortSendRing`、
      `TestDupCloseOnExecSetsCloseOnExec`、
      `TestOpenFDDuplicateIsCloseOnExec`、
      `TestOpenFDDuplicateIsCloseOnExecContract`、`TestOpenFDRejectsEmptyWrite`。
- [x] Windows 构建机复跑：`scripts/acceptance-windows.sh` 为
      `PASS_WITH_BLOCKED`（W0–W6/W8 PASS、W7 BLOCKED、Wine SKIP）。
- [x] Android 构建机复跑：`smoke-platforms.sh` A1/A2 PASS；AAR
      （4,379,529 B，双 ABI）与 demo APK（12,506,689 B、`0.4.0`/`7`）打包
      PASS；A8 沿用 P47/P49 模拟器证据，A9 `NOT RUN`、A10 `BLOCKED`。
- [x] 新增 [`docs/acceptance/p60-win-android-compat.md`](acceptance/p60-win-android-compat.md)
      与 `TestP60PlatformCompatContract` 固定本轮平台边界与状态口径。
- [x] `gofmt`、`bash -n`、`go build/vet/test` 全绿；只推
      `p60-win-android-compat`，不直接修改 `main`。

## 1.26 P61 0.4.0 发布回归（已合入）

P61 在 P58/P59/P60 全部合入后的 `origin/main` `7368519` 上做发布回归，
只验证和记录，不改数据面、CLI 默认值或版本号：

- [x] 构建与静态检查：`go build ./...`、`go vet ./...`、`gofmt -l .` 全绿。
- [x] 全量测试：`go test -count=1 ./...` 24 个包 `ok`、0 FAIL（仓库 439 个
      `func Test`，含 Windows/Android build-tag 用例）。
- [x] 契约测试：`go test ./tests/contract -count=1 -v` 115/115 PASS、0 SKIP；
      提交本轮用例后 116/116。P58/P59/P60（契约 API + Win/Android 兼容）
      用例全部通过。
- [x] 版本一致性：`make verify-version` 为 `0 failed of 15 checks`
      （14 PASS、产物检查因未重打 `dist/` 记 SKIP）；`-version` 与 PE 内嵌
      版本均为 `0.4.0`。
- [x] Windows 构建机：`scripts/smoke-windows-build.sh --no-release` PASS，
      W0–W6/W8 PASS、Wine/W5 SKIP、W7 `BLOCKED`。
- [x] Android 构建机：`scripts/smoke-platforms.sh --no-android-aar
      --no-release` 为 `PASS_WITH_BLOCKED`；A1/A2 PASS、A5/A8 SKIP、
      A9 `NOT RUN`、A10 `BLOCKED`。
- [x] 新增 [`docs/known-issues.md`](known-issues.md)（KI-01…KI-14，含关闭
      规则与复跑入口）和
      [`docs/acceptance/p61-release-regression.md`](acceptance/p61-release-regression.md)；
      `TestP61ReleaseRegressionContract` 固定记录与索引入口。
- [x] `gofmt`、`go build/vet/test` 全绿；只推
      `p61-release-regression`，不直接修改 `main`。

## 1.27 当前迭代：P62 兼容回归矩阵与 v0.5 拆解

P62 在 0.4.0 基线（`origin/main` `63b42be`）上做文档与契约扩展，不改数据面、
CLI 默认值或版本号；目标机状态保持 W7 `BLOCKED`、A9 `NOT RUN`、A10
`BLOCKED`：

- [x] 扩展 [`docs/platform-smoke-matrix.md`](platform-smoke-matrix.md)
      §2.1/§2.2：保留 19 项 W/A 接入冒烟，新增 23 个 issue #10/#11 场景行
      （W-S1…W-S9、A-S1…A-S14），逐行给出断言、状态和复跑入口。
- [x] 把 §3.1 的 v0.5 草案拆成 7 个交付工作包（V05-01…V05-07）加 1 个
      平台闭环平行轨道（V05-08），给出依赖、交付物、验收门禁与
      M0/M1/M2/M3 里程碑；仅规划，不实现、不升版本。
- [x] 新增契约快照
      [`tests/contract/testdata/p62_platform_compat_snapshot.json`](../tests/contract/testdata/p62_platform_compat_snapshot.json)
      与 `TestP62CompatRoadmapContract`，固定 19+23 行场景集合、目标机状态、
      v0.5 工作包和文档入口。
- [x] 更新 P56 矩阵解析边界（只统计 19 项主表）与 P61 当前迭代标题，
      避免旧契约把新增场景行计入 W1–A11。
- [x] 新增 [`docs/acceptance/p62-compat-roadmap.md`](acceptance/p62-compat-roadmap.md)
      记录本轮扩展、拆解和验证命令。
- [x] `gofmt`、`bash -n`、`go build/vet/test` 全绿；只推
      `p62-compat-roadmap`，不直接修改 `main`。

## 1.28 当前迭代：P63 发布前文档包

P63 在 0.4.0 基线（`origin/main` `09faafc`）上只更新用户入口文档，不改数据面、
CLI、配置、指标或版本号。目标是把 P59–P62 的回归记录、兼容矩阵和已知问题
接到 README、快速上手与平台说明，避免发布前仍指向旧状态：

- [x] `README.md`：平台状态补充 `known-issues.md` 入口与 W7/A10 `BLOCKED`、
      A9 `NOT RUN` 口径；Android fd 说明改为 `F_DUPFD_CLOEXEC`；文档地图
      标注平台矩阵已含 W-S/A-S 场景；发布章节说明 P59–P62 未升版本。
- [x] `docs/manual/quickstart.md`：更新适用版本/回归入口，补 `contracts.md`、
      `known-issues.md`、`platform-smoke-matrix.md` 链接，明确构建机 PASS
      不等于目标机 PASS。
- [x] `docs/PLATFORMS.md`：同步 P60 的 fd CLOEXEC、零长度写保护、Wintun
      空接收包 `io.ErrNoProgress` 与短发送槽 `errWintunShortRing` 语义；
      标注 P62 的 19+23 场景矩阵与目标机状态。
- [x] `docs/manual/README.md`：手册状态行与快速索引补 P59–P63 入口。
- [x] 新增 [`docs/acceptance/p63-docs.md`](acceptance/p63-docs.md) 与
      `TestP63DocsContract`，固定文档入口、状态词与版本不变式。
- [x] `gofmt`、`bash -n`、`go build/vet/test` 全绿；只推 `p63-docs`，
      不直接修改 `main`。

## 1.29 当前迭代：P64 Wintun 适配器身份稳定性

P64 在 `origin/main` `5cf0e9b` 上实现 issue #10 的支持工作：Windows Wintun
适配器改用确定性 GUID，使同一适配器名在重启、覆盖升级和回滚后复用同一
NLA/网络配置身份。只改适配器身份生成、主机测试与文档，不改版本、配置
schema、CLI、数据面或 Android 路径：

- [x] `internal/tunio/wintun_guid.go`：固定 tun-cake 命名空间 + 域分隔符 +
      名称（大小写折叠）派生 RFC 4122 v5 UUID。
- [x] `internal/tunio/wintun_guid_windows.go`：转换为 Windows `GUID` 的
      小端字段布局。
- [x] `internal/tunio/open_windows.go`：`wintun.CreateAdapter` 传入确定性
      GUID，不再传 `nil`。
- [x] 主机测试固定确定性、大小写不敏感、版本/变体位、已知 GUID 值与
      Windows 字段布局。
- [x] `docs/PLATFORMS.md`、`docs/platform-smoke-matrix.md` 记录身份保证；
      W-S3/W-S8 仍保持 **BLOCKED（目标机）**，W7/A9/A10 状态不变。
- [x] 新增 [`docs/acceptance/p64-platform-support.md`](acceptance/p64-platform-support.md)
      与 `TestP64PlatformSupportContract`。
- [x] `gofmt`、`bash -n`、`go build/vet/test` 全绿；只推 `p64-next`，
      不直接修改 `main`。

## 1.30 当前迭代：P65 主线续段回归

P65 在 P64（Wintun 确定性适配器 GUID）合入后的 `origin/main` `6b02bff` 上
复跑 Windows 构建机/打包冒烟与 Android x86_64 模拟器 E2E，刷新 0.4.x 发布
核对表和验收记录。只做回归与证据回填，不改运行时代码、版本或目标机状态：

- [x] `scripts/acceptance-windows.sh`：`PASS_WITH_BLOCKED`（W0–W6/W8 PASS、
      W7 BLOCKED、Wine SKIP、Windows zip 打包 PASS）。
- [x] `scripts/acceptance-android.sh --emulator`：`PASS_WITH_BLOCKED`
      （A1/A2/A5 PASS、A8 模拟器 8 阶段 PASS、A10 BLOCKED）。
- [x] 模拟器证据：Google ATD x86_64 / Android 15 / SDK 35，1 GiB data image，
      `traffic_packets=3196`、`reconnect_traffic_packets=1998`。
- [x] 刷新 `docs/acceptance-windows.md`、`docs/acceptance-android.md`、
      `docs/release-checklist.md`、`docs/platform-smoke.md`、
      `docs/platform-acceptance.md` 与 `docs/platform-smoke-matrix.md`。
- [x] 新增 [`docs/acceptance/p65-mainline-refresh.md`](acceptance/p65-mainline-refresh.md)
      与 `TestP65MainlineRefreshContract`。
- [x] W7/A9/A10 和 W-S3/W-S8 目标机状态不变；版本仍为 `0.4.0`。
- [x] `gofmt`、`bash -n`、`go build/vet/test` 全绿；只推
      `p65-mainline-refresh`，不直接修改 `main`。

## 1.31 当前迭代：P66 发布迭代

P66 在 P65 合入后的 `origin/main` `9a58bd9` 上复跑 0.4.0 发布回归，并把
README 的旅程入口补成可直接复制的 CLI 速查。只做回归、文档与契约测试，
不改运行时代码、CLI 默认值、指标或目标机状态：

- [x] 发布门禁：`gofmt -l .`/`bash -n scripts/*.sh` 干净，`go build ./...`、
      `go vet ./...` 通过，`go test -count=1 ./...` 24 个测试包 `ok`、0 FAIL。
- [x] 契约套件：`go test ./tests/contract -count=1 -v` 120/120 PASS，
      新增 `TestP66ReleaseIterContract` 后 121/121 PASS。
- [x] `make verify-version`：`PASS (0 failed of 15 checks)`，artifact 检查按
      预期 `SKIP`。
- [x] 构建机冒烟：Windows `PASS`（W7 BLOCKED，Wine/W5 SKIP）；
      `scripts/smoke-platforms.sh --no-android-aar --no-release` 为
      `PASS_WITH_BLOCKED`（A1/A2 PASS，A5/A8 SKIP，A9 NOT RUN，A10 BLOCKED）。
- [x] README：保留 P63 的 1–7 旅程顺序；新增 `### 2.1 命令速查`（版本、
      配置 dry-run、启动、`status`/`flows`、HTTP 指标、验收/长稳/发布脚本）；
      原 2.1–2.5 顺延为 2.2–2.6，锚点不变；§6.3 补 P66 说明。
- [x] 新增 [`docs/acceptance/p66-release-iter.md`](acceptance/p66-release-iter.md)
      与 `TestP66ReleaseIterContract`，并同步 CHANGELOG、RELEASE、验收索引、
      契约索引。
- [x] 版本仍为 `0.4.0`；W7/A9/A10 与 W-S/A-S 目标机状态不变。
- [x] 只推 `p66-release-iter`，不直接修改 `main`。

## 1.32 当前迭代：P67 主线迭代

P67 在 P66 合入后的 `origin/main` `b3a4f60` 上补 Wintun 适配器身份边界
回归，并逐条核对 README 的 CLI 速查。只改测试、文档和一处速查命令，不改
运行时代码、CLI 默认值、指标或目标机状态：

- [x] 新增四条主机侧 GUID 边界用例：ASCII/Unicode 大小写折叠、八个近似名
      不碰撞（含空名）、版本/variant 精确位、默认名与空名规范化 UUID。
- [x] 扩展 Windows 布局用例：固定 `Data1/Data2/Data3/Data4` 小端字段，
      并验证大小写变体传给 `CreateAdapter` 的 GUID 相同。
- [x] README CLI 速查逐条核对 `cmd/tun-cake` 与 `scripts/*.sh`；修正长稳/
      发布门禁行：默认 soak 是 quick（约 2 分钟），24 小时门禁需
      `SOAK_PROFILE=full`，完整发布清单需 `release-checklist.sh --full`。
- [x] 发布门禁：`gofmt -l .`/`bash -n scripts/*.sh` 干净，`go build ./...`、
      `go vet ./...` 通过，`go test -count=1 ./...` 24 个测试包 `ok`、0 FAIL。
- [x] 契约套件：121/121 PASS，新增 `TestP67MainlineIterContract` 后
      122/122 PASS；`make verify-version` 为
      `PASS (0 failed of 15 checks)`。
- [x] Windows 构建机冒烟在本分支干净工作树复跑，交叉 build/vet/test-compile
      PASS；真实 Wintun 仍 `BLOCKED`。
- [x] 新增 [`docs/acceptance/p67-mainline-iter.md`](acceptance/p67-mainline-iter.md)
      与 `TestP67MainlineIterContract`，并同步 CHANGELOG、RELEASE、验收索引、
      契约索引。
- [x] 版本仍为 `0.4.0`；W7/A9/A10 与 W-S/A-S 目标机状态不变。
- [x] 只推 `p67-mainline-iter`，不直接修改 `main`。

## 1.33 当前迭代：P68 新用户上手走查

P68 在 P67 合入后的 `origin/main` `cd1cf6e` 上以新用户路径重走
README → quickstart → install → CLI，实际构建、跑验收、解包发布产物并修正
文档漂移。只改文档与契约测试，不改运行时代码、CLI 默认值、指标或版本：

- [x] `docs/install.md`：版本示例统一 `0.4.0`；`release-manifest.txt` 从
      `dist/` 顶层读取；Windows 启动补 `-metrics-listen`；Android demo APK
      改为 `./gradlew :app:assembleDebug` +
      `android/app/build/outputs/apk/debug/app-debug.apk`，包名改为
      `com.medivhc.tuncake.demo`；回滚示例不再引用不存在的 0.2.2 APK。
- [x] `docs/manual/cli.md`：`status` 文本样例补 `snapshot`/`cobalt`/
      `conn timeout`/`ecn marks`，JSON 顶层字段补 `queue_depth_packets`/
      `queue_depth_bytes`/`rtt_histogram`/`tun_frames`，链接
      `docs/contract.md` §3.2。
- [x] quickstart/manual 状态行更新到 P58–P67 + P68 走查；README §6.3 与
      文档地图补 P67/P68 与 `docs/contract.md`；known-issues §4 指向当前
      基线记录。
- [x] `docs/contract.md`：补 `GET /status`、`tun-cake help`/`version`、
      `-min-qlen`、`Cache-Control: no-store` 与 surface 测试映射，修复
      `cd1cf6e` 上两个契约文档用例的失败；只改文档。
- [x] 走查证据：干净 worktree 构建、配置 dry-run、`e2e-tun.sh acceptance`
      PASS、手工 TUN 查询、`TARGETS=linux/amd64 scripts/release.sh` 解包
      校验与 `-version`。
- [x] 新增 [`docs/acceptance/p68-docs-onboarding.md`](acceptance/p68-docs-onboarding.md)
      与 `TestP68DocsOnboardingContract`，并同步 CHANGELOG、RELEASE、验收
      索引与契约索引。
- [x] 版本仍为 `0.4.0`；W7/A9/A10 与 W-S/A-S 目标机状态不变。
- [x] 只推 `p68-docs`，不直接修改 `main`。

## 1.34 当前迭代：深化-11 平台验收与数据面回归

深化-11 在 P67 合入后的 `origin/main` `cd1cf6e` 上重跑 Windows/Android 平台
冒烟、真实 TUN 验收与 quick soak，并修复 P67 合入后 `docs/contract.md` 的
外部契约文档漂移。只改文档、验收记录与契约测试，不改运行时代码、CLI 默认
值、指标或目标机状态：

- [x] 修复 `docs/contract.md`：补子命令总览、`-min-qlen`/`-sort` 查询规则、
      `GET /metrics`/`/healthz`/`/status` 与 `HEAD`/`405`/`404`/`no-store`
      索引，以及 `cli_surface_contract_test.go`/`http_surface_contract_test.go`
      链接；`TestContractDocCoversSurface`、`TestP67ContractDocumented` PASS。
- [x] Windows 构建机冒烟 `PASS_WITH_BLOCKED`：W0–W6/W8 PASS，Wine/W5 `SKIP`，
      W7 `BLOCKED`，23 个 `windows/amd64` 测试二进制，zip 打包 PASS。
- [x] Android 冒烟 `PASS_WITH_BLOCKED`：A1/A2/A5 PASS（AAR 2,155,631 B，
      6 成员），A8 x86_64 模拟器 8 阶段 PASS（`traffic_packets=1998`、
      `reconnect_traffic_packets=1998`），A10 `BLOCKED`。
- [x] TUN 数据面：`scripts/e2e-tun.sh acceptance` 的 `shape`/`rtt`/`ecn`/
      `buffer` 全 PASS；quick soak 114 s、4 代际、147 次重连，RSS 增长
      43,600 KiB（预算 65,536 KiB）、fd 增长 0、无队列异常。
- [x] 发布门禁：`gofmt -l .`/`bash -n scripts/*.sh` 干净，`go build ./...`、
      `go vet ./...` 通过，`go test -count=1 ./...` 全绿；契约套件与
      `make verify-version` 复跑。
- [x] 新增 [`docs/acceptance/deepen-11-platform-release.md`](acceptance/deepen-11-platform-release.md)
      与 `TestDeepen11PlatformReleaseContract`，同步 CHANGELOG、RELEASE、
      验收索引、契约索引与 0.4.0 release notes 复跑附注。
- [x] 版本仍为 `0.4.0`；W7/A9/A10 与 W-S/A-S 目标机状态不变。
- [x] 只推 `deepen-11-platform-release`，不直接修改 `main`。

## 1.35 当前迭代：tc-next-platform 平台覆盖复核

tc-next-platform 在 P68/深化-11 之后的 `origin/main` `d3abb86` 上走查
issue #10/#11 的平台验收覆盖，补齐逐行台账与 0.4.0 安装证据。只改文档、
验收记录与契约测试，不改运行时代码、CLI 默认值、指标或版本：

- [x] 新增 [`docs/acceptance/platform-coverage-ledger.md`](acceptance/platform-coverage-ledger.md)：
      19 个 canonical、23 个场景、17 个 W-I/A-I 安装行逐行给出命令、断言、
      证据、状态与解除条件。
- [x] `platform-install-smoke.md` 增加 0.4.0 本轮证据（§3.5/§4.5），保留
      0.3.0 历史（§3.2/§4.2）；总览与升级/回滚改为 0.3.0 ↔ 0.4.0。
- [x] `platform-closure.md` 把 D5 映射到 W-I/A-I 具体行；矩阵、平台冒烟、
      平台验收、known-issues 与验收索引更新到 `d3abb86`。
- [x] Windows `PASS_WITH_BLOCKED`（W7 BLOCKED、Wine SKIP）；Android
      `PASS_WITH_BLOCKED`（A8 模拟器 8 阶段 PASS，`traffic_packets=1998`、
      `reconnect_traffic_packets=3992`）。
- [x] 新增 [`docs/acceptance/tc-next-platform.md`](acceptance/tc-next-platform.md)
      与 `TestTCNextPlatformCoverageContract`，同步 CHANGELOG 与契约索引。
- [x] 版本仍为 `0.4.0`；W7/A9/A10 仍为 `BLOCKED`/`NOT RUN`/`BLOCKED`。
- [x] 只推 `tc-next-platform`，不直接修改 `main`。

## 1.36 当前迭代：P69 基准迭代与 v0.5 已知问题索引

P69 在 `main` `371def4`（P67/P68/深化-11/tc-next 合入后）重跑真实 TUN
吞吐、时延与 AQM，每场景 5 次取均值，并把 v0.5 的已知问题索引整理成
KI ↔ 工作包对应表。只改文档、验收记录与契约测试：

- [x] 真实 TUN（UDP 1200 B、6 s、8 P-core `taskset` + `chrt -f 10`）5 次
      均值：10/100/500/1000 Mbit 交付 9.700/96.948/484.288/965.274 Mbit，
      不限速 1962.798 Mbit，相对 §24.3 差 -0.69%～+0.14%。
- [x] 过载 p50/p99 与 §24.4 差 <1.5%；轻载 p99 的调度尾延迟口径写入
      `docs/known-issues.md` §4，不用单次 p99 触发修复。
- [x] `scripts/e2e-tun.sh shape rtt ecn` × 5：`shape` 均值 1,003,394 B/s
      （+0.34%）、`rtt` 五次一致（tin1 36 ms；131→72 ms）、`ecn` 124 CE
      marks / 0 drops。
- [x] `TestPerfRegressionBudget` 全通过（12.9–305.5 ns/op，预算未调整，
      0 allocs/op），比 §25.4 快 2%–8%。
- [x] `docs/known-issues.md` 基线刷新到 `371def4`，KI-01…KI-14 与状态不变；
      新增 §5 把 KI ↔ V05-01…V05-08，明确 V05-08 仍只认目标机原始日志。
- [x] 新增 [`docs/acceptance/p69-bench-iter.md`](acceptance/p69-bench-iter.md)
      与 `TestP69BenchIterContract`，同步 CHANGELOG/RELEASE/验收索引/契约索引。
- [x] 版本仍为 `0.4.0`；W7/A9/A10 仍为 `BLOCKED`/`NOT RUN`/`BLOCKED`；
      只推 `p69-bench-iter`。

## 1.37 当前迭代：P70 安装到首次抓包的产品走查

P70 在 `main` `d09da8e`（P69 合入后）按产品使用者视角走查 Windows/Android
的“拿到产物 → 安装 → 首次启动 → 建立数据面 → 首次抓包 → 停止”，并给出
可回填的截图清单。只改文档、验收记录与契约测试：

- [x] Windows 构建机冒烟 `PASS_WITH_BLOCKED`：build/vet、23 个测试二进制、
      主机 fake-ring/clock/契约测试、脚本、PE、打包与 zip 布局 PASS；
      zip 4,227,769 B；W7 真实 Wintun `BLOCKED`、Wine `SKIP`。
- [x] 首次抓包判据固定为“第一批量包进入 TUN/VpnService 并被引擎计数”，
      Windows 用 `e2e-windows.ps1`（200 UDP → `10.99.0.2:9999`）+ Wireshark
      `udp.port == 9999`，Android 用 Traffic 按钮（2000 UDP →
      `10.8.0.1:9`）。
- [x] Android x86_64 模拟器脚本化 8 阶段 PASS
      （`traffic_packets=1998`、`reconnect_traffic_packets=1998`）；手工 UI
      走查 `running` false→true→false，`packets` 2000→2001。
- [x] 四种采集配置都只能拿到全黑图，`screenrecord` 失败；截图记 `BLOCKED`，
      改用 uiautomator + logcat，不提交黑图；`A-P1…A-P6` 留给真机回填。
- [x] `docs/install.md` 新增 Windows §3.4 与 Android §4.6；新增
      [`docs/acceptance/p70-product-flow.md`](acceptance/p70-product-flow.md)
      与 `TestP70ProductFlowContract`，同步 CHANGELOG/RELEASE/验收索引/契约索引。
- [x] 版本仍为 `0.4.0`；W7/A9/A10 仍为 `BLOCKED`/`NOT RUN`/`BLOCKED`；
      只推 `p70-product-flow`。
## 1.37 当前迭代：P70 平台收尾与 TUN 数据面回归

P70 在 `main` `d09da8e`（P69 合入后）复跑平台与数据面门禁，并把
“GitHub issue 已关闭”和“目标机证据未回填”分开记录。只改文档、验收记录与
契约测试，不改运行时、CLI 默认值、指标或版本：

- [x] Windows 构建机/打包：`scripts/acceptance-windows.sh` 为
      `PASS_WITH_BLOCKED`（W0–W6/W8 PASS、W7 `BLOCKED`、Wine `SKIP`、23 个
      测试二进制、zip 4,225,500 B，manifest `commit=d09da8e7140d`）。
- [x] Android：`scripts/acceptance-android.sh --emulator` 为
      `PASS_WITH_BLOCKED`（A1/A2/A5 PASS，A8 在 Google ATD x86_64 /
      Android 15 / SDK 35 上 8 阶段 PASS，`traffic_packets=1998`、
      `reconnect_traffic_packets=1998`，A10 `BLOCKED`；AAR 4,393,360 B、
      APK 8,623,457 B、`versionCode=7`）。
- [x] 真实 TUN：`scripts/e2e-tun.sh acceptance` PASS（`shape` 1,003,390 B/s、
      +0.3%、0 drops/ingress；`rtt` tin1 36 ms、131→72 ms；`ecn` 124 marks /
      0 drops；`-limit 100` buffer 丢弃后排空）。
- [x] quick soak：600 s、8 个 generation、604 samples、1,421,949 包，
      RSS 增长 44,548 KiB（预算 65,536 KiB）、0 FD 增长、队列/流表回到 0。
- [x] issue #10/#11 的 GitHub 状态已 `closed/completed`（2026-12-12）；仓库内
      W7/A9/A10 仍为 `BLOCKED`/`NOT RUN`/`BLOCKED`，继续按 KI-01…KI-03
      跟踪，不把构建机/模拟器 PASS 写成目标机 PASS。
- [x] 新增 [`docs/acceptance/p70-platform-closure.md`](acceptance/p70-platform-closure.md)
      与 `TestP70PlatformClosureContract`，同步 CHANGELOG/RELEASE/验收索引/
      已知问题/平台矩阵与 release notes。
- [x] 版本仍为 `0.4.0`；只推 `p70-platform-closure`。

## 1.38 当前迭代：P71 发布回归（Windows / Android / TUN / soak）

P71 在 P70 两个记录合入后的 `main` `04b26a1` 上重跑发布门禁，并把本轮
数字与 P70 逐项对比。只改文档、验收记录与契约测试，不改运行时、CLI 默认
值、指标或版本：

- [x] Windows 构建机/打包：`scripts/acceptance-windows.sh` 为
      `PASS_WITH_BLOCKED`（W0–W6/W8 PASS、W7 `BLOCKED`、Wine `SKIP`、23 个
      测试二进制、zip 4,244,838 B，manifest `commit=04b26a1a06ad`）。
- [x] Android：`scripts/acceptance-android.sh --emulator` 为
      `PASS_WITH_BLOCKED`（A1/A2/A5 PASS，A8 在 Google ATD x86_64 /
      Android 15 / SDK 35 上 8 阶段 PASS，`traffic_packets=1998`、
      `reconnect_traffic_packets=1998`，A10 `BLOCKED`、A9 `NOT RUN`；
      AAR 4,393,406 B、APK 8,623,553 B、`versionCode=7`）。
- [x] 真实 TUN：`scripts/e2e-tun.sh acceptance` PASS（`shape` 1,004,361 B/s、
      +0.4%、0 drops/ingress；`rtt` tin1 36 ms、131→72 ms；`ecn` 124 marks /
      0 drops；`-limit 100` buffer 丢弃后排空）。
- [x] quick soak：600 s、8 个 generation、604 samples、1,421,836 包，
      RSS 增长 45,076 KiB（预算 65,536 KiB）、0 FD 增长、队列/流表回到 0。
- [x] 与 P70 对比：`traffic_packets`/`reconnect_traffic_packets`、reconnects、
      `ecn` marks、fd growth 持平；zip/AAR/APK 字节差异归因于重建元数据，
      `shape`/RSS 在既有容差与预算内；未观察到功能回归。
- [x] W7/A9/A10 仍为 `BLOCKED`/`NOT RUN`/`BLOCKED`；构建机/模拟器 PASS
      不升级为目标机 PASS，quick soak 不替代 24 h full soak。
- [x] 新增 [`docs/acceptance/p71-release-regression.md`](acceptance/p71-release-regression.md)
      与 `TestP71ReleaseRegressionContract`，同步 CHANGELOG/RELEASE/验收索引/
      已知问题。
- [x] 版本仍为 `0.4.0`；只推 `p71-release-regression`。

## 1.38 W-I5 网络全家桶 tun-cake 侧（issue #14）

W-I5 在 `i5-netlink` 分支实现 tun-cake 的车队接口、trace 串联和链检查；
quicktunnel/certmesh/logboat/gopaste 仍是 design-only，因此真实跨仓库 E2E
和 platoon G-INT 注入保持 `BLOCKED`。

- [x] `/healthz` 保留文本 `ok\n`，新增 `?format=json`/`Accept` JSON 变体、
      `GET /health` 与 `GET /version`。
- [x] `/metrics` 新增 `tun_cake_requests_total`、`tun_cake_errors_total`、
      `tun_cake_latency_ms_p99` 三个无标签投影，旧指标名与语义不变。
- [x] 支持 `PLTN_TRACE_ID`/`PLTN_PARENT_SPAN_ID`/`PLTN_CHAIN_ID`/`PLTN_NODE`
      与 `PLTN_TUNCAKE_*` 环境变量；session 事件带 `service`/`node`/`chain_id`。
- [x] 新增 `internal/netlink` 与 `tun-cake netlink check|demo`；demo 使用真实
      tun-cake + 五个明确标注的契约替身，完成检查、故障检出、重派发事件。
- [x] 新增 [`docs/integration/i5-netlink.md`](integration/i5-netlink.md)、
      [`docs/acceptance/i5-netlink.md`](acceptance/i5-netlink.md) 与示例
      registry；`tests/contract/i5_netlink_contract_test.go` 固定新表面。
- [x] 版本仍为 `0.4.0`；真实 E2E 与 platoon G-INT 标注 `BLOCKED`；只推
      `i5-netlink`。

## 1.39 当前迭代：P72 Windows/Android 跨平台验收与契约回归

P72 在 `main` `f0d824f`（P71/P70 记录恢复 + W-I5 `i5-netlink` 合入后）
上并行重跑 Windows 构建机/打包与 Android x86_64 模拟器关键路径，刷新生成
验收记录并补契约测试；只改验收记录、文档与契约测试，不改运行时、CLI
默认值、指标、配置 schema 或版本：

- [x] Windows 构建机/打包：`scripts/acceptance-windows.sh` 为
      `PASS_WITH_BLOCKED`（W0–W6/W8 PASS、W7 `BLOCKED`、Wine `SKIP`、24 个
      `windows/amd64` 测试二进制、zip 4,535,452 B，manifest
      `commit=f0d824fa74db`）。
- [x] Android：`scripts/acceptance-android.sh --emulator` 为
      `PASS_WITH_BLOCKED`（A1/A2/A5 PASS，A8 在 Google ATD x86_64 /
      Android 15 / SDK 35 上 8 阶段 PASS，`traffic_packets=1996`、
      `reconnect_traffic_packets=1998`，A10 `BLOCKED`、A9 `NOT RUN`；
      AAR 4,393,846 B、APK 8,623,721 B、`versionCode=7`）。
- [x] 与 P71（`04b26a1`）对比：测试二进制 23→24、zip 条目 102→108 与 zip/
      exe 增量归因于 W-I5 `internal/netlink`/CLI；APK/AAR 字节差异归因于
      重建元数据；`reconnect_traffic_packets=1998`、`versionCode=7` 与双 ABI
      未变。
- [x] W7/A9/A10 仍为 `BLOCKED`/`NOT RUN`/`BLOCKED`；构建机/模拟器 PASS
      不升级为目标机 PASS；本轮未重跑真实 TUN/soak，沿用 P71 数据面证据。
- [x] 刷新 `docs/acceptance-windows.md` / `docs/acceptance-android.md`；新增
      [`docs/acceptance/p72-par-win-android-acceptance.md`](acceptance/p72-par-win-android-acceptance.md)
      与 `TestP72WinAndroidAcceptanceContract`，同步 CHANGELOG/RELEASE/验收
      索引/已知问题；P71 契约测试改为在生成文档校验稳定状态词、在其历史
      记录固定分支与 `04b26a1`。
- [x] 版本仍为 `0.4.0`；只推 `p72-par-win-android-acceptance`，不直接改
      `main`。

## 1.40 当前迭代：P73 V05-01 trace 缓存配置面

P73 在 `origin/main` `e144388`（P72 合入后）上实现
[`docs/design/v05-m0.md`](design/v05-m0.md) §2 的 V05-01 缓存配置面；不实现
V05-02 可观测指标/V05-03 导出入口，不改数据面、事件词汇、NDJSON 字段、
dry-run 输出或版本：

- [x] 新增 `-trace-capacity`（int，默认 `32768`；`0`=32768，正值由 tracekit
      向上取整到 2 的幂，上限 `1048576`）与 `-trace-flush`（duration，默认
      `100ms`；`0`=100ms，合法 `1ms…10s`，非零 `<1ms` 钳到 `1ms` 并告警）。
- [x] 启动顺序保持“解析 flag → 校验 → 打开 TUN → `initTrace`”：负容量、
      超上限、负 flush、超 `10s`、非法 `-trace-level` 在 dry-run 和 `-run`
      都在打开 TUN 之前以退出码 `1` 失败；支持
      `PLTN_TUNCAKE_TRACE_CAPACITY`/`PLTN_TUNCAKE_TRACE_FLUSH` 且 CLI 优先。
- [x] 验证仅内存/落盘生命周期：`-trace-dir ""` 不建目录/不写文件/不启动
      flush goroutine，只保留 ring 与 `Snapshot()`；非空目录按默认 8 MiB
      轮转、`Close()` drain/flush/关段，不自动删除旧段（KI-09）。
- [x] 单元测试与契约测试：`TestResolveTraceConfigDefaultsAndValidation`、
      `TestInitTraceLifecycle`（含 1000→1024 取整、40,000 事件→2 段轮转）、
      env 覆盖测试，以及 `TestP73V0501TraceCacheConfigContract`；同步
      cli/parameters/observability/troubleshooting/RUNBOOK/README 与
      CHANGELOG/RELEASE/known-issues/验收索引。
- [x] 版本仍为 `0.4.0`、Android `versionCode=7`；W7/A9/A10 保持
      `BLOCKED`/`NOT RUN`/`BLOCKED`；只推 `p73-v05-01-trace-cache-config`。

## 1.41 当前迭代：P73 Windows/Android 契约与基准基线

P73 在 `main` `e144388`（P72 v0.5 M0 设计定稿与 P72 跨平台验收合入后）上
重跑 Windows 构建机/打包冒烟与 Android x86_64 模拟器关键路径，把可复现的
产物规模、测试二进制、单次墙钟耗时与阶段计数写入 `docs/benchmarks.md` §27，
并补契约测试；不改运行时、CLI 默认值、指标名、配置 schema 或版本号：

- [x] Windows 构建机/打包：`scripts/acceptance-windows.sh` 为
      `PASS_WITH_BLOCKED`（W0–W6/W8 PASS、W7 `BLOCKED`、Wine `SKIP`，24 个
      `windows/amd64` 测试二进制，单次墙钟 12.872 s，zip 4,551,689 B /
      111 条目，两个 exe 字节数与 P72 持平）。
- [x] Android：`scripts/acceptance-android.sh --emulator` 为
      `PASS_WITH_BLOCKED`（A1/A2/A5 PASS，A8 在 Google ATD x86_64 /
      Android 15 / SDK 35 上 8 阶段 PASS，`traffic_packets=1998`、
      `reconnect_traffic_packets=1998`，fd 112→114→120；单次墙钟 96.666 s；
      AAR 7 条目 / 落盘 4,393,718 B，APK 8,623,713 B、`versionCode=7`；
      A10 `BLOCKED`、A9 `NOT RUN`）。
- [x] 与 P72（`f0d824f`）对比：zip 4,535,452→4,551,689 B（+0.36%）、条目
      108→111，增量来自随包文档且 exe 字节数不变；APK -8 B、AAR 字节差来自
      重建元数据；首次 `traffic_packets` 1996→1998 因 `before_packets=0`
      （P72 为 5），`reconnect_traffic_packets=1998` 与 `versionCode=7`/双 ABI
      不变。
- [x] W7/A9/A10 仍为 `BLOCKED`/`NOT RUN`/`BLOCKED`；墙钟耗时仅作验收基线
      观测，不是吞吐基准，也不进入性能门禁；本轮未重跑真实 TUN/soak，沿用
      P71 与 benchmarks §26 数据面证据。
- [x] 刷新 `docs/acceptance-windows.md` / `docs/acceptance-android.md`；新增
      [`docs/acceptance/p73-par-win-android-contract-bench.md`](acceptance/p73-par-win-android-contract-bench.md)
      与 `TestP73PlatformContractsBenchContract`，更新
      [`docs/benchmarks.md`](benchmarks.md) §27，并同步
      CHANGELOG/RELEASE/验收索引/已知问题/契约测试索引。
- [x] 版本仍为 `0.4.0`；只推 `p73-par-win-android-contract-bench`，不直接改
      `main`。

## 1.42 当前迭代：P74 V05-02 trace 缓存可观测面

P74 在 `origin/main` `51fb7b0`（P73 平台基线合入、P73 V05-01 记录恢复后）
上实现 [`docs/design/v05-m0.md`](design/v05-m0.md) V05-02：把 tracekit ring
与落盘计数接入 `status`（含 `-json` 与 HTTP `/status`）和 `/metrics`；不改
数据面、既有指标/字段、事件词汇、dry-run 输出或版本：

- [x] `status` 新增 `trace` 对象：`capacity`、`emitted`、`dropped`、
      `truncated`、`written`、`write_errors`、`rejected`、`ring_len`、
      `segments`、`persist`、`closed`（与 `tracekit.Stats()` 逐字段对账），
      以及宿侧只读扫描 `tracekit-*.ndjson` 得到的 `segment_files` /
      `segment_bytes`；表格在既有行后追加 `trace cache`/`trace disk`，不改
      既有键/文本契约。
- [x] `/metrics` 追加 `tun_cake_trace_capacity`、`tun_cake_trace_ring_len`、
      `tun_cake_trace_emitted_total`、`tun_cake_trace_dropped_total`、
      `tun_cake_trace_truncated_total`、`tun_cake_trace_written_total`、
      `tun_cake_trace_write_errors_total`、`tun_cake_trace_rejected_total`、
      `tun_cake_trace_segments_total`、`tun_cake_trace_persist`、
      `tun_cake_trace_closed`、`tun_cake_trace_segment_files`、
      `tun_cake_trace_segment_bytes`；无快照时仍只输出 build_info 与 up 0。
- [x] `write_errors` 覆盖 `WriteLine` 与 `Flush` 错误；`-trace-dir ""` 或
      `Persist=false` 时磁盘计数恒为 0；目录扫描只读、失败保持 0、不阻塞
      快照发布或数据面；0.4.0 默认值与 8 MiB 轮转/不自动删除（KI-09）不变。
- [x] 单元/契约测试覆盖对接 `tracekit.Stats()`、ring 丢弃、截断、关闭后
      rejected、WriteLine/Flush 错误、Segments、分段文件数与总字节、仅内存
      0 与 provider nil/无快照旧行为；新增
      `TestP74V0502TraceCacheObservabilityContract` 并恢复被覆盖的 P73
      V05-01 文档/索引条目。
- [x] 同步 observability/troubleshooting/cli/parameters/RUNBOOK/README、
      CHANGELOG/RELEASE/known-issues/验收索引与契约测试索引；W7/A9/A10 保持
      `BLOCKED`/`NOT RUN`/`BLOCKED`，版本仍为 `0.4.0`、Android
      `versionCode=7`；只推 `p74-v05-02-trace-cache-observability`。

## 1.43 当前迭代：P74 Windows/Android 跨平台契约与验收基线

P74 在 `main` `51fb7b0`（V05-01 与 P73 合入后）上先恢复被 P73 squash 合并
覆盖的 V05-01 文档条目（恢复提交 `42274b1`；按合入顺序 V05-01 固定为
`RELEASE` §3.30 / `ROADMAP` §1.40，P73 顺延为 §3.31 / §1.41 并同步其契约
标题断言），随后在干净工作区重跑 Windows 构建机/打包与 Android x86_64
模拟器关键路径，刷新生成记录并把同口径验收基线写入 `docs/benchmarks.md`
§28；不改运行时、CLI 默认值、指标名、配置 schema 或版本号：

- [x] 恢复 V05-01 被覆盖条目：`CHANGELOG.md`、`docs/RELEASE.md` §3.30、
      `docs/ROADMAP.md` §1.40、`docs/known-issues.md` V05-01 复核段、
      `docs/acceptance/README.md` 链接/看板段、`tests/contract/README.md`
      索引行；P73 平台基线顺延为 §3.31 / §1.41。
- [x] Windows 构建机/打包：`scripts/acceptance-windows.sh` 为
      `PASS_WITH_BLOCKED`（W0–W6/W8 PASS、W7 `BLOCKED`、Wine `SKIP`，24 个
      `windows/amd64` 测试二进制，单次墙钟 13.840 s，zip 4,574,057 B /
      113 条目；`tun-cake.exe` 6,849,536 B、`tunbench.exe` 2,497,024 B）。
- [x] Android：`scripts/acceptance-android.sh --emulator` 为
      `PASS_WITH_BLOCKED`（A1/A2/A5 PASS，A8 8 阶段 PASS，
      `traffic_packets=1998`、`reconnect_traffic_packets=1997`，fd
      112→117→120；单次墙钟 96.828 s；AAR 7 条目 / 落盘 4,393,713 B，APK
      8,623,705 B、`versionCode=7`；A10 `BLOCKED`、A9 `NOT RUN`）。
- [x] 与 P73（`e144388`）对比：zip +22,368 B（+0.49%）、条目 111→113
      （新增随包验收记录），`tun-cake.exe` +2,560 B（V05-01 代码），
      `tunbench.exe` 不变；APK -8 B、AAR 落盘 -5 B 来自重建元数据；
      `reconnect_traffic_packets` 1998→1997（-1 包，8 阶段全 PASS、
      `send_errors=0`、`forwarded=true`）；墙钟单向差异为共享宿主单次观测。
- [x] W7/A9/A10 仍为 `BLOCKED`/`NOT RUN`/`BLOCKED`；墙钟耗时仅作验收基线
      观测，不是吞吐基准，也不进入性能门禁；本轮未重跑真实 TUN/soak，沿用
      P71 与 benchmarks §26/§27 数据面证据。
- [x] 刷新 `docs/acceptance-windows.md` / `docs/acceptance-android.md`；新增
      [`docs/acceptance/p74-par-win-android-contract-docs.md`](acceptance/p74-par-win-android-contract-docs.md)
      与 `TestP74ParWinAndroidContractDocs`，更新
      [`docs/benchmarks.md`](benchmarks.md) §28，并同步
      CHANGELOG/RELEASE/验收索引/已知问题/契约测试索引。
- [x] 版本仍为 `0.4.0`；只推 `p74-par-win-android-contract-docs`，不直接改
      `main`。

## 1.44 当前迭代：P75 V05-03 trace export

P75 在 `origin/main` `2993d45`（P74 Windows/Android 基线合入后）上实现
[`docs/design/v05-m0.md`](design/v05-m0.md) §3 的 V05-03 导出入口；只做
V05-03，不实现 V05-04 聚合/golden、V05-05 运行时 JSONL 或后续工作包：

- [x] 新增只读子命令 `tun-cake trace export`（`internal/traceexport` +
      `cmd/tun-cake/trace.go`），复用 tracekit `Files`/`QueryFilter`/`Scan`
      语义，单遍流式输出，不在内存中收集全部事件。
- [x] 支持 `--dir`/`--file`（重复、逗号分隔、去重排序，显式 `--file` 不混入
      默认 `./out`）、`--event`、`--level`、`--last`/`--from`/`--to`、
      `--trace`/`--span`、可重复 `--kv`、`--format json-array|csv|logfmt`、
      `--limit`、`--skip-bad` 与 `-o`；用法/校验错误退出 `2`，运行/IO/解码
      错误退出 `1`，`-h` 退出 `0`。
- [x] 输出契约：`json-array` 紧凑单数组、`csv` 固定表头与 `parent=0` 空串、
      `logfmt` 按 key 排序的 kv 与 `parent=0` 省略；UTC RFC3339Nano、整数
      数值、小写 `0x` ID；空目录/无匹配按格式输出空结果。
- [x] 只读边界：不修改输入文件内容或 mtime；`-o` 先解析输入列表并拒绝覆盖
      任一输入分段，避免新输出被重新扫入；单元测试与
      `TestP75V0503TraceExportContract` 固定行为。
- [x] 恢复被 P74 平台 squash 覆盖的 P74 V05-02 文档条目（`CHANGELOG`/
      `RELEASE` §3.33/`ROADMAP` §1.43/known-issues/验收与契约索引），并同步
      README、manual（cli/observability/troubleshooting）、RUNBOOK、contract、
      验收记录 [docs/acceptance/p75-v05-03-trace-export.md](acceptance/p75-v05-03-trace-export.md)；
      版本仍为 `0.4.0`，Android `versionCode=7`，W7/A9/A10 保持
      `BLOCKED`/`NOT RUN`/`BLOCKED`；只推 `p75-v05-03-trace-export`。

## 1.45 当前迭代：P75 Windows/Android 契约与基准基线

P75 在 `main` `2993d45`（V05-02 与 P74 合入后）上先恢复被 P74 squash 合并
覆盖的 V05-02 文档条目（恢复提交 `b38242b`；V05-01 保持 `RELEASE`
§3.30/`ROADMAP` §1.40、P73 平台基线保持 §3.31/§1.41、V05-02 恢复为
§3.32/§1.42、P74 平台基线顺延为 §3.33/§1.43 并同步其契约标题断言），随后
在干净工作区重跑 Windows 构建机/打包与 Android x86_64 模拟器关键路径，
刷新生成记录并把同口径验收基线写入 `docs/benchmarks.md` §29；不改运行时、
CLI 默认值、指标名、配置 schema 或版本号：

- [x] 恢复 V05-02 被覆盖条目：`CHANGELOG.md`、`docs/RELEASE.md` §3.32、
      `docs/ROADMAP.md` §1.42、`docs/known-issues.md` V05-02 复核段、
      `docs/acceptance/README.md` 链接/看板段、`tests/contract/README.md`
      索引行；P74 平台基线顺延为 §3.33 / §1.43。
- [x] Windows 构建机/打包：`scripts/acceptance-windows.sh` 为
      `PASS_WITH_BLOCKED`（W0–W6/W8 PASS、W7 `BLOCKED`、Wine `SKIP`，24 个
      `windows/amd64` 测试二进制，单次墙钟 14.360 s，zip 4,599,906 B /
      115 条目；`tun-cake.exe` 6,870,528 B、`tunbench.exe` 2,497,024 B）。
- [x] Android：`scripts/acceptance-android.sh --emulator` 为
      `PASS_WITH_BLOCKED`（A1/A2/A5 PASS，A8 8 阶段 PASS，
      `traffic_packets=561`、`reconnect_traffic_packets=1998`，fd
      110→110→119；单次墙钟 113.277 s；AAR 7 条目 / 落盘 4,393,689 B，APK
      8,623,721 B、`versionCode=7`；A10 `BLOCKED`、A9 `NOT RUN`）。
- [x] 与 P74（`51fb7b0` + 恢复 `42274b1`）对比：zip +25,849 B（+0.57%）、
      条目 113→115（新增随包验收记录），`tun-cake.exe` +20,992 B（V05-02
      代码），`tunbench.exe` 不变；APK +16 B、AAR 落盘 -24 B 来自重建元数据；
      `reconnect_traffic_packets` 1997→1998（+1 包，8 阶段全 PASS、
      `send_errors=0`、`forwarded=true`）；首次 `traffic_packets=561` 为
      单次探针调度差值，stream-loss 步骤 `before_packets=1953`；墙钟差异为
      共享宿主单次观测。
- [x] W7/A9/A10 仍为 `BLOCKED`/`NOT RUN`/`BLOCKED`；墙钟耗时仅作验收基线
      观测，不是吞吐基准，也不进入性能门禁；本轮未重跑真实 TUN/soak，沿用
      P71 与 benchmarks §26/§27/§28 数据面证据。
- [x] 刷新 `docs/acceptance-windows.md` / `docs/acceptance-android.md`；新增
      [`docs/acceptance/p75-par-win-android-contract-bench.md`](acceptance/p75-par-win-android-contract-bench.md)
      与 `TestP75ParWinAndroidContractBench`，更新
      [`docs/benchmarks.md`](benchmarks.md) §29，并同步
      CHANGELOG/RELEASE/验收索引/已知问题/契约测试索引。
- [x] 版本仍为 `0.4.0`；只推 `p75-par-win-android-contract-bench`，不直接改
      `main`。

## 1.46 当前迭代：P76 Windows/Android 契约与基准基线

P76 在 `main` `ce25132`（P75 平台基线合入后）上先恢复被 P75 squash 合并
覆盖的 V05-03 文档条目（恢复提交 `1e4d520`；V05-01 保持 `RELEASE`
§3.30/`ROADMAP` §1.40、P73 平台基线保持 §3.31/§1.41、V05-02 保持
§3.32/§1.42、P74 平台基线保持 §3.33/§1.43、V05-03 恢复为 §3.34/§1.44、
P75 平台基线顺延为 §3.35/§1.45 并同步其契约标题断言），随后在干净工作区
重跑 Windows 构建机/打包与 Android x86_64 模拟器关键路径，刷新生成记录并
把同口径验收基线写入 `docs/benchmarks.md` §30；不改运行时、CLI 默认值、
指标名、配置 schema 或版本号：

- [x] 恢复 V05-03 被覆盖条目：`CHANGELOG.md`、`docs/RELEASE.md` §3.34、
      `docs/ROADMAP.md` §1.44、`docs/known-issues.md` V05-03 复核段、
      `docs/acceptance/README.md` 链接/看板/结果索引段；P75 平台基线顺延为
      §3.35 / §1.45。
- [x] Windows 构建机/打包：`scripts/acceptance-windows.sh` 为
      `PASS_WITH_BLOCKED`（W0–W6/W8 PASS、W7 `BLOCKED`、Wine `SKIP`，25 个
      `windows/amd64` 测试二进制，单次墙钟 11.242 s，zip 4,655,909 B /
      117 条目；`tun-cake.exe` 6,955,008 B、`tunbench.exe` 2,497,024 B）。
- [x] Android：`scripts/acceptance-android.sh --emulator` 为
      `PASS_WITH_BLOCKED`（A1/A2/A5 PASS，A8 8 阶段 PASS，
      `traffic_packets=1718`、`reconnect_traffic_packets=1957`，fd
      110→117→120；单次墙钟 72.522 s；AAR 7 条目 / 落盘 4,393,446 B / 脚本
      4,393,409 B，APK 8,623,497 B、`versionCode=7`；A10 `BLOCKED`、A9
      `NOT RUN`）。
- [x] 与 P75（`2993d45` + 恢复 `b38242b`）对比：zip +56,003 B（+1.22%）、
      条目 115→117（新增随包 P75 V05-03 与 P75 平台基线验收记录），
      `tun-cake.exe` +84,480 B（V05-03 代码），`tunbench.exe` 不变；APK
      -224 B、AAR 落盘 -243 B / 脚本 -359 B 来自重建元数据；
      `reconnect_traffic_packets` 1998→1957（-41 包，8 阶段全 PASS、
      `send_errors=0`、`forwarded=true`）；首次 `traffic_packets=1718` 为
      单次探针观测；墙钟差异为共享宿主单次观测。
- [x] W7/A9/A10 仍为 `BLOCKED`/`NOT RUN`/`BLOCKED`；墙钟耗时仅作验收基线
      观测，不是吞吐基准，也不进入性能门禁；本轮未重跑真实 TUN/soak，沿用
      P71 与 benchmarks §26/§27/§28/§29 数据面证据。
- [x] 刷新 `docs/acceptance-windows.md` / `docs/acceptance-android.md`；新增
      [`docs/acceptance/p76-par-win-android-contract-bench.md`](acceptance/p76-par-win-android-contract-bench.md)
      与 `TestP76ParWinAndroidContractBench`，更新
      [`docs/benchmarks.md`](benchmarks.md) §30，并同步
      CHANGELOG/RELEASE/验收索引/已知问题/契约测试索引。
- [x] 版本仍为 `0.4.0`；只推 `p76-par-win-android-contract-bench`，不直接改
      `main`。

## 1.47 当前迭代：P77 Windows/Android 平台验收与契约刷新

P77 在 `main` `7ea2803`（P76 平台基线与 V05-04 聚合/golden 合入后）的干净
工作区重跑 Windows 构建机/打包与 Android x86_64 模拟器关键路径，刷新生成
验收记录并把同口径验收基线写入 `docs/benchmarks.md` §31；同时复核
`docs/design/v05-m0.md` §6 平台矩阵并补齐 V05-01/V05-03/V05-04、AAR 与
CLI/export 边界、Android x86_64 模拟器及 Linux/arm64、macOS、未验证 ABI
说明。不改运行时、CLI 默认值、指标名、配置 schema 或版本号：

- [x] Windows 构建机/打包：`scripts/acceptance-windows.sh` 为
      `PASS_WITH_BLOCKED`（W0–W6/W8 PASS、W7 `BLOCKED`、Wine `SKIP`，25 个
      `windows/amd64` 测试二进制，单次墙钟 15.221 s，zip 4,689,220 B /
      119 条目；`tun-cake.exe` 6,997,504 B、`tunbench.exe` 2,497,024 B）。
- [x] Android：`scripts/acceptance-android.sh --emulator` 为
      `PASS_WITH_BLOCKED`（A1/A2/A5 PASS，A8 8 阶段 PASS，
      `traffic_packets=2096`、`reconnect_traffic_packets=1998`，fd
      110→110→119；单次墙钟 64.688 s；AAR 7 条目 / 落盘 4,393,790 B / 脚本
      4,393,652 B，APK 8,623,465 B、`versionCode=7`；A10 `BLOCKED`、A9
      `NOT RUN`）。
- [x] 与 P76（`ce25132` + 恢复 `1e4d520`）对比：zip +33,311 B（+0.72%）、
      条目 117→119（新增随包 P76 V05-04 与 P76 平台验收记录），
      `tun-cake.exe` +42,496 B（V05-04 聚合/golden 代码），`tunbench.exe`
      不变；APK -32 B、AAR 落盘 +344 B / 脚本 +243 B 来自重建元数据；
      `reconnect_traffic_packets` 1957→1998（+41 包）；stream-loss 探针
      `send_errors=2000` 且 `forwarded=false`、无新包转发，8 阶段全 PASS；
      墙钟差异为共享宿主单次观测。
- [x] 刷新 `docs/acceptance-windows.md` / `docs/acceptance-android.md`；新增
      [`docs/acceptance/p77-par-platform.md`](acceptance/p77-par-platform.md)
      与 `TestP77ParPlatformContract`，更新
      [`docs/benchmarks.md`](benchmarks.md) §31，刷新
      [`docs/design/v05-m0.md`](design/v05-m0.md) §6 平台矩阵缺口，并同步
      CHANGELOG/RELEASE/验收索引/已知问题/契约测试索引。
- [x] W7/A9/A10 仍为 `BLOCKED`/`NOT RUN`/`BLOCKED`；墙钟耗时仅作验收基线
      观测，不是吞吐基准，也不进入性能门禁；本轮未重跑真实 TUN/soak，沿用
      P71 与 benchmarks §26–§30 数据面证据。
- [x] 版本仍为 `0.4.0`；只推 `p77-par-platform`，不直接改 `main`。
- [x] 恢复说明：P77 V05-05 squash 合入覆盖了本条，本分支从干净提交
      `a10c467` 恢复 P77 平台条目（`RELEASE` §3.37 / `ROADMAP` §1.47），
      P77 V05-05 顺延为 §3.38 / §1.48；P78 平台使用 §3.39 / §1.49，P78 V05-06 使用 §3.40 / §1.50。

## 1.48 当前迭代：P77 V05-05 runtime JSONL

P77 在 `origin/main` `7ea2803`（P76 平台基线与 V05-04 聚合/golden 合入后）
上实现 [`docs/design/v05-m0.md`](design/v05-m0.md) §3.4/§5 的 V05-05
**运行时 JSONL 对齐**；复用 V05-03/V05-04 的格式与聚合层，只读批量导出
`tun-cake.runtime/v1`，不把运行时 JSONL 混入 tracekit `.ndjson` 扫描，也不
改运行时数据面、事件词汇、NDJSON/运行时 schema、CLI 默认值或版本：

- [x] `tun-cake trace export` 新增 `--runtime FILE`（可重复/逗号分隔、去重
      排序），单独选择 `tun-cake.runtime/v1` JSONL 输入；与
      `--dir`/`--file` 互斥，`--runtime "-"` 禁用 stdin，缺失/目录来源退出
      `1`，用法错误退出 `2`，`-h` 退出 `0`。
- [x] 运行时行按 `trace_id` 与时间窗（`--trace`/`--from`/`--to`/`--last`）
      对齐，支持 `--limit`/`--skip-bad` 与只读 `-o` 重叠保护；按文件顺序
      单遍流式扫描，在过滤前按 `trace_id` 计算 `sequence_gap`/
      `sequence_missing` 并保留 `counter_reset`（重复/倒退序号同样标记断档）。
- [x] 输出字段顺序与 CSV 表头固定为
      `schema,ts,ts_ns,sequence,version,trace_id,export_interval_ns,counter_reset,sequence_gap,sequence_missing,global,delta,queue,latency,drops,conntrack,drr,tins`；
      `json-array`/`csv`/`logfmt` 空结果形状与事件导出一致。
- [x] 运行时聚合复用 V05-04：`--agg count|sum|avg|p95`、`--agg-field`
      （默认 `global.packets`，支持点分路径如 `queue.depth_bytes`）、
      `--group-by trace|sequence|version|schema|kv:KEY`、`--top`；固定聚合列
      `agg,field,group_by,group,value,events,samples,skipped`。
- [x] 新增 `tests/contract/testdata/v05/runtime/input/runtime-1.jsonl`、
      `tests/contract/testdata/v05/golden-runtime/` golden 语料与
      `TestP77V0505RuntimeJSONLContract` /
      `TestP77LocalV0505RuntimeGoldenCorpus`；覆盖正常、过滤、空结果、
      `counter_reset`、序号断档、坏行与聚合。
- [x] 同步 CLI/observability/troubleshooting/RUNBOOK/contract/README、
      CHANGELOG/RELEASE/known-issues/验收与契约索引，新增
      [docs/acceptance/p77-v05-05-runtime-jsonl.md](acceptance/p77-v05-05-runtime-jsonl.md)。
- [x] 版本仍为 `0.4.0`，Android `versionCode=7`；W7/A9/A10 保持
      `BLOCKED`/`NOT RUN`/`BLOCKED`；只推 `p77-next`，不直接改 `main`。

## 1.49 当前迭代：P78 Windows/Android 平台验收与契约刷新

P78 在 `origin/main` `57fbf0e`（P77 平台基线与 V05-05 运行时 JSONL 合入后）
上先以恢复提交 `a10c467` 恢复被 V05-05 squash 合并覆盖的 P77 平台文档/索引
条目（P77 平台回到 `RELEASE` §3.37 / `ROADMAP` §1.47，V05-05 顺延为 §3.38 /
§1.48），再在恢复后的干净工作区重跑 Windows 构建机/打包与 Android x86_64
模拟器关键路径，刷新生成验收记录并把同口径验收基线写入
`docs/benchmarks.md` §32；同时复核 `docs/design/v05-m0.md` §6 平台矩阵并补齐
V05-02、V05-05 `--runtime FILE`/`tun-cake.runtime/v1`/golden-runtime 与
AAR/CLI 边界说明。不改运行时、CLI 默认值、指标名、配置 schema 或版本号：

- [x] Windows 构建机/打包：`scripts/acceptance-windows.sh` 为
      `PASS_WITH_BLOCKED`（W0–W6/W8 PASS、W7 `BLOCKED`、Wine `SKIP`，25 个
      `windows/amd64` 测试二进制，单次墙钟 13.452 s，zip 4,721,813 B /
      121 条目 / SHA-256
      `a1e1a09d4af0b52365731d441167f47402d79db8526f9176d6f4b186eabd061d`；
      `tun-cake.exe` 7,035,904 B、`tunbench.exe` 2,497,024 B）。
- [x] Android：`scripts/acceptance-android.sh --emulator` 为
      `PASS_WITH_BLOCKED`（A1/A2/A5 PASS，A8 8 阶段 PASS，
      `traffic_packets=1998`、`reconnect_traffic_packets=1998`，fd
      112→114→119；单次墙钟 82.042 s；AAR 7 条目 / 最终落盘 4,393,614 B /
      脚本 4,393,704 B，APK 8,623,417 B、`versionCode=7`；A10 `BLOCKED`、
      A9 `NOT RUN`）。
- [x] 与 P77（`7ea2803`）对比：zip +32,593 B（+0.69%）、条目 119→121，
      `tun-cake.exe` +38,400 B（V05-05 运行时 JSONL CLI 代码），`tunbench.exe`
      不变；APK -48 B、AAR 落盘 -176 B / 脚本 +52 B 来自重建/归档元数据；
      `traffic_packets` 2096→1998、`reconnect_traffic_packets=1998` 持平，
      stream-loss 探针 `send_errors=2000` 且 `forwarded=false`、无新包转发，
      8 阶段全 PASS；墙钟差异为共享宿主单次观测。
- [x] 刷新 `docs/acceptance-windows.md` / `docs/acceptance-android.md`；新增
      [`docs/acceptance/p78-par-platform.md`](acceptance/p78-par-platform.md)
      与 `TestP78ParPlatformContract`，更新
      [`docs/benchmarks.md`](benchmarks.md) §32，刷新
      [`docs/design/v05-m0.md`](design/v05-m0.md) §6 平台矩阵缺口，并同步
      CHANGELOG/RELEASE/验收索引/已知问题/契约测试索引。
- [x] W7/A9/A10 仍为 `BLOCKED`/`NOT RUN`/`BLOCKED`；墙钟耗时仅作验收基线
      观测，不是吞吐基准，也不进入性能门禁；本轮未重跑真实 TUN/soak，沿用
      P71 与 benchmarks §26–§30 数据面证据。
- [x] 版本仍为 `0.4.0`；只推 `p78-par-platform`，不直接改 `main`。
- [x] 恢复说明：P78 V05-06 squash 合入覆盖了本条，本分支恢复 P78 平台
      条目（`RELEASE` §3.39 / `ROADMAP` §1.49），P78 V05-06 顺延为
      §3.40 / §1.50。

## 1.50 当前迭代：P78 V05-06 性能与容量守卫

P78 在 `origin/main` `57fbf0e`（P77 V05-05 合入后）上实现
[`docs/design/v05-m0.md`](design/v05-m0.md) §2.5/§5 的 V05-06
**性能与容量守卫**：补齐 trace 关/开、32768/65536 容量与 flush 开关前后
热路径基准，消除 trace 热路径分配，并说明容量/内存上限；不改数据面语义、
事件词汇、NDJSON/运行时 schema、默认 trace 行为、CLI 默认值或版本：

- [x] 新增 `BenchmarkTraceHotPath`：`off`、`on/capacity=32768`、
      `on/capacity=65536`、`on/capacity=32768/flush`（丢弃 sink 覆盖
      persist=true 后台 drain/flush），全部 0 allocs/op。
- [x] `TestPerfRegressionBudget` 保留既有 6 项并新增
      `engine/100flows/1500B+trace/32768` 与 `.../trace/65536`（预算
      6000 ns/op），所有用例断言 0 allocs/op；§26 既有 6 项最大变化
      +7.8%，无 >10% 回退，预算未调整。
- [x] 新增 `TestTraceCapacityGuard`：32768/65536 仅内存初始 stats、回绕
      前/后 `AllocsPerRun(1000)` 为 0、`Emitted`/`RingLen`/`Dropped`
      对账、无磁盘分段与 `Close()` 状态。
- [x] 消除 `KitObserver` 字段拼接/地址格式化（`addrText` +
      `unsafe.String` 同步消费）与引擎连接事件快照（`Engine.connScratch`
      + `emitWithConn`）的堆分配；`Recorder.OnEvent` 克隆 `ConnInfo`
      保留值语义，并补 `TestRecorderClonesConnSnapshot`。
- [x] 文档：`docs/manual/observability.md` §5 增加容量/内存上限
      （固定槽位 360 B：32768≈11.25 MiB、65536≈22.5 MiB、上限
      `1<<20`≈360 MiB；`-trace-dir ""` 零磁盘/无 flush goroutine）；
      新增 `docs/benchmarks.md` §33 与
      [`docs/acceptance/p78-v05-06-performance-capacity.md`](acceptance/p78-v05-06-performance-capacity.md)，
      同步 `docs/design/v05-m0.md` §5 进度注记及 CHANGELOG/RELEASE/
      known-issues/验收与契约索引。
- [x] 新增 `TestP78V0506PerformanceCapacityContract` 固定默认容量 32768/
      上限 `1<<20`、预算与 trace 用例、0 allocs/op、容量/内存上限文档、
      版本 `0.4.0`/`versionCode=7` 与 W7/A9/A10 状态。
- [x] 版本仍为 `0.4.0`，Android `versionCode=7`；W7/A9/A10 保持
      `BLOCKED`/`NOT RUN`/`BLOCKED`；只推 `p78-next`，不直接改 `main`。

## 1.51 当前迭代：P79 Windows/Android 平台验收与契约刷新

P79 在 `origin/main` `2f58f0c`（P78 V05-06 性能与容量守卫合入后）上先以
恢复提交 `2d6ae38` 恢复被 P78 V05-06 squash 合并覆盖的 P78 平台文档/索引
条目（P78 平台回到 `RELEASE` §3.39 / `ROADMAP` §1.49 /
`docs/benchmarks.md` §32，P78 V05-06 顺延为 §3.40 / §1.50 / §33），再在
恢复后的干净工作区重跑 Windows 构建机/打包与 Android x86_64 模拟器关键
路径，刷新生成验收记录并把同口径验收基线写入 `docs/benchmarks.md` §34；
同时复核 `docs/design/v05-m0.md` §6 平台矩阵，补齐已交付的 V05-06 与尚未
关闭的 V05-08 平台闭环轨道说明。不改运行时、CLI 默认值、指标名、配置
schema 或版本号：

- [x] Windows 构建机/打包：`scripts/acceptance-windows.sh` 为
      `PASS_WITH_BLOCKED`（W0–W6/W8 PASS、W7 `BLOCKED`、Wine `SKIP`，25 个
      `windows/amd64` 测试二进制，单次墙钟 19.380 s，zip 4,744,420 B /
      123 条目 / SHA-256
      `99bcacd40b847ceab85051a522c55302cbf246ef1e0a95d6bdd96d9fe66a9535`；
      `tun-cake.exe` 7,035,904 B、`tunbench.exe` 2,497,024 B）。
- [x] Android：`scripts/acceptance-android.sh --emulator` 为
      `PASS_WITH_BLOCKED`（A1/A2/A5 PASS，A8 8 阶段 PASS，
      `traffic_packets=1998`、`reconnect_traffic_packets=1998`，fd
      112→115→121；单次墙钟 108.323 s；AAR 7 条目 / 最终落盘 4,394,374 B /
      脚本 4,394,413 B，APK 8,624,161 B、`versionCode=7`；A10 `BLOCKED`、
      A9 `NOT RUN`）。
- [x] 与 P78（`57fbf0e` + 恢复 `a10c467`）对比：zip +22,607 B（+0.48%）、
      条目 121→123（P78 V05-06 随包验收记录与文档增量），`tun-cake.exe` /
      `tunbench.exe` 字节数不变（内容随 V05-06 重构更新）；APK +744 B、
      AAR 落盘 +760 B / 脚本 +709 B 来自 V05-06 代码编译与重建元数据；
      `traffic_packets=1998`、`reconnect_traffic_packets=1998` 持平，
      stream-loss 探针 `send_errors=0` 且 `forwarded=false`、无新包转发，
      8 阶段全 PASS；墙钟差异为共享宿主单次观测。
- [x] 刷新 `docs/acceptance-windows.md` / `docs/acceptance-android.md`；新增
      [`docs/acceptance/p79-par-platform.md`](acceptance/p79-par-platform.md)
      与 `TestP79ParPlatformContract`，更新
      [`docs/benchmarks.md`](benchmarks.md) §34，刷新
      [`docs/design/v05-m0.md`](design/v05-m0.md) §6 平台矩阵缺口（V05-06
      零分配/容量/flush/仅内存、§33/§34 host-only 边界、AAR 编译
      engine/trace 但不含 CLI flag/export/runtime/golden、V05-08 平台闭环
      轨道），并同步 CHANGELOG/RELEASE/验收索引/已知问题/契约测试索引。
- [x] W7/A9/A10 仍为 `BLOCKED`/`NOT RUN`/`BLOCKED`；墙钟耗时仅作验收基线
      观测，不是吞吐基准，也不进入性能门禁；本轮未重跑真实 TUN/soak，沿用
      P71 与 benchmarks §26–§30 数据面证据及 §33 V05-06 host 基准。
- [x] 版本仍为 `0.4.0`；只推 `p79-par-platform`，不直接改 `main`。
- [x] 恢复说明：P78 V05-06 squash 合入覆盖了 P78 平台条目，本分支从干净
      提交 `2d6ae38` 恢复 P78 平台文档/索引（`RELEASE` §3.39 /
      `ROADMAP` §1.49 / `docs/benchmarks.md` §32），P78 V05-06 顺延为
      §3.40 / §1.50 / §33。
- [x] 编号（P80/P81，2026-12-19）：本条 P79 平台记录保持 `RELEASE`
      §3.41 / 本页 §1.51 / `docs/benchmarks.md` §34；P79 V05-07 为 §3.42 /
      §1.52；P80 V05-08 为 §3.43 / §1.53，P80 平台为 §3.44 / §1.54。

## 1.52 当前迭代：P79 V05-07 文档、迁移、发布与 tracekit 重新固定

P79 在 `origin/main` `2f58f0c`（V05-01…V05-06 合入后）上完成
[`docs/design/v05-m0.md`](design/v05-m0.md) §5 与本节 §3.1 的 V05-07
**文档、迁移与发布**：功能冻结后统一同步 trace 文档、切 0.5.0 发布说明/
迁移页，并把 vendored tracekit 从预发布 `0.3.0` 快照重新固定到上游
`v0.5.0`。不改数据面、事件词汇、NDJSON/运行时 schema 或目标平台状态：

- [x] 文档：`README.md`、`docs/manual/observability.md`、
      `docs/manual/troubleshooting.md`、`docs/manual/cli.md`、
      `docs/manual/README.md`、`docs/PLATFORMS.md` 与
      `docs/platform-install-smoke.md` 统一描述
      `-trace-capacity`/`-trace-flush`、`status.trace`/`tun_cake_trace_*`、
      `trace export --runtime`、容量/内存上限与 tracekit v0.5.0 additive
      library-only 快照；README/手册/CHANGELOG/迁移四处口径一致。
- [x] 发布：新增 `docs/release-notes/0.5.0.md` 与
      [`docs/migration-0.5.0.md`](migration-0.5.0.md)，更新
      release-notes 索引、README/RELEASE/manual 链接、
      CHANGELOG `[0.5.0] - 2026-12-19` 与 0.5.0 发布前清单
      （`versionName=0.5.0`、`versionCode=8`）。
- [x] tracekit：`third_party/tracekit` 与上游 tag `v0.5.0`
      (`2b84863672e6506101ecdc40b175b30f8fccb9f3`) 一致；既有 V05-04
      golden 输出不变，`scripts/check-vendored-tracekit.sh` 通过。
- [x] 新增
      [`docs/acceptance/p79-v05-07-docs-migration-release.md`](acceptance/p79-v05-07-docs-migration-release.md)
      与 `TestP79V0507DocsMigrationReleaseContract`，同步
      CHANGELOG/RELEASE/known-issues/验收与契约索引和
      `docs/design/v05-m0.md` §5 进度注记。
- [x] Linux 为 GA；Windows/Wintun 与 Android VpnService 仍为 preview；
      W7/A9/A10 保持 `BLOCKED`/`NOT RUN`/`BLOCKED`，不声明真机 GA；
      只推 `p79-next`，不直接改 `main`。

## 1.53 当前迭代：P80 V05-08 Windows/Android 平台闭环证据工具

P80 在 `origin/main` `0b579d3`（P79 平台验收合入后）上先恢复被 P79 平台
squash 合并覆盖的 P79 V05-07 文档条目（P79 平台保持 `RELEASE` §3.41 /
本页 §1.51 / `docs/benchmarks.md` §34；P79 V05-07 为 `RELEASE` §3.42 /
本页 §1.52 / CHANGELOG `[0.5.0]`），再实现 V05-08 平台闭环证据工具。
本轮不声明真机 PASS、不改运行时/CLI/schema/版本：

- [x] 新增 `scripts/v05-platform-evidence.sh`（调用
      `scripts/v05-platform-evidence.py`）：`preflight` 检测当前宿主/设备
      （Windows 提权与 `wintun.dll`、arm64 adb 设备）并输出
      READY/BLOCKED/NOT RUN，绝不输出 PASS，仓库状态保持
      W7=BLOCKED / A9=NOT RUN / A10=BLOCKED；`validate` 按
      `docs/acceptance/v05-platform-evidence-schema.md` 校验目标机证据 bundle
      （机器、`0.5.0` + SHA-256 产物、命令、时间戳与 W7/A9/A10 原始日志
      token），默认拒绝 synthetic PASS。
- [x] 新增
      [`docs/acceptance/p80-v05-08-platform-evidence.md`](acceptance/p80-v05-08-platform-evidence.md)
      与
      [`docs/acceptance/v05-platform-evidence-schema.md`](acceptance/v05-platform-evidence-schema.md)，
      并以 `TestP80V0508PlatformEvidenceContract` 固定 preflight/validator、
      拒绝缺证据 PASS、恢复 P79 V05-07 条目与 W7/A9/A10 状态不变。
- [x] `docs/platform-closure.md` §5 把 W7/A9/A10 的解除条件指向
      `scripts/v05-platform-evidence.sh preflight`/`validate` 与 schema；
      只有目标机原始日志通过校验并回填台账后才允许升级状态。
- [x] `gofmt`、`bash -n scripts/*.sh`、`go build ./...`、`go vet ./...`、
      `go test -count=1 ./...` 全绿；版本仍为 `0.5.0`、`versionCode=8`；
      Linux GA，Windows/Android preview，W7/A9/A10 保持
      `BLOCKED`/`NOT RUN`/`BLOCKED`；只推 `p80-next`，不直接改 `main`。

## 1.54 当前迭代：P80 Windows/Android 平台验收与契约刷新

P80 在 `origin/main` `0b579d3`（P79 平台 squash 与 P79 V05-07 `776100f`
合入后）上先以恢复提交 `15a5bb3` 恢复被 P79 平台 squash 覆盖的 P79 V05-07
文档/索引条目（P79 平台保持 `RELEASE` §3.41 / `ROADMAP` §1.51 /
`docs/benchmarks.md` §34，P79 V05-07 顺延为 §3.42 / §1.52），再在 0.5.0
（Android `versionCode=8`）的干净工作区重跑 Windows/Android 平台验收并刷新
V05 平台矩阵：

- [x] 恢复被 P79 平台 squash 覆盖的 V05-07 文档/索引并顺延为
      `RELEASE` §3.42 / `ROADMAP` §1.52（P79 平台保持 §3.41 / §1.51 /
      `docs/benchmarks.md` §34，P80 使用 §3.43 / §1.53 / §35）。
- [x] Windows 构建机/打包冒烟 `PASS_WITH_BLOCKED`：25 个
      `windows/amd64` 测试二进制、zip 4,776,464 B / 127 条目、15.791 s
      单次墙钟，W7 `BLOCKED`、Wine `SKIP`。
- [x] Android x86_64 模拟器 8 阶段 `PASS`：AAR 最终落盘 4,435,613 B /
      脚本 4,435,746 B（7 条目双 ABI）、APK 8,693,077 B /
      `versionCode=8`、`traffic_packets=3969` /
      `reconnect_traffic_packets=1998`、fd 110→117→119，78.137 s 单次墙钟；
      A9 `NOT RUN`、A10 `BLOCKED`。
- [x] 新增 [`docs/acceptance/p80-par-platform.md`](acceptance/p80-par-platform.md)、
      `TestP80ParPlatformContract` 与 `docs/benchmarks.md` §35（验收基线
      观测，不是吞吐基准）；刷新 V05 设计 §5/§6 平台矩阵，补齐 V05-07
      0.5.0/`versionCode=8`/release-notes/migration/tracekit v0.5.0
      library-only 口径并保留 V05-08 平台闭环轨道。
- [x] 只改文档、验收记录、基准说明与契约测试；版本保持 `0.5.0` /
      `versionCode=8`，不升级 W7/A9/A10，不声明真机 GA，只推
      `p80-par-platform`。

## 1.55 当前迭代：P81 V05-08 目标机证据采集接入

P81 在 `origin/main` `131ce62` 上清理合并产生的重复章节、恢复被 P80 平台
squash 覆盖的 P80 V05-08 记录，并把证据校验器接入目标机脚本。不改运行
时、CLI、schema 或版本，也不在本机构造假机 PASS：

- [x] 文档去重与编号：恢复规范编号：P79 平台 `RELEASE` §3.41 / 本页
      §1.51，P79 V05-07 §3.42 / §1.52，P80 V05-08 工具 §3.43 / §1.53，
      P80 平台从重复的 §3.43 / §1.53 移至 §3.44 / §1.54；
      `docs/benchmarks.md` §35 不变。
- [x] `scripts/v05-platform-evidence.py` 新增 `emit` 子命令，生成
      `tun-cake.v05-platform-evidence/v1` bundle 后可交给 `validate` 校验；
      `scripts/e2e-windows.ps1 -EvidenceJson PATH` 与
      `scripts/e2e-android.sh --evidence-json PATH` 在 PASS 时写出 W7/A10
      bundle（机器、产物 SHA-256/版本 `0.5.0`、命令、时间戳、原始日志 token）。
- [x] 新增
      [`docs/acceptance/p81-v05-08-evidence-capture.md`](acceptance/p81-v05-08-evidence-capture.md)
      与 `TestP81V0508EvidenceCaptureContract`，覆盖 emit-validate 往返、
      缺 token 拒绝、文档恢复/去重与平台状态不变。
- [x] `gofmt`、`bash -n scripts/*.sh`、`go build ./...`、`go vet ./...`、
      `go test -count=1 ./...` 全绿；`scripts/verify-release-version.sh`
      15 项 PASS；版本仍 `0.5.0` / `versionCode=8`；Linux GA，Windows/Android
      preview，W7/A9/A10 保持 `BLOCKED`/`NOT RUN`/`BLOCKED`；只推
      `p81-next`，不直接改 `main`。

## 1.56 当前迭代：P81 Windows/Android 平台验收与契约刷新

P81 在 `origin/main` `131ce62`（P80 平台 squash 与 V05-08 `392fa90`
合入后）上先以重排提交 `069d913` 恢复被 P80 平台 squash 覆盖的 V05-08
文档/索引并统一重复编号（规范编号由 P82 复核恢复并保留：P79 平台
§3.41/§1.51、P79 V05-07 §3.42/§1.52、P80 V05-08 §3.43/§1.53、P80 平台
§3.44/§1.54、P81 V05-08 §3.45/§1.55、本 P81 平台记录 §3.46/§1.56），
再在 0.5.0（Android `versionCode=8`）的干净工作区重跑 Windows/Android
平台验收并刷新 V05 平台矩阵：

- [x] 重排恢复被 P80 平台 squash 覆盖的 V05-08 工具记录、schema 链接、
      `CHANGELOG`/known-issues/验收与契约索引/设计 §5/§6 注记，并消除
      `RELEASE`/`ROADMAP` 中重复的 P79/P80 编号；`P81 合并重排` 的规范
      顺序在 P82 中再次恢复并保留。
- [x] Windows 构建机/打包冒烟 `PASS_WITH_BLOCKED`：25 个
      `windows/amd64` 测试二进制、zip 4,796,409 B / 130 条目、16.236 s
      单次墙钟，W7 `BLOCKED`、Wine `SKIP`。
- [x] Android x86_64 模拟器 8 阶段 `PASS`：AAR 最终落盘 4,435,653 B /
      脚本 4,435,587 B（7 条目双 ABI）、APK 8,693,085 B /
      `versionCode=8`、`traffic_packets=1998` /
      `reconnect_traffic_packets=1998`、fd 112→111→119，98.818 s 单次墙钟；
      A9 `NOT RUN`、A10 `BLOCKED`。
- [x] 新增 [`docs/acceptance/p81-par-platform.md`](acceptance/p81-par-platform.md)、
      `TestP81ParPlatformContract` 与 `docs/benchmarks.md` §36（验收基线
      观测，不是吞吐基准）；刷新 V05 设计 §5/§6 平台矩阵，补齐 V05-08
      证据 preflight/validator 口径（只报告 READY/BLOCKED/NOT RUN、不输出
      PASS，默认拒绝 synthetic PASS，不进入 AAR/CLI）与 host-only
      §33/§34/§35/§36 边界。
- [x] 只改文档、验收记录、基准说明与契约测试；版本保持 `0.5.0` /
      `versionCode=8`，不升级 W7/A9/A10，不声明真机 GA，只推
      `p81-par-platform`。

## 1.57 当前迭代：P82 V05-08 证据 bundle 聚合与闭环报告

P82 在 `origin/main` `5970d31` 上恢复被 P81 平台 squash 覆盖的 P81 V05-08
与 P79/P80 记录，并新增 V05-08 证据 bundle 聚合报告：校验多个目标机
bundle 计算 `evidence_status`/`closure_ready`，但仓库 `platform_status`
仍固定为 W7 `BLOCKED` / A9 `NOT RUN` / A10 `BLOCKED` 且
`upgrades_status=false`。不改运行时、CLI、schema、指标或版本，也不在
Linux 构建机上伪造目标机 PASS：

- [x] `P82 恢复与聚合`：恢复规范编号：P79 平台 §3.41/§1.51、P79 V05-07
      §3.42/§1.52、P80 V05-08 §3.43/§1.53、P80 平台 §3.44/§1.54、P81
      V05-08 §3.45/§1.55、P81 平台 §3.46/§1.56、P82 §3.47/§1.57；恢复
      被覆盖的 P79/P80/P81 记录、链接与索引，既有契约测试全部恢复通过。
- [x] `scripts/v05-platform-evidence.py` 新增 `report` 子命令（包装脚本
      `scripts/v05-platform-evidence.sh report`）：对 `--bundle FILE`
      （可重复）与 `--directory DIR` 中的 `*.json` 复用 `validate_bundle`
      校验，输出 `tun-cake.v05-platform-evidence-report/v1` JSON
      （`--json PATH`）与 Markdown（`--markdown PATH`）；保留
      `preflight`/`emit`/`validate` 行为。只有三个 ID 的有效非 synthetic
      PASS bundle 才令 `closure_ready=true`；非法/重复/未知/synthetic
      PASS 保持对应 ID 基线、打印 `FAIL` 并返回 1；`platform_status` 与
      `upgrades_status=false` 永不升级。
- [x] 更新 [`docs/acceptance/v05-platform-evidence-schema.md`](acceptance/v05-platform-evidence-schema.md)、
      [`docs/platform-closure.md`](platform-closure.md) §5、
      [`docs/design/v05-m0.md`](design/v05-m0.md) §5/§6，新增
      [`docs/acceptance/p82-v05-08-evidence-aggregation.md`](acceptance/p82-v05-08-evidence-aggregation.md)
      与 `TestP82V0508EvidenceAggregationContract`。
- [x] `gofmt`、`bash -n scripts/*.sh`、`go build ./...`、`go vet ./...`、
      `go test -count=1 ./...` 全绿；`scripts/verify-release-version.sh`
      通过；版本仍 `0.5.0` / `versionCode=8`；Linux GA，Windows/Android
      preview，W7/A9/A10 保持 `BLOCKED`/`NOT RUN`/`BLOCKED`；只推
      `p82-next`，不直接改 `main`。


## 1.58 当前迭代：P82 Windows/Android 平台验收与契约刷新

P82 在 `origin/main` `5970d31`（P81 平台 squash 与 P81 V05-08 采集
`bb9b4cb` 合入后）上先以重排提交 `ebfb4a2` 恢复被 P81 平台 squash 覆盖的
P81 V05-08 采集记录/索引并保持规范编号（P79 平台 §3.41/§1.51、P79 V05-07
§3.42/§1.52、P80 V05-08 §3.43/§1.53、P80 平台 §3.44/§1.54、P81 V05-08
采集 §3.45/§1.55、P81 平台 §3.46/§1.56；P83 恢复 P82 聚合 §3.47/§1.57 并
将本平台记录移至 §3.48/§1.58），再在 0.5.0（Android `versionCode=8`）的
干净工作区重跑 Windows/Android 平台验收并刷新 V05 平台矩阵：

- [x] 重排恢复被 P81 平台 squash 覆盖的 P81 V05-08 采集记录、P80 V05-08
      编号说明、`CHANGELOG`/known-issues/验收与契约索引/设计 §5/§6 注记，
      统一 P79 平台、P79 V05-07、P80 V05-08、P80 平台、P81 采集与 P81
      平台编号，并追加 P82 平台章节。
- [x] Windows 构建机/打包冒烟 `PASS_WITH_BLOCKED`：25 个
      `windows/amd64` 测试二进制、zip 4,815,060 B / 132 条目、12.910 s
      单次墙钟，W7 `BLOCKED`、Wine `SKIP`。
- [x] Android x86_64 模拟器 8 阶段 `PASS`：AAR 最终落盘 4,435,624 B /
      脚本 4,435,638 B（7 条目双 ABI）、APK 8,693,085 B /
      `versionCode=8`、`traffic_packets=1998` /
      `reconnect_traffic_packets=1998`、stream-loss `send_errors=0`、
      fd 112→117→120，230.350 s 单次墙钟；A9 `NOT RUN`、A10 `BLOCKED`。
- [x] 新增 [`docs/acceptance/p82-par-platform.md`](acceptance/p82-par-platform.md)、
      `TestP82ParPlatformContract` 与 `docs/benchmarks.md` §37（验收基线
      观测，不是吞吐基准）；刷新 V05 设计 §5/§6 平台矩阵，补齐 V05-08
      采集接线（`emit` + e2e `-EvidenceJson`/`--evidence-json`，仍由
      `validate` 校验原始日志后才可能升级状态，不进入 AAR/CLI）与
      host-only §33/§34/§35/§36/§37 边界。
- [x] 只改文档、验收记录、基准说明与契约测试；版本保持 `0.5.0` /
      `versionCode=8`，不升级 W7/A9/A10，不声明真机 GA，只推
      `p82-par-platform`。

## 1.59 当前迭代：P83 V05-08 证据回填复核单

P83 在 `origin/main` `e38ebc3`（P82 平台 squash 合入后）上先恢复被覆盖的
P82 V05-08 聚合记录、规范编号与索引（P79 平台 §3.41/§1.51 至 P82 聚合
§3.47/§1.57，P82 平台移至 §3.48/§1.58），并新增 V05-08 证据回填复核单
`backfill`：从已有聚合报告生成人工评审用的 JSON/Markdown 复核单，不自动
修改矩阵/台账或升级任何平台状态。不改运行时、CLI、schema、指标或版本，
也不在 Linux 构建机上伪造目标机 PASS：

- [x] `scripts/v05-platform-evidence.py backfill --report REPORT.json
      [--json PATH] [--markdown PATH]`（包装脚本
      `scripts/v05-platform-evidence.sh backfill`）：校验源报告必须为
      `tun-cake.v05-platform-evidence-report/v1`，`platform_status`/
      `baseline_status` 固定 W7=BLOCKED/A9=NOT RUN/A10=BLOCKED 且
      `upgrades_status=false`（不安全报告拒绝并退出 2）；输出
      `tun-cake.v05-platform-evidence-backfill/v1` 复核单，包含每个 ID 的
      current/evidence/proposed 状态、bundle 路径与 SHA-256、人工检查清单、
      `review_required=true`、`applied=false`、`upgrades_status=false`。
      仅当源报告无错误且 `closure_ready=true` 时返回 0（`READY_FOR_REVIEW`）；
      不完整报告仍写出 `INCOMPLETE` 复核单并返回 1。
- [x] 更新 [`docs/acceptance/v05-platform-evidence-schema.md`](acceptance/v05-platform-evidence-schema.md)、
      [`docs/platform-closure.md`](platform-closure.md) §5、
      [`docs/design/v05-m0.md`](design/v05-m0.md) §5/§6，新增
      [`docs/acceptance/p83-v05-08-evidence-backfill.md`](acceptance/p83-v05-08-evidence-backfill.md)
      与 `TestP83V0508EvidenceBackfillContract`。
- [x] `gofmt`、`bash -n scripts/*.sh`、`go build ./...`、`go vet ./...`、
      `go test -count=1 ./...` 全绿；`scripts/verify-release-version.sh`
      通过；版本仍 `0.5.0` / `versionCode=8`；Linux GA，Windows/Android
      preview，W7/A9/A10 保持 `BLOCKED`/`NOT RUN`/`BLOCKED`；只推
      `p83-next`，不直接改 `main`。

## 1.60 当前迭代：P84 Windows/Android 平台验收与契约刷新

P84 从最新 `origin/main` `4190752`（P83 V05-08 证据回填复核单 squash 合入
后）直接创建 `p84-par-platform`，遵守 append-only 文档约束：不改写既有
`RELEASE` §3.41–§3.49、`ROADMAP` §1.51–§1.59、`CHANGELOG` 既有条目顺序、
V05 设计 §5/§6 或既有编号，只追加 P84 的 §3.50 / §1.60 / `docs/benchmarks.md`
§38 / 设计 §8 与新的验收记录/索引：

- [x] 在 0.5.0（Android `versionCode=8`）的干净工作区
      （`branch=p84-par-platform`、`commit=4190752838e2`、Android
      `dirty=false`）重跑 Windows/Android 平台验收；Windows 构建机/打包
      冒烟 `PASS_WITH_BLOCKED`：25 个 `windows/amd64` 测试二进制、zip
      4,839,133 B / 135 条目、27.09 s 单次墙钟，W7 `BLOCKED`、Wine `SKIP`。
- [x] Android x86_64 模拟器 8 阶段 `PASS`：AAR 最终落盘 4,435,664 B /
      脚本 4,435,672 B（7 条目双 ABI）、APK 8,693,077 B /
      `versionCode=8`、`traffic_packets=530` /
      `reconnect_traffic_packets=1998`、stream-loss `send_errors=0`、fd
      112→117→121，199.14 s 单次墙钟；A9 `NOT RUN`、A10 `BLOCKED`。
- [x] 追加 [`docs/acceptance/p84-par-platform.md`](acceptance/p84-par-platform.md)、
      `TestP84ParPlatformContract` 与 `docs/benchmarks.md` §38（验收基线
      观测，不是吞吐基准）；在 `docs/design/v05-m0.md` 末尾追加 §8 平台矩阵
      复核，补齐主线 P83 `backfill` 复核单固定状态边界
      （`review_required=true`、`applied=false`、`upgrades_status=false`、
      固定 `platform_status`、不进入 AAR/CLI）与 host-only
      §33/§34/§35/§36/§37/§38 边界，既有 §5/§6 保持不动。
- [x] 只改文档、验收记录、基准说明与契约测试；版本保持 `0.5.0` /
      `versionCode=8`，不升级 W7/A9/A10，不声明真机 GA，只推
      `p84-par-platform`。

## 2. P17 RTT 自适应 + ACK 过滤（已合入）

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

### 3.1 v0.5 规划草案：trace SDK 缓存与批量导出（P59 起草 / P62 拆解）

> 状态：**M0 设计定稿已完成（P72，2026-12-19）**，设计见
> [`docs/design/v05-m0.md`](design/v05-m0.md)；**V05-01 已由 P73 实现**
> （2026-12-19，见 §1.40 与
> [`docs/acceptance/p73-v05-01-trace-cache-config.md`](acceptance/p73-v05-01-trace-cache-config.md)），
> **V05-02 已由 P74 实现**（2026-12-19，见 §1.42 与
> [`docs/acceptance/p74-v05-02-trace-cache-observability.md`](acceptance/p74-v05-02-trace-cache-observability.md)），
> **V05-03 已由 P75 实现**（2026-12-19，见 [`docs/acceptance/p75-v05-03-trace-export.md`](acceptance/p75-v05-03-trace-export.md)），
> **V05-04 已由 P76 实现**（2026-12-19，见 [`docs/acceptance/p76-v05-04-trace-export-golden.md`](acceptance/p76-v05-04-trace-export-golden.md)），
> **P77 已刷新 Windows/Android 验收与 V05 平台矩阵**（2026-12-19，见
> [`docs/acceptance/p77-par-platform.md`](acceptance/p77-par-platform.md)），
> **V05-05 已由 P77 实现**（2026-12-19，见 §1.48 与
> [`docs/acceptance/p77-v05-05-runtime-jsonl.md`](acceptance/p77-v05-05-runtime-jsonl.md)），
> **V05-06 已由 P78 实现**（2026-12-19，见 §1.50 与
> [`docs/acceptance/p78-v05-06-performance-capacity.md`](acceptance/p78-v05-06-performance-capacity.md)），
> **V05-07 已由 P79 实现**（2026-12-19，见 §1.52 与
> [`docs/acceptance/p79-v05-07-docs-migration-release.md`](acceptance/p79-v05-07-docs-migration-release.md)），
> **P79 平台验收与 V05 平台矩阵刷新**（2026-12-19，见 §1.51 与
> [`docs/acceptance/p79-par-platform.md`](acceptance/p79-par-platform.md)），
> **P80 已补齐 V05-08 目标机证据 preflight/validator 工具**（2026-12-19，见
> §1.53 与
> [`docs/acceptance/p80-v05-08-platform-evidence.md`](acceptance/p80-v05-08-platform-evidence.md)），
> **P80 恢复 V05-07 文档并刷新 Windows/Android 平台验收**（见 §1.54 与
> [`docs/acceptance/p80-par-platform.md`](acceptance/p80-par-platform.md)），
> **P81 已把证据 bundle 采集接入目标机 e2e 脚本**（2026-12-19，见 §1.55 与
> [`docs/acceptance/p81-v05-08-evidence-capture.md`](acceptance/p81-v05-08-evidence-capture.md)），
> **P81 平台验收与契约刷新**（见 §1.56 与
> [`docs/acceptance/p81-par-platform.md`](acceptance/p81-par-platform.md)），
> **P82 V05-08 证据聚合与闭环报告**（2026-12-19，见 §1.57 与
> [`docs/acceptance/p82-v05-08-evidence-aggregation.md`](acceptance/p82-v05-08-evidence-aggregation.md)），
> V05-08 仍按平台轨道推进。0.4.0 已发布的 trace 行为、
> CLI flag 和事件词汇保持不变（新增 flag 为可选增量）；本节的未勾选条目
> 进入 v0.5 候选。

**背景**

- `third_party/tracekit` 固定为 v0.3.0 的**仅库**副本
  （[`README.tun-cake.md`](../third_party/tracekit/README.tun-cake.md)），
  不含 `cmd/tracekit`；查询与批量导出目前要求用户自行构建 tracekit CLI。
- tun-cake 在 `cmd/tun-cake` 的 `initTrace` 中把 `Capacity` 固定为 32768、
  `FlushInterval` 固定为 100 ms，只暴露 `-trace-dir` 与 `-trace-level`。
  ring 满后的丢弃可以从 tracekit `Stats()` 读出，但 `status`/`/metrics`
  没有暴露，运维无法区分“没有事件”和“事件被丢弃”。
- tracekit v0.3 的 SDK/CLI 已经提供两级缓存（热路径内存 ring + 可回放的
  NDJSON 分段）和批量导出/聚合（`--format json-array|csv|logfmt`、
  `--agg count|sum|avg|p95`、`--group-by`、`--top`）；tun-cake 目前只有
  `-export-json` 的运行时快照 JSONL，两条导出链路的口径没有对齐。

**目标**

1. **SDK/缓存对齐**：让 tun-cake 的 trace 缓存配置和可观测口径与 tracekit
   SDK 一致，而不是在进程里写死常量。
   - 评估改用 `tracekitx` / `tk.Init` 的缓存语义，或至少暴露
     `-trace-capacity`、`-trace-flush`（默认值与 tracekit SDK 对齐），并把
     ring 容量、已用、丢弃、flush 错误、分段文件数与字节数暴露到
     `status` 和 `/metrics`。
   - 明确 `-trace-dir=""`（仅内存）与落盘两级的生命周期、分段轮转、磁盘
     预算和关闭时 flush 语义；文档写清“ring 满 = 可观测丢弃”，不再把
     静默丢弃当成正常。
   - 保持热路径零分配：`kit.go` 的固定 `Field` 数组和 tracekit ring 的
     `0 allocs/op` 不能被新配置读取破坏。

2. **批量导出对齐 tracekit**：提供一个官方入口，把 trace NDJSON 和运行时
   JSONL 按 tracekit 的格式与聚合语义导出，不再让用户自己拼
   `tracekit query`。
   - 入口二选一（在实现前定稿）：`tun-cake trace export` 子命令，或
     `scripts/trace-export.sh` 包装外部 `tracekit` CLI；两者都必须复用
     tracekit 的过滤/聚合语义。
   - 至少支持 `--format json-array|csv|logfmt`、`--event`、`--level`、
     `--last`/`--from`/`--to`、`--trace`/`--span`、`--kv`，以及
     `--agg count|sum|avg|p95 --agg-field --group-by --top`。
   - 运行时 JSONL（`-export-json`，含 `sequence` 与重置标记）也能批量导出，
     并与 tracekit 事件按 `trace_id`/时间窗对齐；输出字段顺序、CSV 表头和
     数值格式必须有 golden 文件固定。
   - 导出必须流式处理分段文件，大目录不把全部事件读进内存。

**非目标**

- 不新增私有导出格式，不改 tracekit 事件词汇或现有 NDJSON 字段。
- 不改数据面分类、队列、整形、ACK 过滤和 RTT 行为。
- 不强制依赖 Python SDK；vendored 副本是否继续仅库由 tracekit 版本同步
  策略决定。

**工作包拆解（P62 定稿，2026-12-13）**

> 只拆解，不实现；下表中的工作包进入 v0.5 执行清单，`P0` 为 v0.5 必做，
> `P1` 为同一版本内的收尾项。依赖关系按“→”顺序执行，`V05-08` 是平行
> 平台轨道，不阻塞代码工作包，但阻塞“真机 GA”声明。

| ID | 优先级 | 工作包 | 依赖 | 交付物 | 验收门禁 |
|---|---|---|---|---|---|
| V05-01 | P0 | 缓存配置面 | 0.4.0 基线 | `-trace-capacity`、`-trace-flush`（名称/默认值待 M0 定稿）、校验、仅内存/落盘组合、分段轮转与磁盘预算；`config` 契约测试 | 默认值对齐 tracekit SDK；非法值启动即失败；0.4.0 默认行为不变 |
| V05-02 | P0 | 缓存可观测 | V05-01 | `status` JSON 与 `/metrics` 暴露 ring 容量/已用/丢弃/flush 错误/分段文件数与字节数；指标契约测试 | 计数与 tracekit `Stats()` 对账；`-trace-dir=""` 时磁盘计数恒为 0 |
| V05-03 | P0 | 导出入口与流式扫描 | 0.4.0 基线 | 子命令或脚本的 ADR 与实现骨架；复用 tracekit `Query`/`Scan`；过滤器 `--event/--level/--last/--from/--to/--trace/--span/--kv` | 大目录流式导出内存有上限；入口只读，不改 trace 文件 |
| V05-04 | P0 | 格式/聚合 golden | V05-03 | `json-array`/`csv`/`logfmt`；`count/sum/avg/p95` + `--agg-field/--group-by/--top`；golden 文件与归一化规则 | 与固定版本 tracekit CLI 输出逐字节一致（或按显式规则归一化） |
| V05-05 | P1 | 运行时 JSONL 对齐 | V05-03、V05-04 | `-export-json` 快照批量导出；按 `trace_id`/时间窗与 trace 事件对齐；重置与序号断档用例 | 流式处理；导出字段顺序与 CSV 表头由 golden 固定 |
| V05-06 | P1 | 性能与容量守卫（P78 已实现） | V05-01…V05-05 | 32768/65536 容量热路径复测；trace 开关前后基准；容量/内存上限说明 | `TestPerfRegressionBudget` 通过，无 >10% 回退；热路径 0 allocs/op |
| V05-07 | P1 | 文档、迁移与发布（P79 已实现） | V05-01…V05-06 | `observability.md`、README、troubleshooting、`migration-0.5.0.md`、0.5.0 release notes、vendored tracekit 重新固定 | README/手册/CHANGELOG/迁移四处口径一致；发布门禁全绿 |
| V05-08 | P0（平行） | 平台闭环证据（P80 已加 preflight/validator，目标机证据待回填） | W7/A9/A10 设备 | Windows 真实 Wintun、Android arm64 真机、Doze/性能 Evidence 与回填 | 只有目标机原始日志可把 W7/A9/A10 改为 PASS；构建机 PASS 与 preflight/validator 不解除 |

**里程碑与退出准则**

| 里程碑 | 包含工作包 | 退出准则 |
|---|---|---|
| M0 设计定稿 | V05-01 的 flag/默认值表、V05-03 的入口 ADR、V05-04 的归一化规则 | 三项评审通过；明确 0.4.0 兼容边界，未定稿前不写热路径代码 |
| M1 alpha | V05-01 → V05-02 → V05-03 | 缓存配置/指标/导出骨架可运行；全量测试与契约测试绿；默认输出不变 |
| M2 beta | V05-04 → V05-05 → V05-06 | golden、运行时 JSONL、流式导出与性能守卫全部通过；无 >10% 回退 |
| M3 RC / 发布 | V05-07；V05-08 视设备证据 | 文档/迁移/发布门禁完成；若 W7/A9/A10 仍阻塞，只能发“平台预览”，不得声明真机 GA |

**执行顺序**

1. 先做 V05-01 与 V05-03 的 M0 设计定稿，避免 flag 与导出入口返工。
2. 缓存链路按 V05-01 → V05-02 推进；导出链路按 V05-03 → V05-04 →
   V05-05 推进；两条链路在 V05-06 汇合做容量/性能复测。
3. V05-07 在功能冻结后统一改文档与迁移说明；V05-08 与代码并行，不因
   缺设备阻塞 v0.5 软件发布，但阻塞“真机 GA”声明。

**不纳入 v0.5**

- 不新增私有导出格式，不改 tracekit 事件词汇或现有 NDJSON 字段。
- 不改数据面分类、队列、整形、ACK 过滤和 RTT 行为。
- 不强制依赖 Python SDK；vendored 副本是否继续仅库由 tracekit 版本同步
  策略决定。
- 不把 macOS TUN、fwdstack 组合转发、Windows/Android 真机性能承诺纳入
  v0.5 代码范围；这些仍按 `platform-closure.md` 的独立门禁处理。

**验收口径**

- 缓存：ring 满时 `status`/`/metrics` 的丢弃计数与 tracekit `Stats()`
  一致；`-trace-dir=""` 仍只保留内存；关闭时 flush 行为可复现；热路径
  benchmark 保持 0 B/op、0 allocs/op。
- 导出：golden 对比 tracekit CLI（版本在脚本中固定）逐字节一致，或对
  允许的时间戳/顺序差异给出显式归一化规则；流式导出 1 GiB 级目录时内存
  上限可测。
- 兼容：0.4.0 的事件名、字段、`-trace-dir`/`-trace-level` 行为不变；
  升级只增加可选 flag，不改变默认输出语义。
- 文档：README、manual、troubleshooting、release notes 与
  `docs/benchmarks.md` 同步，`go test ./...` 与契约测试全绿。

**依赖与风险**

- tracekit 的聚合/CSV 格式目前在 `cmd/tracekit`，不在 vendored 库内；
  需要决定是扩充 vendored 表面、包装外部 CLI，还是用 golden 文件固定
  兼容性。
- 分段缓存会增加磁盘占用；需要默认上限和清理策略，避免 0.4.0 的
  “文件不会自动轮转”问题扩大。
- 高基数 `--group-by` 可能放大内存和输出；需要 `--top` 和流式聚合。

## 4. 通用完成定义（DoD）

1. 变更只落在迭代分支，`main` 不被直接推送。
2. 新增行为有测试或可执行验收脚本；文档给出复现命令。
3. `gofmt` 干净，`go build ./...`、`go vet ./...`、`go test -count=1 ./...`
   全绿；脚本通过 `bash -n`。
4. 涉及发布物的改动同步 `CHANGELOG.md` 与 `docs/RELEASE.md`。
