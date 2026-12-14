# P70 平台收尾与 TUN 数据面回归（issue #10 / #11）

> 分支：`p70-platform-closure` · 基线：`origin/main` `d09da8e`
> （`merge: origin/p69-bench-iter into main`）· 版本：`0.4.0`（未变更）
> 关联：[Issue #10 W-30 Windows/wintun](https://github.com/medivhc/tun-cake/issues/10)、
> [Issue #11 W-31 Android VpnService fd](https://github.com/medivhc/tun-cake/issues/11)
> 闭环判据：[`../platform-closure.md`](../platform-closure.md)
> 覆盖台账：[`platform-coverage-ledger.md`](platform-coverage-ledger.md)
> 固定用例：`TestP70PlatformClosureContract`

P70 是 0.4.0 主线上的平台收尾迭代：在最新 `main` `d09da8e` 上重跑
Windows 构建机/打包、Android x86_64 模拟器关键路径、真实 TUN
`shape`/`rtt`/`ecn`/`buffer` 验收和 quick soak，并把“GitHub issue 已关闭”与
“目标机证据仍未回填”分开记录。只改文档、验收记录和契约测试，不改运行时
代码、CLI 默认值、指标或版本。

## 1. 基线与环境

| 项 | 值 |
|---|---|
| `origin/main` | `d09da8e`（P69 基准迭代合入后） |
| 分支 | `p70-platform-closure` |
| 版本 | `0.4.0`；Android `versionName=0.4.0`、`versionCode=7` |
| Go | `go1.23.1 linux/amd64` |
| 宿主 | Linux 5.15.0-139-generic x86_64 |
| JDK | OpenJDK 17.0.15 |
| Android SDK / NDK | SDK 35（build-tools 35.0.0）/ NDK 29.0.14206865 |
| 模拟器 | `ci35`（Google ATD x86_64 / Android 15 / SDK 35），1 GiB data image，`/dev/kvm` 可用 |
| 缺失 | Windows 10/11 主机、Wine、`wintun.dll`、管理员权限、arm64 真机/AVD |

## 2. issue #10 / #11 的当前状态

GitHub API 查询结果（2026-12-14 复核）：

| issue | GitHub 状态 | 关闭时间 | 关闭原因 |
|---|---|---|---|
| #10 W-30 Windows/wintun | `closed` | 2026-12-12T14:32:02Z | `completed` |
| #11 W-31 Android VpnService fd | `closed` | 2026-12-12T14:32:01Z | `completed` |

但仓库内的证据口径没有变化：GitHub 的 `closed` 只表示维护者已收尾可执行的
预览范围，**不等于** `platform-closure.md` D1–D8 的目标机项全部满足。

| 缺口 | 状态 | 原因 |
|---|---|---|
| W7 Windows 真实 Wintun 转发 | `BLOCKED` | 没有 Windows 10/11 管理员主机与匹配 `wintun.dll` |
| A9 Android 性能/Doze 基线 | `NOT RUN` | 没有 arm64 真机性能/Doze 证据 |
| A10 Android arm64 真机授权/转发 | `BLOCKED` | 没有 arm64 真机或 arm64 AVD |

因此本记录不会把 W7/A9/A10 改成 `PASS`；它们继续以
[`../known-issues.md`](../known-issues.md) 的 KI-01…KI-03 跟踪，解除条件见
[`../platform-closure.md`](../platform-closure.md) §5。

## 3. Windows 构建机与打包

入口：

```bash
scripts/acceptance-windows.sh
```

结果：`PASS_WITH_BLOCKED`（W0–W6/W8 PASS，W7 `BLOCKED`，Wine `SKIP`）。

| 检查 | 结果 | 证据 |
|---|---|---|
| W0 tools | PASS | `go version go1.23.1 linux/amd64`；`wines=no` |
| W1 platform-sources + cross-build + cross-vet | PASS | 选中 `open_windows.go` + `system_windows.go`，wintun 已链接 |
| W2 test-compile | PASS | 23 个 `windows/amd64` 测试二进制 |
| W3 host-tests + wine-tests | PASS（主机）+ SKIP（Wine） | fake-ring/clock/contract 在 linux/amd64 通过；Wine 未安装 |
| W4 daemon-pe + tunbench-pe | PASS（打包） | 两个 PE32+ amd64；daemon 内嵌 `0.4.0` |
| W5 package + package-zip + artifacts | PASS（打包） | zip 布局、两个 exe、`WINDOWS.txt`；不捆绑 `wintun.dll` |
| W6 wintun-module + host-tests | PASS（主机） | `golang.zx2c4.com/wintun v0.0.0-20211104114900-415007cec224` pinned |
| W7 real-wintun | **BLOCKED** | 需要 Windows 10/11 + 管理员 + 匹配 `wintun.dll`；入口 `scripts/e2e-windows.ps1` |
| W8 windows-scripts | PASS | `smoke-windows.ps1` / `e2e-windows.ps1` 参数与断言存在 |

产物：

| 字段 | 值 |
|---|---|
| 文件 | `dist/windows-smoke/tun-cake-0.4.0-windows-amd64.zip` |
| 大小 | 4,225,500 B |
| SHA-256 | `f65b28d082282180c9cfee292030d142fa39a48609bd20d1f19770fc80368cfd` |
| manifest | `version=0.4.0`、`commit=d09da8e7140d`、`go=go1.23.1` |
| 机器报告 | `dist/acceptance-windows-smoke.md` + `.json` |

构建机 PASS 只说明交叉编译、测试编译、PE、zip 和主机侧 fake-ring 可复现；
真实适配器转发仍以 W7 的目标机日志为准。

## 4. Android 构建、产物与模拟器关键路径

入口：

```bash
ANDROID_TARGETS=android/arm64,android/amd64 scripts/build-android-aar.sh
(cd android && ./gradlew :app:assembleDebug --no-daemon)
scripts/acceptance-android.sh --emulator
```

结果：`PASS_WITH_BLOCKED`（A1/A2/A5 PASS，A8 模拟器 PASS，A10 `BLOCKED`）。

| 检查 | 结果 | 证据 |
|---|---|---|
| A1 android-cross-build / cross-vet | PASS | `GOOS=android GOARCH=arm64` build/vet 通过 |
| A2 android-test-compile | PASS | 24 包测试编译通过 |
| A5 android-aar | PASS（打包） | AAR 含 7 条目：`classes.jar` + arm64/x86_64 `libgojni.so` |
| A8 android-emulator | PASS（模拟器） | `ci35` 8 阶段关键路径全部 PASS |
| A10 android-real-device | **BLOCKED** | 没有 `ANDROID_SERIAL`/`--android-serial`；arm64 真机项未执行 |

产物：

| 产物 | 大小 | SHA-256 | 关键字段 |
|---|---|---|---|
| `android/app/libs/tuncake.aar` | 4,393,360 B（验收脚本同轮测得 4,393,441 B，差异来自 gomobile zip 时间戳） | `58f5e3d5cb4064e62317a52c50590c74664a411b82b11ddc7988b882278c742f` | 7 条目；`classes.jar` + `arm64-v8a`/`x86_64` `libgojni.so` |
| `android/app/build/outputs/apk/debug/app-debug.apk` | 8,623,457 B | `caca90a371575e3d8e9a9a28a3a6f65ab1c65467660f5f6445b514b8b424b405` | `versionName=0.4.0`、`versionCode=7`；`arm64-v8a` + `x86_64` |

模拟器关键路径（Google ATD x86_64 / Android 15 / SDK 35）：

```text
PASS start: started engine around fd=110
PASS tunnel: tunnel ready ... running=true mtu=1500
PASS traffic: ... sent=2000 send_errors=0 packets=1998 ... forwarded=true
PASS disconnect: disconnected engine running=true
PASS stream loss: ... packets=1998 ... forwarded=false
PASS reconnect: reconnected engine around fd=110
PASS reconnect traffic: ... packets=1998 ... forwarded=true
PASS rebuild: rebuilt engine around fd=119
PASS stop: stopped engine running=false
e2e-android: PASS model=Google ATD built for x86_64 android=15 sdk=35 traffic_packets=1998 reconnect_traffic_packets=1998
```

A8 只覆盖 x86_64 模拟器上的安装、app-op 授权、`VpnService.establish()`、fd
收发、断流/重连、代际重建和停止；不覆盖 arm64 真机、厂商 ROM/内核差异、
屏幕授权弹窗和 Doze。

## 5. 真实 TUN 数据面回归

入口（需要 root 创建 netns/TUN）：

```bash
go build -o /tmp/opencode/p70-bin/tun-cake ./cmd/tun-cake
sudo env TUNCAKE_BIN=/tmp/opencode/p70-bin/tun-cake scripts/e2e-tun.sh acceptance
```

结果：`PASS [acceptance]: all scenarios (shape rtt ecn buffer) succeeded`。

| 场景 | 本轮结果 | 断言 |
|---|---|---|
| `shape` | 1,003,390 B/s（配置 1,000,000 B/s，**+0.3%**）；peak backlog 1,485,600 B；drops=0；ingress_drops=0 | 整形速率在容差内，流量停止后队列排空 |
| `rtt` | tin1 target=36.0 ms；interval 131.0 ms → 72.0 ms（`-interval` 100 ms → 40 ms） | per-tin target/interval 由速率推导并跟随参数 |
| `ecn` | 注入 2000，交付 2000；`ecn_marks=124`；drops=0 | ECT(0) 过载标记为 CE，而不是尾部丢弃 |
| `buffer` | 注入 2000，交付 239；`buffer_drops=1758`；drops=1761；peak backlog=120,000 B（`-limit 100` 包） | limit 生效并按最长队列丢弃，随后排空 |

与 P69 `docs/benchmarks.md` §26 的 `shape` 均值 1,003,394 B/s 同量级
（-0.0004%），`rtt`/`ecn` 数值一致；本轮是验收复跑，不作为新的基准均值。

## 6. quick soak 稳定性回归

入口：

```bash
sudo env SOAK_PROFILE=quick SOAK_DURATION=600 SOAK_KEEP_SAMPLES=1 \
  TUNCAKE_BIN=/tmp/opencode/p70-bin/tun-cake scripts/soak-tun.sh
```

结果：`PASS: no memory, fd, thread, connection or queue-growth anomaly`。

| 指标 | 值 |
|---|---|
| profile / duration | quick / 600 s（604 samples，8 个 daemon generation） |
| 发包 / 重连 | `packets_sent=1,421,949`、`reconnects=772` |
| RSS | min 10,436 KiB；max 71,180 KiB；generation 内增长 44,548 KiB（预算 65,536 KiB） |
| FD / threads | `fds=10`；`threads=15`；`max_growth(fds=0, threads=13)` |
| counters | packets=443,497；bytes=532,188,336；drops=955,311；buffer=910,750；blue=24,691；ack=0；ingress=0；ecn=0 |
| flows | final/active/idle=0/0/0；peak=1,024；peak_backlog=12,288,000 B |

`reconnects` 是流量探针的重连事件计数，不是 daemon 重启次数；daemon 代际
由 `generations=8` 单独记录。quick soak 通过不替代 24 h full soak；发布门禁
仍以 `SOAK_PROFILE=full` 为准。

## 7. 本轮结论

- issue #10/#11 在 GitHub 上已于 2026-12-12 关闭（`completed`），但 W7、A9、
  A10 的目标机证据仍未回填；仓库状态保持 `BLOCKED`/`NOT RUN`/`BLOCKED`。
- Windows 构建/测试编译/PE/zip、Android AAR/APK 与 x86_64 模拟器 8 阶段、
  TUN `shape`/`rtt`/`ecn`/`buffer`、600 s quick soak 均在本轮复跑通过。
- 版本、产物布局和 Android `versionCode=7` 未变；没有运行时、CLI 默认值或
  指标改动。
- 关闭规则的唯一入口仍是 [`../platform-closure.md`](../platform-closure.md)
  §5：只有 Windows 10/11 + Wintun 主机的 W7 原始日志、arm64 真机的 A10
  原始日志和 A9 性能/Doze 报告才能把对应行改为 `PASS`。

原始日志保存在构建机 `/tmp/opencode/p70-*`（未入库）；本文只固定可复核的
命令、计数和摘要。
