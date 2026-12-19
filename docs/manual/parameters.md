# 参数表（骨架）

本文以 `internal/config/config.go` 的 `Config` 为准，标注默认值、单位、是否
已暴露到 CLI，以及当前实现状态。设计背景见 `docs/DESIGN.md` §2.3、§3.2、§12。

## 1. 单位约定（最易错）

| 量 | 用户/CLI 单位 | 内部单位 | 转换 |
|---|---|---|---|
| 速率 | **bit/s** | **B/s** | `RateBytes = RateBits / 8`（截断，同 iproute2） |
| 时间 | `time.Duration` | `clock.Timestamp`（int64 ns） | `Timestamp(d)` |
| 包长 | 字节 | 字节；另算 `AdjustedLen` | overhead/MPU/ATM 修正 |
| 内存上限 | 字节 | 字节 | `MemoryLimit`；0=自动 |
| 包数上限 | 包 | 包 | `Limit` |

> 若把 bit/s 直接当 B/s 用，整形速率会**快 8 倍**。`-rate 100000000` 表示
> 100 Mbit/s，内部是 12,500,000 B/s。

## 2. Config 字段总表

“CLI”列：✅/具体开关表示有对应命令行开关；`—` 表示没有 CLI 开关，但自 p3
起都可以在 JSON 配置文件中用同名键设置（见
[configuration.md](configuration.md)）。配置文件优先级高于内置默认值、低于
显式 CLI 开关。

| 字段 | CLI | 默认 | 单位/取值 | 说明与状态 |
|---|---|---|---|---|
| `TunName` | `-tun` | `tun-cake0` | 接口名 | 为空时 `tunio` 使用默认名 |
| `MTU` | `-mtu` | `0` | 字节 | 0=从设备读取；>0 时不得小于 68 |
| `RateBits` | `-rate` | `0` | bit/s | 0=unlimited；内部÷8；1..7 被拒 |
| `FlowMode` | `-flow` | `triple` | 枚举 | 见 §3.1 |
| `TinMode` | `-tin` | `besteffort` | 枚举 | 见 §3.2 |
| `Interval` | `-interval` / `-rtt` | `100ms` | duration | CAKE RTT/控制律窗口；必须 >0；每 tin 的 target/interval 由它推导 |
| `Target` | `-target` | `5ms` | duration | 必须 >0 且 ≤ Interval |
| `RTTAuto` | `-rtt-auto` | `false` | bool | 用平滑 RTT 代理驱动每 tin target/interval；默认关闭以保持内核静态语义 |
| `ECN` | `-ecn` | `true` | bool | ECN 标记；W-12 已接入 Cobalt |
| `Wash` | `-wash` | `false` | bool | 清零包内 DSCP、保留 ECN |
| `FwMark` | — | `0` | uint32 | 模拟 skb mark；0=按 DSCP |
| `Priority` | — | `0` | uint32 | 模拟 skb priority；低 16 位为 minor |
| `Overhead` | — | `0` | 有符号字节 | 计费修正；TUN 常设 `-14` 或正数 |
| `MPU` | — | `0` | 字节 | 最小计费包长 |
| `ATMMode` | — | `none` | `none\|atm\|ptm` | 计费修正模型 |
| `ACKFilter` | `-ack-filter` | `none` | `none\|filter\|aggressive` | 已生效；默认关闭，见 §6.1 |
| `MemoryLimit` | — | `0` | 字节 | 保留字段；`0` 名义上表示自动，但当前未参与任何内存限制 |
| `Limit` | `-limit` | `10240` | 包 | 全局包数上限；与 `bufferLimit` 一起执行，超限从最长队列丢包 |
| `BatchSize` | — | `64` | 包 | Runner 每次 Dequeue 批上限 |
| `IngressQueue` | — | `1024` | 包 | 入口 channel 容量；满则丢新包并计数 |
| `Seed` | `-seed` | `0` | uint64 | `0`=哈希随机、BLUE PRNG 回退为 `1`；固定值可复现哈希/BLUE 行为 |
| `StatsInterval` | `-stats-interval` | `1s` | duration | 控制面快照发布间隔；0 时 Runner 回退为 1s |
| `ConnTimeout` | `-conn-timeout` | `30s` | duration | 空闲连接保留时长；0=只显示活动连接 |

> `-metrics-listen`、`-export-json`、`-export-interval`、`-trace-dir`、
> `-trace-level`、`-trace-capacity` 和 `-trace-flush` 是进程级观测开关，
> 不属于 `config.Config`，通过命令行、`PLTN_TUNCAKE_*` 环境变量或服务单元
> 传入；JSON 配置文件不识别这些键。trace 缓存的默认值/校验见
> [cli.md](cli.md#1-参数速查守护进程)，暴露到 `status`/`/metrics` 的计数与磁盘
> 口径见 [observability.md §5](observability.md#5-trace-缓存配置与磁盘预算)。

## 3. 枚举取值

### 3.1 `FlowMode`

| 名称 | 数值 | 语义 |
|---|---|---|
| `none` | 0 | 不隔离（单队列） |
| `src` | 1 | 按源地址 |
| `dst` | 2 | 按目的地址 |
| `hosts` | 3 | 源+目的主机（`srcHash ^ dstHash`） |
| `flows` | 4 | 五元组 |
| `dual-src` | 5 | 五元组 + 源主机 |
| `dual-dst` | 6 | 五元组 + 目的主机 |
| `triple` | 7 | 五元组 + 双主机表（CAKE 默认） |

### 3.2 `TinMode`

| 名称 | 数值 | tin 数 | 状态 |
|---|---|---|---|
| `diffserv3` | 0 | 3 | 表已实现 |
| `diffserv4` | 1 | 4 | 表已实现；per-tin 速率已接线 |
| `diffserv8` | 2 | 8 | 表已实现 |
| `besteffort` | 3 | 1 | **MVP 默认** |
| `precedence` | 4 | 8 | 表已实现，按设计 §12.4 |

### 3.3 `ATMMode`

`none`（0）、`atm`（1，48→53 字节）、`ptm`（2，每 64 字节加 1 字节）。

## 4. 由 Config 推导的内部值

| 值 | 公式/来源 | 说明 |
|---|---|---|
| `rateBytes` | `RateBits / 8` | 0 表示不限速 |
| `PerByteNS/Shift` | `NewRate(rateBytes)` | 定点时间/字节；最小 64 B/s |
| `bufferLimit` | `rateBytes*interval_us/250000`，下限 4 MiB，上限 `Limit*MTU` | 内核 `cake_set_rate` 同款；MTU=0 取 1500 |
| `flowQuantum` | 每个 tin 按该 tin 速率：rate=0 → 1514；否则 `clamp(tinRate>>12, 300, 1514)` | 每流每轮信用 |
| `TinRate`（diffserv4） | `[rate, rate>>4, rate>>1, rate>>2]` | 对应 tin 0..3 |
| `TinRate`（diffserv3） | `[rate, rate>>4, rate>>2]` | 对应 tin 0..2 |
| `TinRate`（diffserv8/precedence） | 从 rate 起每级 `*7/8` | 8 个 tin |
| `TinQuantum` | besteffort=65535；diffserv4/3=`1024>>div`；diffserv8/precedence 从 256 起每级 `*7/8` | DRR++ tin 权重 |
| `MTUTime` | `MTU * PerByteNS >> Shift` | AQM target 自动调优 |
| `Target`（每 tin） | `max(1.5*MTUTime, cfgTarget)` | 由该 tin 速率与 `-target` 推导 |
| `Interval`（每 tin） | `max(cfgInterval + Target - cfgTarget, 2*Target)` | `cfgInterval` 即 `-interval`/`-rtt`；低速 tin 自动放大 |
| `BaseDelay`（每 tin） | `EWMA(sojourn, alpha=1/8)` | 首包初始化；空闲 0 样本跳过；`status` 的 `base_delay_ns` 与 `tun_cake_tin_base_delay_seconds` |
| `Target`/`Interval`（`-rtt-auto`） | `target=max(baseTarget²/BaseDelay, baseTarget/4)`；`interval=max(baseInterval*target/baseTarget, 2*target)` | 只在 `BaseDelay > baseTarget` 时收紧；`BaseDelay ≤ baseTarget` 时回到静态值 |

## 5. 校验规则（`Config.Validate`）

| 规则 | 结果 |
|---|---|
| `MTU < 0` | 拒绝 |
| `0 < MTU < 68` | 拒绝（低于 IPv4 最小） |
| `0 < RateBits < 8` | 拒绝（换算后为 0 B/s） |
| `Interval <= 0` | 拒绝 |
| `Target <= 0` 或 `Target > Interval` | 拒绝 |
| `FlowMode`/`TinMode`/`ATMMode`/`ACKFilter` 越界 | 拒绝 |
| `Limit`/`BatchSize`/`IngressQueue` ≤ 0 | 拒绝 |
| `StatsInterval < 0` | 拒绝 |
| `ConnTimeout < 0` | 拒绝 |
| `0 < RateBits < 512` | **接受**，shaper 按 64 B/s 钳制 |

## 6. 调参速查

| 目标 | 建议 |
|---|---|
| 低延迟游戏/语音 | `-tin diffserv4 -flow triple`，rate 设为链路 95% |
| 纯 AQM 不限速 | `-rate 0` |
| 多主机公平 | `-flow triple` 或 `dual-dst` |
| 不信任上游 DSCP | 保持 `besteffort`，或开 `-wash` |
| 复现实验 | 固定 `-seed`，使用 `VirtualClock`（bench/测试） |
| 文档单位确认 | 记住 `-rate` 是 **bit/s**，内部是 **B/s** |

### 6.1 ACK filter 的两种模式

两种模式都只处理**同方向、同一 5 元组**的纯 TCP ACK：ACK=1，SYN/FIN/RST/
PSH/URG/NS=0，payload=0；触发包的 cumulative ACK 不能更小；SACK、DSACK、
Timestamp、ECE/CWR 与未知 TCP option 按内核 `cake_ack_filter()` 规则保守判断。

| 模式 | 行为 | 适用场景 | 风险 |
|---|---|---|---|
| `filter` | 队列中至少有两个可丢候选时，每次入队最多丢 1 个（最靠头部的） | 默认推荐；上行 ACK 冗余明显 | 极低；不会丢唯一 ACK |
| `aggressive` | `filter` 之外，允许丢一个与触发包相邻、ECE/CWR 一致的候选 | ACK 压缩收益更高、RTT 对称的链路 | 略高；仍保留 ECN 状态变化 |

被丢包计入 `ack_drops` 和 `ack_drop_bytes`（全局、tin、flow），并扣回
`TinBacklog`/`qlen`/`bufferUsed`；触发包始终保留。`ack_drop_bytes` 是过滤
直接省掉的上行字节数，与丢弃包长严格对账。tracekit 会发出 `ack.filter`
事件，便于按连接核对丢弃。默认 `none`，生产启用前建议先在 `filter` 模式
观察 `tun_cake_drop_reasons_total{reason="ack"}`、
`tun_cake_ack_dropped_bytes_total` 与业务重传率。

## 7. 与设计文档的差异（待协调者确认）

1. 设计 §3.2 的 CLI 别名 `rtt` 已注册为 `-interval` 的别名，配置文件也可写
   `"rtt"`。CLI 同时给出 `-interval`/`-rtt` 时以最后一个参数为准；配置文件
   **不要同时写 `interval` 和 `rtt`**，因为 JSON map 遍历顺序不确定。
2. `MemoryLimit` 字段已定义但尚未参与 bufferLimit 计算。
3. `Limit`/`bufferLimit` 从 P11 起会在入队/出队路径执行：超限时从最长队列
   丢包并计入 `buffer` 丢弃；`buffer` 不再恒为 0。
4. `StatsInterval` 现用于控制面快照发布；`ConnTimeout` 用于连接表空闲保留。
