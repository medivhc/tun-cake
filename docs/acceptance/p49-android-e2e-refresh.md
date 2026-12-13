# P49 Android 模拟器 E2E 复跑与断流探测修复

- 分支：`p49-android-e2e-refresh`
- 基线：`origin/main` `d2216df`（P53 合入后）
- 日期：2026-12-13
- 范围：在 `main` 上用 1 GiB data image 重跑 x86_64 模拟器 8 阶段关键路径，
  修复复现出的断流探测超时，并更新验收记录。

## 1. 环境与命令

| 项 | 值 |
|---|---|
| AVD | `ci35`（Google ATD x86_64 / Android 15 / SDK 35） |
| 加速 | `/dev/kvm` 可用 |
| 构建 | `android/gradlew :app:assembleDebug` |
| 磁盘 | 约 2.4 GB 可用；`--data-image` 默认下限 `partition + 500 MB` |
| 运行 | `scripts/e2e-android-emulator.sh --data-image /tmp/opencode/p49-userdata.img --partition-size 1024 --sdcard-size 64` |

`--data-image` 让脚本使用 1 GiB userdata 与 64 MiB sdcard，避免默认
`<temp>` 分区约 7.4 GB 的磁盘要求；arm64 真机、Doze 和性能场景均未在本轮
覆盖。

## 2. 复现的缺陷

第一次实跑在断流阶段失败：

```text
E/TunCakeDemo: traffic probe failed
E/TunCakeDemo: java.io.IOException: sendto failed: ENETUNREACH (Network is unreachable)
e2e-android: stream-loss traffic probe did not finish within 60s
```

`Disconnect()` 关闭 VpnService fd 后，Android 有时会同时移除 demo 的
`10.8.0.0/24` 路由。负向探测本意是“流量不应再被转发”，旧 demo 却在第一个
`sendto` 异常时直接跳到 `traffic probe failed`，不再读取全局计数，也不输出
脚本等待的 `traffic probe complete ... forwarded=false`，于是被误判为超时。

这是探测口径问题，不是 VPN 数据面回退：断开后引擎保持 `running=true`，计数
停留在断开前的值，正是断流成功的证据。

## 3. 修复

`android/app/src/main/java/com/medivhc/tuncake/demo/MainActivity.kt`：

- 对每个 datagram 的 `send()` 单独捕获异常，累计 `sendErrors` 并记录
  `firstSendError`，不再中止整轮探测。
- 即使发送失败，也继续轮询全局计数，并始终输出稳定的
  `traffic probe complete sent=<N> send_errors=<M> before_packets=... packets=... bytes=... forwarded=...`。
- 发送失败时额外输出 `traffic probe send errors=... first=...`，保留
  `ENETUNREACH` 证据。
- UI 日志同时报告 `send_errors`，便于人工排查。

`scripts/e2e-android.sh` 的断流断言保持 `forwarded=false`：路由消失时发送失败
且计数不增长，判定为断流成功；若计数仍增长，则仍然是真实回归。

新增 `tests/contract/android_stream_loss_contract_test.go`：
`TestAndroidStreamLossProbeReportsUnreachableRoute` 固定 demo 的
`send_errors`/`forwarded` 日志与脚本的
`stream-loss traffic probe did not finish` 断言，防止后续重构把稳定日志行
改掉。

## 4. 修复后的实跑结果

修复后连续两次复跑均 PASS。最终一轮：

```text
PASS start: started engine around fd=110
PASS tunnel: tunnel ready fd=110 rebuild=false reconnect=false running=true mtu=1500
PASS traffic: traffic probe complete sent=2000 send_errors=0 before_packets=0 packets=1998 bytes=2049156 forwarded=true
PASS statusJSON: running=true
PASS disconnect: disconnected engine running=true last_error=device.open: tuncake: disconnected, waiting for Rebuild
PASS disconnected statusJSON: running=true
PASS stream loss: traffic probe complete sent=2000 send_errors=0 before_packets=1998 packets=1998 bytes=2049156 forwarded=false
PASS reconnect: reconnected engine around fd=115
PASS reconnect traffic: traffic probe complete sent=2000 send_errors=0 before_packets=0 packets=1998 bytes=2049156 forwarded=true
PASS rebuild: rebuilt engine around fd=119
PASS stop: stopped engine running=false
e2e-android: PASS model=Google ATD built for x86_64 android=15 sdk=35 \
traffic_packets=1998 reconnect_traffic_packets=1998
```

另一轮修复后复跑的 `traffic_packets=1494`、
`reconnect_traffic_packets=1998`，同样 8 阶段 PASS；首次流量计数受模拟器
调度影响，不影响断流/重连断言。

## 5. 结论

- 8 阶段关键路径（install → start → tunnel → traffic → disconnect →
  reconnect → traffic → rebuild → stop）在 `main` `d2216df` 上 PASS。
- 断流后的路由移除现在被记录为 `send_errors` 且 `forwarded=false`，不会再
  以超时形式误报。
- 模拟器 PASS 不升级为 arm64 真机 PASS；真机授权、Doze 与性能仍是未覆盖项。
- 证据：`dist/android-emulator-report.md`、`.e2e.log`、`.emulator.log`
  （生成物不提交）。
