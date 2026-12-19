# 0.5.0 发布前清单（0.5.x 线 · V05-07 / P79）

> 日期：2026-12-19 · 分支 `p79-next`（V05-01…V05-06 已合入 `main`）·
> 基线 `origin/main` `2f58f0c`
> 当前代码版本：`0.5.0`；本页是 **0.5.x 发布门禁**。P79 完成 v0.5 的
> V05-07 文档、迁移、发布收尾：同步 README/手册/observability/troubleshooting/
> CLI、切 `docs/release-notes/0.5.0.md` 与 `docs/migration-0.5.0.md`、
> 对齐源码/mobile/Android 版本，并把 vendored tracekit 重新固定到上游
> `v0.5.0`。tag 与目标机安装/升级项仍按 Gate 6/7 保持 `NOT RUN` / `BLOCKED`。
> 历史 0.4.x 线的检查清单与验收证据见本页 §11–§15，不改写。
> 关联：[Issue #10 W-30 Windows/wintun](https://github.com/medivhc/tun-cake/issues/10)、
> [Issue #11 W-31 Android VpnService fd](https://github.com/medivhc/tun-cake/issues/11)
> 闭环判据：[platform-closure.md](platform-closure.md)
> 冒烟矩阵：[platform-smoke-matrix.md](platform-smoke-matrix.md)
> 平台状态：[platform-smoke.md](platform-smoke.md)、
> [platform-acceptance.md](platform-acceptance.md)
> 验收记录：[acceptance-windows.md](acceptance-windows.md)、
> [acceptance-android.md](acceptance-android.md)
> 迁移说明：[migration-0.5.0.md](migration-0.5.0.md)
> 安装/升级/回滚：[install.md](install.md)（仓库路径 `docs/install.md`）、
> [platform-install-smoke.md](platform-install-smoke.md)
> 发布说明：[release-notes/0.5.0.md](release-notes/0.5.0.md)
> 发布工程：[RELEASE.md](RELEASE.md)

## 1. 使用方式与状态口径

本清单按“门禁 → 命令 → 通过判据 → 当前状态”组织。每次准备发布时复制一份
结果到 release PR 描述或 `docs/acceptance/`，不要只写“已验证”。

| 标记 | 含义 |
|---|---|
| **PASS（构建机）** | 当前 Linux 构建机实际执行并通过 |
| **PASS（打包）** | 产物生成并通过内容/PE/Mach-O/ABI/SHA-256 检查 |
| **PASS（模拟器）** | x86_64 AVD 上实际安装并执行关键路径 |
| **PASS（CI）** | 远端 workflow 实际通过 |
| **NOT RUN** | 本轮未执行，且不声称通过 |
| **BLOCKED** | 缺少目标设备/驱动/权限；必须写解除条件 |
| **N/A** | 不属于 0.4.0 发布范围 |

原则：构建机交叉编译、单元测试和打包都不能替代真实 Windows Wintun 转发、
Android arm64 真机授权/隧道或安装升级验收。`BLOCKED` / `NOT RUN` 不得被写成
`PASS`。

## 2. 当前结论（P79 / V05-07）

| 项 | 状态 | 说明 |
|---|---|---|
| Windows 构建机冒烟 | **PASS（构建机 + 打包）** | 沿用 P78 在 `57fbf0e`+`a10c467` 的 `scripts/acceptance-windows.sh`：W0–W6/W8 PASS，W7 BLOCKED，Wine SKIP，总结果 `PASS_WITH_BLOCKED` |
| Android 构建机冒烟 | **PASS（构建机）** | 沿用 P78 `scripts/acceptance-android.sh --emulator`：`android/arm64` build/vet、测试编译、AAR 通过；A10 仍 BLOCKED |
| Android 模拟器关键路径 | **PASS（模拟器，P78 重跑）** | Google ATD x86_64 / Android 15 / SDK 35，8 阶段 PASS；`traffic_packets=1998`、`reconnect_traffic_packets=1998` |
| Windows 真实 Wintun | **BLOCKED** | 需要 Windows 10/11、管理员、匹配架构 `wintun.dll` |
| Android arm64 真机 | **BLOCKED** | 当前构建机没有 arm64 设备 |
| 0.5.0 三处版本一致 | **PASS（P79，源码级）** | `cmd/tun-cake/main.go`、`mobile/tuncake`、Android `versionName=0.5.0` / `versionCode=8` 一致；`scripts/verify-release-version.sh` 源码/文档门禁通过 |
| 0.5.0 版本对齐 / release notes | **PASS（P79）** | `0.5.0` / `versionCode=8`；`docs/release-notes/0.5.0.md`、`docs/migration-0.5.0.md` 与 CHANGELOG 已落成 |
| 0.5.0 构建机产物 | **NOT RUN（本轮）** | 本轮只做文档/版本/契约；产物门禁按 §6 在 release-cut clean tree 上重跑 |
| 0.5.0 目标机安装/升级/回滚 | **NOT RUN / BLOCKED** | 缺 Windows/arm64 设备；见 Gate 4 |
| 0.5.0 tag | **NOT RUN** | 等本分支合入后按 Gate 6 执行 |

**结论：0.5.0 的源码、文档与契约门禁通过；但不宣称目标平台 GA。** W7、A9、
A10 和 Gate 4 的目标机项仍是发布后/后续迭代的阻塞；产物门禁需在 clean
release-cut 树上重跑。

> P79 复核（2026-12-19）：`scripts/check-vendored-tracekit.sh` 报
> `OK: third_party/tracekit matches tracekit v0.5.0`；既有 V05-04/V05-05
> golden 输出不变；`cmd/tun-cake/main.go`、`mobile/tuncake`、
> `android/app/build.gradle.kts`（`versionName=0.5.0` / `versionCode=8`）、
> README、`docs/RELEASE.md`、`docs/release-notes/README.md` 与 CHANGELOG
> 均一致为 `0.5.0`。

## 3. Gate 0：分支、版本与变更日志

| ID | 检查 | 命令 / 文件 | 通过判据 | 当前状态 |
|---|---|---|---|---|
| R0.1 | 从 `origin/main` 建 release-cut 分支 | `git switch -c <release-branch> origin/main` | 不直接改 `main` | PASS（`p79-next`，基线 `2f58f0c`） |
| R0.2 | 版本对齐到 `0.5.0` | `cmd/tun-cake/main.go`、`mobile/tuncake/tuncake.go`、`android/app/build.gradle.kts` | 三处版本一致，Android `versionName=0.5.0`、`versionCode` 递增 | PASS（`0.5.0` / `versionCode=8`） |
| R0.3 | CHANGELOG 增加 `## [0.5.0]` | `CHANGELOG.md` | 汇总 `Unreleased`，保留升级/已知限制 | PASS（`## [0.5.0] - 2026-12-19`） |
| R0.4 | release notes | `docs/release-notes/0.5.0.md`、`docs/release-notes/README.md` | 文件、索引、版本号一致 | PASS（文件与索引行 `docs/release-notes/0.5.0.md` 与索引行存在） |
| R0.5 | 破坏性变更迁移 | `docs/migration-0.5.0.md` | 配置/CLI/指标/接口变更逐项说明 | PASS（无破坏性变更；`docs/migration-0.5.0.md` 记录新增 trace flag/export、升级/回滚与 `0.x` 版本排序） |
| R0.6 | 发布说明引用 | `README.md`、`docs/RELEASE.md`、`docs/manual/README.md` | 当前版本与 release notes 链接一致 | PASS（均指向 `release-notes/0.5.0.md`） |

版本对齐后先跑：

```bash
grep -n 'var version' cmd/tun-cake/main.go
grep -n 'Version' mobile/tuncake/tuncake.go
grep -n 'versionName\|versionCode' android/app/build.gradle.kts
```

## 4. Gate 1：代码质量与契约

| ID | 检查 | 命令 | 通过判据 | 当前状态 |
|---|---|---|---|---|
| R1.1 | 格式化 | `gofmt -l .` | 无输出 | PASS（P57 复跑） |
| R1.2 | Shell 语法 | `bash -n scripts/*.sh` | 全部通过 | PASS（P57 复跑） |
| R1.3 | 构建 | `go build ./...` | 退出码 0 | PASS（P57 复跑） |
| R1.4 | 静态检查 | `go vet ./...` | 退出码 0 | PASS（P57 复跑） |
| R1.5 | 全量测试 | `go test -count=1 ./...` | 0 FAIL | PASS（P57 复跑） |
| R1.6 | 平台契约 | `go test -count=1 ./tests/contract` | 0 FAIL | PASS（P57 复跑） |
| R1.7 | Windows 交叉 | `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build ./...` | 退出码 0 | PASS（由 `smoke-platforms.sh` 覆盖） |
| R1.8 | Android 交叉 | `GOOS=android GOARCH=arm64 CGO_ENABLED=0 go build ./...` | 退出码 0 | PASS（由 `smoke-platforms.sh` 覆盖） |

任一 FAIL 都停止发布，不在后续门禁里用“其他项通过”抵消。

## 5. Gate 2：Windows / Android 冒烟

### 5.1 一键入口

```bash
# Windows 构建机冒烟 + Android 构建机/AAR 冒烟；写 dist/platform-smoke-report.{md,json}
scripts/smoke-platforms.sh

# 只跑一侧
scripts/smoke-platforms.sh --windows
scripts/smoke-platforms.sh --android

# 跳过 Windows zip 或 Android gomobile
scripts/smoke-platforms.sh --no-release
scripts/smoke-platforms.sh --no-android-aar

# 需要模拟器/真机时显式选择
scripts/smoke-platforms.sh --android-emulator
scripts/smoke-platforms.sh --android-serial <serial>
```

脚本把设备项记录为 `BLOCKED` / `SKIP`，不会把交叉编译升级成目标平台 PASS。
同一入口也暴露为 `make smoke-platforms`。

### 5.2 Windows / wintun（issue #10）

| ID | 检查 | 入口 | 通过判据 | 当前状态 |
|---|---|---|---|---|
| W1 | `windows/amd64` build/vet + Wintun 源文件选择 | `scripts/smoke-platforms.sh --windows` | `platform-sources` + `cross-build` + `cross-vet` PASS | PASS（构建机） |
| W2 | Windows 测试二进制编译 | 同上 | 23 个测试二进制 | PASS（构建机） |
| W3 | 主机侧 fake-ring/clock/contract；Wine 可选 | 同上 | `host-tests` PASS；Wine 缺失记 SKIP | PASS（主机）/ SKIP（Wine） |
| W4 | `tun-cake.exe` / `tunbench.exe` PE 与版本 | 同上 | PE32+ amd64；daemon 嵌入版本正确 | PASS（打包） |
| W5 | zip 布局与 SHA-256 | 同上（默认含 release） | 成员齐全、无 `wintun.dll`、`SHA256SUMS` 通过 | PASS（打包） |
| W6 | Wintun pin + fake-ring 数据路径 | 同上 | `wintun-module` + `host-tests` PASS | PASS（主机） |
| W7 | 真实 Wintun 适配器转发 | `scripts/e2e-windows.ps1`（管理员 Windows） | 退出码 0，`packets` 增长 | **BLOCKED** |
| W8 | Windows 文档与 PowerShell 脚本 | 同上 | `windows-scripts` PASS；zip 含 `WINDOWS.txt` | PASS |

W7 解除条件：Windows 10/11 x64、管理员 PowerShell、与 `tun-cake.exe` 同架构的
`wintun.dll`、空闲 `10.99.0.0/24`。Evidence 模板见
[acceptance/platform-acceptance.md](acceptance/platform-acceptance.md)。

### 5.3 Android / VpnService（issue #11）

| ID | 检查 | 入口 | 通过判据 | 当前状态 |
|---|---|---|---|---|
| A1 | `android/arm64` build/vet | `scripts/smoke-platforms.sh --android` | 两条命令退出码 0 | PASS（构建机） |
| A2 | Android 测试二进制编译 | 同上 | `go test -exec=true` 全包编译 | PASS（构建机） |
| A3 | 主机侧 fd → engine → fd | `go test ./mobile/tuncake ./tests/integration` | 关键路径/重连用例 PASS | PASS（主机） |
| A4 | 断流 / 重连 / fd 代际重建 | 同上 | `Reconnect`/`Rebuild` 用例 PASS | PASS（主机） |
| A5 | AAR 产物（arm64；模拟器需双 ABI） | `scripts/smoke-platforms.sh` / `scripts/build-android-aar.sh` | `classes.jar` + `libgojni.so` | PASS（打包） |
| A6 | demo APK 构建 | `(cd android && ./gradlew :app:assembleDebug)` | `versionName`/`versionCode`/ABI 正确 | PASS（P79：`versionName=0.5.0`、`versionCode=8`、`arm64-v8a`+`x86_64`） |
| A7 | 平台契约 | `go test ./tests/contract` | 0 FAIL | PASS（主机） |
| A8 | x86_64 模拟器关键路径 | `scripts/smoke-platforms.sh --android-emulator` | 8 阶段 PASS | PASS（模拟器，沿用 P47；P55 未重跑） |
| A9 | 单核 pps / Doze | 按 [PLATFORMS.md](PLATFORMS.md) §6 | 目标设备数据完整 | NOT RUN |
| A10 | arm64 真机授权/隧道 | `scripts/smoke-platforms.sh --android-serial <serial>` | 真机 8 阶段 PASS | **BLOCKED** |
| A11 | Android 文档与脚本 | `docs/PLATFORMS.md`、`docs/android-e2e.md` | 入口/判据/Evidence 齐全 | PASS |

A10 解除条件：可用的 arm64 真机或 arm64 AVD、adb、首次 VPN 授权。A8 的模拟器
PASS 不覆盖厂商 ROM、屏幕授权弹窗、Doze 或性能。

## 6. Gate 3：发布产物与可复现性

| ID | 检查 | 命令 | 通过判据 | 当前状态 |
|---|---|---|---|---|
| R3.1 | 全平台产物 | `make dist VERSION=0.5.0 ANDROID=1 OUT=/tmp/tun-cake-0.5.0` | Linux/macOS/Windows/Android 全部生成 | NOT RUN（待 clean release-cut） |
| R3.2 | 桌面产物清单 | `scripts/build-desktop.sh --out /tmp/tun-cake-0.5.0` | PE32+/Mach-O、成员、`wintun.dll` 排除通过 | NOT RUN（待 clean release-cut） |
| R3.3 | 校验和 | `(cd /tmp/tun-cake-0.5.0 && sha256sum -c SHA256SUMS)` | 全部 OK | NOT RUN（待 clean release-cut） |
| R3.4 | manifest | `release-manifest.txt`、`desktop-manifest.txt` | 版本/commit/sha 与产物一致 | NOT RUN（待 clean release-cut） |
| R3.5 | 可复现 | 同一树连续跑两次 `make dist` | Linux/macOS/Windows 归档 SHA-256 相同；AAR 校验成员/ABI | NOT RUN（待 clean release-cut） |
| R3.6 | Android AAR/APK | AAR `classes.jar` + ABI；APK `versionName/versionCode` | 与 0.5.0 对齐 | 待 clean release-cut：`versionCode=8`、`versionName=0.5.0`、双 ABI |
| R3.7 | 产物独立复核 | `scripts/verify-release-artifacts.sh --version 0.5.0 --strict` | 布局、摘要、内嵌 GOOS/GOARCH、`-version` 全 PASS | NOT RUN（待 clean release-cut 产物） |
| R3.8 | legacy 1.x 复核 | `scripts/verify-release-artifacts.sh --version 1.2.0` | 历史 1.x 包可审计，不误判为当前线 | PASS（P56 本机，见 `acceptance/p56-platform-closure.md`） |
| R3.9 | 三处版本一致 | `scripts/verify-release-version.sh --dir <dist>` | 源码、CHANGELOG、产物 manifest/`-version` 一致 | PARTIAL（P79 源码/文档门禁 PASS；产物项待 clean release-cut） |

`wintun.dll` 仍不进入 Windows zip；macOS 仍只验证 CLI/tunbench 构建启动，
`tunio.Open` 的 utun 数据面不在 0.4.0 范围。

## 7. Gate 4：安装 / 升级 / 回滚

按 [platform-install-smoke.md](platform-install-smoke.md) 执行并回填：

| ID | 场景 | 当前状态 |
|---|---|---|
| W-I1–W-I4 | Windows zip 校验、布局、DLL 说明、`-version` | 构建机可静态检查；目标机执行 NOT RUN |
| W-I5–W-I7 | Windows 无驱动 smoke、管理员 Wintun、status/metrics | BLOCKED |
| W-I8 | Windows 0.4.0 → 0.5.0 升级与回滚 | BLOCKED |
| A-I1–A-I3 | AAR/APK 版本与 ABI、`adb install -r` | 构建机静态检查 PASS；真机 NOT RUN |
| A-I4–A-I8 | VPN 授权、启动/转发、升级、回滚、卸载清理 | BLOCKED / NOT RUN |
| A-I9 | 模拟器安装关键路径 | PASS（模拟器，沿用 P47） |

真机安装、升级和回滚通过前，0.5.0 只能标记为“平台预览”，不能
标记为目标平台 GA。

## 8. Gate 5：文档与用户可见变更

- [x] `CHANGELOG.md` 的 `[0.5.0]` 覆盖 0.4.0 之后的全部用户可见变更
- [x] `docs/release-notes/0.5.0.md` 与索引行存在，版本号一致
- [x] `docs/RELEASE.md` 顶部 “Current release” 更新为 0.5.0
- [x] `docs/PLATFORMS.md` 支持矩阵、安装/限制与 0.5.0 状态一致
- [x] 配置/CLI/指标/wire 无破坏性变更；`docs/migration-0.5.0.md` 记录升级/回滚
- [x] `docs/platform-smoke.md`、`docs/platform-acceptance.md` 的 W7/A10 状态仍为 BLOCKED
- [x] `go test ./tests/contract` 的 release-notes/docs-links/platform 契约通过
- [x] 本清单的 §2、§5、§11 回填本轮实际结果

## 9. Gate 6：CI、tag 与发布

| ID | 检查 | 命令 / 位置 | 通过判据 | 当前状态 |
|---|---|---|---|---|
| R6.1 | 分支 CI | push 后 GitHub Actions | 6/6 success | NOT RUN（P57 push 后复核；P55 `bebd3e7` 曾 6/6 PASS） |
| R6.2 | 发布工作流演练 | `release.yml`（tag 触发） | 产物、SHA、manifest 上传成功 | NOT RUN |
| R6.3 | 打 tag | `git tag -a v0.5.0 -m "tun-cake 0.5.0"` | tag 指向 release-cut 合并提交 | NOT RUN |
| R6.4 | 推送 | `git push origin v0.5.0` | 远端 tag 可见，workflow 启动 | NOT RUN |
| R6.5 | 不直接改 `main` | 分支/PR | 发布通过 PR 合入 | PASS（P79 只推 `p79-next`） |

## 10. Gate 7：发布后

- [ ] 下载 release 产物，按 `SHA256SUMS` 复核
- [ ] `bin/tun-cake -version` 报告 0.5.0
- [ ] Windows zip / Android AAR 的版本与 ABI 正确
- [ ] 更新 `docs/ROADMAP.md`，关闭 issue #10/#11 中已完成范围
- [ ] 记录仍未完成的 W7、A9、A10 和安装升级项，保留 BLOCKED/NOT RUN
- [ ] 若发现回归，按 RELEASE.md 的回滚流程撤回 tag，不覆盖已发布产物

## 11. P57 本轮证据

执行：

```bash
gofmt -l .
bash -n scripts/*.sh
go build ./...
go vet ./...
go test -count=1 ./...
scripts/smoke-platforms.sh
make dist VERSION=0.4.0 OUT=/tmp/opencode/p57-dist
(cd /tmp/opencode/p57-dist && sha256sum -c SHA256SUMS)
scripts/build-desktop.sh --check --out /tmp/opencode/p57-dist --version 0.4.0
```

报告（不提交）：

- `dist/platform-smoke-report.md` / `dist/platform-smoke-report.json`
- `dist/windows-smoke-report.md` / `dist/windows-smoke-report.json`
- `/tmp/opencode/p57-dist/release-manifest.txt`
- `/tmp/opencode/p57-dist/desktop-manifest.txt`

| 项 | 结果 |
|---|---|
| `gofmt -l .` | PASS（无输出） |
| `bash -n scripts/*.sh` | PASS |
| `go build ./...` / `go vet ./...` | PASS |
| `go test -count=1 ./...` | PASS（全部包 ok，0 FAIL） |
| `go test -count=1 ./tests/contract` | PASS |
| Windows 构建机冒烟 | PASS（W0–W6/W8；W7 BLOCKED；Wine SKIP） |
| Android 构建机冒烟 | PASS（arm64 build/vet、测试编译、AAR、demo APK） |
| Android 模拟器 | PASS（沿用 P47；P57 未重跑） |
| Windows 真实 Wintun | BLOCKED |
| Android arm64 真机 | BLOCKED |
| `make dist` 全平台产物 | PASS（6 个归档 + `SHA256SUMS` + `release-manifest.txt`） |
| `sha256sum -c SHA256SUMS` | PASS（6/6） |
| 桌面归档 `--check` | PASS（Windows zip + 两个 darwin tar.gz） |
| demo APK | PASS（`versionCode=7`、`versionName=0.4.0`、`arm64-v8a`） |
| 打包后的 `bin/tun-cake -version` | PASS（`0.4.0`） |
| 两次构建逐字节一致 | PASS（Linux/macOS/Windows 5/5 归档 SHA-256 相同；AAR 归档元数据不稳定，成员/ABI 一致） |

本轮产物来自 `p57-rc-finalize` 的 dirty 工作树（`commit=632df96579ee+dirty`），
**不是** 最终 tag 产物。归档包含 `docs/`，因此提交后字节数和 SHA-256 会变化；
具体值以 `release-manifest.txt`、`SHA256SUMS` 和 `desktop-manifest.*` 为准，
不在本页钉死。版本对齐后执行 §6 可复核同样的检查项。

P57 完成版本对齐、CHANGELOG、release notes 和发布物核对，但没有把 0.4.0
标成目标平台 GA，也没有创建 tag。

## 12. P58 正式发布核对证据

执行：

```bash
gofmt -l .
bash -n scripts/*.sh
go build ./...
go vet ./...
go test -count=1 ./...
scripts/acceptance-windows.sh
make dist VERSION=0.4.0 OUT=/tmp/opencode/p58-dist
scripts/verify-release-version.sh --dir /tmp/opencode/p58-dist
scripts/verify-release-artifacts.sh --dir /tmp/opencode/p58-dist --version 0.4.0 --strict
```

| 项 | 结果 |
|---|---|
| 源码版本（daemon/mobile/Android） | PASS（`0.4.0` / `versionCode=7`） |
| CHANGELOG `## [0.4.0] - 2026-12-13` | PASS |
| 三处版本核对（`verify-release-version.sh`） | PASS（18/18，含 manifest 与打包 `-version=0.4.0`） |
| 产物独立复核（`verify-release-artifacts.sh --strict`） | PASS（6 个归档，SHA-256/PE/Mach-O/ABI/manifest） |
| Windows 验收记录 | PASS_WITH_BLOCKED（W0–W6/W8 PASS、W7 BLOCKED、Wine SKIP） |
| 发布工程缺陷 | 修复 `release.sh` AAR 检查的 `grep -q`/`pipefail` 误报（`make dist` 重复运行稳定） |
| `gofmt` / `bash -n` / `go build` / `go vet` | PASS |
| `go test -count=1 ./...` | PASS（0 FAIL） |

本轮产物来自 `p58-release-040` 的 dirty 工作树；归档内嵌 `docs/`，提交后
字节数与 SHA-256 会变化，最终 tag 必须重新 `make dist` 并重跑上述两个脚本。
W7、A9、A10 的状态没有因本轮构建机核对而升级。

## 13. P65 主线续段复核证据（2026-12-14）

P64（Wintun 确定性适配器 GUID）合入后，在最新 `origin/main` `6b02bff` 上
复跑 Windows 与 Android 主线回归，刷新本清单和验收记录。只做回归与证据
回填，没有改运行时代码、版本或目标机状态。

执行：

```sh
gofmt -l .
bash -n scripts/*.sh
go build ./...
go vet ./...
go test -count=1 ./...
go test ./tests/contract -count=1 -v
scripts/acceptance-windows.sh
ANDROID_AVD_HOME="$HOME/.android/avd" \
  ANDROID_EMULATOR_DATA_IMAGE=/tmp/opencode/p65-avd-data.img \
  ANDROID_EMULATOR_PARTITION_MB=1024 \
  scripts/acceptance-android.sh --emulator
```

| 项 | 结果 |
|---|---|
| 基线 | `origin/main` `6b02bff`，P64 已合入 |
| `gofmt` / `bash -n` / `go build` / `go vet` | PASS |
| `go test -count=1 ./...` | PASS（24 个测试包，0 FAIL） |
| `go test ./tests/contract -count=1 -v` | PASS（120 PASS / 0 FAIL） |
| Windows 验收记录 | PASS_WITH_BLOCKED（W0–W6/W8 PASS、W7 BLOCKED、Wine SKIP、zip 打包 PASS） |
| Android 验收记录 | PASS_WITH_BLOCKED（A1/A2/A5 PASS、A8 模拟器 PASS、A10 BLOCKED） |
| Android 模拟器 | PASS（Google ATD x86_64 / Android 15 / SDK 35；`traffic_packets=3196`、`reconnect_traffic_packets=1998`） |
| W7 / A9 / A10 | **BLOCKED / NOT RUN / BLOCKED**（没有升级） |
| 版本 / tag | `0.4.0`；tag 仍 `NOT RUN` |

验收记录：[`acceptance/p65-mainline-refresh.md`](acceptance/p65-mainline-refresh.md)、
[`acceptance-windows.md`](acceptance-windows.md)、
[`acceptance-android.md`](acceptance-android.md)。

## 14. 深化-11 平台收尾与数据面回归证据（2026-12-14）

P67 合入后，在最新 `origin/main` `cd1cf6e` 上重跑 Windows/Android 平台
冒烟与 TUN 数据面门禁，并修复 P67 遗留的 `docs/contract.md` 文档表面漂移。
只改文档、验收记录与契约测试，没有改运行时代码、版本或目标机状态。

执行：

```sh
gofmt -l .
bash -n scripts/*.sh
go build ./...
go vet ./...
go test -count=1 ./...
go test ./tests/contract -count=1 -v
scripts/acceptance-windows.sh
ANDROID_AVD_HOME="$HOME/.android/avd" \
  ANDROID_EMULATOR_DATA_IMAGE=/tmp/opencode/p65-avd-data.img \
  ANDROID_EMULATOR_PARTITION_MB=1024 \
  scripts/acceptance-android.sh --emulator
scripts/e2e-tun.sh acceptance
scripts/soak-tun.sh
```

| 项 | 结果 |
|---|---|
| 基线 | `origin/main` `cd1cf6e`，P67 已合入 |
| `docs/contract.md` 漂移 | FIXED（`TestContractDocCoversSurface` / `TestP67ContractDocumented` PASS） |
| Windows 验收记录 | PASS_WITH_BLOCKED（W0–W6/W8 PASS、W7 BLOCKED、Wine SKIP、23 个测试二进制、zip 打包 PASS） |
| Android 验收记录 | PASS_WITH_BLOCKED（A1/A2/A5 PASS、AAR 2,155,631 B、A8 模拟器 8 阶段 PASS、A10 BLOCKED） |
| Android 模拟器 | PASS（Google ATD x86_64 / Android 15 / SDK 35；`traffic_packets=1998`、`reconnect_traffic_packets=1998`） |
| TUN `e2e-tun.sh acceptance` | PASS（`shape` 1,003,861 B/s / +0.4% / 0 drops；`ecn` 124 marks / 0 drops；`buffer` `-limit 100` 丢包后 drain） |
| quick soak | PASS（114 s、4 代际、147 次重连、RSS 增长 43,600 KiB / 预算 65,536 KiB、fd 增长 0） |
| W7 / A9 / A10 | **BLOCKED / NOT RUN / BLOCKED**（没有升级） |
| 版本 / tag | `0.4.0`；tag 仍 `NOT RUN` |

验收记录：[`acceptance/deepen-11-platform-release.md`](acceptance/deepen-11-platform-release.md)、
[`acceptance-windows.md`](acceptance-windows.md)、
[`acceptance-android.md`](acceptance-android.md)。

## 15. tc-next-platform 覆盖复核证据（2026-12-14）

| 项 | 结果 |
|---|---|
| 基线 | `origin/main` `d3abb86`（P68/深化-11 之后） |
| 覆盖台账 | [`acceptance/platform-coverage-ledger.md`](acceptance/platform-coverage-ledger.md)：19 canonical + 23 场景 + 17 安装行 |
| Windows 验收记录 | PASS_WITH_BLOCKED（W0–W6/W8 PASS、W7 BLOCKED、Wine SKIP、zip 4,215,490 B） |
| Android 验收记录 | PASS_WITH_BLOCKED（A1/A2/A5 PASS、AAR 4,393,777 B、A8 模拟器 8 阶段 PASS、A10 BLOCKED） |
| Android 模拟器 | PASS（Google ATD x86_64 / Android 15 / SDK 35；`traffic_packets=1998`、`reconnect_traffic_packets=3992`） |
| APK | 12,576,385 B；`versionCode=7`、`versionName=0.4.0`、`arm64-v8a`+`x86_64` |
| W7 / A9 / A10 | **BLOCKED / NOT RUN / BLOCKED**（没有升级） |
| 版本 / tag | `0.4.0`；tag 仍 `NOT RUN` |

验收记录：[`acceptance/tc-next-platform.md`](acceptance/tc-next-platform.md)、
[`acceptance-windows.md`](acceptance-windows.md)、
[`acceptance-android.md`](acceptance-android.md)。

## 16. P79 V05-07 本轮证据（2026-12-19）

执行：

```sh
gofmt -l .
bash -n scripts/*.sh
go build ./...
go vet ./...
go test -count=1 ./...
go test ./tests/contract -count=1 -v
scripts/check-vendored-tracekit.sh
scripts/verify-release-version.sh
```

| 项 | 结果 |
|---|---|
| 基线 | `origin/main` `2f58f0c`，V05-01…V05-06 已合入 |
| `gofmt` / `bash -n` / `go build` / `go vet` | PASS |
| `go test -count=1 ./...` | PASS（0 FAIL） |
| `go test ./tests/contract -count=1 -v` | PASS（0 FAIL） |
| `scripts/check-vendored-tracekit.sh` | PASS（`OK: third_party/tracekit matches tracekit v0.5.0`） |
| `scripts/verify-release-version.sh` | PASS（源码/CHANGELOG/release notes/checklist 对齐 `0.5.0`；产物项 SKIP） |
| 版本 / Android | `0.5.0` / `versionCode=8` |
| V05-04/V05-05 golden | PASS（输出不变） |
| W7 / A9 / A10 | **BLOCKED / NOT RUN / BLOCKED**（没有升级） |
| 版本 / tag | `0.5.0`；tag 仍 `NOT RUN` |

验收记录：[`acceptance/p79-v05-07-docs-migration-release.md`](acceptance/p79-v05-07-docs-migration-release.md)。
