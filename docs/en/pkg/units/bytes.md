# pkg/units/bytes.go

> 📅 Last Updated: 2026/11/17

> Source file: `pkg/units/bytes.go`

## Purpose

Defines the `HumanBytes` type, which stores a byte count in an `int64` and converts it into human-readable size text (such as `1GB 512MB`) in `String()`. It also provides arithmetic methods and construction/parsing functions. Inside this repository, the size statistics in `pkg/file` and the duplicate file report both use this type.

The units follow the binary convention: `1KB = 1024B`, `1MB = 1024KB`, and so on up to `TB`; there is no `PB`.

## Type and package-level variables

```go
type HumanBytes int64
```

| Variable | Content |
|----------|---------|
| `unitNames` | `[]string{"B", "KB", "MB", "GB", "TB"}`, ordered from smallest to largest |
| `unitMap` | Mapping from unit to byte count: `B=1`, `KB=1024`, `MB=1024²`, `GB=1024³`, `TB=1024⁴` |
| `parseRe` | ``regexp.MustCompile(`(\d+(?:\.\d+)?)([A-Za-z]+)`)``, used by `ParseHumanBytes` |

## The output rules of `String()`

```go
func (h HumanBytes) String() string
```

1. When `h <= 0` it returns `"0B"` directly (negative numbers and zero both normalize to `0B`).
2. From `TB` down to `B` it decides level by level: as long as the remaining byte count is `>=` the current unit, it extracts that unit's coefficient with integer division, appends `"<系数><单位>"`, and passes the remainder on to the following units.
3. The segments are joined with a single space, so the result looks like `1GB 512MB` or `1TB 1KB`.

Result characteristics:

- **Integers only** — never outputs decimals such as `1.5KB`; `1536` outputs `1KB 512B`.
- **Units whose value is 0 are not output**; `1048576` outputs `1MB`, not `1MB 0KB 0B`.
- At most 5 segments (cross-level combinations such as TB/KB also keep the intermediate non-zero units, e.g. `1TB 1KB`).
- Each unit is an integer multiple of the next one, so the division loses no precision.

| Input bytes | `String()` |
|-------------|------------|
| `-5` | `0B` |
| `0` | `0B` |
| `1` | `1B` |
| `1023` | `1023B` |
| `1536` | `1KB 512B` |
| `1048576` | `1MB` |
| `1610612736` | `1GB 512MB` |
| `1099511628800` | `1TB 1KB` |

## Methods

| Method | Signature | Description |
|--------|-----------|-------------|
| `String` | `func (h HumanBytes) String() string` | Human-readable format; see the previous section |
| `Int64` | `func (h HumanBytes) Int64() int64` | Returns the raw byte count |
| `Add` | `func (h HumanBytes) Add(other HumanBytes) HumanBytes` | Addition |
| `Sub` | `func (h HumanBytes) Sub(other HumanBytes) HumanBytes` | Subtraction; the result may be negative, and `String()` of a negative value is still `0B` |
| `Mul` | `func (h HumanBytes) Mul(n int64) HumanBytes` | Multiply by a scalar |
| `Div` | `func (h HumanBytes) Div(n int64) HumanBytes` | Integer divide by a scalar |
| `Mod` | `func (h HumanBytes) Mod(n int64) HumanBytes` | Modulo by a scalar |

## Construction and parsing

```go
func NewHumanBytes(b int64) HumanBytes
func ParseHumanBytes(text string) (HumanBytes, error)
```

The behavior of `ParseHumanBytes`:

- It uses `parseRe` to find all "number + letter unit" fragments in the text and accumulates them, so both `"1GB 512MB"` and `"1GB512MB"` can be parsed.
- Units are normalized with `strings.ToUpper`, so parsing is case-insensitive (`"512b"` is treated as `B`, `"1gb"` as `GB`).
- **There must be no space between the number and the unit**: `"1 GB"` and `"1 gb"` cannot match and return an error.
- Decimals are supported: `"1.5GB"` is computed as `1.5 × 1024³`.
- The final accumulated value is truncated toward zero with `int64(total)`, e.g. `"1.1KB"` → `1126`.
- When no fragment can be matched it returns `无法解析输入: <原文>`.
- When the unit is not in `unitMap` it returns `未知单位: <原文单位>` (e.g. `"1XB"`).
- The sign is ignored: `"-1KB"` is parsed as the positive `1024`.
- Other unmatched text is ignored as long as at least one fragment matches: `"1GB junk"` → `1GB`; a bare number such as `"1024"` fails to parse because it has no unit.

## Usage example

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

## Notes

- `Div(0)` and `Mod(0)` trigger a runtime panic (integer division by zero); validate the divisor before calling.
- All operations are `int64` operations, so `Add`/`Mul` overflow wraps around silently.
- `String()` neither rounds nor pads zero units, which makes it suitable for showing approximate sizes; use `Int64()` when you need the exact byte count.
- The parse result relies on `float64` accumulation, so results for extremely large values (beyond the `int64` range) are unreliable.

## Related files

- [time.md](time.md) — the duration type that also belongs to the `units` package
