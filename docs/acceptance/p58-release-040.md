# tun-cake 0.4.0 正式发布核对（P58）

> 日期：2026-12-13 · 分支 `p58-release-040` · 基线提交 `082203b` · 版本 `0.4.0`
> 入口：`scripts/verify-release-version.sh --dir <dist>`、
> `scripts/acceptance-windows.sh`、`scripts/verify-release-artifacts.sh`
> 结果：**PASS（构建机 + 打包）**；W7 `BLOCKED`、A9 `NOT RUN`、A10 `BLOCKED`

本记录回答 0.4.0 正式发布前的三个问题：版本号是否处处一致、CHANGELOG 是否
包含同一版本、构建产物是否报告同一版本。设备项结论没有升级：构建机交叉
编译、PE/zip 检查和 Host 测试都不等于真实 Wintun/arm64 真机 PASS。

## 1. 三处版本一致

| 位置 | 期望 | 实际 | 结果 |
|---|---|---|---|
| `cmd/tun-cake/main.go` | `0.4.0` | `var version = "0.4.0"` | PASS |
| `mobile/tuncake/tuncake.go` | `0.4.0` | `const Version = "0.4.0"` | PASS |
| `android/app/build.gradle.kts` | `0.4.0` / `versionCode=7` | `versionName = "0.4.0"`、`versionCode = 7` | PASS |
| `CHANGELOG.md` | `## [0.4.0] - 2026-12-13` | 标题与日期存在 | PASS |
| `docs/release-notes/0.4.0.md` + 索引 | 文件、索引行、当前版本 | 文件与索引行存在，索引写 `当前代码版本仍是 **0.4.0**` | PASS |
| README / `docs/RELEASE.md` | 链接 `release-notes/0.4.0.md` | 均指向 0.4.0 notes | PASS |
| `release-manifest.txt` | `version=0.4.0` | 与构建版本一致 | PASS |
| 打包后 `bin/tun-cake -version` | `0.4.0` | 输出 `0.4.0` | PASS |
| Windows `tun-cake.exe` | 内嵌 `0.4.0` | PE32+ amd64，版本 `0.4.0` | PASS |
| Android AAR / demo APK | arm64 ABI、`versionName=0.4.0` / `versionCode=7` | AAR 含 `classes.jar` + `libgojni.so`；APK 与源码一致 | PASS |

复现：

```bash
scripts/verify-release-version.sh --dir /tmp/opencode/p58-dist
```

脚本逐项输出 `PASS/FAIL`；任何源码、CHANGELOG、notes 或产物版本漂移都会
以非零退出码失败。产物布局、SHA-256、PE/Mach-O/ABI 由
`scripts/verify-release-artifacts.sh` 独立复核，两者职责分开。

## 2. 发布产物独立复核

`make dist VERSION=0.4.0` 生成下列归档；随后执行
`sha256sum -c SHA256SUMS` 与
`scripts/verify-release-artifacts.sh --version 0.4.0 --strict`：

| 产物 | 复核点 | 结果 |
|---|---|---|
| `tun-cake-0.4.0-linux-amd64.tar.gz` | tar 布局、ELF、`-version=0.4.0`、SHA-256 | PASS |
| `tun-cake-0.4.0-linux-arm64.tar.gz` | tar 布局、ELF aarch64、SHA-256 | PASS |
| `tun-cake-0.4.0-darwin-amd64.tar.gz` | Mach-O amd64、成员、SHA-256 | PASS |
| `tun-cake-0.4.0-darwin-arm64.tar.gz` | Mach-O arm64、成员、SHA-256 | PASS |
| `tun-cake-0.4.0-windows-amd64.zip` | PE32+、双 exe、`WINDOWS.txt`、无 `wintun.dll`、内嵌 0.4.0 | PASS |
| `tun-cake-0.4.0-android-arm64.aar` | `classes.jar`、`jni/arm64-v8a/libgojni.so` | PASS |
| `SHA256SUMS` | 6 个归档全部匹配 | PASS |
| `release-manifest.txt` | `version=0.4.0`、artifact 列表与 SHA | PASS |

具体字节数与 SHA-256 由 `dist/artifact-verify-report.{md,json}` 和
`release-manifest.txt` 保存，不在本页钉死：归档内嵌 `docs/`，本记录提交后
摘要会变化，最终 tag 产物必须重新生成并复核。

## 3. Windows 冒烟逐项状态

入口：`scripts/acceptance-windows.sh`（复用 `scripts/smoke-windows-build.sh
--release`）。记录写入 [`../acceptance-windows.md`](../acceptance-windows.md)
（结果 `PASS_WITH_BLOCKED`），原始 JSON 在 `dist/windows-smoke-report.json`。

| ID | 检查 | 本轮状态 | 证据 / 说明 |
|---|---|---|---|
| W0 | 构建工具与 Wine 探测 | **PASS** | `go version go1.23.1 linux/amd64`；`wines=no` |
| W1 | Wintun 源文件选择 + `windows/amd64` build/vet | **PASS（交叉编译）** | `open_windows.go` + `system_windows.go` 被选中，`wintun` linked；build/vet 退出码 0 |
| W2 | Windows 测试二进制编译 | **PASS（交叉编译）** | 23 个 `windows/amd64` 测试二进制 |
| W3 | Windows 原生测试 | **CI / 主机 PASS / Wine SKIP** | 本机 `host-tests` 通过；原生执行由 `windows-latest` 覆盖；本机无 Wine |
| W4 | `tun-cake.exe` / `tunbench.exe` PE | **PASS（打包）** | 两个 PE32+ amd64；daemon 嵌入 0.4.0 |
| W5 | Windows zip 布局与摘要 | **PASS（打包）** | 双 exe + `WINDOWS.txt`，无 `wintun.dll`；独立 verifier PASS |
| W6 | Wintun pin + fake-ring 数据路径 | **PASS（主机）** | `wintun-module` pin 校验通过；`internal/tunio` 主机用例通过 |
| W7 | 真实 Wintun 适配器包转发 | **BLOCKED** | 需要 Windows 10/11、管理员 PowerShell、匹配架构 `wintun.dll`；入口 `scripts/e2e-windows.ps1` |
| W8 | Windows 文档与 PowerShell 脚本 | **PASS** | `smoke-windows.ps1` / `e2e-windows.ps1` 参数与断言静态检查通过；zip 内 `WINDOWS.txt` |

本机可执行的 W0–W6/W8 已全部复跑；W3 的原生 Windows 执行仍由 CI 覆盖，
Wine 缺失只记 `SKIP`。W7 没有任何伪造的 PASS，解除条件与 Evidence 模板保持
在 [`../platform-smoke.md`](../platform-smoke.md) §3.3。

## 4. 代码质量与契约

```text
gofmt -l .                         # 无输出
bash -n scripts/*.sh               # PASS
go build ./...                     # PASS
go vet ./...                       # PASS
go test -count=1 ./...             # PASS（0 FAIL）
```

`TestP58ReleaseVerificationContract` 固定版本核对脚本、本记录与 Windows
状态词汇；`TestP56PlatformClosureContract` /
`TestP56WinAndroidAcceptance` / `TestVersionReferencesAgree` 继续约束矩阵、
验收记录和版本引用。

打包过程中发现并修复一处发布工程缺陷：`scripts/release.sh` 的 Android
AAR 检查原为 `unzip -l | grep -q classes.jar`，在 `set -o pipefail` 下
`grep -q` 命中后提前退出会让 `unzip` 收到 `SIGPIPE`，偶发返回 141 并误报
“AAR has no classes.jar”。现在改为读取完整 listing 再判断，0.4.0 的重复
打包运行结果稳定。

## 5. 结论与未覆盖项

0.4.0 的源码、CHANGELOG 与构建产物三处版本一致，构建机与打包门禁通过。
本轮**没有**执行真实 Windows Wintun 转发（W7）、Android arm64 真机（A10）
或 Android 性能/Doze（A9）；这些项继续保持 `BLOCKED` / `BLOCKED` /
`NOT RUN`，只有目标机执行并回填 Evidence 后才能改为 PASS。
