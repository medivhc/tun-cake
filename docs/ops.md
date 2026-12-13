# 运维手册：故障排查、监控与升级/回滚

> 适用版本：`0.4.0`（含 P11 `limit` 强制执行、P13 指标、P14 指标契约、
> P17 RTT/ACK 记账、W-10 TUN 帧统计）。当前数据面是**单 Engine goroutine、
> 单方向、Linux TUN**，
> 改配置或换二进制都需要重启，**不支持热更新**。
>
> 本文是值班和变更时用的“短路径”：先看这里分诊，再按链接进入细节。
> 完整指标语义、PromQL、告警规则与决策树见 [RUNBOOK.md](RUNBOOK.md)；
> 启动失败与日志配方见 [manual/troubleshooting.md](manual/troubleshooting.md)；
> TUN 权限/命名空间、缓冲预算与 AQM 调参见
> [manual/ops-runbook.md](manual/ops-runbook.md)；
> 部署模型与 systemd 示例见 [manual/deployment.md](manual/deployment.md)。

---

## 1. 五分钟故障排查表

值班原则：**先判断问题在引擎内还是引擎外**。tun-cake 只能看到自己 TUN 与
Engine 之间的排队；网卡 qdisc、驱动、交换机和上游链路的时延/丢包不会出现在
本文指标里。

| 症状 | 先看 | 常见原因 | 立即动作 |
|---|---|---|---|
| 服务起不来 / 进程退出 | `journalctl -u tun-cake -n 100`、退出码 | JSON 配置错误、TUN 打开失败、端口/socket 被占用 | 用不带 `-run` 的命令校验配置；检查 `/dev/net/tun`、接口名、权限 |
| `status` 连不上 | 进程是否存在、`ls -l <socket>` | 守护进程没运行、`-socket` 路径不一致、父目录权限 | 对齐 `-socket`；确认运行用户可访问目录 |
| `/healthz` 返回 503 | 启动日志、`-stats-interval` | 还没有发布第一份快照 | 等 1–2 个 `stats_interval`；仍 503 则查 Engine/Runner 是否卡住 |
| 完全没流量 | `tun_cake_packets_total`、`ip -s link` | TUN 没挂上、路由没指向、读写端未接线 | 查 `ip addr`/`ip route`、TUN 计数；开 `-log-level debug` |
| 时延高 | `tin_backlog_bytes`、实际速率、`snapshot_age_seconds` | 队列积压、整形速率不匹配、主机 CPU 饱和 | 先看 backlog；按 §1.1 判断引擎内/外 |
| 丢包 | `drop_reasons_total`、`drops_total`、`ingress` | AQM 主动丢弃、入口队列溢出、配置速率过低 | 先归因；`ingress` 丢包优先处理（§2.3） |
| 队列持续堆积 | 每 tin backlog、`flows -sort backlog` | 入口 > 整形速率；单流/哈希集中；已达 `limit` | 先限流/调 `rate`，再考虑 flow 模式 |
| 吞吐上不去，`overlimit` 增长 | `drop_reasons_total{reason="overlimit"}` | 整形速率低于业务需求 | 提高 `-rate` 或降低上游；注意 `overlimit` **不是丢包** |
| 吞吐远高于 `-rate` | `rate(tun_cake_bytes_total[1m])` | 单位弄反（bit/s vs B/s）、底层还有 qdisc | 核对 `-rate`；底层改为 `noqueue` |
| 指标陈旧但进程还在 | `tun_cake_snapshot_age_seconds` | Engine 循环卡住、CPU 饥饿、trace 写盘阻塞 | 抓 goroutine/CPU；临时降日志与 trace；准备重启或回滚 |

### 1.1 时延高：先看 backlog

```text
backlog 高
└─ 时延是排队的结果 → 按 §2.5 估算排队时延，先限流/查 rate

backlog 低
├─ 引擎内 sojourn 也低 → 问题在引擎外：网卡 qdisc/驱动/交换机/主机调度
├─ 用户报时延但指标正常 → 用 tracekit/抓包确认路径，别只盯 AQM
└─ 检查 rate 是否高于真实链路（包会在下游 qdisc 排队，引擎 backlog 反而低）
```

### 1.2 丢包：先分 reason

- `ingress`：Runner 入口 channel 满，读协程丢新包；**不计入 `drops_total`**，
  是最容易漏掉的隐性丢包。先查 CPU/GC/trace 写盘，再考虑放大 `ingress_queue`。
- `blue`：Cobalt/BLUE 主动 AQM 丢弃；过载时出现是预期行为，关键看丢包率是否
  超过业务 SLO。
- `overlimit`：队列空但整形器未到期时又收到包；**不是丢包**，包仍入队。
- `ack`：只在 `-ack-filter filter|aggressive` 时出现，会计入 `drops_total`。
- `buffer`：backlog 超过 `limit`/`bufferLimit`，P11 起从最长队列丢包；增长说明
  “限长在工作”，先核对 backlog 是否符合预算。

---

## 2. 监控指标说明

### 2.1 端点与开启方式

| 通道 | 开启方式 | 内容 | 用途 |
|---|---|---|---|
| `/metrics` | `-metrics-listen 127.0.0.1:9090` | Prometheus text `0.0.4`，最新快照 | 长期监控与告警 |
| `/healthz` | 同上 | `200 ok` / `503 no snapshot published yet` | 启动探针；**只表示快照存在，不表示数据面健康** |
| `/status` | 同上或 `tun-cake status -json` | 配置、全局/每 tin 计数 | 人工排障与脚本 |
| `/flows` | `tun-cake flows`（Unix socket） | 连接/队列级明细 | 找大象流、单流丢包、哈希冲突 |
| tracekit | `-trace-dir <dir>` | 每包 NDJSON | 单包轨迹复现 |

```bash
curl -fsS 127.0.0.1:9090/healthz
curl -fsS 127.0.0.1:9090/metrics | grep -E 'tun_cake_(up|snapshot_age_seconds|packets_total|drops_total)'
tun-cake status -json -socket /run/tun-cake.sock | jq '{uptime_ns, snapshot_at, queue_depth_bytes, flow_count, connections}'
```

只允许 `GET`/`HEAD`；`-metrics-listen` 没有认证/TLS，生产只绑 `127.0.0.1` 或
内网管理地址。

### 2.2 关键全局指标

| 指标 | 类型 | 含义 | 运维要点 |
|---|---|---|---|
| `tun_cake_build_info{version}` | gauge（恒为 1） | 版本信息 | 升级后核对版本 |
| `tun_cake_up` | gauge | 是否已有至少一份快照 | 启动初期为 0 正常；长期 0 见 §1 |
| `tun_cake_snapshot_age_seconds` | gauge | 最新快照年龄 | 持续增大 = 快照发布停滞 |
| `tun_cake_packets_total` | counter | **已交付**包数 | 不含入队后被 AQM 丢弃的包 |
| `tun_cake_bytes_total` | counter | 已交付线上字节 | `rate * 8` 得到交付 bit/s |
| `tun_cake_drops_total` | counter | 引擎丢弃总数 | **不含 `ingress`**，见 §2.3 |
| `tun_cake_ecn_marks_total` | counter | CE 标记数 | 标记不是丢弃，需要发送端支持 ECN |
| `tun_cake_ack_dropped_bytes_total` | counter | ACK filter 省掉的线上字节 | 仅 `ack_filter != none` 时非 0 |
| `tun_cake_drop_reasons_total{reason}` | counter | 可归因丢弃/事件 | `blue/overlimit/ack/buffer/ingress` |
| `tun_cake_classify_packets_total{result}` | counter | 流表 `hit`/`miss` 次数 | 命中率低不一定是故障 |
| `tun_cake_classify_hit_ratio` | gauge | 流表命中率 **0..1** | `status` 的 `classify_hit_rate` 是 0..100 |
| `tun_cake_queue_depth_packets` / `_bytes` | gauge | 引擎当前排队包数/字节 | 所有 tin 汇总；瞬时值，不是累计 |
| `tun_cake_drop_ratio` | gauge | 累计丢包率，**含 ingress** | `(drops+ingress)/(packets+drops+ingress)` |
| `tun_cake_aqm_drop_ratio` | gauge | 累计 AQM 丢包率，**不含 ingress** | `drops/(packets+drops)` |
| `tun_cake_active_queues` | gauge | 有排队包的 flow 数 | 有流量就非 0，不适合单独分页 |
| `tun_cake_flows{state}` | gauge | `active` / `idle` 连接数 | `idle` 受 `conn_timeout` 影响 |

所有计数器都是**进程生命周期**，重启归零；告警必须用 `rate`/`increase`。
`drop_ratio` 这类 gauge 是**进程启动以来的累计比率**，不能反映当前瞬时丢包，
不要用它判断“是否已经恢复”；持续观察应优先用 §2.5 的 `rate()` 表达式。建议
`scrape_interval <= 3 × stats_interval`（默认 `stats_interval=1s`，5s 抓取足够）。

### 2.3 丢弃归因（重点）

| `reason` | 何时增加 | 真丢包？ | 计入 `drops_total`？ |
|---|---|---:|---:|
| `blue` | Cobalt/BLUE 判定丢弃 | ✅ | ✅ |
| `overlimit` | 队列空但整形器未到期的入队事件 | ❌ | ❌ |
| `ack` | ACK filter 丢弃（默认 `none` 时不产生） | ✅ | ✅ |
| `buffer` | 超过 `limit` 包数或 `bufferLimit` 字节 | ✅ | ✅ |
| `ingress` | Runner 入口 channel 满 | ✅ | ❌ |

计算“总丢包率”时至少同时考虑两者：

```text
(Δdrops_total + Δingress) / (Δpackets_total + Δdrops_total + Δingress)
```

`drops_total` 与 `sum(drop_reasons_total)` 不保证严格相等：分类失败、tin 越界、
找不到 flow 等入队错误路径也会增加 `drops_total`，但没有 `reason` 标签。

### 2.4 每 tin 与延迟指标

`tin` 标签是 `0..N-1`；`besteffort` 只有 tin 0。常用每 tin 指标：

- `tun_cake_tin_sent_packets_total` / `_bytes_total`：已交付量。
- `tun_cake_tin_dropped_packets_total`、`tun_cake_tin_ecn_marks_total`。
- `tun_cake_tin_drop_ratio`：该 tin 的累计 `dropped/(sent+dropped)`。
- `tun_cake_tin_backlog_bytes`、`tun_cake_tin_queued_packets`：当前排队。
- `tun_cake_tin_avg_delay_seconds` / `_peak_delay_seconds`：引擎内 sojourn。
- `tun_cake_tin_base_delay_seconds`：P17 的 EWMA sojourn 估计（`rtt-auto`
  的输入；默认关闭时也可用来观察缓变时延）。
- `tun_cake_rtt_seconds`、`tun_cake_tin_rtt_seconds`：sojourn 直方图。

两个容易踩的坑：

1. 每个 tin 的 `sent_packets` / `sent_bytes` / `dropped_packets` / `ecn_marks`
   / `ack_dropped_bytes` 这些 `_total` 在代码里以 **gauge** 暴露，尽管名字带
   `_total`；它们仍单调递增，`rate()`/`increase()` 通常可用，但不要依赖类型
   元数据做自动推断。
2. `avg_delay`/`peak_delay`/`rtt_seconds` 是引擎内**入队→出队 sojourn**，
   不是端到端 TCP RTT；`peak` 是进程生命周期内最大值，重启归零。

### 2.5 常用 PromQL

```promql
# 交付包速率（pps）
sum(rate(tun_cake_packets_total[1m]))

# 交付吞吐（bit/s）
sum(rate(tun_cake_bytes_total[1m])) * 8

# 入口丢包率（最需要关注的隐性丢包）
sum(rate(tun_cake_drop_reasons_total{reason="ingress"}[5m]))
/
clamp_min(
  sum(rate(tun_cake_packets_total[5m]))
  + sum(rate(tun_cake_drop_reasons_total{reason="ingress"}[5m])),
  1
)

# AQM 主动丢弃率
sum(rate(tun_cake_drop_reasons_total{reason="blue"}[5m]))
/
clamp_min(
  sum(rate(tun_cake_packets_total[5m]))
  + sum(rate(tun_cake_drop_reasons_total{reason="blue"}[5m])),
  1
)

# 总排队字节与快照新鲜度
sum(tun_cake_tin_backlog_bytes)
tun_cake_snapshot_age_seconds

# 估算引擎内排队时延（秒）；rate_bits 换成站点实际值
# rate_bits=0（不限速）时不能这样估算
sum(tun_cake_tin_backlog_bytes) * 8 / 100000000
```

### 2.6 告警起点

阈值不是 SLO，必须结合链路速率、业务可接受丢包率与实测基线调整。建议从
下面几条开始，完整 rules 见 [RUNBOOK.md §3](RUNBOOK.md#3-告警阈值建议)。

| 告警 | 起点表达式 | 级别 |
|---|---|---:|
| 抓取失败 | `up{job="tun-cake"} == 0` | P1 |
| 无快照 | `tun_cake_up == 0` | P1 |
| 快照陈旧 | `tun_cake_snapshot_age_seconds > 30 and tun_cake_up == 1` | P1 |
| 入口丢包 | ingress 丢包率 `> 0.0001` | P1 |
| AQM 丢包偏高 | blue 丢包率 `> 0.01` | P2 |
| ECN 标记偏高 | ECN 比例 `> 0.10` | P2 |
| backlog 高 | `max(tun_cake_tin_backlog_bytes) > 1e6` | P2 |

backlog 阈值按站点速率算更稳妥：

```text
预期队列字节 ≈ rate_bits / 8 × target_seconds
告警阈值       ≈ 10 × 预期队列字节
```

例如 100 Mbit、`target=5ms`：预期约 62.5 KB，10 倍约 625 KB；1 Gbit 同 target
约 6.25 MB。若把 `stats_interval` 调到 30s 以上，告警的 `for`/阈值也要同步放大
到至少 `3 × stats_interval`，避免启动或低刷新率误报。

---

## 3. 升级流程

### 3.1 升级前检查

1. **记录当前版本与配置**：
   ```bash
   tun-cake -version
   curl -fsS 127.0.0.1:9090/metrics | grep tun_cake_build_info
   sudo cp -a /etc/tun-cake/config.json /etc/tun-cake/config.json.bak
   sudo cp -a /usr/local/bin/tun-cake /usr/local/bin/tun-cake.prev
   ```
2. **校验新配置**（如果本次也改配置）：不带 `-run` 运行一次，它会打印最终
   Config 与内部速率，不碰设备：
   ```bash
   ./tun-cake -config /etc/tun-cake/config.json.new
   ```
3. **校验发布物**：从 `dist/` 解包后先验 SHA-256：
   ```bash
   cd dist && sha256sum -c SHA256SUMS
   cat release-manifest.txt
   ```
4. **选择窗口**：当前单实例重启会短暂中断该方向的数据面；多实例逐台滚动，
   每台观察至少 10 分钟或一个业务高峰。

### 3.1.1 0.2.1 补丁升级要点

0.2.1 是 0.2.0 的补丁版，配置键、CLI 参数、控制 socket、指标名和 tracekit
NDJSON schema（`v:1`）均未变化，按上面的流程直接替换二进制或 AAR 即可：

- Linux：确认 `tun-cake -version` 与 `tun_cake_build_info{version="0.2.1"}`
  一致；本轮改动集中在 Android 重连、Windows 冒烟、基准复测和 vendored
  tracekit，不涉及数据面行为开关。
- Android：使用 `tun-cake-0.2.1-android-arm64.aar` 重新构建，`versionCode`
  为 4；`disconnect()`/`rebuild(fd)` 已可用于断流恢复，升级后建议在灰度设备
  上跑一次 `scripts/e2e-android.sh`。
- Windows：仍需匹配架构的 `wintun.dll` 和提权；升级后先跑
  `scripts/smoke-windows.ps1`，真实转发再用 `scripts/e2e-windows.ps1` 验证。
- 回滚：恢复 0.2.0 的二进制/AAR 并重启即可，两版配置可互换。完整步骤见
  [release-notes/0.2.1.md](release-notes/0.2.1.md) 和本文 §4。

### 3.1.2 0.2.2 发布准备要点

0.2.2 与 0.2.1 使用同一打包契约，配置键、CLI、控制 socket、指标名和
tracekit NDJSON schema 均未变化；本轮主要是版本对齐、发布说明草稿和 tag
流程演练，另补跑 P38 平台冒烟清单中可在构建机验证的项目。

- Linux：仍是 GA，升级后核对 `tun-cake -version` 与
  `tun_cake_build_info{version="0.2.2"}`；回滚到 0.2.1 时配置可直接复用。
- Android：AAR 为 `tun-cake-0.2.2-android-arm64.aar`，`versionName=0.2.2`、
  `versionCode=5`；真机 VPN 授权/转发仍需按
  [`android-e2e.md`](acceptance/android-e2e.md) 执行。
- Windows：构建/打包与 PE 版本检查见 [`platform-smoke.md`](platform-smoke.md)；
  真实 Wintun 转发仍需要管理员权限和匹配的 `wintun.dll`。
- 发布：tag 只应由协调者在合入 `main` 后创建；演练步骤见
  [RELEASE.md §3.12](RELEASE.md#312-p39-022-release-prep-and-tag-flow-rehearsal-2026-12-13)。

### 3.1.3 0.3.0 升级与迁移要点

0.3.0 是 0.2.x 之后的第一个 minor release，配置键、CLI flag、控制
socket、指标名和 tracekit NDJSON schema（`v:1`）仍保持兼容；需要迁移的是
**版本排序认知**和 **Android versionCode**，不是数据面配置。完整说明见
[`migration-0.3.0.md`](migration-0.3.0.md)。

- Linux：替换二进制后重启，核对 `tun-cake -version` 和
  `tun_cake_build_info{version="0.3.0"}`。0.2.2 的配置与 0.3.0 互换即可用。
- Android：AAR 为 `tun-cake-0.3.0-android-arm64.aar`，`versionName=0.3.0`、
  `versionCode=6`；从 0.2.2 升级时按正常 APK 升级安装。若要回滚到低
  versionCode，需先卸载或使用 `adb install -d`，并重新授予 VPN 权限。
- Windows：安装步骤不变；发布 zip 仍不包含 `wintun.dll`。安装冒烟清单见
  [`platform-install-smoke.md`](platform-install-smoke.md)。
- 版本排序：`0.3.0` 取代 1.2.0/1.3.0 的发布序列，单纯按 semver 数字比较会
  把 0.3.0 误判为更旧；自动化请按 tag/发布日期或显式白名单判断。

### 3.1.4 0.4.0 升级要点

0.4.0 是 0.3.0 之后的 release-candidate finalize，配置键、CLI flag、控制
socket、指标名和 tracekit NDJSON schema（`v:1`）保持兼容；没有破坏性变更。

- Linux：替换二进制后重启，核对 `tun-cake -version` 和
  `tun_cake_build_info{version="0.4.0"}`。
- Android：AAR 为 `tun-cake-0.4.0-android-arm64.aar`，`versionName=0.4.0`、
  `versionCode=7`；从 0.3.0 可直接 `adb install -r`，回滚到 0.3.0 需
  `adb install -d`。
- Windows：安装步骤不变；发布 zip 仍不包含 `wintun.dll`。
- 版本排序：沿用 0.3.0 的规则，`0.4.0` 仍取代 1.2.0/1.3.0，不要按 semver
  数字自动比较；详见 [`migration-0.3.0.md`](migration-0.3.0.md)。
- 迁移与安装细节：[`migration-0.4.0.md`](migration-0.4.0.md)、
  [`platform-install-smoke.md`](platform-install-smoke.md)。

### 3.2 二进制升级

```bash
# 1) 停服务（Restart=on-failure 不会在主动 stop 后拉起）
sudo systemctl stop tun-cake

# 2) 原子替换二进制（保留上一版）
sudo install -m 0755 tun-cake-<new-version> /usr/local/bin/tun-cake.new
sudo mv /usr/local/bin/tun-cake.new /usr/local/bin/tun-cake

# 3) 如配置有变更，校验后再替换
sudo ./tun-cake -config /etc/tun-cake/config.json.new
sudo mv /etc/tun-cake/config.json.new /etc/tun-cake/config.json

# 4) 启动
sudo systemctl start tun-cake
```

当前**没有热更新**：不要用 `kill -HUP` 期待重载配置；信号只用于优雅退出。

### 3.3 升级后验证

```bash
# 版本与健康
tun-cake -version
curl -fsS 127.0.0.1:9090/healthz
curl -fsS 127.0.0.1:9090/metrics | grep -E 'tun_cake_(up|build_info|snapshot_age_seconds)'

# 数据面是否在交付
tun-cake status -json -socket /run/tun-cake.sock | jq \
  '{uptime_ns, snapshot_at, packets: .global.packets, drops: .global.drops}'
tun-cake flows -active -sort backlog -limit 20 -socket /run/tun-cake.sock

# 可选：真实 TUN 验收（需要 root / netns）
sudo scripts/e2e-tun.sh acceptance
```

至少观察以下项 5–10 分钟：`up=1`、`snapshot_age_seconds` 不持续增长、
`ingress` 不增长、`blue` 丢包率符合预期、各 tin backlog 回落、业务 RTT/重传正常。

### 3.4 配置升级（不换二进制）

配置变更同样需要重启。推荐“写新文件 → 静态校验 → 维护窗口替换 → 观察 →
保留 `.bak`”。完整流程与各场景 JSON 样例见
[RUNBOOK.md §4](RUNBOOK.md#4-json-配置样例全集)。

注意当前能力边界：

- `limit`/`bufferLimit` **已执行**（P11），超限从最长队列丢包。
- `memory_limit` 仍是保留字段，不会限制内存。
- `ack_filter` 已接线但默认 `none`；启用前先在灰度观察 ACK 丢弃与重传。
- 热更新不支持；`rtt-auto`（P17）默认关闭，开启后需观察 target/interval 与丢包。

---

## 4. 回滚流程

### 4.1 触发条件

出现以下任一情况，优先回滚而不是继续调参：

- 持续 `ingress` 丢包或 AQM 丢包率明显超出 SLO；
- backlog 不回落，`buffer` 持续增长且业务时延恶化；
- `snapshot_age_seconds` 持续增大、Engine 卡住或 CPU 打满；
- 升级后业务 RTT/重传/可用性明显变差，短时间无法定位。

### 4.2 配置回滚（最快）

```bash
sudo cp -a /etc/tun-cake/config.json.bak /etc/tun-cake/config.json
sudo systemctl restart tun-cake
```

### 4.3 二进制回滚

```bash
# 1) 停服务并恢复上一版二进制
sudo systemctl stop tun-cake
sudo install -m 0755 /usr/local/bin/tun-cake.prev /usr/local/bin/tun-cake

# 2) 如配置也变了，恢复上一版配置
sudo cp -a /etc/tun-cake/config.json.bak /etc/tun-cake/config.json

# 3) 启动并确认版本
sudo systemctl start tun-cake
tun-cake -version
```

### 4.4 回滚后验证

```bash
curl -fsS 127.0.0.1:9090/healthz
curl -fsS 127.0.0.1:9090/metrics | grep -E 'tun_cake_(up|build_info|snapshot_age_seconds|drop_reasons_total)'
tun-cake status -socket /run/tun-cake.sock
```

确认 `build_info` 版本已回到预期、`up=1`、`ingress` 不再增长、backlog 回落。
若回滚后仍异常，按 §1 的分诊表继续排查，并保留日志、`SIGQUIT` goroutine dump
和 trace 现场。

### 4.5 完全移除/恢复底层 qdisc

如果站点决定撤掉 tun-cake：

```bash
sudo systemctl disable --now tun-cake
sudo ip link del <tun-name>
# 若之前手工改过底层 qdisc，恢复原配置（示例）
sudo tc qdisc replace dev <iface> root noqueue
```

---

## 5. 变更记录与参考

每次变更至少记录：配置版本、二进制版本、`rate`/`target`/`tin`/`flow` 变更、
观察结果和回滚点。发布与打包细节见 [RELEASE.md](RELEASE.md)；
长稳与发布前验证见 [SOAK.md](SOAK.md)。

| 需要 | 文档 |
|---|---|
| 完整指标语义、PromQL、告警 rules、决策树 | [RUNBOOK.md](RUNBOOK.md) |
| 启动失败、运行期症状、日志 jq、trace 字段 | [manual/troubleshooting.md](manual/troubleshooting.md) |
| `/metrics`、`/healthz`、Prometheus 抓取 | [manual/observability.md](manual/observability.md) |
| 部署模型、systemd、真实 TUN 冒烟 | [manual/deployment.md](manual/deployment.md) |
| CLI、配置键、参数单位 | [manual/cli.md](manual/cli.md)、[manual/configuration.md](manual/configuration.md)、[manual/parameters.md](manual/parameters.md) |
| 性能基线与回归门禁 | [benchmarks.md](benchmarks.md) |
