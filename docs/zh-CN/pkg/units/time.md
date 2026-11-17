# pkg/units/time.go

> 📅 最后更新日期: 2026/11/17

> 源文件: `pkg/units/time.go`

## 作用

定义 `HumanTime` 类型，内部以秒（`float64`）保存时长，并格式化为人类可读文本（如 `1d 2h 3m 4.56s`）。同时提供算术方法、构造与解析函数。该类型只表示"时长"，不含日期或时区语义。

支持的单位固定为四种：

| 单位 | 含义 | 秒数 |
|------|------|------|
| `d` | 天 | 86400 |
| `h` | 小时 | 3600 |
| `m` | 分钟 | 60 |
| `s` | 秒 | 1 |

## 类型与包级变量

```go
type HumanTime float64
```

| 变量 | 内容 |
|------|------|
| `timeUnitNames` | `[]string{"d", "h", "m", "s"}`，输出时按此顺序遍历 |
| `timeUnitFactors` | 单位到秒数的映射，见上表 |
| `timeParseRe` | ``regexp.MustCompile(`(\d+(?:\.\d+)?)\s*([dhms])`)``，供 `ParseHumanTime` 使用 |

## 格式化

```go
func (t HumanTime) String() string
func (t HumanTime) Format(precision int, showZero bool) string
```

`String()` 等价于 `t.Format(2, false)`。

`Format` 的实际步骤：

1. 取绝对值 `remaining = math.Abs(float64(t))` 参与计算，符号留到最后处理。
2. 依次处理 `d`、`h`、`m`：若 `remaining >= 该单位秒数`，或用 `showZero` 且此前已输出过至少一个单位，则用 `int(remaining / 单位秒数)` 取出整数部分、从 `remaining` 中扣除，并在 `val > 0 || showZero` 时追加 `"<val><单位>"`。
3. 剩余的秒（含小数）在 `remaining > 0` 时追加，格式为 `strconv.FormatFloat(remaining, 'f', precision, 64) + "s"`，`precision` 就是小数位数。
4. 若一个部分都没有（例如 `t == 0`），输出 `"0s"`。
5. 若原值 `t < 0`，在最终字符串前加 `-`。

由此产生的关键行为：

- **前导零单位永远省略**，即使 `showZero == true`：`3600` 输出 `1h`，不会输出 `0d 1h`。
- **`showZero` 只补中间零单位**：`86460` 默认输出 `1d 1m`，`Format(2, true)` 输出 `1d 0h 1m`。
- **秒部分只在剩余秒数大于 0 时出现**：整小时/整分钟不会补 `0.00s`，`3600` 的 `String()` 是 `1h`，`5400` 是 `1h 30m`。
- **不做跨单位进位/预舍入**：单位按整数截断后再格式化秒，所以 `59.999` 的 `String()` 是 `60.00s`，而不是 `1m`。
- `precision` 只影响秒的小数位，由 `strconv.FormatFloat` 就近舍入（`2.5` 在 `precision=0` 时得到 `2s`）。
- 负数统一加 `-` 前缀，且绝对值参与拆分，如 `-3600` → `-1h`。

| 输入（秒） | `String()` / `Format(2,false)` | `Format(2,true)` |
|-----------|-------------------------------|------------------|
| `0` | `0s` | `0s` |
| `97` | `1m 37.00s` | `1m 37.00s` |
| `3600` | `1h` | `1h 0m` |
| `5400` | `1h 30m` | `1h 30m` |
| `86460` | `1d 1m` | `1d 0h 1m` |
| `90061.5` | `1d 1h 1m 1.50s` | `1d 1h 1m 1.50s` |
| `-3600` | `-1h` | `-1h 0m` |
| `59.999` | `60.00s` | `60.00s` |

## 方法

| 方法 | 签名 | 说明 |
|------|------|------|
| `String` | `func (t HumanTime) String() string` | 等价于 `Format(2, false)` |
| `Format` | `func (t HumanTime) Format(precision int, showZero bool) string` | 自定义精度与零单位显示，见上节 |
| `Float64` | `func (t HumanTime) Float64() float64` | 返回原始秒数 |
| `Add` | `func (t HumanTime) Add(other HumanTime) HumanTime` | 加法 |
| `Sub` | `func (t HumanTime) Sub(other HumanTime) HumanTime` | 减法 |
| `Mul` | `func (t HumanTime) Mul(n float64) HumanTime` | 乘以标量 |
| `Div` | `func (t HumanTime) Div(n float64) HumanTime` | 除以标量 |
| `Neg` | `func (t HumanTime) Neg() HumanTime` | 取反 |

`Div(0)` 不会 panic（浮点语义），但会得到 `±Inf` 或 `NaN`，后续格式化结果没有意义，调用方应避免。

## 构造与解析

```go
func NewHumanTime(seconds float64) HumanTime
func ParseHumanTime(text string) (HumanTime, error)
```

`ParseHumanTime` 的行为：

- 先对整段文本做 `strings.ToLower`，因此单位大小写不敏感：`"1D"`、`"2H 30M"` 都可以。
- 正则允许数字与单位之间有空白：`"1 h"` 可解析；也允许多段拼接：`"1d 2h 3m 4.56s"` → `93784.56`。
- 累加所有命中的片段，返回总秒数；只要至少命中一段，未匹配的其它文本会被忽略（例如 `"1h junk"` 只取 `1h`）。
- 不支持周、月等其它单位，也不支持负数：`-` 不参与匹配，`"-1h"` 会被解析为正的 `3600`。
- 完全无匹配时返回 `无法解析时间长度: <原文>`。
- 由于正则只接受 `[dhms]`，`未知单位` 与 `无法解析数值` 两个错误分支在当前正则下实际上不可达。

## 使用示例

```go
package main

import (
	"fmt"

	"github.com/Mr-xiaotian/CelestialForge/pkg/units"
)

func main() {
	d := units.NewHumanTime(90061.5) // 1 天 1 小时 1 分 1.5 秒
	fmt.Println(d)                   // 1d 1h 1m 1.50s

	// 精度只作用于秒
	fmt.Println(d.Format(0, false)) // 1d 1h 1m 2s
	fmt.Println(d.Format(3, false)) // 1d 1h 1m 1.500s

	// 整单位不会补 0 秒
	fmt.Println(units.NewHumanTime(3600)) // 1h
	fmt.Println(units.NewHumanTime(5400)) // 1h 30m

	// showZero 只补中间的零单位
	fmt.Println(units.NewHumanTime(86460))                 // 1d 1m
	fmt.Println(units.NewHumanTime(86460).Format(2, true)) // 1d 0h 1m

	// 负数
	fmt.Println(units.NewHumanTime(-3600)) // -1h

	// 解析
	parsed, err := units.ParseHumanTime("2h 30m")
	if err != nil {
		panic(err)
	}
	fmt.Println(parsed.Float64()) // 9000

	if _, err := units.ParseHumanTime("1w"); err != nil {
		fmt.Println(err) // 无法解析时间长度: 1w
	}

	// 算术
	a := units.NewHumanTime(3600)
	b := units.NewHumanTime(1800)
	fmt.Println(a.Add(b)) // 1h 30m
	fmt.Println(a.Neg())  // -1h
}
```

## 注意事项

- 秒部分依赖 `float64`，对极长时长或高精度场景可能出现浮点误差；需要精确计算时使用 `Float64()` 后自行处理。
- `Format` 的 `showZero` 不能强制输出秒部分，`3600.Format(2, true)` 是 `1h 0m`，不是 `1h 0m 0.00s`。
- 该类型只做时长格式化，不支持时区、日期或本地化（单位固定为英文缩写）。

## 关联文件

- [bytes.md](bytes.md) —— 同属 `units` 包的字节大小类型
