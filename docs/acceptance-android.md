# Android / VpnService 冒烟验收（P56）

> 生成：2026-12-13T11:11:51Z · 分支 `p56-win-android-acceptance` · 基线提交 `cb568845ad05` · 版本 `0.3.0`
> 入口：`scripts/acceptance-android.sh`（内部调用 `scripts/smoke-platforms.sh`）
> 关联：https://github.com/medivhc/tun-cake/issues/11
> 上游：[android-e2e.md](android-e2e.md)、[acceptance/android-e2e.md](acceptance/android-e2e.md)、[release-checklist.md](release-checklist.md)
> 结果：**PASS_WITH_BLOCKED**

## 1. 环境

| 项 | 值 |
|---|---|
| 宿主 | Linux 5.15.0-139-generic x86_64 |
| Go | go1.23.1 |
| 分支 | `p56-win-android-acceptance` |
| 基线提交 | `cb568845ad05` |
| 版本 | `0.3.0` |
| 工作区 dirty（运行前） | true |
| 原始报告 | `dist/acceptance-android-smoke.json` |
| 复现命令 | `scripts/acceptance-android.sh` |

## 2. 冒烟结果

| 状态 | ID | 检查 | 证据 |
|---|---|---|---|
| PASS | A1 | android-cross-build | ok |
| PASS | A1 | android-cross-vet | ok |
| PASS | A2 | android-test-compile | ok   github.com/medivhc/tun-cake/tests/integration 0.000s |
| PASS | A5 | android-aar | 2149822 bytes; 6 entries |
| SKIP | A8 | android-emulator | not requested; pass --android-emulator to boot the x86_64 AVD |
| BLOCKED | A10 | android-real-device | no ANDROID_SERIAL/--android-serial; arm64 device acceptance remains BLOCKED |

## 3. 阻塞与未覆盖项

A8 只有显式传入 `--emulator` 才会启动 x86_64 AVD；否则沿用 `docs/acceptance/p49-android-e2e-refresh.md` 的模拟器 PASS。A10 需要 arm64 真机/arm64 AVD、adb 与首次 VPN 授权，执行入口是 `scripts/e2e-android.sh`。A9（单核 pps/Doze）仍为 NOT RUN，模拟器 PASS 不升级为真机 PASS。

| ID | 状态 | 原因 |
|---|---|---|
| A8 | SKIP | not requested; pass --android-emulator to boot the x86_64 AVD |
| A10 | BLOCKED | no ANDROID_SERIAL/--android-serial; arm64 device acceptance remains BLOCKED |

## 4. 口径

- 构建机交叉编译、测试编译、打包和主机侧测试 **不等于** 目标平台运行。
- `BLOCKED` / `SKIP` / `NOT RUN` 不写成 `PASS`；解除条件与入口保持在上游文档。
- A3/A4/A7 由仓库级 `go test ./...`（含 `mobile/tuncake`、`tests/integration`、`tests/contract`）覆盖；A5 的 AAR 由 `scripts/build-android-aar.sh` 重建并检查成员；APK 的版本/ABI 由 `android/app/build.gradle.kts` 与 Gradle 构建保证。
- 记录反映运行时的分支与基线提交；后续提交不会回写本文件，复核时以“复现命令”重跑为准。
- 本文件由验收脚本生成，结果表来自同一次冒烟运行；原始 JSON 在 `dist/`，不提交。
