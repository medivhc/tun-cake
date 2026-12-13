# P64 Wintun 适配器身份稳定性

> 分支：`p64-next` · 基线：`origin/main` `5cf0e9b` · 版本：`0.4.0`（未变更）
> 固定用例：`TestP64PlatformSupportContract`
> 关联场景：issue #10 `W-S3`（适配器生命周期）、`W-S8`（升级/回滚）
> 关联记录：[P62 兼容矩阵](p62-compat-roadmap.md)、
> [P63 文档包](p63-docs.md)、[已知问题](../known-issues.md)

本轮选择 v0.5 平台轨道的 issue #10 支持工作：让 Windows Wintun 适配器在
daemon 重启、覆盖升级和回滚之间保持同一网络配置身份。只改主机可验证的
适配器身份生成与文档，不改变版本、配置 schema、CLI、数据面或目标机状态。

## 1. 背景

`wintun.CreateAdapter(name, tunnelType, requestedGUID)` 的 `requestedGUID`
决定 Windows NLA/网络配置文件身份。旧代码传 `nil`，系统会为每次新建适配器
随机生成 GUID；适配器被删除后重建（升级、回滚、清理后重装）就会留下新的
网络配置文件，用户会看到“新网络”并重新经历防火墙/网络分类提示。这与
`W-S3` 的重名复用和 `W-S8` 的升级/回滚保留配置直接相关。

## 2. 实现

| 文件 | 改动 |
|---|---|
| `internal/tunio/wintun_guid.go` | 用固定 tun-cake 命名空间、域分隔符和适配器名生成 RFC 4122 version-5 UUID；名称按 Windows 大小写不敏感语义折叠 |
| `internal/tunio/wintun_guid_windows.go` | 把 UUID 字节转换成 Windows `GUID` 的小端字段布局 |
| `internal/tunio/open_windows.go` | `wintun.CreateAdapter` 传入 `wintunRequestedGUID(name)`，不再传 `nil` |
| `internal/tunio/wintun_guid_test.go` | 固定确定性、名称/大小写稳定性、版本/变体位和已知 GUID 值 |
| `internal/tunio/open_windows_test.go` | 固定 Windows GUID 字段布局 |

身份规则：

- 同名适配器永远得到同一 GUID，重启、升级或回滚不会新建网络配置文件。
- Windows 适配器名大小写不敏感，`tun-cake0` 与 `Tun-Cake0` 映射到同一 GUID。
- 改名会得到新 GUID，这是有意的：不同适配器名应拥有不同网络身份。
- GUID 是 RFC 4122 v5（SHA-1、version 5、RFC 4122 variant），由
  `TestWintunAdapterGUIDKnownValue` 固定，避免无意修改命名空间或域分隔符
  导致升级后静默换 profile。

## 3. 状态边界

| 场景 | 本轮结果 | 说明 |
|---|---|---|
| `W-S3` 适配器生命周期 | **BLOCKED（目标机）** | 主机侧已固定“同名同 GUID”的前置条件；真实创建/复用/停止清理仍需 Windows 10/11 管理员主机 |
| `W-S8` 升级/回滚 | **BLOCKED（目标机）** | 主机侧已固定 profile 身份不漂移；覆盖升级、回滚和残留检查仍需已安装旧版的 Windows 主机 |
| W7 真实 Wintun | **BLOCKED** | 无 Windows 10/11 + 管理员 + 匹配 `wintun.dll` 的执行环境 |
| A9 / A10 Android | **NOT RUN / BLOCKED** | 本轮未改 Android 路径，也未获得 arm64 真机；不升级任何 Android 状态 |

构建机测试、交叉编译和 Windows PE/zip 打包 PASS 都不作为目标机 PASS。

## 4. 验证

在 `p64-next`（基线 `5cf0e9b`）执行：

```sh
gofmt -l .
bash -n scripts/*.sh
go build ./...
go vet ./...
go test -count=1 ./...
go test ./tests/contract -count=1
GOOS=windows GOARCH=amd64 go build ./...
GOOS=windows GOARCH=amd64 go test -exec=true -count=1 ./internal/tunio
GOOS=android GOARCH=arm64 go build ./...
scripts/smoke-windows-build.sh --no-release
scripts/smoke-platforms.sh --no-android-aar --no-release
```

主机结果（2026-12-14，`p64-next`）：

- `gofmt -l .` 无输出，`bash -n scripts/*.sh` 通过，`go build ./...` 与
  `go vet ./...` 通过。
- `go test -count=1 ./...`：24 个测试包 `ok`，0 FAIL。
- `go test ./tests/contract -count=1 -v`：119 PASS / 0 FAIL，含新增
  `TestP64PlatformSupportContract`。
- `GOOS=windows GOARCH=amd64 go build ./...` 与
  `go test -exec=true ./internal/tunio` 通过；`scripts/smoke-windows-build.sh
  --no-release` 为 PASS（W0–W4/W6/W8 PASS，Wine `SKIP`，W7 `BLOCKED`，
  打包按 `--no-release` 跳过）。
- `GOOS=android GOARCH=arm64`（NDK clang）`go build ./...` 通过；
  `scripts/smoke-platforms.sh --no-android-aar --no-release` 为
  `PASS_WITH_BLOCKED`（A1/A2 PASS，A5/A8 `SKIP`，A9 `NOT RUN`，A10
  `BLOCKED`）。

目标机项保持 `BLOCKED` / `NOT RUN`；上述构建机和主机测试结果不作为目标机
PASS。

## 5. 结论

P64 完成 Wintun 适配器身份的确定性生成，并把 `W-S3`/`W-S8` 的主机侧前置
条件固定为契约；版本仍为 `0.4.0`，真实 Wintun 与 Android 目标机证据没有
被主机结果替代。
