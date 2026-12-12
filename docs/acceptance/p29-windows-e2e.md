# Windows / Wintun E2E 关键路径验收（P29 / issue #10）

> 日期：2026-12-13 · 分支 `p29-windows-e2e` · 基线 `f4da1b6`（`origin/main`）
> 关联：[Issue #10 W-30 Windows 支持：wintun 数据面](https://github.com/medivhc/tun-cake/issues/10)
>
> 目标：复核 Windows/Wintun 数据面关键路径，补 1–2 个**离线可执行**的
> 契约/E2E 用例，并固化证据。本文记录本轮实际执行的部分，以及仍必须在
> 真实 Windows 上完成的人工冒烟。

## 1. 范围与结论

| 关键路径 | 代码位置 | 本轮检查 | 结论 |
|---|---|---|---|
| 包边界适配（每 Read/Write 恰好一个 L3 包） | `internal/tunio/wintun.go` | fake ring 下读/写、短缓冲、满环、超长包 | PASS |
| 驱动打开与会话生命周期 | `internal/tunio/open_windows.go` | 名称/MTU/multi-queue 前置校验、`StartSession` 失败回收 adapter、`Close` 唤醒阻塞读 | PASS（编译级 + 逻辑复核） |
| Windows 状态码映射 | `nativeWintunSession` | `ERROR_NO_MORE_ITEMS→ring empty`、`ERROR_BUFFER_OVERFLOW→ring full`、`ERROR_HANDLE_EOF→os.ErrClosed` | PASS（逻辑复核） |
| 帧统计 | `internal/tunio/stats.go` + `wintunDevice.FrameStats` | 完整包与 short-buffer/满环/驱动错误分开计数 | PASS（既有单测 + 新 burst 计数） |
| 引擎包边界 | `internal/engine/tun.go` | 无 IFF_NO_PI、无 GSO/vnet 头；短缓冲映射 `io.ErrShortBuffer` | PASS |
| 单调时钟 | `internal/clock/system_windows.go` | QPC→ns 映射、`VirtualClock` 平台一致 | PASS（既有单测） |
| 真实 Wintun 冒烟 | `scripts/e2e-windows.ps1` | 指标解析与 `/metrics` 文本口径是否一致 | **发现并修复 1 个脚本缺陷** |

结论：数据面与交叉编译 **PASS**；真实适配器上的包转发仍记为 **BLOCKED**，
因为本轮执行环境是 Linux，没有 Windows 主机、`wintun.dll` 或管理员权限。
仓库不会把主机侧结果写成真机 PASS。

## 2. 新增的离线用例

### 2.1 `TestWintunBurstLoopPreservesPackets`（`internal/tunio`）

离线 E2E：把 64 个交替的 IPv4/IPv6 包放进 fake receive ring，逐个经过
`Device.Read` → `Device.Write`，再断言：

- 每次 Read 的字节与入环字节**完全一致**（没有添加/移除 packet-info 或
  vnet 头）；
- send ring 中 64 个包的顺序和内容逐字节一致；
- `FrameStats` 的 rx/tx 包数与字节数精确等于突发总量。

它不需要 `wintun.dll`，也不创建真实适配器，因此可在 Linux CI 和
`windows-latest` 的普通 `go test` 中执行。

### 2.2 `TestWindowsSmokeMetricContract`（`tests/contract`）

离线契约：从 `scripts/e2e-windows.ps1` 中提取它实际使用的
`[regex]::Match($metrics, ...)` 模式，再用真实 `control.NewHTTPHandler`
渲染 `/metrics`（`packets = 200 / 999999 / 1000000 / 1048576`），断言脚本
能匹配并解析出相同数值。

这个用例把「验收脚本」和「daemon 指标文本」绑在一起：任何一边单独改动
（例如把 counter 改成指数格式、或脚本只接受纯数字）都会让契约测试失败。

## 3. 发现并修复的问题

**Windows 冒烟脚本无法解析大计数的指标值。**

- 现象：`internal/control` 用 `strconv.FormatFloat(v, 'g', -1, 64)` 输出
  Prometheus 值。计数达到 `1e6` 时文本是 `tun_cake_packets_total 1e+06`，
  而脚本原来只匹配 `(\d+)`，会误报
  `tun_cake_packets_total missing from /metrics`。
- 影响：长时间运行或 `-PacketCount` 较大时，真实 Wintun 冒烟会假失败，
  让操作者误判数据面故障。
- 修复：脚本改为匹配 `(\S+)`，用
  `[double]::TryParse(..., InvariantCulture)` 解析，再与 `$PacketCount`
  比较；非法值给出单独错误。
- 回归保护：`TestWindowsSmokeMetricContract` 在旧模式（`(\d+)`）下对
  `1e+06` 必然失败，已人工验证；换回修复后的模式后通过。

修复仅涉及 Windows 验收脚本，不改变数据面或指标格式。

## 4. 执行环境

| 项 | 值 |
|---|---|
| 主机 | Linux x86_64 开发容器（非 Windows） |
| Go | `go1.23.1` |
| 模块缓存 | `/home/appen/go/pkg/mod`（离线可用） |
| 交叉编译 | `GOOS=windows GOARCH=amd64 CGO_ENABLED=0` |
| 缺失 | Windows 10/11、管理员权限、`wintun.dll`、真实适配器 |

## 5. 命令与结果

```bash
# 格式/构建/静态检查/全量测试（Linux 主机）
gofmt -l .
go build ./...
go vet ./...
go test -count=1 ./...

# Windows 交叉编译 + 测试可编译性
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go vet ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go test -exec=true ./...
```

| 命令 | 结果 |
|---|---|
| `gofmt -l .` | PASS（无输出） |
| `go build ./...` | PASS |
| `go vet ./...` | PASS |
| `go test -count=1 ./...` | PASS（全部包 ok，含 `internal/tunio`、`tests/contract`） |
| `GOOS=windows ... go build ./...` | PASS |
| `GOOS=windows ... go vet ./...` | PASS |
| `GOOS=windows ... go test -exec=true ./...` | PASS（含 Windows-only 测试编译） |

`-exec=true` 只验证测试二进制能为 windows/amd64 编译，不代表在 Windows
上运行；真实执行由 `windows-latest` CI 与目标机冒烟负责。

## 6. 真实 Windows 冒烟（待目标环境执行）

前置条件与步骤见 [`platform-acceptance.md` §2](platform-acceptance.md#2-windows--wintun-验收)
和 [`docs/PLATFORMS.md` §9.1](../PLATFORMS.md#91-安装)。

```powershell
$env:GOOS = "windows"; $env:GOARCH = "amd64"; $env:CGO_ENABLED = "0"
go build -o bin\tun-cake.exe .\cmd\tun-cake
go test -count=1 -v ./internal/tunio
.\scripts\e2e-windows.ps1 -TunCakeExe .\bin\tun-cake.exe -WintunDll .\wintun.dll
```

### 6.1 Evidence 模板

| 字段 | 值 |
|---|---|
| 设备 | 型号 / CPU / 内存 |
| Windows | 版本（10/11）、build、是否 Hyper-V 虚拟机 |
| 构建 | commit、Go 版本、`go build` 命令 |
| Wintun | `wintun.dll` 版本、架构（amd64） |
| 命令 | `scripts/e2e-windows.ps1` 完整参数 |
| 结果 | PASS/FAIL、`packets=<delivered>/<sent>`、MTU |
| 证据 | daemon stderr、`/metrics` 中 `tun_cake_packets_total` 与 `tun_cake_tun_rx/tx_*`、适配器名称 |
| 清理 | `Get-NetAdapter` 是否仍有 `tun-cake0`（必要时 `-RemoveAdapter`） |
| 备注 | 是否出现满环丢弃（`tun_cake_tun_tx_errors_total`）、是否复现 DLL 缺失错误 |

## 7. 限制与后续

- 本轮没有真实 Windows 主机，因此不宣称 Wintun 包转发真机 PASS；只给出
  主机侧关键路径、交叉编译和脚本契约证据。
- `tests/contract` 的 Windows 用例在 Linux 上同样可读脚本/驱动 HTTP
  handler，不会加载驱动；`internal/tunio/open_windows_test.go` 与
  `tests/contract/tun_windows_contract_test.go` 在 `GOOS=windows` 下编译，
  由 `windows-latest` job 真正运行。
- 控制面默认使用 Unix domain socket；Windows 需要 10 1803+，或在不需要
  `status/flows` 时用 `-socket ""` 关闭（冒烟脚本即如此）。
- 若后续调整指标浮点格式，请先跑
  `go test -run TestWindowsSmokeMetricContract ./tests/contract`。
