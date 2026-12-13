# P67 主线迭代：Wintun 身份边界回归与 CLI 速查核对

> 分支：`p67-mainline-iter` · 基线：`origin/main` `b3a4f60`（P66 已合入）·
> 版本：`0.4.0`（未变更）
> 固定用例：`TestP67MainlineIterContract`
> 关联：[P66 发布迭代](p66-release-iter.md)、
> [P64 Wintun 适配器身份](p64-platform-support.md)、
> [已知问题](../known-issues.md)、[README](../../README.md)

P67 在 P66 合入后的最新 `main` 上为 Wintun 适配器网络身份补边界回归，
并逐条核对 README 的 CLI 速查与实际命令。本轮只改测试、文档和一处速查
命令，不改运行时代码、配置 schema、CLI 默认值、指标名、tracekit wire
schema 或版本号。

## 1. 基线

| 项 | 值 |
|---|---|
| `origin/main` | `b3a4f60`（`merge: origin/p66-release-iter into main`） |
| 上一轮主线 | P66 `48c64ce`（发布回归与 README CLI 速查） |
| 版本 | `0.4.0` |
| 分支 | `p67-mainline-iter` |
| 变更范围 | Wintun GUID 边界测试、README CLI 速查核对、验收记录与契约测试 |

## 2. Wintun 网络身份边界回归

P64 用确定性 RFC 4122 v5 GUID 作为 Wintun 适配器的 NLA 身份。P67 在不改
实现的前提下补齐以下边界用例；前四条在 Linux 构建机即可运行，最后一条只在
Windows 构建中编译/执行：

| 用例 | 覆盖的边界 |
|---|---|
| `TestWintunAdapterGUIDCaseFoldingBoundaries` | 同名的 ASCII 大小写变体（`Tun-Cake0`、`TUN-CAKE0`、`tUn-CaKe0`）必须同 GUID；非 ASCII 大写 `TÜN-CAKE0` 与 `tün-cake0` 必须同 GUID；`tun-cake0` 与 `tun-cake00` 不得因折叠而碰撞 |
| `TestWintunAdapterGUIDNearNamesDoNotCollide` | 空名、`tun-cake`、`tun-cake0/1/00`、`tun-cake-0`、`tuncake0`、`tun_cake0` 八个近似名两两不碰撞；空名不得别名到默认适配器 |
| `TestWintunAdapterGUIDVersionAndVariant` | 空名、默认名、混合大小写、Unicode、128 字符上限名：结果非全零，版本位必须精确为 `0x50`，variant 位必须精确为 `0x80`（RFC 4122） |
| `TestWintunAdapterGUIDCanonicalString` | 默认名规范化 UUID 固定为 `eb41fa0b-168b-54e9-8f8f-f8d71f528b11`；空名固定为 `ffb50fe7-4c05-5612-85c7-f64a6ae91be8`，证明命名空间和域分隔符在空名时仍生效 |
| `TestWintunRequestedGUIDKnownLayout` | Windows `GUID` 字段精确布局：`Data1=0x0bfa41eb`、`Data2=0x168b`、`Data3=0x54e9`、`Data4=8f8ff8d71f528b11`；大小写变体传入 `CreateAdapter` 的 GUID 相同 |

这些用例共同固定了“同名同身份、改名换身份、大小写不敏感、空名/上限名
不崩溃、Windows 小端字段布局正确”五类回归点。它们只证明主机侧 GUID 推导，
不代表真实 Windows 10/11 上的 NLA 配置文件已经验证；W7/W-S3/W-S8 仍为
`BLOCKED`。

## 3. README CLI 速查核对

逐条对照 `cmd/tun-cake` 的 flag/子命令、`scripts/*.sh` 的用法和
`docs/manual/cli.md`：

| 速查行 | 核对结果 |
|---|---|
| `tun-cake version` / `tun-cake -version` | 一致，二者都输出 `0.4.0` |
| `-config` dry-run、`-rate` 覆盖 | 一致，显式 flag 覆盖文件值 |
| `-run` + `-socket` + `-metrics-listen` | 一致 |
| `status`/`flows` 的 `-socket`/`-active`/`-sort qlen`/`-limit`/`-json`/`-state`/`-hash` | 一致，`qlen` 是合法排序键 |
| `/metrics`、`/healthz` | 一致，均需 `-metrics-listen` |
| `scripts/e2e-tun.sh acceptance`、`scripts/user-acceptance.sh call bloat` | 一致 |
| 长稳/发布门禁 | **发现漂移并修正**：原速查只写 `sudo scripts/soak-tun.sh`，但脚本默认是 `quick`（约 2 分钟），24 小时门禁需 `SOAK_PROFILE=full`；`scripts/release-checklist.sh` 不带 `--full` 只跑静态与打包检查，完整门禁需 `release-checklist.sh --full`。速查现分开列出 quick、full 和 `--full` |
| `tun-cake help` / `tun-cake help status` | 一致，帮助文本与 `newDaemonFlagSet`/`newStatusFlagSet` 同源 |

修正只改 README 表格中的命令与说明，不改变脚本默认值或发布门禁行为。

## 4. 验证

命令（Linux 构建机，Go 1.23.1）：

```sh
gofmt -l .
bash -n scripts/*.sh
go build ./...
go vet ./...
go test -count=1 ./...
go test ./tests/contract -count=1 -v
make verify-version
GOOS=windows GOARCH=amd64 go vet ./internal/tunio
scripts/smoke-windows-build.sh --no-release
```

结果：

| 项 | 结果 |
|---|---|
| `gofmt -l .` | 干净（无输出） |
| `bash -n scripts/*.sh` | 通过 |
| `go build ./...` | PASS |
| `go vet ./...` | PASS |
| `go test -count=1 ./...` | 24 个测试包 `ok`，0 FAIL |
| `go test ./tests/contract` | 121/121 PASS（加入本记录用例后 122/122） |
| `make verify-version` | `PASS (0 failed of 15 checks)`；artifact 检查按预期 `SKIP` |
| `GOOS=windows GOARCH=amd64 go vet ./internal/tunio` | PASS（Windows `GUID` 布局用例可编译） |
| `scripts/smoke-windows-build.sh --no-release` | PASS（cross-build / cross-vet / test-compile PASS，编译 23 个 windows/amd64 测试二进制；Wine/W5 `SKIP`，W7 `BLOCKED`） |

Windows 冒烟在本分支的干净工作树上复跑；构建机 PASS 不等于真实 Wintun
目标机 PASS。

## 5. 状态保持不变

- Windows W7 仍为 **BLOCKED**（缺 Windows 10/11 + 管理员 + 匹配
  `wintun.dll`），Wine/W5 仍为 `SKIP`。
- Android A9 仍为 **NOT RUN**、A10 仍为 **BLOCKED**（缺 arm64 真机）；
  本轮不重跑 Android E2E，沿用 P65/P66 的模拟器 PASS 证据。
- 构建机、交叉编译与打包 PASS 不作为目标机 PASS；W-S/A-S 场景状态不变，
  详见 [已知问题](../known-issues.md) 与
  [平台矩阵](../platform-smoke-matrix.md)。

## 6. 结论

Wintun 网络身份的边界回归已补齐并通过主机侧验证，README CLI 速查与真实
命令的漂移已修正；版本仍为 `0.4.0`，目标机阻塞项没有被静默升级。可以只以
`p67-mainline-iter` 分支提交评审。
