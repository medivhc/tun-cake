# 桌面端打包：Windows / macOS（P47）

> 更新：2026-12-13 · 分支 `p47-desktop-package`
> 上游入口：[`RELEASE.md`](RELEASE.md) §2 · 平台矩阵：[`PLATFORMS.md`](PLATFORMS.md)
> 相关：[`platform-smoke.md`](platform-smoke.md)（W1–W8 / A1–A11）

`make dist` 仍然是一次构建 Linux、macOS、Windows 和 Android 的总入口。
P47 在它之上增加了一个**桌面端聚焦**的打包入口，方便只关心 Windows/macOS
的发布、CI 或本地验证：

```bash
make desktop
# 等价于：
scripts/build-desktop.sh
```

它复用 `scripts/release.sh` 的可复现归档逻辑（`TZ=UTC`、
`SOURCE_DATE_EPOCH`、`zip -qrX`、GNU tar 的 `--sort=name --mtime`），只把
目标限定为桌面平台，并在归档后增加 PE / Mach-O、成员清单和
`wintun.dll` 排除检查，最后生成独立的产物清单。

## 1. 产物

默认输出到 `dist/desktop/`：

```text
tun-cake-<version>-windows-amd64.zip
tun-cake-<version>-darwin-amd64.tar.gz
tun-cake-<version>-darwin-arm64.tar.gz
SHA256SUMS
release-manifest.txt        # release.sh 生成，覆盖本次全部目标
desktop-manifest.txt        # P47：桌面端产物清单（key=value）
desktop-manifest.json       # P47：同上的机器可读版本
```

只构建一个平台：

```bash
scripts/build-desktop.sh --os windows
scripts/build-desktop.sh --os macos
scripts/build-desktop.sh --check          # 不重建，只校验已有归档并重写清单
scripts/build-desktop.sh --out /tmp/desktop --version 0.3.0
```

`--check` 适合在 CI 下载 release artifact 后复核，或在发布前确认
`dist/desktop/` 没有被手工替换。`.github/workflows/release.yml` 在
`make dist` 之后执行 `scripts/build-desktop.sh --check --out dist`，并把
`desktop-manifest.txt` / `desktop-manifest.json` 与 `SHA256SUMS`、
`release-manifest.txt` 一起上传。

## 2. 产物清单

`desktop-manifest.txt` 采用与 `release-manifest.txt` 相同的 `key=value`
风格；每个归档是一组连续条目：

```text
name=tun-cake-desktop
version=0.3.0
commit=<short-sha>
go=go1.23.1
targets=windows/amd64 darwin/amd64 darwin/arm64
artifact_count=3

artifact=tun-cake-0.3.0-windows-amd64.zip
artifact_os=windows
artifact_arch=amd64
artifact_format=zip
artifact_bytes=...
artifact_sha256=...
artifact_executable=bin/tun-cake.exe
artifact_executable=bin/tunbench.exe
artifact_companion=WINDOWS.txt
artifact_companion=scripts/smoke-windows.ps1
artifact_companion=scripts/e2e-windows.ps1
artifact_verify=PE32+ amd64; wintun.dll absent
artifact_note=wintun.dll is not bundled; real Wintun traffic remains BLOCKED
```

macOS 条目使用 `artifact_format=tar.gz`，可执行文件没有 `.exe`，
`artifact_verify` 记录 `Mach-O 64-bit amd64` 或 `Mach-O 64-bit arm64`。
`desktop-manifest.json` 含同样的 `artifacts[]` 字段，便于脚本解析：

```json
{
  "name": "tun-cake-desktop",
  "version": "0.3.0",
  "targets": ["windows/amd64", "darwin/amd64", "darwin/arm64"],
  "artifacts": [
    {
      "name": "tun-cake-0.3.0-windows-amd64.zip",
      "os": "windows",
      "arch": "amd64",
      "format": "zip",
      "sha256": "...",
      "executables": ["bin/tun-cake.exe", "bin/tunbench.exe"],
      "verify": "PE32+ amd64; wintun.dll absent"
    }
  ]
}
```

`artifact_bytes` / `artifact_sha256` 与 `SHA256SUMS` 由同一批文件计算，
任一归档被替换都会导致清单或 `sha256sum -c` 失败。

## 3. 校验项

| 检查 | Windows zip | macOS tar.gz |
|---|---|---|
| 归档存在且 `SHA256SUMS` 通过 | 是 | 是 |
| 必需成员（`bin/tun-cake[.exe]`、`bin/tunbench[.exe]`、README/CHANGELOG） | 是 | 是 |
| 文档与配置（`docs/RELEASE.md`、`docs/PLATFORMS.md`、`configs/tun-cake.example.json`） | 是 | 是 |
| 平台可执行格式 | PE32+ / amd64 | Mach-O 64-bit / 对应 CPU |
| Go build info 可读（`go version -m`） | 是 | 是 |
| `wintun.dll` 不得打包 | 是 | 不适用 |
| `WINDOWS.txt` 说明 DLL/管理员权限 | 是 | 不适用 |
| 归档内容与 `release.sh` 一致 | 是 | 是 |

Windows `WINDOWS.txt`、`scripts/smoke-windows.ps1` 与
`scripts/e2e-windows.ps1` 随 zip 提供；`wintun.dll` 由操作者按自己的
Windows 架构/许可证放置，不进入归档。

## 4. 状态口径

| 范围 | 状态 | 说明 |
|---|---|---|
| Windows `windows/amd64` 归档 | **PASS（打包）** | 可复现 zip、PE32+/amd64、成员和 DLL 排除检查 |
| macOS `darwin/amd64` / `darwin/arm64` 归档 | **PASS（打包）** | 交叉编译、Mach-O 校验；仅证明 CLI/tunbench 可构建/启动 |
| 真实 Windows Wintun 转发 | **BLOCKED** | 需要 Windows 10/11、管理员权限、匹配的 `wintun.dll`；见 `platform-smoke.md` W7 |
| macOS 数据面 | **BLOCKED** | `tunio.Open` 仍返回 `ErrUnsupported`，没有 utun 后端 |
| Windows 安装/升级 | **BLOCKED** | 需要目标 Windows 主机执行 `platform-install-smoke.md` 的 W-I* |

打包 PASS 不等于平台验收 PASS；本轮没有把任何真实设备项写成 PASS。

## 5. 复现

```bash
# 桌面端全量（默认）
scripts/build-desktop.sh

# 只构建 Windows，或只构建 macOS
scripts/build-desktop.sh --os windows
scripts/build-desktop.sh --os macos

# 校验已有归档并重写清单
scripts/build-desktop.sh --check

# 总发布入口仍然可用
make dist ANDROID=0 OUT=/tmp/tun-cake-dist
```

生成后可直接核对：

```bash
cd dist/desktop
sha256sum -c SHA256SUMS
grep '^artifact=' desktop-manifest.txt
python3 -m json.tool desktop-manifest.json >/dev/null
```
