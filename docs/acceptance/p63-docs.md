# P63 发布前文档包

> 分支：`p63-docs` · 基线：`origin/main` `09faafc` · 版本：`0.4.0`（未变更）
> 固定用例：`TestP63DocsContract`
> 关联记录：[P59 发布后回归](p59-post-release.md)、
> [P60 兼容性收尾](p60-win-android-compat.md)、
> [P61 发布回归](p61-release-regression.md)、
> [P62 兼容矩阵](p62-compat-roadmap.md)、[已知问题](../known-issues.md)

本轮只更新用户入口文档，不改数据面、配置 schema、CLI 默认值、指标名、
tracekit wire schema 或版本号。目标是把 0.4.0 发布后 P59–P62 的回归结果、
兼容矩阵和已知问题接到 README、快速上手与平台兼容说明。

## 1. 同步内容

| 文档 | 更新 |
|---|---|
| `README.md` | 平台状态补 `known-issues.md` 入口与 W7/A10 `BLOCKED`、A9 `NOT RUN`；Android fd 改为 `F_DUPFD_CLOEXEC`；文档地图标注 W-S/A-S 场景；发布章节说明 P59–P62 未升版本 |
| `docs/manual/quickstart.md` | 适用版本/回归入口更新；补 `contracts.md`、`known-issues.md`、`platform-smoke-matrix.md`；明确构建机 PASS ≠ 目标机 PASS |
| `docs/manual/README.md` | 手册状态行与快速索引补 P59–P63 入口 |
| `docs/PLATFORMS.md` | 同步 P60 fd CLOEXEC、零长度写保护、Wintun 空接收包 `io.ErrNoProgress`、短发送槽 `errWintunShortRing`；补 P62 19+23 场景矩阵 |

## 2. 事实核对

- 当前版本仍为 `0.4.0`：`cmd/tun-cake/main.go` 的 `var version` 未改，
  `VERSION` 文件与发布说明未变。
- `docs/platform-smoke-matrix.md` 含 19 项 W1–W8 / A1–A11 主表，以及 23 个
  issue #10/#11 场景（W-S1…W-S9、A-S1…A-S14）。
- 目标机状态不升级：Windows W7 `BLOCKED`、Android A10 `BLOCKED`、A9
  `NOT RUN`；构建机、交叉编译、模拟器或打包 PASS 不作为目标机 PASS。
- 文档链接均为相对路径，新增入口都能被 `TestDocsRelativeLinksAndAnchors`
  解析。

## 3. 验证

在 `main` `09faafc` 基线上执行：

```sh
gofmt -l .
bash -n scripts/*.sh
go build ./...
go vet ./...
go test ./... -count=1
go test ./tests/contract -count=1
```

结果：`gofmt` 干净，脚本语法通过，`go build`/`go vet` 通过，全部测试包
`ok`、0 FAIL；契约套件含新增 `TestP63DocsContract` 后保持全绿。

## 4. 结论

P63 文档包完成，README、快速上手、平台兼容说明与已知问题/回归入口一致；
版本和平台状态未变，可以只以 `p63-docs` 分支提交评审。
