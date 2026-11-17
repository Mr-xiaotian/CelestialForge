# pkg/units/bytes.go

> 📅 最終更新日: 2026/11/17

> ソースファイル: `pkg/units/bytes.go`

## 役割

`HumanBytes` 型を定義し、`int64` でバイト数を保持し、`String()` で人間が読めるサイズのテキスト（例えば `1GB 512MB`）に変換します。同時に算術メソッド、構築/パース関数を提供します。リポジトリ内では `pkg/file` のサイズ集計と重複ファイルレポートがこの型を使用しています。

単位は二進の基準を採用します：`1KB = 1024B`、`1MB = 1024KB`、以下同様に `TB` まで、`PB` はありません。

## 型とパッケージ変数

```go
type HumanBytes int64
```

| 変数 | 内容 |
|------|------|
| `unitNames` | `[]string{"B", "KB", "MB", "GB", "TB"}`、小さい順に並ぶ |
| `unitMap` | 単位からバイト数へのマッピング：`B=1`、`KB=1024`、`MB=1024²`、`GB=1024³`、`TB=1024⁴` |
| `parseRe` | ``regexp.MustCompile(`(\d+(?:\.\d+)?)([A-Za-z]+)`)``、`ParseHumanBytes` で使用 |

## `String()` の出力ルール

```go
func (h HumanBytes) String() string
```

1. `h <= 0` のときは直接 `"0B"` を返す（負数とゼロはどちらも `0B` に正規化）。
2. `TB` から `B` へ段階的に判定する：残りのバイト数が現在の単位 `>=` であれば、整数除算でその単位の係数を取り出し、`"<系数><单位>"` を連結し、余りを後続の単位に残す。
3. 各段は単一の空白で連結するため、結果は `1GB 512MB`、`1TB 1KB` のような形になる。

結果の特徴：

- **整数のみ**で、`1.5KB` のような小数は出力しません。`1536` は `1KB 512B` を出力します。
- **値が 0 の単位は出力しない**。`1048576` は `1MB` を出力し、`1MB 0KB 0B` ではありません。
- 段数は最大 5 段です（TB/KB のような段をまたぐ組み合わせでも中間の非ゼロ単位は保持され、例えば `1TB 1KB`）。
- 各単位は次の単位の整数倍であるため、除算に精度の損失はありません。

| 入力バイト数 | `String()` |
|-----------|-----------|
| `-5` | `0B` |
| `0` | `0B` |
| `1` | `1B` |
| `1023` | `1023B` |
| `1536` | `1KB 512B` |
| `1048576` | `1MB` |
| `1610612736` | `1GB 512MB` |
| `1099511628800` | `1TB 1KB` |

## メソッド

| メソッド | シグネチャ | 説明 |
|------|------|------|
| `String` | `func (h HumanBytes) String() string` | 人間が読める形式、前節を参照 |
| `Int64` | `func (h HumanBytes) Int64() int64` | 元のバイト数を返す |
| `Add` | `func (h HumanBytes) Add(other HumanBytes) HumanBytes` | 加算 |
| `Sub` | `func (h HumanBytes) Sub(other HumanBytes) HumanBytes` | 減算、負値も可；負値の `String()` は依然 `0B` |
| `Mul` | `func (h HumanBytes) Mul(n int64) HumanBytes` | スカラー倍 |
| `Div` | `func (h HumanBytes) Div(n int64) HumanBytes` | スカラーで整数除算 |
| `Mod` | `func (h HumanBytes) Mod(n int64) HumanBytes` | スカラーで剰余 |

## 構築とパース

```go
func NewHumanBytes(b int64) HumanBytes
func ParseHumanBytes(text string) (HumanBytes, error)
```

`ParseHumanBytes` の挙動：

- `parseRe` でテキスト中のすべての「数字 + 英字単位」の断片を見つけて累積するため、`"1GB 512MB"`、`"1GB512MB"` のどちらもパースできます。
- 単位は `strings.ToUpper` で正規化され、大文字小文字を区別しません（`"512b"` は `B`、`"1gb"` は `GB` とみなす）。
- **数字と単位の間に空白は置けない**：`"1 GB"`、`"1 gb"` はいずれもマッチせず、エラーを返します。
- 小数をサポート：`"1.5GB"` は `1.5 × 1024³` で計算。
- 最終的な累積値は `int64(total)` で小数部を切り捨て（ゼロ方向への切り捨て）、例えば `"1.1KB"` → `1126`。
- どの断片にもマッチしないときは `无法解析输入: <原文>` を返す。
- 単位が `unitMap` にないときは `未知单位: <原文单位>`（例えば `"1XB"`）を返す。
- 符号は無視される：`"-1KB"` は正の `1024` としてパースされます。
- マッチしないその他のテキストは無視され、少なくとも 1 段マッチすればよい：`"1GB junk"` → `1GB`。純粋な数字 `"1024"` は単位を欠くためパースに失敗します。

## 使用例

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

## 注意事項

- `Div(0)` と `Mod(0)` は実行時 panic（整数のゼロ除算）を引き起こします。呼び出し前に除数を自分で検証してください。
- すべての演算は `int64` 演算で、`Add`/`Mul` のオーバーフローは静かにラップアラウンドします。
- `String()` は四捨五入せず、ゼロの単位も補いません。大まかなサイズ表示に適しており、正確なバイト数が必要なときは `Int64()` を使ってください。
- パース結果は `float64` の累積に依存するため、極端に大きな値（`int64` の範囲を超える）では結果が信頼できません。

## 関連ファイル

- [time.md](time.md) —— 同じ `units` パッケージの時間長型
