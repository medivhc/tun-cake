# tun-cake 0.4.0 发布回归（P61）

> 日期：2026-12-13 · 分支 `p61-release-regression` · 基线提交
> `7368519`（`origin/main`，P58/P59/P60 均已合入）· 版本 `0.4.0`
> 入口：`go build/vet`、`go test ./...`、`go test ./tests/contract`、
> `make verify-version`、`scripts/smoke-windows-build.sh --no-release`、
> `scripts/smoke-platforms.sh --no-android-aar --no-release`
> 结果：**全绿**（构建/vet/gofmt PASS、全量测试 0 FAIL、契约 115/115 PASS、
> 版本一致性 14 PASS + 1 SKIP、Windows 构建机 PASS、Android 构建机
> `PASS_WITH_BLOCKED`）；目标机项没有升级。

本轮回答一个问题：**P58 正式发布、P59 发布后回归和 P60（契约 API +
Windows/Android 兼容性）合入 `main` 之后，0.4.0 基线是否仍然可构建、可测试、
版本一致、平台契约成立？** 只做验证和记录，不改引擎、队列、整形、CLI 默认值
或版本号。

## 1. 范围与环境

| 项 | 值 |
|---|---|
| 基线 | `origin/main` `7368519`（`merge: origin/p60-win-android-compat`） |
| 本轮分支 | `p61-release-regression`（从 `origin/main` 新建） |
| 源码版本 | `0.4.0`（daemon / mobile / Android 三处一致，本轮未改） |
| 主机 | Linux 5.15 x86_64 |
| Go | go1.23.1 linux/amd64（`/usr/local/go/bin/go`） |
| Windows 交叉工具链 | `GOOS=windows GOARCH=amd64` build/vet/测试编译可用；无 Wine |
| Android 交叉工具链 | `GOOS=android GOARCH=arm64` build/vet/测试编译可用；无 Android SDK/NDK、gomobile、adb 设备 |

## 2. 构建、静态检查与版本一致性

```bash
go build ./...
go vet ./...
gofmt -l .        # 无输出
make verify-version
```

| 检查 | 结果 |
|---|---|
| `go build ./...` | PASS |
| `go vet ./...` | PASS |
| `gofmt -l .` | PASS（无文件需要格式化） |
| `make verify-version` | PASS，`0 failed of 15 checks`（14 PASS、1 SKIP） |

`verify-release-version.sh` 逐项 PASS：`source-daemon`、`source-mobile`、
`source-android`、`source-android-code`、`docs-readme`、`docs-release`、
`docs-release-current`、`docs-notes`、`docs-notes-version`、
`docs-notes-index`、`docs-notes-current`、`docs-checklist`、
`changelog-heading`、`changelog-date`。唯一 SKIP 是 `artifacts-dir`：本轮
没有传 `--dir`，不重打发布物；产物核对沿用 P58 的 `dist/` 结果。daemon 的
`-version` 与 PE 内嵌版本都是 `0.4.0`。

## 3. 全量测试

```bash
go test -count=1 ./...
```

结果：**PASS**。24 个包 `ok`，3 个包无测试文件，0 个 `FAIL`。仓库共有 439 个
`func Test`（含 `//go:build windows` / `//go:build android` 的目标机用例，它们
在 Linux 主机不执行，只参与下面的交叉编译）。

```bash
go test ./tests/contract -count=1 -v
```

结果：`ok github.com/medivhc/tun-cake/tests/contract 3.138s`，
**115/115 PASS、0 FAIL、0 SKIP**。本轮新增
`TestP61ReleaseRegressionContract` 后为 **116/116 PASS**。

合并进来的三组契约都在这一轮执行：

| 来源 | 覆盖 | 结果 |
|---|---|---|
| P58 `p58-release-040` | `TestP58ReleaseVerificationContract` 固定版本脚本、发布记录与状态词 | PASS |
| P59 `p59-post-release` | `TestP59PostReleaseContract` 固定发布后回归记录、v0.5 规划与索引 | PASS |
| P60 `p60-contract-api` | `api_error_semantics_test.go`、`tunio_fd_error_contract_test.go` 固定 `docs/contracts.md` 的错误语义与 fd 错误契约 | PASS |
| P60 `p60-win-android-compat` | `TestP60PlatformCompatContract`、`tun_fd_contract_test.go` 固定 Wintun 空包/短 send-ring、Android `F_DUPFD_CLOEXEC`/空写保护 | PASS |

## 4. Windows 构建机回归

```bash
scripts/smoke-windows-build.sh --no-release \
  --report /tmp/opencode/p61/windows-smoke.md \
  --json /tmp/opencode/p61/windows-smoke.json
```

结果：**PASS（1 个 BLOCKED 项）**。逐项状态：

| 结果 | 清单项 | 检查 | 证据 |
|---|---|---|---|
| PASS | W0 | tools | go1.23.1 linux/amd64；`wine` 未安装 |
| PASS | W1 | platform-sources | 选中 `open_windows.go` + `system_windows.go`，链接 wintun |
| PASS | W6 | wintun-module | `golang.zx2c4.com/wintun` 固定版本，DLL 由运维提供 |
| PASS | W1 | cross-build | `go build ./...`（windows/amd64） |
| PASS | W1 | cross-vet | `go vet ./...`（windows/amd64） |
| PASS | W2 | test-compile | 编译 23 个 windows/amd64 测试二进制 |
| PASS | W3/W6 | host-tests | 主机侧 fake-ring + clock + 契约测试通过 |
| PASS | W8 | windows-scripts | `smoke-windows.ps1` + `e2e-windows.ps1` 关键 flag/token 存在 |
| PASS | W4 | daemon-pe | PE32+ amd64，内嵌版本 `0.4.0` |
| PASS | W4 | tunbench-pe | PE32+ amd64 |
| SKIP | W3/W6 | wine-tests | 本机无 Wine；原生执行交给 `windows-latest` CI |
| SKIP | W5 | package / package-zip / artifacts | 本轮 `--no-release`，不重打发布物 |
| BLOCKED | W7 | real-wintun | 需要 Windows 10/11 + 管理员 + 匹配的 `wintun.dll` |

W7 仍以 `scripts/e2e-windows.ps1` 在真实提升权限的 Windows 主机上运行；本轮
没有设备环境，保持 `BLOCKED`。

## 5. Android 构建机回归

```bash
scripts/smoke-platforms.sh --no-android-aar --no-release \
  --report /tmp/opencode/p61/platform-smoke.md \
  --json /tmp/opencode/p61/platform-smoke.json
```

结果：**`PASS_WITH_BLOCKED`**。逐项状态：

| 结果 | 检查 | 证据 |
|---|---|---|
| PASS | windows-host | 内部调用 `smoke-windows-build.sh`，PASS |
| BLOCKED | windows-real-wintun | 同 W7，缺 Windows 主机/管理员/`wintun.dll` |
| PASS | android-cross-build | `GOOS=android GOARCH=arm64 CGO_ENABLED=0 go build ./...` |
| PASS | android-cross-vet | `GOOS=android GOARCH=arm64 CGO_ENABLED=0 go vet ./...` |
| PASS | android-test-compile | 编译并装载全部测试二进制（含 `tun_android_contract_test.go`） |
| SKIP | android-aar | 本机无 `ANDROID_HOME`/gomobile，AAR 未构建 |
| SKIP | android-emulator | 未传 `--android-emulator`，x86_64 AVD 未启动 |
| BLOCKED | android-real-device | 无 `ANDROID_SERIAL`/真机，arm64 设备验收保持 `BLOCKED` |
| NOT RUN | android-install-upgrade（A9） | 目标机安装/升级/回滚与单核 pps/Doze 不在本轮范围 |

AAR、模拟器 8 阶段关键路径和真机性能仍以
[`android-e2e.md`](../android-e2e.md)、
[`platform-smoke-matrix.md`](../platform-smoke-matrix.md) 的既有证据为准。

## 6. CHANGELOG 与已知问题

- `CHANGELOG.md` 的 `[Unreleased]` 已包含 P60（Windows/Android 兼容性、
  Wintun 空包/短 ring、Android fd CLOEXEC）和 P59（发布后回归 + v0.5 规划）
  条目；`[0.4.0]` 已包含 P58（`make dist` AAR 检查修复）与 0.4.0 发布内容。
  本轮补 P61 回归条目，不改动历史段落。
- 新增 [`docs/known-issues.md`](../known-issues.md)：把 W7/A9/A10、macOS
  utun、追踪落盘、队列预算、DRR 近似公平、AAR 可复现性和版本序列等限制
  汇总为 `KI-01`…`KI-14`，并给出关闭规则和复跑入口。
- [`docs/RELEASE.md`](../RELEASE.md) §5 的 Known limitations 增加指向该清单
  的链接，保留 0.4.0 原始表述。

## 7. 结论

- P58、P59、P60 合入后，0.4.0 基线的构建、vet、gofmt、全量测试、契约测试
  与版本一致性**没有回归**：24 个包全 `ok`，契约 115/115 PASS（本轮后
  116/116），`verify-version` 0 failed。
- Windows 构建机 PASS（W0–W6/W8，Wine/W5 SKIP，W7 `BLOCKED`）；Android
  构建机 `PASS_WITH_BLOCKED`（A1/A2 PASS，A5/A8 SKIP，A10 `BLOCKED`，
  A9 `NOT RUN`）。目标设备项没有被升级。
- 本轮不修改引擎、队列、整形、CLI flag、控制面或版本号；发布物仍以 P58 的
  `dist/` 核对结果为准，AAR/APK 不在本轮重打。
- 原始日志与机器报告只保存在 `/tmp/opencode/p61/`（不提交）：
  `full-test.log`、`contract.log`、`verify-version.log`、
  `windows-smoke.md`、`windows-smoke.json`、`platform-smoke.md`、
  `platform-smoke.json`。
