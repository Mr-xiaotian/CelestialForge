# pkg/units/bytes.go

> 📅 最后更新日期: 2026/11/17

> 源文件: `pkg/units/bytes.go`

## 作用

定义 `HumanBytes` 类型，用 `int64` 保存字节数，并在 `String()` 中转换成人类可读的大小文本（如 `1GB 512MB`）。同时提供算术方法、构造/解析函数。仓库内 `pkg/file` 的大小统计与重复文件报告都使用该类型。

单位采用二进制口径：`1KB = 1024B`，`1MB = 1024KB`，依此类推到 `TB`，没有 `PB`。

## 类型与包级变量

```go
type HumanBytes int64
```

| 变量 | 内容 |
|------|------|
| `unitNames` | `[]string{"B", "KB", "MB", "GB", "TB"}`，按从小到大排列 |
| `unitMap` | 单位到字节数的映射：`B=1`、`KB=1024`、`MB=1024²`、`GB=1024³`、`TB=1024⁴` |
| `parseRe` | ``regexp.MustCompile(`(\d+(?:\.\d+)?)([A-Za-z]+)`)``，供 `ParseHumanBytes` 使用 |

## `String()` 的输出规则

```go
func (h HumanBytes) String() string
```

1. `h <= 0` 时直接返回 `"0B"`（负数和零都归一为 `0B`）。
2. 从 `TB` 到 `B` 逐级判断：只要剩余字节数 `>=` 当前单位，就用整数除法取出该单位的系数，拼接 `"<系数><单位>"`，再把余数留给后续单位。
3. 各段用单个空格连接，因此结果形如 `1GB 512MB`、`1TB 1KB`。

结果特点：

- **只有整数**，不会输出 `1.5KB` 这类小数；`1536` 输出 `1KB 512B`。
- **不输出值为 0 的单位**；`1048576` 输出 `1MB`，不是 `1MB 0KB 0B`。
- 段数最多 5 段（TB/KB 这类跨级组合也会保留中间非零单位，例如 `1TB 1KB`）。
- 每个单位都是下一单位的整数倍，因此除法没有精度损失。

| 输入字节数 | `String()` |
|-----------|-----------|
| `-5` | `0B` |
| `0` | `0B` |
| `1` | `1B` |
| `1023` | `1023B` |
| `1536` | `1KB 512B` |
| `1048576` | `1MB` |
| `1610612736` | `1GB 512MB` |
| `1099511628800` | `1TB 1KB` |

## 方法

| 方法 | 签名 | 说明 |
|------|------|------|
| `String` | `func (h HumanBytes) String() string` | 人类可读格式，见上节 |
| `Int64` | `func (h HumanBytes) Int64() int64` | 返回原始字节数 |
| `Add` | `func (h HumanBytes) Add(other HumanBytes) HumanBytes` | 加法 |
| `Sub` | `func (h HumanBytes) Sub(other HumanBytes) HumanBytes` | 减法，可为负；负值的 `String()` 仍是 `0B` |
| `Mul` | `func (h HumanBytes) Mul(n int64) HumanBytes` | 乘以标量 |
| `Div` | `func (h HumanBytes) Div(n int64) HumanBytes` | 整除标量 |
| `Mod` | `func (h HumanBytes) Mod(n int64) HumanBytes` | 对标的取模 |

## 构造与解析

```go
func NewHumanBytes(b int64) HumanBytes
func ParseHumanBytes(text string) (HumanBytes, error)
```

`ParseHumanBytes` 的行为：

- 用 `parseRe` 找出文本中所有"数字 + 字母单位"片段并累加，因此 `"1GB 512MB"`、`"1GB512MB"` 都能解析。
- 单位通过 `strings.ToUpper` 归一，大小写不敏感（`"512b"` 视为 `B`，`"1gb"` 视为 `GB`）。
- **数字与单位之间不能有空格**：`"1 GB"`、`"1 gb"` 都无法匹配，返回错误。
- 支持小数：`"1.5GB"` 按 `1.5 × 1024³` 计算。
- 最终累加值用 `int64(total)` 截断小数部分（向零截断），如 `"1.1KB"` → `1126`。
- 无法匹配任何片段时返回 `无法解析输入: <原文>`。
- 单位不在 `unitMap` 中时返回 `未知单位: <原文单位>`（如 `"1XB"`）。
- 符号被忽略：`"-1KB"` 会被解析成正的 `1024`。
- 未匹配的其它文本会被忽略，只要至少有一段命中：`"1GB junk"` → `1GB`；纯数字 `"1024"` 因缺少单位则解析失败。

## 使用示例

```go
package main

import (
	"fmt"

	"github.com/Mr-xiaotian/CelestialForge/pkg/units"
)

func main() {
	size := units.NewHumanBytes(1024*1024*1024 + 512*1024*1024) // 1.5 GB
	fmt.Println(size)      // 1GB 512MB
	fmt.Println(size.Int64()) // 1610612736

	fmt.Println(units.NewHumanBytes(1536)) // 1KB 512B
	fmt.Println(units.NewHumanBytes(0))    // 0B
	fmt.Println(units.NewHumanBytes(-1))   // 0B

	parsed, err := units.ParseHumanBytes("1GB 512MB")
	if err != nil {
		panic(err)
	}
	fmt.Println(parsed.Int64()) // 1610612736

	// 小数与大小写
	v, _ := units.ParseHumanBytes("1.5gb")
	fmt.Println(v.Int64()) // 1610612736

	// 解析失败：数字与单位之间有空格
	if _, err := units.ParseHumanBytes("1 GB"); err != nil {
		fmt.Println(err) // 无法解析输入: 1 GB
	}

	// 算术
	a := units.NewHumanBytes(1024)
	b := units.NewHumanBytes(2048)
	fmt.Println(a.Add(b))  // 3KB
	fmt.Println(b.Mul(3))  // 6KB
	fmt.Println(b.Div(2))  // 1KB
	fmt.Println(b.Mod(1536)) // 512B
}
```

## 注意事项

- `Div(0)` 与 `Mod(0)` 会触发运行时 panic（整数除零），调用前需自行校验除数。
- 所有运算都是 `int64` 运算，`Add`/`Mul` 溢出会静默回绕。
- `String()` 不四舍五入、不补零单位，适合展示粗略大小；需要精确字节数时用 `Int64()`。
- 解析结果依赖 `float64` 累加，极大数值（超过 `int64` 范围）结果不可靠。

## 关联文件

- [time.md](time.md) —— 同属 `units` 包的时间长度类型
