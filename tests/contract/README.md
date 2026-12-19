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
| `cli_query_contract_test.go` | 配置优先级（文件 < flag）、`-socket ""`、`-metrics-listen` 回显、`version` 双写法、`connections`/`conntrack` 别名、帮助/位置参数、查询失败文案与 flows filter 边界 |
| `http_routes_contract_test.go` | `/healthz`、`/status`、`/metrics` 的状态码、Content-Type、`Cache-Control: no-store`、`/status` 顶层与嵌套 JSON 字段、405/`Allow`、HEAD 与 404 |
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
| `p67_mainline_iter_contract_test.go` | P67 主线迭代：`docs/acceptance/p67-mainline-iter.md` 的边界测试与验证结果，Wintun 大小写/近似名/版本位/规范 UUID/Windows 字段布局用例，README 长稳门禁命令修正，以及 CHANGELOG/RELEASE/ROADMAP/验收索引与 0.4.0/W7/A9/A10 不变式 |
| `p68_docs_onboarding_contract_test.go` | P68 新用户上手走查：`docs/install.md` 的 0.4.0 版本、manifest 位置、Windows `-metrics-listen`、demo APK 路径与 `com.medivhc.tuncake.demo` 包名；`docs/manual/cli.md` 的 `status` 文本/JSON 字段；README/索引记录与版本不变式 |
| `p69_bench_iter_contract_test.go` | P69 基准迭代：`docs/acceptance/p69-bench-iter.md` 的 5 次均值与对比锚点，`docs/benchmarks.md` §26 的同组数字，`docs/known-issues.md` 的 KI-01…KI-14/基准注意事项/v0.5 工作包映射，以及 CHANGELOG/RELEASE/ROADMAP/索引与 0.4.0 版本不变式 |
| `p70_product_flow_contract_test.go` | P70 安装到首次抓包的产品走查：`docs/acceptance/p70-product-flow.md` 的 Windows/Android 旅程、首次抓包判据、W-P1…W-P8/A-P1…A-P6 截图清单与全黑画面说明，`docs/install.md` §3.4/§4.6，`known-issues.md` 的 P70 复核，以及 CHANGELOG/RELEASE/ROADMAP/索引与 0.4.0/W7/A9/A10 不变式 |
| `deepen_11_platform_release_contract_test.go` | 深化-11 平台收尾：`docs/acceptance/deepen-11-platform-release.md` 的 Windows/Android 冒烟、TUN `e2e-tun` 与 quick soak 证据，`docs/contract.md` 的 CLI/HTTP 表面修复，以及 CHANGELOG/RELEASE/ROADMAP/release notes/验收索引与 0.4.0/W7/A9/A10 不变式 |
| `tc_next_platform_contract_test.go` | issue #10/#11 覆盖台账：19 个 canonical、23 个场景、17 个 W-I/A-I 安装行的 ID/状态/证据 token，目标机行保持 `BLOCKED`/`NOT RUN` 与解除条件，矩阵/安装清单/D5/验收索引/生成记录链接 |
| `p70_platform_closure_contract_test.go` | P70 平台收尾：`docs/acceptance/p70-platform-closure.md` 的 issue closed 状态、Windows/Android/TUN/soak 证据、W7/A9/A10 不变式，以及 CHANGELOG/RELEASE/ROADMAP/known-issues/矩阵/安装清单/验收索引/release notes 与 0.4.0/versionCode=7 不变式 |
| `p71_release_regression_contract_test.go` | P71 发布回归：`docs/acceptance/p71-release-regression.md` 的 `04b26a1` 基线、Windows zip/23 测试二进制、Android 1998/1998 与 AAR/APK/versionCode、TUN 四场景、600 s soak 及与 P70 的对比，W7/A9/A10 保持 BLOCKED/NOT RUN/BLOCKED，以及 CHANGELOG/RELEASE/ROADMAP/known-issues/验收索引与 0.4.0 不变式 |
| `p72_win_android_acceptance_contract_test.go` | P72 Windows/Android 跨平台验收：`docs/acceptance/p72-par-win-android-acceptance.md` 的 `f0d824f` 基线、Windows zip 4,535,452 B/24 测试二进制、Android AAR/APK/1996+1998 与 versionCode=7、与 P71 对比，W7/A9/A10 保持 BLOCKED/NOT RUN/BLOCKED，生成记录稳定状态词与 0.4.0 不变式 |
| `p73_v05_01_trace_cache_config_contract_test.go` | P73 V05-01 trace 缓存配置面：`-trace-capacity`/`-trace-flush` 默认值与环境变量覆盖、dry-run/`-run` 启动前非法值校验与文案、`<1ms` flush 钳制告警、仅内存/落盘生命周期与 8 MiB 轮转测试，文档/验收记录/契约索引与 0.4.0/W7/A9/A10 不变式 |
| `p74_v05_02_trace_cache_observability_contract_test.go` | P74 V05-02 trace 缓存可观测：`status` JSON `trace` 字段与 `/status` 一致、`/metrics` 13 个 `tun_cake_trace_*` 指标 TYPE/值/HELP、无快照时仅 build_info/up 0、与 `tracekit.Stats()` 对账（容量/丢弃/截断/rejected/WriteErrors/Segments）、`-trace-dir ""` 磁盘 0、宿侧只读目录扫描文件数/字节数、表格追加行与 0.4.0/W7/A9/A10 不变式 |
| `p73_platform_contracts_bench_contract_test.go` | P73 Windows/Android 契约与基准基线：`docs/acceptance/p73-par-win-android-contract-bench.md` 的 `e144388` 基线、Windows zip 4,551,689 B/111 条目/24 测试二进制/12.872 s、Android AAR/APK 8,623,713 B/1998+1998/fd 112→114→120/96.666 s 与 versionCode=7、`docs/benchmarks.md` §27 口径与 P72 对比，W7/A9/A10 保持 BLOCKED/NOT RUN/BLOCKED，生成记录稳定状态词与 0.4.0 不变式 |
| `p75_v05_03_trace_export_contract_test.go` | P75 V05-03 trace export：真实二进制验证 `trace export` 帮助/错误前缀与退出码 2/1/0、`--dir`/`--file` 选择与显式 `--file` 不混入 `./out`、事件/级别/时间/ID/KV 过滤、`json-array`/`csv`/`logfmt` 与空结果契约、`--limit`/`--skip-bad`、输入只读/mtime 与 `-o` 重叠保护，以及版本 `0.4.0` 和 W7/A9/A10/文档索引不变式 |
| `p74_v05_02_trace_cache_observability_contract_test.go` | P74 V05-02 trace 缓存可观测：`status` JSON `trace` 字段与 `/status` 一致、`/metrics` 13 个 `tun_cake_trace_*` 指标 TYPE/值/HELP、无快照时仅 build_info/up 0、与 `tracekit.Stats()` 对账（容量/丢弃/截断/rejected/WriteErrors/Segments）、`-trace-dir ""` 磁盘 0、宿侧只读目录扫描文件数/字节数、表格追加行与 0.4.0/W7/A9/A10 不变式 |
| `p74_par_win_android_contract_docs_test.go` | P74 Windows/Android 契约与验收基线：`docs/acceptance/p74-par-win-android-contract-docs.md` 的 `51fb7b0`/`42274b1` 基线、Windows zip 4,574,057 B/113 条目/24 测试二进制/13.840 s、Android AAR/APK 8,623,705 B/1998+1997/fd 112→117→120/96.828 s 与 versionCode=7、`docs/benchmarks.md` §28 口径、V05-01 被覆盖文档恢复与 P73 §3.31/§1.41 顺延，W7/A9/A10 保持 BLOCKED/NOT RUN/BLOCKED，生成记录稳定状态词与 0.4.0 不变式 |
| `p75_par_win_android_contract_bench_test.go` | P75 Windows/Android 契约与基准基线：`docs/acceptance/p75-par-win-android-contract-bench.md` 的 `2993d45`/`b38242b` 基线、Windows zip 4,599,906 B/115 条目/24 测试二进制/14.360 s、Android AAR 4,393,689 B/脚本 4,393,768 B、APK 8,623,721 B/561+1998/fd 110→110→119/113.277 s 与 versionCode=7、`docs/benchmarks.md` §29 口径、V05-02 被覆盖文档恢复与 P74 §3.33/§1.43 顺延，W7/A9/A10 保持 BLOCKED/NOT RUN/BLOCKED，生成记录稳定状态词与 0.4.0 不变式 |
| `p76_par_win_android_contract_bench_test.go` | P76 Windows/Android 契约与基准基线：`docs/acceptance/p76-par-win-android-contract-bench.md` 的 `ce25132`/`1e4d520` 基线、Windows zip 4,655,909 B/117 条目/25 测试二进制/11.242 s、Android AAR 4,393,446 B/脚本 4,393,409 B、APK 8,623,497 B/1718+1957/fd 110→117→120/72.522 s 与 versionCode=7、`docs/benchmarks.md` §30 口径、V05-03 被覆盖文档恢复与 P75 §3.35/§1.45 顺延，W7/A9/A10 保持 BLOCKED/NOT RUN/BLOCKED，生成记录稳定状态词与 0.4.0 不变式 |
| `p77_par_platform_contract_test.go` | P77 Windows/Android 平台验收与契约刷新：`docs/acceptance/p77-par-platform.md` 的 `7ea2803` 基线、Windows zip 4,689,220 B/119 条目/25 测试二进制/15.221 s、Android AAR 落盘 4,393,790 B/脚本 4,393,652 B、APK 8,623,465 B/2096+1998/fd 110→110→119/64.688 s 与 versionCode=7，`docs/benchmarks.md` §31 口径，V05 设计 §6 平台矩阵缺口刷新（V05-04、AAR/CLI 边界、x86_64 模拟器、Linux/arm64/macOS/未验证 ABI），W7/A9/A10 保持 BLOCKED/NOT RUN/BLOCKED，生成记录稳定状态词与 0.4.0 不变式 |
| `p78_par_platform_contract_test.go` | P78 Windows/Android 平台验收与契约刷新：`docs/acceptance/p78-par-platform.md` 的 `57fbf0e`/恢复提交 `a10c467` 基线、Windows zip 4,721,813 B/121 条目/25 测试二进制/13.452 s、Android AAR 最终落盘 4,393,614 B/脚本 4,393,704 B、APK 8,623,417 B/1998+1998/fd 112→114→119/82.042 s 与 versionCode=7，`docs/benchmarks.md` §32 口径，V05 设计 §6 平台矩阵缺口刷新（V05-02、V05-05 `--runtime FILE`/`tun-cake.runtime/v1`/`counter_reset`/`sequence_gap`/`sequence_missing`/golden-runtime、AAR/CLI 边界、x86_64 模拟器、Linux/arm64/macOS/未验证 ABI），W7/A9/A10 保持 BLOCKED/NOT RUN/BLOCKED，生成记录稳定状态词与 0.4.0 不变式 |
| `p79_par_platform_contract_test.go` | P79 Windows/Android 平台验收与契约刷新：`docs/acceptance/p79-par-platform.md` 的 `2f58f0c`/恢复提交 `2d6ae38` 基线、Windows zip 4,744,420 B/123 条目/25 测试二进制/19.380 s、Android AAR 最终落盘 4,394,374 B/脚本 4,394,413 B、APK 8,624,161 B/1998+1998/fd 112→115→121/108.323 s 与记录内 versionCode=7，`docs/benchmarks.md` §34 口径，P78 平台 §3.39/§1.49/§32 恢复与 P78 V05-06 §3.40/§1.50/§33 顺延，P79 平台 §3.42/§1.52 重排（P80 恢复 P79 V05-07 §3.41/§1.51），V05 设计 §6 平台矩阵缺口刷新，W7/A9/A10 保持 BLOCKED/NOT RUN/BLOCKED，live 源码 0.5.0/versionCode=8 不变式 |
| `desktop_package_contract_test.go` | P47 桌面端打包：`build-desktop.sh` 的 Windows/macOS 目标、PE/Mach-O 校验、`desktop-manifest.txt/.json` 清单、Makefile 入口、RELEASE/PLATFORMS 互链，以及 CHANGELOG 的 P45–P47 条目 |
| `windows_e2e_contract_test.go` | Windows E2E 指标正则与 daemon `/metrics` 渲染一致（含 `1e+06` 大计数边界） |
| `tun_fd_contract_test.go` | Android fd 公共契约（linux/android）：`OpenFD` 参数校验、零 MTU 回退、裸 IP 帧边界、短缓冲不消费、dup 所有权与 CLOEXEC、空写拒绝、Close 幂等并解除阻塞 |
| `tun_windows_contract_test.go` | Wintun 公共契约（windows）：适配器名长度在加载驱动前被拒绝 |
| `tun_android_contract_test.go` | Android 公共契约（android 编译）：`Open` 返回 `ErrUnsupported` 并提示 `VpnService.establish() + OpenFD` |
| `session_contract_test.go` | `Supervisor` 注入契约：Source/Sink 工厂收到当前代际 device、重建保留配置并重新创建工厂、取消关闭当前 device |
| `obs_contract_test.go` | 连接生命周期计数：新连接、ConnTimeout 空闲关闭（不重复计数）、超时后同一五元组返回开启新代际且不增加 classify miss |
| `i5_netlink_contract_test.go` | W-I5 车队面：`/healthz` 文本兼容、JSON 变体、`/health`、`/version`、三个指标别名，以及 `netlink demo` 的真实 tun-cake/五个替身标记、故障检出与重派发 |

CLI 测试在 `TestMain` 中构建两个二进制；`-h`/未知 flag 的退出码与 Go
`flag` 包的默认语义一致（`0` / `2`），配置错误统一为 `1`。
| `p76_v05_04_golden_corpus_local_test.go` | P76 V05-04 本地 golden harness：校验 `tests/contract/testdata/v05/golden/manifest.json` 的 vendored tracekit `0.3.0`/输入 SHA-256，按 `.cmd` 运行真实二进制逐字节比较 `json-array`/`csv`/`logfmt` 与 `count/sum/avg/p95` golden（显式 `V05_GOLDEN_UPDATE=1` 或 `-update-v05-golden` 更新），并覆盖 `--agg-field/--group-by/--top` 校验与退出码；文档契约见 `p76_v05_04_trace_export_golden_contract_test.go` |
| `p77_v05_05_runtime_jsonl_contract_test.go` | P77 V05-05 运行时 JSONL 对齐：真实二进制验证 `trace export --runtime FILE` 独立选择 `tun-cake.runtime/v1`（不与 `--dir`/`--file` 混扫）、`trace_id`/时间窗/`--last` 对齐、`counter_reset` 与 `sequence_gap`/`sequence_missing`、三格式固定字段顺序/CSV 表头、`--limit`/`--skip-bad`/坏行与 schema 错误、`--agg` 运行时字段/默认 `global.packets`/`--group-by`/`--top`、只读输入与 `-o` 重叠保护、退出码 `2/1/0`，以及版本 `0.4.0`/W7/A9/A10/文档索引不变式；golden harness `TestP77LocalV0505RuntimeGoldenCorpus` 校验 `tests/contract/testdata/v05/golden-runtime/manifest.json` 输入 SHA-256 并逐字节比较 `.cmd` 输出（显式 `V05_RUNTIME_GOLDEN_UPDATE=1` 或 `-update-v05-runtime-golden` 更新） |
| `p78_v05_06_performance_capacity_contract_test.go` | P78 V05-06 性能与容量守卫：固定默认容量 32768 与上限 `1<<20`、`BenchmarkTraceHotPath` 的 off/32768/65536/flush 用例、`TestPerfRegressionBudget` 既有 6 项与 trace 32768/65536 预算（6000 ns/op）及 0 allocs/op 断言、`TestTraceCapacityGuard` 回绕前后 0 allocs 与仅内存计数、容量/内存上限文档（360 B 槽位、11.25/22.5/360 MiB、`-trace-dir ""` 零磁盘/无 flush goroutine）、`docs/benchmarks.md` §33 与验收记录/CHANGELOG/RELEASE/ROADMAP/known-issues/验收索引，以及版本 `0.5.0`/Android `versionCode=8`/W7/A9/A10 不变式 |
| `p79_v05_07_docs_migration_release_contract_test.go` | P79 V05-07 文档、迁移、发布与 tracekit 重新固定：README/manual/observability/troubleshooting/CLI 的 trace 口径一致（`-trace-capacity`/`-trace-flush`、`status.trace`/`tun_cake_trace_*`、`trace export --runtime`、容量/内存上限），新增并链接 `release-notes/0.5.0.md`、`migration-0.5.0.md` 与 0.5.0 清单（`versionCode=8`），vendored tracekit 与上游 `v0.5.0` 一致且 V05-04 golden 不变，Linux GA 与 W7/A9/A10 BLOCKED/NOT RUN/BLOCKED 口径不变 |
| `p80_v05_08_platform_evidence_contract_test.go` | P80 V05-08 平台闭环证据工具：`docs/acceptance/p80-v05-08-platform-evidence.md` 与 `v05-platform-evidence-schema.md`，`scripts/v05-platform-evidence.sh preflight` 仅输出 READY/BLOCKED/NOT RUN 且不升级状态，`validate` 校验 W7/A9/A10 证据 bundle（机器、0.5.0 + SHA-256、命令、时间戳、原始日志 token），拒绝缺证据/synthetic PASS，恢复 P79 V05-07 §3.41/§1.51 记录与 P79 平台 §3.42/§1.52 编号，版本 0.5.0/versionCode=8 与 W7/A9/A10 BLOCKED/NOT RUN/BLOCKED 不变 |
