# P72 Windows / Android 跨平台验收与契约回归（2026-12-19）

> 分支：`p72-par-win-android-acceptance` · 基线：`origin/main` `f0d824f`
> （`P-i5: restore P71/P70 records clobbered by squash merge resolution`，
> 已含 W-I5 `i5-netlink`）· 版本：`0.4.0`（未变更）
> 固定用例：`TestP72WinAndroidAcceptanceContract`
> 关联：[P71 发布回归](p71-release-regression.md)、
> [issue #10/#11 覆盖台账](platform-coverage-ledger.md)、
> [已知问题](../known-issues.md)、[平台依赖关闭规则](../platform-closure.md)

P72 是在 P71 与 W-I5 合入后的 `main` `f0d824f` 上并行推进的 Windows /
Android 跨平台验收与契约回归：重跑 Windows 构建机/打包冒烟和 Android
x86_64 模拟器 8 阶段 E2E，刷新生成记录 `docs/acceptance-windows.md`、
`docs/acceptance-android.md`，补充 `TestP72WinAndroidAcceptanceContract`
固定本轮证据。本轮只改验收记录、文档和契约测试，不改运行时、CLI 默认值、
指标名、配置 schema 或版本号。

**结论：Windows 构建机/打包与 Android x86_64 模拟器/产物无功能回归；W7、
A9、A10 状态不变。** 构建机与模拟器 PASS 不等于目标机 PASS，本轮也没有
重跑真实 TUN 或 soak；数据面基线沿用 P71 记录。

## 1. 基线与环境

| 项 | 值 |
|---|---|
| `origin/main` | `f0d824f`（P71/P70 记录恢复 + W-I5 `i5-netlink` 合入后） |
| 分支 | `p72-par-win-android-acceptance` |
| 版本 | `0.4.0`；Android `versionName=0.4.0`、`versionCode=7` |
| Go | `go1.23.1 linux/amd64` |
| 宿主 | Linux 5.15.0-139-generic x86_64 |
| JDK | OpenJDK 17.0.20.1 |
| Android SDK / NDK | build-tools 34.0.0/35.0.0；NDK 29.0.14206865 |
| 模拟器 | `ci35`（Google ATD x86_64 / Android 15 / SDK 35），1 GiB data image，`/dev/kvm` 可用 |
| 缺失 | Windows 10/11 主机、Wine、`wintun.dll`、管理员权限、arm64 真机/AVD |

## 2. Windows 构建机与打包

入口：

```bash
scripts/acceptance-windows.sh
```

结果：`PASS_WITH_BLOCKED`（W0–W6/W8 PASS，W7 `BLOCKED`，Wine `SKIP`），
生成记录为 [`docs/acceptance-windows.md`](../acceptance-windows.md)。

| 检查 | 状态 | 证据 |
|---|---|---|
| W0 tools | PASS | `go1.23.1 linux/amd64`，`wines=no` |
| W1 platform-sources / cross-build / cross-vet | PASS | selected `open_windows.go` + `system_windows.go`，wintun linked；windows/amd64 build/vet ok |
| W2 test-compile | PASS | 24 个 `windows/amd64` 测试二进制（较 P71 的 23 个多出 W-I5 `internal/netlink` 包） |
| W3/W6 host-tests | PASS | host fake-ring + clock + contract tests（linux/amd64） |
| W6 wintun-module | PASS | `golang.zx2c4.com/wintun v0.0.0-20211104114900-415007cec224` pinned；DLL 由操作者提供 |
| W8 windows-scripts | PASS | `smoke-windows.ps1` + `e2e-windows.ps1` flags/tokens 齐全 |
| W4 daemon-pe / tunbench-pe | PASS | 两者 PE32+ amd64；daemon 内嵌 `0.4.0` |
| W3/W6 wine-tests | **SKIP** | Wine 未安装；原生运行留在 `windows-latest` |
| W5 package / package-zip / artifacts | PASS | zip 布局、两个 exe、`WINDOWS.txt`；不捆绑 `wintun.dll` |
| W7 real-wintun | **BLOCKED** | 需要 Windows 10/11 + 管理员 + 匹配 `wintun.dll`；入口 `scripts/e2e-windows.ps1` |

产物（同一次冒烟，未入库）：

| 项 | 值 |
|---|---|
| 文件 | `dist/windows-smoke/tun-cake-0.4.0-windows-amd64.zip` |
| 大小 | **4,535,452 B** |
| SHA-256 | `9de754eaf63c698da701a68f7c1c511b3dffef3e1969bff89f94b24f8708a140` |
| manifest | `commit=f0d824fa74db`、`go=go1.23.1`、`built_at_utc=2026-12-19T02:06:16Z` |
| 内容摘要 | 108 条目；`tun-cake.exe` 6,846,976 B、`tunbench.exe` 2,497,024 B |

W7 真机不可用，本轮没有伪造 `e2e-windows.ps1` 日志；状态保持 `BLOCKED`。
构建机 PASS 只说明交叉编译、测试编译、PE、zip 和主机侧 fake-ring 可复现。

## 3. Android 构建、产物与模拟器 8 阶段

入口：

```bash
SMOKE_ANDROID_TARGETS=android/arm64,android/amd64 \
ANDROID_EMULATOR_DATA_IMAGE=/tmp/opencode/p65-avd-data.img \
ANDROID_EMULATOR_PARTITION_MB=1024 \
scripts/acceptance-android.sh --emulator
```

结果：`PASS_WITH_BLOCKED`（A1/A2/A5 PASS，A8 模拟器 8 阶段 PASS，A9
`NOT RUN`，A10 `BLOCKED`），生成记录为
[`docs/acceptance-android.md`](../acceptance-android.md)。

| 检查 | 结果 | 证据 |
|---|---|---|
| A1 android-cross-build / cross-vet | PASS | `GOOS=android GOARCH=arm64` build/vet 通过 |
| A2 android-test-compile | PASS | 测试编译通过（含 `tests/integration`） |
| A5 android-aar | PASS（打包） | 验收脚本测得 4,393,705 B；同轮最终 AAR 4,393,846 B；7 条目：`classes.jar` + arm64/x86_64 `libgojni.so` |
| A8 android-emulator | PASS（模拟器） | `ci35` 安装 → start → tunnel → traffic → disconnect → stream loss → reconnect → traffic → rebuild → stop 全部 PASS |
| A9 android-performance/Doze | **NOT RUN** | 需要 arm64 真机、`taskset`/Perfetto 与 Doze 场景 |
| A10 android-real-device | **BLOCKED** | 没有 `ANDROID_SERIAL`/`--android-serial`；arm64 真机未执行 |

产物（同轮，未入库）：

| 产物 | 大小 | SHA-256 | 关键字段 |
|---|---|---|---|
| `android/app/libs/tuncake.aar` | 4,393,846 B（验收脚本同轮测得 4,393,705 B，差异来自 gomobile zip 时间戳） | 由 gomobile 重建，zip 时间戳会改变字节 | 7 条目；`classes.jar` + `arm64-v8a`/`x86_64` `libgojni.so` |
| `android/app/build/outputs/apk/debug/app-debug.apk` | 8,623,721 B | `19c3ef80c21d83eda990daf474ccde403caf1924e5fcee69e93b4837c5c58ebf` | `versionCode=7`、`versionName=0.4.0`、包名 `com.medivhc.tuncake.demo`；`arm64-v8a` + `x86_64` |

模拟器关键路径（Google ATD x86_64 / Android 15 / SDK 35，`wipe=1`）：

```text
PASS start: started engine around fd=112
PASS tunnel: tunnel ready fd=112 rebuild=false reconnect=false running=true mtu=1500
PASS traffic: sent=2000 send_errors=0 before_packets=5 packets=1996 bytes=2047100 forwarded=true
PASS disconnect: disconnected engine running=true last_error=runner.run: read tun:android0: file already closed
PASS stream loss: sent=2000 send_errors=0 before_packets=1996 packets=1996 bytes=2047100 forwarded=false
PASS reconnect: reconnected engine around fd=117
PASS reconnect traffic: sent=2000 send_errors=0 before_packets=0 packets=1998 bytes=2049156 forwarded=true
PASS rebuild: rebuilt engine around fd=120
PASS stop: stopped engine running=false
e2e-android: PASS model=Google ATD built for x86_64 android=15 sdk=35 traffic_packets=1996 reconnect_traffic_packets=1998
```

`traffic_packets=1996` 来自流量探针启动前已有 `before_packets=5`（探针本身
另计入 1996 个包，`send_errors=0`、`forwarded=true`），重连后仍为 1998；
这是计数窗口差异，不是丢包或转发失败。A8 只覆盖 x86_64 模拟器；不覆盖
arm64 真机、厂商 ROM/内核差异、屏幕授权弹窗和 Doze。模拟器 PASS 不升级为
真机 PASS。

## 4. 与 P71 对比

P71 基线取自 [`p71-release-regression.md`](p71-release-regression.md)
（`04b26a1`，早于 W-I5 `i5-netlink` 合入）。

| 指标 | P71 | P72 | 差异 / 判断 |
|---|---|---|---|
| 基线 | `04b26a1` | `f0d824f` | 含 P71/P70 记录恢复 + W-I5 `i5-netlink` |
| Windows zip | 4,244,838 B | 4,535,452 B | +290,614 B（+6.85%）；zip 条目 102→108、`tun-cake.exe` 6,201,344→6,846,976 B，归因于 W-I5 `internal/netlink` 与 CLI 表面增量；PE/zip 布局与 manifest 字段未变 |
| Windows 测试二进制 | 23 | 24 | +1，来自 W-I5 新增包 |
| Android AAR | 4,393,406 B（同轮脚本） | 4,393,705 B（同轮脚本）/ 4,393,846 B（最终） | gomobile zip 时间戳波动；仍是 7 条目 |
| Android APK | 8,623,553 B | 8,623,721 B | +168 B；`versionCode=7`、`0.4.0`、双 ABI 未变 |
| 首次 traffic_packets | 1998 | 1996 | 探针启动前 `before_packets=5` 的计数窗口差异；`send_errors=0`、`forwarded=true` |
| reconnect_traffic_packets | 1998 | 1998 | 持平 |
| Android fd 路径 | fd 110 → 116 → 120 | fd 112 → 117 → 120 | 代际重建正常，无 fd 泄漏 |
| W7 / A9 / A10 | BLOCKED / NOT RUN / BLOCKED | BLOCKED / NOT RUN / BLOCKED | 未升级 |

判定：本轮 Windows 构建机/打包与 Android 模拟器关键路径均 PASS，未观察到
功能性回归。zip/APK 的字节差异来自 W-I5 新增包与重建元数据，不能据此宣称
逐字节可复现。

## 5. 测试与契约

本轮验证：

```bash
gofmt -l .
bash -n scripts/*.sh
go build ./...
go vet ./...
go test -count=1 ./tests/contract
go test -count=1 ./...
make verify-version
```

- `go list ./...`：28 个包；`go test -count=1 ./...` 25 个包 `ok`、3 个
  包无测试文件，全部通过。
- `tests/contract`：159 个顶层 `--- PASS`，全部通过（含
  `TestP72WinAndroidAcceptanceContract`）。
- `make verify-version`：版本保持 `0.4.0`，Android `versionCode=7`、
  `versionName=0.4.0`。
- 新增 `TestP72WinAndroidAcceptanceContract`，固定本记录的基线、Windows/
  Android 数字、对比和状态边界。
- P71 契约测试不再要求被后续迭代覆盖的生成文档保留 P71 分支/commit，改为
  在生成文档校验稳定状态词（版本、`PASS_WITH_BLOCKED`、W7/A8/A10 行），
  历史分支与 `04b26a1` 继续由 P71 记录固定。

## 6. 本轮结论与边界

- 在 `f0d824f` 上复跑通过：Windows 构建机/打包冒烟 `PASS_WITH_BLOCKED`
  （zip 4,535,452 B，24 个测试二进制）与 Android x86_64 模拟器 8 阶段
  `PASS`（AAR 7 条目、APK 8,623,721 B、双 ABI）。
- **W7 仍 `BLOCKED`、A9 仍 `NOT RUN`、A10 仍 `BLOCKED`**；构建机/模拟器
  PASS 不升级为目标机 PASS。
- 版本、产物布局、Android `versionCode=7`、CLI 默认值、指标名和配置 schema
  未变；本轮没有运行时改动，也未重跑真实 TUN/soak（沿用 P71 数据面证据）。
- 生成的 `docs/acceptance-windows.md`、`docs/acceptance-android.md` 记录的是
  运行时分支与基线提交；原始 JSON 与日志在 `dist/`，不提交。
