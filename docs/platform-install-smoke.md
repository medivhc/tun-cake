# Windows / Android 安装冒烟清单（P41 契约）

> 日期：2026-12-13 · 分支 `p41-release-030` · 基线 `ba5ad17`（`origin/main`）
> 版本：`0.3.0`
> 关联：[Issue #10 W-30 Windows/wintun](https://github.com/medivhc/tun-cake/issues/10)、
> [Issue #11 W-31 Android VpnService fd](https://github.com/medivhc/tun-cake/issues/11)
>
> 用途：验证**从发布产物安装** Windows/Android 版本，而不是重复构建/数据面
> 冒烟。构建、交叉编译和数据面证据仍在
> [`platform-smoke.md`](platform-smoke.md)；本页只回答“拿到 0.3.0 产物后能否
> 完成安装、启动、升级和回滚”。
>
> 本页由 `tests/contract/platform_install_smoke_contract_test.go` 固定结构、
> 状态词和引用资产；任何一项安装步骤被删除或指向不存在的脚本都会让契约失败。

## 1. 状态口径

| 标记 | 含义 |
|---|---|
| **PASS（构建机）** | 在当前 Linux 构建机上实际执行并通过；不涉及目标平台运行 |
| **PASS（打包）** | 产物已生成，并通过内容/PE/版本/SHA-256 等静态检查 |
| **CI** | 仓库 workflow 覆盖，本轮未在本机等待结果 |
| **NOT RUN** | 需要 Windows 或 Android 目标环境，本轮未执行 |
| **BLOCKED** | 当前环境缺少必要设备/驱动/权限，无法执行；已注明解除条件 |
| **N/A** | 不属于安装冒烟范围（例如真实数据面性能） |

原则：安装冒烟通过不等于数据面验收通过。Windows 真实转发仍以
`scripts/e2e-windows.ps1` 为准，Android 真实隧道仍以
`scripts/e2e-android.sh` 为准；本页只把“能否装上并启动”变成可核对的门禁。

## 2. 总览

| # | 平台 | 安装检查项 | 状态 | 证据 / 解除条件 |
|---|---|---|---|---|
| W-I1 | Windows | 发布 zip 可下载且 SHA-256 匹配 | **PASS（打包）** | `tun-cake-0.3.0-windows-amd64.zip` 4,036,575 B；`SHA256SUMS` 校验通过 |
| W-I2 | Windows | zip 布局含 `bin/`、`docs/`、`scripts/`、`WINDOWS.txt` | **PASS（打包）** | `scripts/release.sh` 布局检查；两个 exe 为 PE32+ amd64 |
| W-I3 | Windows | `WINDOWS.txt` 说明 `wintun.dll` 放置与提权 | **PASS（打包）** | zip 内 `WINDOWS.txt`；与 `docs/PLATFORMS.md` §9.1 一致 |
| W-I4 | Windows | `tun-cake.exe -version` 报告 0.3.0 | **PASS（打包）** | PE 嵌入版本 `0.3.0`；目标机仍应执行 `-version` |
| W-I5 | Windows | 无驱动 smoke（`scripts/smoke-windows.ps1`） | **BLOCKED** | 需要 Windows 10/11 主机；脚本已随 zip 发布 |
| W-I6 | Windows | 管理员启动并创建 Wintun 适配器 | **BLOCKED** | 需要管理员权限和匹配的 `wintun.dll` |
| W-I7 | Windows | `/status`、`/metrics` 与 `tun_cake_build_info` 可读 | **BLOCKED** | 依赖 W-I6；解除后按 §3.3 执行 |
| W-I8 | Windows | 0.2.2 → 0.3.0 升级与回滚 | **BLOCKED** | 需要一台已安装 0.2.2 的 Windows 主机 |
| A-I1 | Android | AAR 生成且版本/ABI 正确 | **PASS（打包）** | 2,149,411 B；`classes.jar` + `jni/arm64-v8a/libgojni.so` |
| A-I2 | Android | demo APK 的 `versionName`/`versionCode` | **PASS（打包）** | `versionName=0.3.0`、`versionCode=6`、`native-code=arm64-v8a` |
| A-I3 | Android | `adb install -r` 安装成功 | **BLOCKED** | `adb devices` 为空；需要 arm64 真机或 arm64 AVD |
| A-I4 | Android | 首次启动的 VPN 授权流程 | **BLOCKED** | 依赖 A-I3；`VpnService.prepare()` 只能人工确认 |
| A-I5 | Android | Start → 隧道 → Traffic → Stop | **BLOCKED** | 依赖 A-I3/A-I4；判据见 `scripts/e2e-android.sh` |
| A-I6 | Android | 0.2.2 → 0.3.0 升级（versionCode 5 → 6） | **BLOCKED** | 需要已安装 0.2.2 的 arm64 设备 |
| A-I7 | Android | 0.3.0 → 0.2.2 回滚（`adb install -d`） | **BLOCKED** | 需要目标设备；文档步骤见 §4.4 |
| A-I8 | Android | 卸载/清数据后重新授权 | **BLOCKED** | 需要目标设备；用于验证 VPN 状态清理 |

## 3. Windows 安装冒烟（issue #10）

### 3.1 检查清单

| 步骤 | 检查 | 命令 / 入口 | 状态 | 证据/说明 |
|---|---|---|---|---|
| 1. 校验下载 | `SHA256SUMS` 与 zip 匹配 | `certutil -hashfile tun-cake-0.3.0-windows-amd64.zip SHA256` | **BLOCKED** | 目标机执行；构建机已记录 zip SHA-256 |
| 2. 解压布局 | `bin/tun-cake.exe`、`bin/tunbench.exe`、`docs/`、`scripts/` 存在 | `Expand-Archive` | **PASS（打包）** | 布局由 `scripts/release.sh` 断言 |
| 3. 放置 DLL | 同架构 `wintun.dll` 与 exe 同目录 | `Copy-Item .\wintun.dll .\bin\wintun.dll` | **BLOCKED** | 需要从 wintun.net 下载 amd64 DLL |
| 4. 版本检查 | `-version` 输出 `0.3.0` | `.\bin\tun-cake.exe -version` | **PASS（打包）** | PE 资源已嵌入 0.3.0 |
| 5. 无驱动 smoke | 构建/测试/缺 DLL 提示 | `powershell -ExecutionPolicy Bypass -File scripts\smoke-windows.ps1` | **BLOCKED** | 需要 Windows 主机；脚本随 zip 发布 |
| 6. 提权启动 | 创建/复用 Wintun 适配器 | `bin\tun-cake.exe -run -tun tun-cake0 -mtu 1500 -rate 1000000000` | **BLOCKED** | 需要管理员 PowerShell |
| 7. 控制面 | `/status`、`/metrics` 可读且版本为 0.3.0 | `Invoke-RestMethod http://127.0.0.1:9090/status` | **BLOCKED** | 依赖步骤 6 |
| 8. 停止清理 | 停止 daemon 后无残留进程 | `Stop-Process -Name tun-cake` | **BLOCKED** | 依赖步骤 6；适配器清理见 PLATFORMS §9.1.4 |
| 9. 升级/回滚 | 0.2.2 ↔ 0.3.0 替换 exe 后仍可启动 | 替换 `bin\tun-cake.exe` 后重跑步骤 4–7 | **BLOCKED** | 需要已安装 0.2.2 的 Windows 主机 |
| 10. 真实转发 | `e2e-windows.ps1` 通过 | `.\scripts\e2e-windows.ps1 -TunCakeExe .\bin\tun-cake.exe -WintunDll .\wintun.dll` | **BLOCKED** | 这是数据面验收，不是安装门禁；解除条件同 W-I6 |

### 3.2 0.3.0 本轮证据

`scripts/smoke-windows-build.sh` 在 Linux 构建机上的结果：

```text
win-smoke: version 0.3.0, target windows/amd64, packaging=1
win-smoke: PASS cross-build    go build ./... (windows/amd64) ok
win-smoke: PASS cross-vet      go vet ./... (windows/amd64) ok
win-smoke: PASS test-compile   compiled 23 windows/amd64 test binaries
win-smoke: PASS daemon-pe      PE32+ amd64, version 0.3.0 embedded
win-smoke: PASS package        scripts/release.sh built tun-cake-0.3.0-windows-amd64.zip
win-smoke: PASS package-zip    zip layout ok, both exe PE32+ amd64, WINDOWS.txt notes DLL/elevation
```

| 字段 | 值 |
|---|---|
| 文件 | `dist/windows-smoke/tun-cake-0.3.0-windows-amd64.zip` |
| 大小 | 4,036,575 B |
| SHA-256 | `8127253a6f98672e9565dabd2ed74dde4ad90ce27953fe1457e6820e077b5167` |
| manifest | `version=0.3.0`、`commit=ba5ad17dba57+dirty`、`go=go1.23.1` |
| `wintun.dll` | 不在 zip 内；按 `WINDOWS.txt` 由操作者放入同架构 DLL |

### 3.3 目标机执行步骤

```powershell
Expand-Archive .\tun-cake-0.3.0-windows-amd64.zip -DestinationPath .
Copy-Item .\wintun.dll .\tun-cake-0.3.0-windows-amd64\bin\wintun.dll

# 无驱动 smoke（普通 PowerShell 即可）
powershell -ExecutionPolicy Bypass -File `
  .\tun-cake-0.3.0-windows-amd64\scripts\smoke-windows.ps1

# 提权 PowerShell
cd .\tun-cake-0.3.0-windows-amd64
.\bin\tun-cake.exe -version
.\bin\tun-cake.exe -run -tun tun-cake0 -mtu 1500 -rate 1000000000
Invoke-RestMethod http://127.0.0.1:9090/status
```

通过判据：`-version` 精确输出 `0.3.0`；`/status` 的 `version` 与之一致；
`smoke-windows.ps1` 退出码 0；启动日志出现 Wintun 适配器名和 `running=true`。

### 3.4 Evidence 模板

```text
Windows install smoke — tun-cake 0.3.0
Host: Windows <version> <arch>; user: <name>; elevated: yes/no
Artifact: tun-cake-0.3.0-windows-amd64.zip; SHA-256: <hash>
DLL: wintun.dll <version/arch>; path: <path>
-version: <output>
smoke-windows.ps1: PASS/FAIL <tail>
-start: adapter=<name> running=<bool> mtu=<n>
/status: version=<v>; /metrics: tun_cake_build_info{version="0.3.0"}
Upgrade/rollback: <commands and result>
Blockers: <none / exact missing item>
```

## 4. Android 安装冒烟（issue #11）

### 4.1 检查清单

| 步骤 | 检查 | 命令 / 入口 | 状态 | 证据/说明 |
|---|---|---|---|---|
| 1. 构建 AAR | `scripts/build-android-aar.sh` 产出 arm64 AAR | `scripts/build-android-aar.sh` | **PASS（打包）** | 2,149,411 B；含 `classes.jar` 与 `libgojni.so` |
| 2. 构建 APK | demo `assembleDebug` 成功 | `(cd android && ./gradlew :app:assembleDebug)` | **PASS（打包）** | `versionName=0.3.0`、`versionCode=6` |
| 3. 设备可见 | `adb devices` 至少一台 arm64 设备 | `adb devices -l` | **BLOCKED** | 当前 `adb devices` 为空；x86_64 AVD 不匹配 arm64 APK |
| 4. 安装 | `adb install -r` 成功 | `adb install -r android/app/build/outputs/apk/debug/app-debug.apk` | **BLOCKED** | 依赖步骤 3 |
| 5. 首次授权 | VPN consent 对话框确认 | `VpnService.prepare()`（App 首次 Start） | **BLOCKED** | 只能人工确认一次；`adb` 无法替代 |
| 6. 启动/隧道 | 日志出现 `started engine` / `tunnel ready` | `scripts/e2e-android.sh` | **BLOCKED** | 依赖步骤 3–5 |
| 7. 转发/停止 | Traffic `forwarded=true`，Stop 后 `running=false` | `scripts/e2e-android.sh` | **BLOCKED** | 依赖步骤 6 |
| 8. 升级 | 0.2.2 → 0.3.0 正常覆盖安装 | `adb install -r app-debug.apk` | **BLOCKED** | 需要已装 0.2.2 的设备；versionCode 5 → 6 |
| 9. 回滚 | 0.3.0 → 0.2.2 允许降级安装 | `adb install -d tun-cake-0.2.2.apk` | **BLOCKED** | 需要目标设备；降级后重新授权 VPN |
| 10. 清理 | 卸载/清数据后状态不残留 | `adb uninstall com.medivhc.tuncake.demo` | **BLOCKED** | 需要目标设备；确认下次启动重新弹授权 |

### 4.2 0.3.0 本轮证据

Android `arm64` 交叉编译与产物检查在当前 Linux 构建机通过：

```text
GOOS=android GOARCH=arm64 go build ./...        # PASS
GOOS=android GOARCH=arm64 go vet ./...          # PASS
GOOS=android GOARCH=arm64 go test -exec=true    # 24 packages compiled
scripts/build-android-aar.sh                    # PASS
(cd android && ./gradlew :app:assembleDebug)    # BUILD SUCCESSFUL
```

| 产物 | 大小 | SHA-256 | 关键字段 |
|---|---|---|---|
| `android/app/libs/tuncake.aar` | 2,149,411 B | `6f10f3ec40c7f1b7b78bba7f8624b2adf7314a0a80f0403e5bddd6cbbaefdbc7` | `classes.jar` 10,102 B；`libgojni.so` 3,844,904 B |
| `android/app/build/outputs/apk/debug/app-debug.apk` | 4,665,213 B | `751b8c04b67ddb4f5ff6b64232569a0358130ca7a09ae7739e42381fe039cc2f` | `versionName=0.3.0`、`versionCode=6`、`arm64-v8a` |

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
# 升级（0.2.2 → 0.3.0）
adb install -r android/app/build/outputs/apk/debug/app-debug.apk   # versionCode 5 → 6

# 回滚（0.3.0 → 0.2.2）；-d 允许较低 versionCode
adb install -d tun-cake-0.2.2.apk
# 或彻底卸载后重装
adb uninstall com.medivhc.tuncake.demo
adb install tun-cake-0.2.2.apk
```

降级或重装后 VPN 授权会失效，下一次 Start 必须重新确认。Evidence 至少记录
`adb devices -l`、安装命令输出、`dumpsys package` 的版本字段、脚本结果和
降级后的授权状态。

## 5. 安装冒烟与发布门禁

- 发布前运行 [`platform-smoke.md`](platform-smoke.md) 的本机可验证项和本页
  §3.2/§4.2 的产物检查；目标机项必须显式记录 `BLOCKED` 或补上真实证据。
- `scripts/release-checklist.sh` 负责版本一致性、tarball/SHA256/manifest 和
  `vendor-pin`；它不能替代本页的目标机安装步骤。
- tag 只应在 `main` 合入后创建；安装冒烟未完成的平台不得在 release notes
  中写成“已验收”。迁移说明见
  [`migration-0.3.0.md`](migration-0.3.0.md)。

## 6. 本轮环境

| 项 | 值 |
|---|---|
| 主机 | Linux 5.15.0-139-generic x86_64 |
| Go | `go1.23.1 linux/amd64` |
| JDK | OpenJDK 17.0.15 |
| Android SDK | `/home/appen/android-sdk`（build-tools 35.0.0） |
| Android NDK | `/home/appen/android-sdk/ndk/29.0.14206865` |
| adb | `/home/appen/android-sdk/platform-tools/adb`；`adb devices` 为空 |
| 缺失 | Windows 主机、Wine、PowerShell、`wintun.dll`、管理员权限、arm64 设备/模拟器 |

## 7. 相关文档

- [`platform-smoke.md`](platform-smoke.md) — 构建、交叉编译和数据面冒烟。
- [`PLATFORMS.md`](PLATFORMS.md) §9 — Windows 安装、DLL、提权、清理。
- [`acceptance/platform-acceptance.md`](acceptance/platform-acceptance.md) —
  Windows/Android Evidence 模板。
- [`acceptance/android-e2e.md`](acceptance/android-e2e.md) — 真机 E2E 判据。
- [`release-notes/0.3.0.md`](release-notes/0.3.0.md) — 0.3.0 发布说明。
- [`migration-0.3.0.md`](migration-0.3.0.md) — 破坏性变更与迁移步骤。
- [`RELEASE.md`](RELEASE.md) — 打包、版本注入和发布门禁。
