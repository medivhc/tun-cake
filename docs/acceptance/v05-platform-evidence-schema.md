# V05-08 目标机证据 bundle 格式（P80）

> 对应工作包：V05-08（平台闭环证据）
> 工具：`scripts/v05-platform-evidence.sh`（`scripts/v05-platform-evidence.py`）
> 固定测试：`TestP80V0508PlatformEvidenceContract`
> 关联：[`platform-closure.md`](../platform-closure.md) §5、
> [`platform-coverage-ledger.md`](platform-coverage-ledger.md)、
> [`p80-v05-08-platform-evidence.md`](p80-v05-08-platform-evidence.md)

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

## 4. 回填流程

1. 在目标机按 [`platform-closure.md`](../platform-closure.md) §5 执行
   `scripts/e2e-windows.ps1` / `scripts/e2e-android.sh` / A9 性能与 Doze 流程。
2. 将原始输出按本页格式保存为 bundle，运行 `validate --file BUNDLE.json`。
3. 校验通过后，才在 `platform-smoke-matrix.md`、对应的验收记录与
   `docs/acceptance/platform-coverage-ledger.md` 回填设备型号/OS、产物
   SHA-256、命令、时间戳与原始日志 token。
4. 未执行或校验失败时保持 `BLOCKED`/`NOT RUN`，不得用构建机冒烟或
   `preflight` 的 `READY` 替代。
