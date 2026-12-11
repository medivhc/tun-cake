# 配置文件、日志与指标（运维）

本文覆盖 p3 的产品化能力：JSON 配置文件、结构化日志和 Prometheus/HTTP
指标端点。算法与 CLI 参数语义见 [parameters.md](parameters.md) 和
[cli.md](cli.md)。

## 1. 配置优先级

```
内置默认值  <  JSON 配置文件  <  显式命令行开关
```

启动时先扫描 `-config`，把文件值作为 flag 默认值，因此**只有显式写出的
CLI 开关**会覆盖文件。常用形式：

```bash
sudo ./tun-cake -run -config /etc/tun-cake/config.json
sudo ./tun-cake -run -config /etc/tun-cake/config.json -rate 200000000
```

- `-config` 也可写成 `--config`、`-config=path`。
- 文件不存在、JSON 语法错误、未知键、类型/枚举/duration 非法都会**启动失败**，
  不会静默回退到默认值。
- 文件里未出现的键保留内置默认值。
- 文件可以配置一些尚未暴露为 CLI 开关的字段（`overhead`、`mpu`、
  `atm_mode`、`memory_limit`、`batch_size`、`ingress_queue`、`fwmark`、
  `priority`）。

示例文件：[`configs/tun-cake.example.json`](../../configs/tun-cake.example.json)。

## 2. 键与类型

| JSON 键 | 类型 | 对应 `Config` 字段 | 单位/取值 |
|---|---|---|---|
| `tun` | string | `TunName` | 接口名；空=默认名 |
| `mtu` | int | `MTU` | 字节；0=从设备读取 |
| `rate_bits` | uint | `RateBits` | bit/s；0=不限速 |
| `flow_mode` | string | `FlowMode` | `none\|src\|dst\|hosts\|flows\|dual-src\|dual-dst\|triple` |
| `tin_mode` | string | `TinMode` | `besteffort\|diffserv3\|diffserv4\|diffserv8\|precedence` |
| `interval` | duration | `Interval` | 默认 `100ms` |
| `rtt` | duration | `Interval` | `interval` 的别名；**不要在同一文件同时写两者**（map 遍历顺序不确定） |
| `target` | duration | `Target` | 默认 `5ms` |
| `ecn` | bool | `ECN` | 默认 `true` |
| `wash` | bool | `Wash` | 默认 `false` |
| `fwmark` | uint | `FwMark` | 默认 `0` |
| `priority` | uint | `Priority` | 默认 `0` |
| `overhead` | int | `Overhead` | 有符号字节；默认 `0` |
| `mpu` | uint | `MPU` | 字节；默认 `0` |
| `atm_mode` | string | `ATMMode` | `none\|atm\|ptm` |
| `ack_filter` | string | `ACKFilter` | `none\|filter\|aggressive` |
| `memory_limit` | uint | `MemoryLimit` | 字节；0=自动 |
| `limit` | int | `Limit` | 包数；默认 `10240` |
| `batch_size` | int | `BatchSize` | 包；默认 `64` |
| `ingress_queue` | int | `IngressQueue` | 包；默认 `1024` |
| `seed` | uint | `Seed` | `0`=哈希随机、BLUE PRNG 回退为 `1`；测试建议固定 |
| `stats_interval` | duration | `StatsInterval` | 默认 `1s`；`0` 时 Runner 回退为 `1s` |
| `conn_timeout` | duration | `ConnTimeout` | 默认 `30s`；0=不保留空闲连接 |

duration 接受 Go 字符串（`"120ms"`、`"1s"`、`"1m"`）或整数纳秒。为避免
歧义，生产配置推荐始终使用带单位的字符串。`rtt` 只是 `interval` 的别名；
同一个文件里同时出现两者时，最终值取决于 JSON map 的遍历顺序，因此不要
这样写。

## 3. 最小示例

```json
{
  "tun": "cake0",
  "rate_bits": 200000000,
  "flow_mode": "triple",
  "tin_mode": "diffserv4",
  "interval": "100ms",
  "target": "5ms",
  "overhead": -14,
  "mpu": 64,
  "stats_interval": "1s",
  "conn_timeout": "30s"
}
```

只验证配置、不挂 TUN：

```bash
./tun-cake -config /etc/tun-cake/config.json
```

输出会打印最终生效的 `Config`、内部 B/s 速率、控制 socket 和指标监听地址；
确认无误后在命令后追加 `-run`。

## 4. 运维建议

- 把配置放在只读位置（`/etc/tun-cake/config.json`），由 systemd 或配置管理
  下发；进程本身不会改写文件。
- 变更后先跑一次不带 `-run` 的校验，再重启服务。当前版本**不支持热更新**。
- 命令行只用于一次性覆盖（例如临时改 `-rate`），避免配置漂移。
- `seed` 固定可复现测试；生产保持 `0`。
- `stats_interval` 决定 `status`/`flows`/指标的新鲜度；调小会增加快照复制
  开销，不建议低于 `200ms`。

按场景（100 Mbit 边缘、1 Gbit 骨干、纯 AQM、低时延、实验复现）的完整
JSON 样例与字段全集见 [../RUNBOOK.md](../RUNBOOK.md) 第 4 节。
