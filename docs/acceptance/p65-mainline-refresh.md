# P65 主线续段：Windows 冒烟与 Android E2E 回归

> 分支：`p65-mainline-refresh` · 基线：`origin/main` `6b02bff`（P64 已合入）·
> 版本：`0.4.0`（未变更）
> 固定用例：`TestP65MainlineRefreshContract`
> 关联：[0.4.0 发布前清单](../release-checklist.md)、
> [Windows 冒烟验收](../acceptance-windows.md)、
> [Android 冒烟验收](../acceptance-android.md)、
> [P64 适配器身份](p64-platform-support.md)

P65 在 P64 合入后的最新 `main` 上复跑 Windows 构建机/打包冒烟与 Android
x86_64 模拟器 E2E，并刷新 0.4.x 发布核对表和验收记录。本轮只做主线回归与
证据回填，不改版本、配置、CLI、数据面或目标机状态。

## 1. 基线

| 项 | 值 |
|---|---|
| `origin/main` | `6b02bff`（`merge: origin/p64-next into main`） |
| 上一轮主线 | P64 `1c6268b`（Wintun 确定性适配器 GUID） |
| 版本 | `0.4.0` |
| 分支 | `p65-mainline-refresh` |
| 变更范围 | 验收脚本复跑、验收记录/发布清单/平台说明刷新，无运行时代码变更 |

## 2. Windows 冒烟

命令：

```sh
scripts/acceptance-windows.sh
```

结果：**PASS_WITH_BLOCKED**，生成
[`docs/acceptance-windows.md`](../acceptance-windows.md)。

| 项 | 结果 |
|---|---|
| W0 tools | PASS（Linux 构建机，Wine 未安装） |
| W1 platform-sources / cross-build / cross-vet | PASS |
| W2 test-compile | PASS（23 个 `windows/amd64` 测试二进制） |
| W3/W6 host-tests | PASS（fake-ring + clock + contract） |
| W4 daemon-pe / tunbench-pe | PASS（PE32+ amd64，`0.4.0` 内嵌） |
| W5 package / package-zip / artifacts | PASS（`tun-cake-0.4.0-windows-amd64.zip`） |
| W3/W6 wine-tests | SKIP（Wine 未安装；原生执行交给 `windows-latest`） |
| W7 real-wintun | **BLOCKED**（需要 Windows 10/11 + 管理员 + 匹配 `wintun.dll`） |

## 3. Android E2E

命令（构建机可用磁盘不足 7.4 GiB，使用 1 GiB 持久 data image）：

```sh
ANDROID_AVD_HOME="$HOME/.android/avd" \
ANDROID_EMULATOR_DATA_IMAGE=/tmp/opencode/p65-avd-data.img \
ANDROID_EMULATOR_PARTITION_MB=1024 \
scripts/acceptance-android.sh --emulator
```

结果：**PASS_WITH_BLOCKED**，生成
[`docs/acceptance-android.md`](../acceptance-android.md)。

| 项 | 结果 |
|---|---|
| A1 android-cross-build / cross-vet | PASS |
| A2 android-test-compile | PASS |
| A5 android-aar | PASS（2,155,544 B，含 arm64/x86_64 成员） |
| A8 android-emulator | **PASS**（Google ATD x86_64 / Android 15 / SDK 35） |
| A10 android-real-device | **BLOCKED**（无 arm64 真机/arm64 AVD） |

模拟器 8 阶段关键路径：安装 → 启动 → 隧道 → 流量 → 断流 → 重连 → 流量 →
重建 → 停止。原始报告中的 `traffic_packets=3196`、
`reconnect_traffic_packets=1998`；报告为 `dist/android-emulator-report.md`
（生成物不提交）。

## 4. 状态边界

| 场景 | 本轮结果 | 说明 |
|---|---|---|
| A8 x86_64 模拟器 | **PASS（模拟器）** | P65 重新启动 AVD 并跑通 8 阶段；不覆盖 arm64 真机 |
| W7 真实 Wintun | **BLOCKED** | 无 Windows 10/11 管理员主机与匹配 `wintun.dll` |
| A9 性能/Doze | **NOT RUN** | 无 arm64 真机，未执行 `taskset`/Perfetto/Doze |
| A10 arm64 真机 | **BLOCKED** | 无 arm64 设备或 arm64 AVD |
| W-S3/W-S8 目标机项 | **BLOCKED（目标机）** | P64 只补主机侧身份前置条件，仍需 Windows 目标机日志 |

构建机、模拟器和打包 PASS 都不升级为目标机 PASS。

## 5. 验证

```sh
gofmt -l .
bash -n scripts/*.sh
go build ./...
go vet ./...
go test -count=1 ./...
go test ./tests/contract -count=1 -v
```

主机结果（2026-12-14，`p65-mainline-refresh`）：

- `gofmt -l .` 无输出，`bash -n scripts/*.sh` 通过，`go build ./...` 与
  `go vet ./...` 通过。
- `go test -count=1 ./...`：24 个测试包 `ok`，0 FAIL。
- `go test ./tests/contract -count=1 -v`：120 PASS / 0 FAIL，含新增
  `TestP65MainlineRefreshContract`。
- `GOOS=windows GOARCH=amd64 go build ./...` 与
  `go test -exec=true ./internal/tunio` 通过。
- `GOOS=android GOARCH=arm64`（NDK clang）`go build ./...` 通过。
- Windows 验收与 Android 模拟器结果见 §2/§3；目标机项保持
  `BLOCKED` / `NOT RUN`。

## 6. 结论

P65 在最新 `main` `6b02bff` 上确认 Windows 构建机/打包冒烟仍为
`PASS_WITH_BLOCKED`，Android x86_64 模拟器 E2E 重新为 PASS，并刷新
`docs/release-checklist.md`、`docs/acceptance-windows.md`、
`docs/acceptance-android.md` 与平台说明。W7/A9/A10 没有升级，版本仍为
`0.4.0`。
