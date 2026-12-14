# P71 发布回归：Windows / Android / TUN / quick soak（2026-12-14）

> 分支：`p71-release-regression` · 基线：`origin/main` `04b26a1`
> （`W-p70: platform closure rerun and TUN data-plane regression`，已含
> `p70-product-flow`）· 版本：`0.4.0`（未变更）
> 固定用例：`TestP71ReleaseRegressionContract`
> 关联：[P70 平台收尾](p70-platform-closure.md)、
> [P70 产品走查](p70-product-flow.md)、
> [已知问题](../known-issues.md)、[平台依赖关闭规则](../platform-closure.md)

P71 是 0.4.0 主线上的**发布回归**：在 P70 两个记录合入后的最新 `main`
`04b26a1` 上重跑 Windows 构建机/打包、Android x86_64 模拟器 8 阶段 E2E、
真实 TUN `acceptance` 和 600 s quick soak，并与 P70 数字逐项对比。
本轮只更新验收记录、文档和契约测试，不改运行时、CLI 默认值、指标名、
配置 schema 或版本号。

**结论：构建机/模拟器/主机数据面无功能回归；W7、A9、A10 状态不变。**
“无回归”只覆盖本轮实际跑过的入口，不等于目标机 PASS，也不等于 24 h
full soak PASS。

## 1. 基线与环境

| 项 | 值 |
|---|---|
| `origin/main` | `04b26a1`（P70 平台收尾 + 产品走查合入后） |
| 分支 | `p71-release-regression` |
| 版本 | `0.4.0`；Android `versionName=0.4.0`、`versionCode=7` |
| Go | `go1.23.1 linux/amd64` |
| 宿主 | Linux 5.15.0-139-generic x86_64 |
| JDK | OpenJDK 17.0.15 |
| Android SDK / NDK | build-tools 35.0.0 / NDK 29.0.14206865 |
| 模拟器 | `ci35`（Google ATD x86_64 / Android 15 / SDK 35），`/dev/kvm` 可用 |
| 缺失 | Windows 10/11 主机、Wine、`wintun.dll`、管理员权限、arm64 真机/AVD |

## 2. Windows 构建机与打包

入口：

```bash
scripts/acceptance-windows.sh
```

结果：`PASS_WITH_BLOCKED`（W0–W6/W8 PASS，W7 `BLOCKED`，Wine `SKIP`）。

| 检查 | 状态 | 证据 |
|---|---|---|
| W0 tools | PASS | `go1.23.1 linux/amd64`，`wines=no` |
| W1 platform-sources / cross-build / cross-vet | PASS | selected `open_windows.go` + `system_windows.go`，wintun linked；windows/amd64 build/vet ok |
| W2 test-compile | PASS | 23 个 windows/amd64 测试二进制 |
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
| 大小 | **4,244,838 B** |
| SHA-256 | `ebf1aee1cb30ac06454254b2ac56aa2dfafffb3eda7fde1b269039e3609fb910` |
| manifest | `commit=04b26a1a06ad`、`go=go1.23.1`、`built_at_utc=2026-12-14T00:25:00Z` |

W7 真机不可用，本轮没有伪造 `e2e-windows.ps1` 日志；状态保持 `BLOCKED`。
构建机 PASS 只说明交叉编译、测试编译、PE、zip 和主机侧 fake-ring 可复现。

## 3. Android x86_64 模拟器 8 阶段 E2E

入口：

```bash
ANDROID_TARGETS=android/arm64,android/amd64 scripts/build-android-aar.sh
(cd android && ./gradlew :app:assembleDebug --no-daemon)
scripts/acceptance-android.sh --emulator
scripts/e2e-android-emulator.sh --skip-build \
  --data-image /tmp/opencode/p65-avd-data.img --partition-size 1024
```

结果：`PASS_WITH_BLOCKED`（A1/A2/A5 PASS，A8 模拟器 8 阶段 PASS，A10
`BLOCKED`）。

| 检查 | 结果 | 证据 |
|---|---|---|
| A1 android-cross-build / cross-vet | PASS | `GOOS=android GOARCH=arm64` build/vet 通过 |
| A2 android-test-compile | PASS | 测试编译通过（含 `tests/integration`） |
| A5 android-aar | PASS（打包） | 4,393,406 B；7 条目：`classes.jar` + arm64/x86_64 `libgojni.so` |
| A8 android-emulator | PASS（模拟器） | `ci35` 安装 → start → tunnel → traffic → disconnect → stream loss → reconnect → traffic → rebuild → stop 全部 PASS |
| A9 android-performance/Doze | **NOT RUN** | 需要 arm64 真机、`taskset`/Perfetto 与 Doze 场景 |
| A10 android-real-device | **BLOCKED** | 没有 `ANDROID_SERIAL`/`--android-serial`；arm64 真机未执行 |

产物（同轮，未入库）：

| 产物 | 大小 | SHA-256 | 关键字段 |
|---|---|---|---|
| `android/app/libs/tuncake.aar` | 4,393,406 B | 由 gomobile 重建，zip 时间戳会改变字节 | 7 条目；`classes.jar` + `arm64-v8a`/`x86_64` `libgojni.so` |
| `android/app/build/outputs/apk/debug/app-debug.apk` | 8,623,553 B | `e1823046721137b6172b76e7ef3a5cfff8bfd77f5a111024284fbe7ae83e429a` | `versionName=0.4.0`、`versionCode=7`；`arm64-v8a` + `x86_64` |

模拟器关键路径（最终一次干净重跑，`wipe=1`）：

```text
PASS start: started engine around fd=110
PASS tunnel: tunnel ready fd=110 rebuild=false reconnect=false running=true mtu=1500
PASS traffic: sent=2000 send_errors=0 before_packets=0 packets=1998 bytes=2049156 forwarded=true
PASS disconnect: disconnected engine running=true
PASS stream loss: sent=2000 send_errors=0 before_packets=1998 packets=1998 forwarded=false
PASS reconnect: reconnected engine around fd=116
PASS reconnect traffic: sent=2000 send_errors=0 before_packets=0 packets=1998 bytes=2049156 forwarded=true
PASS rebuild: rebuilt engine around fd=120
PASS stop: stopped engine running=false
e2e-android: PASS model=Google ATD built for x86_64 android=15 sdk=35 traffic_packets=1998 reconnect_traffic_packets=1998
```

A8 只覆盖 x86_64 模拟器；不覆盖 arm64 真机、厂商 ROM/内核差异、屏幕授权
弹窗和 Doze。模拟器 PASS 不升级为真机 PASS。

## 4. 真实 TUN 数据面回归

入口（需要 root 创建 netns/TUN）：

```bash
go build -trimpath -o /tmp/opencode/p71-bin/tun-cake ./cmd/tun-cake
sudo env TUNCAKE_BIN=/tmp/opencode/p71-bin/tun-cake scripts/e2e-tun.sh acceptance
```

结果：`PASS [acceptance]: all scenarios (shape rtt ecn buffer) succeeded`。

| 场景 | 本轮结果 | 断言 |
|---|---|---|
| `shape` | 1,004,361 B/s（配置 1,000,000 B/s，**+0.4%**）；peak backlog 1,470,000 B；drops=0；ingress_drops=0 | 整形速率在容差内，流量停止后队列排空 |
| `rtt` | tin1 target=36.0 ms；interval 131.0 ms → 72.0 ms（`-interval` 100 ms → 40 ms） | per-tin target/interval 由速率推导并跟随参数 |
| `ecn` | 注入 2000，交付 2000；`ecn_marks=124`；drops=0 | ECT(0) 过载标记为 CE，而不是尾部丢弃 |
| `buffer` | 注入 2000，交付 239；`buffer_drops=1758`；drops=1761；peak backlog=120,000 B（`-limit 100` 包） | limit 生效并按最长队列丢弃，随后排空 |

## 5. 600 s quick soak

入口：

```bash
sudo env SOAK_PROFILE=quick SOAK_DURATION=600 SOAK_KEEP_SAMPLES=1 \
  TUNCAKE_BIN=/tmp/opencode/p71-bin/tun-cake scripts/soak-tun.sh
```

结果：`PASS: no memory, fd, thread, connection or queue-growth anomaly`。

| 指标 | 值 |
|---|---|
| profile / duration | quick / 600 s（604 samples，8 个 daemon generation） |
| 发包 / 重连 | `packets_sent=1,421,836`、`reconnects=772` |
| RSS | min 10,804 KiB；max 72,016 KiB；generation 内增长 **45,076 KiB**（预算 65,536 KiB） |
| FD / threads | `fds=10`；`threads=15`；`max_growth(fds=0, threads=11)` |
| counters | packets=443,649；bytes=532,369,584；drops=955,577；buffer=911,260；blue=24,617；ack=0；ingress=0；ecn=0 |
| flows | final/active/idle=0/0/0；peak=1,024；peak_backlog=12,288,000 B |

`reconnects` 是流量探针的重连事件计数，不是 daemon 重启次数；daemon 代际
由 `generations=8` 单独记录。quick soak 通过不替代 24 h full soak。

## 6. 与 P70 对比

P70 基线取自 [`p70-platform-closure.md`](p70-platform-closure.md)（同一
`0.4.0`、同一宿主类别、同一 `ci35` AVD）。

| 指标 | P70 | P71 | 差异 / 判断 |
|---|---|---|---|
| Windows zip | 4,225,500 B | 4,244,838 B | +19,338 B（+0.46%）；PE/zip 布局与 manifest 字段未变，差异来自重建元数据，不按字节等同判定回归 |
| Windows 测试二进制 | 23 | 23 | 持平 |
| Android AAR | 4,393,360 B | 4,393,406 B | +46 B；gomobile zip 时间戳导致，仍是 7 条目 |
| Android APK | 8,623,457 B | 8,623,553 B | +96 B；`versionCode=7`、双 ABI 未变 |
| 首次 traffic_packets | 1998 | 1998 | 持平；`send_errors=0` |
| reconnect_traffic_packets | 1998 | 1998 | 持平 |
| Android fd 路径 | fd 110 → 116 → 119 | fd 110 → 116 → 120 | 代际重建正常，无 fd 泄漏 |
| TUN `shape` | 1,003,390 B/s（+0.3%） | 1,004,361 B/s（+0.4%） | +0.097%，同量级 |
| TUN `ecn` marks | 124 | 124 | 持平 |
| soak packets_sent | 1,421,949 | 1,421,836 | -0.008% |
| soak reconnects | 772 | 772 | 持平 |
| soak RSS growth | 44,548 KiB | 45,076 KiB | +528 KiB（+1.2%），仍为预算的 68.8% |
| soak fd growth | 0 | 0 | 持平 |
| soak generations / samples | 8 / 604 | 8 / 604 | 持平 |

判定：本轮所有发布回归入口均 PASS，未观察到功能性回归。Windows zip 与
Android 产物的字节差异来自重建成因，不能据此宣称逐字节可复现；数据面
`shape` 与 soak RSS 的小幅波动在既有容差/预算内。

## 7. 测试与契约

本轮完整验证：

```bash
gofmt -l cmd internal tests
go build ./...
go vet ./...
go test -count=1 ./...
go test ./tests/contract -count=1
make verify-version
```

- `go list ./...`：27 个包；`go test ./...`：24 个包有测试并全部 `ok`。
- `tests/contract`：156 个顶层 `--- PASS`（481 个 RUN，含子测试）。
- `make verify-version`：15 项检查，0 failed；版本保持 `0.4.0`。
- 新增 `TestP71ReleaseRegressionContract`，固定本记录的基线、数字、状态和
  文档入口。

## 8. 本轮结论与边界

- Windows 构建机/打包、Android x86_64 模拟器 8 阶段、真实 TUN
  `shape`/`rtt`/`ecn`/`buffer`、600 s quick soak 均在 `04b26a1` 上复跑通过。
- **W7 仍 `BLOCKED`、A9 仍 `NOT RUN`、A10 仍 `BLOCKED`**；GitHub issue
  #10/#11 的关闭状态不改变目标机证据口径，A9/A10 没有被静默升级。
- 版本、产物布局、Android `versionCode=7`、CLI 默认值、指标名和配置 schema
  未变；本轮没有运行时改动。
- 构建机/模拟器 PASS ≠ 目标机 PASS；quick soak PASS ≠ 24 h full soak PASS；
  screenshot 证据仍按 P70 记录为 `BLOCKED`，本轮不提交黑图。

原始日志保存在构建机 `/tmp/opencode/p71-*`（未入库）；本文只固定可复核的
命令、计数和摘要。
