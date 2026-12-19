# P82 V05-08 证据 bundle 聚合与闭环报告（2026-12-19）

> 分支：`p82-next` · 基线：`origin/main` `5970d31`（P81 V05-08 与 P81 平台
> 验收合入后）
> · 版本：`0.5.0`（`versionName=0.5.0`、`versionCode=8`，未变更）
> · 固定用例：`TestP82V0508EvidenceAggregationContract`
> (`tests/contract/p82_v05_08_evidence_aggregation_contract_test.go`)
> 关联：[V05 设计 §5/§6](../design/v05-m0.md)、
> [`ROADMAP`](../ROADMAP.md) §1.57、issue #15、
> [`platform-closure.md`](../platform-closure.md) §5、
> [证据 bundle 与报告格式](v05-platform-evidence-schema.md)、
> [P81 V05-08 采集接入](p81-v05-08-evidence-capture.md)、
> [P81 平台验收](p81-par-platform.md)、
> [P80 V05-08 工具](p80-v05-08-platform-evidence.md)、
> [已知问题](../known-issues.md)

P82 在 `origin/main` `5970d31` 上完成两件事：恢复被 P81 平台 squash 合并
再次覆盖的 P79/P80/P81 记录与规范编号，并交付 V05-08 的下一个证据工具
增量——对多个目标机证据 bundle 做聚合校验与闭环报告。本轮不改运行时、
CLI、指标、配置 schema 或版本号，也不在 Linux 构建机上伪造目标机 PASS。

## 1. 文档恢复与规范编号

P81 平台 squash 合入 `origin/main` `5970d31` 时再次覆盖了 P81 V05-08 与
P79/P80 的文档/索引条目，并把 `RELEASE`/`ROADMAP` 编号改成另一套顺序。
P82 恢复为规范编号：

| 记录 | `docs/RELEASE.md` | `docs/ROADMAP.md` |
|---|---|---|
| P79 V05-07 文档、迁移、发布、tracekit 重新固定 | §3.41 | §1.51 |
| P79 平台验收与契约刷新 | §3.42 | §1.52 |
| P80 V05-08 预检/校验工具 | §3.43 | §1.53 |
| P80 平台验收与契约刷新 | §3.44 | §1.54 |
| P81 V05-08 证据采集接入 | §3.45 | §1.55 |
| P81 平台验收与契约刷新 | §3.46 | §1.56 |
| P82 V05-08 证据 bundle 聚合与闭环报告 | §3.47 | §1.57 |
| P82 平台验收与契约刷新 | §3.48 | §1.58 |

同时恢复被覆盖的 `CHANGELOG` P81 V05-08/P80 V05-08 条目、known-issues
复核记录、验收与契约索引、`docs/release-notes/0.5.0.md` 与
`release-notes/README.md` 的 `RELEASE` §3.42 锚点，以及
`docs/design/v05-m0.md` §5/§6 注记。P81 平台记录固定为 §3.46 / §1.56、
P82 平台记录固定为 §3.48 / §1.58，验收数据与边界保持原样。

## 2. `report` 子命令

`scripts/v05-platform-evidence.py`（由 `scripts/v05-platform-evidence.sh`
包装）在既有 `preflight`/`emit`/`validate` 之外新增：

```sh
scripts/v05-platform-evidence.sh report \
  --bundle /path/to/w7.json --bundle /path/to/a10.json --bundle /path/to/a9.json \
  --json /tmp/v05-evidence-report.json --markdown /tmp/v05-evidence-report.md
scripts/v05-platform-evidence.sh report --directory /path/to/bundles \
  --json /tmp/v05-evidence-report.json
scripts/v05-platform-evidence.sh report --directory /path/to/bundles \
  --allow-synthetic --json /tmp/v05-evidence-report.json
```

- `--bundle FILE` 可重复，`--directory DIR` 追加目录中排序后的 `*.json`；
  目录扫描会跳过输出路径本身和已生成的
  `tun-cake.v05-platform-evidence-report/v1` 报告文件，便于原地重跑。
- 每个 bundle 复用 `validate_bundle` 规则：PASS 必须具备机器、产物版本
  `0.5.0` 与 64 位 SHA-256、命令、ISO 时间戳及 W7/A9/A10 原始日志 token；
  `synthetic: true` 的 PASS 默认拒绝，仅在显式 `--allow-synthetic` 的
  测试/演练中接受。
- 输出 `tun-cake.v05-platform-evidence-report/v1` JSON（`--json PATH`）与
  Markdown 摘要（`--markdown PATH`）。`baseline_status` 与
  `platform_status` 固定为 W7 `BLOCKED` / A9 `NOT RUN` / A10 `BLOCKED`，
  `upgrades_status` 固定为 `false`；`evidence_status` 只在对应 ID 的非
  synthetic PASS bundle 通过校验且无重复/错误时为 `PASS`，否则保持基线；
  `closure_ready` 仅在无错误且三个 ID 均为 `PASS` 时为 `true`。
- 无输入时生成基线报告并返回 0；非法/缺失 token/重复 ID/未知 ID/默认
  拒绝的 synthetic PASS 会让受影响的 ID 保持基线、打印 `FAIL` 并返回 1；
  `--allow-synthetic` 即使得到 `closure_ready=true` 也不会改变
  `platform_status` 或 `upgrades_status=false`。

报告只是校验辅助，不会自动回填矩阵或台账；只有目标机原始日志通过校验并
按 [`platform-closure.md`](../platform-closure.md) §5 人工回填
`platform-smoke-matrix.md` 与 `platform-coverage-ledger.md` 并评审后，才
能修改平台状态。

## 3. 验证

在 Linux 构建机（无 Windows 提权/Wintun、无 arm64 Android 设备）上：

- `scripts/v05-platform-evidence.sh report` 特约用例覆盖：完整 W7/A9/A10
  synthetic bundle 默认被拒绝（退出 1、`evidence_status` 全为基线、
  `closure_ready=false`）；加 `--allow-synthetic` 后退出 0、
  `closure_ready=true`、`platform_status` 仍为
  `BLOCKED`/`NOT RUN`/`BLOCKED`、`upgrades_status=false`；缺一个 ID 时
  `closure_ready=false`；重复 bundle/非法 JSON/未知 ID 保持基线并退出 1；
  `--directory` 原地重跑不会把报告 JSON 当成 bundle。
- `python3` AST 语法检查、`bash -n scripts/*.sh`、`gofmt -l .`、
  `go build ./...`、`go vet ./...`、`go test -count=1 ./...` 全绿；
  `scripts/check-vendored-tracekit.sh` 与 `scripts/verify-release-version.sh`
  通过（源码/文档版本保持 `0.5.0`）。
- 既有 P79/P80/P81 契约测试在恢复规范编号后全部通过。

## 4. 平台结论（不变）

| 项 | 状态 | 说明 |
|---|---|---|
| Linux/amd64、Linux/arm64 | **GA（0.5.0）** | 运行与发布支持不变 |
| Windows/Wintun | **preview** | W7 仍 `BLOCKED`；需 Windows 10/11 + 管理员 + 匹配 `wintun.dll` 目标机原始 bundle 通过 `validate` 并人工回填 |
| Android VpnService | **preview** | A10 仍 `BLOCKED`（需 arm64 真机/AVD + 人工 VPN 授权）；A9 仍 `NOT RUN`（需 `taskset`/Perfetto/Doze 证据） |

W7/A9/A10 保持 `BLOCKED`/`NOT RUN`/`BLOCKED`；本轮未生成目标机证据，
`report` 的 `closure_ready` 不等于仓库状态升级。版本保持 `0.5.0`、
Android `versionCode=8`，Linux 保持 GA，Windows/Android 保持 preview；
本机未执行真实目标机验收，也未重跑真实 TUN/soak；验收记录不泄漏宿主
绝对路径。
