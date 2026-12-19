# P83 V05-08 证据回填复核单（2026-12-19）

> 分支：`p83-next` · 基线：`origin/main` `e38ebc3`（P82 平台 squash 合入后；
> P82 V05-08 聚合基线 `62e036e`）
> · 版本：`0.5.0`（`versionName=0.5.0`、`versionCode=8`，未变更）
> · 固定用例：`TestP83V0508EvidenceBackfillContract`
> (`tests/contract/p83_v05_08_evidence_backfill_contract_test.go`)
> 关联：[V05 设计 §5/§6](../design/v05-m0.md)、
> [`ROADMAP`](../ROADMAP.md) §1.59、issue #15、
> [`platform-closure.md`](../platform-closure.md) §5、
> [证据 bundle 与报告格式](v05-platform-evidence-schema.md)、
> [P82 V05-08 聚合报告](p82-v05-08-evidence-aggregation.md)、
> [P82 平台验收](p82-par-platform.md)、
> [P81 V05-08 采集接入](p81-v05-08-evidence-capture.md)、
> [P80 V05-08 工具](p80-v05-08-platform-evidence.md)、
> [已知问题](../known-issues.md)

P83 在 `origin/main` `e38ebc3` 上完成两件事：恢复被 P82 平台 squash 合并
再次覆盖的 P82 V05-08 聚合记录、规范编号与索引，并交付 V05-08 的下一个
证据工具增量——把已有聚合报告整理成人工回填复核单。本轮不改运行时、CLI、
指标、配置 schema 或版本号，也不在 Linux 构建机上伪造目标机 PASS。

## 1. 文档恢复与规范编号

P82 平台 squash 合入 `origin/main` `e38ebc3` 时再次覆盖了 P82 V05-08 聚合
记录与索引，并留下重复/错位编号。P83 恢复为规范编号：

| 记录 | `docs/RELEASE.md` | `docs/ROADMAP.md` |
|---|---|---|
| P79 平台验收与契约刷新 | §3.41 | §1.51 |
| P79 V05-07 文档、迁移、发布、tracekit 重新固定 | §3.42 | §1.52 |
| P80 V05-08 预检/校验工具 | §3.43 | §1.53 |
| P80 平台验收与契约刷新 | §3.44 | §1.54 |
| P81 V05-08 证据采集接入 | §3.45 | §1.55 |
| P81 平台验收与契约刷新 | §3.46 | §1.56 |
| P82 V05-08 证据 bundle 聚合与闭环报告 | §3.47 | §1.57 |
| P82 Windows/Android 平台验收与契约刷新 | §3.48 | §1.58 |
| P83 V05-08 证据回填复核单 | §3.49 | §1.59 |

同时恢复被覆盖的 `CHANGELOG` P82 聚合与 P82 平台条目、known-issues 复核
记录、验收与契约索引，以及 `docs/design/v05-m0.md` §5/§6 注记；既有 P79、
P80、P81、P82 聚合证据数据与边界保持原样。

## 2. `backfill` 子命令

`scripts/v05-platform-evidence.py`（由 `scripts/v05-platform-evidence.sh`
包装）在既有 `preflight`/`emit`/`validate`/`report` 之外新增：

```sh
scripts/v05-platform-evidence.sh backfill --report /tmp/v05-evidence-report.json \
  --json /tmp/v05-evidence-backfill.json --markdown /tmp/v05-evidence-backfill.md
```

- 输入必须是 `tun-cake.v05-platform-evidence-report/v1` 报告；输出
  `tun-cake.v05-platform-evidence-backfill/v1` JSON（`--json PATH`）与
  Markdown 复核单（`--markdown PATH`）。
- 复核单固定 `platform_status`/`baseline_status` 为 W7 `BLOCKED` / A9
  `NOT RUN` / A10 `BLOCKED`，固定 `upgrades_status=false`、
  `applied=false`、`review_required=true`；只列出每个 ID 的
  `current_status`/`evidence_status`/`proposed_status`/`action`、bundle
  路径与 `file_sha256`、人工检查清单，不修改 `platform-smoke-matrix.md`
  或 `platform-coverage-ledger.md`。
- 源报告若 `upgrades_status != false` 或 `platform_status`/`baseline_status`
  不是固定基线，视为不安全输入，拒绝生成并退出 2；非法/不可读报告退出 2。
- 源报告无错误且 `closure_ready=true` 时返回 0（`review_status` 为
  `READY_FOR_REVIEW`）；不完整报告仍写出 `INCOMPLETE` 复核单供人工审阅，
  但退出 1。即使 `READY_FOR_REVIEW`，复核单也不升级仓库平台状态。

复核单只用于人工评审；只有目标机原始日志通过 `validate`、按
[`platform-closure.md`](../platform-closure.md) §5 人工回填
`platform-smoke-matrix.md` 与 `platform-coverage-ledger.md` 并提交评审后，
才能修改平台状态。

## 3. 验证

在 Linux 构建机（无 Windows 提权/Wintun、无 arm64 Android 设备）上：

- `scripts/v05-platform-evidence.sh backfill` 特约用例覆盖：完整 W7/A9/A10
  synthetic bundle 经 `report --allow-synthetic` 得到 `closure_ready=true`
  后，`backfill` 退出 0、`review_status=READY_FOR_REVIEW`、
  `applied=false`、`review_required=true`、`upgrades_status=false`、
  `platform_status` 仍为 `BLOCKED`/`NOT RUN`/`BLOCKED`，三行 entry 带
  bundle 路径/SHA-256；空/不完整报告仍写出 `INCOMPLETE` 并退出 1；
  `upgrades_status=true` 或非基线 `platform_status` 报告被拒绝并退出 2；
  复核前后矩阵/台账文件内容不变。
- `python3` AST 语法检查、`bash -n scripts/*.sh`、`gofmt -l .`、
  `go build ./...`、`go vet ./...`、`go test -count=1 ./...` 全绿；
  `scripts/check-vendored-tracekit.sh` 与 `scripts/verify-release-version.sh`
  通过（源码/文档版本保持 `0.5.0`）。
- 既有 P79/P80/P81/P82 契约测试在恢复规范编号后全部通过。

## 4. 平台结论（不变）

| 项 | 状态 | 说明 |
|---|---|---|
| Linux/amd64、Linux/arm64 | **GA（0.5.0）** | 运行与发布支持不变 |
| Windows/Wintun | **preview** | W7 仍 `BLOCKED`；需 Windows 10/11 + 管理员 + 匹配 `wintun.dll` 目标机原始 bundle 通过 `validate` 并人工回填 |
| Android VpnService | **preview** | A10 仍 `BLOCKED`（需 arm64 真机/AVD + 人工 VPN 授权）；A9 仍 `NOT RUN`（需 `taskset`/Perfetto/Doze 证据） |

W7/A9/A10 保持 `BLOCKED`/`NOT RUN`/`BLOCKED`；本轮未生成目标机证据，
`backfill` 的 `READY_FOR_REVIEW` 不等于仓库状态升级。版本保持 `0.5.0`、
Android `versionCode=8`，Linux 保持 GA，Windows/Android 保持 preview；
本机未执行真实目标机验收，也未重跑真实 TUN/soak；验收记录不泄漏宿主
绝对路径。
