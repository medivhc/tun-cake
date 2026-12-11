# CLI 用法（骨架）

入口：`cmd/tun-cake`。当前只有一个命令 `tun-cake`，没有子命令；参数采用 Go
标准库 `flag` 语法。

```sh
tun-cake [flags]
```

- `-flag=value` 与 `-flag value` 等价；布尔开关用 `-ecn=false` 关闭。
- 不加 `-run` 时**只打印配置**，不打开设备，适合校验参数。
- 加 `-run` 才进入 TUN 数据面。

## 1. 参数速查

| 开关 | 类型 | 默认 | 作用 |
|---|---|---|---|
| `-tun` | string | `tun-cake0` | TUN 接口名 |
| `-mtu` | int | `0` | MTU；0 表示从设备读取 |
| `-rate` | uint64 | `0` | 整形速率，单位 **bit/s**；0=不限速 |
| `-interval` | duration | `100ms` | Cobalt 控制律窗口 |
| `-target` | duration | `5ms` | 允许的持续 sojourn |
| `-ecn` | bool | `true` | 对 ECN 可用包标记而非丢弃 |
| `-wash` | bool | `false` | 入队时清零 DSCP（保留 ECN） |
| `-limit` | int | `10240` | 包数硬上限 |
| `-seed` | uint64 | `0` | hash/BLUE 随机种子；0=随机 |
| `-run` | bool | `false` | 打开 TUN 并启动数据面 |
| `-flow` | enum | `triple` | 流隔离模式，见下 |
| `-tin` | enum | `besteffort` | Diffserv tin 布局，见下 |
| `-ack-filter` | enum | `none` | ACK 过滤：`none\|filter\|aggressive` |

`-flow` 取值：`none`、`src`、`dst`、`hosts`、`flows`、`dual-src`、`dual-dst`、
`triple`（另接受 `srcip`/`dstip`/`src-host`/`dst-host`/`dualsrc`/`dualdst`）。

`-tin` 取值：`besteffort`（别名 `be`）、`diffserv3`、`diffserv4`、
`diffserv8`、`precedence`。

> `-rate` **只接受整数 bit/s**，不接受 `100mbit` 这类字符串；内部按
> `RateBits/8` 转为 B/s（与 iproute2 `tc` 一致）。`1..7 bit/s` 会被拒绝。
> 小于 512 bit/s 的值由 shaper 钳制到 64 B/s（内核 `MIN_RATE`）。

## 2. 三种典型调用

### 2.1 只校验配置（不碰设备）

```sh
tun-cake -rate 100000000 -flow triple -tin besteffort -ecn=true
```

输出示例：

```
tun-cake configuration: tun=tun-cake0 mtu=0 rate=100000000bit/s flow=triple tin=besteffort interval=100ms target=5ms ecn=true wash=false fwmark=0x0 priority=0 overhead=0 mpu=0 atm=none ackfilter=none memlimit=0 limit=10240 batch=64 ingress_queue=1024 seed=0 stats_interval=1s
internal rate: 12500000 B/s (MIN_RATE clamped at 64 B/s)
```

### 2.2 启动整形数据面

```sh
sudo tun-cake -run \
  -tun tun-cake0 \
  -rate 100000000 \
  -flow triple \
  -tin besteffort \
  -interval 100ms \
  -target 5ms \
  -limit 10240 \
  -seed 12345
```

### 2.3 只做 AQM/DRR，不限速

```sh
sudo tun-cake -run -tun tun-cake0 -rate 0 -ecn=true
```

## 3. 行为与退出语义

| 场景 | 行为 | 退出码 |
|---|---|---|
| 参数语法错误 | `flag` 打印 usage | 2 |
| `config.Validate()` 失败 | stderr：`tun-cake: <原因>` | 1 |
| TUN 打开失败 | stderr：`tun-cake: open TUN: ...` | 1 |
| Engine 构造失败 | stderr：`tun-cake: engine: ...` | 1 |
| 运行期 Reader/Sink 错误 | stderr：`tun-cake: run: ...` | 1 |
| `SIGINT` / `SIGTERM` | 关闭设备，结束读协程 | 0 |
| `-run` 之外的正常配置打印 | 打印后结束 | 0 |

信号处理：`main` 注册 `SIGINT`/`SIGTERM`，收到后关闭 TUN 设备以解除
阻塞 `Read`；`Runner` 在 `ctx.Done()` 后归还缓冲并退出。

## 4. 与环境/路由的配合

CLI 只负责 qdisc 进程，不负责：

- 创建 TUN（用 `ip tuntap add` 或 systemd-networkd）；
- 配置 IP/路由（用 `ip addr` / `ip route`）；
- 底层接口的 qdisc（应保持 `noqueue`/`fq_codel`）。

完整步骤见 [deployment.md](deployment.md)。

## 5. 尚未暴露的配置

`internal/config.Config` 中以下字段已有定义，但**没有对应 CLI 开关**，目前只能
在代码中设置（或在后续版本增加配置文件）：

`fwmark`、`priority`、`overhead`、`mpu`、`atm`、`memlimit`、`batch`、
`ingress_queue`、`stats_interval`。

字段含义见 [parameters.md](parameters.md)。

## 6. 性能脚手架

基准命令位于 `bench/cmd/tun-cake-bench`，与主程序分开构建：

```sh
go run ./bench/cmd/tun-cake-bench -n 100000 -flows 100 -size 1500
```

用法与基线数字见 [../benchmark.md](../benchmark.md)。
