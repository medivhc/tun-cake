# P53 Android 预检与 E2E 回归汇总

- 分支：`p53-android-regression`
- 基线：`origin/main@f475c09`（P46/P47 已合入）
- 日期：2026-12-13
- 范围：复核 Android x86_64 模拟器 preflight 与 8 阶段 E2E 结果，补两条边界回归。

## 1. 回归汇总

| 阶段 | 交付 | 回归结论 |
|---|---|---|
| P46 preflight | 启动前构建双 ABI APK、校验 `lib/x86_64/libgojni.so`、检查 AVD 可用磁盘（默认 `7400 MB`，`--min-free-mb` / `ANDROID_EMULATOR_MIN_FREE_MB` 可调，`0` 关闭） | 保持有效：缺 ABI 或磁盘不足仍在 emulator 启动前失败；`--serial` 复用设备不检查默认 AVD 磁盘 |
| P47 E2E | `--data-image` / `--partition-size` / `--sdcard-size`，显式 data image 时默认磁盘下限降为 `partition + 500 MB`；重连后流量探测最多 3 次、每次间隔 2 秒 | 保持有效：1 GiB data image 在 `ci35`（Google ATD x86_64 / Android 15 / SDK 35）跑完 8 阶段，`traffic_packets=3753`、`reconnect_traffic_packets=1998`；P42 的 `3980/1997` 仍作为首次模拟器 PASS 证据保留 |
| 未覆盖项 | arm64 真机、首次 VPN 授权弹窗、系统撤销/Always-on、Doze、性能、fwdstack | 状态不变：arm64 真机 `BLOCKED`，Doze/性能 `NOT RUN`，fwdstack `N/A（接口预留）`；模拟器 PASS 不升级为真机 PASS |

结论：P46/P47 合入后的 Android 预检与 E2E 证据一致，可继续作为模拟器路径的
验收基线；arm64 真机与 Doze/性能仍是 P0/P2 缺口。

## 2. 本轮发现并修复的边界缺陷

### 2.1 `--serial` 复用设备不应要求 emulator 二进制

旧 preflight 在判断是否复用已连接设备之前就要求
`$SDK/emulator/emulator` 存在。设备农场或 CI runner 常只保留
`platform-tools/adb`，复用 `--serial` 时本不需要 emulator 包，却会在
启动前被拒绝。

修复：先检查 adb 并探测 `get-state`；只有需要启动 AVD 的分支才要求
emulator 二进制并检查 AVD/磁盘。

### 2.2 `--data-image` 的磁盘守卫应检查镜像所在文件系统

旧实现无论是否指定 `--data-image` 都检查 `ANDROID_AVD_HOME`。显式 data image
可能位于另一块盘（P47 使用 `/tmp/p47-userdata.img`），真正需要空间的路径是
镜像所在目录；检查默认 AVD home 可能放过已满的 `/tmp`，或反过来误报。

修复：指定 `--data-image` 时，磁盘守卫改用 `dirname "$DATA_IMAGE"`；未指定时
仍检查 AVD home。默认下限计算与显式 `--min-free-mb` 优先级不变。

## 3. 新增边界用例

`tests/contract/android_emulator_boundaries_test.go`：

| 用例 | 边界 |
|---|---|
| `TestAndroidEmulatorReuseDoesNotRequireEmulatorBinary` | 伪造 SDK 只有 `platform-tools/adb`、无 emulator；`--serial` 复用必须进入 reuse 分支，不能以 `emulator not found` 退出 |
| `TestAndroidEmulatorDataImageUsesItsOwnFilesystemForDiskGuard` | 伪造 `df` 让 AVD home 显示 200000 MB、data image 目录显示 100 MB；`--data-image` + `--partition-size 512`（默认下限 1012 MB）必须在启动前因 data image 文件系统不足失败 |

两条用例先于修复稳定失败（分别报 `emulator not found`、`200000 MB free on
.../HIGH/avd`），修复后通过。

## 4. 验证

```bash
gofmt -l .
go build ./...
go vet ./...
go test -count=1 ./...
bash -n scripts/e2e-android.sh scripts/e2e-android-emulator.sh
GOOS=android GOARCH=arm64 CGO_ENABLED=0 go build ./...
GOOS=android GOARCH=arm64 CGO_ENABLED=0 go test -exec=true -count=1 ./...
```

结果见本轮提交与 `docs/ROADMAP.md` §1.17：

- `gofmt -l .` 无输出，`bash -n` 通过；
- `go build ./...`、`go vet ./...`、`go test -count=1 ./...` 全绿；
- `GOOS=android GOARCH=arm64 CGO_ENABLED=0` 的 build 与
  `go test -exec=true` 全绿；
- 两条新增边界用例修复后通过，原有 Android preflight/E2E 契约测试
  （`TestAndroidEmulatorPreflightFailsFast`、`TestAndroidEmulatorE2EContract`、
  `TestAndroidE2EStatusLedgerContract`）保持通过。

设备侧结论不变：x86_64 模拟器 PASS（沿用 P47 实跑证据），arm64 真机
`BLOCKED`。
