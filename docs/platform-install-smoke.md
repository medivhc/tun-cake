# Windows / Android 安装冒烟清单（P41 契约 · P56 复核）

> 日期：2026-12-19 · 分支 `p79-next` · 基线 `origin/main` `2f58f0c`
> 版本：`0.5.0`（Android `versionCode=8`；§0 是本轮版本对齐。§3.5/§3.6 与
> §4.5/§4.6 是 0.4.0 历史构建机证据，§3.2/§4.2 保留 0.3.0 历史实测，
> 均不改写；§3.1/§4.1 仍是 0.4.0 历史检查清单，0.5.0 产物需在 clean
> release-cut 上重跑）
> 关联：[Issue #10 W-30 Windows/wintun](https://github.com/medivhc/tun-cake/issues/10)、
> [Issue #11 W-31 Android VpnService fd](https://github.com/medivhc/tun-cake/issues/11)
>
> 统一安装/升级/回滚步骤见 [`install.md`](install.md)；关闭判据与剩余阻塞见
> [`platform-closure.md`](platform-closure.md)。
>
> 用途：验证**从发布产物安装** Windows/Android 版本，而不是重复构建/数据面
> 冒烟。构建、交叉编译和数据面证据仍在
> [`platform-smoke.md`](platform-smoke.md)；本页只回答“拿到当前版本产物后能否
> 完成安装、启动、升级和回滚”。逐行台账见
> [`acceptance/platform-coverage-ledger.md`](acceptance/platform-coverage-ledger.md)
> §4。
>
> 本页由 `tests/contract/platform_install_smoke_contract_test.go` 固定结构、
> 状态词和引用资产；任何一项安装步骤被删除或指向不存在的脚本都会让契约失败。

## 0. 0.5.0 版本对齐（P79）

| 项 | 值 |
|---|---|
| 当前代码版本 | `0.5.0`（`cmd/tun-cake/main.go`、`mobile/tuncake`、Android `versionName`） |
| Android `versionCode` | `versionCode=8`（0.4.0 为 7，0.3.0 为 6） |
| 0.5.0 安装证据 | P79 只做文档/版本/迁移对齐；0.5.0 构建机产物与目标机安装/升级/回滚为 `NOT RUN` / `BLOCKED`，需在 clean release-cut 上按 §3/§4 重跑 |
| 0.4.0 历史证据 | §3.5/§3.6 与 §4.5/§4.6 保留 0.4.0 构建机数字，§3.1/§4.1 保留 0.4.0 检查清单，不改写历史 |
| 0.3.0 历史证据 | §3.2/§4.2 保留 0.3.0 的 zip/AAR/APK 实测数字，避免改写历史 |

本页的结构、状态词和版本证据由
`tests/contract/platform_install_smoke_contract_test.go` 固定；0.5.0 的
`versionName`/`versionCode` 必须与 `cmd/tun-cake/main.go` 和
`android/app/build.gradle.kts` 同步。升级步骤与回滚细节见
[`migration-0.5.0.md`](migration-0.5.0.md) 与
[`release-notes/0.5.0.md`](release-notes/0.5.0.md)。

## 1. 状态口径

| 标记 | 含义 |
|---|---|
| **PASS（构建机）** | 在当前 Linux 构建机上实际执行并通过；不涉及目标平台运行 |
| **PASS（打包）** | 产物已生成，并通过内容/PE/版本/SHA-256 等静态检查 |
| **PASS（模拟器）** | 在 x86_64 Android AVD 上实际安装并执行安装/启动路径；不覆盖 arm64 真机与授权弹窗 |
| **CI** | 仓库 workflow 覆盖，本轮未在本机等待结果 |
| **NOT RUN** | 需要 Windows 或 Android 目标环境，本轮未执行 |
| **BLOCKED** | 当前环境缺少必要设备/驱动/权限，无法执行；已注明解除条件 |
| **N/A** | 不属于安装冒烟范围（例如真实数据面性能） |

原则：安装冒烟通过不等于数据面验收通过。Windows 真实转发仍以
`scripts/e2e-windows.ps1` 为准，Android 真实隧道仍以
`scripts/e2e-android.sh` 为准；本页只把“能否装上并启动”变成可核对的门禁。

## 2. 总览

> 下表保留 **0.4.0** 发布轮的安装总览；0.5.0 的版本与坐标见 §0。0.5.0
> 产物在 clean release-cut 重跑后按同样状态词回填，未重跑项视为
> `NOT RUN`，不得沿用 0.4.0 的 PASS。

| # | 平台 | 安装检查项 | 状态 | 证据 / 解除条件 |
|---|---|---|---|---|
| W-I1 | Windows | 发布 zip 可下载且 SHA-256 匹配 | **PASS（打包）** | `tun-cake-0.4.0-windows-amd64.zip` 4,215,490 B；`SHA256SUMS` 校验通过 |
| W-I2 | Windows | zip 布局含 `bin/`、`docs/`、`scripts/`、`WINDOWS.txt` | **PASS（打包）** | `scripts/release.sh` 布局检查；两个 exe 为 PE32+ amd64 |
| W-I3 | Windows | `WINDOWS.txt` 说明 `wintun.dll` 放置与提权 | **PASS（打包）** | zip 内 `WINDOWS.txt`；与 `docs/PLATFORMS.md` §9.1 一致 |
| W-I4 | Windows | `tun-cake.exe -version` 报告 0.4.0 | **PASS（打包）** | PE 嵌入版本 `0.4.0`；目标机仍应执行 `-version` |
| W-I5 | Windows | 无驱动 smoke（`scripts/smoke-windows.ps1`） | **BLOCKED** | 需要 Windows 10/11 主机；脚本已随 zip 发布 |
| W-I6 | Windows | 管理员启动并创建 Wintun 适配器 | **BLOCKED** | 需要管理员权限和匹配的 `wintun.dll` |
| W-I7 | Windows | `/status`、`/metrics` 与 `tun_cake_build_info` 可读 | **BLOCKED** | 依赖 W-I6；解除后按 §3.3 执行 |
| W-I8 | Windows | 0.3.0 → 0.4.0 升级与回滚 | **BLOCKED** | 需要一台已安装 0.3.0 的 Windows 主机 |
| A-I1 | Android | AAR 生成且版本/ABI 正确 | **PASS（打包）** | 4,393,777 B；`classes.jar` + arm64/x86_64 两个 `libgojni.so` |
| A-I2 | Android | demo APK 的 `versionName`/`versionCode` | **PASS（打包）** | `versionName=0.4.0`、`versionCode=7`、`native-code=arm64-v8a,x86_64` |
| A-I3 | Android | `adb install -r` 安装成功 | **PASS（模拟器）** | x86_64 AVD 安装成功；arm64 真机仍需回填 |
| A-I4 | Android | 首次启动的 VPN 授权流程 | **BLOCKED** | 模拟器用 app-op 授权；`VpnService.prepare()` 弹窗只能人工确认 |
| A-I5 | Android | Start → 隧道 → Traffic → Stop | **PASS（模拟器）** | 判据见 `scripts/e2e-android.sh`；x86_64 AVD 全阶段 PASS |
| A-I6 | Android | 0.3.0 → 0.4.0 升级（versionCode 6 → 7） | **BLOCKED** | 需要已安装 0.3.0 的 arm64 设备 |
| A-I7 | Android | 0.4.0 → 0.3.0 回滚（`adb install -d`） | **BLOCKED** | 需要目标设备；文档步骤见 §4.4 |
| A-I8 | Android | 卸载/清数据后重新授权 | **BLOCKED** | 需要目标设备；用于验证 VPN 状态清理 |
| A-I9 | Android | 模拟器一键复跑安装关键路径 | **PASS（模拟器）** | `scripts/e2e-android-emulator.sh`；报告 `dist/android-emulator-report.md` |

## 3. Windows 安装冒烟（issue #10）

### 3.1 检查清单

> 本节是 **0.4.0** 历史检查清单；0.5.0 只需把 `0.4.0` 替换为 `0.5.0`
> 并在 clean release-cut 上重跑，状态不得直接继承。

| 步骤 | 检查 | 命令 / 入口 | 状态 | 证据/说明 |
|---|---|---|---|---|
| 1. 校验下载 | `SHA256SUMS` 与 zip 匹配 | `certutil -hashfile tun-cake-0.4.0-windows-amd64.zip SHA256` | **BLOCKED** | 目标机执行；构建机已记录 zip SHA-256 |
| 2. 解压布局 | `bin/tun-cake.exe`、`bin/tunbench.exe`、`docs/`、`scripts/` 存在 | `Expand-Archive` | **PASS（打包）** | 布局由 `scripts/release.sh` 断言 |
| 3. 放置 DLL | 同架构 `wintun.dll` 与 exe 同目录 | `Copy-Item .\wintun.dll .\bin\wintun.dll` | **BLOCKED** | 需要从 wintun.net 下载 amd64 DLL |
| 4. 版本检查 | `-version` 输出 `0.4.0` | `.\bin\tun-cake.exe -version` | **PASS（打包）** | PE 资源已嵌入 0.4.0 |
| 5. 无驱动 smoke | 构建/测试/缺 DLL 提示 | `powershell -ExecutionPolicy Bypass -File scripts\smoke-windows.ps1` | **BLOCKED** | 需要 Windows 主机；脚本随 zip 发布 |
| 6. 提权启动 | 创建/复用 Wintun 适配器 | `bin\tun-cake.exe -run -tun tun-cake0 -mtu 1500 -rate 1000000000` | **BLOCKED** | 需要管理员 PowerShell |
| 7. 控制面 | `/status`、`/metrics` 可读且版本为 0.4.0 | `Invoke-RestMethod http://127.0.0.1:9090/status` | **BLOCKED** | 依赖步骤 6 |
| 8. 停止清理 | 停止 daemon 后无残留进程 | `Stop-Process -Name tun-cake` | **BLOCKED** | 依赖步骤 6；适配器清理见 PLATFORMS §9.1.4 |
| 9. 升级/回滚 | 0.3.0 ↔ 0.4.0 替换 exe 后仍可启动 | 替换 `bin\tun-cake.exe` 后重跑步骤 4–7 | **BLOCKED** | 需要已安装 0.3.0 的 Windows 主机 |
| 10. 真实转发 | `e2e-windows.ps1` 通过 | `.\scripts\e2e-windows.ps1 -TunCakeExe .\bin\tun-cake.exe -WintunDll .\wintun.dll` | **BLOCKED** | 这是数据面验收，不是安装门禁；解除条件同 W-I6 |

### 3.2 0.3.0 本轮证据

`scripts/smoke-windows-build.sh` 在 Linux 构建机上的结果：

```text
win-smoke: version 0.3.0, target windows/amd64, packaging=1
win-smoke: PASS platform-sources   selected open_windows.go + system_windows.go, wintun linked
win-smoke: PASS wintun-module      golang.zx2c4.com/wintun v0.0.0-20211104114900-415007cec224 pinned
win-smoke: PASS cross-build        go build ./... (windows/amd64) ok
win-smoke: PASS cross-vet          go vet ./... (windows/amd64) ok
win-smoke: PASS test-compile       compiled 23 windows/amd64 test binaries
win-smoke: PASS host-tests         host fake-ring + clock + contract tests ok
win-smoke: PASS windows-scripts    smoke-windows.ps1 + e2e-windows.ps1 flags/tokens present
win-smoke: PASS daemon-pe          PE32+ amd64, version 0.3.0 embedded
win-smoke: PASS tunbench-pe        PE32+ amd64
win-smoke: PASS package            scripts/release.sh built tun-cake-0.3.0-windows-amd64.zip
win-smoke: PASS package-zip        zip layout ok, both exe PE32+ amd64, WINDOWS.txt notes DLL/elevation
win-smoke: BLOCKED real-wintun     needs Windows 10/11 + administrator + matching wintun.dll
```

| 字段 | 值 |
|---|---|
| 文件 | `dist/windows-smoke/tun-cake-0.3.0-windows-amd64.zip` |
| 大小 | 4,046,546 B |
| SHA-256 | `259964d7d624c535c3c211eb926a95bbc4d357725154864a9746b11a9f7fc37d` |
| manifest | `version=0.3.0`、`commit=71608d7ddd4d+dirty`、`go=go1.23.1` |
| 机器报告 | `dist/windows-smoke-report.md` + `dist/windows-smoke-report.json` |
| `wintun.dll` | 不在 zip 内；按 `WINDOWS.txt` 由操作者放入同架构 DLL |

### 3.3 目标机执行步骤

```powershell
Expand-Archive .\tun-cake-0.4.0-windows-amd64.zip -DestinationPath .
Copy-Item .\wintun.dll .\tun-cake-0.4.0-windows-amd64\bin\wintun.dll

# 无驱动 smoke（普通 PowerShell 即可）
powershell -ExecutionPolicy Bypass -File `
  .\tun-cake-0.4.0-windows-amd64\scripts\smoke-windows.ps1

# 提权 PowerShell
cd .\tun-cake-0.4.0-windows-amd64
.\bin\tun-cake.exe -version
.\bin\tun-cake.exe -run -tun tun-cake0 -mtu 1500 -rate 1000000000
Invoke-RestMethod http://127.0.0.1:9090/status
```

通过判据：`-version` 精确输出 `0.4.0`；`/status` 的 `version` 与之一致；
`smoke-windows.ps1` 退出码 0；启动日志出现 Wintun 适配器名和 `running=true`。

### 3.4 Evidence 模板

```text
Windows install smoke — tun-cake 0.4.0
Host: Windows <version> <arch>; user: <name>; elevated: yes/no
Artifact: tun-cake-0.4.0-windows-amd64.zip; SHA-256: <hash>
DLL: wintun.dll <version/arch>; path: <path>
-version: <output>
smoke-windows.ps1: PASS/FAIL <tail>
-start: adapter=<name> running=<bool> mtu=<n>
/status: version=<v>; /metrics: tun_cake_build_info{version="0.4.0"}
Upgrade/rollback: <commands and result>
Blockers: <none / exact missing item>
```

### 3.5 0.4.0 本轮证据

`tc-next-platform` 在 `origin/main` `d3abb86` 上复跑
`scripts/acceptance-windows.sh`，结果 `PASS_WITH_BLOCKED`（W0–W6/W8 PASS，
W7 `BLOCKED`，Wine `SKIP`）：

```text
win-smoke: PASS host-tests         host fake-ring + clock + contract tests ok
win-smoke: PASS daemon-pe          PE32+ amd64, version 0.4.0 embedded
win-smoke: PASS package            scripts/release.sh built tun-cake-0.4.0-windows-amd64.zip
win-smoke: PASS package-zip        zip layout ok, both exe PE32+ amd64, WINDOWS.txt notes DLL/elevation
win-smoke: BLOCKED real-wintun     needs Windows 10/11 + administrator + matching wintun.dll
```

| 字段 | 值 |
|---|---|
| 文件 | `dist/windows-smoke/tun-cake-0.4.0-windows-amd64.zip` |
| 大小 | 4,215,490 B |
| SHA-256 | `f479af39d4e5a6fffa3ddefb40cd9ce8ecb2c3404c4131151b502c9edcc81c28` |
| manifest | `version=0.4.0`、`commit=d3abb86eb675+dirty`、`go=go1.23.1` |
| 机器报告 | `dist/acceptance-windows-smoke.md` + `.json` |
| 目标机项 | W-I5–W-I8 仍为 `BLOCKED`；需要 Windows 10/11 + `wintun.dll` + 管理员 |

0.3.0 的历史证据保留在 §3.2，数字不覆盖；0.4.0 的版本对齐以本节为准。
zip 内含 `docs/`，后续文档改动会改变重新打包后的大小与 SHA-256；以
`dist/windows-smoke/release-manifest.txt` 为准。

### 3.6 0.4.0 P70 复跑证据

`p70-platform-closure` 在 `origin/main` `d09da8e` 上复跑
`scripts/acceptance-windows.sh`，结果仍为 `PASS_WITH_BLOCKED`（W0–W6/W8
PASS、W7 `BLOCKED`、Wine `SKIP`，23 个 `windows/amd64` 测试二进制）：

| 字段 | 值 |
|---|---|
| 文件 | `dist/windows-smoke/tun-cake-0.4.0-windows-amd64.zip` |
| 大小 | 4,225,500 B |
| SHA-256 | `f65b28d082282180c9cfee292030d142fa39a48609bd20d1f19770fc80368cfd` |
| manifest | `version=0.4.0`、`commit=d09da8e7140d`、`go=go1.23.1` |
| 目标机项 | W-I5–W-I8 仍为 `BLOCKED`；需要 Windows 10/11 + `wintun.dll` + 管理员 |

GitHub issue #10 已关闭（`completed`，2026-12-12），但本节不把 W-I5–W-I8 或
W7 写成 PASS；完整记录见
[`acceptance/p70-platform-closure.md`](acceptance/p70-platform-closure.md)。

## 4. Android 安装冒烟（issue #11）

### 4.1 检查清单

> 本节是 **0.4.0** 历史检查清单；0.5.0 的 `versionCode` 从 7 变为 8，
> 需在 clean release-cut 上重跑并回填新数字。

| 步骤 | 检查 | 命令 / 入口 | 状态 | 证据/说明 |
|---|---|---|---|---|
| 1. 构建 AAR | `scripts/build-android-aar.sh` 产出 arm64+amd64 AAR | `ANDROID_TARGETS=android/arm64,android/amd64 scripts/build-android-aar.sh` | **PASS（打包）** | 4,393,777 B；含 `classes.jar` 与两个 ABI 的 `libgojni.so` |
| 2. 构建 APK | demo `assembleDebug` 成功 | `(cd android && ./gradlew :app:assembleDebug)` | **PASS（打包）** | 12,576,385 B；`versionName=0.4.0`、`versionCode=7`；`arm64-v8a`+`x86_64` |
| 3. 设备可见 | 至少一台 ABI 匹配的设备 | `adb devices -l` | **PASS（模拟器）** | `adb devices` 可见 `emulator-5554`（x86_64）；arm64 设备仍缺 |
| 4. 安装 | `adb install -r` 成功 | `adb install -r android/app/build/outputs/apk/debug/app-debug.apk` | **PASS（模拟器）** | 通用 APK 在 x86_64 AVD 安装成功 |
| 5. 首次授权 | VPN consent 对话框确认 | `VpnService.prepare()`（App 首次 Start） | **BLOCKED** | 模拟器用 `appops set ... ACTIVATE_VPN allow` 绕过；弹窗仍需人工确认 |
| 6. 启动/隧道 | 日志出现 `started engine` / `tunnel ready` | `scripts/e2e-android.sh` | **PASS（模拟器）** | `started engine around fd=110`、`tunnel ready ... running=true` |
| 7. 转发/停止 | Traffic `forwarded=true`，Stop 后 `running=false` | `scripts/e2e-android.sh` | **PASS（模拟器）** | `traffic_packets=1998`、`reconnect_traffic_packets=3992`；`stopped engine running=false` |
| 8. 升级 | 0.3.0 → 0.4.0 正常覆盖安装 | `adb install -r app-debug.apk` | **BLOCKED** | 需要已装 0.3.0 的设备；versionCode 6 → 7 |
| 9. 回滚 | 0.4.0 → 0.3.0 允许降级安装 | `adb install -d <0.3.0-apk>` | **BLOCKED** | 需要目标设备；降级后重新授权 VPN |
| 10. 清理 | 卸载/清数据后状态不残留 | `adb uninstall com.medivhc.tuncake.demo` | **BLOCKED** | 需要目标设备；确认下次启动重新弹授权 |

### 4.2 0.3.0 本轮证据

Android `arm64` 交叉编译、双 ABI 产物与 x86_64 模拟器安装关键路径在
当前 Linux 构建机通过：

```text
GOOS=android GOARCH=arm64 go build ./...        # PASS
GOOS=android GOARCH=arm64 go vet ./...          # PASS
GOOS=android GOARCH=arm64 go test -exec=true    # 24 packages compiled
ANDROID_TARGETS=android/arm64,android/amd64 \
  scripts/build-android-aar.sh                  # PASS（双 ABI）
(cd android && ./gradlew :app:assembleDebug)    # BUILD SUCCESSFUL
scripts/e2e-android-emulator.sh                 # PASS（8 阶段）
```

| 产物 | 大小 | SHA-256 | 关键字段 |
|---|---|---|---|
| `android/app/libs/tuncake.aar` | 4,379,914 B | `80749844cb45021656c4b668a43e2d69f1cfc11fbe2dda5af02231f6d8e3cf72` | `classes.jar` 10,102 B；arm64 `libgojni.so` 3,845,320 B + x86_64 3,916,536 B |
| `android/app/build/outputs/apk/debug/app-debug.apk` | 8,587,153 B | `851129db5988695137dbb23ac4f968d1c8cbc60ee89ade9d3ba72f129a638e39` | `versionName=0.3.0`、`versionCode=6`、`arm64-v8a`+`x86_64` |

模拟器安装/启动路径（Google ATD x86_64 / Android 15 / SDK 35）：

```text
==> installing android/app/build/outputs/apk/debug/app-debug.apk
==> best-effort VPN appop grant
PASS start: started engine around fd=110
PASS tunnel: tunnel ready ... running=true mtu=1500
PASS traffic: traffic probe complete ... packets=3980 ... forwarded=true
PASS stop: stopped engine running=false
e2e-android: PASS model=Google ATD built for x86_64 android=15 sdk=35
```

该 PASS 覆盖“能装上并启动”，包括通用 APK 的 x86_64 安装、app-op 授权、
VpnService fd、引擎收发与停止；**不**覆盖人工授权弹窗、arm64 真机升级/
回滚（A-I6/A-I7）和 Doze 行为。

### 4.3 目标机执行步骤

```bash
export ANDROID_HOME=/home/appen/android-sdk
export ANDROID_NDK_HOME=/home/appen/android-sdk/ndk/29.0.14206865
export ANDROID_SERIAL=<adb-serial>

adb devices -l
adb install -r android/app/build/outputs/apk/debug/app-debug.apk
adb shell dumpsys package com.medivhc.tuncake.demo | grep -E 'versionCode|versionName'

# 首次 Start 时在设备上确认 VPN 授权，然后：
scripts/e2e-android.sh --skip-build --skip-install
```

通过判据：`scripts/e2e-android.sh` 退出码 0，最后输出
`e2e-android: PASS model=... sdk=...`，且 logcat 依次出现
`started engine` → `tunnel ready` → `traffic probe complete ... forwarded=true`
→ `stopped engine running=false`。完整判据见
[`acceptance/android-e2e.md`](acceptance/android-e2e.md)。

### 4.4 升级、回滚与清理

```bash
# 升级（0.3.0 → 0.4.0）
adb install -r android/app/build/outputs/apk/debug/app-debug.apk   # versionCode 6 → 7

# 回滚（0.4.0 → 0.3.0）；-d 允许较低 versionCode
adb install -d <0.3.0-apk>
# 或彻底卸载后重装
adb uninstall com.medivhc.tuncake.demo
adb install <0.3.0-apk>
```

降级或重装后 VPN 授权会失效，下一次 Start 必须重新确认。Evidence 至少记录
`adb devices -l`、安装命令输出、`dumpsys package` 的版本字段、脚本结果和
降级后的授权状态。

### 4.5 0.4.0 本轮证据

`tc-next-platform` 在 `origin/main` `d3abb86` 上复跑
`scripts/acceptance-android.sh --emulator`，结果 `PASS_WITH_BLOCKED`：

```text
platform-smoke: PASS android-cross-build   ok
platform-smoke: PASS android-cross-vet     ok
platform-smoke: PASS android-test-compile  ok
platform-smoke: PASS android-aar           4393821 bytes; 7 entries
platform-smoke: PASS android-emulator      8 阶段 PASS
platform-smoke: BLOCKED android-real-device no ANDROID_SERIAL/--android-serial
```

| 产物 | 大小 | SHA-256 | 关键字段 |
|---|---|---|---|
| `android/app/libs/tuncake.aar` | 4,393,777 B | `eb902c6ec8b6026461e3c3539e2644a939c12439101ea038a17369b64c237840` | 7 条目；`classes.jar` + `jni/arm64-v8a/libgojni.so` + `jni/x86_64/libgojni.so` |
| `android/app/build/outputs/apk/debug/app-debug.apk` | 12,576,385 B | `f1177dcf44a4bbdb3ae1ddc8160be385f3f4442e355e4c25269ce4df8deac2dd` | `versionName=0.4.0`、`versionCode=7`、`arm64-v8a`+`x86_64` |

`aapt2 dump badging` 关键行：

```text
package: name='com.medivhc.tuncake.demo' versionCode='7' versionName='0.4.0'
native-code: 'arm64-v8a' 'x86_64'
```

模拟器关键路径（Google ATD x86_64 / Android 15 / SDK 35，`ci35` AVD）：

```text
PASS start: started engine around fd=110
PASS tunnel: tunnel ready ... running=true mtu=1500
PASS traffic: traffic probe complete ... packets=1998 ... forwarded=true
PASS disconnect: disconnected engine running=true
PASS reconnect: reconnected engine around fd=115
PASS reconnect traffic: ... packets=3992 ... forwarded=true
PASS rebuild: rebuilt engine around fd=121
PASS stop: stopped engine running=false
e2e-android: PASS model=Google ATD built for x86_64 android=15 sdk=35
```

该 PASS 覆盖“能装上并启动”，包括通用 APK 的 x86_64 安装、app-op 授权、
VpnService fd、断流/重连/重建与停止；**不**覆盖人工授权弹窗、arm64 真机
升级/回滚（A-I6/A-I7）和 Doze 行为。A-I4、A-I6–A-I8 仍为 `BLOCKED`。

### 4.6 0.4.0 P70 复跑证据

`p70-platform-closure` 在 `origin/main` `d09da8e` 上复跑
`scripts/acceptance-android.sh --emulator`，结果 `PASS_WITH_BLOCKED`：

```text
platform-smoke: PASS android-cross-build   ok
platform-smoke: PASS android-cross-vet     ok
platform-smoke: PASS android-test-compile  ok
platform-smoke: PASS android-aar           4393441 bytes; 7 entries
platform-smoke: PASS android-emulator      8 阶段 PASS
platform-smoke: BLOCKED android-real-device no ANDROID_SERIAL/--android-serial
```

| 产物 | 大小 | SHA-256 | 关键字段 |
|---|---|---|---|
| `android/app/libs/tuncake.aar` | 4,393,360 B（脚本同轮测得 4,393,441 B，差异来自 gomobile zip 时间戳） | `58f5e3d5cb4064e62317a52c50590c74664a411b82b11ddc7988b882278c742f` | 7 条目；`classes.jar` + `arm64-v8a`/`x86_64` `libgojni.so` |
| `android/app/build/outputs/apk/debug/app-debug.apk` | 8,623,457 B | `caca90a371575e3d8e9a9a28a3a6f65ab1c65467660f5f6445b514b8b424b405` | `versionName=0.4.0`、`versionCode=7`、`arm64-v8a`+`x86_64` |

模拟器关键路径（Google ATD x86_64 / Android 15 / SDK 35，`ci35` AVD）：

```text
PASS start: started engine around fd=110
PASS tunnel: tunnel ready ... running=true mtu=1500
PASS traffic: ... packets=1998 ... forwarded=true
PASS disconnect: disconnected engine running=true
PASS reconnect: reconnected engine around fd=110
PASS reconnect traffic: ... packets=1998 ... forwarded=true
PASS rebuild: rebuilt engine around fd=119
PASS stop: stopped engine running=false
e2e-android: PASS model=Google ATD built for x86_64 android=15 sdk=35 traffic_packets=1998 reconnect_traffic_packets=1998
```

GitHub issue #11 已关闭（`completed`，2026-12-12），但 A-I4、A-I6–A-I8、
A9 与 A10 仍为 `BLOCKED`/`NOT RUN`；本节只刷新 x86_64 模拟器证据。完整记录
见 [`acceptance/p70-platform-closure.md`](acceptance/p70-platform-closure.md)。

## 5. 安装冒烟与发布门禁

- 发布前运行 [`platform-smoke.md`](platform-smoke.md) 的本机可验证项和本页
  §3.2/§4.2 的产物检查；目标机项必须显式记录 `BLOCKED` 或补上真实证据。
- `scripts/release-checklist.sh` 负责版本一致性、tarball/SHA256/manifest 和
  `vendor-pin`；它不能替代本页的目标机安装步骤。
- tag 只应在 `main` 合入后创建；安装冒烟未完成的平台不得在 release notes
  中写成“已验收”。当前迁移说明见
  [`migration-0.5.0.md`](migration-0.5.0.md)（历史版本排序仍见
  [`migration-0.3.0.md`](migration-0.3.0.md)）。

## 6. 本轮环境

| 项 | 值 |
|---|---|
| 主机 | Linux 5.15.0-139-generic x86_64 |
| Go | `go1.23.1 linux/amd64` |
| JDK | OpenJDK 17.0.15 |
| Android SDK | `/home/appen/android-sdk`（build-tools 35.0.0） |
| Android NDK | `/home/appen/android-sdk/ndk/29.0.14206865` |
| adb | `/home/appen/android-sdk/platform-tools/adb`；`adb devices` 可见 `emulator-5554`（Google ATD x86_64，Android 15 / SDK 35） |
| 模拟器 | `~/.android/avd/ci35.avd`（x86_64，`/dev/kvm` 可用）；`scripts/e2e-android-emulator.sh` 一键启动/复用 |
| 缺失 | Windows 主机、Wine、PowerShell、`wintun.dll`、管理员权限、arm64 设备/模拟器 |

## 7. 相关文档

- [`acceptance/platform-coverage-ledger.md`](acceptance/platform-coverage-ledger.md)
  — 19 项 canonical、23 个场景与 W-I/A-I 安装行的逐行台账。
- [`platform-smoke.md`](platform-smoke.md) — 构建、交叉编译和数据面冒烟。
- [`PLATFORMS.md`](PLATFORMS.md) §9 — Windows 安装、DLL、提权、清理。
- [`acceptance/platform-acceptance.md`](acceptance/platform-acceptance.md) —
  Windows/Android Evidence 模板。
- [`acceptance/android-e2e.md`](acceptance/android-e2e.md) — 真机 E2E 判据。
- [`release-notes/0.3.0.md`](release-notes/0.3.0.md) — 0.3.0 发布说明。
- [`migration-0.3.0.md`](migration-0.3.0.md) — 破坏性变更与迁移步骤。
- [`RELEASE.md`](RELEASE.md) — 打包、版本注入和发布门禁。
