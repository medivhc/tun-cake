# 24 小时稳定性（Soak）与 GA 发布检查清单

> 适用版本：P11 GA 硬化（1.1.x）。
> 关联脚本与测试：`scripts/soak-tun.sh`、`tests/integration/soak_test.go`、
> `go run ./bench/cmd/tun-cake-bench -mode soak`。

本文档定义 tun-cake 的长时间稳定性验证方法：24 小时真实 TUN soak、
加速采样（quick）门槛、内存/连接泄漏的判定与定位，以及正式发布前的
检查清单。数值阈值与当前实现绑定；修改队列、连接表或 trace 行为后应
同步更新本文和脚本。

## 1. 目标与范围

- **24 小时长稳**：真实 TUN + 网络命名空间内持续收发，覆盖稳态、过载、
  突发、AQM 关闭、空闲、连接抖动和进程重启。
- **内存/连接泄漏**：RSS、Go heap、文件描述符、线程数、连接表、队列
  backlog 和快照新鲜度必须收敛在固定上界内。
- **发布门槛**：quick soak 每次合入必跑；24 小时 full soak 是正式版本
  的发布门槛。加速采样不能替代 full soak 的趋势结论，但能提前发现
  “不收敛/卡死”类问题。

soak 只观察 tun-cake 自己的计数器和 `/proc/<pid>`，不依赖 iperf3，也不
修改宿主路由表。daemon 和流量生成器都在一次性 netns 内，退出时清理。

## 2. 自动化：`scripts/soak-tun.sh`

### 2.1 运行方式

```bash
# 快速门槛（约 2 分钟，默认 profile=quick）
sudo scripts/soak-tun.sh

# 1 小时缩短版 full（阶段按比例缩放，但 idle/buffer 有最小长度）
sudo SOAK_PROFILE=full SOAK_DURATION=3600 scripts/soak-tun.sh

# 正式 24 小时门槛
sudo SOAK_PROFILE=full scripts/soak-tun.sh

# 复用发布 tarball 内的二进制，不要求 Go 工具链
sudo TUNCAKE_BIN=$PWD/bin/tun-cake scripts/soak-tun.sh
```

要求：Linux、root/CAP_NET_ADMIN、`ip`、`python3`、`/dev/net/tun`；未设置
`TUNCAKE_BIN` 时用本机 Go 工具链构建 `cmd/tun-cake`。

### 2.2 Profile 与阶段

| 阶段 | quick | full | 目的 |
|---|---:|---:|---|
| warmup | 6s ×0.5 | 300s ×0.5 | 建立流表、连接表、缓冲池 |
| steady | 18s ×1 | 14400s ×1 | 稳态基线，观察 RSS/FD 斜率 |
| overload | 15s ×4 | 7200s ×2.5 | AQM 持续过载，确认 blue 丢弃受控 |
| burst | 10s ×8 | 3600s ×5 | 突发与入口队列上限 |
| buffer | 20s ×6（AQM 关） | 1800s ×3（AQM 关） | 验证 `limit`/bufferLimit 真的丢包而不是无限涨 |
| idle | 10s ×0 | 3600s ×0 | 连接必须按 `-conn-timeout` 过期，队列必须排空 |
| reconnect | 15s ×1.5 | 7200s ×1.2 | 源端口/套接字抖动，制造连接 churn |
| steady | 20s ×1 | 18000s ×1 | 抖动后恢复稳态 |
| mixed | — | 9000s ×2 | 混合过载与恢复 |
| steady | — | 21300s ×1 | 收尾稳态 |

full 的 stage 总时长正好 86400s（24h）。脚本默认每 6 小时强制重启一次
daemon（`SOAK_RESTART_INTERVAL=21600`），把启动/停止清理也纳入趋势。
`SOAK_DURATION` 缩放时会保证 `idle >= conn_timeout + 3s`、`buffer >= 8s`，
否则这两项检查没有意义。

### 2.3 环境变量

| 变量 | 默认 | 说明 |
|---|---|---|
| `SOAK_PROFILE` | `quick` | `quick` 或 `full` |
| `SOAK_DURATION` | profile 时长 | 总秒数；覆盖整条阶段表并等比缩放 |
| `SOAK_RATE_BITS` | `8000000` | 整形速率（bit/s） |
| `SOAK_PACKET_BYTES` | `1200` | UDP 报文总长（含 IP/UDP 头） |
| `SOAK_SAMPLE_INTERVAL` | 1s / 5s | 采样周期 |
| `SOAK_CONN_TIMEOUT` | `5s` / `30s` | 传给 daemon 的 `-conn-timeout` |
| `SOAK_RESTART_INTERVAL` | 45s / 21600s | 强制重启周期 |
| `SOAK_MAX_RSS_GROWTH_MB` | 64 / 128 | 单个 daemon 生命周期内允许的 RSS 增长 |
| `SOAK_ALLOW_INGRESS` | `1` | `1` 允许 ≤0.1% 入口丢包；`0` 要求严格为 0 |
| `SOAK_KEEP_SAMPLES` | quick=1/full=0 | 是否把 warmup 采样也写入 JSONL |
| `KEEP` | 未设置 | `KEEP=1` 保留工作目录（summary、JSONL、daemon 日志） |
| `TUNCAKE_BIN` | 自动构建 | 已存在的 `tun-cake` 二进制 |

### 2.4 输出

- `soak-summary.txt`：一行总结 + 失败项。退出码非 0 表示 FAIL。
- `soak-samples.jsonl`：每次采样的完整记录，字段包括
  `gen/phase/rss_kb/hwm_kb/fds/threads/packets/drops/buffer_drops/
  ingress_drops/flow_count/active_flows/idle_flows/backlog/snapshot_age/
  buffer_limit`。重启事件是 `type=restart` 的单独记录。
- `daemon.log`：daemon 的 stdout/stderr（含 runner error）。

快速查看失败点：

```bash
jq -c 'select(.type=="sample") | {at,phase,rss_kb,fds,threads,flow_count,backlog,snapshot_age}' \
  /tmp/tun-cake-soak.XXXX/soak-samples.jsonl | tail -40
```

## 3. 24 小时执行计划

1. **T-1 天**：用发布候选二进制跑 `quick`，确认构建、netns、权限和基线
   阈值都正常；归档 summary。
2. **T0**：在目标内核/网卡环境启动 full soak。记录二进制 SHA256、
   `git rev-parse HEAD`、内核版本、`nproc`、内存。
3. **每小时**：抽查 `soak-samples.jsonl` 的 RSS/FD/threads 是否单调异常；
   脚本自身每 6 小时重启 daemon，确认没有 “did not stop within 15s”
   告警。
4. **6/12/18 小时**：比较相邻 daemon 生命周期的启动 RSS、FD、线程数；
   允许有平台差异，但 generation 之间不应逐次抬高。
5. **24 小时**：等待 `PASS`，归档 `soak-summary.txt` + JSONL + daemon.log，
   记录完整路径和二进制 SHA256。FAIL 时按 §5 定位，修复后重新计时 24h，
   不能用“补跑几小时”代替完整窗口。

建议同时保存：
`/proc/<pid>/status`（VmRSS/VmHWM/Threads）、`/proc/<pid>/fd` 数量、
`ss -s`/`nstat` 快照（仅作环境参考）。

## 4. 通过/失败判据

脚本已经把这些判据自动化；人工复核时按同一口径：

| 检查 | 通过条件 | 失败含义 |
|---|---|---|
| RSS | 单个 generation 内增长 ≤ 预算（quick 64 MiB / full 128 MiB） | 内存泄漏或队列失控 |
| FD | generation 内增长 ≤ 16；重启后启动 FD 不超过首代 +16 | HTTP/控制连接泄漏 |
| 线程 | generation 内增长 ≤ 32；重启后不超过首代 +32 | goroutine/运行时线程泄漏 |
| 流表 | `flow_count ≤ tins × 1024 × 8` | 哈希表越界或统计错误 |
| 空闲连接 | `idle`/`settle` 阶段 `flow_count = active_flows = idle_flows = 0` | 连接表未过期 |
| 队列 | `idle` 后 `backlog = active_queues = 0` | 调度/整形卡住 |
| bufferLimit | `backlog ≤ buffer_limit + 3×MTU` | 限长未执行 |
| buffer 阶段 | AQM 关闭阶段必须出现 `buffer_drops` 增长 | `limit` 未接线 |
| 快照 | `snapshot_age ≤ 3s`（脚本用 100ms `-stats-interval`） | Runner/发布循环卡住 |
| 入口丢包 | 允许 ≤0.1%；超过即失败 | 入口队列持续溢出 |
| 重启 | 每次 SIGTERM 在 15s 内退出 | 关闭路径死锁/调度卡死 |

**注意**：Go 进程 RSS 在空闲后不一定下降（runtime 保留 arena），判断泄漏
看“是否持续增长并突破预算”，不要只看空闲 RSS 与启动 RSS 的差值。
`VmHWM` 是历史峰值，只用于解释预算，不作为每代比较基准。

## 5. 失败定位

### 5.1 RSS 增长

1. 先看同一时刻的 `backlog`：预计 RSS ≈ 常驻内存 + backlog + 入口缓冲。
   `backlog` 已归零但 RSS 仍逐代抬高，才是泄漏信号。
2. 用引擎级 soak 看 Go heap：

   ```bash
   go run ./bench/cmd/tun-cake-bench -mode soak -duration 5m \
     -flows 512 -memprofile /tmp/tun-cake-soak.mem
   go tool pprof -top /tmp/tun-cake-soak.mem
   ```

   `bench -mode soak` 不经过真实 TUN，适合区分“引擎/调度”与“TUN/控制面”。
3. 真实 TUN 场景下用 `KEEP=1` 保留 `daemon.log`，检查 `runner error`、
   分类失败或 trace 写入错误。

### 5.2 FD/线程增长

- FD：检查是否有 HTTP keep-alive 客户端不关闭；daemon 的 HTTP server 现在
  设置了 `ReadHeaderTimeout` / `ReadTimeout` / `WriteTimeout` / `IdleTimeout`，
  长连接会在 60s 空闲后回收。控制 socket 每连接有 5s deadline。
- 线程：Go runtime 会按 GOMAXPROCS 和 GC 需要创建线程；小幅波动正常。
  持续超过预算时用 `SIGQUIT` 抓 goroutine 栈，确认是否有忙等循环。

### 5.3 连接表/队列不收敛

- `flow_count` 高但 `active_flows` 为 0：说明 idle 行仍在保留窗口内，等待
  `-conn-timeout` 即可；超出窗口仍不归零才是 bug。
- `active_queues`/`backlog` 在 idle 后不归零：先确认 shaper 速率和
  `-interval`，再看 `tun-cake flows -active -sort backlog`。
- `buffer_drops` 为 0 且 backlog 超过 `buffer_limit`：说明限长路径未触发，
  检查 `Limit`/MTU 派生值和 overflow heap 的入堆/出堆更新。

### 5.4 快照陈旧 / 进程不退出

- `snapshot_age` 增长：Runner 主循环被单次 `Dequeue`/`Enqueue` 长时间占用。
  P11 已给 DRR 选择加“最多扫描常驻流数 +1 次”的上限，并在每包出队前检查
  `ctx`；若再次出现，重点查新增的 O(n) 路径。
- SIGTERM 超时：用 `kill -QUIT <pid>` 抓栈，确认主 goroutine 是否仍在
  调度循环；TUN 读阻塞应由 `dev.Close()` 解除。

### 5.5 trace 磁盘

soak 默认 `-trace-dir ""`（只保留内存 ring）。生产排障若打开 NDJSON，
必须自行配置轮转/保留：tracekit 目前按 8 MiB 分段但不自动删除旧段。
长时间高 pps 运行前先确认磁盘预算。

## 6. P11 已修复的稳定性问题

| 问题 | 现象 | 修复 |
|---|---|---|
| `limit`/bufferLimit 只统计不执行 | 持续过载时 flow FIFO 和 RSS 无上界 | `Engine.trimBuffer` 通过 overflow 最长队列堆按字节/包数硬限制丢包；`buffer_drops` 接线 |
| Runner 缓冲池固定 64 KiB/包 | 入口队列 3 万包可占约 2 GiB | `NewRunner` 按 `cfg.MTU` 分配读缓冲（未知 MTU 才退回 65535） |
| DRR host 除法导致选择循环不收敛 | 同一 host 大量 bulk 流时 `quantum` 可降到 0，单次 `Dequeue` 长时间占满 CPU，SIGTERM 15s 不退出 | `SelectFlow` 扫描上限 = 常驻流数 +1，超限强制服务队首；`Charge` 对负 deficit 做下界钳制 |
| 关闭响应受批次长度影响 | 过载时一个 batch 内无法响应 ctx | 每包出队前检查 `ctx.Done()` |
| HTTP metrics 无读写/空闲超时 | 半开连接可长期占用 goroutine/FD | `control.NewHTTPServer` 设置 ReadHeader/Read/Write/Idle/MaxHeader 上限 |

回归测试：`internal/engine/bufferlimit_test.go`、`internal/engine/runner_pool_test.go`、
`internal/drr/drr_test.go::TestSelectFlowBoundedUnderHostOverload`、
`tests/integration/soak_test.go`（连接 churn 上界、goroutine 生命周期）、
`internal/control/http_test.go::TestHTTPServerHasConnectionTimeouts`。

## 7. 发布检查清单

正式发布（打 tag/出 tarball）前逐项勾选；quick 是每次合入门槛，full 24h 是
版本门槛。机械项可直接跑 `scripts/release-checklist.sh` 并归档
`dist/release-checklist-report.md`：

```bash
scripts/release-checklist.sh              # git/版本/gofmt/build/vet/test/tarball
sudo scripts/release-checklist.sh --full  # + 真实 TUN 验收 + RUNBOOK 演练
sudo scripts/release-checklist.sh --all   # + quick soak
```

- [ ] 分支基于最新 `main`，工作区干净；不改动 `main` 本身。
- [ ] `gofmt -l .` 无输出；`go build ./...`、`go vet ./...` 通过。
- [ ] `go test ./... -count=1` 通过；有条件时加跑 `go test -race ./internal/...`。
- [ ] `CHANGELOG.md` 记录本次 Added/Changed/Fixed；版本号与 `main.go` 一致。
- [ ] `scripts/e2e-tun.sh acceptance` 通过（真实 TUN）。
- [ ] `scripts/bench-tun.sh` 基线与上一版对比，无未解释的吞吐/时延回退。
- [ ] `sudo scripts/soak-tun.sh`（quick）通过，summary 归档。
- [ ] `sudo SOAK_PROFILE=full scripts/soak-tun.sh` 连续 24h 通过，summary、
      JSONL、daemon.log 归档，记录二进制 SHA256 和内核/硬件信息。
- [ ] 逐条复核 summary：无 RSS/FD/线程/流表/连接/队列/快照失败；所有 WARN
      都有结论（环境噪声或已建 issue）。
- [ ] trace：soak/基准使用 `-trace-dir ""`；生产若开启 NDJSON，轮转/保留
      策略已确认，磁盘余量足够。
- [ ] `scripts/release.sh` 在干净目录构建 tarball；`sha256sum -c` 通过；
      tarball 内 `bin/tun-cake -version` 正确。
- [ ] 干净主机（无 Go）按 `docs/RELEASE.md` 解包、安装、跑 e2e/bench 冒烟。
- [ ] 回滚路径演练：旧二进制 + 旧配置可启动，`/healthz` 与 `status` 正常。
- [ ] 发布记录包含版本、commit、SHA256、验收人、日期和已知限制。
