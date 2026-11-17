# pkg/units/time.go

> 📅 最終更新日: 2026/11/17

> ソースファイル: `pkg/units/time.go`

## 役割

`HumanTime` 型を定義し、内部的には秒（`float64`）で長さを保持し、人間が読めるテキスト（例えば `1d 2h 3m 4.56s`）に整形します。同時に算術メソッド、構築とパース関数を提供します。この型は「時間長」だけを表し、日付やタイムゾーンの意味は含みません。

サポートする単位は固定で 4 種類です：

| 単位 | 意味 | 秒数 |
|------|------|------|
| `d` | 日 | 86400 |
| `h` | 時間 | 3600 |
| `m` | 分 | 60 |
| `s` | 秒 | 1 |

## 型とパッケージ変数

```go
type HumanTime float64
```

| 変数 | 内容 |
|------|------|
| `timeUnitNames` | `[]string{"d", "h", "m", "s"}`、出力時にこの順で走査する |
| `timeUnitFactors` | 単位から秒数へのマッピング、上表を参照 |
| `timeParseRe` | ``regexp.MustCompile(`(\d+(?:\.\d+)?)\s*([dhms])`)``、`ParseHumanTime` で使用 |

## フォーマット

```go
func (t HumanTime) String() string
func (t HumanTime) Format(precision int, showZero bool) string
```

`String()` は `t.Format(2, false)` に等価です。

`Format` の実際のステップ：

1. 絶対値 `remaining = math.Abs(float64(t))` を取って計算に参加させ、符号は最後に処理する。
2. `d`、`h`、`m` を順に処理：`remaining >= 该单位秒数` であるか、または `showZero` かつこれまでに少なくとも 1 つの単位を出力済みなら、`int(remaining / 单位秒数)` で整数部を取り出し、`remaining` から差し引き、`val > 0 || showZero` のときに `"<val><单位>"` を追加する。
3. 残りの秒（小数を含む）は `remaining > 0` のとき追加し、形式は `strconv.FormatFloat(remaining, 'f', precision, 64) + "s"`、`precision` がそのまま小数桁数。
4. どの部分もなければ（例えば `t == 0`）、`"0s"` を出力する。
5. 元の値 `t < 0` なら、最終文字列の前に `-` を付ける。

これにより生じる重要な挙動：

- **先頭のゼロ単位は常に省略**される。`showZero == true` でも同様：`3600` は `1h` を出力し、`0d 1h` にはならない。
- **`showZero` は中間のゼロ単位だけを補う**：`86460` はデフォルトで `1d 1m`、`Format(2, true)` は `1d 0h 1m`。
- **秒の部分は残りの秒数が 0 より大きいときだけ現れる**：ちょうどの時間/分では `0.00s` を補わず、`3600` の `String()` は `1h`、`5400` は `1h 30m`。
- **単位をまたぐ繰り上げ/事前丸めは行わない**：単位を整数で切り捨ててから秒を整形するため、`59.999` の `String()` は `60.00s` になり、`1m` にはなりません。
- `precision` は秒の小数桁にだけ影響し、`strconv.FormatFloat` が近い方に丸めます（`2.5` は `precision=0` で `2s`）。
- 負数は一律で `-` プレフィックスを付け、絶対値が分割に参加します。例えば `-3600` → `-1h`。

| 入力（秒） | `String()` / `Format(2,false)` | `Format(2,true)` |
|-----------|-------------------------------|------------------|
| `0` | `0s` | `0s` |
| `97` | `1m 37.00s` | `1m 37.00s` |
| `3600` | `1h` | `1h 0m` |
| `5400` | `1h 30m` | `1h 30m` |
| `86460` | `1d 1m` | `1d 0h 1m` |
| `90061.5` | `1d 1h 1m 1.50s` | `1d 1h 1m 1.50s` |
| `-3600` | `-1h` | `-1h 0m` |
| `59.999` | `60.00s` | `60.00s` |

## メソッド

| メソッド | シグネチャ | 説明 |
|------|------|------|
| `String` | `func (t HumanTime) String() string` | `Format(2, false)` に等価 |
| `Format` | `func (t HumanTime) Format(precision int, showZero bool) string` | 精度とゼロ単位の表示をカスタマイズ、前節を参照 |
| `Float64` | `func (t HumanTime) Float64() float64` | 元の秒数を返す |
| `Add` | `func (t HumanTime) Add(other HumanTime) HumanTime` | 加算 |
| `Sub` | `func (t HumanTime) Sub(other HumanTime) HumanTime` | 減算 |
| `Mul` | `func (t HumanTime) Mul(n float64) HumanTime` | スカラー倍 |
| `Div` | `func (t HumanTime) Div(n float64) HumanTime` | スカラーで除算 |
| `Neg` | `func (t HumanTime) Neg() HumanTime` | 符号反転 |

`Div(0)` は panic しません（浮動小数点の意味論）が、`±Inf` または `NaN` になり、その後の整形結果は無意味です。呼び出し側は避けるべきです。

## 構築とパース

```go
func NewHumanTime(seconds float64) HumanTime
func ParseHumanTime(text string) (HumanTime, error)
```

`ParseHumanTime` の挙動：

- まずテキスト全体に `strings.ToLower` を適用するため、単位の大文字小文字を区別しません：`"1D"`、`"2H 30M"` も可能。
- 正規表現は数字と単位の間の空白を許容する：`"1 h"` はパース可能。複数段の連結も許容：`"1d 2h 3m 4.56s"` → `93784.56`。
- マッチしたすべての断片を累積し、総秒数を返す。少なくとも 1 段マッチすれば、マッチしないその他のテキストは無視される（例えば `"1h junk"` は `1h` のみを取る）。
- 週、月などの他の単位はサポートせず、負数もサポートしない：`-` はマッチに参加せず、`"-1h"` は正の `3600` としてパースされます。
- まったくマッチしないときは `无法解析时间长度: <原文>` を返す。
- 正規表現が `[dhms]` しか受け付けないため、`未知单位` と `无法解析数值` の 2 つのエラー分岐は現在の正規表現では実際には到達不能です。

## 使用例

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

## 注意事項

- 秒の部分は `float64` に依存するため、極端に長い時間や高精度が必要な場面では浮動小数点誤差が生じる可能性があります。正確な計算が必要な場合は `Float64()` で取得した後に自分で処理してください。
- `Format` の `showZero` は秒の部分を強制出力できません。`3600.Format(2, true)` は `1h 0m` であり、`1h 0m 0.00s` ではありません。
- この型は時間長の整形だけを行い、タイムゾーン、日付、ローカライズはサポートしません（単位は英語の略号に固定）。

## 関連ファイル

- [bytes.md](bytes.md) —— 同じ `units` パッケージのバイトサイズ型
