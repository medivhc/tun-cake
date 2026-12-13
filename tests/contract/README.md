# 契约测试

固定**用户可见契约**，改动即视为不兼容：

```sh
go test ./tests/contract -count=1 -v
```

| 文件 | 契约 |
|---|---|
| `config_contract_test.go` | `config.Default()` 默认值、`Validate` 接受/拒绝边界、枚举 CLI 拼写、`RateBits→RateBytes`、`Config.String()` 关键 token |
| `engine_contract_test.go` | 空引擎惰性、nil/畸形包拒绝、FIFO 与计数、`Drain`、整形 `NextDeadline`、`Reconfigure` 先验证后生效、trace 事件顺序 |
| `tun_contract_test.go` | `TUNSource`/`TUNSink` 的 nil 与空 buffer 拒绝、帧读写与 `Len`/`Info` 重置、零长帧/短帧/满缓冲读、读错误不发布半帧、`io.ErrShortBuffer`/`ErrShortWrite`、空帧写与设备多报字节、设备错误透传、`Open` 预校验（MTU 1/60/67）、默认名与事件位 |
| `classify_contract_test.go` | 畸形包拒绝、besteffort/3/4/8/precedence tin 表与 DSCP 映射、IPv4 选项/总长/分片/TCP 偏移/无端口边界、IPv6 DSCP/ECN/端口/wash/哈希、`TinOrder` 防御性拷贝、八种 flow mode 的哈希组合、五元组/方向稳定性、wash、fwmark/priority 优先级表、nil hasher、ACK 过滤请求 TCP |
| `aqm_contract_test.go` | `Params.Configure` 目标/间隔自动调节、`ControlLaw`/`InvSqrt` 数值、首个超 target 包仍交付、bulk-flow 门限、拥塞丢弃、ECN 标记、BLUE 随机丢弃与队列空/满状态机、枚举 ABI |
| `conntrack_contract_test.go` | 新流 miss / 旧流 hit、flow 身份与计数器、各 flow mode 的聚合/隔离行数、TCP/UDP/ICMP/ICMPv6/未知协议行、`FirstSeen`/`LastSeen`/age/idle、`ConnTimeout` 边界与 0 值、活跃行不受保留期隐藏、负超时拒绝、多连接隔离、`Reconfigure` 保留连接表 |
| `cli_contract_test.go` | 真实构建 `cmd/tun-cake` / `bench/cmd/tun-cake-bench`，验证 dry-run 输出、退出码、错误措辞、bench JSON 字段与 `-repeat` 数组 |
| `p67_contract_surface_test.go` | P67 CLI 与 HTTP 对外契约：dry-run/version/help 输出与退出码、配置文件优先级、非法查询参数、无 daemon 的连接错误、临时 Unix socket 上的 `status`/`flows` table+JSON、`/metrics`/`/healthz`/`/status` 的 200/503/405/404 与 JSON 字段、关键指标值，并校验 `docs/contract.md` 覆盖这些表面 |
| `cli_surface_contract_test.go` | P67 CLI 补充面：`version`/`-version` 一致、`flows` 别名、`-h`/`help` 输出通道、`-json` 覆盖 `-format`、flows 过滤边界、`-state` 大小写、socket 失败 exit 1、缺失配置文件 |
| `http_surface_contract_test.go` | P67 HTTP 补充面：精确路由 404、四写方法 405 + `Allow`、`/healthz`/`/status`/`/metrics` 生命周期与头、`/status` JSON 字段、查询串、HEAD 无正文、服务端超时 |
| `contract_doc_surface_test.go` | `docs/contract.md` 覆盖 CLI 命令、HTTP 端点、状态码与 P67 测试文件名 |
| `p67_cli_contract_test.go` | P67 实时 query 契约：临时 Unix socket 发布快照后，`status -json` 的 version/pid/socket/config/global/tins/队列/流计数、table 表头、`flows` 的 limit/sort/tin/state/active/min-qlen、`connections`/`conntrack` 别名，以及版本一致性、配置缺失、死 socket、非法 format/sort、多余参数、`help` 未知命令的退出码与 stderr 前缀 |
| `p67_http_contract_test.go` | P67 HTTP 精确契约：首份快照前 `/healthz`/`/status` 503 与错误 body、`/metrics` 200/up=0，`405`+`Allow`、未知路由 `404`；发布后 `/status` 顶层键与字段值、`/metrics` 计数/tin/直方图，以及 `HEAD /status` 的空 body/媒体类型 |
| `p67_cli_http_contract_test.go` | P67 表驱动补充契约：`version`/`-version` 单行 semver、scoped help 的 stdout/stderr 归属、8 组退出码与 stderr 前缀、`-json` 覆盖 `-format`、8 组 `status`/`flows` 过滤与排序、`connections`/`conntrack` 别名等价、`status -json` 与 `/status` 逐字节一致；HTTP 三路由 × GET/HEAD/5 种非法方法、`Allow`/`Cache-Control`/`Content-Type`、首快照前后 body 与错误体、版本标签转义、无监听器可服务 |
| `metrics_contract_test.go` | `/metrics` 文本暴露面：必需指标族与其 TYPE/HELP、枚举标签、队列深度/丢包率公式、RTT 直方图累计桶与 `_sum`/`_count`、无快照时 `up=0`、`/status` JSON 新字段；并校验 `observability.md` 列出全部指标族 |
| `trace_docs_contract_test.go` | trace 事件词汇与文档一致：`internal/trace` 的 16 个事件名必须出现在 `README.md`、`observability.md`、`troubleshooting.md` |
| `tracekit_vendored_version_test.go` | `third_party/tracekit` 与 `VERSION` 一致：`tracekit.Version == VERSION`、`go.mod` 保留本地 `replace`、vendored README 提到同一版本，并存在 `version.go` |
| `docs_links_contract_test.go` | Markdown 相对链接与锚点：所有本地目标文件存在，`#fragment` 命中 GitHub 风格标题锚点（含重复标题 `-1`/`-2` 与显式 `<a name>`/`<a id>`）；跳过围栏代码、行内代码、HTML 注释、`third_party` 与构建目录 |
| `release_notes_contract_test.go` | 发布说明与索引跟当前版本一致：`docs/release-notes/<version>.md`、CHANGELOG 段、索引与 README/RELEASE 链接不漂移 |
| `vendor_gate_contract_test.go` | vendored tracekit 漂移门禁存在：`UPSTREAM` 为 commit、`VERSION`/`version.go` 一致、校验脚本优先 tag 并回退 commit，`make vendor-check`、release-checklist `vendor-pin` 与 CI `vendored-tracekit` job 都调用它，且 `p*-*` 分支会触发 CI |
| `platform_contract_test.go` | 平台矩阵与验收资产一致：README/PLATFORMS 行、windows/android CI job、`tunio`/`mobile` build tag、`e2e-windows.ps1`/`e2e-android.sh`/平台验收 runbook 存在且含关键断言 |
| `platform_smoke_contract_test.go` | `docs/platform-smoke.md` 结构、状态词、Windows/Android 行数、W7/A8/A9 阻塞项、`scripts/...` 引用和命名的 Go 测试必须存在 |
| `platform_install_smoke_contract_test.go` | `docs/platform-install-smoke.md` 结构、当前版本与 Android `versionCode`、安装脚本，以及它与 platform-smoke/release-notes/migration 的互链 |
| `android_emulator_contract_test.go` | P42 x86_64 模拟器入口：双 ABI 构建、AVD 启动/授权、复用 `e2e-android.sh` 关键路径、报告路径与 Makefile 目标，文档保留模拟器 PASS 证据 |
| `android_emulator_boundaries_test.go` | P53 预检边界：`--serial` 复用只要求 adb/APK，不要求 emulator/AVD；`--data-image` 的磁盘守卫检查镜像所在文件系统 |
| `android_e2e_status_contract_test.go` | `docs/android-e2e.md` 对照 issue #11 的状态台账：结论速览、已覆盖/未覆盖/下一步、PASS（模拟器）/BLOCKED/NOT RUN 口径，以及与 acceptance/PLATFORMS/platform-smoke 的互链 |
| `acceptance_board_contract_test.go` | `docs/acceptance/README.md` 跨平台看板：Linux/macOS/Windows/Android 行、已知状态、platform-smoke/platform-install-smoke/android-e2e 链接，结果索引含 P41/P40/P38 |
| `windows_build_contract_test.go` | Windows 构建/打包入口与 zip 产物：`smoke-windows-build.sh`、`smoke-windows.ps1`、PE/`wintun.dll`/`WINDOWS.txt` 检查 |
| `p48_win_smoke_revive_contract_test.go` | P48 Windows 冒烟复兴：`platform-smoke.md` 的分支/提交/检查状态/产物摘要、P43/P44 资产存在性，以及 CHANGELOG/ROADMAP/验收索引记录 |
| `p55_release_prep_contract_test.go` | P55 0.4.0 发布准备：`smoke-platforms.sh` 的 Windows/Android 入口与报告、Makefile 目标、`release-checklist.md` 各门禁、issue #10/#11 状态词与文档互链 |
| `p56_win_android_acceptance_contract_test.go` | P56 Windows/Android 验收：验收脚本与 Makefile 目标、`docs/acceptance-windows.md`/`acceptance-android.md` 结构、W7/A10 BLOCKED 与 A8 SKIP 口径、验收索引/CHANGELOG/ROADMAP 记录，以及版本引用一致性 |
| `p59_post_release_contract_test.go` | P59 发布后回归：`docs/acceptance/p59-post-release.md` 的契约/冒烟结果与 W7/A10 BLOCKED、A5/A8 SKIP 口径，ROADMAP §3.1 的 v0.5 缓存/批量导出草案，以及 CHANGELOG/验收索引记录 |
| `p60_platform_compat_contract_test.go` | P60 Win/Android 兼容性收尾：Wintun 空包/短 send-ring 防御、Android fd CLOEXEC/空写保护、主机测试名称、Windows/Android 构建机结果，以及 W7/A9/A10 状态口径 |
| `p61_release_regression_contract_test.go` | P61 0.4.0 发布回归：`docs/acceptance/p61-release-regression.md` 的构建/测试/版本/冒烟结果、`docs/known-issues.md` 的 KI 条目与关闭规则，以及 CHANGELOG/RELEASE/ROADMAP/验收索引/README 入口 |
| `p62_compat_roadmap_contract_test.go` | P62 兼容回归矩阵与 v0.5 拆解：`testdata/p62_platform_compat_snapshot.json` 与矩阵 §2（19 项）/§2.1+§2.2（23 个 W-S/A-S 场景）逐行比对，固定 W7/A9/A10 状态、V05-01…V05-08、M0–M3 与文档入口 |
| `p63_docs_contract_test.go` | P63 发布前文档包：README/quickstart/manual 索引/PLATFORMS 的 P59–P62 回归入口、`F_DUPFD_CLOEXEC`、Wintun 空包/短槽语义、19+23 场景矩阵、W7/A10 BLOCKED 与 A9 NOT RUN 口径，以及 0.4.0 版本不变式 |
| `p64_platform_support_contract_test.go` | P64 Wintun 适配器身份：确定性 v5 GUID/命名空间/大小写折叠、`CreateAdapter` 不再传 `nil`、平台说明与矩阵注记、W-S3/W-S8 仍 BLOCKED、A9/A10 与 0.4.0 版本不变式 |
| `p65_mainline_refresh_contract_test.go` | P65 主线续段：最新 `main` 的 Windows/Android 验收记录、A8 模拟器 8 阶段与流量计数、0.4.x 发布清单/平台说明/矩阵刷新，以及 W7/A9/A10 与版本不变式 |
| `p66_release_iter_contract_test.go` | P66 发布迭代：`docs/acceptance/p66-release-iter.md` 的回归结果，README 的 1–7 旅程顺序、`2.1 命令速查` 与锚点，CHANGELOG/RELEASE/ROADMAP/验收索引入口，以及 0.4.0 版本不变式 |
| `desktop_package_contract_test.go` | P47 桌面端打包：`build-desktop.sh` 的 Windows/macOS 目标、PE/Mach-O 校验、`desktop-manifest.txt/.json` 清单、Makefile 入口、RELEASE/PLATFORMS 互链，以及 CHANGELOG 的 P45–P47 条目 |
| `windows_e2e_contract_test.go` | Windows E2E 指标正则与 daemon `/metrics` 渲染一致（含 `1e+06` 大计数边界） |
| `tun_fd_contract_test.go` | Android fd 公共契约（linux/android）：`OpenFD` 参数校验、零 MTU 回退、裸 IP 帧边界、短缓冲不消费、dup 所有权与 CLOEXEC、空写拒绝、Close 幂等并解除阻塞 |
| `tun_windows_contract_test.go` | Wintun 公共契约（windows）：适配器名长度在加载驱动前被拒绝 |
| `tun_android_contract_test.go` | Android 公共契约（android 编译）：`Open` 返回 `ErrUnsupported` 并提示 `VpnService.establish() + OpenFD` |
| `session_contract_test.go` | `Supervisor` 注入契约：Source/Sink 工厂收到当前代际 device、重建保留配置并重新创建工厂、取消关闭当前 device |
| `obs_contract_test.go` | 连接生命周期计数：新连接、ConnTimeout 空闲关闭（不重复计数）、超时后同一五元组返回开启新代际且不增加 classify miss |

CLI 测试在 `TestMain` 中构建两个二进制；`-h`/未知 flag 的退出码与 Go
`flag` 包的默认语义一致（`0` / `2`），配置错误统一为 `1`。
