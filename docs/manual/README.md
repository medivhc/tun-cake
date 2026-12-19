# tun-cake 用户手册

> 状态：与 `main` 0.5.0 同步（含 P27/P29 Android E2E、P29 Windows 冒烟、P31 tracekit 历史版本、P38/P40 平台冒烟清单、P41 安装冒烟契约、P56 平台验收记录、P57 发布收尾、P59–P62 发布后回归/兼容矩阵/已知问题、P63–P68（含 P67 CLI/HTTP 契约）文档与契约收尾、P73–P78 的 V05-01…V05-06 trace 缓存/可观测/导出/运行时 JSONL/性能容量工作包，以及 P79 的 V05-07 文档、迁移、0.5.0 发布与 vendored tracekit `v0.5.0` 重新固定）；W-15 端到端门禁已合入，发布验收用
> `scripts/e2e-tun.sh acceptance`（shape/rtt/ecn/buffer），完整门禁用
> `scripts/release-checklist.sh --full`；出包用 `make dist`。
> Linux 为 GA；Windows/wintun 与 Android VpnService 为 preview，真机验收
> 入口和证据格式见 [docs/acceptance](../acceptance/README.md)。
> 设计依据：`docs/DESIGN.md`；部署前请先确认目标版本对应的实现状态。

本手册面向**部署与运维**，不重复算法推导。内容分为以下几部分：

| 文档 | 内容 | 适用读者 |
|---|---|---|
| [quickstart.md](quickstart.md) | 5 分钟构建、真实 TUN 冒烟、观察与下一步 | 第一次使用者 |
| [deployment.md](deployment.md) | 部署模型、内核/接口前提、systemd 示例、验证与回滚 | 运维、集成 |
| [cli.md](cli.md) | `tun-cake` 命令行用法、三种典型调用方式、退出码与信号 | 运维、开发 |
| [configuration.md](configuration.md) | JSON 配置文件、优先级、全部键与运维建议 | 运维、开发 |
| [observability.md](observability.md) | 结构化日志、`/metrics`、`/healthz`、Prometheus 抓取、运行时 JSONL 导出 | 运维、监控 |
| [troubleshooting.md](troubleshooting.md) | 部署排障：启动失败、运行期症状、日志 jq、metrics 判读、trace 事件核对 | 运维、值班、集成 |
| [ops-runbook.md](ops-runbook.md) | 专项 runbook：TUN 权限/命名空间、缓冲预算、AQM/整形调参 | 值班、调参 |
| [parameters.md](parameters.md) | CLI 参数与 `config.Config` 字段总表、单位与默认值 | 开发、调参 |

发布打包、版本注入与 0.5.0 发布门禁见
[../RELEASE.md](../RELEASE.md)；0.5.0 的发布说明与升级步骤见
[../release-notes/0.5.0.md](../release-notes/0.5.0.md)，版本排序与升级/回滚迁移见
[../migration-0.5.0.md](../migration-0.5.0.md)，Windows/Android 安装与回滚见
[../platform-install-smoke.md](../platform-install-smoke.md)。值班分诊、关键指标
速查与升级/回滚流程见
[../ops.md](../ops.md)。

## 当前实现状态（重要）

| 能力 | 状态 | 说明 |
|---|---|---|
| TUN 打开/读写（W-10） | **已合入 main** | `tunio`/`engine.Runner` 已接线；真实 TUN 冒烟见 `scripts/e2e-tun.sh` |
| 流分类与 set-assoc hash（W-11） | 已有基础实现 | `internal/classify`、`internal/flowset` |
| per-flow Cobalt / ECN（W-12） | **已合入 main** | Cobalt 状态机、ECN 标记与 dequeue 丢弃；见 `internal/aqm` |
| 统计/连接表查询 | 已有 | `tun-cake status` / `tun-cake flows`，见 [cli.md](cli.md) |
| 配置文件/结构化日志 | 已有 | `-config`、`-log-level`/`-log-format`，见 [configuration.md](configuration.md) |
| HTTP 指标/健康检查 | 已有 | `-metrics-listen`，见 [observability.md](observability.md) |
| 运行时 JSONL 导出 | 已有 | `-export-json`/`-export-interval`；队列时延、丢弃、DRR、conntrack，见 [observability.md §3](observability.md#3-运行时-jsonl-导出)；只读批量导出用 `trace export --runtime`（V05-05） |
| trace 只读导出 | 已有 | `tun-cake trace export` 支持 tracekit NDJSON 与 `tun-cake.runtime/v1`（`--runtime`），三格式与聚合、golden 见 [cli.md §3.3](cli.md#33-trace-export只读离线导出) |
| tracekit 接入 | **已合入 main（v0.5.0 library-only）** | `-trace-dir`/`-trace-level`/`-trace-capacity`/`-trace-flush`；缓存/容量/磁盘预算见 [observability.md §5](observability.md#5-trace-缓存配置与磁盘预算)，事件与字段见 [troubleshooting.md §7](troubleshooting.md#7-trace-接入点核对)；vendored 副本固定上游 `v0.5.0` |
| 真实 TUN 冒烟 | 已有 | `scripts/e2e-tun.sh`（netns + UDP 灌流 + shaper 断言） |
| DRR++ / 精确整形（W-13） | **已合入 main** | sparse/bulk 提升、host-load quantum、shaper 边界 |
| RTT 自适应 / ACK filter（W-14） | **已合入 main** | per-tin target/interval、dual-src host 计数、ACK filter（默认关闭） |
| 端到端门禁 G1（W-15） | **已合入 main** | 0-alloc、ACK filter/DRR A/B、per-tin RTT 参数；1.2.0 起 `scripts/e2e-tun.sh acceptance` 默认跑 shape/rtt/ecn/buffer |
| 发布门禁（W-16） | **已合入 main** | `scripts/release-checklist.sh --full`：build/vet/test、版本一致性、tarball、真实 TUN 验收与 RUNBOOK 演练 |
| Windows/wintun（W-30） | **preview** | 需要在管理员进程 + 同架构 `wintun.dll` 下运行；入口 `scripts/e2e-windows.ps1`，见 [platform-acceptance.md](../acceptance/platform-acceptance.md#2-windows--wintun-验收) |
| Android VpnService（W-31/P27） | **preview** | `VpnService.establish()` fd + `tunio.OpenFD`；主机 critical_path 已 PASS，真机受 SDK/NDK/adb 环境阻塞，见 [android-e2e.md](../acceptance/android-e2e.md) |

`-run` 仍不是完整转发网关（单 Engine goroutine、写回同一个 TUN）；上线前请读
[deployment.md](deployment.md) 与 [../RUNBOOK.md](../RUNBOOK.md) 的已知限制。

## 快速索引

- 第一次使用、想尽快跑起来：见 [quickstart.md](quickstart.md)。
- 想看内置帮助：`tun-cake help`（或 `-h`）；查询子命令用
  `tun-cake help status|flows|version`。
- 只想看有哪些命令行开关：见 [cli.md](cli.md) 的“参数速查”。
- 准备在主机上挂 TUN：见 [deployment.md](deployment.md) 的“部署检查清单”。
- 需要确认某个参数的单位（bit/s 还是 B/s）：见 [parameters.md](parameters.md) 的“单位约定”。
- 想用配置文件或调整日志：见 [configuration.md](configuration.md)。
- 要接 Prometheus、健康检查：见 [observability.md](observability.md)。
- 启动失败、丢包/时延异常、日志或 trace 不会看：见 [troubleshooting.md](troubleshooting.md)。
- TUN 打不开、缓冲/丢包怎么调、AQM 参数怎么选：见 [ops-runbook.md](ops-runbook.md)。
- 想用真实 TUN 验证整形：见 [deployment.md](deployment.md#71-真实-tun-冒烟--发布验收脚本)。
- 性能基线（吞吐/时延/抖动）与基准脚手架：见 [../benchmarks.md](../benchmarks.md)。
- 指标语义、告警阈值、JSON 样例与故障排查决策树：见 [../RUNBOOK.md](../RUNBOOK.md)。
- 集成/契约测试覆盖：见 `tests/integration/README.md`、`tests/contract/README.md`。
- 核心模块 Go API 与错误语义：见 [../contracts.md](../contracts.md)。
- 当前已知问题、目标机阻塞与关闭规则：见 [../known-issues.md](../known-issues.md)。
- Windows/Android 平台验收、critical_path 与证据模板：见
  [../acceptance/platform-acceptance.md](../acceptance/platform-acceptance.md)、
  [../acceptance/android-e2e.md](../acceptance/android-e2e.md)。

## 待补全（TODO）

- [x] 部署排障手册：启动失败、运行期症状、日志 jq、metrics 判读、trace 接入点核对（`troubleshooting.md`）
- [ ] 各 Diffserv tin 模式的运维建议与 DSCP 映射示例（W-13 后）
- [x] ACK filter 两种模式的适用场景与风险（W-14 后）
- [ ] 配置热更新（`Reconfigure`）的运维流程与限制（阶段 2）
