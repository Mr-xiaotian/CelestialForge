# pkg/units/time_test.go

> 📅 最后更新日期: 2026/11/17

> 源文件: `pkg/units/time_test.go`

## 作用

`units.HumanTime` 格式化输出的黑盒测试，使用外部测试包 `package units_test`。整个文件只有一个表驱动测试，验证"秒数 → `String()`"的转换结果。

## `TestHumanTime`

测试结构为匿名的表驱动用例切片，字段依次是名称、输入秒数、期望字符串、`wantErr`：

```go
tests := []struct {
	name    string
	time    float64
	wantStr string
	wantErr bool
}{
	{"", 97, "1m 37.00s", false},
	{"", 0, "0s", false},
	{"", 1008, "16m 48.00s", false},
	{"", 81, "1m 21.00s", false},
}
```

| 输入（秒） | 期望输出 | 覆盖点 |
|-----------|---------|--------|
| `97` | `1m 37.00s` | 分钟 + 带两位小数的秒 |
| `0` | `0s` | 零值走空结果兜底分支 |
| `1008` | `16m 48.00s` | 分钟数大于 10、整秒补 `.00` |
| `81` | `1m 21.00s` | 分钟 + 秒的一般组合 |

断言方式：

- 通过 `units.NewHumanTime(tt.time)` 构造后比较 `humanTime.String() != tt.wantStr`；
- 失败时用 `t.Errorf("NewHumanTime(%v) = %s, want %s", tt.time, humanTime, tt.wantStr)`，其中 `%s` 依赖 `HumanTime.String()` 输出；
- 用例名称都是空字符串，`t.Run` 会自动生成 `#00`～`#03` 的子测试名。

## 覆盖缺口

- `wantErr` 字段虽然声明在用例中，但测试体完全没有使用，因此该字段没有任何校验作用；`NewHumanTime` 本身也不会失败。
- 未覆盖 `Format` 的 `precision`、`showZero` 参数，以及天/小时单位、负数、`ParseHumanTime`。
- 未覆盖剩余秒为 0 时"不输出秒部分"的行为（如 `3600` → `1h`）。

## 运行方式

```bash
go test ./pkg/units/
```

## 关联文件

- [time.md](time.md) —— `HumanTime` 的实现与格式化规则
