# P84 V05-08 证据报告审计（2026-12-20）

> 分支：`p84-next` · 基线：`origin/main` `4190752`（P83 squash 合入后；
> P83 V05-08 提交 `ea74430`，合并前主线 `e38ebc3`）
> · 版本：`0.5.0`（`versionName=0.5.0`、`versionCode=8`，未变更）
> · 固定用例：`TestP84V0508EvidenceAuditContract`
> (`tests/contract/p84_v05_08_evidence_audit_contract_test.go`)
> 关联：[V05 设计 §5/§6](../design/v05-m0.md)、
> [`ROADMAP`](../ROADMAP.md) §1.60、issue #15、
> [`platform-closure.md`](../platform-closure.md) §9、
> [证据 bundle 与报告格式](v05-platform-evidence-schema.md) §7、
> [P83 V05-08 回填复核单](p83-v05-08-evidence-backfill.md)、
> [P82 V05-08 聚合报告](p82-v05-08-evidence-aggregation.md)、
> [P81 V05-08 采集接入](p81-v05-08-evidence-capture.md)、
> [P80 V05-08 工具](p80-v05-08-platform-evidence.md)、
> [已知问题](../known-issues.md)

P84 在 `origin/main` `4190752` 上交付 V05-08 的下一个证据工具增量：对已保存
的闭环报告（以及可选的回填复核单）做离线审计，核对磁盘上的原始 bundle
是否存在、SHA-256 是否漂移，并检查报告/复核单的安全不变式与相互一致性。
本轮只追加新文档记录与审计子命令，不改运行时、CLI、指标、配置 schema、
既有编号或版本号，也不在 Linux 构建机上伪造目标机 PASS。

## 1. `audit` 子命令

`scripts/v05-platform-evidence.py`（由 `scripts/v05-platform-evidence.sh`
包装）在既有 `preflight`/`emit`/`validate`/`report`/`backfill` 之外新增：

```sh
scripts/v05-platform-evidence.sh audit --report /tmp/v05-evidence-report.json \
  [--packet /tmp/v05-evidence-backfill.json] \
  --json /tmp/v05-evidence-audit.json --markdown /tmp/v05-evidence-audit.md
```

- `--report` 必填，必须是 `tun-cake.v05-platform-evidence-report/v1`；
  `--packet` 可选，必须是 `tun-cake.v05-platform-evidence-backfill/v1`。
  输入不可读、不是 JSON 对象或 schema 不符时退出 2，不写审计输出。
- 审计输出 `tun-cake.v05-platform-evidence-audit/v1` JSON（`--json PATH`）
  与 Markdown（`--markdown PATH`）；固定 `platform_status`/`baseline_status`
  为 W7 `BLOCKED` / A9 `NOT RUN` / A10 `BLOCKED`，固定
  `upgrades_status=false`、`applied=false`、`review_required=true`。
- 审计只读源报告、复核单和 bundle 文件，不修改
  `platform-smoke-matrix.md`、`platform-coverage-ledger.md` 或输入文件。
- 每个输入 bundle 记录 `id`/`path`/`expected_sha256`/`actual_sha256`/`ok`；
  文件缺失、读取失败或 hash drift 都写入 `issues` 并使 `audit_status=FAIL`。

检查项：

- 报告：`upgrades_status=false`、固定 `platform_status`/`baseline_status`、
  `evidence_status` 每个 ID 仅为 `PASS` 或基线值、`errors` 为空、
  `closure_ready` 为布尔且三 ID 全 `PASS`；`PASS` 必须对应唯一且
  `status=PASS`/`valid=true` 的 bundle；重复 bundle、未知 ID、缺失文件或
  hash drift 均判 FAIL。
- 复核单（可选）：`upgrades_status=false`、`applied=false`、
  `review_required=true`、固定基线；`evidence_status` 与源报告一致；
  `source_report` 的 schema、`file_sha256`、`generated_at`、
  `closure_ready`、`errors` 与源报告一致；`review_status` 为
  `READY_FOR_REVIEW` 或 `INCOMPLETE` 且与报告 `closure_ready` 对应；
  每个 ID 的 `current_status`/`evidence_status`/`proposed_status`/`action`
  与 bundle（路径、状态、valid、SHA-256）必须和源报告一致且无缺项/重复。
- 退出码：0 表示无 `issues` 的干净 `PASS`（含 `closure_ready=true`）；
  1 表示存在 hash drift、不安全不变式或报告未闭环，仍写出 `FAIL` 审计
  输出；2 表示用法/IO/schema 错误。

审计通过只说明保存下来的报告/复核单与当前 bundle 文件一致，不会升级
`platform_status`，也不替代按 [`platform-closure.md`](../platform-closure.md)
§5 的人工回填与评审；`READY_FOR_REVIEW` 和 `audit_status=PASS` 都不是解除。

## 2. 验证

在 Linux 构建机（无 Windows 提权/Wintun、无 arm64 Android 设备）上：

- `scripts/v05-platform-evidence.sh audit` 特约用例覆盖：完整 W7/A9/A10
  synthetic bundle 经 `report --allow-synthetic` 与 `backfill` 得到
  `closure_ready=true` 后，`audit --report --packet` 退出 0、
  `audit_status=PASS`、`issues=[]`、三 bundle hash 全部匹配、
  `applied=false`、`review_required=true`、`upgrades_status=false`、
  `platform_status` 仍为 `BLOCKED`/`NOT RUN`/`BLOCKED`，Markdown 写明
  `- none`；追加字节造成 hash drift 或删除 bundle 时退出 1 并写出 `FAIL`
  审计；空报告退出 1 且保持基线；篡改报告 `upgrades_status`/
  `platform_status` 或复核单 `applied`/`review_status`/`evidence_status`/
  `source_report`/bundle 引用时全部写入 `issues` 并退出 1；错误 schema
  退出 2 且不写输出；审计前后矩阵、台账、源报告与复核单内容不变。
- `python3` AST 语法检查、`bash -n scripts/*.sh`、`gofmt -l .`、
  `go build ./...`、`go vet ./...`、`go test -count=1 ./...` 全绿；
  `scripts/check-vendored-tracekit.sh` 在未设置 `TRACEKIT_SRC` 时 SKIP（rc=0），
  `scripts/verify-release-version.sh` 15 PASS / 0 failed（源码/文档版本保持
  `0.5.0`）。
- 既有 P79/P80/P81/P82/P83 契约测试与规范编号保持不变，本轮只在各文档
  文件末尾追加 P84 记录/章节。

## 3. 平台结论（不变）

| 项 | 状态 | 说明 |
|---|---|---|
| Linux/amd64、Linux/arm64 | **GA（0.5.0）** | 运行与发布支持不变 |
| Windows/Wintun | **preview** | W7 仍 `BLOCKED`；需 Windows 10/11 + 管理员 + 匹配 `wintun.dll` 目标机原始 bundle 通过 `validate` 并人工回填 |
| Android VpnService | **preview** | A10 仍 `BLOCKED`（需 arm64 真机/AVD + 人工 VPN 授权）；A9 仍 `NOT RUN`（需 `taskset`/Perfetto/Doze 证据） |

W7/A9/A10 保持 `BLOCKED`/`NOT RUN`/`BLOCKED`；本轮未生成目标机证据，
`audit` 的 `PASS` 不等于仓库状态升级。版本保持 `0.5.0`、Android
`versionCode=8`，Linux 保持 GA，Windows/Android 保持 preview；本机未执行
真实目标机验收，也未重跑真实 TUN/soak；验收记录不泄漏宿主绝对路径。
