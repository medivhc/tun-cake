# tun-cake 场景示例

这里是可以直接运行的 JSON 配置样例，配合
[README 的核心场景](../README.md#scenarios) 使用。所有路径都相对仓库根目录。

| 场景 | 配置 | 关键开关 | 推荐验证 |
|---|---|---|---|
| 100 Mbit 出口整形 | [`edge-100mbit.json`](edge-100mbit.json) | `rate_bits=95M`、`diffserv4`、`overhead=-14`、`mpu=64` | `scripts/e2e-tun.sh shape` |
| 语音/视频低时延 | [`low-latency-voice.json`](low-latency-voice.json) | `target=2ms`、`interval=50ms`、`diffserv4`、小队列 | `scripts/user-acceptance.sh call` |
| 纯 AQM 抑制 bufferbloat | [`bufferbloat-aqm-only.json`](bufferbloat-aqm-only.json) | `rate_bits=0`、`besteffort`、`ecn=true` | `scripts/user-acceptance.sh bloat` |
| 多主机公平 | [`fair-share-hosts.json`](fair-share-hosts.json) | `flow_mode=hosts`、`rate_bits=450M` | `scripts/user-acceptance.sh fair` |

先校验配置，不打开设备：

```bash
./bin/tun-cake -config examples/edge-100mbit.json
```

输出应包含 `config loaded` 和一行最终 `tun-cake configuration:`；任何未知键、
类型、枚举或 duration 错误都会直接退出，不会静默回退默认值。

## 1. 出口整形

```bash
sudo ./bin/tun-cake -run -config examples/edge-100mbit.json \
  -socket /run/tun-cake.sock -metrics-listen 127.0.0.1:9090

./bin/tun-cake status -socket /run/tun-cake.sock
curl -fsS 127.0.0.1:9090/metrics | \
  grep -E 'tun_cake_(packets_total|drops_total|tin_backlog_bytes)'
```

- `rate_bits` 取实测上行的约 95%，不要超过真实链路速率。
- `overhead=-14` / `mpu=64` 是 TUN/以太网计费的常见起点；按实际封装校准。
- 发布级断言用 `sudo TUNCAKE_BIN=$PWD/bin/tun-cake scripts/e2e-tun.sh shape`。

## 2. 语音/视频优先

```bash
sudo ./bin/tun-cake -run -config examples/low-latency-voice.json \
  -socket /run/tun-cake.sock -metrics-listen 127.0.0.1:9090

sudo TUNCAKE_BIN=$PWD/bin/tun-cake scripts/user-acceptance.sh call
./bin/tun-cake status -socket /run/tun-cake.sock
```

- `diffserv4` 把 DSCP EF 映射到 Voice tin；没有真实语音流时可用 EF 标记的
  `ping -Q 0xB8` 做冒烟。
- 上游 DSCP 不可信时保持 `besteffort` 或加 `-wash`。
- `target=2ms` / `interval=50ms` 更激进；确认业务能接受 ECN 标记或丢弃。

## 3. 纯 AQM（不限速）

```bash
sudo ./bin/tun-cake -run -config examples/bufferbloat-aqm-only.json \
  -socket /run/tun-cake.sock -metrics-listen 127.0.0.1:9090

sudo TUNCAKE_BIN=$PWD/bin/tun-cake scripts/user-acceptance.sh bloat
curl -fsS 127.0.0.1:9090/metrics | \
  grep -E 'tun_cake_(drops_total|drop_reasons_total|tin_avg_delay_seconds|tin_backlog_bytes)'
```

- `rate_bits=0` 不做令牌整形，只保留 Cobalt/DRR。
- 此时不能用 `backlog/rate` 估算时延；看每 tin 的 `avg`/`peak` sojourn。
- `buffer` 是撞到包数/字节预算，`ingress` 是入口 channel 满，二者都不应被
  误读成 AQM 的 `blue` 丢弃。

## 4. 多主机公平

```bash
sudo ./bin/tun-cake -run -config examples/fair-share-hosts.json \
  -socket /run/tun-cake.sock -metrics-listen 127.0.0.1:9090

sudo TUNCAKE_BIN=$PWD/bin/tun-cake scripts/user-acceptance.sh fair
./bin/tun-cake flows -socket /run/tun-cake.sock -active -sort backlog -limit 20
```

- `flow_mode=hosts` 把主机纳入哈希；多个五元组可能共享同一个 hash，`FLOW`
  列只作描述，精确过滤用 `-hash`。
- 需要按连接公平而不是按主机公平时，把 `flow_mode` 改成 `triple`。
- 只有进入同一个 TUN 的主机流量才能被这台 qdisc 看到；跨接口转发需要外围
  转发组件。

## 5. 通用观测

所有场景都可以叠加：

```bash
sudo ./bin/tun-cake -run -config examples/edge-100mbit.json \
  -metrics-listen 127.0.0.1:9090 \
  -export-json /var/lib/tun-cake/runtime.jsonl -export-interval 5s \
  -trace-dir ./out -trace-level info
```

```bash
./bin/tun-cake flows -active -sort qlen -limit 20
curl -fsS 127.0.0.1:9090/healthz
/tmp/tracekit stats --dir ./out --by event --top 10
```

配置键全集见 [`../configs/tun-cake.example.json`](../configs/tun-cake.example.json)
和 [`../docs/manual/configuration.md`](../docs/manual/configuration.md)；指标
语义见 [`../docs/manual/observability.md`](../docs/manual/observability.md)；
排障决策树见 [`../docs/RUNBOOK.md`](../docs/RUNBOOK.md)。
