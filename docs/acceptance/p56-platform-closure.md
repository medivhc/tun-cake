# P56 平台支持闭环验收记录（issue #10 / #11）

> 日期：2026-12-13 · 分支 `p56-platform-closure` · 基线 `origin/main` `59fa63c`
> 关联：[Issue #10 W-30 Windows/wintun](https://github.com/medivhc/tun-cake/issues/10)、
> [Issue #11 W-31 Android VpnService fd](https://github.com/medivhc/tun-cake/issues/11)
> 闭环判据：[platform-closure.md](../platform-closure.md)
> 冒烟矩阵：[platform-smoke-matrix.md](../platform-smoke-matrix.md)
> 统一安装：[install.md](../install.md)

## 1. 本轮目标与边界

P56 不修改数据面，只做三件事：

1. 把 issue #10/#11 的关闭条件写成可执行的 Definition of Done；
2. 把 Windows/Android 的 19 项冒烟检查收敛成一张状态矩阵；
3. 新增独立于构建脚本的发布包复核，并实际复核 legacy `1.2.0` 产物。

**不升级任何设备项。** W7（Windows 真实 Wintun）、A9（Android 性能/Doze）、
A10（Android arm64 真机）分别保持 `BLOCKED`、`NOT RUN`、`BLOCKED`，直到有人
在目标设备执行脚本并回填 Evidence。

## 2. legacy v1.x 产物复核

复核对象是仓库 `dist/` 下已有的两个 1.2.0 归档（`dist/` 被 gitignore，归档
本身不随分支提交）：

| 产物 | 大小（字节） | SHA-256 |
|---|---|---|
| `tun-cake-1.2.0-linux-amd64.tar.gz` | 3705315 | `1a00adfbf39ceaeb01437eee37bb77857bfdb2a2d4dce5c17ef1f0671283ad27` |
| `tun-cake-1.2.0-linux-arm64.tar.gz` | 3429083 | `1a5c7b158ff45a0e90c316cb4c47d9f20e3313bd67e45113ed826d80f93b4fd8` |

执行：

```bash
scripts/verify-release-artifacts.sh \
  --version 1.2.0 \
  --report /tmp/art-1x.md --json /tmp/art-1x.json
```

结果（本机 Linux/amd64 + Go 1.23.1）：

| 检查 | amd64 | arm64 |
|---|---|---|
| 归档命名与版本 | PASS `version=1.2.0 target=linux/amd64` | PASS `version=1.2.0 target=linux/arm64` |
| tar 布局（`bin/tun-cake`、`bin/tunbench`、`docs/`、`configs/`、`scripts/`、`README.md`、`CHANGELOG.md`） | PASS | PASS |
| `go version -m` 内嵌目标 | PASS `GOOS=linux GOARCH=amd64` | PASS `GOOS=linux GOARCH=arm64` |
| 宿主执行 `bin/tun-cake -version` | PASS，输出 `1.2.0` | SKIP（非宿主架构，改由内嵌元数据覆盖） |
| `SHA256SUMS` 成员 | WARN（该目录只有 legacy 包，没有匹配的 `SHA256SUMS`；记录计算值） | WARN（同上） |
| `release-manifest.txt` | WARN（1.x 旧布局不含该文件） | WARN（同上） |
| 总体 | PASS_WITH_WARNINGS（布局/目标/版本均 PASS，WARN 只来自旧发布布局） | PASS_WITH_WARNINGS（同上） |

说明：

- `1.2.0` 属于版本线重置前的历史发布物；P56 按“历史发布包可审计”处理，
  不把它当作当前 0.x 发布线，也不触发“升级回 1.x”的误判。
- `release-manifest.txt` 是 0.3.0 起的新布局，legacy 包缺失时记录 WARN，
  不伪装成 PASS。
- 报告写入 `dist/artifact-verify-report.md` / `.json`；这两个文件不进仓库。

## 3. 构建机冒烟复跑

执行：

```bash
export ANDROID_HOME=/home/appen/android-sdk
scripts/smoke-platforms.sh \
  --report dist/p56-platform-smoke-report.md \
  --json dist/p56-platform-smoke-report.json
```

结果摘要（与 [`platform-smoke-matrix.md`](../platform-smoke-matrix.md) 一致）：

| 范围 | 结果 |
|---|---|
| Windows W1–W6 / W8 | PASS（交叉 build/vet、测试编译、PE、zip、PS 脚本、fake-ring） |
| Windows W7 | **BLOCKED**（无 Windows 10/11 + 管理员 + 匹配 `wintun.dll`） |
| Android A1 / A2 / A5 | PASS（`arm64` build/vet、测试编译、AAR） |
| Android A8 | SKIP（未传 `--android-emulator`；P47 的 x86_64 PASS 仍然有效） |
| Android A9 | **NOT RUN**（无 arm64 真机与 Perfetto/Doze 场景） |
| Android A10 | **BLOCKED**（无 arm64 真机或 arm64 AVD） |

第一次复跑时 `host-tests` 因新增的 `TestP56PlatformClosureContract` 尚未满足
而 FAIL；补全文档与脚本后重跑通过。这个 FAIL 是 P56 自身的契约门禁，不是
平台回归。

## 4. 交付物

| 文件 | 作用 |
|---|---|
| `scripts/verify-release-artifacts.sh` | 独立复核发布包；`make verify-release`；release workflow `--strict` |
| `docs/install.md` | Linux/Windows/Android/macOS 安装、校验、升级、回滚、卸载 |
| `docs/platform-smoke-matrix.md` | W1–W8 / A1–A11 共 19 行状态矩阵 |
| `docs/platform-closure.md` | issue #10/#11 的 D1–D8 DoD、解除条件、Evidence 位置 |
| `tests/contract/p56_platform_closure_contract_test.go` | 固定上述入口、矩阵状态和 1.x 复核记录 |
| `docs/release-checklist.md` §6/§12 | R3.7/R3.8 与 P56 证据 |
| `CHANGELOG.md` / `docs/ROADMAP.md` / `docs/RELEASE.md` | P56 变更与发布说明 |

## 5. 验证命令与结果

```bash
gofmt -l .                                   # 无输出
bash -n scripts/*.sh                         # PASS
go build ./...                               # PASS
go vet ./...                                 # PASS
go test -count=1 ./...                       # PASS
go test -count=1 ./tests/contract            # PASS
scripts/smoke-platforms.sh                   # PASS_WITH_BLOCKED
scripts/verify-release-artifacts.sh --version 1.2.0   # PASS_WITH_WARNINGS
scripts/verify-release-artifacts.sh --version 0.2.0   # PASS_WITH_WARNINGS（旧布局）
```

`--version 0.2.0` 的 WARN 只来自旧包缺少 `WINDOWS.txt`/`release-manifest.txt`，
以及 Darwin 包不可在本机执行；布局、内嵌目标和 `SHA256SUMS` 均为 PASS/预期。
0.3.0 全平台产物的 `--strict` 复核留给 release-cut 分支（R3.7 仍为 NOT RUN）。

## 6. 未闭合项

| ID | 状态 | 解除条件 |
|---|---|---|
| W7 | **BLOCKED** | Windows 10/11 x64 + 管理员 + 匹配 `wintun.dll`，跑 `scripts/e2e-windows.ps1` |
| A9 | **NOT RUN** | arm64 真机、`taskset`/Perfetto、Doze 场景，按 `PLATFORMS.md` §6 口径 |
| A10 | **BLOCKED** | arm64 真机或 arm64 AVD，跑 `scripts/e2e-android.sh --serial <arm64>` |

issue #10/#11 保持 open。构建机、打包和模拟器 PASS 不作为关闭依据。

## 7. 结论

- v1.x（`1.2.0`）发布物仍可通过 `scripts/verify-release-artifacts.sh` 独立
  审计，布局、内嵌目标与宿主 `-version` 均符合发布包预期。
- 0.4.0 的构建机门禁可一条命令复跑，发布包可在 `make dist` 之后自动复核。
- 真机 GA 仍未闭合：W7、A9、A10 的阻塞与解除条件已写死，不存在“构建机
  全绿即完成”的口径。
