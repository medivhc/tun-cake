# tun-cake 已知问题清单

> 更新：2026-12-14 · 版本 `0.4.0` · 基线 `main` `d3abb86`（tc-next-platform 覆盖复核）
> 复核记录：[`docs/acceptance/tc-next-platform.md`](acceptance/tc-next-platform.md)、
> [`docs/acceptance/platform-coverage-ledger.md`](acceptance/platform-coverage-ledger.md)
> 上一轮记录（基线 `cd1cf6e`）：[`docs/acceptance/deepen-11-platform-release.md`](acceptance/deepen-11-platform-release.md)
> P61 首次索引：[`docs/acceptance/p61-release-regression.md`](acceptance/p61-release-regression.md)
> 状态词与 [`docs/platform-smoke-matrix.md`](platform-smoke-matrix.md) 一致：
> `PASS` / `BLOCKED` / `NOT RUN` / `SKIP`。

本文件把散落在 `CHANGELOG.md`、`docs/RELEASE.md` §5、`docs/PLATFORMS.md` 和
平台验收记录里的“还没做到/故意不做”集中成一份可复核清单。它只记录**当前
0.4.0 基线**的事实：构建机 PASS、交叉编译 PASS 或打包 PASS 都不代表目标机
PASS。发布回归（P61 起）每次复核本表，状态变化必须同时更新对应证据链接。

## 1. 目标机阻塞项（发布门禁未关闭）

| ID | 范围 | 现象 / 限制 | 影响 | 状态 | 证据 / 复跑入口 |
|---|---|---|---|---|---|
| KI-01 | Windows 真机 | W7 真实 Wintun 转发未在 Windows 10/11 + 管理员 + 匹配 `wintun.dll` 上执行 | Windows 数据面只由 fake-ring/包边界主机测试覆盖，真机转发未验收 | `BLOCKED` | [`acceptance-windows.md`](acceptance-windows.md) W7；`scripts/e2e-windows.ps1` |
| KI-02 | Android 真机 | A10 无 arm64 真机 / arm64 AVD，`scripts/e2e-android.sh` 未在设备上执行 | 真机 VPN 授权、射频与厂商 ROM 行为未验收；主机 fd/断流/重连只算等价覆盖 | `BLOCKED` | [`acceptance-android.md`](acceptance-android.md) A10；[`android-e2e.md`](android-e2e.md) |
| KI-03 | Android 生命周期/性能 | A9 目标机安装、升级、回滚与单核 pps/队列时延/Doze 基线未跑 | 不能对 Android 容量、省电或升级路径作承诺 | `NOT RUN` | [`acceptance-android.md`](acceptance-android.md) A9；[`platform-install-smoke.md`](platform-install-smoke.md) |
| KI-04 | Android 交互 | 首次 VPN 屏幕授权弹窗、厂商 ROM/内核差异未覆盖（CI 用 `appops` 仅作快捷方式） | 以 `appops` 代替人工授权的结论不能外推到真实用户路径 | `NOT RUN` | [`android-e2e.md`](android-e2e.md) §6 |

关闭规则：必须有目标设备上的原始报告（脚本、时间、设备/ROM/SoC、关键
计数），并把本表状态、平台矩阵和验收记录一起更新；只改本文件不算关闭。

## 2. 运行期 / 数据面限制（设计如此，不是缺陷）

| ID | 范围 | 现象 / 限制 | 运维建议 | 状态 |
|---|---|---|---|---|
| KI-05 | 引擎模型 | 单 Engine goroutine、单向整形；不是完整转发网关 | 双向链路起两个实例，或按文档接入现有转发面 | 设计限制 |
| KI-06 | 队列预算 | P11 起 `-limit` 与速率×间隔字节预算生效，超限从最长队列丢弃并计入 `buffer_drops` | 按目标积压设置 `-limit`/`-interval`；不要把超限当成内存自动扩容 | 设计限制 |
| KI-07 | DRR 公平性 | 每包 deficit 扫描上限为“常驻流 + 1”；极端多 bulk 流时按轮转服务，per-host 公平为近似值 | 高基数场景用 `-flows` 限制常驻流，或以实测份额为准 | 设计限制 |
| KI-08 | 吞吐上界 | 非整形吞吐与 RSS 依赖 CPU、包长和方向；`docs/benchmarks.md` 的数字不是通用容量承诺 | 用 `scripts/tunbench` 在目标机型复测 | 设计限制 |
| KI-09 | 追踪落盘 | tracekit NDJSON 每 8 MiB 轮转但不自动删除 | 生产高 pps 链路加外部保留策略，或用 `-trace-dir ""` 只保留内存 | 设计限制 |

## 3. 验证覆盖缺口（构建机无法替代）

| ID | 范围 | 现象 / 限制 | 本轮状态 | 复跑入口 |
|---|---|---|---|---|
| KI-10 | Windows 原生测试 | 构建机无 Wine，Windows 测试二进制只编译不原生执行 | `SKIP`（原生执行交给 `windows-latest` CI） | `scripts/smoke-windows-build.sh` W3/W6 |
| KI-11 | Android AAR / 模拟器 | 本轮无 `ANDROID_HOME`/gomobile/AVD，AAR 与 x86_64 模拟器 8 阶段未执行 | `SKIP`（沿用 P47/P49 模拟器 PASS 证据） | `scripts/smoke-platforms.sh` A5/A8、`make android-emulator-e2e` |
| KI-12 | macOS | 无 utun 后端，`tunio.Open` 返回 `ErrUnsupported`；macOS 产物只做构建/启动核对 | 构建机 PASS、目标机 `N/A` | [`PLATFORMS.md`](PLATFORMS.md)、`make dist` |
| KI-13 | AAR 可复现性 | gomobile AAR 归档元数据不稳定，不能按 SHA-256 逐字节复现 | 按成员布局/ABI 校验 | `scripts/verify-release-artifacts.sh` |
| KI-14 | 版本序列 | 发布线是 `0.x`：`0.4.0` 按 semver 排序低于旧的 `1.2.0`，但按日期取代它 | 已文档化，非缺陷 | [`migration-0.3.0.md`](migration-0.3.0.md) B1 |

## 4. 复核与汇报

每次发布回归至少执行：

```bash
go build ./... && go vet ./... && gofmt -l .
go test -count=1 ./...
go test ./tests/contract -count=1 -v
make verify-version
scripts/smoke-windows-build.sh --no-release
scripts/smoke-platforms.sh --no-android-aar --no-release
```

结论写入 `docs/acceptance/p61-release-regression.md`（或同编号的后续记录，
当前基线的上手走查见 `docs/acceptance/p68-docs-onboarding.md`），
并检查本表每一条是否仍然成立。状态从 `BLOCKED`/`NOT RUN`/`SKIP` 变成
`PASS` 时，必须附目标环境证据；反方向（例如新发现的回归）也应新增条目而
不是静默删除。历史发布说明中的 `Known limitations` 段落保留原文，本文件是
当前基线的唯一汇总入口。
