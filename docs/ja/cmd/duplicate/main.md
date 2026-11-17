# cmd/duplicate/main.go

> 📅 最終更新日: 2026/11/17

> ソースファイル: `cmd/duplicate/main.go`

## 役割

`cmd/duplicate` はリポジトリ内の**正式なコマンドラインツール**です。指定したディレクトリ下の重複ファイルをスキャンし、フォーマット済みのレポートをファイルに書き出します。

それ自体は 3 つのことだけを行います——flag の解析、`pkg/file` を呼び出してスキャンとレポート生成を完了させること、ファイルへの書き出し。ビジネスロジックはすべて `pkg/file` にあります：

- `file.ScanDuplicateFile(path, numTends)`：3 段階フィルタ（ファイルサイズ → 4KB スナップショット SHA1 → 完全な SHA1）を行い、`map[file.FileInfo][]string`（重複ファイルグループ → パスリスト）を返します。
- `file.DuplicateReport(identicalMap)`：結果をテーブルテキストにレンダリングします。
- `os.WriteFile(*outputPath, []byte(report), 0644)`：ディスクに書き出します。

## コマンドライン引数

| 引数 | 型 | デフォルト値 | 説明 |
|------|------|--------|------|
| `-scan-path` | `string` | `""` | スキャン対象のディレクトリ。**デフォルト値は無効で、明示的に渡す必要があります**（「注意事項」を参照） |
| `-output-path` | `string` | `duplicate_report.txt` | レポート出力ファイルのパスで、カレント作業ディレクトリからの相対パス |
| `-num-tends` | `int` | `4` | 並列数で、`CelestialGrow` の `grow.WithTenders` にそのまま渡されます |

`flag` パッケージは単一ハイフンと二重ハイフンの両方の書き方を受け付けます（`-scan-path` と `--scan-path` は等価）。ヘルプを見るには `go run ./cmd/duplicate -h` を実行します。

## 実行フロー

```go
func main() {
	scanPath := flag.String("scan-path", "", "path to scan")
	outputPath := flag.String("output-path", "duplicate_report.txt", "output file path")
	numTends := flag.Int("num-tends", 4, "number of tends to use")
	flag.Parse()

	var err error

	identicalMap, err := file.ScanDuplicateFile(*scanPath, *numTends)
	if err != nil {
		fmt.Println("Error scanning duplicate files:", err)
		return
	}
	identicalReport := file.DuplicateReport(identicalMap)

	err = os.WriteFile(*outputPath, []byte(identicalReport), 0644)
	if err != nil {
		fmt.Println("Error writing output file:", err)
		return
	}
}
```

```mermaid
flowchart TD
    A["flag.Parse<br/>-scan-path / -output-path / -num-tends"] --> B["file.ScanDuplicateFile<br/>サイズ → 4KB スナップショット SHA1 → 完全な SHA1"]
    B -->|error| E1["fmt.Println エラー<br/>return（終了コード 0）"]
    B --> C["file.DuplicateReport<br/>テーブルテキストをレンダリング"]
    C --> D["os.WriteFile<br/>0644 で上書き"]
    D -->|error| E2["fmt.Println エラー<br/>return（終了コード 0）"]
    D --> F["完了（成功通知は一切なし）"]
```

## レポート内容

`DuplicateReport` が出力するテキスト構造（重複グループごとに 1 段落、テーブルの列は左揃えで 2 列の間に空白 2 つ、先頭行の前に空行 1 つ）：

```text
Identical items found:
0.Hash: <完整 SHA1> (Size: <该组总占用>)
Item            Size
--------------  ------
path/to/a.txt   12KB
path/to/b.txt   12KB
...
Total size of duplicate items: 1GB 476MB
Total number of duplicate items: 128
Item with the most duplicates: <hash>(hash) 12KB(size) 3(number)
```

- 各重複グループの番号は `0` から始まり、`Size` はそのグループの「単一ファイルサイズ × コピー数」の総占有量です。グループ間はこの値の降順でソートされます。
- **重複ファイルがない場合**、`DuplicateReport` は stdout に `No identical items found.` を出力し空文字列を返します。`os.WriteFile` はそれでも 0 バイトの出力ファイルを作成します。

## 使用例

```bash
# 在项目根目录：扫描当前仓库，报告写入默认的 duplicate_report.txt
go run ./cmd/duplicate -scan-path .

# 扫描指定目录，自定义输出文件与并发数
go run ./cmd/duplicate -scan-path "D:\Data\Photos" -output-path photos_dup.txt -num-tends 8

# 双横线写法等价
go run ./cmd/duplicate --scan-path ./tests --output-path report_2.txt

# 先编译再运行（适合反复扫描大目录）
go build -o duplicate.exe ./cmd/duplicate
.\duplicate.exe -scan-path "D:\Data" -output-path report.txt -num-tends 16

# 查看参数说明
go run ./cmd/duplicate -h
```

コード内で同じ機能を再利用する場合（CLI を経由しない）：

```go
package main

import (
	"fmt"
	"os"

	"github.com/Mr-xiaotian/CelestialForge/pkg/file"
)

func main() {
	identicalMap, err := file.ScanDuplicateFile(`./tests`, 4)
	if err != nil {
		fmt.Println("scan error:", err)
		return
	}

	report := file.DuplicateReport(identicalMap)
	if err := os.WriteFile("duplicate_report.txt", []byte(report), 0644); err != nil {
		fmt.Println("write error:", err)
	}
}
```

## 注意事項

- **`-scan-path` は明示的に渡す必要がある**：デフォルト値は空文字列で、`ScanDuplicateFile("")` 内部の `os.Stat("")` は失敗し、`pkg/file` が `目录不存在: ...` を返します。プログラムは `Error scanning duplicate files: 目录不存在: ...` を出力してそのまま `return` します。この引数を渡さない場合、カレントディレクトリはスキャンされません。
- **終了コードは常に 0**：2 箇所のエラー分岐はいずれも `fmt.Println` + `return` だけで、`os.Exit(1)` も `log.Fatal` もありません。スクリプト/CI では終了コードで成功を判断できず、出力ファイルが生成されたか、内容が空でないかを自分で確認する必要があります。
- **エラーメッセージが正常出力と同じ stdout に出る**：成功時は何も出力せず、失敗情報も同様に stdout（`fmt.Println`）に出ます。そのため出力をリダイレクトすればエラーを捕捉できますが、正常出力とは区別できません。
- **出力ファイルは毎回上書き**：`os.WriteFile` は既存ファイルを切り詰め、権限引数は `0644` です（実際は umask の影響を受けます）。出力ディレクトリは事前に存在している必要があり、存在しない場合は書き込みが失敗します。
- **出力ファイル自身がスキャンされる可能性がある**：`-output-path` が `-scan-path` の内側にある場合、前回生成したレポートが次回スキャンで通常のファイルとして扱われます（内容が同じなら重複と判定されます）。
- **スキャン範囲は隠しディレクトリを含む**：`GetFilesInfoRecursive` は `filepath.WalkDir` で全量を走査するため、`.git`、`node_modules` などのディレクトリも同様に集計されます。大きなリポジトリでは時間とメモリのオーバーヘッドが顕著です。
- **`-num-tends` の意味**：ハッシュ段階の並列スロットのみを制御します。ディスク IO がボトルネックの場合、大きくしても必ず速くなるとは限りません。

## 関連ファイル

- [../../pkg/file/duplicate.md](../../pkg/file/duplicate.md) — `ScanDuplicateFile` の 3 段階フィルタと `DuplicateReport` のレポート形式
- [../../pkg/file/duplicate_test.md](../../pkg/file/duplicate_test.md) — `pkg/file` における重複ファイル関連のテスト
- [../../pkg/file/api.md](../../pkg/file/api.md) — `FileInfo` / `FileInfoMap` のデータ構造
- [../debug/main.md](../debug/main.md) — デバッグエントリの `debug_duplicate()`：同じスキャンロジックだが、ファイルを書き出さず引数はハードコード
