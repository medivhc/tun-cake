# tun-cake 总体设计（W-01）

> 状态：设计评审稿，待协调者验收。
> 基线内核源码：`torvalds/linux` master（2026-12 拉取）中的
> `net/sched/sch_cake.c`、`net/sched/sch_fq_codel.c`、`include/net/codel*.h`；
> 算法文本参考 RFC 8289（CoDel）、RFC 8290（FQ-CoDel）与 CoDel 原论文。
> 本文中的“内核”均指 Linux；行号会随内核版本变化，因此以函数名/常量名为准。

---

## 0. 结论摘要

1. 模块划分为 `classify / flowset / codel(cobalt) / drr / shaper / ackfilter`，
   外加 `packet / clock / tunio / linkio / config / stats / engine` 基础设施。
   所有热路径状态由**单 goroutine 独占**，不依赖锁；接口允许同步调用，
   便于 W-02 骨架直接落地与 W-15 确定性测试。
2. 时间统一使用 **int64 纳秒、CLOCK_MONOTONIC 语义**；测试使用 VirtualClock，
   不读墙钟、不 `Sleep`。
3. AQM 严格对齐 CAKE 的 **Cobalt = CoDel + BLUE**，而不是原版 RFC 8289/原论文的
   `first_above_time` 版本。CAKE 的语义差异（首次进入丢弃状态、`count` 饱和、
   `drop_next` 复用、ECN 失败回退到 drop）在 §6 明确列出。
4. 整形采用 CAKE 的 **deficit（时间债务）模式**，不是令牌桶。速率被反转为
   `time_per_byte = (rate_ns, rate_shft)` 定点表示；每个包按
   `(adjusted_len*rate_ns)>>rate_shft` 前进 `time_next_packet`，没有可配置 burst。
   全局 shaper + per-tin shaper 双层，`failsafe_next_packet` 限制追赶快照。
5. 流调度采用 **DRR++**：`new/old/decaying` 三链表 + `sparse/bulk/decaying` 状态，
   per-flow deficit、per-flow quantum；set-associative hash（1024 槽 × 8 way）
   避免 hash 碰撞把无关流合并。语义在 §7 逐事件给出。
6. 测试以**虚拟时钟 + 确定性合成流量 + 事件轨迹断言**为主：单位/属性/golden/
   集成/竞态/基准六层；断言包含时序、丢弃、ECN 计数与字节公平性。
7. 决策记录：**D1 Go 维持**、**D2 Linux TUN + Windows/Wintun 维持**、**D3 不依赖内核 sch_cake 维持**。
   `wireguard/tun` 复核后维持（MIT、Linux 批处理/事件 API、成熟），Windows
   使用 `wintun.dll` 的原生 ring 会话；两者都隐藏在自有 `tunio.Device`
   接口后。详见 §15。
8. 拟新增默认值（不推翻 D1-D3）：MVP 缺省 `tin_mode=besteffort`、
   `flow_mode=triple`、`ecn=true`、`ack_filter=none`、速率为 unlimited；
   `diffserv4` 作为可选配置完整设计。此项属于新增设计取舍，已在进度中标注，
   协调者可改默认值而不影响接口。
9. **速率单位统一**：内核 `rate_bps` 实为字节/秒，用户/CLI 用 bit/s；
   边界处 `RateBits/8`，内部 `shaper/flow_quantum/tin_rate/buffer-limit`
   全部 B/s。W-13 若误用会得到 8 倍速率误差（§2.3、§8.1、§12.3）。

---

## 1. 范围、部署模型与假设

### 1.1 范围

MVP（阶段 1，W-10..W-15）：

- 单进程、Linux TUN（`IFF_TUN | IFF_NO_PI`），单队列即可；W-30 起
  Windows/amd64 通过 Wintun ring 提供等价的三层包数据面；
- 一个方向的整形和 AQM：`TUN.Read -> classify -> queue -> codel -> drr/shaper -> link.Write`；
- IPv4/IPv6 最小解析；ECN marking；per-flow CoDel；DRR++；全局/每 tin 整形；
- 确定性测试与端到端 pcap 回放；单进程 10k pps 门槛（G1）。

非目标：

- macOS/TAP；内核 netlink qdisc；内核模块；
- IPsec/WireGuard 加密本身（只做 TUN 处的包调度）；
- conntrack/NAT 反转五元组（保留 `CAKE_FLOW_NAT_FLAG` 语义位置，MVP 不支持）；
- 完整 GSO/TSO 拆包（TUN 的 `IFF_NO_PI` 下每次 read 视为一个 IP 包；
  W-10 若启用 vnet hdr 再补 `split-gso`，接口已预留 `Segments`）；
- ACK filter 的完整算法（W-14 实现；本文给出接口与语义）；
- 自适应 autorate ingress（W-14 之后，阶段 2）。

### 1.2 部署模型

`tun-cake` 是转发路径上的用户态 qdisc，不是内核 qdisc 的替代挂载点：

```
应用/内核路由
   │ write()
   ▼
[TUN dev] ──read()──► Runner ──► Engine.Enqueue
                                   │  classify(tin, flow)
                                   │  flowset hash + queue
                                   │  (enqueue 只做 buffer-limit 溢出丢弃)
                                   ▼
                              Engine.Dequeue ── AQM(drop/ECN) ── DRR++ ── shaper pacing
                                   │
                                   ▼
                         link Sink (UDP/raw/TUN) ──► 物理网络
```

反向（从网络进来到 TUN）可以再起一个 `Engine` 实例；两个方向状态独立。
MVP 先实现出方向整形（最常见的 bufferbloat 位置）。

**关键假设（必须写进 README/部署文档）：**

- 底层链路不再做整形；物理网卡/隧道应使用 `noqueue` 或仅 `fq_codel`，
  否则用户态 shaper 的时序会被内核队列二次污染。
- `Engine` 的 `now` 与 watchdog 使用单调时钟；不做墙钟换算。
- TUN 读到的包是完整 IP 包（无 PI 头）。超过 MTU 的包按 TUN 行为原样进入，
  由分类器按实际长度计费；MVP 不拆 GSO。
- 用户态无法控制内核 TUN 侧排队；Runner 必须持续排空 TUN，否则内核队列
  会先于我们的 AQM 增长。入口 channel 有界，满时执行“丢弃新包”并计数，
  这是有意模拟 qdisc 上限，而不是阻塞读。

---

## 2. 包结构与依赖图

### 2.1 目录/包划分

```
cmd/tun-cake/             main、flag/配置加载、信号处理
internal/config/          Config、默认值、校验、热更新
internal/clock/           Clock/Timer 接口；SystemClock；VirtualClock
internal/pkt/             Buffer、Pool、IPv4/IPv6/ECN/TCP 访问器
internal/classify/        5 元组/DSCP 解析、tin 选择、flow/host hash key
internal/flowset/         每 tin 的 flow 表、set-assoc hash、host 表、enqueue
internal/aqm/             Cobalt（CoDel+BLUE）状态机、参数自动调优、ECN verdict
internal/drr/             flow/tin DRR++ 选择与 deficit 记账（纯算法）
internal/shaper/          time-per-byte 定点、deficit schedule、failsafe
internal/ackfilter/       TCP ACK 过滤（W-14）
internal/overflow/        per-flow backlog 最大堆，buffer-limit 丢弃
internal/engine/          Engine/Runner，把以上模块串成状态机
internal/tunio/           平台 TUN 适配（Linux wireguard/tun、Windows wintun）；Device/Source/Sink 接口
internal/linkio/          UDP/raw/TUN sink（W-10）
internal/stats/           原子计数器 + 每 tin/flow 快照
internal/trace/           测试用事件记录器（构建 tag test 或 noop 接口）
```

依赖方向（`A → B` 表示 A 依赖 B，保证无环）：

```
pkt       → (stdlib)
clock     → (stdlib)
config    → (stdlib)
stats     → clock
classify  → pkt, config
aqm       → clock
ackfilter → pkt, config
shaper    → clock, config
flowset   → pkt, clock, classify, aqm, shaper, ackfilter
overflow  → pkt, flowset, aqm
drr       → flowset, config
trace     → pkt, clock
engine    → pkt, clock, config, stats, trace,
            classify, aqm, shaper, flowset, overflow, drr, ackfilter,
            tunio, linkio
tunio     → pkt
linkio    → pkt
```

### 2.2 线程与所有权模型

- **Engine 非并发安全**：所有 `Enqueue/Dequeue/Reconfigure` 必须由拥有它的
  单个 goroutine 调用。W-02 在接口注释和 `go vet` 之外再加一个
  `owner.Assert()`（测试构建）防护。
- `Runner` 拥有 Engine，循环处理：
  1. 若 watchdog 到期：连续 `Dequeue` 直到返回 `nil` 或达到批上限（默认 64）；
  2. `select` 入口 packet channel / timer / ctx；
  3. 写 Sink 是同步的，写失败按配置决定丢弃或重试；不另起写 goroutine，
     保持顺序。
- `VirtualClock` 不允许真实并发；确定性测试不开 goroutine。
- 统计使用 `atomic.Uint64`，只在快照时读取；调度状态绝不放原子变量。

### 2.3 时间与数值约定

```go
// internal/clock
type Timestamp int64 // monotonic nanoseconds
const Never Timestamp = math.MaxInt64

type Clock interface {
    Now() Timestamp
    NewTimer(deadline Timestamp) Timer
}
type Timer interface {
    C() <-chan struct{}
    Stop() bool
    Reset(deadline Timestamp) bool
}
```

- 所有内核常量中的 `ktime_t` 直接映射为 `Timestamp`（ns）。
- `Timestamp` **既表示绝对时刻，也表示时长**（与 `ktime_t` 语义一致）；
  面向用户的 `config.Config` 仍使用 `time.Duration`，进入 Engine 时转换为
  `clock.Timestamp`。
- 内核 CoDel 使用 1024ns 时间单位（`CODEL_SHIFT=10`），CAKE 使用 ns；
  本项目统一 ns，若导入 RFC 测试向量需乘 1024。
- 涉及 `len * rate` 的乘法先用 uint64 并做上界检查；`len<=65535`、
  `rate_ns<2^34`，乘积 < 2^50，安全。
- **速率单位（易错点，W-13 必须遵守）**：内核 `sch_cake.c` 的
  `rate_bps` / `tin_rate_bps` 字段实际是**字节/秒**：`cake_set_rate()`
  计算的是每字节时间 `1e9/rate`；iproute2 `tc` 在把 `1Gbit` 等用户输入
  写入内核前会先 `/8`（见 iproute2 `lib/utils_math.c: get_rate64()`）。
  本项目约定：
  - 用户/CLI/`config.Config.RateBits` 使用 **bit/s**（`1Gbit`、`100mbit`）；
  - `engine.New` 转为 `rateBytes = RateBits / 8`（截断，与 tc 一致）；
  - `shaper.Rate`、`flow_quantum`、`mtu_time`、`buffer limit`、`tin_rate`
    全部以 **B/s** 计算。若直接把 bit/s 当作 B/s 使用，整形速率会快 8 倍。
- 随机数只用于：hash seed、quantum dither、BLUE 概率丢弃。使用
  `math/rand/v2` 的 PCG，每 Engine 一个实例；测试注入固定 seed 的 `Rand`。

---

## 3. 公共包：packet / config / stats

### 3.1 `internal/pkt`

```go
package pkt

type Meta struct {
    FwMark   uint32
    Priority uint32 // skb->priority 对应物
    Segments uint16 // 默认 1；TUN vnet hdr 时才 >1
}

type Buffer struct {
    Data       []byte // 包本体，可写；len(Data)==Len
    Len        int
    AdjustedLen int   // 加上 overhead/MPU/ATM 后的计费长度
    EnqueueTS  clock.Timestamp
    Meta       Meta
    Info       Info

    next *Buffer // flow FIFO 侵入式单链表
}

type Info struct {
    Parsed   bool
    IPVersion uint8 // 4 or 6
    Proto    uint8
    Src, Dst netip.Addr
    SPort, DPort uint16
    HasPorts bool
    DSCP     uint8
    ECN      uint8 // 0..3
    TCP      *TCPInfo // 仅 ackfilter/分类需要时解析
    L4Off    int
    L4Len    int
}

type TCPInfo struct {
    Flags   uint16 // 网络序解析后的主机序
    Seq     uint32
    Ack     uint32
    HdrLen  int
    OptsOff int
    OptsLen int
}

type Pool struct{ /* sync.Pool 或固定 size-class 自由链表 */ }
func NewPool(maxPacket int) *Pool
func (p *Pool) Get() *Buffer
func (p *Pool) Put(*Buffer)

// CanMarkECN 与内核 INET_ECN_set_ce 的成功集合一致：
// ECT(0)/ECT(1)/CE 返回 true；Not-ECT、未知协议、截断包返回 false。
func (b *Buffer) CanMarkECN() bool
// SetCE 设 CE；IPv4 增量更新首部校验和，IPv6 无校验和。
// 已 CE 的包视为“已标记”，幂等返回 true；Not-ECT/无法解析返回 false。
func (b *Buffer) SetCE() bool
func (b *Buffer) EnqueueTime() clock.Timestamp
```

要点：

- `SetCE` 语义对齐内核 `INET_ECN_set_ce`：IPv4 修改 TOS 低 2 位并**重算首部校验和**
  （RFC 1624 增量更新）；IPv6 修改 Traffic Class 低 2 位，无校验和。
  返回 true 的集合是 ECT(0)/ECT(1)/CE（CE 幂等），Not-ECT 或无法解析返回 false。
  注意：**已带 CE 的包也要能通过 AQM 交付**，不能因为用严格的
  ECT(0)/1 判定而被误 drop。
- Buffer 是池化对象；Engine 成功入队后所有权归 qdisc，写出/丢弃后归还。
  `Enqueue` 错误时调用者仍拥有。
- 侵入式 `next` 只由 flowset 使用，外部不得依赖。

### 3.2 `internal/config`

```go
package config

type FlowMode uint8
const (
    FlowNone FlowMode = iota
    FlowSrcIP
    FlowDstIP
    FlowHosts
    FlowFlows
    FlowDualSrc
    FlowDualDst
    FlowTriple
)

type TinMode uint8
const (
    TinDiffserv3 TinMode = iota
    TinDiffserv4
    TinDiffserv8
    TinBestEffort
    TinPrecedence
)

type ATMMode uint8
const (ATMNone ATMMode = iota; ATMATM; ATMPTM)

type ACKFilterMode uint8
const (ACKNone ACKFilterMode = iota; ACKFilter; ACKAggressive)

type Config struct {
    TunName   string        // 空则创建 "tun-cake0"
    MTU       int           // 0=从设备读取；影响 mtu_time
    RateBits  uint64        // bit/s（用户单位）；0=unlimited；内部 ÷8 转 B/s
    FlowMode  FlowMode
    TinMode   TinMode
    Interval  time.Duration // CAKE 的 interval；CLI 别名 rtt
    Target    time.Duration
    ECN       bool
    Wash      bool          // 清零包内 DSCP（保留 ECN）；默认 false
    FwMark    uint32        // 模拟 skb->mark（已做 mask/shift）；0=不覆盖
    Priority  uint32        // 模拟 skb->priority；0=不覆盖
    Overhead  int32         // 有符号；默认 0，TUN 场景可设 -14 或 +N
    MPU       uint16        // 默认 0
    ATMMode   ATMMode
    ACKFilter ACKFilterMode
    MemoryLimit uint32      // 0=按 rate/interval 自动
    Limit     int           // 包数硬上限，默认 10240
    BatchSize int           // dequeue 批上限，默认 64
    IngressQueue int        // 入口 channel 容量，默认 1024
    Seed      uint64        // 0=随机；测试固定
    StatsInterval time.Duration
}

func Default() Config
func (c Config) Validate() error
```

`Config` 是对外的用户单位；`engine.New` 在构造时把它转换为内部
`runtimeConfig`：`Interval/Target/MPU` 等变为 `clock.Timestamp`（ns），
`RateBits`（bit/s）变为 `rateBytes = RateBits / 8`（整数截断，与 iproute2
`tc` 传给内核的值一致）。并在 `Reconfigure` 时原子替换（MVP 用“先构造
新参数、再在 engine goroutine 边界生效”的方式，不丢包）。
`Validate()` 拒绝 `0 < RateBits < 8`（换算后为 0）的歧义输入。与内核
`MIN_RATE=64 B/s` 一致：`RateBits < 512` 时按 512 bit/s 计（钳制，非报错），
文档/CLI 帮助需注明，避免用户以为 64 bit/s 生效。

MVP 默认值（与内核 CAKE 对照见 §12）：

| 字段 | 默认 | 说明 |
|---|---|---|
| `RateBits` | `0` (unlimited) | bit/s；内部 ÷8 转 B/s（tc 语义）。不设置则纯 DRR 不整形 |
| `FlowMode` | `FlowTriple` | = `HOSTS|FLOWS`，内核 CAKE 默认 |
| `TinMode` | `TinBestEffort` | **本项目 MVP 推荐值**；diffserv4 可选（见 §15.5） |
| `Interval` | `100ms` | 内核 `config.interval` |
| `Target` | `5ms` | 内核 `config.target` |
| `ECN` | `true` | 与 fq_codel/CAKE 一致 |
| `Wash` | `false` | 内核 `CAKE_FLAG_WASH`；开启后仍按原始 DSCP 分类 |
| `FwMark` | `0` | 仅测试/高级；0 表示不覆盖，按 DSCP |
| `Priority` | `0` | 仅测试/高级；0 表示不覆盖，按 DSCP |
| `Overhead` | `0` | TUN 看到的 IP 长度即近似线上长度 |
| `MPU` | `0` | 需要时可设 64 等 |
| `Limit` | `10240` | 内核 `sch->limit` |
| `ACKFilter` | `none` | W-14 |
| `MemoryLimit` | `0`（自动） | 自动公式见 §12 |

### 3.3 `internal/stats` 与 `internal/trace`

```go
package stats

type Counters struct { // atomic.Uint64 字段
    Packets, Bytes, Drops, ECNMarks, Overlimits,
    AckDrops, BlueDrops, BufferDrops, IngressDrops uint64
}

type FlowSnapshot struct {
    Hash uint32; Set SetState; Deficit int32; Backlog int; QLen int
    Dropped uint64; ECNMarked uint64
    Count, RecInvSqrt uint32; Dropping bool
    DropNext clock.Timestamp; PDrop uint32
}
type TinSnapshot struct {
    SentPackets, SentBytes, Dropped, ECNMarked, AckDrops uint64
    BacklogBytes int; ActiveSparse, ActiveBulk, ActiveDecaying int
    AvgDelay, PeakDelay, BaseDelay time.Duration
    FlowQuantum uint16; TinQuantum uint16; TinDeficit int32
    Target, Interval time.Duration
}
type Snapshot struct { Global Counters; Tins []TinSnapshot; ActiveQueues int }

type Collector struct{ /* ... */ }
func (c *Collector) Snapshot() Snapshot
```

```go
package trace

type EventKind uint8
const (EvEnqueue EventKind = iota; EvDeliver; EvDrop; EvMark; EvQueueEmpty; EvTinSelect)

type Event struct {
    Kind EventKind
    At   clock.Timestamp
    Len  int
    FlowHash uint32
    Tin  uint8
    Reason DropReason
    Sojourn clock.Timestamp
    Deficit int32
}

type Observer interface { OnEvent(Event) }
type Noop struct{}
type Recorder struct { Events []Event } // 测试用；非并发安全
```

Engine 只在 `Observer != nil` 时发事件；生产传 Noop，零开销可内联。

---

## 4. classify：解析、Diffserv、五元组

### 4.1 接口

```go
package classify

type Key struct {
    IPVersion uint8
    Proto     uint8
    Src, Dst  netip.Addr
    SPort, DPort uint16
    DSCP      uint8
    ECN       uint8
    FwMark    uint32
    Priority  uint32
}

type FlowKey struct { // 哈希输入，不含 DSCP/ECN
    Proto uint8
    Src, Dst netip.Addr
    SPort, DPort uint16
}

type Result struct {
    Tin        uint8
    FlowHash   uint32
    SrcHostTag uint32
    DstHostTag uint32
    Wash       bool // 启用 wash：分类时已把包内 DSCP 清零（保留 ECN 位）
}

type Classifier interface {
    // 解析并填充 b.Info（幂等），然后返回 tin 和 hash key。
    Classify(b *pkt.Buffer) (Result, error)
    TinCount() int
    TinOrder() []uint8
    FlowMode() config.FlowMode
    WantsTCP() bool // ackfilter 开启时为 true，要求解析 TCP options
}

type Parser interface {
    Parse(b *pkt.Buffer) error // 只解析到 IP/传输头；TCP options 按需
}
```

### 4.2 语义

1. **IPv4/IPv6 最小解析**：版本、首部长度、协议、源/目的地址、端口（若有）、
   DSCP/ECN。IPv4 支持选项（IHL>5）；IPv6 不跟随扩展头链（MVP 视为无端口，
   `HasPorts=false`），扩展头在 W-10 后补。
2. **tin 选择顺序**与 CAKE `cake_select_tin()` 一致（顺序不可调换）：
   - **先判 `besteffort`**：`tin_mode==bestEffort` → `tin=0`，忽略 fwmark 与
     `skb->priority`。内核把该分支放在 mark/priority 之前并提前返回。
   - 否则 `fwmark != 0 && fwmark <= tinCount` → `tinOrder[fwmark-1]`。内核读取
     `(skb->mark & fwmark_mask) >> fwmark_shft`；本项目无 skb mark，直接暴露
     已处理好的 `Config.FwMark`（0=不覆盖），默认 0 走 DSCP。
   - 否则 `skb->priority` 的 major 等于 qdisc handle、minor 在 `1..tinCount`
     → `tinOrder[minor-1]`；本项目用 `Config.Priority` 模拟，默认不设置。
   - 否则按 DSCP 查 `tin_index[dscp]`；若结果 `>= tinCount` 回落 `tin=0`。
   - **wash 语义**：启用 wash 时，分类阶段就调用
     `ipv4_change_dsfield(iph, INET_ECN_MASK, 0)`（IPv6 类似）把**包内** DSCP
     清零、只保留低 2 位 ECN；但 `cake_handle_diffserv()` 返回的是**清零前的
     原始 DSCP**，分类仍按原始 DSCP 查表。不是“先置 0 再查表”。
     内核在 `wash` 时提前解析一次以避免重复解析；Go 实现只需保证
     “分类用原值、写出包 DSCP=0（ECN 不变）”。
   - MVP 只实现 `TinBestEffort`（恒为 0）；`diffserv4/3/8/precedence` 的表在
     W-11/W-13 按 §12.4 的表实现，接口不变。
3. **5 元组与 host key**：
   - `FlowKey` 保持方向语义：src/dst 不交换、不排序；同一连接的请求/响应是
     两个不同的 flow（与 CAKE 的 skb flow dissector 一致）。
   - host 哈希对齐内核 `cake_hash()` 的 `host_keys`：先把 `ports`、`ip_proto`、
     `keyid`、IPv6 `flow_label` 全部清零，再分别把 src 或 dst 地址置零后
     计算。即 host key 只含单个地址，不含端口/协议/flow label。
     `dsthost_hash`=清零 src 后的哈希，`srchost_hash`=清零 dst 后的哈希。
   - `FlowHosts`（= SRC_IP|DST_IP，不含 FLOWS）：`flow_hash =
     srchost_hash ^ dsthost_hash`。
   - `FlowFlows`：只用五元组；`FlowTriple`（= HOSTS|FLOWS）：五元组 flow
     hash + 两张 host 表都维护；`FlowDualSrc/Dst` 同理组合。
   - 与内核一样注意：`flow_hash_from_keys()` 会对地址排序，因此 src/dst
     方向性依赖 host_keys 的分别置零来保留，不能直接对五元组排序后复用。
4. **NAT**：`CAKE_FLOW_NAT_FLAG` 在配置中保留，但 MVP 无 conntrack，选中时
   返回 `ErrNATUnsupported`。阶段 2 可注入 `HostResolver` 反转 tuple。
5. **哈希函数**：内核 CAKE 依赖 skb hash（Jenkins/flow dissector）；用户态没有
   skb hash（也不应信任“相同 pkthash”在用户态的稳定性）。设计使用
   `hash/maphash.Bytes(seed, canonicalKey)` 取低 32 位；seed 每进程随机，
   防止可预测碰撞 DoS。测试注入 fixed seed 的 `Hasher`。
   ```go
   type Hasher interface { Flow(FlowKey) uint32; SrcHost(FlowKey) uint32; DstHost(FlowKey) uint32 }
   ```
   规范序列化：`proto | addrlen | src | dst | sport | dport` 固定字节序；
   sport/dport 用网络字节序，IPv6 地址用 16 字节原序。
6. **错误**：截断包、非法版本、未知传输协议不 panic；返回 `ErrMalformed`
   并计入 `classify_drops`，由 Runner 丢弃。ICMP 等无端口协议只用 `(proto,src,dst)`。
7. **DSCP 常量表**：`diffserv3/diffserv4/diffserv8/precedence/besteffort` 与
   `normal_order/bulk_order` 直接按 §12.4 复制，并保留注释出处。

---

## 5. flowset：set-associative hash、host 表、per-flow 队列

### 5.1 数据结构（每 tin 一份）

```go
package flowset

const (
    Queues   = 1024 // CAKE_QUEUES
    SetWays  = 8    // CAKE_SET_WAYS
    MaxTins  = 8    // CAKE_MAX_TINS
)

type SetState uint8
const (
    SetNone SetState = iota
    SetSparse
    SetSparseWait
    SetBulk
    SetDecaying
)

type Flow struct {
    Head, Tail *pkt.Buffer
    QLen       int
    Backlog    int    // 包字节数（不含 truesize）
    Deficit    int32
    Set        SetState
    Hash       uint32
    SrcHost    uint16
    DstHost    uint16
    Dropped    uint64
    ECNMarked  uint64
    Cvars      aqm.Vars

    chain node // 侵入式双向链表节点：new/old/decaying
}

type Host struct {
    SrcTag, DstTag uint32
    SrcBulkCount, DstBulkCount uint16
}

type Tin struct {
    Flows [Queues]Flow
    Tags  [Queues]uint32
    Hosts [Queues]Host
    Backlogs [Queues]int // 供 overflow heap 用

    NewFlows, OldFlows, DecayingFlows list.List // 侵入式

    SparseCount, BulkCount, DecayingCount int
    UnresponsiveCount int
    FlowQuantum uint16 // 由 rate 推导
    TinQuantum  uint16
    TinDeficit  int32
    TinBacklog  int
    TinRate     shaper.Rate
    TimeNextPacket clock.Timestamp

    CParams aqm.Params
}
```

`Flow` 目标 ≤ 96 字节（内核注释要求 ≤64；Go 因侵入式 list 略大，可接受）。
内存预算：8 tins × 1024 flows × ~96B ≈ 0.8MB，加上包缓冲由池控制。

### 5.2 接口

```go
package flowset

type Table struct { Tins []*Tin }

func New(tinCount int, cfgs []TinConfig, clk clock.Clock) *Table
func (t *Table) Tin(i uint8) *Tin

// LookupOrCreate 只做 hash/set-assoc/host 分配，返回 flow 指针和是否首次分配。
func (t *Table) LookupOrCreate(tin uint8, r classify.Result) (f *Flow, created bool)

// Enqueue 把 buffer 挂到 flow 尾部，并在需要时激活 flow/list/deficit。
// buffer-limit / 包数上限由 engine 的 overflow 模块统一检查。
func (tin *Tin) Enqueue(f *Flow, b *pkt.Buffer, now clock.Timestamp)

// DequeueHead 摘一个包并更新 backlog；返回 nil 表示空。
func (tin *Tin) DequeueHead(f *Flow) *pkt.Buffer

// Activation/decay 由 drr 选择一个 flow 时调用，见 §7。
func (tin *Tin) ActivateOnEnqueue(f *Flow)
func (tin *Tin) OnFlowDeficitExhausted(f *Flow)
func (tin *Tin) OnFlowEmpty(f *Flow, cvarsIdle bool)
func (tin *Flow) PushTail(b *pkt.Buffer)
func (f *Flow) PopHead() *pkt.Buffer
```

### 5.3 set-associative 查找（逐行对齐 `cake_hash`）

```
flowHash = hasher.Flow(key)
srcHash  = hasher.SrcHost(key)
dstHash  = hasher.DstHost(key)

reduced = flowHash % 1024
if tags[reduced] == flowHash && flows[reduced].Set != SetNone:
    return reduced                      // direct hit

inner = reduced % 8
outer = reduced - inner
k = inner
for i:=0; i<8; i++ {                    // 先找同 flow 的已保留 way
    if tags[outer+k] == flowHash { goto found }
    k = (k+1)%8
}
for i:=0; i<8; i++ {                    // 再找空 way
    if flows[outer+k].Set == SetNone { goto found }
    k = (k+1)%8
}
// 全满：接受碰撞，沿用原 way
found:
    reduced = outer+k
    tags[reduced] = flowHash
    if allocateSrc { 在 srcHash%1024 所在的 8-way 组里找同 tag 或空槽，维护 bulk 计数 }
    if allocateDst { 同理 }
    flows[reduced].SrcHost/DstHost = ...
```

- **reserved for future packets**：`tags[idx]` 与 `Set` 的关系是：
  队列过期删除后 `Set=None`，但 tag 仍保留，下一次同 flow 可以快速命中原 way。
- host 分配只在 `created` 且模式要求时执行；若 flow 当前是 Bulk，要同步增加
  host 的 bulk 计数。碰撞丢弃时若原 way 是 Bulk，要先减 host 计数。
- `cobalt_queue_full`（overflow drop）会更新 BLUE 状态，但**不改变 Set**。

### 5.4 激活规则（enqueue 后）

对应内核 `cake_enqueue` 的 flowchain 段：

```
if f.Set == SetNone || f.Set == SetDecaying {
    if f.Set == SetNone { listAddTail(newFlows, f) }
    else { decayingCount--; listMoveTail(newFlows, f) }
    f.Set = SetSparse; sparseCount++
    f.Deficit = getFlowQuantum(f)
} else if f.Set == SetSparseWait {
    // 空包但消耗过一个 quantum 的“伪 sparse”
    f.Set = SetBulk; sparseCount--; bulkCount++
    incHostBulk(f)
}
// SetSparse / SetBulk 的后续包：不动链表、不动 deficit
```

`getFlowQuantum`：

```
hostLoad = 1
if mode has dualSrc: hostLoad = max(hostLoad, hosts[f.SrcHost].SrcBulkCount)
if mode has dualDst: hostLoad = max(hostLoad, hosts[f.DstHost].DstBulkCount)
q = (tin.FlowQuantum * quantumDiv[hostLoad] + rand16()) >> 16
```

其中 `quantumDiv[0]=0xFFFF`，`quantumDiv[i]=65535/i`（i=1..1024），
dither 用于消除批量流除法的累积舍入误差。

### 5.5 buffer-limit 与 overflow

```go
package overflow
type Heap struct{ entries []Entry } // (tin<<16)|flow, 按 Backlogs 建最大堆
func (h *Heap) Start(tins []*flowset.Tin)
func (h *Heap) Fix(tin uint8, flow int)
func (h *Heap) FixUp(tin uint8, flow int)
func (h *Heap) DropLongest(tins []*flowset.Tin) (tin uint8, flow int, dropped *pkt.Buffer)
```

- 全局上限 `BufferLimit` 由 §12 公式算出；`Limit` 是包数硬上限。
- 超限时循环从**最长队列**头部丢包，直到低于上限；每次丢包：
  更新 backlog、`flow.Dropped`、`tin.Dropped`，若 ingress 模式还要
  `shaper.Advance(drop=true)`；调用 `cvars.QueueFull` 提升 BLUE `p_drop`。
- CAKE 的建堆策略：`overflow_timeout` 为 0 时才全量 heapify，之后最多
  65535 次 dequeue 内做局部修正；MVP 可以简化为每次 enqueue 路径维护，
  但接口保持 heap 语义，保证 O(log N)。
- 若丢弃的正是当前 enqueue 的 flow，返回 `NET_XMIT_CN` 语义（调用方
  不重复计 backlog）；Go 侧用 `EnqueueResult{DroppedSelf bool}` 表达。

---

## 6. aqm：Cobalt（CoDel + BLUE）

### 6.1 接口

```go
package aqm

type Params struct {
    Interval clock.Timestamp // 控制律间隔（ns）
    Target   clock.Timestamp // 最小持久 sojourn 目标（ns）
    MTUTime  clock.Timestamp // 一个 MTU 的串行化时间（ns）
    PInc     uint32          // Q0.32, CAKE=1/256
    PDec     uint32          // Q0.32, CAKE=1/4096
    ECN      bool
}

type Vars struct {
    Count      uint32
    RecInvSqrt uint32 // Q0.32
    DropNext   clock.Timestamp
    BlueTimer  clock.Timestamp
    PDrop      uint32 // Q0.32
    Dropping   bool
    ECNMarked  bool
}

type Action uint8
const (
    ActionDeliver Action = iota
    ActionDrop
    ActionMark // 只对 ECT 包产生；调用方 SetCE 成功后交付
)

type DropReason uint8
const (
    ReasonNone DropReason = iota
    ReasonCongested  // CoDel
    ReasonBlue       // BLUE 概率丢
    ReasonOverlimit  // buffer limit
    ReasonAckFilter
)

type Rand interface { Uint32() uint32 }

// ShouldDrop 处理一个已经从 flow 摘下的包。
func (v *Vars) ShouldDrop(p Params, now, enqueueTS clock.Timestamp,
    bulkFlows uint32, ecnCapable bool, rng Rand) (Action, DropReason)

// 空队列/溢出事件，维护 BLUE 状态；返回值仅用于 unresponsive 计数。
func (v *Vars) QueueEmpty(p Params, now clock.Timestamp) bool
func (v *Vars) QueueFull(p Params, now clock.Timestamp) bool

// rateBytes 是字节/秒（= Config.RateBits/8），与内核 rate_bps 单位一致。
func (p *Params) Configure(rateBytes uint64, mtu int, cfgTarget, cfgInterval clock.Timestamp)
func ControlLaw(t, interval clock.Timestamp, recInvSqrt uint32) clock.Timestamp
func InvSqrt(count uint32) uint32
```

### 6.2 参数自动调优（对齐 `cake_set_rate`）

记 `byteTarget = mtu`，`byteTargetNS = (mtu * rateNS) >> rateShift`；
`rate`/`rateBytes` 单位是 **B/s**：

```
if rateBytes == 0:
    flowQuantum = 1514
    target = max( (byteTargetNS*3)/2, cfgTarget )  // byteTargetNS=0 => cfgTarget
    interval = max( cfgInterval + (target - cfgTarget), 2*target )
else:
    flowQuantum = clamp(rateBytes>>12, 300, 1514)
    target = max( (byteTargetNS*3)/2, cfgTarget )
    interval = max( cfgInterval + (target - cfgTarget), 2*target )
mtuTime = byteTargetNS
pInc = 1<<24
pDec = 1<<20
```

diffserv 模式下 `cake_configure_rates()` 对每个 tin 用该 tin 的速率
（`rateBytes, rateBytes>>4, ...`）分别调用本函数，因此每个 tin 有独立的
`Params`（`target`/`interval`/`mtu_time`/`flow_quantum`）。

注意内核传入的 `rtt_est_ns` 是用户 `interval`（默认 100ms），公式为
`max(rtt_est + target - target_cfg, target*2)`。这保证低速链路
`target >= 1.5 MTU`，`interval >= 2*target`（wiki 说至少 8 倍，但当前
`sch_cake.c` 代码是 2 倍；以代码为准，见 §12 差异说明）。

### 6.3 `ShouldDrop` 状态机（逐变量对照 CAKE）

```go
// ecnCapable 对齐内核 INET_ECN_set_ce 的成功集合：ECT(0)/ECT(1)/CE。
func (v *Vars) ShouldDrop(p Params, now, enqueueTS clock.Timestamp,
    bulkFlows uint32, ecnCapable bool, rng Rand) (Action, DropReason) {

    sojourn  := now - enqueueTS
    schedule := now - v.DropNext
    overTarget := sojourn > p.Target &&
        sojourn > p.MTUTime*clock.Timestamp(bulkFlows)*2 &&
        sojourn > p.MTUTime*4

    count   := v.Count
    nextDue := count != 0 && schedule >= 0
    v.ECNMarked = false

    action := ActionDeliver
    reason := ReasonNone

    if overTarget {
        if !v.Dropping {
            v.Dropping = true
            // 注意：此时 RecInvSqrt 可能是 0（首次）或上一轮的 ~0
            v.DropNext = ControlLaw(now, p.Interval, v.RecInvSqrt)
        }
        if count == 0 {
            count = 1
        }
    } else if v.Dropping {
        v.Dropping = false
    }

    if nextDue && v.Dropping {
        if p.ECN && ecnCapable {
            v.ECNMarked = true
            action = ActionMark
        } else {
            action = ActionDrop
            reason = ReasonCongested
        }
        count++
        if count == 0 { count-- } // 饱和在 2^32-1，不回绕
        v.RecInvSqrt = InvSqrt(count)
        v.DropNext = ControlLaw(v.DropNext, p.Interval, v.RecInvSqrt)
        schedule = now - v.DropNext
    } else {
        // 追赶过期的 drop 时刻；仅在未处于 drop 时递减 count
        for nextDue {
            count--
            v.RecInvSqrt = InvSqrt(count)
            v.DropNext = ControlLaw(v.DropNext, p.Interval, v.RecInvSqrt)
            schedule = now - v.DropNext
            nextDue = count != 0 && schedule >= 0
        }
    }

    // BLUE：不用 ECN，纯概率丢
    if v.PDrop != 0 && action == ActionDeliver && rng.Uint32() < v.PDrop {
        action = ActionDrop
        reason = ReasonBlue
    }

    v.Count = count
    // drop_next 字段复用为“活动超时”
    if count == 0 {
        v.DropNext = now + p.Interval
    } else if schedule > 0 && action == ActionDeliver {
        v.DropNext = now
    }
    return action, reason
}
```

**必须理解的 CAKE 语义（与 RFC 8289 的差异）：**

| 语义点 | RFC 8289 / fq_codel | CAKE `cobalt_should_drop`（本项目基准） |
|---|---|---|
| 持久队列检测 | `first_above_time`：sojourn 连续超过 target 达 interval 才允许丢 | 无 `first_above_time`；本包 `sojourn > target && > 4*mtuTime && > 2*mtuTime*bulkFlows` 即 `overTarget`，进入丢弃状态后立即按控制律排队 |
| 首次 drop_next | `count=1, rec_inv_sqrt=~0`，`now+interval` | 首次 `RecInvSqrt=0` => `drop_next=now`；随后末尾条件把 `drop_next` 置为 `now`，等价于下一个包立刻可丢。之后 `RecInvSqrt` 来自上一轮 cache，恢复为 `now+interval/sqrt(count)` |
| count 上限 | 无特殊；u32 | 自增后若回绕到 0 则回退到 `0xFFFFFFFF` |
| count 递减 | wiki 称“快速离开/重入时 `count` 减半” | 当前 master 源码是 `count--`（`cobalt_queue_empty()` 也是 `count - 1`）；以源码为准，wiki 该段已过时 |
| 离开/重入快 | `delta>1 && now-drop_next <16*interval` 才继承 count | CAKE 无此启发式；每次重入用上一轮的 `RecInvSqrt`，由 cache 自然延续 |
| ECN 失败 | `params->ecn && set_ce` 否则 drop | `p.ECN && ecnCapable` 才 mark；否则 drop。BLUE 永不做 ECN |
| 最后一个包 | 可以丢 | `if reason==UNSPEC || !flow->head break`：**当前 flow 只剩一个包时，即使判定 drop 也交付** |
| 时间单位 | 1024ns | ns |

> 结论：W-12 必须以实现 §6.3 为准；RFC 8289 仅用于理解控制律和测试期望的
> 物理意义，不能直接照抄 RFC 伪代码，否则时序断言会对不上 CAKE。

### 6.4 `ControlLaw` / `InvSqrt`

```go
// CAKE: reciprocal_scale(interval, rec_inv_sqrt)，rec_inv_sqrt 是 Q0.32 的 1/sqrt(count)
func ControlLaw(t, interval clock.Timestamp, recInvSqrt uint32) clock.Timestamp {
    d := uint64(interval) * uint64(recInvSqrt) >> 32
    return t + clock.Timestamp(d) // 注意 CAKE 无“至少 1 tick”的 clamp
}

// 内核 cache[1..15] 与 Newton step；cache[0]=~0
func InvSqrt(count uint32) uint32
```

`RecInvSqrt` 缓存值（Q0.32，直接复制）：

```
0xFFFFFFFF, 0xFFFFFFFF, 3037000500, 2479700525, 2147483647,
1920767767, 1753413056, 1623345051, 1518500250, 1431655765,
1358187914, 1294981364, 1239850263, 1191209601, 1147878294, 1108955788
```

Newton step（8 次迭代达到精度）：

```
invsqrt2 = (uint64(invsqrt)*uint64(invsqrt)) >> 32
val      = (3<<32) - uint64(count)*invsqrt2
val    >>= 2
val      = (val * uint64(invsqrt)) >> 31
```

### 6.5 ECN 语义

1. `pkt.CanMarkECN()` 覆盖 ECT(0)/ECT(1)/CE，与内核 `INET_ECN_set_ce` 的
   成功集一致；`pkt.SetCE()` 成功才返回 `ActionMark`。CE 的包视为已标记，
   直接交付（`SetCE` 幂等成功），不会因“不是 ECT(0)/1”而误 drop。
2. IPv4 的首部校验和必须更新；IPv6 无首部校验和，也不改载荷长度。
3. `ECN=false` 是本项目新增的开关：当前 master `sch_cake.c` **没有**
   ECN 配置项，它总是对可标记包（ECT/CE）标记/直送。设 false 时即使
   ECT 也返回 drop，用于不信任 ECN 的路径；默认 true 时行为与 CAKE 一致。
4. **最后一个包规则**：内核先执行 `INET_ECN_set_ce()`，再检查
   `if (reason == UNSPEC || !flow->head) break;`。因此最后包即使判定
   drop 也交付；若判定 mark（或已 CE），交付时带 CE 位。
   注意：最后包若为 Not-ECT 且判定 drop，则不带标记地交付。
5. `ECNMarked` 只是本包标记；flow/tin 的 Mark 统计由 dequeue 在交付时累加。
6. 隧道封装：ECN marking 作用于 **qdisc 当前处理的 IP 包**（TUN 读到的是
   待转发的内层 IP 头）；封装后的外层 ECN 由隧道代码（W-10/W-14）决定，
   AQM 核心不感知。
   ECN 穿透/清洗属于 W-14 的包管理，不在 AQM 核心。

### 6.6 BLUE 组件

- `QueueFull`：若 `now - BlueTimer > target`，`PDrop += PInc`（饱和），
  `BlueTimer=now`，并置 `Dropping=true, DropNext=now`；若 `Count==0` 则 `Count=1`。
- `QueueEmpty`：若 `PDrop!=0 && now-BlueTimer>target`，`PDrop -= PDec`（下溢置 0），
  `BlueTimer=now`；置 `Dropping=false`。
- 若 `Count!=0 && now >= DropNext`，执行一次退避：`Count--`, `InvSqrt`, `DropNext=ControlLaw(DropNext,...)`。
- 返回值用于 engine 统计 `unresponsive_flow_count` 的进入/退出（BLUE 被激活/平息）。

---

## 7. DRR++：flow 调度与 tin 调度

### 7.1 接口

```go
package drr

type Selector struct {
    CursorTin  int
    CursorFlow int
}

// SelectTin unshaped 模式：deficit round-robin；shaped 模式：最早 due 的 tin。
func (s *Selector) SelectTin(tins []*flowset.Tin, shaped bool) (*flowset.Tin, int, bool)

// SelectFlow 在一次 dequeue 内选择并维护 new/old/decaying 链表与 deficit。
// 返回 false 表示该 tin 暂时没有可服务 flow。
func (s *Selector) SelectFlow(t *flowset.Tin, first bool) (*flowset.Flow, bool)

// Charge 在成功交付一个包后扣减 flow/tin deficit。
// adjustedLen 是 §8.4 的计费长度（含 overhead/MPU/ATM），不是原始线上长度。
func (s *Selector) Charge(t *flowset.Tin, f *flowset.Flow, adjustedLen int)

// QuantumFor 是 cake_get_flow_quantum 的 Go 版本。
func QuantumFor(t *flowset.Tin, f *flowset.Flow, mode config.FlowMode, rand16 func() uint16) uint16
```

### 7.2 链表语义（严格对齐 `cake_dequeue`）

链表优先级不是简单的“new 永远第一”：

```
第一次尝试 selected := pick(first=true):
    if decaying non-empty -> decaying
    else if new non-empty -> new
    else if old non-empty -> old
    else none

重试 selected := pick(first=false):
    if new non-empty -> new
    else if old non-empty -> old
    else if decaying non-empty -> decaying
    else none
```

- `first=true` 时优先 decaying，是为了让空的、AQM 状态尚未平息的 flow 尽快
  把状态衰减完，避免其长期占着 new/old 名单。
- 重试时优先 new/old，避免在 decaying 上空转。
- 成功选到 flow 后 `first=false`；若 flow deficit<=0 被移动或空队列被移除，
  `goto retry`，保持重试语义。

### 7.3 deficit 规则

```
if f.Deficit <= 0 {
    if f.Set == SetSparse {
        if f.Head != nil {
            sparseCount--; bulkCount++; incHostBulk(f); f.Set = SetBulk
        } else {
            f.Set = SetSparseWait   // 仍在 old 名单，仍计为 sparse
        }
    }
    f.Deficit += int32(flowQuantum(f))
    listMoveTail(oldFlows, f)
    goto retry               // 不服务这个 flow
}
// 选中的 flow 一定 deficit>0，可交付
Charge: f.Deficit -= adjustedLen; t.TinDeficit -= adjustedLen
```

- deficit 检查发生在**摘包之前**；若 `deficit<=0`，先加一个 quantum 并移到
  old 尾部，再重新选。因此单轮最多发 `ceil(quantum/pkt)` 个包，公平误差
  ≤ 1 个包。deficit 可为负，保留跨轮信用。
- flow quantum 的 host 除法让同一 host 的多个 flow 合成一个公平份额；
  这是 CAKE 相对 fq_codel 的 “per-host fairness” 增强。
- `SetSparse` 的 flow 若还有包但耗尽 quantum，会升级为 Bulk 并维护 host
  bulk 计数；若已空，则标 `SparseWait`（实际已在 old 轮转中），下次 enqueue
  时再升级为 Bulk。这保证“空但曾经突发”的 flow 不会永远被当作 sparse 优先。
- 交付后 flow 仍留在当前链表；通常还在 new 头部，直到 quantum 耗尽。因此
  “new” 的准确含义是“尚未耗尽它的初始 quantum”，而不是“只发一个包”。
  wiki/简化描述中的“service 后移到 old”应按此修正。

### 7.4 tin 调度

**unshaped（rate==0）**：纯 DRR。

```
for {
    if t.TinDeficit >= 0 && t.hasActiveFlows() { select t }
    if t.TinDeficit <= 0 { t.TinDeficit += t.TinQuantum }
    cursor = (cursor+1) % tinCnt
    if wrapped && all tins empty { return nil }
}
```

- 只在 `deficit<0` 且仍有 flow 时推进；`deficit==0` 且活跃时可直接服务。
- `TinQuantum` 缺省值：besteffort=65535；diffserv4/3=1024, >>4, >>1, >>2；
  precedence/diffserv8=256 起，逐级 `*7/8`（见 §12）。

**shaped（rate>0）**：最早 due 的 tin。

```
best = nil; bestTime = +inf
for tin := range tins with active flows:
    d := tin.TimeNextPacket - now
    if d <= 0 || d <= bestTime { bestTime = d; best = tin }
return best
```

- per-tin 的 `TimeNextPacket` 由 tin 自己的缩放速率推进（§8）。
- 高优先级 tin 的速率阈值更高/调度更早，从而在拥塞时获得更多服务；
  超过阈值后其 `TimeNextPacket` 落后，其他 tin 的 due 时间更早，自动让位。
- shaped 模式下 tin deficit 不参与选择，但 per-flow deficit 仍然生效。

### 7.5 公平性与可测试不变量

1. 两个同 quantum、同包长的 backlogged flow，交付字节数差值
   `<= max(quantum, one packet)`。
2. 任意 active flow 在有限轮内必然被服务：new 清空后 old 轮转，old 不会
   永远被 new 插入饿死（new 插入发生在 enqueue，最多 quantum 的优先级）。
3. `SparseCount + BulkCount` 等于 new+old 链表中非空/等待 flow 的数量；
   `DecayingCount` 等于 decaying 链表长度。任何操作后都断言该不变式。
4. 空 flow 不会出现在 new/old 链表中；`SetNone` ⇔ 不在任何链表。
5. set-assoc 查找后 `tags[idx]` 保留；`SetNone` 的 way 可复用。

---

## 8. shaper：deficit 整形与 ns 令牌

### 8.1 速率表示

```go
package shaper

// 单位：字节/秒（与内核 rate_bps 一致）。用户 bit/s 由 config 层 ÷8 得到。
type Rate struct {
    BytesPerSec uint64 // 0 = unlimited
    PerByteNS   uint64 // rate_ns
    Shift       uint8  // rate_shft
}

const rateShftBase uint8 = 34
const minRateBytes uint64 = 64 // 内核 MIN_RATE，B/s（= 512 bit/s）

func NewRate(bytesPerSec uint64) Rate {
    if bytesPerSec == 0 { return Rate{} }
    sh := rateShftBase
    ns := (uint64(time.Second) << sh) / max(bytesPerSec, minRateBytes)
    for ns>>rateShftBase != 0 { ns >>= 1; sh-- }
    return Rate{BytesPerSec: bytesPerSec, PerByteNS: ns, Shift: sh}
}

// 包的“发送时长” = 调整后字节数 * 每字节时间
func (r Rate) Duration(nBytes int) clock.Timestamp {
    if r.BytesPerSec == 0 { return 0 }
    return clock.Timestamp((uint64(nBytes) * r.PerByteNS) >> r.Shift)
}
```

为什么用 `(PerByteNS, Shift)`：每字节时间（1/rate）通常是无限小数；手动浮点
（24+ 位尾数 + 指数）既避免每包除法，又保证 64 B/s（512 bit/s）到
100 Gbit/s 以上的动态范围。这是 CAKE “token 即时间” 的核心。
再次强调：`NewRate()` 收到的是 **B/s**，不是 bit/s；`tc` 与内核之间也是
这个约定（iproute2 先把 `1Gbit` 除以 8）。

### 8.2 全局 + per-tin 双层

```go
type Scheduler struct {
    Global Rate
    TimeNextPacket     clock.Timestamp
    FailsafeNextPacket clock.Timestamp
}

// Advance 在交付或（ingress 模式下）丢弃一个包时推进。
func (s *Scheduler) Advance(tin *flowset.Tin, adjustedLen int, now clock.Timestamp, drop bool) clock.Timestamp
```

逐行语义（对应 `cake_advance_shaper`）：

```
globalDur  := s.Global.Duration(adjustedLen)
tinDur     := tin.TinRate.Duration(adjustedLen)
failsafeDur := globalDur + globalDur/2

// per-tin：若已过期，从旧值前进一个 tinDur（允许有限追赶）；
// 若未过期但不足一个包时长，钳到 now+tinDur（避免一个包跨过多个发送时刻）
if tin.TimeNextPacket < now {
    tin.TimeNextPacket += tinDur
} else if tin.TimeNextPacket < now+tinDur {
    tin.TimeNextPacket = now + tinDur
}

// 全局：总是从旧值前进
s.TimeNextPacket += globalDur
if !drop {
    s.FailsafeNextPacket += failsafeDur
}
```

- `TimeNextPacket` 表示“该包最早可发送时刻”；不是令牌数。
- 每次 enqueue 且该 tin backlog 从 0 变 1 时，若 `tin.TimeNextPacket < now`
  则钳到 `now`，避免离线期间的旧债务变成突发。
- 全局队列从 0 变 1 时，若 `global.TimeNextPacket < now`，同时钳
  `TimeNextPacket` 和 `FailsafeNextPacket` 到 `now`。
- dequeue 入口：若 `global.TimeNextPacket > now && global.FailsafeNextPacket > now`，
  不发送，返回 nil；调用方在 `min(TimeNextPacket, FailsafeNextPacket)` 设 watchdog。
- **为什么有 failsafe**：dropped 包只推进 `TimeNextPacket`（不推进 failsafe），
  若有恶意丢包/大量 AQM drop，主时钟会越来越落后，队列可能“永远不到发送时刻”。
  failsafe 总是在成功发送时以 1.5× 速率前进，因此它提供最迟发送时刻，
  允许在积压时短暂以 1.5× 配置速率追赶，但不会无限超速。
- 没有任何显式 burst 参数。突发上限 = 硬件/内核/Go timer 调度延迟内能发出的
  包数，这正是 deficit 模式相对 TBF 的优势。

### 8.3 计时与 watchdog

- `NextDeadline(now) (deadline, ok)`：若 qlen>0 且未到发送时刻，返回
  `min(TimeNextPacket, FailsafeNextPacket)`；否则 `now`。
- Runner 用一个 timer；到期后批量 dequeue（默认最多 64 包）再写 Sink。
  不为每个包创建一个 timer。
- 生产时钟先用 `time.Timer`（monotonic），W-13 压测后若 p99 抖动 > 500µs，
  切换到 `timerfd` + epoll（`golang.org/x/sys/unix`），接口不变。
- 时钟回拨防护：所有比较用 `Timestamp` 相对值，不进行 wall time 转换。

### 8.4 adjusted length / overhead

```
adjustedLen = len
if overheadFlag { adjustedLen -= skb_network_offset } // 默认 TUN 无 L2，offset=0
adjustedLen = max(adjustedLen + int32(cfg.Overhead), int(cfg.MPU))
if ATM mode ATM:  adjustedLen = ((adjustedLen+47)/48)*53
if ATM mode PTM:  adjustedLen += (adjustedLen+63)/64
```

- 分类前 `skb_network_offset` 为 0（IFF_NO_PI），若未来支持 vnet hdr 再实现。
- 整形计费用 adjustedLen；包本身按原样写出。
- `flow.Dropped`/`tin.Dropped` 用原始包数；字节统计用原始字节；但 deficit 和
  shaper 用 adjustedLen。

---

## 9. ackfilter：ACK 过滤（W-14）

### 9.1 接口与默认值

```go
package ackfilter

type Mode uint8
const (None Mode = iota; Filter; Aggressive)

// Queue 由 flowset.Flow 实现；ackfilter 不依赖 flowset，避免循环。
type Queue interface {
    Head() *pkt.Buffer
    Tail() *pkt.Buffer
    RemoveBetween(prev, victim *pkt.Buffer) // prev==nil 表示删头
    Len() int
}

type Filter struct { Mode Mode }
// OnEnqueue 在把触发包挂到尾部后调用；返回被丢弃的旧 ACK（否则 nil）。
func (f *Filter) OnEnqueue(q Queue, cfg config.ACKFilterMode) *pkt.Buffer
```

默认 `none`；MVP 不带 ACK filter 上线。开启时 W-14 必须：

- 只过滤纯 TCP ACK（ACK=1，SYN/FIN/RST/PSH/URG=0，payload=0）；
- 5 元组一致（含方向）；
- 触发包的 cumulative ACK 不小于旧包的 cumulative ACK；
- SACK 比较使用内核相同规则（触发包 SACK 覆盖旧包，或相同 SACK 下
  ack_seq 更大；DSACK 不允许丢）；
- ECE/CWR 变化时不丢；
- 存在未知 TCP option（MSS/WScale/SACK_PERM/FO/EXP 等）时不丢；
- Timestamp 低于触发包的不丢（防止 RTT 估计被破坏）；
- `Filter` 模式最多丢一个候选；`Aggressive` 模式可丢一个，即使只有候选且
  与触发包相邻且 ECE/CWR 一致；
- 丢包在 enqueue 路径完成，并计入 `ack_drops`；被丢包已计入的 backlog 要扣回。
  触发包本身保留。

### 9.2 为什么不是核心模块

ACK filter 是优化项，不参与 G1 的延迟/公平性门槛。它需要完整 TCP 选项解析，
与 AQM 逻辑正交；设计上放在 flowset.Enqueue 之后、溢出检查之前，便于开关和
单元测试。

---

## 10. engine：状态机与 Runner

### 10.1 接口

```go
package engine

type EnqueueResult struct {
    Tin        uint8
    FlowHash   uint32
    Queued     bool
    Dropped    bool // 本次入队是否触发 drop（含 overflow / ackfilter）
    DroppedSelf bool
    Reason     aqm.DropReason
}

type PacketSource interface {
    // ReadPacket 填充调用方提供的 buffer；返回 io.EOF/ErrClosed 退出。
    ReadPacket(b *pkt.Buffer) error
}
type PacketSink interface {
    WritePacket(b *pkt.Buffer) error
}

type Engine struct { /* cfg, clk, classifier, table, selector, shaper, aqm params, rng, stats, observer */ }

func New(cfg config.Config, clk clock.Clock, observer trace.Observer) (*Engine, error)
func (e *Engine) Enqueue(b *pkt.Buffer, now clock.Timestamp) (EnqueueResult, error)
func (e *Engine) Dequeue(now clock.Timestamp) (*pkt.Buffer, error) // nil,nil = 未到时刻
func (e *Engine) NextDeadline(now clock.Timestamp) (clock.Timestamp, bool)
func (e *Engine) Snapshot() stats.Snapshot
func (e *Engine) Reconfigure(cfg config.Config) error // 不丢包：rate/target/interval 动态生效
func (e *Engine) Drain() []*pkt.Buffer                 // 测试/关闭用
```

### 10.2 Enqueue 伪代码

```
func Enqueue(b, now):
    res, err := classifier.Classify(b)
    if err: stats.classifyDrop++; return err

    tin := table.Tin(res.Tin)

    // shaper 状态新鲜化（与 cake_enqueue 一致）
    if tin.TinBacklog == 0 && tin.TimeNextPacket < now:
        tin.TimeNextPacket = now
    if globalQLen == 0:
        if global.TimeNextPacket < now { global.TimeNextPacket = now; global.Failsafe = now }
        else if global.TimeNextPacket > now && global.Failsafe > now:
            scheduleWatchdogAt(min(...)) // 空闲但还没到发送时刻
            stats.Overlimits++

    b.EnqueueTS = now
    b.AdjustedLen = calcAdjustedLen(b)
    f, created := table.LookupOrCreate(res.Tin, res)
    tin.Enqueue(f, b, now)              // 含激活/deficit 初始化
    update backlog/bufferUsed/heap
    if ackfilter enabled:
        if dropped := filter.OnEnqueue(f, cfg.ACKFilter): accountAckDrop(dropped)
    while bufferUsed > bufferLimit || qlen > limit:
        dropLongestFlow()                // 可能丢当前 flow
    return result
```

### 10.3 Dequeue 伪代码

```
func Dequeue(now):
    if qlen == 0: return nil
    if global.TimeNextPacket > now && global.Failsafe > now:
        return nil                       // Runner 用 NextDeadline 等 watchdog

    tin := selector.SelectTin(...)
    if tin == nil: return nil
 retry:
    f := selector.SelectFlow(tin, first)
    if f == nil: goto begin

    bulkFlows := uint32(0) // CAKE 只在 ingress 模式乘 bulk_flow_count
    if e.ingress { bulkFlows = uint32(tin.BulkCount) }

    for {
        b := tin.DequeueHead(f)
        if b == nil:
            blueQuiet := f.Cvars.QueueEmpty(tin.CParams, now) // BLUE 活跃->平息
            update unresponsive based on blueQuiet
            cvarsActive := f.Cvars.PDrop != 0 || f.Cvars.Count != 0 ||
                           now < f.Cvars.DropNext
            tin.OnFlowEmpty(f, !cvarsActive)
            goto begin                   // 重新选 tin/flow
        action, reason := f.Cvars.ShouldDrop(tin.CParams, now, b.EnqueueTS,
                                             bulkFlows, b.CanMarkECN(), rng)
        if action == Deliver: break
        if action == Mark:
            if b.SetCE() { stats.ECNMarked++; break }
            action = Drop                // 理论上不会发生（CanMarkECN 已检查）
        if f.Head == nil: break          // 最后一个包：即使判定 drop 也交付
        if ingress { shaper.Advance(tin, b.AdjustedLen, now, true); charge(tin,f,b) }
        stats.Drop(reason); accountBacklog(b); f.Dropped++
        recycle b
        // 继续尝试下一个包，但受 CODEL max-drops-per-dequeue 上限保护（可选）
    }

    // 交付
    stats.Delay(now - b.EnqueueTS)
    shaper.Advance(tin, b.AdjustedLen, now, false)
    selector.Charge(tin, f, b.AdjustedLen)
    update overflow heap
    if global.TimeNextPacket > now && qlen > 0: scheduleWatchdog(next)
    else if qlen == 0 && any decaying: scheduleWatchdog(now + target)
    return b
```

### 10.4 Runner

```
func (r *Runner) Run(ctx) error:
    in := make(chan *pkt.Buffer, cfg.IngressQueue)
    go reader: loop { b := pool.Get(); err := src.ReadPacket(b); in <- b or drop if full }

    for {
        now := clock.Now()
        drainDue(now)                 // dequeue 直到 nil/批上限，写 sink
        deadline, ok := eng.NextDeadline(now)
        var timerC <-chan struct{}
        if ok { timer.Reset(deadline); timerC = timer.C() }

        select {
        case b := <-in:
            res, _ := eng.Enqueue(b, clock.Now())
            if !res.Queued { pool.Put(b) }
            // 若 enqueue 时已到期，立即再 drain，避免等 timer
        case <-timerC:
        case <-ctx.Done():
            return ctx.Err()
        }
    }
```

- 读 goroutine 与 Engine 通过 channel 通信；channel 满时丢弃**新到包**并
  计数 `IngressDrops`。不能阻塞，否则内核 TUN 排队会污染时延。
- 写失败：默认把包丢弃并计数；`ECONNREFUSED` 等可重试。顺序不能乱。
- 关闭：先停止读、`Drain()` 清空，再归还 pool。

---

## 11. TUN/link I/O 接口

```go
package tunio

type Device interface {
    Read([]byte) (int, error)
    Write([]byte) (int, error)
    MTU() (int, error)
    Name() (string, error)
    Close() error
}

type EventDevice interface {
    Device
    Events() <-chan Event
}
type Event int
const (EventUp Event = 1 << iota; EventDown; EventMTUUpdate)

type Config struct {
    Name string
    MTU  int
    MultiQueue bool // MVP false
}
func Open(cfg Config) (Device, error) // linux: wireguard/tun; windows: wintun session
```

```go
package linkio

type Sink interface {
    WritePacket([]byte) error
    Close() error
}
type UDP Tunnel struct{...} // 封装/裸 UDP
type RAW struct{...}        // 需要 CAP_NET_RAW
type TUNSink struct{ Device tunio.Device }
type Discard struct{}
```

- MVP 先支持 `tunio.Device` + `linkio.Discard`/pcap replay 做确定性测试；
  W-10 再接真实 TUN 与 UDP/raw sink。W-30 增加 Windows/Wintun 后端。
- `wireguard/tun` 的 `Device.Read(bufs, sizes, offset)` 批处理 API 与我们的
  `Read([]byte)` 不同；适配层做单包转换。Wintun 的 ring 本身就是单包
  message API，同样在适配层归一为一包一次 `Read`/`Write`。
- 不要让平台驱动类型泄漏到 engine/flowset；W-02 只依赖 `tunio.Device`。

---

## 12. 常量对照表（sch_cake.c / sch_fq_codel.c / RFC）

> 列 `sch_cake.c` 表示内核源码中的名字或表达式；Go 列为建议命名。
> 凡是“直接复制常量”的地方，文件头保留 SPDX 与来源注释（见 §15.4）。

### 12.1 队列/哈希规模

| 名称 | 内核值/表达式 | Go |
|---|---|---|
| `CAKE_QUEUES` | 1024 | `flowset.Queues = 1024` |
| `CAKE_SET_WAYS` | 8 | `flowset.SetWays = 8` |
| `CAKE_MAX_TINS` | 8 | `flowset.MaxTins = 8` |
| `CAKE_FLOW_MASK` | 63 | `flowMask` |
| `CAKE_FLOW_NAT_FLAG` | 64 | `flowNATFlag` |
| `TC_CAKE_MAX_TINS` | 8 | 同上 |
| fq_codel 默认 flows | 1024 | 同 CAKE 1024 |
| fq_codel 默认 limit | 10240 | `config.Limit=10240` |

### 12.2 CoDel/Cobalt

| 名称 | 内核值/表达式 | Go/本项目 |
|---|---|---|
| `CODEL_SHIFT` | 10（1024ns 单位，仅 fq_codel/RFC） | 本项目不用；导入 RFC 向量时 `ns = v<<10` |
| 默认 `target` | 5000 µs | `Config.Target=5ms` |
| 默认 `interval` | 100000 µs | `Config.Interval=100ms` |
| `mtu_time` | `(mtu * rate_ns) >> rate_shft` | `Params.MTUTime` |
| `target` 自动调优 | `max((mtu_time*3)/2, cfgTarget)` | `Params.Target` |
| `interval` 自动调优 | `max(rtt_est + target - cfgTarget, target*2)` | `Params.Interval` |
| `p_inc` | `1<<24` (1/256 Q0.32) | `Params.PInc` |
| `p_dec` | `1<<20` (1/4096 Q0.32) | `Params.PDec` |
| `REC_INV_SQRT_CACHE` | 16 | `aqm.invSqrtCache` |
| `cobalt_control` | `t + ((interval*rec_inv_sqrt)>>32)` | `aqm.ControlLaw` |
| `count` 上限 | 自增回绕后 `count--`（饱和 0xFFFFFFFF） | 同上 |
| over target 条件 | `sojourn>target && sojourn>mtu_time*bulk*2 && sojourn>mtu_time*4` | §6.3 |
| drop 条件 | `count!=0 && now>=drop_next && dropping` | 同上 |
| 空队列退避 | `count--; invsqrt; drop_next=control(drop_next,...)` | `QueueEmpty` |
| 活动超时 | `!count => drop_next = now + interval` | §6.3 |
| 无 first_above_time | CAKE 特有 | §6.3 差异表 |

### 12.3 DRR / quantum / 速率

> 下表中的 `rate` / `rate_bps` 均为 **B/s**（内核字段语义；tc 传入前已 ÷8）。

| 名称 | 内核值/表达式 | Go |
|---|---|---|
| `flow_quantum`（有速率） | `max(min(rate>>12, 1514), 300)` | `flowset`/`shaper` 初始化 |
| `flow_quantum`（无速率） | 1514 | 同上 |
| `quantum_div[0]` | `~0` | `65535`（uint16） |
| `quantum_div[i]` | `65535/i`，i=1..1024 | 预计算数组 |
| `get_flow_quantum` | `(flow_quantum*quantum_div[host_load]+rand16())>>16` | `drr.QuantumFor` |
| `host_load` | `max(1, srcBulk, dstBulk)`（按模式） | 同上 |
| `tin_quantum` besteffort | 65535 | `TinQuantum` |
| `tin_quantum` diffserv4 | 1024, 1024>>4, 1024>>1, 1024>>2（按 tin 下标） | 见 12.4 |
| `tin_quantum` diffserv3 | 1024, 1024>>4, 1024>>2（按 tin 下标） | 见 12.4 |
| `tin_quantum` diffserv8/precedence | 256 起，每级 `*7/8` | 见 12.4 |
| `tin_rate` diffserv4 | rate, rate>>4, rate>>1, rate>>2 | 见 12.4 |
| `tin_rate` diffserv8/precedence | rate, `*7/8` 逐级 | 见 12.4 |
| `rate_ns` | `(NSEC_PER_SEC<<34)/max(64, rate_Bps)`，右移直到 `<2^34` | `shaper.Rate.PerByteNS` |
| `rate_shft` | 初始 34，随右移递减 | `Rate.Shift` |
| 包时长 | `(len*rate_ns)>>rate_shft` | `Rate.Duration` |
| 全局时长 | `(len*q->rate_ns)>>q->rate_shft` | `Scheduler.Global` |
| failsafe 时长 | `global_dur + global_dur/2` | `Advance` |
| `MIN_RATE` | 64 B/s（= 512 bit/s） | `minRateBytes` |
| `sync_time` | `200*NSEC_PER_USEC` | 阶段 2 多队列同步；MVP 不启用 |
| `sch->limit` | 10240 包 | `Config.Limit` |
| buffer limit（自动） | `interval` 以 **µs** 存于 `cake_sched_config`；`t=rate_Bps*interval_us; do_div(t,250000); buffer_limit=max(t,4MiB)`；再取 `min(buffer_limit, max(sch->limit*mtu, buffer_config_limit))` | `computeBufferLimit`（注意 µs，勿传 ns） |
| `CODEL_MAX_DROPS_PER_DEQUEUE` | fq_codel 新代码 256（CAKE 无此常量） | 可选保护，建议 256 |
| fq_codel default quantum | 1514 | 与 CAKE 无速率时一致 |
| fq_codel `TCA_FQ_CODEL_QUANTUM` | min 256, max `FQ_CODEL_QUANTUM_MAX` (64K) | 本项目用 CAKE 公式，不直接暴露 |

### 12.4 Diffserv tin 配置（完整复制）

| 模式 | tin 数 | `tin_order` | tin 速率 | tin quantum | DSCP 映射 |
|---|---|---|---|---|---|
| `bestEffort` | 1 | normal | rate | 65535 | 全部→0 |
| `precedence` | 8 | normal | rate 起，逐级 `*7/8` | 256 起，逐级 `*7/8` | `precedence[]` |
| `diffserv8` | 8 | normal | rate 起，逐级 `*7/8` | 256 起，逐级 `*7/8` | `diffserv8[]` |
| `diffserv4` | 4 | `bulk_order={1,0,2,3}` | `rate, rate>>4, rate>>1, rate>>2` | `1024, 1024>>4, 1024>>1, 1024>>2` | `diffserv4[]` |
| `diffserv3` | 3 | `bulk_order` | `rate, rate>>4, rate>>2` | `1024, 1024>>4, 1024>>2` | `diffserv3[]` |

`normal_order={0,1,2,3,4,5,6,7}`, `bulk_order={1,0,2,3}`。
`precedence[]`, `diffserv8[]`, `diffserv4[]`, `diffserv3[]`, `besteffort[]`
共 64 项，按内核表复制（见 W-11 实现清单）。

**diffserv4 语义（以源码的 tin 下标为准，wiki 列的是优先级顺序）：**

| tin | 源码注释中的类 | 阈值速率 | quantum | 典型 DSCP |
|---|---|---|---|---|
| 0 | Best Effort | `rate`（100%） | 1024 | DF(0)、AF1x(10/12/14)、未指定 |
| 1 | Background / Bulk | `rate>>4`（1/16） | 64 | LE(1)、CS1(8) |
| 2 | Streaming Media | `rate>>1`（1/2） | 512 | CS2(16)、AF2x、CS3(24)、AF3x、AF4x |
| 3 | Latency Sensitive | `rate>>2`（1/4） | 256 | CS4(32)、CS5(40)、VA(44)、EF(46)、CS6(48)、CS7(56) |

- **不要把 wiki 的类名顺序当成 tin 下标**：wiki 按“Bulk → Best Effort →
  Video → Voice”的优先级递增顺序叙述，而内核 `diffserv4[]` 的取值是
  `0=Best Effort, 1=Bulk, 2=Streaming, 3=Latency`。上表与数组逐项一致。
- `tin_order=bulk_order={1,0,2,3}` 是 fwmark/priority 到 tin 的顺序：
  mark 1→tin1(Bulk)，2→tin0(BE)，3→tin2(Streaming)，4→tin3(Latency)。
- 阈值（tin 速率）用于 shaped 模式的 `TimeNextPacket`：每发一个包执行
  `time_next += len / tin_rate`（按该 tin 的阈值速率计费），选择器取
  `time_next - now` 最小的非空 tin（`<=0` 视为到期）。某 tin 持续超阈值时
  `time_next` 进入未来，从而让位给其他 tin；安静后 enqueue 会把过期的
  `time_next` 钳回 `now`，所以低量高优先级类仍能低延迟先发。
  unshaped 模式则按 quantum 做 DRR，表中 quantum 即权重。
- wiki 给出的阈值（BE 15/16、Video 3/4、Voice 1/4、Bulk 无阈值）与当前
  master `cake_config_diffserv4()` 的 `rate, rate>>4, rate>>1, rate>>2`
  不一致；实现以源码为准。
- diffserv3：`tin0=Best Effort (rate,1024)`、`tin1=Low Priority/Bulk
  (rate>>4,64)`、`tin2=Latency Sensitive (rate>>2,256)`；`tin_order` 同样
  是 `bulk_order`。wiki 的类名顺序同样不是 tin 下标。
- 内核 `config_init` 默认 `tin_mode=DIFFSERV3`；wiki 描述默认 diffserv4。
  本项目 MVP 推荐 besteffort（见 §15.5），不宣称与某个默认完全一致。

**完整 DSCP→tin 表（`static const u8`，直接复制数值，索引 = DSCP 0..63）：**

`besteffort[]`（全部 0，省略逐行展开；实现可直接 `return 0`）：

```go
var besteffort = [64]uint8{ /* 全 0 */ }
```

`precedence[]`：

```go
var precedence = [64]uint8{
	0, 0, 0, 0, 0, 0, 0, 0,
	1, 1, 1, 1, 1, 1, 1, 1,
	2, 2, 2, 2, 2, 2, 2, 2,
	3, 3, 3, 3, 3, 3, 3, 3,
	4, 4, 4, 4, 4, 4, 4, 4,
	5, 5, 5, 5, 5, 5, 5, 5,
	6, 6, 6, 6, 6, 6, 6, 6,
	7, 7, 7, 7, 7, 7, 7, 7,
}
```

`diffserv3[]`：

```go
var diffserv3 = [64]uint8{
	0, 1, 0, 0, 2, 0, 0, 0,
	1, 0, 0, 0, 0, 0, 0, 0,
	0, 0, 0, 0, 0, 0, 0, 0,
	0, 0, 0, 0, 0, 0, 0, 0,
	0, 0, 0, 0, 0, 0, 0, 0,
	0, 0, 0, 0, 2, 0, 2, 0,
	2, 0, 0, 0, 0, 0, 0, 0,
	2, 0, 0, 0, 0, 0, 0, 0,
}
```

`diffserv4[]`：

```go
var diffserv4 = [64]uint8{
	0, 1, 0, 0, 2, 0, 0, 0,
	1, 0, 0, 0, 0, 0, 0, 0,
	2, 0, 2, 0, 2, 0, 2, 0,
	2, 0, 2, 0, 2, 0, 2, 0,
	3, 0, 2, 0, 2, 0, 2, 0,
	3, 0, 0, 0, 3, 0, 3, 0,
	3, 0, 0, 0, 0, 0, 0, 0,
	3, 0, 0, 0, 0, 0, 0, 0,
}
```

`diffserv8[]`：

```go
var diffserv8 = [64]uint8{
	2, 0, 1, 2, 4, 2, 2, 2,
	1, 2, 1, 2, 1, 2, 1, 2,
	5, 2, 4, 2, 4, 2, 4, 2,
	3, 2, 3, 2, 3, 2, 3, 2,
	6, 2, 3, 2, 3, 2, 3, 2,
	6, 2, 2, 2, 6, 2, 6, 2,
	7, 2, 2, 2, 2, 2, 2, 2,
	7, 2, 2, 2, 2, 2, 2, 2,
}
```

> 这些表以 Linux master 的 `sch_cake.c` 为准；`tin_index` 取值若
> `>= tinCount` 必须回落 0（见 §4.2）。W-11 应把表连同上述 fallback 写成
> 表驱动单测，防止抄错一格。

### 12.5 邻居常量：fq_codel / RFC

| 名称 | 值 | 用途 |
|---|---|---|
| fq_codel `TCA_FQ_CODEL_TARGET` | 5000 µs | 与 CAKE target 一致 |
| fq_codel `TCA_FQ_CODEL_INTERVAL` | 100000 µs | 与 CAKE interval 一致 |
| RFC 8290 默认 quantum | 1514 B | 与 CAKE 无速率时一致 |
| RFC 8290 flows | 1024 | 与 CAKE 一致 |
| RFC 8290 limit | 10240 包 | 与 CAKE 一致 |
| RFC 8290 CE threshold | disabled | CAKE 用 target / blue，不实现 ce_threshold |
| CoDel 原论文 target | 5% RTT（常取 5ms） | 解释 target 物理意义 |
| CoDel 原论文 interval | 100ms | 控制律窗口 |

---

## 13. 完整状态机图（文字版）

### 13.1 Flow set 状态

```
                 enqueue(new flow)
   SetNone ─────────────────────────► SetSparse ──deficit<=0 且非空──► SetBulk
      ▲                                  │  ▲                             │
      │                                  │  └──── enqueue ────────────────┘
      │                                  │ deficit<=0 且空
      │                                  ▼
      │                            SetSparseWait
      │                                  │ enqueue
      │                                  ▼
      │                              SetBulk
      │                                  │
      │  空 且 AQM 状态已平息           │ 空 且 AQM 状态未平息
      ├──────────────────────────────────┤
      │                                  ▼
      │                             SetDecaying
      │                                  │ enqueue
      │                                  └──────► SetSparse
      └◄─────────────────────────────────────── 空且平息
```

- 所有 `SetNone` 的 flow 不在任何链表；`SetSparse/Bulk/SparseWait` 在
  new 或 old 链表中；`SetDecaying` 在 decaying 链表。
- 计数不变式：`sparseCount+bulkCount+decayingCount == number of flows in lists`。

### 13.2 Cobalt 状态

```
                 sojourn > target 且 > 4*mtu 且 > 2*mtu*bulk
   VALID  ─────────────────────────────────────────────► DROP
     ▲  ◄──── sojourn <= target（离开 drop）──────────────  │
     │                                                     │
     │  count--（每 interval/sqrt(count) 一个 drop）       │
     └───────────────── drop_next 追赶 ──────────────────►│
```

- `VALID` 状态下仍可因 BLUE `p_drop` 概率丢弃。
- 进入 `DROP` 的第一个包不立即丢（本包可能已经交付）；下一次 dequeue
  的包按控制律判定。
- `drop_next` 在空队列时退避，在活动时追赶；永远单调或跳回 `now`（表示“欠账”）。

### 13.3 Engine 主循环

```
IDLE ──enqueue──► ACTIVE ──shaper 未到期──► WAIT ──timer──► ACTIVE
  ▲                  │                                     │
  └──qlen==0─────────┴──────────qlen==0 且 decaying 清空───┘
```

---

## 14. 测试策略

### 14.1 总原则

1. **确定性第一**：所有单元/属性测试使用 `VirtualClock` + 固定 seed +
   单线程 Engine；禁止 `time.Sleep`、`time.Now`、全局 `rand`、map 遍历顺序
   影响调度。
2. **事件轨迹断言**：Engine 输出 `[]trace.Event`；测试对完整轨迹做断言，
   而不是只断言最终计数。轨迹包含 enqueue/deliver/drop/mark/empty/tin-select。
3. **独立参考模型**：Cobalt 的参考实现放在 `internal/aqm/reference_test.go`，
   由 RFC/内核伪代码逐行翻译；生产实现与参考模型在随机事件序列上对拍。
   golden 向量存 `testdata/codel/*.json`，由独立脚本生成并人工核对。
4. **不测实现噪声**：时序断言在虚拟时钟下精确到 ns；真实 TUN 集成测试允许
   ±1 个调度周期或 ±2ms，但绝不使用固定 sleep 作为同步。
5. **drop 在 dequeue**：enqueue 只做 buffer-limit/ackfilter 丢弃；所有 AQM
   测试必须先 enqueue 再 dequeue，禁止在 enqueue 断言 AQM 丢弃。

### 14.2 测试夹层

```
tests/
  unit/         纯函数：hash、quantum、rate、control law、invsqrt、packet parse
  property/     随机事件序列 + 不变量（真实实现 vs 参考模型）
  golden/       固定事件序列的完整轨迹快照
  integration/  合成流量 -> Engine -> 捕获 Sink 轨迹
  tun/          root/netns 下的真实 TUN + pcap 回放（CI skip if no perms）
  race/         -race 下的 Runner/快照并发
  bench/        ns/op、alloc/op、pps、p99 pacing jitter
```

### 14.3 合成流量与轨迹工具

```go
package testgen

type Pkt struct {
    At    clock.Timestamp // 绝对虚拟时间
    Len   int             // IP 长度
    Proto uint8
    Src, Dst netip.Addr
    Sport, Dport uint16
    DSCP  uint8
    ECT   bool
    TCP   *pkt.TCPInfo // 可构造纯 ACK、SACK、TS 等
}

type Profile struct {
    Name string
    Start, End clock.Timestamp
    // CBR / Poisson(seed, mean) / Burst(count, gap) / OnOff / Mixed
    Flows []FlowSpec
    Seed uint64
}
func (p Profile) Generate() []Pkt

type Departure struct {
    At clock.Timestamp
    Len int
    FlowHash uint32
    Tin uint8
    Marked bool
    Dropped bool
    Reason aqm.DropReason
}

type Harness struct {
    Eng *engine.Engine
    Clk *clock.Virtual
    Out []Departure
}
func (h *Harness) Run(profile Profile) []Departure // 自动推进到空+所有 timer 到期
```

测试 harness 的关键 API：

```go
func (h *Harness) AdvanceTo(ts clock.Timestamp) // 执行到此时刻的所有 enqueue/timer/dequeue
func (h *Harness) RunUntilIdle(max virtual time) // 断言无死锁、无残留 timer
func (h *Harness) BytesInWindow(t0, t1) int
func (h *Harness) CountInWindow(t0, t1, pred func(Departure) bool) int
```

### 14.4 AQM（W-12）测试清单

| ID | 场景 | 断言 |
|---|---|---|
| AQ-01 | sojourn < target | 全部 Deliver，无 drop/mark |
| AQ-02 | 刚超过 target | 进入 dropping，但本包交付；下一包按 CAKE 规则 |
| AQ-03 | 持续超 target | 丢弃/标记按 `interval/sqrt(count)` 间隔发生；`count` 单调饱和 |
| AQ-04 | `drop_next` 欠账 | 大量积压时连续丢弃，`count` 追赶正确；不超过可选 256/批保护 |
| AQ-05 | ECN ECT(0)/ECT(1) | mark 次数 = 触发次数，包交付，CE 位=3，IPv4 checksum 正确 |
| AQ-05b | 已带 CE 的包 | `CanMarkECN()==true`，不因“非 ECT(0)/1”误 drop；`SetCE` 幂等，CE 保持 |
| AQ-06 | ECN Not-ECT / `ECN=false` | 改为 drop，`ECNMarked=0` |
| AQ-07 | 最后一个包 | 即使 shouldDrop 为真也交付；`Dropped` 不增加 |
| AQ-08 | BLUE | 固定 rng 序列，drop 概率随 QueueFull/Empty 增减；BLUE 不 mark |
| AQ-09 | target 自动调优 | 64kbps/1Mbps/1Gbps/10Gbps 的 target/interval 与公式逐值相等 |
| AQ-10 | invsqrt | count=0..15 与 cache 完全一致；16..1e6 与 8-step Newton 误差 ≤1 ulp |
| AQ-11 | 空队列退避 | count 按规则递减，`drop_next` 作为活动超时正确 |
| AQ-12 | unresponsive 计数 | flow 从 BLUE 激活到平息，计数 +1/-1 平衡 |

属性测试：

- 任意包序列，sojourn ≤ target → 永不 drop/mark。
- 任意包序列，`count` 不回绕；`drop_next` 单调性只在“追赶”时回拨到 now。
- 任意事件序列，`ECNMarked ≤ Drops + Marks`，`Marks+Drops ≤ Dequeued`。
- 参考模型对拍 100k 个随机事件，状态逐字段相等。

### 14.5 DRR++ / flowset（W-11/W-13）测试

| ID | 场景 | 断言 |
|---|---|---|
| DR-01 | 2 个同速 flow | 每轮字节差 ≤ max(quantum, maxPkt) |
| DR-02 | 100 个 flow 混合包长 | Jain fairness index ≥ 0.99（长窗口） |
| DR-03 | sparse vs bulk | sparse 新流先于 bulk 老流；sparse 不饿死 bulk |
| DR-04 | deficit 负值 | 大包后 deficit<0，下轮先补 quantum，跨轮信用正确 |
| DR-05 | host quantum | 同一 host 4 个 flow 的总份额 ≈ 单个 flow 的 host 份额 |
| DR-06 | set-assoc 碰撞 | 构造 9 个同 set flow，第 9 个按 collision 处理；tag 复用正确 |
| DR-07 | 空 flow 衰减 | AQM 状态未平息→decaying；平息→移除且 Set=None |
| DR-08 | SparseWait | 耗尽 quantum 的空 flow 下次 enqueue 升级 Bulk，host 计数平衡 |
| DR-09 | tin 优先级 | diffserv4 中 voice 先发；voice 超阈值后 video/BE 获得时间 |
| DR-10 | 结构不变量 | 每次操作后链表长度/计数/backlog 一致；无悬挂指针 |
| DR-11 | hash 确定性 | 同 seed + 同 key → 同 hash；不同 seed 测试碰撞分布 |
| DR-12 | 可预测性防护 | 随机 seed 下，构造对抗输入的碰撞率不显著高于随机 |

### 14.6 shaper（W-13）测试

| ID | 场景 | 断言 |
|---|---|---|
| SH-01 | unlimited | 所有包 now 时刻交付，无 timer |
| SH-02 | CBR 注入 > rate | 出发间隔 `>= adjustedLen/rate`（虚拟时钟精确）；稳态速率 ≤ rate*(1+1e-9) |
| SH-03 | 突发后追赶快照 | 不出现超过 failsafe（1.5×）的窗口速率 |
| SH-04 | 空闲后重新激活 | `TimeNextPacket` 被钳到 now，不产生旧债务突发 |
| SH-05 | per-tin clamp | tin 空闲后只按一个包时长前进，不无限透支 |
| SH-06 | failsafe | 强制大量 drop 后，主时钟落后但 failsafe 保证最终发送 |
| SH-07 | 速率精度 | 512bps（=64 B/s 下限）/1kbps/1Mbps/100Mbps/10Gbps 的 1e6 包累计字节误差 < 1 包 |
| SH-08 | adjustedLen | overhead/MPU/ATM/PTM 的组合逐值符合公式 |
| SH-09 | 计时器 | 每个 deadline 恰好一个 timer；无 timer 泄漏；Reset 语义正确 |
| SH-10 | 突发上限 | 空闲期 + 短突发：出发时间严格由 shaper，不受 enqueue 批量影响 |

### 14.7 集成（W-15）

- **纯软件端到端**：`Profile -> Harness -> Engine -> FrameSink`，对 Departure
  轨迹断言 RTT 代理（sojourn 分位数）、drop 率、ECN 率、吞吐。
- **pcap 回放**：抓取真实 TCP/UDP pcap，剥离 L2 后按时间戳回放；吞吐/丢弃
  计数与独立工具（tc/iptables 统计）交叉验证。
- **真实 TUN**（root/netns）：
  ```
  ip netns add cake
  ip netns exec cake ip tuntap add dev tun0 mode tun
  ip netns exec cake ip link set tun0 up
  ...（W-10 脚本）
  ```
  正向/反向两个 Engine；用 `ping -f`、iperf3、`sockperf` 验证。
  CI 无权限时 `t.Skip`，脚本记录在 `scripts/e2e-tun.sh`。
- **背压**：ingress channel 满 → `IngressDrops` 增长，TUN 内核队列不无限增长；
  断言不阻塞读 goroutine。
- **关闭**：ctx cancel 后排空/归还所有 buffer，无 goroutine 泄漏（goleak 风格
  自写计数，不引依赖）。

### 14.8 竞态与性能（G1）

```bash
go test ./... -race
go test ./internal/... -run '^$' -bench . -benchmem
```

- `BenchmarkEngine10kPPS`：1/10/100/1000/10000 flows，64B/512B/1500B 混合；
  目标 0 allocs/op（预热后），单核 10k pps 时 CPU < 20%，p99 调度抖动
  < 500µs（用户态，含 timer）。
- `BenchmarkCodelShouldDrop`、`BenchmarkHashLookup`、`BenchmarkShaperDuration`
  单独跟踪，防止性能回退。
- 每次 PR 记录 `benchstat` 差异；G1 门槛由 W-15 汇总。

### 14.9 测试数据/文件

```
testdata/
  codel/vectors.json          # 事件序列 -> 期望 action/count/drop_next
  codel/invsqrt.txt           # cache + Newton 期望
  rates/time_per_byte.csv     # 512bps(64 B/s 下限)..100Gbps -> (rate_ns, shift, dur(1500))
  diffserv/tin_tables.json    # DSCP 64 项 -> tin，每模式
  hash/keys.json               # 规范序列化与 32-bit 期望（固定 seed）
```

所有 golden 文件在 CI 中由 `go test ./internal/... -update` 显式更新，
默认只读，防止测试悄悄改期望。

---

## 15. 决策记录复核（D1–D3）

### 15.1 D1：Go —— **维持**

| 维度 | Go | Rust | 本项目权重 |
|---|---|---|---|
| TUN 生态 | `wireguard/tun` 成熟，`/dev/net/tun` 直接可控 | `tun-rs`/`tokio-tun` 可用但生态分散 | 高 |
| 无 cgo/单二进制 | 是 | 是 | 高 |
| 热路径无 GC 暂停 | 通过池化/无分配可达；仍非硬实时 | 无 GC，更可预测 | 中（见风险阈值） |
| 定时器精度 | Go timer ~µs–ms 抖动；可换 timerfd | 可精确控制 | 中 |
| 开发速度/团队 | 高 | 中 | 高 |
| 生态/依赖少 | 标准库足够 | 标准库足够 | 中 |
| 调试/可观测 | pprof/trace 强 | 工具链稍重 | 中 |

**结论：维持 D1（Go）。** 理由：本项目的瓶颈是包处理/IO 与算法正确性，
不是纳秒级 CPU 调度；Go 的 TUN、并发、测试、pprof 生态显著缩短阶段 1 时间。
GC 风险通过“热路径零分配 + 单 goroutine 所有权 + 缓冲池”控制；定时器风险
通过 watchdog 批处理 + 必要时 timerfd 控制。

**量化回退条件（写入 W-15 报告）：** 若 G1 基准中任一条成立，则向协调者提出
D1 复审（切 Rust 或部分热点用 cgo/asm）：
- 10k pps 单核 CPU > 40%，或
- 由于 GC 导致 p99 调度抖动 > 1ms，或
- shaper 稳态速率误差 > 1%，或
- 无法达到 0 allocs/op 且每包分配导致抖动不可接受。

### 15.2 D2：Linux TUN + Windows/Wintun —— **维持并扩展**

- Linux 使用 `/dev/net/tun` + `IFF_TUN | IFF_NO_PI`，MVP 单队列；多队列/
  `IFF_VNET_HDR` 在 W-10 后按需开启。
- W-30 起 Windows/amd64 使用 `wintun.dll` 的 ring 会话（单队列、无 GSO），
  包边界按“一次调用一个三层 IP 包”对齐；macOS/TAP 仍不在范围内。
- 跨平台抽象只保留 `tunio.Device` 接口；平台实现分别位于 `open_linux.go`
  和 `open_windows.go`，engine/flowset 不感知平台。
- 测试环境若无 `/dev/net/tun`、root 或 Wintun 驱动，走虚拟 Sink/pcap 回放
  和 fake Wintun ring；不因此引入用户态网络栈依赖。

### 15.3 D3：不依赖内核 sch_cake / 独立重写 —— **维持**

- 运行时不加载内核 qdisc，不依赖 netlink、`sch_cake` 模块、conntrack。
- 算法以 `sch_cake.c` 为蓝本重写；**不复制内核代码**，只复制常量、表、
  可公开推导的公式，并保留出处注释。
- 许可证卫生：
  - `net/sched/sch_cake.c` 是 **GPL-2.0 OR BSD-3-Clause** 双许可；本项目选择
    BSD-3-Clause 作为移植逻辑的许可依据，文件头保留 SPDX 与原作者版权。
  - `net/sched/sch_fq_codel.c` 的 SPDX 是 **GPL-2.0-or-later**（`git show
    <tag>:net/sched/sch_fq_codel.c | head -1` 可复核；不是 only）。为避免
    传染，仍不从中复制代码。DRR/流哈希语义以 **RFC 8290**（IETF 文档）和
    公开论文为准，CAKE 特有部分以 BSD-3-Clause 的 `sch_cake.c` 为准。
  - `include/net/codel.h`、`include/net/codel_impl.h` 的版权头是
    **BSD-3-Clause，并允许在保留声明的前提下改用 GPL-2.0**；本项目按
    BSD-3-Clause 使用（注意：这两个文件没有 SPDX 行，需整段保留版权头）。
  - `include/uapi/linux/pkt_sched.h` 是 GPL-2.0 WITH Linux-syscall-note；
    Go 侧只使用其中的常量数值（`TCA_CAKE_*`、枚举），不复制代码，按
    UAPI 例外使用。
  - `wireguard/tun` 是 MIT；适配层保留其版权声明（通过依赖 NOTICE 满足）。
- 项目整体许可证建议：**BSD-3-Clause** 或 MIT（与依赖兼容），由协调者最终定；
  W-02 先放 `LICENSE` 占位并在文件头统一 `SPDX-License-Identifier: BSD-3-Clause`。
  若协调者选择 GPL-2.0，也可行，但会限制下游；不影响技术设计。

### 15.4 TUN 依赖复核：`wireguard/tun` vs 其它 —— **维持 wireguard/tun，但隔离**

| 方案 | 优点 | 缺点 | 结论 |
|---|---|---|---|
| `golang.zx2c4.com/wireguard/tun` | MIT；维护活跃；Linux 原生 TUN；批处理/事件/多队列 API；WireGuard 生产验证 | module graph 较大（含 gvisor/win 依赖，但只编译用到的包）；要求 Go 1.23；API 面向 WireGuard，需薄适配 | **选用** |
| `songgao/water` | API 简单；跨平台 | 维护停滞；无批处理/事件；性能与边界处理弱 | 淘汰 |
| 纯 `x/sys/unix` 自研 | 依赖最少；完全控制 ioctl/epoll | 需要自己处理 TUNSETIFF、非阻塞、多队列、错误恢复；W-10 风险高 | 保留为 fallback；若 wireguard/tun 的 Go 版本/依赖成为阻塞再切换 |
| `xjasonlyu/tun2socks` 等 | 功能多 | 过重，引入不需要的网络栈 | 淘汰 |

**实施要求：**

- Linux 只 import `golang.zx2c4.com/wireguard/tun`，不 import 其 netstack/gvisor
  代码；Windows 直接 import `golang.zx2c4.com/wintun` 并封装其 Windows-only
  API，两者都必须藏在 `internal/tunio.Device` 后。
- 全部 TUN 类型藏在 `internal/tunio.Device` 后；engine 层零依赖。
- `go.mod` 建议 `go 1.23`（wireguard/tun 当前要求 1.23.1）；这与 D1 的
  “Go 1.22+”不冲突，属于工具链下限上调。若协调者坚持 1.22，则退回最小
  `x/sys/unix` 自研适配，工作量 +1~2 天。
- 记录 module 版本并 `go mod tidy`；CI 固定 toolchain。

### 15.5 新增设计取舍（非推翻 D1–D3，供协调者确认/调整）

| ID | 取舍 | 推荐 | 理由 | 影响 |
|---|---|---|---|---|
| D4 | 默认 tin 模式 | `besteffort`（diffserv4 可选） | TUN 端点 DSCP 常不可信；MVP 降低优先级饿死风险；接口/表已完整支持 diffserv | 只需改一个默认值；W-13 可后置 diffserv4 测试 |
| D5 | 默认 flow 模式 | `triple`（hosts+flows） | 与内核 CAKE 默认一致；W-11 明确要求 dual-dsthost 主机对 key | 无 |
| D6 | ECN 默认 | 开 | 与 fq_codel/CAKE 一致；TUN 包可写 | 无 |
| D7 | ACK filter 默认 | `none` | 非 G1 关键路径；W-14 已实现 `filter`/`aggressive` | 默认关闭，误丢风险由单测/集成测试覆盖 |
| D8 | 时间单位 | int64 ns 单调时钟 | 对齐 CAKE ktime；虚拟时钟可精确断言 | 无 |
| D9 | 线程模型 | 单 goroutine 独占 Engine | 无锁、确定性、易审计；bench 可验证 | Runner 需读协程 + channel |
| D10 | 入口过载策略 | channel 满时丢新包并计数 | 防止内核 TUN 队列污染 qdisc；与 buffer limit 语义一致 | 需测背压 |
| D11 | 许可证 | BSD-3-Clause | 兼容 sch_cake 的双许可与 wireguard/tun MIT | 待协调者定 |
| D12 | 默认速率 | unlimited | 与 CAKE 一致；整形必须显式配置 | 无 |

**需要协调者裁决的最小集合：** D4（默认 tin）、D11（许可证）。其余为工程
实现选择，不影响 D1-D3 与验收接口。本文按推荐值继续，W-02 骨架可随时改默认
常量，不影响包边界与接口签名。

---

## 16. W-02 骨架落地清单

W-02 应能在不实现算法的情况下 `go build ./...`、`go test ./...` 通过
（xfail 基线用 `t.Skip` 或断言 `TODO`），并让每个 W-10..W-15 只需填实现：

```
go.mod                          module github.com/medivhc/tun-cake; go 1.23
LICENSE                         SPDX BSD-3-Clause（待 D11 确认）
cmd/tun-cake/main.go            flags -> config -> tunio.Open -> Runner.Run
internal/config/config.go       Config/Default/Validate（§3.2）
internal/clock/clock.go         接口 + SystemClock
internal/clock/virtual.go       VirtualClock/VirtualTimer（测试）
internal/pkt/buffer.go          Buffer/Pool/CanMarkECN/SetCE/Parse 访问器
internal/classify/classify.go   Classifier 接口 + besteffort/parse 骨架
internal/classify/diffserv.go   §12.4 表（W-11 填）
internal/flowset/table.go       Tin/Flow/Table/LookupOrCreate（W-11 填）
internal/flowset/lists.go       侵入式 new/old/decaying 链表
internal/aqm/cobalt.go          Params/Vars/ShouldDrop（W-12 填）
internal/aqm/invsqrt.go         cache + Newton（W-12 填）
internal/drr/selector.go        SelectTin/SelectFlow/Charge（W-13 填）
internal/shaper/rate.go         NewRate/Duration（W-13 填）
internal/shaper/deficit.go      Scheduler/Advance/NextDeadline（W-13 填）
internal/ackfilter/ackfilter.go 接口 + none（W-14 填）
internal/overflow/heap.go       Heap 接口（W-12/W-13 填）
internal/engine/engine.go       Enqueue/Dequeue/NextDeadline（骨架）
internal/engine/runner.go       Reader + select loop（W-15 填）
internal/tunio/tun.go           Device 接口 + wireguard/tun 适配
internal/linkio/sink.go         PacketSink/Discard/Pcap
internal/stats/stats.go         计数器 + Snapshot
internal/trace/trace.go         Observer/Recorder
internal/testgen/profile.go     Profile/Pkt/Generate（W-15 前完成）
scripts/e2e-tun.sh              root/netns 集成脚本
.github/workflows/ci.yml        go test -race, go vet, gofmt
```

W-02 验收自检：

- [ ] 所有包可编译，无 import cycle；
- [ ] 每个接口有 doc comment，标注对应内核函数/本文小节；
- [ ] `VirtualClock` 可用，一个最小 `Enqueue/Dequeue` 空实现测试通过；
- [ ] xfail 测试列表覆盖 §14.4–14.6 的每个 ID（`t.Skip("W-12: AQ-03")`）；
- [ ] CI 跑 `go test ./... -race`；
- [ ] DESIGN.md 中的默认值出现在 `config.Default()`，并有单测锁定。

### 16.1 工作项到本文映射

| W | 内容 | 本文 |
|---|---|---|
| W-10 | TUN open/attach、MTU、最小解析 | §1.2, §3.1, §4, §11 |
| W-11 | 五元组/dual-dsthost、flow→set hash | §4, §5, §12.1, §12.4 |
| W-12 | per-flow Cobalt、ECN、drop | §6, §12.2, §14.4 |
| W-13 | DRR++、deficit、quantum、ns 令牌 | §7, §8, §12.3, §14.5–14.6 |
| W-14 | RTT 自适应、sparse 优先、ACK filter | §9, §7.3, §15.5 D7 |
| W-15 | 端到端合成流量、时序断言 | §14.7–14.8 |

---

## 17. 风险与开放问题

| 风险 | 影响 | 缓解 |
|---|---|---|
| Go timer 抖动导致 p99 pacing 偏差 | 整形精度/延迟 | watchdog 批处理；必要时 timerfd；G1 量化回退条件 §15.1 |
| GC 暂停 | 时延尾部 | 池化、0 allocs/op、单 goroutine；bench 监控 |
| TUN 内核队列与用户态 qdisc 双重排队 | 测量偏差 | 部署文档要求底层 `noqueue`/fq_codel；测试用 pcap 回放隔离 |
| 入口 channel 满 | 丢包/不公平 | 有界丢新包 + 计数；容量可配置；W-15 背压测试 |
| `wireguard/tun` module 版本/Go 版本 | 构建/维护 | 隔离接口；fallback 自研 x/sys/unix；锁定 toolchain |
| DSCP 不可信/优先级滥用 | 饿死低优先级 | MVP 默认 besteffort；diffserv4 需文档与阈值测试 |
| 内核 sch_cake 版本漂移 | 常量/语义偏差 | 固定基线 commit 到 README；常量表与测试向量版本化 |
| 许可证混用 | 合规 | §15.3；只从 BSD-3-Clause 文件移植；GPL-only 代码不复制 |
| ACK filter 复杂且易误丢 | TCP 性能 | 默认关闭；W-14 单独测试；选项保守模式 |
| 多方向多 Engine 的内存 | 资源 | 每方向独立 buffer limit；快照/上限；W-15 预算 |
| 整数/时间回绕 | 错误调度 | uint64 乘法上界检查；虚拟时钟测试极端值；不用 wall clock |

**开放问题（需协调者决定）：**

1. D4 默认 tin：`besteffort`（本文推荐）还是 `diffserv4`（CAKE wiki 默认）？
2. D11 项目许可证：BSD-3-Clause（本文推荐）还是 MIT/GPL-2.0？
3. Go 工具链下限是否接受 1.23（wireguard/tun 当前要求）？
4. W-13 是否包含 diffserv4 tin 优先级实现，还是 G1 仅 besteffort、diffserv4 放阶段 2？
5. 入口过载策略：丢新包（本文推荐）还是阻塞读（依赖内核 TUN 队列）？
6. W-15 的真实 TUN 集成是否在 CI 环境有 root/netns？若无，门禁仅 pcap 回放 +
   本地脚本，如何定义 G1 的“测试全绿”？

---

## 18. 参考

1. Linux `net/sched/sch_cake.c` — https://github.com/torvalds/linux/blob/master/net/sched/sch_cake.c
2. Linux `net/sched/sch_fq_codel.c` — https://github.com/torvalds/linux/blob/master/net/sched/sch_fq_codel.c
3. Linux `include/net/codel.h`, `include/net/codel_impl.h`
4. RFC 8289, *Controlled Delay Active Queue Management*.
5. RFC 8290, *The Flow Queue CoDel Packet Scheduler and Active Queue Management Algorithm*.
6. Nichols & Jacobson, *Controlling Queue Delay*, ACM Queue, 2012.
7. CAKE Technical Information — https://www.bufferbloat.net/projects/codel/wiki/CakeTechnical/
8. RFC 4594 / RFC 8622（Diffserv 类别与优先级背景）
9. wireguard-go `tun` package（MIT）— https://github.com/WireGuard/wireguard-go/tree/master/tun
10. `medivhc/tun-cake` issue #1（本任务验收标准）
