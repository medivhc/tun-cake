# P63 Win/Android 平台路径修复与契约补齐

> 日期：2026-12-14 · 分支 `main-dev` · 基线 `origin/main` `09faafc` · 版本 `0.4.0`
> 入口：`go test ./tests/contract -count=1`、`go test ./...`、
> `GOOS=windows GOARCH=amd64 go build ./...`、
> `GOOS=android GOARCH=arm64 CGO_ENABLED=0 go build ./...`、
> `scripts/smoke-windows-build.sh --no-release`、
> `scripts/smoke-platforms.sh --no-android-aar --no-release`
> 结果：构建机 **PASS_WITH_BLOCKED**；W7 `BLOCKED`、A9 `NOT RUN`、A10 `BLOCKED`

P63 处理 P62 兼容回归矩阵里**可以在构建机修复**的平台路径，作为 v0.5
`V05-08`（平台闭环平行轨道）的代码侧前置。没有升级任何目标机状态，也没有
修改数据面分类、CLI 默认值或版本号。

## 1. 修复的 broken 路径

| 矩阵行 | 问题 | 修复 | 验证 |
|---|---|---|---|
| W-S1 | `golang.zx2c4.com/wintun` 通过 `lazyProc.Addr()` 解析符号，`wintun.dll` 缺失时会在 `CreateAdapter` 返回错误前 panic | `open_windows.go` 新增 `loadWintunDLL`：用与应用目录/System32 相同的搜索路径预检 DLL，缺失时返回含 `wintun.dll`、`tun-cake.exe`、提权提示的普通错误 | `TestLoadWintunDLLMissingReturnsError`（Windows CI） |
| W-S2 | 非管理员启动只得到驱动原始错误，提权提示混在通用文本里 | `wintunAdapterError` 对 `ERROR_ACCESS_DENIED` 单独输出 `access denied` + `elevated (Administrator)`；`StartSession` 的占用错误提示另一实例 | `TestWintunAdapterErrorHintsElevation`（Windows CI） |
| W-S3 | 同名适配器/失败会话可能残留半初始化状态 | DLL 预检放在 `CreateAdapter` 之前；`StartSession` 失败仍先 `adapter.Close()`，占用错误单独提示 | 代码路径 + `scripts/e2e-windows.ps1`（目标机仍 BLOCKED） |
| A-S3 | 内核 TUN 队列满时 `write(2)` 可能返回 `EAGAIN`/`ENOBUFS`，被当成普通写错误写进 `last_error` | `fd.go` 把 `unix.EAGAIN`/`EWOULDBLOCK`/`ENOBUFS` 视为与 Wintun 满 send-ring 相同的**有意丢弃**：计数 `TxErrors`、返回 `len(p), nil`，不触发重建 | `TestFDDeviceWriteDropsWhenQueueFull`、`TestFDDeviceWriteKeepsRealErrors` |
| A-S9 | `onRevoke()` 已存在，但缺少契约层固定 | 保留 `TunCakeVpnService.onRevoke() -> shutdown()`，由 P63 契约测试钉住源码锚点；目标机执行仍为 `NOT RUN` | `TestP63PlatformPathsContract` |
| A-S4/A-S7 | `Stop()` 后 `statusJSON` 仍可能带旧 fd | `service.stop()` 清空 fd；`Start` 只在 `session.New` 接受配置后发布 fd，拒绝重启不会留下未接管描述符 | `TestServiceCriticalPath` 的 `stopped["fd"]` 断言 |

`W-S1/W-S2/W-S3/W-S8/W-S9`、`A-S9/A-S10`、`A-S11/A-S12` 在矩阵中的状态没有
改变：主机修复不能替代 Windows 10/11 + 管理员 + 匹配 `wintun.dll`，也不能
替代 arm64 真机、系统撤销/Doze 与升级回滚证据。

## 2. 契约补齐

新增 `TestP63PlatformPathsContract`（`tests/contract/p63_platform_paths_contract_test.go`）：

- 解析矩阵 §2 的 19 项接入冒烟，固定 W7 `BLOCKED`、A9 `NOT RUN`、A10
  `BLOCKED`。
- 解析 §2.1/§2.2 的 23 个场景，固定 W-S1/W-S2/W-S3/W-S8/W-S9 为 `BLOCKED`、
  A-S9/A-S10 为 `NOT RUN`、A-S11/A-S12 为 `BLOCKED`。
- 检查 `open_windows.go` 的 `loadWintunDLL` 在 `wintun.CreateAdapter` 之前、
  `fd.go` 的 `unix.EAGAIN`/`ENOBUFS` 丢弃分支、`tuncake.go` 的 `s.fd.Store(-1)`
  和 Kotlin 的 `onRevoke()`/`shutdown()`/`ACTION_RECONNECT`。
- 检查 issue #10/#11 的测试清单、验收记录、CHANGELOG、ROADMAP 和索引互链。

## 3. 验证

| 命令 | 结果 |
|---|---|
| `gofmt -l .` | 无输出 |
| `bash -n scripts/*.sh` | PASS |
| `go build ./...`、`go vet ./...` | PASS |
| `go test -count=1 ./...` | PASS（含 `TestP63PlatformPathsContract`） |
| `GOOS=windows GOARCH=amd64 go build ./...` | PASS |
| `GOOS=windows GOARCH=amd64 go test -exec=true ./internal/tunio ./tests/contract` | PASS（编译；Windows 原生用例由 CI 执行） |
| `GOOS=android GOARCH=arm64 CGO_ENABLED=0 go build/vet ./...` | PASS |
| `scripts/smoke-windows-build.sh --no-release` | PASS（Wine/W5 SKIP、W7 BLOCKED） |
| `scripts/smoke-platforms.sh --no-android-aar --no-release` | `PASS_WITH_BLOCKED`（A9 NOT RUN、A10 BLOCKED） |

本轮没有 arm64 真机、Windows 10/11 管理员主机或可用 AVD，因此没有重跑
`scripts/e2e-windows.ps1`、`scripts/e2e-android.sh` 和模拟器；相关目标机行保持
原状态。原始日志保存在 `/tmp/opencode/p63/`（不提交）。

## 4. 与 v0.5 的关系

P63 是 `V05-08` 的代码侧准备：先把目标机验证之前的缺失 DLL、提权、满队列
背压、停止态 fd 这些路径修到可解释，再等设备证据回填 W7/A9/A10。v0.5 的
V05-01…V05-07（缓存/导出/性能/迁移）仍按 `docs/ROADMAP.md` §3.1 的顺序
执行，P63 不改变它们的依赖或默认行为。

## 5. 结论

- 缺失 `wintun.dll` 从潜在 panic 变为带文件名和提权提示的正常错误。
- Android 满队列背压不再污染 `last_error`，停止态不再暴露已关闭 fd。
- 契约测试把「已修的主机路径」和「仍缺设备证据的目标机项」分开固定；
  W7/A9/A10 以及 W-S/A-S 目标机行仍保持真实状态。
