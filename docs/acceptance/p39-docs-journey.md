# P39 用户旅程 README 改版验收

- 分支：`p39-docs-journey`（基线 `origin/main@cd6e048`，含 P38 Windows/Android 冒烟）
- 日期：2026-12-13
- 环境：Linux 5.15 x86_64；Go 1.23.1；Python 3（验收脚本）
- 结论：**通过**。README 按安装 → 首次运行 → 核心场景 → Win/Android/macOS
  接入 → 故障排查重排，并为四个核心场景补了可运行配置；文档链接、平台矩阵、
  trace 事件和 release-notes 契约保持通过。未改 daemon/CLI/配置 schema。

## 1. 目标

协调者派单：以用户旅程为主线重排 README，并为每个核心场景补示例。约束是
不直接改 `main`、不引入新依赖，且不能破坏仓库现有的文档/平台/trace 契约。

## 2. 改动

| 文件 | 改动 |
| --- | --- |
| `README.md` | 重排为 7 节：安装、首次运行、核心场景与示例、平台接入、故障排查、长稳/发布、文档地图 |
| `README.md` | 每个核心场景给出可直接复制的启动、验证和调参命令 |
| `examples/edge-100mbit.json` | 100 Mbit 出口整形：`rate_bits=95M`、`diffserv4`、`overhead=-14`、`mpu=64` |
| `examples/low-latency-voice.json` | 语音/视频低时延：`target=2ms`、`interval=50ms`、小队列 |
| `examples/bufferbloat-aqm-only.json` | 纯 AQM：`rate_bits=0`、`besteffort`、`ecn=true` |
| `examples/fair-share-hosts.json` | 多主机公平：`flow_mode=hosts` |
| `examples/README.md` | 场景索引、启动/验证命令、观测方式 |
| `scripts/release.sh` | 发布包加入 `examples/`，避免包内 README 的场景链接失效 |
| `scripts/release-checklist.sh` | tarball 必检项加入 `examples/README.md` 与四个配置 |
| `scripts/smoke-windows-build.sh` | Windows zip 必检项加入示例目录 |
| `CHANGELOG.md` | Unreleased / Changed 记录 P39，声明无行为变化 |

README 新增/调整的主要锚点：

| 锚点 | 内容 |
| --- | --- |
| `#install` | 预编译包、源码构建、Linux 前提、平台矩阵 |
| `#first-run` | 配置校验、脚本验收、手工 TUN、JSON 启动、停止清理 |
| `#scenarios` | 出口整形、语音优先、bufferbloat、多主机公平、观测/trace |
| `#platforms` | Windows/Wintun、Android VpnService、macOS 打包 |
| `#troubleshooting` | 症状 → 检查 → 手册的排查表 |
| `#release` | soak、RUNBOOK 演练、发布检查、打包与版本 |
| `#docs-map` | 按目标索引全部手册 |
| `#tracing` | 保留旧文档对 README trace 章节的 inbound link |

## 3. 验证

```text
$ PATH=/usr/local/go/bin:$PATH go test -count=1 ./...
ok   ...（24 个包全部通过）

$ PATH=/usr/local/go/bin:$PATH go test ./tests/contract -count=1
ok   github.com/medivhc/tun-cake/tests/contract

$ PATH=/usr/local/go/bin:$PATH go vet ./...
$ test -z "$(gofmt -l .)"
vet/gofmt OK

$ bash -n scripts/release.sh scripts/release-checklist.sh scripts/smoke-windows-build.sh
bash -n OK

$ for f in examples/*.json; do ./bin/tun-cake -config "$f"; done
4 个配置均通过启动前校验

$ TARGETS=linux/amd64 ANDROID=0 OUT=/tmp/opencode/tun-cake-dist scripts/release.sh
release:   host smoke: tun-cake -version = 0.2.1
release:   3846425 bytes
tarball 内存在 examples/{README.md,edge-100mbit.json,low-latency-voice.json,
bufferbloat-aqm-only.json,fair-share-hosts.json}

$ CHECKLIST_OUT=/tmp/opencode/tun-cake-checklist.md scripts/release-checklist.sh
PASS: release checklist completed
（git-state 为 WARN：工作区尚未提交，符合改版分支预期）
```

契约测试覆盖：相对链接与 `#fragment`、平台矩阵、trace 事件词表、release
notes 链接、Windows/Android 资产。README 的平台矩阵行、trace 事件表和
`release-notes/0.2.1.md` 链接均未改动语义。

## 4. 兼容性

- 未修改 `cmd/`、`internal/`、`mobile/` 或任何运行时行为。
- 未修改配置 schema；四个示例都用现有键，且通过 `-config` 校验。
- 发布包新增 `examples/`，旧文件路径和产物命名不变。
- 旧文档指向 README 的 `#tracing` 锚点继续有效。
