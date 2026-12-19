# P81 V05-08 目标机证据采集接入（2026-12-19）

> 分支：`p81-next` · 基线：`origin/main` `131ce62`（P80 V05-08 工具与
> P80 平台验收合入后）
> · 版本：`0.5.0`（`versionName=0.5.0`、`versionCode=8`，未变更）
> · 固定用例：`TestP81V0508EvidenceCaptureContract`
> (`tests/contract/p81_v05_08_evidence_capture_contract_test.go`)
> 关联：[V05 设计 §5/§6](../design/v05-m0.md)、
> [`ROADMAP`](../ROADMAP.md) §1.55、issue #15、
> [`platform-closure.md`](../platform-closure.md) §5、
> [证据 bundle 格式](v05-platform-evidence-schema.md)、
> [P80 V05-08 记录](p80-v05-08-platform-evidence.md)、
> [P80 平台验收](p80-par-platform.md)、[已知问题](../known-issues.md)

P81 在 `origin/main` `131ce62` 上清理 P79/P80 合并留下的重复文档章节，恢复
P80 V05-08 工具与 P80 平台验收被 clobber 的记录，并把 P80 的证据生成能力
接入目标机脚本：目标机 PASS 时可直接写出
`tun-cake.v05-platform-evidence/v1` bundle，再由
`scripts/v05-platform-evidence.sh validate --file BUNDLE.json` 校验。P81 不
在 Linux 构建机上伪造真机 PASS，也不升级 W7/A9/A10。P82 在 P81 平台
squash 合并后恢复本记录及索引，并按主线最终顺序统一编号（P81 V05-08
采集 §3.45/§1.55、P81 平台 §3.46/§1.56）。

## 1. 文档去重与规范编号

上游合并 `392fa90`（P80 V05-08）与 `131ce62`（P80 平台验收）后，
`docs/RELEASE.md` 与 `docs/ROADMAP.md` 同时出现重复的 P79/P80 章节：
`RELEASE` 中 P79 V05-07 同时出现在 §3.41 和 §3.42、P80 V05-08 与 P80 平台
同为 §3.43；`ROADMAP` 对应为 §1.51/§1.52 与 §1.53 重复。P81/P82 按主线
最终规范顺序统一为：

| 记录 | `docs/RELEASE.md` | `docs/ROADMAP.md` |
|---|---|---|
| P79 V05-07 文档、迁移、发布、tracekit 重固定 | §3.41 | §1.51 |
| P79 平台验收与契约刷新（`131ce62` 之前的 P80 恢复基线） | §3.42 | §1.52 |
| P80 V05-08 预检/校验工具 | §3.43 | §1.53 |
| P80 平台验收与契约刷新 | §3.44 | §1.54 |
| P81 V05-08 证据采集接入 | §3.45 | §1.55 |
| P81 平台验收与契约刷新 | §3.46 | §1.56 |

同时恢复 `CHANGELOG` 的 `[Unreleased]` P81 条目、`[0.5.0]` P80 V05-08
条目、`known-issues` 的 P80/P81 复核、验收索引与 `docs/design/v05-m0.md`
的 P80/P81 进度注记；`docs/benchmarks.md` §35 与既有验收测量不变。
`docs/release-notes/0.5.0.md` 与 `release-notes/README.md` 指向的
`RELEASE` §3.41 P79 V05-07 锚点恢复有效（`TestDocsRelativeLinksAndAnchors`
通过）。

## 2. `emit` 子命令

`scripts/v05-platform-evidence.py`（由 `scripts/v05-platform-evidence.sh`
包装）新增：

```sh
scripts/v05-platform-evidence.sh emit \
  --id W7|A9|A10 --status PASS --output BUNDLE.json \
  [--machine-model M] [--machine-os OS] [--machine-arch ARCH] [--machine-abi ABI] \
  [--artifact-name NAME] [--artifact-version 0.5.0] [--artifact-sha256 HEX64] \
  [--command CMD] [--executed-at ISO_TIME] \
  --raw-log LINE [--raw-log LINE ...] [--raw-log-file FILE] [--synthetic]
```

- 生成的根对象字段与
  [`v05-platform-evidence-schema.md`](v05-platform-evidence-schema.md) 一致：
  `id`/`status`/`synthetic`/`machine`/`artifact`/`command`/`executed_at`/
  `raw_log`；默认 `artifact-version=0.5.0`，`executed_at` 缺省为当前 UTC。
- `emit` 不做状态升级，也不替代 `validate`：缺 token、版本不是 `0.5.0`、
  SHA-256 非 64 位小写 hex、`machine` 不匹配（如 A10 非 arm64、W7 非
  Windows/amd64）、或 `synthetic: true` 的 PASS 仍会被
  `scripts/v05-platform-evidence.sh validate --file BUNDLE.json` 拒绝
  （退出码 1；`--allow-synthetic` 仅测试/演练用）。
- 非 PASS（`BLOCKED`/`NOT RUN`/`READY`）bundle 仅作说明，校验输出
  “does not upgrade platform status”。

## 3. 目标机脚本接入

- `scripts/e2e-windows.ps1` 新增 `-EvidenceJson PATH` 参数：在真实 Wintun
  冒烟输出 `e2e-windows: PASS adapter=... packets=... mtu=...` 后，收集
  主机 model/OS/`amd64`、`tun-cake.exe` 的 `version` 输出与 SHA-256、命令、
  UTC 时间戳，以及原始日志 token（PASS 行、`wintun.dll` 路径、
  `tun_cake_packets_total`），调用 `emit --id W7 --status PASS` 写出 bundle。
- `scripts/e2e-android.sh` 新增 `--evidence-json PATH` 参数：在关键路径
  PASS 输出后，收集 `ro.product.model`/Android 版本/SDK/
  `ro.product.cpu.abi`、APK SHA-256、命令与 UTC 时间戳，并把
  `PASS start`/`PASS tunnel`/`PASS traffic`（含 `forwarded=true`）/
  `PASS rebuild`（`rebuilt engine around fd=`）/
  `PASS stop`（`stopped engine running=false`）作为原始日志调用
  `emit --id A10 --status PASS` 写出 bundle。若使用 `--no-traffic`/
  `--no-rebuild`/`--no-stop` 等不完整流程，生成的 PASS bundle 缺少必要
  token，`validate` 会正确拒绝。
- A9 性能/Doze 证据仍按 `docs/PLATFORMS.md` §6 人工在 arm64 目标机采集后
  通过 `emit`/`validate` 生成和校验，本轮不新增自动脚本。

## 4. 本轮验证（Linux 构建机）

本机无 Windows 提权/Wintun 驱动、无 arm64 Android 真机，未执行目标机路径；
按契约测试完成以下离线验证：

- `TestP81V0508EvidenceCaptureContract` 覆盖 `emit -> validate` 往返
  （W7/A10/A9）、缺 token/版本/ABI/synthetic 拒绝、`raw-log-file`、
  `preflight` 不变式（W7 `BLOCKED`/A9 `NOT RUN`/A10 `BLOCKED`，只输出
  `READY/BLOCKED/NOT RUN`，绝不输出 PASS），以及 P81 文档编号/恢复/状态不变式。
- `bash -n scripts/*.sh`、`python3 -c 'ast.parse(...)'` 语法检查通过；
  `gofmt`、`go build ./...`、`go vet ./...`、`go test -count=1 ./...` 全绿；
  `scripts/verify-release-version.sh` 15 项 PASS。
- 版本仍为 `0.5.0`，Android `versionCode=8`；Linux/amd64、Linux/arm64 仍
  GA，Windows/Wintun 与 Android VpnService 仍为 preview；W7 `BLOCKED`、
  A9 `NOT RUN`、A10 `BLOCKED` 不变。只有目标机原始日志通过 `validate`
  并回填 `platform-smoke-matrix.md` / `platform-coverage-ledger.md` 后才允许
  升级状态。
