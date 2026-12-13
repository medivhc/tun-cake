# Android x86_64 模拟器关键路径 E2E 现状（issue #11）

> 更新：2026-12-13 · 覆盖清单 P44；入口加固 P45/P46；P47 实跑；P53 回归汇总；P49 `main` 复跑与断流探测修复 · tun-cake `0.3.0`
> 关联：[Issue #11 W-31 Android 支持：VpnService fd 接入](https://github.com/medivhc/tun-cake/issues/11)
> 详细 runbook、逐阶段断言与 Evidence 模板：
> [`docs/acceptance/android-e2e.md`](acceptance/android-e2e.md)
>
> 本文回答一个问题：**当前 x86_64 模拟器把 issue #11 的关键路径覆盖到什么
> 程度，哪些仍是 arm64 真机、性能和组合路径的缺口？** 结论只认实际执行过的
> 证据；交叉编译和打包通过都不会升级为目标平台 PASS。

## 1. 结论速览

| 范围 | 状态 | 证据 |
|---|---|---|
| x86_64 模拟器 8 阶段关键路径 | **PASS（模拟器）** | P49：`main` `d2216df` 上 1 GiB data image 复跑，`traffic_packets=1998`、`reconnect_traffic_packets=1998`，并修复断流后路由被移除时 `sendto ENETUNREACH` 的探测边界。P47：`traffic_packets=3753`、`reconnect_traffic_packets=1998`；P42 首次 PASS：`traffic_packets=3980`、`reconnect_traffic_packets=1997` |
| 主机侧 Go 数据路径 | **PASS（主机）** | `mobile/tuncake` 的 `CriticalPath`/`Reconnect` 用例、`tests/integration` 的 `AndroidFD` 用例 |
| `android/arm64` 构建与测试编译 | **PASS（交叉编译 / CI）** | [`.github/workflows/android.yml`](../.github/workflows/android.yml)：build + vet + `go test -exec=true` |
| AAR / demo APK 双 ABI | **PASS（打包）** | `arm64-v8a` + `x86_64`；`versionName=0.3.0`、`versionCode=6` |
| arm64 真机授权与隧道转发 | **BLOCKED** | 当前没有 arm64 设备；解除条件见 §4 的 P0 |
| 单核 pps / Doze 省电 | **NOT RUN** | 需要目标设备、核绑定和 Doze 场景 |
| fwdstack 上游组合 | **N/A（接口预留）** | 示例只做 in-place qdisc；生产默认路由前必须接入 fwdstack |

**口径**：模拟器 PASS 证明 VpnService fd、`appops` 授权、`establish()`、引擎
收发、断流/重连/代际重建和停止在 Android 15 x86_64 上可自动复跑；它不证明
arm64 真机、厂商 ROM/内核、屏幕授权弹窗、Doze 或绝对性能。

### 1.1 本轮复核说明

P44/P45 在构建机上尝试复跑模拟器时，默认 AVD 需要 `7372.80 MB` 创建
userdata，而当轮只有约 `3–4.9 GB`，因此沿用了 P42 的 PASS 证据。P45 已把
`adb wait-for-device` 换成带 `--boot-timeout` 的 `get-state` 轮询，P46 又把
APK/ABI 校验和可用磁盘下限前移到启动模拟器之前：缺 `x86_64` slice 或磁盘
不足会在几秒内失败并给出数字，不再留下半初始化的 AVD。

P47 不再把该环境记为 `BLOCKED`：用 `--data-image` 指定 1 GiB userdata 镜像
（`--partition-size 1024 --sdcard-size 64`），脚本自动把默认磁盘下限降到
`partition + 500 MB`，在同一个 `ci35` AVD 上完成全新安装并跑通 8 个阶段。
P47 第一次脚本内启动时，重连后的第一次流量探测出现一次 `forwarded=false`，
复跑即恢复；现在对重连后的流量探测做最多 3 次、每次间隔 2 秒的有限重试，
三次都失败仍然报错。默认 7.4 GB AVD 路径、arm64 真机和 Doze 要求不变。

P53 回归汇总确认上述 preflight/E2E 断言仍有效，并补两条边界：`--serial`
复用已连接设备时不再要求 emulator 二进制/AVD；指定 `--data-image` 时磁盘
守卫检查镜像所在文件系统。用例见
`tests/contract/android_emulator_boundaries_test.go`，结论见
[`docs/acceptance/p53-android-regression.md`](acceptance/p53-android-regression.md)。

P49 在 `main` `d2216df` 上用同一小磁盘路径复跑，第一次运行在断流阶段复现
`sendto failed: ENETUNREACH`：`Disconnect()` 关闭 fd 后 Android 有时会移除
demo 路由，旧 demo 只记录 `traffic probe failed`，脚本等不到
`traffic probe complete ... forwarded=false` 而超时。修复后 demo 统计每个
datagram 的发送错误，仍读取全局计数并输出
`traffic probe complete ... send_errors=N ... forwarded=...`；断流断言保持
`forwarded=false`。修复后两次复跑均 PASS（`traffic_packets=1494`/`1998`、
`reconnect_traffic_packets=1998`），证明这是探测口径问题而非数据面回退。
`TestAndroidStreamLossProbeReportsUnreachableRoute` 固定日志契约；默认
7.4 GB AVD、arm64 真机和 Doze 要求不变。

## 2. 已覆盖（对照 issue #11）

| issue #11 范围 | 已覆盖内容 | 证据 / 入口 | 状态 |
|---|---|---|---|
| 1. `tunio` fd 接入 | `internal/tunio/fd.go`（`linux \|\| android`）提供 `OpenFD`；Android 侧只用 VpnService fd，不经过设备名 | `TestOpenFDReadsRawFrameWithoutPacketInfo`、`TestOpenFDWritesRawFrame`、`TestOpenFDShortBufferDoesNotConsumePacket` | **PASS（主机）** |
| 1. gomobile facade | `mobile/tuncake` 负责 `Start`/`Rebuild`/`Disconnect`/`Stop` 与状态 JSON；demo 通过 `VpnService.establish()` 把 fd 交给 Go | `TestServiceCriticalPath`、`TestReconnectAfterStreamLoss`、`TestEngineForwardsAcrossRebuild` | **PASS（主机）** |
| 1. Android 系统集成 | x86_64 AVD 上真实执行 `ParcelFileDescriptor` → engine → 同一 fd 写回 | `scripts/e2e-android-emulator.sh` → `scripts/e2e-android.sh`；P42/P47 报告 `dist/android-emulator-report.md` | **PASS（模拟器）** |
| 2. 包边界 / MTU | 无 PI 头、每次读写一个 L3 包、短缓冲不消费包；`Builder` MTU 1500，引擎按 MTU 分配缓冲 | 上述 `OpenFD` 用例；模拟器日志 `tunnel ready ... mtu=1500` | **PASS（主机 + 模拟器）** |
| 3. 生命周期：断流 | app 触发 `disconnect()` 后 supervisor 仍存活、`last_error` 暴露、Traffic 必须 `forwarded=false` | `TestReconnectAfterStreamLoss`；模拟器 `disconnected engine running=true` + 负向 traffic 断言 | **PASS（主机 + 模拟器）** |
| 3. 生命周期：重连 | `establish()` 新 fd → `rebuild(newFd)`，`last_error` 清空、计数从新代际开始、Traffic 恢复 `forwarded=true` | 同一用例；模拟器 `reconnected engine around fd=117` + `reconnect=true` | **PASS（主机 + 模拟器）** |
| 3. 生命周期：fd 代际 | Rebuild fd 不丢配置，旧代际关闭；Stop 后 `running=false` 且无残留错误 | `TestEngineForwardsAcrossRebuild`、`TestDisconnectReconnectLifecycle`；模拟器 `rebuilt engine around fd=119`、`stopped engine running=false` | **PASS（主机 + 模拟器）** |
| 4. 示例工程 | 最小 VpnService demo 含 Start/Traffic/Disconnect/Reconnect/Rebuild/Stop smoke action；AAR 与通用 APK 可构建 | `android/README.md`、`scripts/build-android-aar.sh`、`(cd android && ./gradlew :app:assembleDebug)` | **PASS（打包 + 模拟器）** |
| 5. CI | Linux 主机全量测试；`android/arm64` cross build/vet/test compile | `.github/workflows/android.yml`（`go-tests` + `android-arm64`） | **PASS（CI）** |
| 6. 文档 | 平台矩阵、E2E 判据、安装冒烟、Evidence 模板和本覆盖清单互链 | `docs/PLATFORMS.md` §2–8、`docs/acceptance/android-e2e.md`、`docs/platform-smoke.md`、`docs/platform-install-smoke.md` | **PASS** |

## 3. 未覆盖 / 未验证

| 项目 | 为什么还没覆盖 | 当前状态 | 解除条件 |
|---|---|---|---|
| arm64 真机完整路径 | 没有 arm64 手机或 arm64 self-hosted runner；x86_64 AVD 不能替代 | **BLOCKED** | 提供 arm64 设备，执行 §5 的真机命令并回填 logcat/截图 |
| 首次 VPN 授权弹窗 | 模拟器用 `appops set ... ACTIVATE_VPN allow` 绕过 `VpnService.prepare()` | **BLOCKED** | 在真机上人工确认一次授权，记录弹窗前后状态 |
| 系统主动撤销 / Always-on VPN | 脚本只覆盖 app 主动 `disconnect()`；未触发系统 `onRevoke()` | **NOT RUN** | 增加系统撤销、Always-on、锁定 VPN 场景 |
| 后台冻结 / Doze / 省电 | 模拟器默认在线、前台运行；未做 `deviceidle force-idle` 或省电模式 | **NOT RUN** | 真机 + `adb shell dumpsys deviceidle force-idle`、`adb shell cmd power set-mode 1` |
| 单核 pps / 队列时延基线 | 模拟器共享 CPU 且无真实射频，数字不可用于容量声明 | **NOT RUN** | 按 `PLATFORMS.md` §6 在 arm64 真机上测 64/512/1500 B、10k/50k pps、Doze 开关 |
| 0.2.2 → 0.3.0 升级 / 回滚 / 卸载清理 | 模拟器只做 0.3.0 全新安装；没有旧版本设备和旧数据 | **BLOCKED** | 在真机安装 0.2.2 后覆盖升级，再 `adb install -d` 回滚并卸载复查 |
| 默认路由 / 整机流量 | demo 只把 `10.8.0.0/24` 路由进 TUN，不做上游转发 | **N/A（范围外）** | 先完成 fwdstack 上游转发，再改 `addRoute("0.0.0.0", 0)` |
| fwdstack 组合路径 | `internal` 导入边界未解决，尚无 `fwdstack` 侧适配器 | **N/A（接口预留）** | 导出公共 facade，按 `PLATFORMS.md` §7 实现适配器并做组合 E2E |
| 模拟器 E2E 进入 CI | 托管 runner 没有 `/dev/kvm`，启动模拟器不现实 | **NOT RUN** | 使用带 KVM 的 self-hosted runner，或 nightly 模拟器任务 |
| arm64 AVD | 当前只安装了 `google_atd/x86_64`；arm64 镜像在 x86 主机上不可用 | **N/A** | 优先用真机；如必须用 AVD，改到 arm64 主机 |

## 4. 下一步

### P0：解除真机验收阻塞

1. 提供一台 arm64 真机或 arm64 self-hosted runner，按 §5 执行
   `scripts/e2e-android.sh --serial <serial>`，保存 `started engine`、
   `tunnel ready`、`forwarded=true/false`、`reconnected`、`rebuilt`、`stopped`
   日志和状态面板截图。
2. 人工完成首次 VPN 授权弹窗，再补 0.2.2 → 0.3.0 升级、回滚和卸载清理；
   把结果回填到 `docs/platform-smoke.md` 的 A9/A10、
   `docs/platform-install-smoke.md` 的 A-I4/A-I6/A-I7/A-I8 和
   `docs/acceptance/README.md` 的结果索引。

### P1：让模拟器路径可稳定复跑

3. [x] 加固 `scripts/e2e-android-emulator.sh`：P45 给启动等待加
   `--boot-timeout` 并在 emulator 提前退出时打印 log 尾部；P46 在启动前
   校验 APK 的 `x86_64` slice 和 AVD 文件系统可用空间（默认下限
   `7400 MB`，`--min-free-mb` / `ANDROID_EMULATOR_MIN_FREE_MB` 可调）；
   P47 增加 `--data-image` / `--partition-size` / `--sdcard-size`，小磁盘
   构建机可用 1 GiB data image 跑完整路径。重连后的流量探测增加最多 3 次
   有限重试，避免 `establish()` 后的短暂 settle 被误判为回归；P49 又让
   断流负向探测在路由被移除、`sendto` 返回 ENETUNREACH 时仍输出
   `send_errors` 与 `forwarded=false`。
4. [ ] 在带 KVM 的 self-hosted runner 上增加 nightly/手动模拟器任务，上传
   `dist/android-emulator-report.md` 与 `.e2e.log` 作为 CI artifact。
5. [ ] 扩展关键路径：系统 `onRevoke()`、Always-on VPN、`force-stop` 后重启、
   Doze/省电模式；`appops` 只保留为 CI 快捷方式，不作为真机授权证据。

### P2：性能与组合路径

6. 在 arm64 真机上按 `PLATFORMS.md` §6 补单核 pps、包长矩阵、队列时延和
   Doze 对比，报告必须注明 SoC、核编号、Android/ROM 和充电状态。
7. 推进 fwdstack 适配器（公共 facade + 注入 `PacketSink`），完成后再验证
   默认路由和整机流量；在那之前不要把 demo 的 `10.8.0.0/24` 结果表述为
   “整机 VPN 通过”。
8. 每次真机/模拟器执行后同步更新本文与
   [`docs/acceptance/android-e2e.md`](acceptance/android-e2e.md)，保持
   “已覆盖/未覆盖”与证据一致。

## 5. 复现入口

x86_64 模拟器（P42/P47 已验证；需要 KVM 与 Android SDK/NDK；默认 AVD 需要
至少 7.4 GB 可用磁盘）：

```bash
export ANDROID_HOME=$HOME/Android/Sdk
export ANDROID_NDK_HOME=$ANDROID_HOME/ndk/<version>
export ANDROID_AVD=ci35                       # 已创建的 x86_64 AVD

scripts/e2e-android-emulator.sh
# 报告：dist/android-emulator-report.md（同目录保留 .emulator.log / .e2e.log）
```

小磁盘构建机（P49 实测，1 GiB data image，磁盘下限自动降为
`partition + 500 MB`）：

```bash
scripts/e2e-android-emulator.sh \
  --data-image /tmp/p49-userdata.img \
  --partition-size 1024 \
  --sdcard-size 64
```

arm64 真机（仍需执行并回填）：

```bash
export ANDROID_HOME=$HOME/Android/Sdk
export ANDROID_NDK_HOME=$ANDROID_HOME/ndk/<version>
export ANDROID_SERIAL=<arm64-serial>

scripts/e2e-android.sh
```

没有设备时的主机侧等价检查：

```bash
go test ./mobile/tuncake -run 'CriticalPath|Reconnect' -v -count=1
go test ./tests/integration -run AndroidFD -v -count=1

GOOS=android GOARCH=arm64 CGO_ENABLED=0 go build ./...
GOOS=android GOARCH=arm64 CGO_ENABLED=0 go test -exec=true -count=1 ./...
```

## 6. 相关文档

| 文档 | 用途 |
|---|---|
| [`docs/acceptance/android-e2e.md`](acceptance/android-e2e.md) | 8 阶段判据、logcat 证据、断流/重连、人工兜底、Evidence 模板 |
| [`docs/platform-smoke.md`](platform-smoke.md) | A1–A11 接入冒烟状态与 issue #11 逐项对照 |
| [`docs/platform-install-smoke.md`](platform-install-smoke.md) | AAR/APK、安装、授权、升级/回滚门禁 |
| [`docs/PLATFORMS.md`](PLATFORMS.md) | Android fd/MTU/生命周期说明、性能口径、fwdstack 边界 |
| [`android/README.md`](../android/README.md) | AAR/APK 构建与 demo 使用 |
| [`scripts/e2e-android-emulator.sh`](../scripts/e2e-android-emulator.sh) | x86_64 AVD 一键入口（构建、启动、app-op、复用真机断言） |
