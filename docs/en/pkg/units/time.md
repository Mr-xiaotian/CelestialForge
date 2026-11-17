# pkg/units/time.go

> 📅 Last Updated: 2026/11/17

> Source file: `pkg/units/time.go`

## Purpose

Defines the `HumanTime` type, which stores a duration internally in seconds (`float64`) and formats it as human-readable text (such as `1d 2h 3m 4.56s`). It also provides arithmetic methods and construction/parsing functions. The type only represents a "duration" and carries no date or time zone semantics.

The supported units are fixed at four:

| Unit | Meaning | Seconds |
|------|---------|---------|
| `d` | days | 86400 |
| `h` | hours | 3600 |
| `m` | minutes | 60 |
| `s` | seconds | 1 |

## Type and package-level variables

```go
type HumanTime float64
```

| Variable | Content |
|----------|---------|
| `timeUnitNames` | `[]string{"d", "h", "m", "s"}`, iterated in this order when outputting |
| `timeUnitFactors` | Mapping from unit to seconds; see the table above |
| `timeParseRe` | ``regexp.MustCompile(`(\d+(?:\.\d+)?)\s*([dhms])`)``, used by `ParseHumanTime` |

## Formatting

```go
func (t HumanTime) String() string
func (t HumanTime) Format(precision int, showZero bool) string
```

`String()` is equivalent to `t.Format(2, false)`.

The actual steps of `Format`:

1. Take the absolute value `remaining = math.Abs(float64(t))` for the computation, keeping the sign for the end.
2. Process `d`, `h`, `m` in order: if `remaining >= 该单位秒数`, or if `showZero` is set and at least one unit has already been output, take the integer part with `int(remaining / 单位秒数)`, subtract it from `remaining`, and append `"<val><单位>"` when `val > 0 || showZero`.
3. The remaining seconds (including the fraction) are appended when `remaining > 0`, formatted as `strconv.FormatFloat(remaining, 'f', precision, 64) + "s"`, where `precision` is the number of decimal places.
4. If there is no part at all (e.g. `t == 0`), output `"0s"`.
5. If the original value is `t < 0`, prefix the final string with `-`.

The resulting key behaviors:

- **Leading zero units are always omitted**, even when `showZero == true`: `3600` outputs `1h`, never `0d 1h`.
- **`showZero` only fills intermediate zero units**: `86460` outputs `1d 1m` by default, and `Format(2, true)` outputs `1d 0h 1m`.
- **The seconds part appears only when the remaining seconds are greater than 0**: whole hours/minutes do not get `0.00s` appended; the `String()` of `3600` is `1h` and of `5400` is `1h 30m`.
- **No cross-unit carry/pre-rounding**: units are truncated to integers before the seconds are formatted, so the `String()` of `59.999` is `60.00s`, not `1m`.
- `precision` only affects the decimal places of the seconds and is rounded to nearest by `strconv.FormatFloat` (`2.5` with `precision=0` yields `2s`).
- Negative numbers uniformly get a `-` prefix, and the absolute value is used for the breakdown, e.g. `-3600` → `-1h`.

| Input (seconds) | `String()` / `Format(2,false)` | `Format(2,true)` |
|-----------------|--------------------------------|------------------|
| `0` | `0s` | `0s` |
| `97` | `1m 37.00s` | `1m 37.00s` |
| `3600` | `1h` | `1h 0m` |
| `5400` | `1h 30m` | `1h 30m` |
| `86460` | `1d 1m` | `1d 0h 1m` |
| `90061.5` | `1d 1h 1m 1.50s` | `1d 1h 1m 1.50s` |
| `-3600` | `-1h` | `-1h 0m` |
| `59.999` | `60.00s` | `60.00s` |

## Methods

| Method | Signature | Description |
|--------|-----------|-------------|
| `String` | `func (t HumanTime) String() string` | Equivalent to `Format(2, false)` |
| `Format` | `func (t HumanTime) Format(precision int, showZero bool) string` | Custom precision and zero-unit display; see the previous section |
| `Float64` | `func (t HumanTime) Float64() float64` | Returns the raw number of seconds |
| `Add` | `func (t HumanTime) Add(other HumanTime) HumanTime` | Addition |
| `Sub` | `func (t HumanTime) Sub(other HumanTime) HumanTime` | Subtraction |
| `Mul` | `func (t HumanTime) Mul(n float64) HumanTime` | Multiply by a scalar |
| `Div` | `func (t HumanTime) Div(n float64) HumanTime` | Divide by a scalar |
| `Neg` | `func (t HumanTime) Neg() HumanTime` | Negation |

`Div(0)` does not panic (floating point semantics), but it yields `±Inf` or `NaN`, and the formatted result afterwards is meaningless, so callers should avoid it.

## Construction and parsing

```go
func NewHumanTime(seconds float64) HumanTime
func ParseHumanTime(text string) (HumanTime, error)
```

The behavior of `ParseHumanTime`:

- The whole text is first passed through `strings.ToLower`, so units are case-insensitive: `"1D"` and `"2H 30M"` both work.
- The regular expression allows whitespace between the number and the unit: `"1 h"` parses; multiple segments may also be concatenated: `"1d 2h 3m 4.56s"` → `93784.56`.
- All matching fragments are summed and the total number of seconds is returned; as long as at least one fragment matches, other unmatched text is ignored (for example `"1h junk"` only takes `1h`).
- Other units such as weeks and months are not supported, and neither are negative numbers: `-` does not take part in matching, so `"-1h"` is parsed as the positive `3600`.
- When nothing matches at all it returns `无法解析时间长度: <原文>`.
- Because the regex only accepts `[dhms]`, the two error branches `未知单位` and `无法解析数值` are in practice unreachable under the current regex.

## Usage example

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

## Notes

- The seconds part relies on `float64`, so floating point errors may appear for extremely long durations or high-precision scenarios; for exact computation use `Float64()` and handle the value yourself.
- The `showZero` of `Format` cannot force the seconds part to be output: `3600.Format(2, true)` is `1h 0m`, not `1h 0m 0.00s`.
- The type only formats durations and supports no time zones, dates, or localization (the units are fixed English abbreviations).

## Related files

- [bytes.md](bytes.md) — the byte size type that also belongs to the `units` package
