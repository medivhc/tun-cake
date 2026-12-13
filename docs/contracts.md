# 核心模块 API 契约与错误语义

> 更新：2026-12-13 · 分支 `p60-contract-api`
> 适用代码：`internal/config`、`internal/pkt`、`internal/classify`、
> `internal/engine`、`internal/flowset`、`internal/drr`、`internal/shaper`、
> `internal/aqm`、`internal/session`、`internal/tunio`、`internal/linkio`、
> `internal/control`、`internal/runtimeexport`
> 固定用例：[`tests/contract/api_error_semantics_test.go`](../tests/contract/api_error_semantics_test.go)、
> [`tests/contract/tunio_fd_error_contract_test.go`](../tests/contract/tunio_fd_error_contract_test.go)

本文档回答三个问题：**哪些 API 是契约、失败时返回什么、调用方应该怎么判断
错误。** 它不重复用户手册里的配置项和指标说明，只记录核心包之间的 Go API
边界，以及这些边界上已经写进契约测试的错误语义。

## 1. 稳定性与判断规则

`internal/*` 不是对外 Go SDK；模块内可以重构，但下面这些边界一旦被 CLI、
移动端、脚本或并行迭代依赖，就按**兼容性契约**处理：

| 边界 | 稳定性 | 说明 |
|---|---|---|
| 配置 JSON 键、枚举名、CLI flag | 高 | 见 [`manual/configuration.md`](manual/configuration.md)、[`manual/cli.md`](manual/cli.md) |
| 控制 socket 的 JSON 请求/响应 | 高 | 见 [`manual/cli.md`](manual/cli.md) §`status`/`flows` |
| `/metrics` 指标名与标签 | 高 | 见 [`manual/observability.md`](manual/observability.md) |
| tracekit 事件名与字段 | 高 | 见 [`manual/observability.md`](manual/observability.md) §4 |
| `internal/*` 导出函数/类型 | 中 | 改签名或错误语义必须同步本文与契约测试 |
| 未导出实现细节 | 低 | 可自由重构 |

错误判断规则：

1. **哨兵错误用 `errors.Is`**，不要比较字符串，也不要用 `err ==` 之外的
   假设。需要附加上下文时用 `fmt.Errorf("...: %w", ErrX)` 包装。
2. **配置校验错误是文本契约**：统一以 `config:` 开头，并包含字段名和原因；
   错误文案变化视为不兼容变更。
3. **构造函数出错时不得返回可用的半成品**：要么 `(nil, err)`，要么对象
   完整可用。
4. **nil receiver 只在文档明确处安全**；本文列出的 nil 行为都有契约测试。
5. **Buffer 所有权随成功入队转移**；错误或未入队时调用方仍拥有并负责回收。

## 2. 错误分类

| 类别 | 例子 | 判断方式 |
|---|---|---|
| 哨兵错误 | `pkt.ErrMalformed`、`tunio.ErrUnsupported`、`tunio.ErrInvalidMTU`、`linkio.ErrNotImplemented` | `errors.Is(err, 哨兵)` |
| 保留的兼容哨兵 | `engine.ErrNotImplemented`、`aqm.ErrNotImplemented` | 仅保留给旧调用方探测，当前正常路径不返回 |
| 标准库错误 | `io.ErrShortBuffer`、`io.ErrShortWrite`、`io.ErrNoProgress`、`fs.ErrNotExist` | `errors.Is` |
| 上下文取消 | `context.Canceled`、`context.DeadlineExceeded` | `errors.Is`；`Run` 原样返回 |
| 配置校验 | `config: MTU must be >= 0`、`config: unknown flow mode "x"` | 字符串前缀 + 字段 token |
| 控制面/运行时 | `control: unknown sort key "x"`、`runtimeexport: empty path` | 前缀 + 文本契约 |

## 3. `config`：配置校验与加载

**公开入口**：`Default()`、`Config.Validate()`、`Config.RateBytes()`、
`Config.String()`、`ParseFlowMode/ParseTinMode/ParseATMMode/ParseACKFilterMode`、
`LoadFile(path)`、`LoadBytes(data)`、`LoadArgs(args)`。

**校验契约**：`Validate` 只检查、不修正；错误以 `config: ` 开头。当前固定
文案（含字段 token）：

| 条件 | 错误文本 |
|---|---|
| `MTU < 0` | `config: MTU must be >= 0` |
| `0 < MTU < 68` | `config: MTU %d is below the IPv4 minimum 68` |
| `0 < RateBits < 8` | `config: rate %d bit/s truncates to 0 B/s; use 0 or >= 8` |
| `Interval <= 0` | `config: interval must be > 0` |
| `Target <= 0` | `config: target must be > 0` |
| `Target > Interval` | `config: target %s exceeds interval %s` |
| 枚举越界 | `config: invalid flow mode %d` 等 |
| `Limit/BatchSize/IngressQueue <= 0` | `config: limit/batch size/ingress queue must be > 0` |
| `StatsInterval/ConnTimeout < 0` | `config: ... must be >= 0` |

`RateBits` 为 `0` 表示不限速；`8 <= RateBits < 512` 合法，但内部按
`shaper.MinRateBytes`（64 B/s）钳制，与内核 `MIN_RATE` 一致。

**解析契约**：`Parse*` 大小写不敏感、接受 CLI 别名；未知名字返回**零值枚举**
和 `config: unknown <kind> mode "<input>"`。零值不是“默认模式”的保证，调用方
必须先检查错误。

**加载契约**：

- `LoadBytes` 先取 `Default()`，空文档（含纯空白）返回默认值。
- 枚举和时长与 CLI 共用同一解析器；时长接受 Go duration 字符串或整数纳秒。
- 未知键返回 `<key>: unknown key (see configs/tun-cake.example.json)`；JSON
  语法错误返回 `parse JSON: ...`；字段错误带 `<key>: ` 前缀。
- **`LoadFile`/`LoadBytes` 不调用 `Validate`**：优先级是“默认值 < 文件 < 显式
  flag”，调用方合并完 CLI 覆盖后统一校验一次。加载成功不等于配置可用。
- `LoadFile` 的 I/O 错误包装为 `config: read <path>: <err>`，`errors.Is` 可
  命中 `fs.ErrNotExist`；文件内错误包装为 `config: <path>: <err>`。

## 4. `pkt`：包解析与缓冲所有权

**哨兵**：`pkt.ErrMalformed`。`Buffer.Parse` 对 nil、空包、长度不一致、未知
IP 版本、非法 IHL、截断 IPv4/IPv6、非法 TCP data offset 一律返回该哨兵，
**不 panic**。失败时 `Info` 保持零值（`Parsed=false`），调用方应按 classify
drop 处理，不能读取半解析的五元组。

解析成功时 `Info.Parsed=true`，并填充版本、协议、地址、端口（仅 TCP/UDP
且非首片）、DSCP/ECN 和可用的 TCP 头信息。IPv6 扩展头和非首片按无端口处理。

**所有权**：`Buffer.Data`/`Len` 由持有者读写；成功 `Engine.Enqueue` 且
`Queued=true` 后所有权转移到队列，错误或 `Queued=false` 时仍归调用方。
`Buffer.Recycle()` 对池化 buffer 归还池，对栈上/测试 buffer 是 no-op。
`Buffer.Bytes()` 只返回 `Data[:Len]`。

## 5. `classify`：分类器

**入口**：`New(cfg)`、`NewWithHasher(cfg, h)`、`NewBestEffort(mode)`、
`Classify(b)`、`TinOrder()`、`TinCount(mode)`、`TinIndex(mode, dscp)`、
`FlowHash(FlowKey)`、`HostTag(addr)`。

`BestEffort.Classify` 先调用 `b.Parse()`，因此畸形包返回的仍是
`pkt.ErrMalformed`；除解析失败外不返回业务错误。DSCP 越界会钳制到最后一个
tin，不做报错。`NewWithHasher` 的 nil hasher 回退到默认 hasher（测试可依赖
这一点，生产不要传 nil）。

## 6. `engine`：数据面核心

**入口**：`New(cfg, clk, observer)`、`Enqueue(b, now)`、`Dequeue(now)`、
`Reconfigure(cfg)`、`Drain()`、`NextDeadline(now)`、`Config()`、
`BufferLimit()`、`Stats()`、`QueueLen()`。

**构造**：`New` 先执行 `cfg.Validate()` 并**原样返回**其错误；nil `Clock`
回退系统时钟，nil `Observer` 回退 no-op。成功时对象完整可用。

**Enqueue 错误语义**：

| 输入 | 返回 | 计数/所有权 |
|---|---|---|
| `b == nil` | `engine: nil buffer`，结果为零值 | 不计 drop；无所有权转移 |
| 畸形包 | `pkt.ErrMalformed`，`Dropped=true` | 全局 drop +1；调用方回收 |
| tin 越界 | `engine: tin %d out of range`，`Dropped=true` | 不变量错误；调用方回收 |
| 无法分配 flow | `engine: no flow`，`Dropped=true` | 不变量错误；调用方回收 |
| 成功入队或被 AQM/限额丢弃 | `nil`，结果描述 `Queued`/`Dropped`/`Reason` | `Queued=true` 时所有权转移 |

**Dequeue**：队列空、未到整形时间或没有可选 flow 时返回 `(nil, nil)`。
当前正常路径**不返回 error**；签名中的 error 保留给未来，调用方仍需检查。

**Reconfigure**：先校验后应用。校验失败时活动配置、派生 buffer limit、AQM
基线和 RTT 估计都保持不变；这是“拒绝即原子”契约。

**Runner**：`Run(ctx)` 在 runner 不完整时返回 `engine: incomplete runner`；
取消时返回 `ctx.Err()`（`context.Canceled`/`DeadlineExceeded`）；source/sink
错误经 `OnError(stage, err)` 上报并按现有策略返回或继续。`TUNSource` 的
nil/空缓冲错误是 `engine: nil TUN source`、`engine: empty packet buffer`；
`TUNSink` 对应 `engine: nil TUN sink`、`engine: nil packet`。

**并发**：`Engine` 及其 flow 表、DRR、AQM 状态只允许一个 goroutine 访问
（生产由 Runner 的引擎 goroutine 持有）。`Stats()` 返回的 collector 使用
原子计数，可在其他 goroutine 读取快照。

`engine.ErrNotImplemented` 是 W-02 时期保留的兼容哨兵，当前正常路径不会返回；
新代码不要用它判断能力。

## 7. `flowset` / `drr` / `shaper` / `aqm`

这些包是引擎内部的无错误数值/调度层：

- `flowset.New(tinCount, cfgs, clk)`：`tinCount <= 0` 归一为 1，超过
  `MaxTins` 截断；`cfgs` 可短于 tin 数，缺失项用零值。`Table.Tin(i)` 越界或
  nil table 返回 nil。
- `drr.SelectTin/SelectFlow`：nil 或空列表返回 `ok=false`；`Charge` 对 nil
  安全；`QuantumFor` 对 nil tin 和越界 load 做钳制。
- `shaper.NewRate(0)` 表示不限速；非零速率低于 `MinRateBytes` 时按 64 B/s
  计算；`Duration` 对不限速或非正长度返回 0。
- `aqm.Params.Configure`：`rateBytes==0` 或 `mtu<=0` 时只写入配置的
  target/interval，不做 MTU 时间推导；其余参数自动收紧但不报错。
  `ShouldDrop` 返回 `(Action, DropReason)` 而不是 error；调用方按
  `ActionDrop`/`ActionMark`/`ActionPass` 分支。
- `aqm.ErrNotImplemented` 同样是保留哨兵，当前不返回。

## 8. `session`：设备代际与重连

**入口**：`New(Options)`、`(*Supervisor).Run(ctx)`、`Rebuild()`、
`Disconnect()`、`Config()`、`String()`。

| 情况 | 结果 |
|---|---|
| `Open == nil` | `session: nil device factory` |
| 配置非法 | 原样返回 `Config.Validate()` 的错误 |
| nil `Clock`/`Observer` | 使用系统时钟 / no-op，不报错 |
| `BackoffMin/Max <= 0` | 使用默认 100 ms / 5 s；`max < min` 时提升为 min |
| `(*Supervisor)(nil).Run` | `session: nil supervisor` |
| `ctx` 取消 | 关闭当前设备并返回 `ctx.Err()` |
| 设备打开失败 | 经 `OnError("device.open", err)` 上报，按退避重试；不终止 Run |
| `engine.New` 失败 | 关闭设备并返回该错误（配置错误不重试） |

`Config().MTU` 在传入 0 时可能由首个设备的 `MTU()` 回填。`Rebuild()` 递增
代际并触发重新打开；`Disconnect()` 关闭当前设备。二者可从其他 goroutine
调用，`Run` 本身只应启动一次。

## 9. `tunio`：TUN 设备适配

**哨兵**：`tunio.ErrUnsupported`、`tunio.ErrInvalidMTU`。

**通用设备契约**：每次 `Read`/`Write` 恰好一个 layer-3 IPv4/IPv6 包；平台
packet-info/vnet 头由后端剥离。`Close` 必须幂等；关闭应能解除阻塞中的
`Read`。`MaxPacketSize=65535`，`DefaultName="tun-cake0"`。

**`Open`**：平台不支持时返回 `ErrUnsupported`；参数错误/驱动错误带
`tunio:` 前缀。Windows 在加载 Wintun 驱动前先校验适配器名。

**`OpenFD`**（Linux/Android）：

| 情况 | 错误 |
|---|---|
| `fd < 0` | `tunio: invalid file descriptor %d` |
| `MultiQueue` | `ErrUnsupported`（包装后可用 `errors.Is` 命中） |
| `0 < MTU < 68` | `ErrInvalidMTU`（包装后可用 `errors.Is` 命中） |
| `dup` 失败（如已关闭 fd） | `tunio: dup fd %d: <err>`，`errors.Is` 可命中 `EBADF` |
| `SetNonblock` 失败 | `tunio: set non-blocking fd %d: <err>` |

`OpenFD` 只接管 `dup` 出来的副本，调用方仍拥有并必须关闭原 fd。`MTU=0`
回退 1500；`Name` 为空回退 `DefaultName`。`Read` 缓冲区小于 MTU 返回
`io.ErrShortBuffer`，不消费包；写入短写返回 `io.ErrShortWrite`；零字节读
计为 `io.ErrNoProgress`。

## 10. `linkio`：包 sink

**哨兵**：`linkio.ErrNotImplemented`。

`Discard` 是零值可用的测试 sink；`TUNSink` 在没有 `Device` 时返回
`ErrNotImplemented`，底层写错误原样返回，短写返回 `io.ErrShortWrite`。
`UDPTunnel`/`RAW` 仍是占位实现，`WritePacket` 返回 `ErrNotImplemented`，
`Close` 返回 nil。`TUNSink.Close` 对 nil device 是 no-op。

## 11. `control`：控制面

**入口**：`Listen(pub, path)`、`NewPublisher(...)`、`SelectFlows(...)`、
`NewClient(path)`、`Client.Do/Status/Flows`。

- `FlowFilter.Tin` 使用 `AllTins = -1` 表示所有 tin；`Tin < -1` 返回
  `control: invalid tin %d`。
- 未知排序键返回 `control: unknown sort key "<key>" (want tin|qlen|...)`；
  空排序键归一为 `tin`。
- 空结果返回非 nil 的空 `Flows` 切片，JSON 编码为 `[]` 而不是 `null`。
- `Listen(nil, path)` → `control: nil publisher`；空路径 →
  `control: empty socket path`；已有非 socket 文件或活跃 daemon 时拒绝启动。
- `Client.Do` 的连接错误包装为
  `control: connect <path>: <err> (is \`tun-cake -run\` active?)`；
  发送/读取错误分别带 `send request`/`read response`；`OK=false` 时返回
  `control: <server error>`。`Status()`/`Flows()` 缺少 payload 时返回
  `control: ... response missing payload`。

控制协议是**一行 JSON 请求 + 一行 JSON 响应**；新增字段必须保持旧客户端可
解析，删除/重命名字段属于不兼容变更。

## 12. `runtimeexport`：运行时 JSONL 导出

**入口**：`Open(Options)`、`(*Writer).Write(snapshot)`、`Dropped()`、`Close()`。

| 情况 | 结果 |
|---|---|
| `Path == ""` | `runtimeexport: empty path` |
| `Interval < 0` | `runtimeexport: interval must be >= 0` |
| `Queue <= 0` | 使用默认队列深度（8） |
| 目录创建/文件打开失败 | `runtimeexport: create directory: <err>` / `runtimeexport: open <path>: <err>` |
| 队列满或写盘已失败 | `Write` 返回 false，丢弃计数 +1；不阻塞引擎 |
| `Close` | 排空队列、关闭文件、返回首个写/关闭错误；可重复调用 |

`Writer` 的 nil receiver 对 `Write`/`Dropped`/`Close` 安全；记录 schema、
`sequence` 和重置标记见 [`manual/observability.md`](manual/observability.md)。

## 13. 契约测试索引

| 测试 | 固定内容 |
|---|---|
| [`api_error_semantics_test.go`](../tests/contract/api_error_semantics_test.go) | 本文的 config/pkt/engine/session/linkio/control/runtimeexport 错误语义，以及文档 token 覆盖 |
| [`tunio_fd_error_contract_test.go`](../tests/contract/tunio_fd_error_contract_test.go) | `OpenFD` 哨兵、fd 所有权、`EBADF` 包装、MTU/短缓冲边界 |
| [`config_contract_test.go`](../tests/contract/config_contract_test.go) | 默认值、枚举、`Validate` 边界、文件加载 |
| [`engine_contract_test.go`](../tests/contract/engine_contract_test.go) | 包路径、FIFO、整形、`Reconfigure`、trace 顺序 |
| [`tun_fd_contract_test.go`](../tests/contract/tun_fd_contract_test.go) | Android fd 读/写/短缓冲/dup/Close 幂等 |
| [`session_contract_test.go`](../tests/contract/session_contract_test.go) | 设备代际、重建、注入工厂、取消 |
| [`cli_contract_test.go`](../tests/contract/cli_contract_test.go) | 真实二进制的退出码与错误措辞 |
| [`acceptance_board_contract_test.go`](../tests/contract/acceptance_board_contract_test.go) | 验收状态词与平台看板 |

## 14. 变更流程

1. 先改契约测试，再改实现；测试和本文档在同一次提交里更新。
2. 新增错误时：能跨包判断的用哨兵 + `%w` 包装，纯输入校验用 `pkg:` 前缀
   文本；不要既返回哨兵又要求调用方匹配文案。
3. 修改已有错误文案、哨兵类型或 nil 行为，按不兼容变更处理，需要更新
   `CHANGELOG.md`、本文件和相关手册。
4. 运行 `go test ./tests/contract -count=1`；平台相关用例同时在
   `GOOS=windows` / `GOOS=android` 下编译。
