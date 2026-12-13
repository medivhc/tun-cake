# 运维 Runbook：TUN 权限、缓冲与 AQM 调参

> 适用版本：`0.3.0`（P11 `limit` 强制执行、P13 指标、P17 RTT/ACK 记账、W-10 TUN 帧统计、P27/P29 Android E2E、P29 Windows 冒烟、P38 平台冒烟清单）。
> 面向：首次上线、值班排障、容量调参。
>
> 本文只覆盖三类高频问题：**TUN 打不开/权限**、**缓冲与丢包归因**、
> **AQM/整形参数怎么调**。完整指标语义、告警规则与升级/回滚见
> [../RUNBOOK.md](../RUNBOOK.md) 和 [../ops.md](../ops.md)；启动失败与日志
> 配方见 [troubleshooting.md](troubleshooting.md)。

---

## 0. 五分钟自检

```sh
# 1) 进程、版本、配置是否一致
tun-cake -version
tun-cake -config /etc/tun-cake/config.json      # 只校验，不碰设备

# 2) 权限与设备
id
ls -l /dev/net/tun
ip -d link show tun-cake0

# 3) 控制面与指标面
tun-cake status -socket /run/tun-cake.sock
curl -fsS 127.0.0.1:9090/healthz
curl -fsS 127.0.0.1:9090/metrics | grep -E 'tun_cake_(up|drops_total|drop_reasons_total|tin_backlog_bytes)'
```

判断顺序：**先确认 TUN 真的在同一个 netns 且能打开，再看丢包 reason，
最后才动 target/interval/limit**。参数调错通常只会让症状换一种表现。

---

## 1. TUN 权限与命名空间

### 1.1 常见报错与原因

以下报错文本来自 `tun-cake` 当前实现（`internal/tunio` 包装后的真实输出）：

| 报错（stderr） | 原因 | 处理 |
|---|---|---|
| `open TUN: tunio: open "tun-cake0" (mtu 1500): operation not permitted` | 非 root 且无权创建 TUN；或缺少 `CAP_NET_ADMIN` | 用 root 启动，或给进程授予 `CAP_NET_ADMIN` |
| `open TUN: ... failed to set MTU of TUN device: operation not permitted` | 设备已存在，但进程无权修改 MTU（常见于普通用户附着已有 TUN） | 同上；确认 capability 作用在正确的 user/net namespace |
| `open TUN: tunio: open "tun-cake0" (mtu 1500): CreateTUN("tun-cake0") failed; /dev/net/tun does not exist` | 主机/容器没有 `/dev/net/tun` | 加载 `tun` 模块并创建设备；容器需显式传入 |
| `open TUN: ... device or resource busy` | 同名 TUN 已被其他进程独占，或名称冲突 | 换 `-tun` 名称，或停掉占用进程 |
| `open TUN: ... invalid argument` / 名称相关错误 | 接口名超过 15 字节（`IFNAMSIZ` 限制） | 使用 ≤15 字符的接口名 |

检查设备节点：

```sh
ls -l /dev/net/tun          # 期望 crw-rw-rw- ... 10, 200
stat -c '%F %a %t:%T' /dev/net/tun   # %t:%T 为十六进制主/次设备号：a:c8

# 节点不存在时（需要 root；容器里通常由宿主机/运行时提供）
modprobe tun
mkdir -p /dev/net
mknod /dev/net/tun c 10 200
chmod 666 /dev/net/tun
```

### 1.2 root、CAP_NET_ADMIN 与 systemd

- 打开/创建 TUN、设置 MTU、建 netns 都需要 `CAP_NET_ADMIN`。
- `scripts/e2e-tun.sh` **要求 uid 0**（脚本自己检查 `id -u`），仅有
  `CAP_NET_ADMIN` 不能跑这个脚本；手工启动守护进程时二者皆可。
- 发行版若提供 `setcap`，可只给二进制授权：

  ```sh
  sudo setcap cap_net_admin+ep /usr/local/bin/tun-cake
  getcap /usr/local/bin/tun-cake
  ```

  升级二进制后需要重新执行；不建议把 capability 留在可被普通用户替换的
  路径上。生产环境更推荐 systemd 单元：

  ```ini
  [Service]
  AmbientCapabilities=CAP_NET_ADMIN
  CapabilityBoundingSet=CAP_NET_ADMIN
  NoNewPrivileges=true
  # 若单元设置了 DevicePolicy=closed，还需要：
  # DeviceAllow=/dev/net/tun rw
  ```

  修改后 `sudo systemctl daemon-reload && sudo systemctl restart tun-cake`，
  再用 `journalctl -u tun-cake -n 50` 确认 `attached` 日志。

- 容器中至少需要：

  ```sh
  docker run --device /dev/net/tun --cap-add NET_ADMIN ...
  ```

  只挂载设备但不给 `NET_ADMIN` 时，通常会在创建 TUN 或设置 MTU 时失败。

### 1.3 最容易误判：TUN 不在同一个 netns

TUN 设备是 **per-netns** 的。若先用 `ip netns exec ns1 ip tuntap add ...`
创建设备，却在宿主机 netns 启动 `tun-cake -run`，守护进程会**在宿主机
新建一个同名 TUN**，日志仍然显示 `attached`，但 netns 里的计数器不会动。

症状：

- `attached` 成功，`tun-cake status` 正常，但业务侧完全没流量；
- `ip -n ns1 -s link show tun-cake0` 的 RX/TX 不增长；
- 宿主机上出现同名接口（`ip -d link show tun-cake0`）。

核对方法：

```sh
pid=$(pgrep -f 'tun-cake -run' | head -1)
readlink /proc/$pid/ns/net
ip netns identify "$pid"          # 若在命名空间内会打印名称
ip netns exec ns1 readlink /proc/self/ns/net
```

修复：让守护进程和 TUN 处于同一 netns，例如
`ip netns exec ns1 tun-cake -run -tun tun-cake0 ...`；或直接在宿主机创建
TUN，不要混用。

---

## 2. 缓冲与丢包

### 2.1 先分 reason，不要只看 `drops_total`

| reason | 含义 | 是否真丢包 | 先看 |
|---|---|---|---|
| `blue` | Cobalt/BLUE AQM 主动丢弃（ECN 开启时部分包改为 CE 标记） | ✅ | `tin_backlog_bytes`、`tin_drop_ratio` |
| `buffer` | 超过 `limit` 包数或 `bufferLimit` 字节，从最长队列丢包 | ✅ | `queue_depth_bytes`、`config.limit` |
| `ack` | ACK filter 去重（仅启用时） | ✅（预期内） | 重传、`ack_drops` |
| `ingress` | 入口 channel 满，TUN reader 比引擎快 | ✅（隐性） | `ingress_queue`、`batch_size` |
| `overlimit` | 队列空但整形器尚未到期时又收到包 | ❌ 包仍入队 | 不是丢包，不要按丢包处理 |

`tun_cake_drops_total` = `blue + overlimit + ack + buffer`，**不含 `ingress`**。
排查“业务丢包但 `drops_total` 为 0”时，先看
`tun_cake_drop_reasons_total{reason="ingress"}`。

### 2.2 缓冲预算怎么算

引擎按 CAKE 的公式派生字节上限（`internal/engine/derive.go`）：

```text
bufferLimit ≈ min( max(4 MiB, rate_Bps × interval_µs / 250000),
                   limit × MTU )
```

- `limit` 默认 `10240` 包，是**全局包数硬上限**；`bufferLimit` 是字节上限。
- 两者任一先到，就从最长队列丢包并计入 `buffer`。
- 上限只是队列数据，另有 flow/tin 结构开销；按内存预算留余量。
- `memory_limit` / `memlimit` 目前是**保留字段，不参与内存限制**；不要用它
  代替 `limit`。

常见组合（MTU 1500，interval 100ms）：

| 速率 | `limit` | 请求的字节预算 | 实际 `bufferLimit` |
|---|---|---|---|
| 8 Mbit | 10240 | 0.4 MB | 4 MiB（触底） |
| 100 Mbit | 10240 | 5.0 MB | 5.0 MB（`limit` 不生效） |
| 100 Mbit | 1024 | 5.0 MB | 1.5 MB（`limit×MTU` 先到） |
| 1 Gbit | 10240 | 50 MB | 15.36 MB（`limit×MTU` 先到） |
| 1 Gbit | 40960 | 50 MB | 50 MB |

因此：

- **100 Mbit 想限制到约 1.5 MB**：把 `limit` 降到 `1024` 左右，而不是只调
  `interval`。
- **1 Gbit 要吸收 100ms 的突发**：默认 `limit=10240` 会把预算截到约
  15 MB；需要更大缓冲时同时提高 `limit`（并确认内存）。
- 想更激进地保低时延：降 `limit` 或降 `rate`；不要既保留大 `limit` 又期待
  队列很短。

### 2.3 定位命令

```sh
# 全局与每 tin 的队列/丢弃
curl -s 127.0.0.1:9090/metrics | grep -E \
  'tun_cake_(drops_total|drop_reasons_total|queue_depth_bytes|tin_backlog_bytes)'

# 配置上限、derived target/interval、每 tin 积压
tun-cake status -json -socket /run/tun-cake.sock | jq '{
  limit: .config.limit,
  queue_bytes: .queue_depth_bytes,
  tins: [.tins[] | {
    backlog: .backlog_bytes,
    drops: .dropped,
    target_ms: (.target_ns / 1000000),
    interval_ms: (.interval_ns / 1000000)
  }]
}'

# 哪些流在占队列
tun-cake flows -active -sort backlog -limit 20 -socket /run/tun-cake.sock
```

判读：

- `ingress` 增长：先加大 `ingress_queue`（如 1024→4096）和 `batch_size`
  （64→128），并确认单核 CPU 有余量；仍增长则说明上游突发超过单 goroutine
  处理能力，需要降速/分流。
- `buffer` 增长且 `queue_depth_bytes` 贴着预算：符合预期；提高 `limit` 换
  吞吐/吸收突发，或降低 `rate`/上游速率。
- `blue` 增长但 backlog 很低：target 相对调度抖动/串行化时间偏小，或瞬时
  突发过猛；小幅提高 `target`，不要直接关 AQM。
- `overlimit` 增长：整形门未开，不是丢包；检查 `rate` 是否过低。

---

## 3. AQM 与整形调参

### 3.1 关键参数

| CLI / JSON 键 | 默认 | 作用 | 调整建议 |
|---|---|---|---|
| `-rate` / `rate_bits` | `0`（不整形） | 目标链路速率，bit/s | 设为真实可用带宽的 ~95%；`0` 只做 AQM/DRR |
| `-target` / `target` | `5ms` | 可接受的本机排队时延；Cobalt 触发点 | 2–10ms；按“愿意容忍的队列时延”设，不是按路径 RTT |
| `-interval` / `-rtt` / `interval` | `100ms` | Cobalt 控制间隔 | 必须 ≥ `target`；50–200ms，越小反应越快但越易抖 |
| `-ecn` / `ecn` | `true` | 拥塞时 CE 标记代替丢包 | 端到端支持 ECN 时保持开启；标记后发送端不降速则 A/B 关闭 |
| `-rtt-auto` / `rtt_auto` | `false` | 用引擎内 sojourn EWMA 反馈 target/interval | 长 RTT/波动链路可试；观察 `tin_base_delay_seconds` 与抖动 |
| `-tin` / `tin_mode` | `besteffort` | 分类/调度模式 | 上游 DSCP 可信时用 `diffserv4`；不可信时配 `wash` |
| `-wash` / `wash` | `false` | 入队清零 DSCP | 不信任上游标记时开启，避免分类被伪造 |
| `overhead` / `mpu` / `atm_mode` | `0` / `0` / `none` | 串行化与计费修正 | 只能写 JSON；TUN 常见 `overhead=-14, mpu=64`，按封装校准 |
| `-ack-filter` / `ack_filter` | `none` | ACK 去重 | 仅确认 ACK 是瓶颈时启用，观察重传与 `ack_drops` |
| `limit` / `ingress_queue` / `batch_size` | `10240` / `1024` / `64` | 全局包数上限、入口 channel、出队批量 | `ingress_queue`/`batch_size` 只能写 JSON；见 §2 |

约束：`0 < target ≤ interval`；`rate=0` 表示不整形；`limit` 必须 >0。
`-rtt` 是 `-interval` 的别名，两者不要同时给出冲突值。

### 3.2 target 与 interval 怎么选

- `target` 控制“队列允许积累多久再动手”。默认 `5ms` 对 100 Mbit–1 Gbit
  接入通常合适：1 Gbit × 5ms ≈ 625 KB 在途。
- **不要把 `target` 设成路径 RTT**。AQM 管的是本机队列；把 200ms RTT 直接
  写进 target 会让本机排队上限变成几百毫秒，反而制造 bufferbloat。
- 时延敏感但能接受少量丢包/ECN：`target 2–5ms`，`interval 50–100ms`。
- 高 pps/虚拟化环境调度抖动大：可从 `target 5ms` 提到 `8–10ms`，观察
  `blue` 是否下降；仍然高则先查 CPU 饱和与上游突发。
- `interval` 越小，AQM 反应越快，但更容易受瞬时突发影响；先保持
  `100ms`，确有需要再降到 `50ms`。
- `diffserv4/3/8` 下每个 tin 会按自身速率派生 target/interval，低速率 tin
  得到更大的值（8 Mbit 实测 tin0 `5ms/100ms`、tin1 `36ms/131ms`）。比较
  tin 之间的参数没有意义，应和该 tin 自己的历史值比。

### 3.3 常见调参场景

**A. 100 Mbit 家庭/边缘出口，优先低时延**

```json
{
  "tun": "tun-cake0",
  "rate_bits": 95000000,
  "target": "5ms",
  "interval": "100ms",
  "ecn": true,
  "limit": 1024,
  "ingress_queue": 2048,
  "batch_size": 64
}
```

```sh
sudo tun-cake -run -config /etc/tun-cake/config.json -socket /run/tun-cake.sock
```

预期 `bufferLimit` 被 `limit×MTU` 截到约 1.5 MB；`buffer` 增长说明确实
超预算，而不是配置没生效。

**B. 1 Gbit POP，吸收突发**

```json
{
  "tun": "tun-cake0",
  "rate_bits": 950000000,
  "target": "5ms",
  "interval": "100ms",
  "ecn": true,
  "limit": 40960,
  "ingress_queue": 4096,
  "batch_size": 128
}
```

单 Engine goroutine 是瓶颈；先确认单核利用率，再谈更大队列。

**C. 长 RTT/波动链路，开启自适应**

```sh
sudo tun-cake -run -tun tun-cake0 -rate 100000000 \
  -target 5ms -interval 100ms -rtt-auto -ecn=true \
  -socket /run/tun-cake.sock
```

对比开启前后的 `tun_cake_tin_base_delay_seconds`、`tin_target_seconds`、
`blue` 与 p99 驻留；若 target/interval 来回跳、丢包反而升高，回退静态值。

**D. 不信任上游 DSCP**

```sh
sudo tun-cake -run -tun tun-cake0 -tin diffserv4 -wash \
  -rate 100000000 -socket /run/tun-cake.sock
```

或者保持 `-tin besteffort`，避免伪造标记影响调度。

**E. 只验证缓冲上限（测试用，不要上生产）**

```sh
sudo tun-cake -run -tun tun-cake0 -limit 100 \
  -target 1h -interval 1h -ecn=false -socket /run/tun-cake.sock
```

AQM 实际关闭，丢包只能来自 `buffer`；e2e 的 `buffer` 场景就是这么做的。

### 3.4 ECN 的判读

- `ecn_marks_total > 0` 且 `blue` 很低：ECN 正在替代丢包，通常是健康信号。
- 有 CE 标记但业务不降速：检查发送端/路径是否真的支持 ECN；可用
  `-ecn=false` 做 A/B，确认丢包与吞吐变化。
- 包本身没有 ECT：标记数会一直是 0，不代表 AQM 没工作。

---

## 4. 改完怎么验证

1. 配置只校验：`tun-cake -config /etc/tun-cake/config.json`。
2. 重启（当前**不支持热更新**），确认 `attached`、`control socket ready`、
   `metrics listener ready`。
3. 观察至少 5–10 分钟：`drop_reasons_total`、`queue_depth_bytes`、
   `tin_backlog_bytes`、`tin_avg_delay_seconds`、ECN 标记。
4. 单场景回归（需要 root）：

   ```sh
   sudo TUNCAKE_BIN=$PWD/bin/tun-cake scripts/e2e-tun.sh rtt ecn buffer
   ```

5. 发布前完整验收：

   ```sh
   sudo TUNCAKE_BIN=$PWD/bin/tun-cake scripts/e2e-tun.sh acceptance
   ```

   期望最后一行：
   `e2e-tun: PASS [acceptance]: all scenarios (shape rtt ecn buffer) succeeded`。

### 4.1 平台差异（Linux / Windows / Android）

`scripts/e2e-tun.sh` 只适用于 **Linux**：它依赖 `ip netns`、`/dev/net/tun`
和 root。其他平台不要套用本节的 netns 命令：

| 平台 | 验收入口 | 说明 |
|---|---|---|
| Windows/wintun | `scripts/e2e-windows.ps1`（管理员 PowerShell） | 需要同架构 `wintun.dll`；断言 `tun_cake_packets_total` 增长 |
| Android/VpnService | `scripts/e2e-android.sh`（adb 设备） | 首次 VPN 授权是人工步骤；其余 Start/Traffic/Rebuild/Stop 由脚本驱动 |
| Linux | `scripts/e2e-tun.sh acceptance` | 本手册 §1–§4 的默认路径 |

Android 的 critical_path 在当前无 SDK/NDK/adb 的执行环境中**主机侧 PASS、
真机 BLOCKED**；主机侧由 `TestServiceCriticalPath`、
`TestEngineForwardsAcrossRebuild`、`TestAndroidFDEngineSmoke` 覆盖，
覆盖矩阵和证据模板见 [android-e2e.md](../acceptance/android-e2e.md)。
Windows/Android 的完整前置条件见
[platform-acceptance.md](../acceptance/platform-acceptance.md)。

---

## 5. 相关文档

- 快速上手与手工 TUN 冒烟：[quickstart.md](quickstart.md)
- 部署模型、systemd、检查清单：[deployment.md](deployment.md)
- 启动/运行期排障与日志配方：[troubleshooting.md](troubleshooting.md)
- 指标语义、告警、决策树：[../RUNBOOK.md](../RUNBOOK.md)
- 值班短路径、升级/回滚：[../ops.md](../ops.md)
- 参数总表与单位：[parameters.md](parameters.md)
- Windows/Android 平台验收：[../acceptance/platform-acceptance.md](../acceptance/platform-acceptance.md)
- Android critical_path 覆盖与阻塞说明：[../acceptance/android-e2e.md](../acceptance/android-e2e.md)
