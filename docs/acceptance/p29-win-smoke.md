# Windows 构建 / 运行冒烟与打包验收（P29）

> 日期：2026-12-13 · 分支 `p29-win-smoke`（基于 `p29-windows-e2e`）
> 关联：[Issue #10 W-30 Windows 支持：wintun 数据面](https://github.com/medivhc/tun-cake/issues/10)
>
> 目标：把 Windows 的**构建机可验证部分**（交叉编译、测试编译、PE 头、
> 发布 zip 内容）和 **Windows 本机无驱动运行部分**（构建、测试、`-version`、
> 缺 DLL 错误）固定成可复述的脚本与证据；真实 Wintun 包转发仍由
> [`scripts/e2e-windows.ps1`](../../scripts/e2e-windows.ps1) 在管理员目标机执行。

> **P43 更新（2026-12-13）**：`scripts/smoke-windows-build.sh` 已把
> `platform-sources`、`wintun-module`、`host-tests`、`windows-scripts`、
> `tunbench-pe` 和 `real-wintun: BLOCKED` 纳入固定检查，并输出
> `dist/windows-smoke-report.json`。本轮结果与 W1–W8 映射见
> [`platform-smoke.md`](../platform-smoke.md) §3.2；本页其余 P29 数字作为
> 历史基线保留。

## 1. 分层覆盖

| 层级 | 入口 | 需要什么 | 本轮执行 |
|---|---|---|---|
| 构建机编译 | `scripts/smoke-windows-build.sh` | Linux/macOS + Go + zip/unzip | **PASS** |
| 构建机执行（可选） | 同上，检测到 `wine` 时 | Wine | SKIP（本机未装 Wine） |
| Windows 无驱动运行 | `scripts/smoke-windows.ps1` | Windows 10/11 + Go | 由 `windows-latest` CI 执行；本机无 Windows |
| 真实 Wintun 数据面 | `scripts/e2e-windows.ps1` | 管理员 + `wintun.dll` + 空闲网段 | 待目标机（本轮 BLOCKED） |
| 发布门禁 | `scripts/release-checklist.sh` | 同构建机 | **PASS**（含 Windows zip 校验） |

## 2. 脚本说明

### 2.1 `scripts/smoke-windows-build.sh`（构建机）

1. `windows/amd64` 全量 `go build ./...` 与 `go vet ./...`。
2. 为每个包编译 Windows 测试二进制（`go test -c`），统计数量；装有 Wine
   时额外执行 `internal/clock`、`internal/tunio`、`tests/contract`，并运行
   `tun-cake.exe -version`。
3. 构建带版本注入的 `tun-cake.exe`，校验：
   - `MZ` + PE32+（optional header magic `0x20b`）；
   - machine `0x8664`（amd64）；
   - `go version -m` 可读；
   - 版本字符串已嵌入。
4. 调用 `scripts/release.sh`（`TARGETS=windows/amd64 ANDROID=0`）生成发布
   zip，并校验：
   - `SHA256SUMS`、`release-manifest.txt`；
   - `bin/tun-cake.exe`、`bin/tunbench.exe` 均为 PE32+/amd64；
   - 包含 `scripts/smoke-windows.ps1`、`scripts/e2e-windows.ps1`、
     `WINDOWS.txt`、文档与示例配置；
   - **不包含** `wintun.dll`（架构/许可证由操作者匹配）；
   - `WINDOWS.txt` 提到 DLL 与提权。
5. 报告默认写入 `dist/windows-smoke-report.md`；`--no-release` 可只做编译
   与 PE 检查，`--report/--artifacts` 可改输出位置。

### 2.2 `scripts/smoke-windows.ps1`（Windows 本机）

- `go build ./...`、`go vet ./...`；
- `internal/clock`、`internal/tunio`、`tests/contract`，默认再跑 `./...`；
- `tun-cake.exe -version` 必须等于 `cmd/tun-cake/main.go` 的版本；
- 没有 `wintun.dll` 时，`-run` 必须**非零退出**且 stderr 含 `wintun`
  （防止驱动错误被吞掉或进程挂起）；
- 有 `wintun.dll` 时，`-E2E` + 管理员会话可选调用
  `scripts/e2e-windows.ps1`，否则记为 SKIP；
- 报告默认写入 `dist\windows-smoke-report.md`，FAIL 时退出码 1。

### 2.3 打包变化

Windows zip 新增：

```text
WINDOWS.txt                 DLL/提权/两条 PowerShell 冒烟命令
scripts/smoke-windows.ps1   无驱动构建/运行冒烟
scripts/e2e-windows.ps1     真实 Wintun 数据面冒烟
```

`wintun.dll` 仍不打包：需要与操作系统的架构和 Wintun 版本匹配，且由
<https://www.wintun.net/> 单独分发。`WINDOWS.txt` 说明放置位置。

同时修正 `scripts/release.sh` 的 host 判定：改用 `go env GOHOSTOS` /
`GOHOSTARCH`，避免在 `GOOS=windows` 的交叉编译 shell 里把 Windows `.exe`
当成宿主机二进制去执行。`release-checklist.sh` 的 Linux 包名同样改用
`GOHOSTARCH`。

## 3. 执行环境

| 项 | 值 |
|---|---|
| 构建机 | Linux x86_64 开发容器 |
| Go | `go1.23.1` |
| 工具 | `zip`、`unzip`、`sha256sum`、`od`、`file` |
| 缺失 | Windows 主机、Wine、PowerShell、`wintun.dll`、管理员权限 |

## 4. 命令与结果

```bash
# 构建机 Windows 冒烟（编译 + 测试编译 + PE + 打包）
scripts/smoke-windows-build.sh
# 或
make windows-smoke

# 发布门禁（含 Windows zip 的脚本/PE/SHA256 校验）
CHECKLIST_OUT=dist/p29-win-smoke-checklist.md scripts/release-checklist.sh
```

结果：

| 检查 | 结果 | 证据 |
|---|---|---|
| `go build ./...`（windows/amd64） | PASS | 见 §5 报告 |
| `go vet ./...`（windows/amd64） | PASS | 见 §5 报告 |
| 测试二进制编译 | PASS | 23 个 `windows/amd64` 测试二进制 |
| `tun-cake.exe` PE 头 | PASS | PE32+ amd64，版本 1.3.0（P32 版本对齐前的证据快照）已嵌入 |
| Wine 执行 | SKIP | 本机未安装 Wine |
| Windows release zip | PASS | 布局、PE、`SHA256SUMS`、manifest、`WINDOWS.txt` |
| 全量 `make dist ANDROID=0` | PASS | Linux×2、macOS×2、Windows×1 + `SHA256SUMS`/manifest |
| 发布 checklist | PASS | `dist/p29-win-smoke-checklist.md`（24 包测试、11 个 shell 语法） |
| Windows 原生 `smoke-windows.ps1` | 未在本机执行 | 由 `windows-latest` CI 运行 |
| 真实 Wintun 包转发 | BLOCKED | 无 Windows 主机/DLL/管理员权限 |

> 版本说明：本页的 `1.3.0` 是 P29 分支在 P32 版本对齐前（`main` 仍为
> `1.3.0`）的真实输出，作为历史证据保留。P32 起同一脚本会以 `0.2.1`
> 构建并校验；当前发布版本以 `cmd/tun-cake/main.go` 和
> [../RELEASE.md](../RELEASE.md) 为准。

## 5. 构建机冒烟报告

运行时生成 `dist/windows-smoke-report.md`（不提交）。本轮关键输出：

```text
win-smoke: PASS tools          go version go1.23.1 linux/amd64, wines=no
win-smoke: PASS cross-build    go build ./... (windows/amd64) ok
win-smoke: PASS cross-vet      go vet ./... (windows/amd64) ok
win-smoke: PASS test-compile   compiled 23 windows/amd64 test binaries
win-smoke: PASS daemon-pe      PE32+ amd64, version 1.3.0 embedded
win-smoke: SKIP wine-tests     wine not installed
win-smoke: PASS package        scripts/release.sh built tun-cake-1.3.0-windows-amd64.zip
win-smoke: PASS package-zip    zip layout ok, both exe PE32+ amd64, WINDOWS.txt notes DLL/elevation
win-smoke: PASS artifacts      artifacts copied to dist/windows-smoke
```

`make dist ANDROID=0` 走同一 `scripts/release.sh`，额外生成
`linux/{amd64,arm64}` 与 `darwin/{amd64,arm64}` 包；Windows zip 中确认存在
`bin/tun-cake.exe`、`bin/tunbench.exe`、`WINDOWS.txt`、
`scripts/smoke-windows.ps1`、`scripts/e2e-windows.ps1`，且没有
`wintun.dll`。

## 6. Windows 目标机执行

无驱动（管理员不必要）：

```powershell
pwsh -File scripts\smoke-windows.ps1
# 或分步
go build ./...
go vet ./...
go test -count=1 ./...
.\bin\tun-cake.exe -version
```

真实 Wintun（管理员 + DLL + 空闲 `10.99.0.0/24`）：

```powershell
# 解压发布 zip 后
.\bin\tun-cake.exe -version
.\scripts\e2e-windows.ps1 -TunCakeExe .\bin\tun-cake.exe -WintunDll .\wintun.dll
```

### 6.1 Evidence 模板

| 字段 | 值 |
|---|---|
| 设备 | 型号 / CPU / 内存 |
| Windows | 10/11、build、物理机/虚拟机 |
| 构建 | commit、Go 版本、`go build` 命令 |
| Wintun | `wintun.dll` 版本、架构 |
| 无驱动冒烟 | `smoke-windows.ps1` 报告（PASS/FAIL/SKIP） |
| 真实冒烟 | `e2e-windows.ps1` 参数、`packets=<delivered>/<sent>` |
| 证据 | daemon stderr、`tun_cake_packets_total`、适配器名称 |
| 清理 | 是否残留 `tun-cake0`（`-RemoveAdapter`） |

## 7. 限制与后续

- 构建机脚本证明的是**交叉编译与打包**，不能替代 Windows 内核/Wintun
  驱动行为；真实包转发仍以 `e2e-windows.ps1` 为准。
- 本机没有 Wine，Wine 执行分支记为 SKIP；装有 Wine 的构建机会自动执行
  clock/tunio/contract 测试二进制。
- 本机没有 PowerShell，`smoke-windows.ps1` 的语法与行为由
  `windows-latest` CI（`pwsh`）执行验证；相关 token 由
  `tests/contract` 固定，防止脚本与文档漂移。
- Windows zip 不含 `wintun.dll`；解压后按 `WINDOWS.txt` 放入匹配 DLL。
- 若后续调整指标浮点格式，先跑
  `go test -run TestWindowsSmokeMetricContract ./tests/contract`。
