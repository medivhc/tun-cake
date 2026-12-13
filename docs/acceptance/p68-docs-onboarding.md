# P68 新用户上手走查：安装与 CLI 文档漂移

> 分支：`p68-docs` · 基线：`origin/main` `cd1cf6e`（P67 已合入）·
> 版本：`0.4.0`（未变更）
> 固定用例：`TestP68DocsOnboardingContract`
> 关联：[快速上手](../manual/quickstart.md)、[跨平台安装](../install.md)、
> [CLI 用法](../manual/cli.md)、[CLI/HTTP 契约](../contract.md)、
> [已知问题](../known-issues.md)

P68 以**第一次使用 tun-cake 的人**的路径重走 README → quickstart →
install → cli，实际构建、启动、查询、跑验收脚本并解包发布产物，把和当前
代码/产物不一致的文档改掉。只改文档与契约测试，不改数据面、配置 schema、
CLI 默认值、指标名、tracekit wire schema 或版本号。

## 1. 基线

| 项 | 值 |
|---|---|
| `origin/main` | `cd1cf6e`（`merge: origin/p67-mainline-iter into main`） |
| 分支 | `p68-docs` |
| 版本 | `0.4.0`（`cmd/tun-cake/main.go`、`mobile/tuncake`、Android `versionName`；`versionCode=7`） |
| 走查入口 | `README.md` §1–§3 → `docs/manual/quickstart.md` §1–§5 → `docs/install.md` §2–§6 → `docs/manual/cli.md` §2–§3 |

## 2. 实际执行的路径

在干净的 worktree（`git worktree add` 于 `p68-docs`）里按文档顺序执行：

| 步骤 | 命令 | 结果 |
|---|---|---|
| 构建 | `go build -trimpath -o bin/tun-cake ./cmd/tun-cake` | PASS（go1.23.1） |
| 版本/帮助 | `./bin/tun-cake -version`、`./bin/tun-cake help` | `0.4.0`；帮助列出全部子命令与 flag |
| 配置 dry-run | `./bin/tun-cake -rate 100000000 -flow triple -tin besteffort` | 输出与 quickstart 样例一致（含 `rtt_auto=false`、`runtime export:`） |
| 示例配置 | `./bin/tun-cake -config examples/edge-100mbit.json` | 打印 `config loaded` 与最终配置 |
| 仓库配置 | `./bin/tun-cake -config configs/tun-cake.example.json` | PASS |
| 真实 TUN 验收 | `sudo TUNCAKE_BIN=$PWD/bin/tun-cake scripts/e2e-tun.sh acceptance` | `PASS [acceptance]: shape rtt ecn buffer` |
| 手工 TUN + 查询 | 独立 netns 建 TUN → `-run -socket … -metrics-listen …` → `status`、`flows`、`/healthz`、`/metrics`、`status -json \| jq` | 全部返回，字段与文档对照见 §3 |
| 发布包 | `TARGETS=linux/amd64 scripts/release.sh` → `sha256sum -c SHA256SUMS` → 解包 → `bin/tun-cake version` | PASS，产物名/布局与 README/quickstart 一致 |

## 3. 修正的文档漂移

| # | 位置 | 漂移 | 修正 |
|---|---|---|---|
| D1 | `docs/install.md` §2.1/§3.1/§4.2/§5 | 版本示例仍是 `VERSION=0.3.0` / `$VERSION = "0.3.0"`，照抄会下载错版本 | 统一为 `0.4.0` |
| D2 | `docs/install.md` §2.1 | `tar -xzf` 后 `cat …/release-manifest.txt`；manifest 只在 `dist/` 顶层，包内没有 | 改为解包前 `cat release-manifest.txt`，并注明与 `SHA256SUMS` 同级 |
| D3 | `docs/install.md` §3.2 | Windows 启动命令没有 `-metrics-listen`，随后却请求 `127.0.0.1:9090/status` | 启动命令补 `-metrics-listen 127.0.0.1:9090` |
| D4 | `docs/install.md` §4.2 | 让用户 `adb install tun-cake-<v>-android-arm64.apk`，但发布包只含 AAR，没有这个 APK | 改为 `(cd android && ./gradlew :app:assembleDebug)` + 安装 `android/app/build/outputs/apk/debug/app-debug.apk` |
| D5 | `docs/install.md` §4.2/§4.4 | Android 包名写成 `com.medivhc.tuncake`，实际 demo 是 `com.medivhc.tuncake.demo` | 修正 `appops`/`am start`/`uninstall`/`pm clear` |
| D6 | `docs/install.md` §4.4 | 回滚示例指向不存在的 `tun-cake-0.2.2-android-arm64.apk` | 改为保留上一版 `app-debug.apk`（更低 `versionCode`）+ `adb install -d` |
| D7 | `docs/install.md` | 头部日期/分支停留在 P56 | 更新为 2026-12-14 / P68 走查，并写明当前版本 `0.4.0` |
| D8 | `docs/manual/cli.md` §3.1 | `status` 文本样例缺 `snapshot`、`cobalt`、`conn timeout`、`ecn marks` 行；JSON 顶层字段缺 `queue_depth_packets`、`queue_depth_bytes`、`rtt_histogram`、`tun_frames` | 按真实输出补齐，并链接 `docs/contract.md` §3.2 |
| D9 | `docs/manual/quickstart.md`、`docs/manual/README.md` | 状态行停在 P59–P63，未覆盖 P64–P67 与本次走查 | 更新为 P59–P62/P63 入口 + P64–P67 契约 + P68 走查 |
| D10 | `docs/contract.md` | 缺少 `GET /status`、`tun-cake help`、`tun-cake version`、`-min-qlen`、`Cache-Control: no-store` 和 surface 测试文件名；`cd1cf6e` 上 `TestContractDocCoversSurface`、`TestP67ContractDocumented` 因此失败 | 补齐 token 与测试映射；只补文档，不改路由或行为 |

刻意不改：`docs/ROADMAP.md` §3.1 的 `scripts/trace-export.sh` 属于 v0.5
规划草案（未实现，标题已标注规划）；quickstart 的示例速率、`configs/`
示例和 `examples/` 场景配置经实测与代码一致。

## 4. 验证

```sh
gofmt -l .
bash -n scripts/*.sh
go build ./...
go vet ./...
go test -count=1 ./...
go test ./tests/contract -count=1 -v
make verify-version
```

结果：`gofmt` 干净，`bash -n` 通过，`go build`/`go vet` 通过，全部 24 个测试包
`ok`、0 FAIL。基线 `cd1cf6e` 上 `TestContractDocCoversSurface` 与
`TestP67ContractDocumented` 因 `docs/contract.md` 缺 token 失败（D10）；
补齐后契约套件 150/150 PASS（含新增的 `TestP68DocsOnboardingContract`）。
`make verify-version` 为 `PASS (0 failed of 15 checks)`；文档相对链接与锚点
由 `TestDocsRelativeLinksAndAnchors` 覆盖。

## 5. 结论

新用户按 README → quickstart → install 走一遍可以完成构建、校验配置、真实
TUN 验收、查询指标和解包安装；本轮修正的 10 处漂移都来自文档与当前代码/产物
不一致，不涉及行为变更。版本仍为 `0.4.0`，W7/A9/A10 目标机状态不变，只推
`p68-docs`。
