# 用户视角验收（P16）

本目录回答一个和发布门禁不同的问题：**把 tun-cake 放到真实 TUN 上，用户
能感知的行为是否符合预期？** `scripts/e2e-tun.sh` 验证模块契约（整形速率、
per-tin 参数、ECN、limit），这里用三个可复述的用户故事验证组合行为。

- 运行入口：[`scripts/user-acceptance.sh`](../../scripts/user-acceptance.sh)
- 最近一次报告：[2026-12-12-p16.md](2026-12-12-p16.md)
- 生成物（不提交）：`dist/user-acceptance-report.md`

## 场景

| 场景 | 用户故事 | 注入 | 核心断言 |
|---|---|---|---|
| `call` | 一边下载大文件，一边开语音/视频通话 | diffserv4；8 Mbit/s 整形；bulk 1500 pps × 1500 B（18 Mbit/s，DSCP 0）+ voice 50 pps × 200 B（DSCP EF=46） | voice tin 峰值 sojourn ≤ 50 ms、均值 ≤ 20 ms，且比 bulk 峰值低 ≥ 4 倍；voice 零丢弃；总交付 ≥ 98%；速率 ±20% |
| `fair` | 三个客户端共享一条拥塞上行 | 6 Mbit/s 整形；3 个源主机各 900 pps × 1200 B（合计 25.9 Mbit/s） | 三方同时积压时已交付字节份额极差 ≤ 10 个百分点、最大/最小 ≤ 1.30；总交付 ≥ 98%；速率 ±20% |
| `bloat` | 上行被打满时，交互流量仍然可用 | 8 Mbit/s 整形；2 条流各 400 pps × 1500 B（9.6 Mbit/s，1.2× 过载），CoDel 默认 5 ms/100 ms | AQM 丢包 > 0 且 ≤ 25%；`buffer_drops`/`ingress_drops` = 0；全程 avg ≤ 150 ms、p50 ≤ 100 ms、p99 ≤ 1000 ms；后半程稳态 p50 ≤ 100 ms、p99 ≤ 500 ms；队列排空 |

所有场景都在一次性 network namespace 里创建 TUN（`10.99.0.1/24`），daemon
以 in-place qdisc 方式读写同一个设备；写回的包由隔离 namespace 丢弃，因此
只观察 daemon 自身计数。宿主路由表不会被修改，退出时清理 namespace、TUN、
socket 和临时目录。

## 运行

```bash
go build -o bin/tun-cake ./cmd/tun-cake

# 三个场景（默认），报告写入 dist/user-acceptance-report.md
sudo TUNCAKE_BIN=$PWD/bin/tun-cake scripts/user-acceptance.sh

# 只跑指定场景 / 指定报告路径 / 保留现场
sudo TUNCAKE_BIN=$PWD/bin/tun-cake scripts/user-acceptance.sh call bloat
sudo TUNCAKE_BIN=$PWD/bin/tun-cake scripts/user-acceptance.sh -o /tmp/ua.md fair
sudo TUNCAKE_BIN=$PWD/bin/tun-cake scripts/user-acceptance.sh --keep bloat
```

要求：Linux、root（`CAP_NET_ADMIN` + raw socket）、`iproute2`、Python 3、
`/dev/net/tun`。脚本失败时以非零退出并打印 daemon 日志；`--keep` 保留
work 目录和 `daemon.log`。

## 指标口径

- **sojourn**：引擎内 `dequeue - enqueue` 的虚拟/单调时钟差，即包在
  tun-cake 队列里的排队时间。`status` 的 `rtt_histogram`、per-tin
  `avg_delay_ns`/`peak_delay_ns` 都由它计算。
- 它是 **RTT proxy，不是端到端 TCP RTT**：不包含 TUN 写回、设备驱动、链路
  传输和对端处理时间。真实链路的用户 RTT 应在站点用 `bench-tun.sh` 或
  业务探针测量。
- `shaped_Bps` 用队列非空期间的累计交付字节对时间做最小二乘拟合，避免把
  排空尾部的零速率算进去。
- `drops` 是 AQM/队列丢弃总数；`buffer_drops` 专指 P11 队列字节上限触发，
  `ingress_drops` 指 ingress channel 满。后两者非零即视为容量/配置问题，
  而不是「AQM 有意丢弃」。
- `call`/`fair` 关闭 CoDel（`-target/-interval 1h`）并放大 limit，构造无损
  场景；`bloat` 保留默认 CoDel，用来验证时延上界和丢包归因。

## 结果索引

| 日期 | 版本/分支 | 报告 | 结论 |
|---|---|---|---|
| 2026-12-13 | P27 / `p27-android-e2e` | [android-e2e.md](android-e2e.md) | 主机关键路径 PASS；真机执行被环境阻塞（无 Android SDK/NDK/adb） |
| 2026-12-12 | 1.2.0 / `p16-product-deepening` | [2026-12-12-p16.md](2026-12-12-p16.md) | 3/3 PASS |
| 2026-12-12 | W-30/W-31 / `p23-cross-accept` | [2026-12-12-p23.md](2026-12-12-p23.md) | 主机 + 交叉编译 PASS；真实驱动/真机待目标环境 |

## 平台验收（W-30 / W-31 / P27）

Windows/wintun 与 Android VpnService 的真实设备验收入口、判定标准和
Evidence 模板见 [platform-acceptance.md](platform-acceptance.md)。Android 的
关键路径（service start → tunnel attach → traffic forwarding → rebuild →
stop）、主机侧等价测试和当前执行环境阻塞点见
[android-e2e.md](android-e2e.md)。该文档是 P27 的验收准备与阻塞说明；
只有 `scripts/e2e-windows.ps1` / `scripts/e2e-android.sh` 在目标环境通过后，
才应把对应平台记为真机 PASS。

## 限制

- 发送端是 Python UDP，接收端故意不存在；验证的是 daemon 的入队、分类、
  整形、AQM 和计数，不是完整转发链路。
- `call` 的 DSCP 由 `IP_TOS` 设置，验证分类表和 per-tin 调度；不模拟真实
  WebRTC 的自适应码率和重传。
- `fair` 用三个源地址代表三个客户端，同一 tin 内由 DRR 字节公平服务。
- 共享开发机的墙钟抖动会影响 pps/时延的绝对值；报告中的整形速率和
  sojourn 在多次运行间应保持同量级，异常时先看 `daemon.log` 和宿主负载。
