# 跨平台安装（Linux / Windows / Android / macOS）

> 日期：2026-12-19 · 审查：P68 新用户上手走查 + P79 V05-07 发布同步 ·
> 版本线 `0.x`（当前源码版本以 `cmd/tun-cake/main.go` 为准：`0.5.0`，
> Android `versionCode=8`）
> 关联：[Issue #10 W-30 Windows/wintun](https://github.com/medivhc/tun-cake/issues/10)、
> [Issue #11 W-31 Android VpnService fd](https://github.com/medivhc/tun-cake/issues/11)
>
> 本页是“拿到发布包之后怎么装、怎么验、怎么升级/回滚”的统一入口。平台支持
> 边界见 [`PLATFORMS.md`](PLATFORMS.md)，逐项验收状态见
> [`platform-smoke-matrix.md`](platform-smoke-matrix.md) 与
> [`platform-closure.md`](platform-closure.md)，安装门禁细节见
> [`platform-install-smoke.md`](platform-install-smoke.md)。

## 1. 支持矩阵

| 平台 | 产物 | 数据面状态 | 安装入口 |
|---|---|---|---|
| Linux amd64 / arm64 | `tun-cake-<v>-linux-<arch>.tar.gz` | **GA**（TUN + CAKE qdisc） | 本文 §2 |
| Windows amd64 | `tun-cake-<v>-windows-amd64.zip` | **Preview**（Wintun；真实适配器验收仍 BLOCKED，见 issue #10） | 本文 §3 |
| Android arm64 | `tun-cake-<v>-android-arm64.aar`；demo APK | **Preview**（VpnService fd；真机验收仍 BLOCKED，见 issue #11） | 本文 §4 |
| Android x86_64 | demo APK（双 ABI） | **模拟器 PASS**（用于 CI/本地 E2E） | 本文 §4.3 |
| macOS amd64 / arm64 | `tun-cake-<v>-darwin-<arch>.tar.gz` | **仅 CLI/tunbench 可启动，TUN 数据面未支持** | 本文 §5 |

所有平台共用同一条版本规则：`0.3.0` 起属于当前 `0.x` 发布线；它**取代**
历史 `1.2.0` / `1.3.0`。不要用 semver 字符串排序自动“升级”回 1.x，升级规则
见 [`migration-0.5.0.md`](migration-0.5.0.md)（历史版本排序细节仍见
[`migration-0.3.0.md`](migration-0.3.0.md)）。

## 2. Linux 安装（GA）

### 2.1 下载与校验

```bash
VERSION=0.5.0
ARCH=amd64          # 或 arm64
curl -LO "https://github.com/medivhc/tun-cake/releases/download/v${VERSION}/tun-cake-${VERSION}-linux-${ARCH}.tar.gz"
curl -LO "https://github.com/medivhc/tun-cake/releases/download/v${VERSION}/SHA256SUMS"

# 只校验当前包；SHA256SUMS 里还有 macOS/Windows/Android 条目
sha256sum -c SHA256SUMS --ignore-missing

# 可选：核对版本、提交与产物摘要
# manifest 在 dist/ 顶层，与 SHA256SUMS 同级；发布包内不再重复一份
cat release-manifest.txt
tar -xzf "tun-cake-${VERSION}-linux-${ARCH}.tar.gz"
```

### 2.2 安装

```bash
sudo install -m 0755 "tun-cake-${VERSION}-linux-${ARCH}/bin/tun-cake" /usr/local/bin/tun-cake
sudo install -m 0755 "tun-cake-${VERSION}-linux-${ARCH}/bin/tunbench" /usr/local/bin/tunbench
tun-cake -version          # 必须精确输出 ${VERSION}
```

### 2.3 升级 / 回滚 / 卸载

```bash
# 升级：替换二进制后重跑版本与启动冒烟
sudo install -m 0755 <new-package>/bin/tun-cake /usr/local/bin/tun-cake
tun-cake -version

# 回滚：保留上一版二进制即可
sudo install -m 0755 /usr/local/bin/tun-cake.prev /usr/local/bin/tun-cake

# 卸载
sudo rm -f /usr/local/bin/tun-cake /usr/local/bin/tunbench
```

## 3. Windows 安装（Preview · Wintun）

> 真实 Wintun 转发需要 Windows 10/11、管理员权限和与进程架构匹配的
> `wintun.dll`。构建机 PASS 不等于目标机 PASS；验收状态见 issue #10。

### 3.1 解压与放置 DLL

```powershell
$VERSION = "0.5.0"
Expand-Archive ".\tun-cake-$VERSION-windows-amd64.zip" -DestinationPath .
cd "tun-cake-$VERSION-windows-amd64"

# wintun.dll 不随包分发；从 wintun.net 下载 amd64 DLL，与 exe 同目录
Copy-Item <下载目录>\wintun.dll .\bin\wintun.dll
```

### 3.2 校验与启动

```powershell
certutil -hashfile "..\tun-cake-$VERSION-windows-amd64.zip" SHA256
.\bin\tun-cake.exe -version          # 必须精确输出 $VERSION

# 普通 PowerShell：无驱动 smoke
powershell -ExecutionPolicy Bypass -File .\scripts\smoke-windows.ps1

# 管理员 PowerShell：创建/复用 Wintun 适配器
.\bin\tun-cake.exe -run -tun tun-cake0 -mtu 1500 -rate 1000000000 `
  -metrics-listen 127.0.0.1:9090
Invoke-RestMethod http://127.0.0.1:9090/status
```

### 3.3 升级 / 回滚 / 卸载

```powershell
# 升级：退出 daemon，替换 bin\tun-cake.exe 与 bin\tunbench.exe，重跑 -version
Stop-Process -Name tun-cake -ErrorAction SilentlyContinue
Copy-Item <new-package>\bin\tun-cake.exe .\bin\ -Force
.\bin\tun-cake.exe -version

# 回滚：保留上一版 exe，替换后重跑 -version 与 /status
Copy-Item .\bin\tun-cake.exe.prev .\bin\tun-cake.exe -Force

# 卸载：停止 daemon，删除目录；适配器清理见 PLATFORMS.md §9.1.4
Remove-Item -Recurse -Force .\tun-cake-$VERSION-windows-amd64
```

Wintun 真实转发验收：

```powershell
.\scripts\e2e-windows.ps1 -TunCakeExe .\bin\tun-cake.exe -WintunDll .\wintun.dll
```

### 3.4 首次抓包与截图（目标机）

> 只在 Windows 10/11 + 管理员 + 匹配 `wintun.dll` 上执行。构建机只验证
> zip/PE/fake-ring，W7 仍记为 `BLOCKED`；截图清单见
> [`acceptance/p70-product-flow.md`](acceptance/p70-product-flow.md#windows)
> （截图清单 W-P1…W-P8）。

管理员 PowerShell 跑真实 Wintun 探针。脚本会创建 `tun-cake0`、给适配器配
`10.99.0.1/24`、发 200 个 UDP 包到 `10.99.0.2:9999`，并断言
`tun_cake_packets_total` 增长：

```powershell
.\scripts\e2e-windows.ps1 -TunCakeExe .\bin\tun-cake.exe `
  -WintunDll .\bin\wintun.dll
# 期望最后一行：
# e2e-windows: PASS adapter=tun-cake0 packets=200/200 mtu=1500
```

抓第一包：Wireshark 选择 `tun-cake0`，过滤 `udp.port == 9999`；或先
`pktmon start --capture --comp nics` 再重跑探针。截图要同时能看到
`Get-NetAdapter -Name tun-cake0` 的 `Status=Up` 和第一帧 UDP。探针结束后
`Invoke-RestMethod http://127.0.0.1:19090/status`（或 `/metrics` 的
`tun_cake_packets_total`）应与 200 个探针包一致。

## 4. Android 安装（Preview · VpnService）

> issue #11 覆盖 VpnService fd、断流/重连和 AAR；x86_64 模拟器关键路径已
> PASS，arm64 真机授权与转发仍为 BLOCKED。证据见
> [`android-e2e.md`](android-e2e.md)。

### 4.1 AAR 接入

```gradle
// android/app/build.gradle.kts
dependencies {
    implementation(files("libs/tuncake.aar"))
}
```

将 `tun-cake-<v>-android-arm64.aar` 放到 `android/app/libs/tuncake.aar`，确认
AAR 内包含 `classes.jar` 与 `jni/arm64-v8a/libgojni.so`。当前 Android
`versionCode` 以 `android/app/build.gradle.kts` 为准；升级时必须递增。

### 4.2 demo APK 安装

发布包只带 AAR；demo APK 从源码构建（见 [android/README.md](../android/README.md)）：

```bash
(cd android && ./gradlew :app:assembleDebug)
adb install -r android/app/build/outputs/apk/debug/app-debug.apk

# 首次启动会弹出 VPN 授权；模拟器可用 app-op 预授权
adb shell appops set com.medivhc.tuncake.demo ACTIVATE_VPN allow
adb shell am start -n com.medivhc.tuncake.demo/.MainActivity
```

关键路径：

```bash
adb logcat -c
# App 内 Start → 隧道建立 → Traffic → Stop
adb logcat -d | grep -E "established|forwarded|stopped"
```

### 4.3 x86_64 模拟器（本地 E2E）

```bash
scripts/e2e-android-emulator.sh
# 或经统一入口
scripts/smoke-platforms.sh --android-emulator
```

模拟器 PASS 只覆盖 x86_64 AVD，不覆盖 arm64 真机、厂商 ROM、Doze 与绝对性能。

### 4.4 升级 / 回滚 / 卸载

```bash
# 升级：递增 versionCode 后重新 assembleDebug，覆盖安装
adb install -r android/app/build/outputs/apk/debug/app-debug.apk

# 回滚：保留上一版 APK（更低 versionCode），允许降级安装
adb install -d <上一版构建目录>/app-debug.apk

# 卸载 / 清数据后重新授权
adb uninstall com.medivhc.tuncake.demo
adb shell pm clear com.medivhc.tuncake.demo
```

### 4.5 真机验收

```bash
adb devices
scripts/e2e-android.sh --serial <arm64-serial>
```

### 4.6 首次抓包与截图（模拟器/真机）

> x86_64 模拟器可以复现 demo 数据面；arm64 真机的授权、射频和厂商 ROM
> 仍属于 A10 `BLOCKED`。截图清单见
> [`acceptance/p70-product-flow.md`](acceptance/p70-product-flow.md#android)
> （截图清单 A-P1…A-P6）。

1. 安装 APK，打开 `tun-cake demo`；真机首次会弹 VPN 授权，模拟器可用
   `adb shell appops set com.medivhc.tuncake.demo ACTIVATE_VPN allow` 预授权。
2. 点 **Start**，等状态面板出现 `running: true`、`mtu: 1500`。
3. 点 **Traffic**，脚本会向 `10.8.0.1:9` 发送 2000 个 UDP 包；logcat 出现
   `traffic probe complete ... forwarded=true packets=N`，状态面板的
   `snapshot.global.packets`/`bytes` 随之增长。
4. 打开系统设置 → VPN，确认 `tun-cake` 会话存在。
5. 点 **Stop**，状态回到 `running: false`。

```bash
adb logcat -c
adb shell am start -W -n com.medivhc.tuncake.demo/.MainActivity
# 依次点 Start / Traffic / Stop 后收集证据：
adb logcat -d -s TunCakeDemo:I TunCakeVpnService:I | \
  grep -E 'tunnel ready|traffic probe complete|stopped engine'
adb exec-out screencap -p > p70-android-traffic.png
```

这里的“首次抓包”指第一批量包**进入 VpnService TUN 并被 Go 引擎计数**，
不是完整 pcap，也不代表 0.0.0.0/0 的真实业务转发。需要 pcap 时在真机上另用
`tcpdump`/Wireshark 采集，并保留授权与设备信息。

## 5. macOS 安装（CLI only）

```bash
VERSION=0.5.0
ARCH=arm64          # 或 amd64
tar -xzf "tun-cake-${VERSION}-darwin-${ARCH}.tar.gz"
"tun-cake-${VERSION}-darwin-${ARCH}/bin/tun-cake" -version
"tun-cake-${VERSION}-darwin-${ARCH}/bin/tunbench" -h
```

macOS 包当前只验证 CLI/tunbench 可启动；TUN 数据面未支持，不要用于生产转发。
安装到 `PATH` 的方式与 Linux 相同，但不要期待 `-run` 创建 TUN 接口。

## 6. 安装后最小验收清单

| 检查 | Linux | Windows | Android | macOS |
|---|---|---|---|---|
| 摘要与 `SHA256SUMS` 匹配 | 必须 | 必须 | 必须 | 必须 |
| `release-manifest.txt` 版本一致 | 必须 | 必须 | 建议 | 必须 |
| `-version` 精确匹配 | 必须 | 必须 | `versionName` 匹配 | 必须 |
| 启动/停止不残留 | 必须 | 必须 | 必须 | CLI 即可 |
| 数据面转发 | TUN 必须 | 目标机 BLOCKED | 模拟器 PASS / 真机 BLOCKED | 不支持 |
| 升级/回滚 | 必须 | 目标机待回填 | 目标机待回填 | 必须 |

发布包本身的布局、内嵌 GOOS/GOARCH、版本和摘要可以用一条命令独立复核：

```bash
VERSION=0.5.0
scripts/verify-release-artifacts.sh --version "${VERSION}"
# 历史 1.x 包
scripts/verify-release-artifacts.sh --version 1.2.0
```

## 7. 故障排查

| 现象 | 处理 |
|---|---|
| `tun-cake: command not found` | 确认 `/usr/local/bin` 在 `PATH`；或使用包内 `bin/` 绝对路径 |
| Windows 提示找不到 `wintun.dll` | 将匹配架构的 DLL 放到 `bin\tun-cake.exe` 同目录，并从管理员 PowerShell 启动 |
| Windows 创建适配器失败 | 确认已提权、适配器名未被占用、DLL 架构与进程一致 |
| Android 没有 VPN 授权弹窗 | 清除 app 数据后重试；模拟器可按 §4.2 预授权 |
| Android `INSTALL_FAILED_VERSION_DOWNGRADE` | 回滚必须用 `adb install -d`；升级必须递增 `versionCode` |
| macOS `-run` 不可用 | 预期行为；当前只支持 CLI/tunbench |

更细的平台限制见 [`PLATFORMS.md`](PLATFORMS.md)，发布门禁见
[`release-checklist.md`](release-checklist.md)。
