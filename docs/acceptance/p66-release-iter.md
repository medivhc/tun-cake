# P66 发布迭代：主线回归与 README 旅程/CLI 速查

> 分支：`p66-release-iter` · 基线：`origin/main` `9a58bd9`（P65 已合入）·
> 版本：`0.4.0`（未变更）
> 固定用例：`TestP66ReleaseIterContract`
> 关联：[P65 主线续段回归](p65-mainline-refresh.md)、
> [P61 发布回归](p61-release-regression.md)、[已知问题](../known-issues.md)、
> [README](../../README.md)

P66 在 P65 合入后的最新 `main` 上复跑 0.4.0 发布回归，并把 README 的用户
旅程入口补齐为可直接复制的 CLI 速查。本轮只做回归、文档和契约测试，不改
数据面、配置 schema、CLI 默认值、指标名、tracekit wire schema 或版本号。

## 1. 基线

| 项 | 值 |
|---|---|
| `origin/main` | `9a58bd9`（`merge: origin/p65-mainline-refresh into main`） |
| 上一轮主线 | P65 `643b595`（Windows/Android 冒烟与 E2E 复跑） |
| 版本 | `0.4.0` |
| 分支 | `p66-release-iter` |
| 变更范围 | 发布回归复跑、README 旅程/CLI 速查、验收记录与契约测试 |

## 2. 发布回归

命令（Linux 构建机，Go 1.23.1）：

```sh
gofmt -l .
bash -n scripts/*.sh
go build ./...
go vet ./...
go test -count=1 ./...
go test ./tests/contract -count=1 -v
make verify-version
scripts/smoke-windows-build.sh --no-release
scripts/smoke-platforms.sh --no-android-aar --no-release
```

结果：

| 项 | 结果 |
|---|---|
| `gofmt -l .` | 干净（无输出） |
| `bash -n scripts/*.sh` | 通过 |
| `go build ./...` | PASS |
| `go vet ./...` | PASS |
| `go test -count=1 ./...` | 24 个测试包 `ok`，0 FAIL |
| `go test ./tests/contract` | 120/120 PASS（加入本记录用例后 121/121） |
| `make verify-version` | `PASS (0 failed of 15 checks)`；artifact 检查按预期 `SKIP` |
| `scripts/smoke-windows-build.sh --no-release` | PASS（W0–W4/W6/W8 PASS，Wine/W5 `SKIP`，W7 `BLOCKED`，23 个 windows/amd64 测试二进制） |
| `scripts/smoke-platforms.sh --no-android-aar --no-release` | `PASS_WITH_BLOCKED`（A1/A2 PASS，A5/A8 `SKIP`，A9 `NOT RUN`，A10 `BLOCKED`） |

版本核对：`cmd/tun-cake/main.go`（`var version`）、`mobile/tuncake`
（`const Version`）和 Android `versionName` 均为 `0.4.0`，`versionCode=7`
未变。仓库不维护单独的 `VERSION` 文件，版本以这三个来源为准。

## 3. README 旅程与 CLI 速查

README 在 P63 已按用户旅程排序：安装 → 首次运行 → 核心场景 → 平台接入 →
故障排查 → 长稳/发布 → 文档地图，并在开头提供旅程导航与锚点。P66 复核该
顺序未回退，并在 §2 增加 **2.1 命令速查**，把每段旅程最短可复制的命令放在
一起：

| 旅程 | 新增/保留的示例 |
|---|---|
| 安装 | 预编译包校验安装、源码构建保持不变 |
| 首次运行 | `tun-cake version`、只校验配置、`-config` + 显式覆盖、`-run` 启动、`status`/`flows` 查询、HTTP 指标/健康检查 |
| 真机验收 | `scripts/e2e-tun.sh acceptance`、`scripts/user-acceptance.sh call bloat` |
| 发布门禁 | `scripts/soak-tun.sh`、`scripts/release-checklist.sh` |
| 帮助 | `tun-cake help`、`tun-cake help status` |

调整内容：

- 新增 `### 2.1 命令速查（先跑这几条）`，一条命令一行说明，并链接
  [docs/manual/cli.md](../manual/cli.md) 的完整开关/退出码。
- 原子章节顺延：原 2.1–2.5 改为 2.2–2.6；章节标题语义和锚点不变，
  `#first-run`、`#scenarios`、`#tracing`、`#release`、`#docs-map` 等
  既有链接继续有效。
- §6.3 发布章节补 P66 说明：P66 只复跑回归并补 README 速查，不改变版本或
  目标机状态。

## 4. 状态保持不变

- Windows W7 仍为 **BLOCKED**（缺 Windows 10/11 + 管理员 + 匹配
  `wintun.dll`），Wine/W5 仍为 `SKIP`。
- Android A9 仍为 **NOT RUN**、A10 仍为 **BLOCKED**（缺 arm64 真机）；
  A5/A8 本轮按 `--no-android-aar` 跳过，沿用 P65 的模拟器 PASS 证据。
- 构建机、交叉编译、打包与模拟器 PASS 不作为目标机 PASS；W-S/A-S 场景
  状态不变，详见 [已知问题](../known-issues.md) 与
  [平台矩阵](../platform-smoke-matrix.md)。

## 5. 结论

P66 发布回归全绿，版本仍为 `0.4.0`；README 的旅程顺序复核通过并新增 CLI
速查，目标机阻塞项没有被静默升级。可以只以 `p66-release-iter` 分支提交
评审。
