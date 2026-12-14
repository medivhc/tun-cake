# P70 产品视角验收：从安装到首次抓包（Windows / Android）

> 分支：`p70-product-flow` · 基线：`origin/main` `d09da8e`（P69 已合入）·
> 版本：`0.4.0`（Android `versionCode=7`）
> 固定用例：`TestP70ProductFlowContract`
> 关联：[跨平台安装](../install.md)、[Android demo](../../android/README.md)、
> [平台验收](../platform-acceptance.md)、[已知问题](../known-issues.md)、
> [issue #10/#11 覆盖台账](platform-coverage-ledger.md)
> 截图清单：[§5](#5-截图清单)

P70 从**产品使用者**视角走查 Windows/Android 的“拿到产物 → 安装 → 首次
启动 → 建立数据面 → 首次抓包 → 停止/回滚”全流程，并给出可复述的截图清单。
本轮只改文档、验收记录与契约测试，不改运行时代码、配置 schema、CLI 默认值、
指标名或版本号。

“首次抓包”在本轮的定义是：**第一批量包进入 tun-cake 的 TUN/VpnService
数据面，并被引擎计数**（`tun_cake_packets_total` / `snapshot.global.packets`
增长）。它不是完整 pcap，也不等于 0.0.0.0/0 的真实业务转发；需要 pcap 时在
目标机另抓。构建机、模拟器或打包 PASS 都不能升级为目标机 PASS。

## 1. 结论与基线

| 平台 | 安装 | 首次启动 / 授权 | 首次抓包 | 本轮结论 |
|---|---|---|---|---|
| Windows amd64 | zip 布局与 PE 打包 PASS（构建机） | 真实 Wintun 启动未执行 | 未执行 | **BLOCKED**（W7） |
| Android x86_64 | APK 安装 PASS | VpnService 启动 PASS（模拟器预授权） | 2000 个 UDP 包进入 demo TUN，引擎计数增长 | **PASS（模拟器）** |
| Android arm64 | 未安装 | 未执行 | 未执行 | **BLOCKED**（A10）；A9 `NOT RUN` |

| 项 | 值 |
|---|---|
| `origin/main` | `d09da8e`（`merge: origin/p69-bench-iter into main`） |
| 分支 | `p70-product-flow` |
| 版本 | `0.4.0`；Android `versionName=0.4.0`、`versionCode=7` |
| Android 包名 | `com.medivhc.tuncake.demo` |
| 模拟器 | Google ATD x86_64 / Android 15 / SDK 35，AVD `ci35` |
| AAR | 4,393,791 B，7 条目，`classes.jar` + arm64/x86_64 `libgojni.so` |
| APK | 8,623,745 B，`arm64-v8a` + `x86_64` |
| 8 阶段 E2E | PASS，`traffic_packets=1998`、`reconnect_traffic_packets=1998` |
| 目标机状态 | W7 `BLOCKED`、A9 `NOT RUN`、A10 `BLOCKED`（未升级） |

Windows 的 zip 由 `scripts/acceptance-windows.sh` 在本轮重新打包，权威大小和
SHA-256 以 `dist/windows-smoke/release-manifest.txt` 的 `artifact_bytes` /
`artifact_sha256` 为准；zip 内含 `docs/`，任何文档改动后重打包都会变化。

## 2. 产品旅程

| 步骤 | 用户动作 | Windows 入口 | Android 入口 | 通过判据 |
|---|---|---|---|---|
| S0 获取产物 | 下载/构建 | `tun-cake-0.4.0-windows-amd64.zip` | `app-debug.apk` / AAR | 版本、摘要、ABI 正确 |
| S1 安装 | 解压/安装 | `Expand-Archive`，放 `wintun.dll` | `adb install -r` | 文件布局/包名正确 |
| S2 首次启动 | 打开程序/授权 | 管理员 PowerShell 启动 | 打开 demo，授予 VPN | 进程/Service 起来，无崩溃 |
| S3 配置校验 | 看版本/配置 | `tun-cake.exe -version`；dry-run | `versionName`/App 首屏 | 精确 `0.4.0` |
| S4 建立数据面 | 启动 | `-run -tun tun-cake0` | Start → `running=true` | 适配器/TUN 可用 |
| S5 首次抓包 | 发第一批量包 | `e2e-windows.ps1` 发 200 UDP | Traffic 发 2000 UDP | 引擎包计数增长 |
| S6 查看状态 | 查运行态 | `/status`、`/metrics` | App 状态面板 | `running=true`、计数一致 |
| S7 停止/回滚 | 停止/替换 | `Stop-Process`、替换 exe | Stop、`adb install -d` | 无残留，版本可回退 |

<a id="windows"></a>

## 3. Windows 走查

### 3.1 构建机实际执行

```powershell
# Linux 构建机入口（内部调用 smoke-windows-build.sh）
scripts/acceptance-windows.sh
```

本轮结果为 `PASS_WITH_BLOCKED`：跨平台 build/vet、23 个 windows/amd64 测试
二进制编译、主机 fake-ring/clock/契约测试、两个 Windows 脚本检查、PE 头、
`release.sh` 打包、zip 布局与产物复制均 PASS；W7 真实 Wintun `BLOCKED`，
Wine 原生运行 `SKIP`。两个 exe 为 PE32+ amd64，daemon 内嵌 `0.4.0`，zip 布局
含 `bin/`、`docs/`、`scripts/` 与 `WINDOWS.txt`。这证明**产物可安装**，不证明
Wintun 能转发。

本轮 `dist/windows-smoke/release-manifest.txt` 记录：zip
`tun-cake-0.4.0-windows-amd64.zip`，4,235,980 B（`artifact_bytes=4235980`），
`artifact_sha256=27a41c96…13267dd5`，`commit=d09da8e7140d+dirty`。工作树含本轮
未提交的文档，因此摘要是**冒烟产物**，不能当作发布产物摘要；发布时必须从干净
检出重新打包。文档引用的字节数/SHA 取自 `dist/` 里最后一次运行，之后再改
`docs/` 会改变 zip 内容，因此每次重打包都应以 `release-manifest.txt` 为准。

### 3.2 目标机首次抓包步骤

在 Windows 10/11 + 管理员 + 匹配 `wintun.dll` 上执行：

```powershell
.\bin\tun-cake.exe -version
.\scripts\e2e-windows.ps1 -TunCakeExe .\bin\tun-cake.exe `
  -WintunDll .\bin\wintun.dll
# 期望：e2e-windows: PASS adapter=tun-cake0 packets=200/200 mtu=1500
```

脚本会创建 `tun-cake0`、给适配器配 `10.99.0.1/24`、发 200 个 UDP 到
`10.99.0.2:9999`，并断言 `tun_cake_packets_total` 增长。首次抓包时另开
Wireshark 选 `tun-cake0`，过滤 `udp.port == 9999`；截图要同时包含
`Get-NetAdapter -Name tun-cake0` 的 `Status=Up` 和第一帧 UDP。

### 3.3 本轮未执行 / 阻塞

- 没有 Windows 10/11 主机、管理员权限和匹配的 `wintun.dll`，因此 S4–S6 的
  真实 Wintun 转发与抓包全部未执行。
- Wine 缺失，`tun-cake.exe` 原生测试记 `SKIP`；`windows-latest` CI 仍只覆盖
  构建/测试编译。
- W7 与 `W-I5`–`W-I8` 保持 `BLOCKED`；构建机 PASS 不写成 Windows PASS。

<a id="android"></a>

## 4. Android 走查

### 4.1 构建与模拟器

```bash
export ANDROID_HOME=<Android SDK>
export ANDROID_AVD_HOME=<AVD home>
ANDROID_TARGETS=android/arm64,android/amd64 \
  scripts/e2e-android-emulator.sh \
  --data-image /tmp/opencode/p65-avd-data.img \
  --partition-size 1024 \
  --keep-emulator
```

结果：`PASS model=Google ATD built for x86_64 sdk=35 abi=x86_64
traffic_packets=1998 reconnect_traffic_packets=1998`。8 阶段全部 PASS：

| 阶段 | 证据 | 结果 |
|---|---|---|
| install | `adb install -r app-debug.apk` | PASS |
| start | `started engine around fd=112` | PASS |
| tunnel | `tunnel ready ... running=true mtu=1500` | PASS |
| traffic | `traffic probe complete ... packets=1998 bytes=2049156 forwarded=true` | PASS |
| disconnect | `disconnected engine running=true last_error=...` | PASS |
| reconnect | `reconnected engine around fd=111` | PASS |
| reconnect traffic | `traffic probe complete ... packets=1998 ... forwarded=true` | PASS |
| rebuild / stop | `rebuilt engine around fd=119`；`stopped engine running=false` | PASS |

### 4.2 产品 UI 走查证据

§4.1 是脚本化的 8 阶段运行；这一节是在同一个 AVD 上另做的一次**手工 UI
走查**（安装 → Start → Traffic → Stop），因此包数不同：脚本 1998，手工
2000/2001。两个结果不互相替代，也不累加。

ATD 模拟器在本环境的画面读回失败（见 §4.3），所以这一轮用
**uiautomator 可见文本 + logcat** 作为产品 UI 证据；截图清单仍保留，供
arm64 真机（A10）回填。

| 检查点 | 可见文本 / 日志 | 结果 |
|---|---|---|
| 安装后首屏 | 标题 `tun-cake · Android VPN demo`，按钮 `START`/`REBUILD FD`/`TRAFFIC`/`STOP`/`DISCONNECT`/`RECONNECT`，状态 `{"running": false}` | PASS |
| Start 后 | `"running": true`、`"fd": 113`、`"tun": "android0"`、`"mtu": 1500`；logcat `tunnel ready ... running=true mtu=1500` | PASS |
| Traffic 后 | 状态面板 `"packets": 2000`、`"bytes": 2049252`、`"drops": 7`；随后 `"packets": 2001`、`"bytes": 2049300`；logcat `forwarded=true` | PASS |
| Stop 后 | `"running": false`；logcat `stopped engine running=false`；计数保留 | PASS |

Traffic 按钮向 `10.8.0.1:9` 发送 2000 个 UDP 包；demo 只把 `10.8.0.0/24`
路由到 TUN，因此这是**受控的首次抓包**，不会黑掉手机正常流量，也不是完整
pcap。首次 VPN 授权在模拟器上用 `appops set ... ACTIVATE_VPN allow` 预授权，
真实授权弹窗没有出现在本轮证据里，仍属于 A10。

### 4.3 截图为什么仍记 `BLOCKED`

本轮试了 4 种采集配置，都只能拿到全黑图或直接失败：

| # | 模拟器配置 | 采集命令 | 结果 |
|---|---|---|---|
| 1 | `-no-window -gpu swiftshader_indirect` | `adb exec-out screencap -p` | 1080×2400 PNG，RGB 全 0（15,580 B） |
| 2 | `-no-window -gpu off` | 同上 | 同上，RGB 全 0 |
| 3 | `xvfb-run -s '-screen 0 1080x2400x24'` + `-gpu swiftshader_indirect` | `screencap` + 宿主 `scrot` | 宿主能抓到模拟器窗口边框，客户画面纯黑 |
| 4 | `xvfb-run` + `-gpu guest` | `adb exec-out screencap -p` | 仍为全黑 |

同时 `adb shell screenrecord --time-limit 2` 返回失败，`adb emu screenrecord
screenshot` 报 `received: (0x0)`（宿主侧没有有效 framebuffer）；
`uiautomator dump` 却能读到完整控件树，`dumpsys window` 也显示 demo Activity
在前台。也就是说**应用与 VpnService 在跑，只是画面读不回来**。根因没有收敛到
单一开关（ATD 镜像 + 无 GPU/headless 渲染的组合），所以不写成“`FLAG_SECURE`
导致”，也不拿黑图当截图；仓库里那张全黑 PNG 已删除。

### 4.4 未执行 / 阻塞

- 没有 arm64 真机/arm64 AVD，A10 的首次授权、射频、厂商 ROM 与真实
  `VpnService.establish()` 未执行；x86_64 模拟器 PASS 不升级为真机 PASS。
- A9 的单核 pps、队列时延、Doze 省电基线仍 `NOT RUN`。
- `adb install -d` 升级/回滚与 Windows 安装行保持 `BLOCKED`。

## 5. 截图清单

### 5.1 规范

- 命名：`docs/acceptance/screenshots/p70/windows/W-P<n>-<step>.png`、
  `docs/acceptance/screenshots/p70/android/A-P<n>-<step>.png`（目录随第一批
  真实图片一起提交，本轮尚未创建）。
- 每张图同时保留：设备/系统版本、命令或按钮、时间、关键字段；不要只截
  “成功”两个字。
- 涉及账号、序列号、内网地址时打码；保留原始 logcat/`status` JSON 作为
  配套证据。
- 截图只是证据之一；构建机、模拟器、打包 PASS 不能替代目标机 PASS。
- 本轮不提交任何截图文件（Android 全黑图已删除）；文件名为目标机/真机回填
  预留，见到真实图片前对应行保持 `BLOCKED`。

### 5.2 Windows（目标机，全部 `BLOCKED`）

| ID | 步骤 | 必须出现 | 约定文件 | 本轮状态 |
|---|---|---|---|---|
| W-P1 | 解压 | `bin/`、`docs/`、`scripts/`、`WINDOWS.txt` | `W-P1-unzip.png` | BLOCKED |
| W-P2 | 放 DLL | `bin/wintun.dll` 与 exe 同目录，架构匹配 | `W-P2-wintun-dll.png` | BLOCKED |
| W-P3 | 版本 | `tun-cake.exe -version` 输出 `0.4.0` | `W-P3-version.png` | BLOCKED |
| W-P4 | 管理员启动 | `tun-cake0` 适配器 `Status=Up` | `W-P4-adapter.png` | BLOCKED |
| W-P5 | 状态 | `/status` 或 `/metrics`，`running=true` | `W-P5-status.png` | BLOCKED |
| W-P6 | 首次抓包 | Wireshark `udp.port == 9999` 第一帧 + `packets=200/200` | `W-P6-first-packets.png` | BLOCKED |
| W-P7 | 停止 | 进程退出，适配器清理 | `W-P7-stop.png` | BLOCKED |
| W-P8 | 升级/回滚 | 替换 exe 后 `-version`/`/status` 正常 | `W-P8-rollback.png` | BLOCKED |

解除条件：一台 Windows 10/11 主机、管理员权限、匹配的 `wintun.dll`，执行
`scripts/e2e-windows.ps1` 并回填以上 8 张图。入口与判据见
[`platform-acceptance.md`](../platform-acceptance.md) 和
[`platform-install-smoke.md`](../platform-install-smoke.md)。

### 5.3 Android（模拟器/真机）

| ID | 步骤 | 必须出现 | 约定文件 | 本轮状态 |
|---|---|---|---|---|
| A-P1 | 安装后首屏 | 标题、6 个按钮、`running: false` | `A-P1-installed.png` | BLOCKED（本环境 `screencap` 全黑，§4.3） |
| A-P2 | VPN 授权 | 系统授权弹窗或设置页 | `A-P2-consent.png` | BLOCKED（模拟器预授权；真机 A10） |
| A-P3 | Start | `running: true`、`mtu: 1500` | `A-P3-running.png` | BLOCKED（本环境 `screencap` 全黑） |
| A-P4 | Traffic | `packets`/`bytes` 增长，`forwarded=true` | `A-P4-first-packets.png` | BLOCKED（本环境 `screencap` 全黑） |
| A-P5 | VPN 设置/通知 | 系统显示 `tun-cake` 会话 | `A-P5-vpn-settings.png` | BLOCKED（ATD 无 Settings UI） |
| A-P6 | Stop | `running: false`，无残留 | `A-P6-stopped.png` | BLOCKED（本环境 `screencap` 全黑） |

真机回填命令（需要 `adb` 与已授权设备）：

```bash
adb shell am start -W -n com.medivhc.tuncake.demo/.MainActivity
adb exec-out screencap -p > A-P1-installed.png
# Start / Traffic / Stop 后分别截图，并同时保存：
adb logcat -d -s TunCakeDemo:I TunCakeVpnService:I | \
  grep -E 'tunnel ready|traffic probe complete|stopped engine'
```

模拟器上本轮用 `uiautomator dump` 的可见文本与 logcat 代替截图；这些证据
证明 UI 与计数器走到了预期状态，但不能替代真机授权和系统 VPN 页面。

## 6. 发现与修正

| # | 发现 | 处理 |
|---|---|---|
| D1 | `docs/install.md` 只写到启动/`/status`，没有“第一次抓包”步骤和截图要求 | 新增 Windows §3.4、Android §4.6，给出探针、判据、截图点 |
| D2 | Windows 首次抓包没有产品级清单 | 用 `e2e-windows.ps1` 的 200 包探针和 Wireshark `udp.port == 9999` 固化 W-P6 |
| D3 | ATD 模拟器在本环境 `screencap`/`screenrecord` 全黑或失败，4 种 GPU/Xvfb 配置都未解决 | 截图项记 `BLOCKED`（§4.3），改用 uiautomator + logcat；黑图不提交，真机回填 |
| D4 | 模拟器用 appops 预授权，真实 VPN 授权弹窗未被覆盖 | 明确 A-P2 属于 A10，不写成 PASS |
| D5 | demo 只路由 `10.8.0.0/24`，Traffic 是合成 UDP | 在报告和安装页写明“受控首次抓包”，不外推为真实业务 pcap |

刻意不改：运行时代码、配置 schema、CLI 默认值、指标名、版本号；
W7/A9/A10 与依赖它们的目标机行保持原状态。

## 7. 验证

```bash
gofmt -l .
bash -n scripts/*.sh
go build ./...
go vet ./...
go test -count=1 ./tests/contract
go test -count=1 ./...
```

| 命令 | 本轮结果 |
|---|---|
| `gofmt -l .` | 无输出 |
| `bash -n scripts/*.sh` | 通过 |
| `go build ./...` | 通过 |
| `go vet ./...` | 通过 |
| `go test -count=1 ./tests/contract` | `ok`（含新增 `TestP70ProductFlowContract`） |
| `go test -count=1 ./...` | `rc=0`，24 个包 `ok`，0 `FAIL` |
| `scripts/acceptance-windows.sh` | `PASS_WITH_BLOCKED`：W0–W6/W8 与打包/zip/产物 PASS，W7 `BLOCKED`，Wine `SKIP` |

本轮新增 `TestP70ProductFlowContract` 固定报告、截图清单、安装页链接和目标机
状态不变式。`docs/acceptance-windows.md` 是脚本生成的记录：本轮只把运行结果
留在 `dist/`，生成文件回退到 P56 版本，避免把机器相关的基线/时间戳混进本次
提交；需要复核时重跑同一条命令即可再生成。

## 8. 结论

- Windows 产物在构建机可打包、可校验，但真实 Wintun 安装到首次抓包仍
  `BLOCKED`；截图清单已准备好，等待 Windows 目标机回填。
- Android x86_64 模拟器完成安装 → Start → Traffic → 首次计数 → Stop，
  8 阶段 E2E 与 UI 可见文本一致；arm64 真机与系统授权仍是 A10 `BLOCKED`。
- 截图清单覆盖 8 个 Windows 检查点和 6 个 Android 检查点；Android 截图受本
  环境画面读回限制记 `BLOCKED`（§4.3），没有用黑图或合成图冒充。
- 版本仍为 `0.4.0`；W7/A9/A10 仍为 `BLOCKED`/`NOT RUN`/`BLOCKED`；只推
  `p70-product-flow`。
