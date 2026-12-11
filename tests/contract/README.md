# 契约测试

固定**用户可见契约**，改动即视为不兼容：

```sh
go test ./tests/contract -count=1 -v
```

| 文件 | 契约 |
|---|---|
| `config_contract_test.go` | `config.Default()` 默认值、`Validate` 接受/拒绝边界、枚举 CLI 拼写、`RateBits→RateBytes`、`Config.String()` 关键 token |
| `engine_contract_test.go` | 空引擎惰性、nil/畸形包拒绝、FIFO 与计数、`Drain`、整形 `NextDeadline`、`Reconfigure` 先验证后生效、trace 事件顺序 |
| `cli_contract_test.go` | 真实构建 `cmd/tun-cake` / `bench/cmd/tun-cake-bench`，验证 dry-run 输出、退出码、错误措辞、bench JSON 字段与 `-repeat` 数组 |

CLI 测试在 `TestMain` 中构建两个二进制；`-h`/未知 flag 的退出码与 Go
`flag` 包的默认语义一致（`0` / `2`），配置错误统一为 `1`。
