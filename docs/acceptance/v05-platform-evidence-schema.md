# V05-08 目标机证据 bundle、聚合报告与回填复核单格式（P80 / P82 / P83）

> 对应工作包：V05-08（平台闭环证据）
> 工具：`scripts/v05-platform-evidence.sh`（`scripts/v05-platform-evidence.py`）
> 固定测试：`TestP80V0508PlatformEvidenceContract`（bundle/validate）、
> `TestP81V0508EvidenceCaptureContract`（emit 接线）、
> `TestP82V0508EvidenceAggregationContract`（report 聚合）、
> `TestP83V0508EvidenceBackfillContract`（backfill 复核单）
> 关联：[`platform-closure.md`](../platform-closure.md) §5、
> [`platform-coverage-ledger.md`](platform-coverage-ledger.md)、
> [`p80-v05-08-platform-evidence.md`](p80-v05-08-platform-evidence.md)、
> [`p81-v05-08-evidence-capture.md`](p81-v05-08-evidence-capture.md)、
> [`p82-v05-08-evidence-aggregation.md`](p82-v05-08-evidence-aggregation.md)、
> [`p83-v05-08-evidence-backfill.md`](p83-v05-08-evidence-backfill.md)

只有目标机（Windows 10/11 + 管理员 + 匹配 `wintun.dll`；Android arm64 真机）
上的原始命令输出可以把 W7/A9/A10 从 `BLOCKED`/`NOT RUN` 升级为 `PASS`。
本页定义 `validate` 接受的目标机证据 bundle。Linux 构建机上的
`preflight` 只报告 `READY`/`BLOCKED`/`NOT RUN`，不产生 `PASS`。

## 1. 命令

```sh
# 宿主/设备就绪度（只读，不升级状态）
scripts/v05-platform-evidence.sh preflight
scripts/v05-platform-evidence.sh preflight --json /tmp/v05-preflight.json

# 从显式输入生成 bundle（P81：e2e 脚本在 PASS 时调用）
scripts/v05-platform-evidence.sh emit --id W7 --output /path/to/w7.json \
  --machine-model ... --machine-os ... --machine-arch amd64 \
  --artifact-name tun-cake.exe --artifact-version 0.5.0 --artifact-sha256 <64hex> \
  --command "scripts/e2e-windows.ps1" --executed-at 2026-12-19T10:00:00Z \
  --raw-log "..." [--raw-log "..."] [--raw-log-file daemon.log]

# 校验一个目标机证据 bundle；非法或缺少证据返回非 0
scripts/v05-platform-evidence.sh validate --file /path/to/w7.json
scripts/v05-platform-evidence.sh validate --file /path/to/a10.json
scripts/v05-platform-evidence.sh validate --file /path/to/a9.json
```

P82 新增聚合报告子命令（复用同一套 `validate_bundle` 规则，不改变已有子命令）：

```sh
# 校验多个 bundle 并生成 JSON / Markdown 闭环报告（P82）
scripts/v05-platform-evidence.sh report \
  --bundle /path/to/w7.json --bundle /path/to/a10.json --bundle /path/to/a9.json \
  --json /tmp/v05-evidence-report.json --markdown /tmp/v05-evidence-report.md
scripts/v05-platform-evidence.sh report --directory /path/to/bundles \
  --json /tmp/v05-evidence-report.json

# 仅测试/演练：允许 synthetic PASS bundle 参与 evidence_status
scripts/v05-platform-evidence.sh report --directory /path/to/synthetic-bundles \
  --allow-synthetic --json /tmp/v05-evidence-report.json
```

P83 新增人工回填复核单子命令（消费上面的聚合报告，不改变已有子命令）：

```sh
# 从聚合报告生成人工评审复核单（JSON / Markdown）
scripts/v05-platform-evidence.sh backfill --report /tmp/v05-evidence-report.json \
  --json /tmp/v05-evidence-backfill.json --markdown /tmp/v05-evidence-backfill.md
```

`backfill` 不读取或修改矩阵/台账，只产出一个 `review_required=true`、
`applied=false`、`upgrades_status=false` 的评审包；源报告不满足固定基线/`upgrades_status=false`
时拒绝（退出 2），源报告不完整时仍写出 `INCOMPLETE` 复核单并退出 1。

`emit` 只负责把机器/产物/命令/原始日志写成 bundle，不会自动升级状态，
也不会跳过 `validate`。`scripts/e2e-windows.ps1 -EvidenceJson PATH` 与
`scripts/e2e-android.sh --evidence-json PATH`（P81）在 PASS 时调用 `emit`
写出 W7/A10 bundle；目标机运行结束后仍需执行 `validate --file PATH` 并回填
台账。`--allow-synthetic` 只用于测试/演练 synthetic bundle；正常目标机证据
不要使用该开关。

## 2. Bundle JSON

根对象：

| 字段 | 类型 | 必填（PASS） | 说明 |
|---|---|---|---|
| `id` | string | 是 | `W7`、`A9` 或 `A10` |
| `status` | string | 是 | `PASS`、`BLOCKED`、`NOT RUN` 或 `READY` |
| `synthetic` | bool | 否 | 为 `true` 的 `PASS` 默认被拒绝 |
| `machine` | object | 是 | `model`、`os`、`arch`；Android 另给 `abi` |
| `artifact` | object | 是 | `name`、`version`（必须 `0.5.0`）、`sha256`（64 位小写 hex） |
| `command` | string | 是 | 实际执行的完整命令 |
| `executed_at` | string | 是 | ISO 日期或时间戳（如 `2026-12-19T10:00:00Z`） |
| `raw_log` | string/array | 是 | 目标机原始日志或关键日志行 |

非 `PASS` 状态（`BLOCKED`/`NOT RUN`/`READY`）只作为说明性 bundle，校验返回
成功但明确打印“不升级平台状态”。

## 3. 各 ID 的原始日志 token

`raw_log` 必须包含以下 token（不区分大小写，空格/大小写按脚本归一化）：

- **W7（Windows 真实 Wintun）**：`machine.os` 含 `Windows`、`machine.arch`
  为 amd64/x64；日志含 `e2e-windows: PASS`、`adapter=`、`packets=`、`mtu=`、
  Wintun 证据（`wintun.dll`/`wintun`）与包计数证据
  （`tun_cake_packets_total` 或 `packets=`）。
- **A10（Android arm64 真机）**：`machine.os` 含 `Android`、
  `machine.abi`/`arch` 含 `arm64`；日志含 `PASS start`、`PASS tunnel`、
  `PASS traffic`、`forwarded=true`、`rebuilt engine around fd=`、
  `stopped engine running=false`。
- **A9（Android 性能/Doze）**：`machine.os` 含 `Android`、arm64；
  日志含 `taskset`、`perfetto`、`doze`、`p50`、`p99`。

缺少任一 token 的 `PASS` bundle 校验失败（退出码 1），不得回填状态。

## 4. 聚合报告 JSON（P82）

`report` 输出 `tun-cake.v05-platform-evidence-report/v1`（`--json PATH`）
及可选 Markdown 摘要（`--markdown PATH`），终端同时打印基线与证据状态：

| 字段 | 类型 | 说明 |
|---|---|---|
| `schema` | string | 固定 `tun-cake.v05-platform-evidence-report/v1` |
| `generated_at` | string | UTC 时间戳 |
| `baseline_status` / `platform_status` | object | 固定为 `{"W7":"BLOCKED","A9":"NOT RUN","A10":"BLOCKED"}`，永不因 bundle 改变 |
| `evidence_status` | object | 每个 ID 仅在其提供的非 synthetic `PASS` bundle 通过 `validate_bundle` 且无重复/错误时为 `PASS`，否则保持基线值 |
| `upgrades_status` | bool | 固定 `false`；报告不升级仓库平台状态 |
| `closure_ready` | bool | 仅当无错误且 W7/A9/A10 的 `evidence_status` 均为 `PASS` 时为 `true` |
| `bundles` | array | 每个输入 bundle 的 `path`/`id`/`status`/`valid`/`errors`/`notes`/`file_sha256` |
| `errors` | array | 读取/解析/校验/重复/未知 ID 错误；非空时命令返回 1 |
| `note` | string | 说明报告只派生 `evidence_status`，回填台账仍需人工复核 |

规则：

- `--bundle FILE` 可重复，`--directory DIR` 追加其中排序后的 `*.json`；
  无输入时生成基线报告（`closure_ready=false`），退出 0。
- 同一 ID 出现多个 bundle 视为重复错误，对应 ID 保持基线且退出 1；
  未知 ID、非法 JSON、缺少 token/元数据或默认拒绝的 `synthetic: true`
  PASS 同样保持对应 ID 基线、打印 `FAIL` 并退出 1。
- `--allow-synthetic` 只用于测试/演练；即使 `closure_ready=true` 也不改变
  `platform_status` 或 `upgrades_status=false`，仍需按 §5 人工回填。

## 5. 回填流程

1. 在目标机按 [`platform-closure.md`](../platform-closure.md) §5 执行
   `scripts/e2e-windows.ps1` / `scripts/e2e-android.sh` / A9 性能与 Doze 流程。
2. 将原始输出按本页格式保存为 bundle，运行 `validate --file BUNDLE.json`。
3. 可用 `report --bundle ...` 汇总多个 bundle 并检查 `evidence_status`/
   `closure_ready`；报告只是校验辅助，`platform_status` 仍固定为
   `BLOCKED`/`NOT RUN`/`BLOCKED` 且 `upgrades_status=false`。
4. 校验通过后，才在 `platform-smoke-matrix.md`、对应的验收记录与
   `docs/acceptance/platform-coverage-ledger.md` 人工回填设备型号/OS、产物
   SHA-256、命令、时间戳与原始日志 token，并提交评审。
5. 未执行或校验失败时保持 `BLOCKED`/`NOT RUN`，不得用构建机冒烟、
   `preflight` 的 `READY` 或 `report` 的 `closure_ready` 替代人工回填。
6. 可用 `backfill --report REPORT.json --json PATH --markdown PATH` 把聚合
   报告整理成人工复核单，核对 bundle 路径/SHA-256 与人工检查清单；复核单
   的 `applied=false`、`upgrades_status=false`，仍需按步骤 4 人工修改
   `platform-smoke-matrix.md` / `platform-coverage-ledger.md` 并提交评审。

## 6. 回填复核单 JSON（P83）

`backfill` 输出 `tun-cake.v05-platform-evidence-backfill/v1`（`--json PATH`）
及可选 Markdown 复核单（`--markdown PATH`）：

| 字段 | 类型 | 说明 |
|---|---|---|
| `schema` | string | 固定 `tun-cake.v05-platform-evidence-backfill/v1` |
| `generated_at` | string | UTC 时间戳 |
| `source_report` | object | 源报告 `path`/`file_sha256`/`schema`/`generated_at`/`closure_ready`/`errors` |
| `baseline_status` / `platform_status` | object | 固定为 `{"W7":"BLOCKED","A9":"NOT RUN","A10":"BLOCKED"}` |
| `evidence_status` | object | 从源报告转写；每个 ID 为 `PASS` 或基线值 |
| `upgrades_status` | bool | 固定 `false` |
| `applied` | bool | 固定 `false`；复核单不修改仓库矩阵/台账 |
| `review_required` | bool | 固定 `true` |
| `closure_ready` | bool | 仅当源报告无错误且三个 ID 的 `evidence_status` 均为 `PASS` |
| `review_status` | string | `READY_FOR_REVIEW` 或 `INCOMPLETE` |
| `entries` | array | 每个 ID 的 `current_status`/`evidence_status`/`proposed_status`/`action` 及 `bundles`（`path`/`status`/`valid`/`file_sha256`） |
| `checklist` | array | 人工复核清单 |
| `note` | string | 说明复核单只用于人工评审、不升级平台状态 |

规则：

- 源报告必须是 `tun-cake.v05-platform-evidence-report/v1`，且
  `baseline_status`/`platform_status` 固定为 W7 `BLOCKED` / A9 `NOT RUN` / A10
  `BLOCKED`、`upgrades_status=false`；否则拒绝生成并退出 2。
- 源报告无错误且 `closure_ready=true` 时返回 0（`READY_FOR_REVIEW`）；
  不完整报告仍写出 `INCOMPLETE` 复核单供审阅但返回 1。
- 即使 `review_status=READY_FOR_REVIEW`，`platform_status` 与
  `upgrades_status=false`/`applied=false` 也不变，仍须按 §5 人工回填评审。

## 7. 审计输出 JSON（P84）

```sh
scripts/v05-platform-evidence.sh audit --report REPORT.json \
  [--packet BACKFILL.json] [--json PATH] [--markdown PATH]
```

`audit` 读取已保存的 `tun-cake.v05-platform-evidence-report/v1` 报告及可选
`tun-cake.v05-platform-evidence-backfill/v1` 复核单，对照磁盘上的 bundle
文件只读审计并输出 `tun-cake.v05-platform-evidence-audit/v1`（`--json PATH`）
及可选 Markdown（`--markdown PATH`）：

| 字段 | 类型 | 说明 |
|---|---|---|
| `schema` | string | 固定 `tun-cake.v05-platform-evidence-audit/v1` |
| `generated_at` | string | UTC 时间戳 |
| `audit_status` | string | `PASS`（无 issues）或 `FAIL` |
| `source_report` | object | 源报告 `path`/`file_sha256`/`schema`/`generated_at` |
| `backfill_packet` | object/null | 可选复核单 `path`/`file_sha256` |
| `baseline_status` / `platform_status` | object | 固定为 `{"W7":"BLOCKED","A9":"NOT RUN","A10":"BLOCKED"}` |
| `evidence_status` | object | 从源报告转写；每个 ID 为 `PASS` 或基线值 |
| `upgrades_status` / `applied` | bool | 固定 `false` |
| `review_required` | bool | 固定 `true` |
| `closure_ready` | bool | 源报告无错误且三 ID `evidence_status` 均为 `PASS` |
| `bundles_checked` | array | 每个报告 bundle 的 `id`/`path`/`expected_sha256`/`actual_sha256`/`ok` |
| `issues` | array | 缺失 bundle、hash drift、不安全不变式或报告/复核单不一致项 |
| `note` | string | 说明审计只读、不升级平台状态 |

规则：

- `--report` 必填，`--packet` 可选；schema 不符或不可读退出 2，不写输出。
- 报告检查：`upgrades_status=false`、固定 `platform_status`/`baseline_status`、
  `evidence_status` 仅 `PASS` 或基线、`errors` 为空、`closure_ready` 为布尔且
  三 ID 为 `PASS`；每个 `PASS` 必须对应唯一且 `status=PASS`/`valid=true`
  的 bundle；缺失文件或 SHA-256 变化记入 `issues`（`hash drift`）并令
  `audit_status=FAIL`。
- 复核单检查：`upgrades_status=false`、`applied=false`、
  `review_required=true`、固定基线；`evidence_status`、`source_report`
  （schema/`file_sha256`/`generated_at`/`closure_ready`/`errors`）、
  `review_status`（`READY_FOR_REVIEW`/`INCOMPLETE`）、`closure_ready` 以及
  每个 entry 的状态、action 与 bundle 引用必须与源报告一致。
- 退出码：0 仅用于无 `issues` 且 `closure_ready=true` 的干净 `PASS`；漂移、
  不安全或 `INCOMPLETE` 仍写出 `FAIL` 审计输出并返回 1；用法/IO/schema
  错误返回 2。审计不修改 `platform-smoke-matrix.md`、
  `platform-coverage-ledger.md`、报告或复核单，`PASS` 也不是平台状态解除。
- 记录见 [`p84-v05-08-evidence-audit.md`](p84-v05-08-evidence-audit.md)。
