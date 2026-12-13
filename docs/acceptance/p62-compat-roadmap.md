# P62 Windows/Android 兼容回归矩阵与 v0.5 拆解

> 日期：2026-12-13 · 分支 `p62-compat-roadmap` · 基线 `origin/main` `63b42be` · 版本 `0.4.0`
> 入口：`go test ./tests/contract -count=1`、`go test ./...`、
> `scripts/smoke-windows-build.sh --no-release`、
> `scripts/smoke-platforms.sh --no-android-aar --no-release`
> 结果：构建机 **PASS_WITH_BLOCKED**；W7 `BLOCKED`、A9 `NOT RUN`、A10 `BLOCKED`

P62 只做兼容回归矩阵扩展、v0.5 路线图拆解和契约快照，不改数据面、CLI
默认值或版本号。目标机项没有升级：构建机、交叉编译、打包和模拟器证据都
不等于 Windows/arm64 真机 PASS。

## 1. 兼容回归矩阵扩展

[`../platform-smoke-matrix.md`](../platform-smoke-matrix.md) 保留原来的 19 项
W1–W8 / A1–A11 接入冒烟，并新增两张场景表：

| 表 | 行数 | 覆盖 |
|---|---|---|
| §2 接入冒烟 | 19 | 构建、测试编译、打包、主机、模拟器、CI、目标机缺口 |
| §2.1 issue #10 Windows/wintun | 9（W-S1…W-S9） | DLL 缺失、提权、适配器生命周期、关闭/唤醒、包边界/MTU、QPC 单调时钟、控制面、升级回滚、真实转发 |
| §2.2 issue #11 Android/VpnService | 14（A-S1…A-S14） | fd 接入/所有权/CLOEXEC、缓冲边界、启停、断流、重连、fd 代际、appops、系统撤销、Doze、arm64 真机、升级回滚、AAR/APK、模拟器 8 阶段 |

场景行沿用 5 列格式（ID / 范围 / 场景与断言 / 状态 / 证据与复跑入口），
因此可以直接被 `platformSmokeRows` 解析。状态只使用现有口径：

| 分组 | 行 | 状态 |
|---|---|---|
| Windows 主机可验证 | W-S4…W-S7 | PASS（主机 / 打包 + 主机） |
| Windows 必须目标机 | W-S1、W-S2、W-S3、W-S8、W-S9 | BLOCKED（目标机 / W7） |
| Android 主机/模拟器已覆盖 | A-S1…A-S8、A-S13、A-S14 | PASS（主机 / 模拟器 / 打包） |
| Android 未执行 | A-S9、A-S10 | NOT RUN（系统撤销/Always-on、Doze） |
| Android 必须目标机 | A-S11、A-S12 | BLOCKED（arm64 真机、升级/回滚） |

W7（真实 Wintun）、A9（单核 pps/Doze）、A10（arm64 真机）仍分别是
`BLOCKED`、`NOT RUN`、`BLOCKED`；新增行没有把任何目标机项改成 PASS。

## 2. v0.5 路线图拆解

[`../ROADMAP.md`](../ROADMAP.md) §3.1 保留 P59 的背景、目标和非目标，把原来的
“任务清单（v0.5 候选）”拆成 8 个工作包：

| 工作包 | 范围 | 依赖 |
|---|---|---|
| V05-01 | trace 缓存配置面（`-trace-capacity`、`-trace-flush`、轮转/磁盘预算、配置契约） | 0.4.0 基线 |
| V05-02 | 缓存可观测（`status` + `/metrics` 的容量/已用/丢弃/flush 错误/分段计数） | V05-01 |
| V05-03 | 导出入口与流式扫描（子命令或脚本 ADR、复用 tracekit `Query`/`Scan`） | 0.4.0 基线 |
| V05-04 | 格式/聚合 golden（`json-array`/`csv`/`logfmt`、`count/sum/avg/p95`、group-by/top） | V05-03 |
| V05-05 | 运行时 JSONL 批量导出与 `trace_id`/时间窗对齐 | V05-03、V05-04 |
| V05-06 | 32768/65536 容量热路径复测与 >10% 回退守卫 | V05-01…V05-05 |
| V05-07 | observability 手册、迁移说明、release notes、vendored tracekit 重固定 | V05-01…V05-06 |
| V05-08 | 平台闭环平行轨道（W7/A9/A10 目标机证据） | 设备/权限 |

里程碑：M0 设计定稿（flag/入口 ADR/归一化规则）、M1 alpha（V05-01…03）、
M2 beta（V05-04…06）、M3 RC/发布（V05-07，V05-08 按设备证据）。拆解只规划，
不实现；`VERSION` 仍为 `0.4.0`。若 W7/A9/A10 仍未闭合，v0.5 只能声明
“平台预览”，不能声明真机 GA。

## 3. 契约快照

新增 [`tests/contract/testdata/p62_platform_compat_snapshot.json`](../../tests/contract/testdata/p62_platform_compat_snapshot.json)
固定以下内容：

- 19 项接入冒烟的 ID 与状态前缀（W7 `BLOCKED`、A9 `NOT RUN`、A10
  `BLOCKED`，其余 PASS/CI）。
- 23 个场景行的顺序、平台、状态和证据锚点（W-S1…W-S9、A-S1…A-S14）。
- v0.5 工作包 V05-01…V05-08 与里程碑 M0…M3。
- 迭代名 `P62`、分支 `p62-compat-roadmap`、基线 `63b42be`、版本 `0.4.0`。

`TestP62CompatRoadmapContract` 解析矩阵的 §2 / §2.1 / §2.2 与 ROADMAP，
逐项对比快照；同时检查验收记录、CHANGELOG 和验收索引互链。P56 契约只统计
§2 的 19 行，不把新场景计入 W1–A11；P61 契约的“当前迭代”标题更新为
“已合入”。

## 4. 验证

| 命令 | 结果 |
|---|---|
| `gofmt -l .` | 无输出 |
| `bash -n scripts/*.sh` | PASS |
| `go build ./...`、`go vet ./...` | PASS |
| `go test ./tests/contract -count=1` | PASS（含 `TestP62CompatRoadmapContract`） |
| `go test -count=1 ./...` | PASS |
| `scripts/smoke-windows-build.sh --no-release` | PASS（W0–W6/W8 PASS、Wine/W5 SKIP、W7 BLOCKED） |
| `scripts/smoke-platforms.sh --no-android-aar --no-release` | `PASS_WITH_BLOCKED`（A1/A2 PASS、A5/A8 SKIP、A9 NOT RUN、A10 BLOCKED） |

本轮没有重跑 x86_64 模拟器和 arm64 真机；A-S8/A-S14 的模拟器 PASS 沿用
P47/P49 证据，A-S9/A-S10 保持 NOT RUN，A-S11/A-S12 保持 BLOCKED。原始日志
保存在 `/tmp/opencode/p62/`（不提交）。

## 5. 结论

- 兼容回归矩阵从 19 项接入冒烟扩展为 19 + 23 项场景矩阵，issue #10/#11
  的构建机、主机、模拟器和目标机边界各自有唯一入口。
- v0.5 从一句草案变成 8 个工作包、4 个里程碑和明确依赖/退出准则，仍不改
  0.4.0 行为。
- 契约快照把矩阵和路线图钉住；任何状态升级或行数变化都必须同时更新快照
  和 P62 记录。
