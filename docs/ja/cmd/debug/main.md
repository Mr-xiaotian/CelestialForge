# cmd/debug/main.go

> 📅 最終更新日: 2026/11/17

> ソースファイル: `cmd/debug/main.go`

## 役割

`cmd/debug` は本リポジトリの内部開発デバッグ用エントリ（`package main`）で、`pkg/file` と `pkg/units` の挙動を手動で検証するためのものです。**ユーザー向けのコマンドラインツールではありません**。

コマンドライン引数は一切解析せず、`flag` の定義もありません。デバッグ対象はすべてソースに直書きされています：各デバッグ関数が 1 つの機能に対応し、`main()` の中ではコメントアウトされていない呼び出しを 1 つだけ残し、その他はすべてコメントアウトします。デバッグ対象を切り替える方法は、**`main()` のコメントを手動で書き換えて** `go run` し直すことです。

```go
func main() {
	// debug_info()
	debug_duplicate()
	// debug_bytes()
	// debug_size()
	// debug_mtime()
	// debug_hash()
}
```

つまり、現在はデフォルトで `debug_duplicate()` が実行され、残り 5 つのデバッグ関数はコメント状態です。

## 関数一覧

| 関数 | 呼び出すライブラリ API | 対象 | 出力 |
|------|--------------|----------|------|
| `debug_info()` | `file.GetFilesInfoRecursive` | ハードコードされたディレクトリ `Q:\Project\CelestialForge\tests\testdata` | `FileInfo` 構造体を 1 つずつ出力 |
| `debug_duplicate()` | `file.ScanDuplicateFile`、`file.DuplicateReport` | カレント作業ディレクトリ `.`、4 並列スロット | 重複ファイルレポートを出力 |
| `debug_bytes()` | `units.HumanBytes` | メモリ内の定数値、ファイルには触れない | `HumanBytes` のフォーマット結果と元のバイト数を出力 |
| `debug_size()` | `file.GetDirSize` | カレント作業ディレクトリ `.` | ディレクトリの合計サイズを出力 |
| `debug_mtime()` | `file.GetDirMtime` | カレント作業ディレクトリ `.` | ディレクトリの最新更新時刻を出力 |
| `debug_hash()` | `file.GetFileMD5`、`file.GetFileSnapshotMD5` | ハードコードされたファイル `.\temp\duplicate.txt` | 完全な MD5 と 4KB スナップショット MD5 を出力 |
| `main()` | — | — | プログラムのエントリ、上記関数のいずれか 1 つを呼び出すだけ |

## 各デバッグ関数

### `debug_info()`

```go
files, _ := file.GetFilesInfoRecursive(`Q:\Project\CelestialForge\tests\testdata`)
for _, file := range files {
	fmt.Println(file)
}
```

- ハードコードされた Windows の絶対パスを再帰的に走査し、`file.FileInfoMap`（`map[路径]FileInfo`）を得ます。
- 出力されるのは `FileInfo` の**値**でありキー（パス）ではありません：出力は `{ 1KB 2026-06-28 ... }` のような形になります。`FileInfo` のフィールドは `Path/Size/Mtime/Hash` ですが、`GetFilesInfoRecursive` は構築時に `Size` と `Mtime` だけを埋めるため、`Path` と `Hash` はどちらも空値です——**出力にはファイルパスが見えません**。
- 返される `error` は `_` で捨てられ、パスが存在しない場合は空の内容が出力されるだけで、エラー通知は一切ありません。

### `debug_duplicate()`

```go
identicalMap, _ := file.ScanDuplicateFile(`.`, 4)
identicalReport := file.DuplicateReport(identicalMap)
fmt.Println(identicalReport)
```

- カレント作業ディレクトリをルートとして 3 段階の重複検出（サイズ → 4KB スナップショットハッシュ → 完全な SHA1）を行い、並列数を 4 に固定します。
- `DuplicateReport` は重複がない場合、stdout に `No identical items found.` を出力し空文字列を返すため、このとき `fmt.Println("")` が空行をもう 1 行出力します。
- `cmd/duplicate` との違い：ここではファイルを書き出さず、引数はすべてハードコードされ、エラーは無視されます。

### `debug_bytes()`

```go
a := units.HumanBytes(1500 * 1024 * 1024)
b := 500 * units.HumanBytes(1024)
sum := a.Add(b)
fmt.Printf("a = %s\n", a)
fmt.Printf("b = %s\n", b)
fmt.Printf("sum = %s\n", sum)
fmt.Printf("bytes = %d\n", sum.Int64())
```

`units.HumanBytes`（`int64` のラッパー型）の整数単位フォーマットと `Add` 加算を実演します。`String()` の実装は「TB→B へ段階的に整数除算し、余りを次の段階へ降ろし、整数部分を連結する」というもので、**小数の丸めは行いません**。そのため実際の出力はソース中のインラインコメントとは異なります：

| 変数 | バイト数 | 実際の出力 | ソースコメント |
|------|--------|----------|----------|
| `a` | 1572864000 | `1GB 476MB` | `1.50 GB` |
| `b` | 512000 | `500KB` | `500.00 MB` |
| `sum` | 1573376000 | `1GB 476MB 500KB` | `1.95 GB` |
| `sum.Int64()` | 1573376000 | `1573376000` | `2097152000` |

インラインコメントは旧版（小数 2 桁付き）実装の名残であり、`pkg/units/bytes.go` の現在の実装が正となります。

### `debug_size()`

```go
dirSize, err := file.GetDirSize(`.`)
if err != nil {
	fmt.Printf("GetDirSize error: %v\n", err)
	return
}
fmt.Printf("dirSize = %s\n", dirSize)
```

カレントディレクトリ（再帰）下のすべてのファイルの総バイト数を集計し、`units.HumanBytes` を返します。`1GB 476MB` のような形式で出力されます（ファイルのみを累積し、ディレクトリ項目自体は含みません）。これは本ファイルの中で `error` を完全に処理している数少ない関数の 1 つです。

### `debug_mtime()`

```go
dirMtime, err := file.GetDirMtime(`.`)
if err != nil {
	fmt.Printf("GetDirMtime error: %v\n", err)
	return
}
fmt.Printf("dirMtime = %s\n", dirMtime)
```

`time.Time` を返し、カレントディレクトリ下のすべてのファイルの最新更新時刻を出力します（ファイルのみを比較し、ディレクトリ項目は含みません）。例えば `2026-11-17 10:20:30.123 +0800 CST` のような形です。空のディレクトリではゼロ値の時刻 `0001-01-01 00:00:00 +0000 UTC` を返します。こちらも `error` を処理しています。

### `debug_hash()`

```go
filePath := `.\temp\duplicate.txt`
md5, err := file.GetFileMD5(filePath)
snapshotMD5, err := file.GetFileSnapshotMD5(filePath)
if err != nil {
	fmt.Printf("GetFileMD5 error: %v\n", err)
	return
}
fmt.Printf("md5 = %s\n", md5)
fmt.Printf("snapshotMD5 = %s\n", snapshotMD5)
```

- `GetFileMD5` はファイル全体の MD5 を計算します。`GetFileSnapshotMD5` はファイル先頭 4KB だけの MD5 を計算します（重複ファイルの高速な事前スクリーニングに使用）。
- パスはカレント作業ディレクトリからの相対パス `.\temp\duplicate.txt` であり、ファイルが存在しない場合は 2 回の呼び出しともエラーを返します。
- **エラー上書きの問題**：2 回の呼び出しが同じ `err` 変数を共有するため、2 回目の代入が 1 回目を上書きします。ファイル読み取り失敗時に出力される 2 つのエラー情報はどちらも `GetFileSnapshotMD5` 由来で、`GetFileMD5` のエラーは握りつぶされます。さらにメッセージ文言は `GetFileMD5 error:` に固定されており、実際に失敗したのがスナップショットハッシュであっても同じ文言になります。

### `main()`

引数も `flag` もなく、コメントの状態に応じてデバッグ関数を 1 つだけ呼び出します。コンパイルして実行するだけでよく、独自の引数は不要（というより受け付けません）。

## 実行方法

```bash
# 在项目根目录执行，运行当前未注释的调试函数（默认是 debug_duplicate）
go run ./cmd/debug

# 等价写法：直接指定文件
go run ./cmd/debug/main.go

# 切换调试目标：编辑 cmd/debug/main.go 的 main()，
# 注释掉 debug_duplicate()，取消目标函数前的注释，再重新运行。
# 例如调试目录大小时：
#   // debug_duplicate()
#   debug_size()
#   // debug_bytes()
```

> `debug_duplicate()`、`debug_size()`、`debug_mtime()` が使う `.` は**プロセスの作業ディレクトリ**です。プロジェクトルートで実行するとリポジトリ全体（`.git` を含む）をスキャン/集計します。`.` を別のディレクトリに向けたい場合は、モジュール内で作業ディレクトリを切り替えてから実行する（例：`cd cmd/debug` してから `go run .`）か、ソース内の `.` を一時的に書き換えてください。

## 主要フロー

```mermaid
flowchart TD
    Main["main()<br/>手動コメント切り替え"] --> Choice{コメントを外した関数}
    Choice -->|debug_info| Info["GetFilesInfoRecursive<br/>ハードコード testdata ディレクトリ"]
    Choice -->|debug_duplicate| Dup["ScanDuplicateFile('.', 4)<br/>→ DuplicateReport"]
    Choice -->|debug_bytes| Bytes["HumanBytes.Add<br/>整数単位フォーマット"]
    Choice -->|debug_size| Size["GetDirSize('.')"]
    Choice -->|debug_mtime| Mtime["GetDirMtime('.')"]
    Choice -->|debug_hash| Hash["GetFileMD5 / GetFileSnapshotMD5<br/>temp/duplicate.txt"]
    Info --> Print["fmt で stdout へ出力"]
    Dup --> Print
    Bytes --> Print
    Size --> Print
    Mtime --> Print
    Hash --> Print
```

## 注意事項

- **CLI 引数なし**：本エントリは引数を解析しません。`cmd/duplicate` の用法のように `-scan-path` などの flag を渡さないでください（`flag` パッケージはインポートされておらず、引数は無視されます）。
- **ハードコードされたパス**：`debug_info()` の `Q:\Project\CelestialForge\tests\testdata` と `debug_hash()` の `.\temp\duplicate.txt` は、ローカル環境に存在している必要があります。存在しない場合、結果が空になるか直接エラーになります。
- **エラー処理が不完全**：`debug_info()`、`debug_duplicate()` は `error` を捨て、`debug_hash()` は `err` の上書きがあります。エラーを完全に検査しているのは `debug_size()` / `debug_mtime()` だけです。
- **デバッグコードは本番に関与しない**：このディレクトリは開発期の検証専用で、他のパッケージからインポートされません（`package main`）。
- **テストデータ依存**：`tests/testdata/` は `.gitignore` に含まれ、新しくクローンしたリポジトリには存在しません。`debug_info()` と、それに依存する `pkg/file` のテストは、データを自分で用意する必要があります。

## 関連ファイル

- [../../pkg/file/info.md](../../pkg/file/info.md) — `GetFilesInfoRecursive` によるファイル情報の再帰収集
- [../../pkg/file/duplicate.md](../../pkg/file/duplicate.md) — `ScanDuplicateFile` / `DuplicateReport` による重複ファイルのスキャンとレポート
- [../../pkg/file/size.md](../../pkg/file/size.md) — `GetDirSize` ディレクトリサイズ
- [../../pkg/file/mtime.md](../../pkg/file/mtime.md) — `GetDirMtime` ディレクトリ更新時刻
- [../../pkg/file/hash.md](../../pkg/file/hash.md) — `GetFileMD5` と `GetFileSnapshotMD5`
- [../../pkg/units/bytes.md](../../pkg/units/bytes.md) — `HumanBytes` の単位フォーマットと演算
- [../duplicate/main.md](../duplicate/main.md) — 同じスキャンロジックの正式な CLI 版
