# pkg/str/table.go

> 📅 最終更新日: 2026/11/17

> ソースファイル: `pkg/str/table.go`

## 役割

プレーンテキストのテーブル整形関数 `FormatTable` を提供します：2 次元の文字列データを等幅テキストのテーブルにレンダリングし、レポート内で揃った一覧を出力するために使います。リポジトリ内の呼び出し元は `pkg/file/duplicate.go` の `DuplicateReport` で、重複ファイルのパスとサイズを本関数で出力しています。

## 中核関数

```go
func FormatTable(data [][]string, columns []string) string
```

| 引数 | 型 | 説明 |
|------|------|------|
| `data` | `[][]string` | データ行、各行はいくつかのセル |
| `columns` | `[]string` | ヘッダーの列名で、同時に列数を決める |

戻り値は完全なテーブルテキストで、**各行が `\n` で終わります**。最後の行も含みます。

## 出力構造

出力は固定で 3 つの部分からなります：

1. **ヘッダー行**：列順に列名を出力し、左揃えでその列の幅まで埋め、列と列の間には空白 2 つを書く。
2. **区切り線行**：各列に `strings.Repeat("-", 列宽)` で生成したハイフンを出力し、列と列の間も同様に空白 2 つ。
3. **データ行**：`data` の順に出力し、セルは左揃えで埋め、列間は空白 2 つ。

列幅の計算ルール：

- 初期幅は列名の `len()` を取る；
- すべてのデータ行を走査し、`len(cell) > widths[i]` なら更新する。列数を超えるインデックスのセルは幅の計算に参加しない；
- セルのフォーマットは `fmt.Sprintf("%-*s", widths[i], cell)`、すなわち幅に合わせて左揃えで空白を埋める。

例えば：

```go
data := [][]string{
    {"/data/file1.txt", "1.2 MB"},
    {"/data/file2.txt", "3.4 MB"},
    {"/data/subdir/file3.txt", "567 KB"},
}
fmt.Print(str.FormatTable(data, []string{"Item", "Size"}))
```

実際の出力（`Item` 列の幅 22、`Size` 列の幅 6。ヘッダー行の末尾には埋め用の空白 2 つがある）：

```text
Item                    Size
----------------------  ------
/data/file1.txt         1.2 MB
/data/file2.txt         3.4 MB
/data/subdir/file3.txt  567 KB
```

## 重要な詳細

### 幅はバイト長で計算されるため、中国語はズレる

列幅は `len(cell)`、すなわち **UTF-8 のバイト数**に由来し、文字数でもターミナルの表示幅でもありません。一方 `fmt` の `%-*s` の幅は **rune 数**で数え、区切り線はバイト数分の `-` をそのまま繰り返します。3 者の基準が一致しないため、非 ASCII のセルがあると内容と区切り線が揃いません：

```go
fmt.Printf("%q\n", str.FormatTable(
    [][]string{{"中文", "1KB"}},
    []string{"名称", "大小"},
))
// "名称      大小    \n------  ------\n中文      1KB   \n"
```

`名称` は 6 バイトを占めるため列幅は 6 になりますが、実際の文字は 2 つだけです。ヘッダーと区切り線は 6 列に見えますが、データ行の表示幅は 8 列になります。中国語、emoji、全角記号を含むテーブルではこのようなズレが発生するため、呼び出し側は表示幅に合わせてセルを事前整形するか、テーブル内で中国語と英語を混在させないようにしてください。

### 行末と列数が揃わない場合の挙動

| 状況 | 実際の挙動 |
|------|---------|
| 最後の列 | 同様に列幅まで埋めるため、各行の末尾には通常空白が付く |
| データ行のセルが `columns` より多い | 余分なセルの内容は破棄されるが、余分なセルごとに列間の区切り空白が出力されるため、行末に余分な空白がいくつか付く |
| データ行のセルが `columns` より少ない | 欠けた列は埋めず、その行は他の行より短くなる |
| `data` が空 | それでもヘッダー行と区切り線行を出力する |
| `columns` が空 | 出力はいくつかの空行/空白行に退化するため、呼び出し側は列名が空でないことを保証すべき |

さらに、セルの内容はエスケープや改行処理がされません：セル内に `\n`、`\t`、ANSI カラーコードが含まれるとテーブル構造が壊れます。

### `fmt.Print` を使い、`fmt.Println` は使わない

戻り値自体がすでに改行で終わるため、`fmt.Println(table)` を使うと末尾に余分な空行が 1 つ増えます。`fmt.Print(table)` を直接使うことを推奨します。

## 使用例

```go
package main

import (
	"fmt"

	"github.com/Mr-xiaotian/CelestialForge/pkg/str"
)

func main() {
	data := [][]string{
		{"/data/file1.txt", "1.2 MB"},
		{"/data/file2.txt", "3.4 MB"},
		{"/data/subdir/file3.txt", "567 KB"},
	}
	columns := []string{"Item", "Size"}

	table := str.FormatTable(data, columns)
	fmt.Print(table)
	// Item                    Size
	// ----------------------  ------
	// /data/file1.txt         1.2 MB
	// /data/file2.txt         3.4 MB
	// /data/subdir/file3.txt  567 KB
}
```

## 関連ファイル

- [../file/duplicate.md](../file/duplicate.md) —— `DuplicateReport` が `FormatTable` を使って重複ファイル一覧を出力
