# 平台覆盖复核：issue #10 / #11（tc-next-platform）

> 日期：2026-12-14 · 分支 `tc-next-platform` · 基线 `origin/main` `d3abb86`
> 版本 `0.4.0` · Android `versionCode=7`、`versionName=0.4.0`
> 关联：[Issue #10 W-30 Windows/wintun](https://github.com/medivhc/tun-cake/issues/10)、
> [Issue #11 W-31 Android VpnService fd](https://github.com/medivhc/tun-cake/issues/11)
> 覆盖台账：[platform-coverage-ledger.md](platform-coverage-ledger.md)
> 闭环判据：[../platform-closure.md](../platform-closure.md)

本轮只做验收覆盖走查与文档/契约补齐，不改运行时代码、CLI 默认值、指标或
版本。目标机状态保持不变：W7 `BLOCKED`、A9 `NOT RUN`、A10 `BLOCKED`。

## 1. 走查范围

从 `docs/platform-smoke-matrix.md`、`docs/platform-smoke.md`、
`docs/platform-install-smoke.md`、`docs/platform-closure.md` 和
`docs/acceptance/` 出发，逐项核对：

- 19 个 canonical 接入冒烟行（W1–W8、A1–A11）；
- 23 个 issue #10/#11 场景行（W-S1–W-S9、A-S1–A-S14）；
- 17 个安装/升级/回滚行（W-I1–W-I8、A-I1–A-I9）；
- 生成记录 `docs/acceptance-windows.md` / `docs/acceptance-android.md`；
- 契约测试、状态快照与文档链接。

## 2. 走查发现的缺口

| # | 缺口 | 影响 |
|---|---|---|
| 1 | `W-I`/`A-I` 安装行没有进入主矩阵或 D5 映射 | 关闭判据 D5 只写“W-I1–W-I8 完成”，无法逐行核对证据与解除条件 |
| 2 | 缺少一张逐场景执行/证据台账 | 23 个场景行只有一句状态，没有命令、断言、证据字段和解除条件 |
| 3 | `platform-install-smoke.md` 的安装证据仍是 0.3.0 | 当前 0.4.0 的 zip/AAR/APK 数字与版本没有落点 |
| 4 | 生成的验收记录只覆盖 canonical 检查 | `acceptance-windows.md` / `acceptance-android.md` 不覆盖 23 个场景行或安装行 |
| 5 | 产物数字漂移 | 矩阵 `A-S13` 仍是 4,379,529 B / 12,506,689 B；安装文档仍写 0.3.0 的 4,379,914 B / 8,587,153 B |
| 6 | 文档基线与日期过期 | 矩阵仍写 2026-12-13/`63b42be`；安装文档仍以 0.3.0 为主 |
| 7 | D5 未映射到具体 W-I/A-I 行 | `platform-closure.md` 无法说明安装门禁到底完成了哪几行 |

## 3. 本轮修改

- 新增 [`platform-coverage-ledger.md`](platform-coverage-ledger.md)：
  - §2 19 个 canonical 行；
  - §3.1/§3.2 23 个场景行；
  - §4.1/§4.2 17 个 W-I/A-I 安装行；
  - 每行给出执行入口、期望断言、证据落点、当前状态和解除条件；
  - §5 把 W7、A9、A10 三个目标机缺口与依赖场景/安装行对齐；
  - §6 固定本轮产物快照。
- `docs/platform-smoke-matrix.md`：基线/日期更新到 `d3abb86`/2026-12-14；
  增加台账入口；`A8`、`A-S13`、`A-S14` 更新到本轮模拟器与产物数字；
  §4 维护规则加入台账。
- `docs/platform-install-smoke.md`：总览与 §3.1/§4.1 更新到 0.4.0；
  新增 §3.5/§4.5 的 0.4.0 构建机证据；§3.2/§4.2 保留 0.3.0 历史证据；
  §4.4 升级/回滚改为 0.3.0 ↔ 0.4.0（`versionCode 6 ↔ 7`）。
- `docs/platform-closure.md`：D5 明确映射到 W-I/A-I 行；§4 同时索引
  canonical、场景和安装三组行；新增本轮复核说明。
- `docs/platform-smoke.md`、`docs/platform-acceptance.md`、
  `docs/acceptance/README.md`、`docs/known-issues.md`：更新当前基线、
  产物数字、A8 证据和台账/记录链接。
- 新增 `tests/contract/tc_next_platform_contract_test.go`：固定台账行数、
  ID 覆盖、状态词、矩阵/安装文档链接与目标机状态不变式。

## 4. 本轮复跑证据

### 4.1 Windows 构建机/打包

命令：`scripts/acceptance-windows.sh`（基线 `d3abb86`）。

结果：`PASS_WITH_BLOCKED`。

```text
win-smoke: PASS host-tests         host fake-ring + clock + contract tests ok
win-smoke: PASS daemon-pe          PE32+ amd64, version 0.4.0 embedded
win-smoke: PASS package            scripts/release.sh built tun-cake-0.4.0-windows-amd64.zip
win-smoke: PASS package-zip        zip layout ok, both exe PE32+ amd64, WINDOWS.txt notes DLL/elevation
win-smoke: BLOCKED real-wintun     needs Windows 10/11 + administrator + matching wintun.dll
```

| 字段 | 值 |
|---|---|
| zip | `dist/windows-smoke/tun-cake-0.4.0-windows-amd64.zip` |
| 大小 | 4,215,490 B |
| SHA-256 | `f479af39d4e5a6fffa3ddefb40cd9ce8ecb2c3404c4131151b502c9edcc81c28` |
| W7 | `BLOCKED`；没有 Windows 10/11、管理员权限和匹配 `wintun.dll` |

zip 内含 `docs/`，文档改动后重新打包会改变大小与 SHA-256；权威值在
`dist/windows-smoke/release-manifest.txt`。Wine 缺失记 `SKIP`；原生 Windows
执行仍交给 `windows-latest` CI。构建机 PASS 不升级为 W7 PASS。

### 4.2 Android 构建 + x86_64 模拟器

命令：
`ANDROID_TARGETS=android/arm64,android/amd64 scripts/acceptance-android.sh --emulator`
（基线 `d3abb86`，AVD `ci35`）。

结果：`PASS_WITH_BLOCKED`。

```text
platform-smoke: PASS android-cross-build   ok
platform-smoke: PASS android-cross-vet     ok
platform-smoke: PASS android-test-compile  ok
platform-smoke: PASS android-aar           4393821 bytes; 7 entries
platform-smoke: PASS android-emulator      8 阶段 PASS
platform-smoke: BLOCKED android-real-device no ANDROID_SERIAL/--android-serial
```

| 产物 | 值 |
|---|---|
| AAR | 4,393,777 B；7 条目；`classes.jar` + arm64/x86_64 `libgojni.so`（验收脚本测得 4,393,821 B，差异来自 zip 时间戳） |
| APK | 12,576,385 B；`versionCode=7`；`versionName=0.4.0`；`arm64-v8a`+`x86_64` |
| 包名 | `com.medivhc.tuncake.demo` |
| 模拟器 | Google ATD x86_64 / Android 15 / SDK 35 |
| traffic | `traffic_packets=1998`、`reconnect_traffic_packets=3992` |

8 阶段：install → start → tunnel → traffic → disconnect → reconnect →
reconnect traffic → rebuild → stop，全部 PASS。A10 仍为 `BLOCKED`；
模拟器 PASS 不升级为 arm64 真机 PASS。

首次复跑在 `/tmp/opencode` 只剩约 1.3 GB 时被 emulator 的磁盘预检拒绝
（`Your device does not have enough disk space`），清理旧构建缓存后重跑
PASS。这是宿主磁盘问题，不是平台失败；失败尝试没有写入验收结论。

### 4.3 目标机状态

| 行 | 状态 | 原因 |
|---|---|---|
| W7 / W-S9 | `BLOCKED` | 没有 Windows 10/11、管理员权限、匹配 `wintun.dll` |
| A9 / A-S9 / A-S10 | `NOT RUN` | 没有 arm64 真机、Perfetto/`taskset`、Doze 场景 |
| A10 / A-S11 / A-S12 | `BLOCKED` | 没有 arm64 真机/AVD、首次 VPN 授权 |
| W-I5–W-I8 | `BLOCKED` | 依赖 Windows 目标机 |
| A-I4、A-I6–A-I8 | `BLOCKED` | 依赖 arm64 设备与人工授权 |

## 5. 文档与契约检查

```bash
gofmt -l .
bash -n scripts/*.sh
go build ./...
go vet ./...
go test -count=1 ./tests/contract
go test -count=1 ./...
```

本轮结果：`gofmt -l .` 与 `bash -n scripts/*.sh` 干净；`go build ./...`、
`go vet ./...` 通过；`go test -count=1 ./tests/contract` 152/152 PASS；
`go test -count=1 ./...` 24 个测试包全部 `ok`、0 FAIL。本记录不把构建机
结果写成目标机 PASS。

## 6. 结论

- issue #10/#11 的验收覆盖已经有逐行台账，19 + 23 + 17 行都能追溯到
  命令、断言、证据和解除条件。
- 0.4.0 的 Windows zip、Android AAR/APK 与 x86_64 模拟器 8 阶段在本轮
  复跑通过。
- W7、A9、A10 与依赖它们的目标机行保持原状态；issue #10/#11 仍不能关闭。
