# pkg/file/duplicate.go

> 📅 最終更新日: 2026/11/17

> ソースファイル: `pkg/file/duplicate.go`

## 役割

重複ファイルのスキャン。3 段階のフィルタパイプラインで候補集合を段階的に絞り込み、ディレクトリ下のすべてのファイルに対して完全ハッシュを計算することを避けます：

1. **サイズでグループ化** —— 純粋なメモリ操作で、追加の IO はなし。
2. **先頭 4KB のスナップショットハッシュ** —— 各候補は 4KB だけ読み取る。
3. **ファイル全体のハッシュ** —— 前 2 段階を通過した少数のファイルにだけ実行。

第 2・3 段階ではファイルリストを `grow` の `SinglePlot` に投入して並列実行し、進捗を印刷する watcher を 1 つ付けます。最終結果は `map[FileInfo][]string` で返され、キーには `Hash` と `Size` だけが埋められ、値は内容が同じファイルのパスリストです。

```mermaid
flowchart LR
    A[ディレクトリ] --> B[GetFilesInfoRecursive<br/>Size / Mtime を収集]
    B --> C[getSizeDuplicate<br/>Size でグループ化]
    C -->|size>0 かつ件数>1| D[getSnapshotDuplicate<br/>4KB SHA1 を並列計算]
    D -->|スナップショットが同じ| E[getHashDuplicate<br/>ファイル全体の SHA1 を並列計算]
    E -->|ハッシュが同じ| F[map[FileInfo][]string]
    F --> G[DuplicateReport<br/>テキストレポートを生成]
```

> `grow` は外部パッケージ `github.com/Mr-xiaotian/CelestialGrow/pkg/api` の別名で、本ファイルは呼び出し側としてのみ使用します：`NewSinglePlot`、`WithTenders`、`AddWatcher`、`NewPrintWatcher`、`Run`、`Harvest`。

## 中核関数

### `harvestStatusMap`（内部）

```go
func harvestStatusMap(plot *grow.SinglePlot[string, string]) (map[string]string, error)
```

plot の収穫結果を `path -> hash` に復元します。`Harvest()` はレコードのスライスを返し、各レコードの内容は：

| フィールド | 用途 |
|------|------|
| `SeedJSON` | JSON エンコードされた入力、すなわちファイルパス |
| `FruitJSON` | JSON エンコードされた出力、すなわちハッシュ値 |
| `Status` | タスクの状態 |
| `WitherMessage` | 失敗理由 |

処理ルールとエラーメッセージ：

| 状況 | 動作 |
|------|------|
| `Status == "ripen"` | `FruitJSON` をデシリアライズしてハッシュを得て、結果に書き込む |
| `Status == "wither"` | `处理文件失败 "<path>": <WitherMessage>` を返す |
| その他の状態 | `任务 "<path>" 处于未完成状态: <Status>` を返す |
| `SeedJSON` のパース失敗 | `解析任务路径失败: <err>` を返す |
| `FruitJSON` のパース失敗 | `解析任务结果失败: <err>` を返す |

つまり、1 つのファイルの読み取りに失敗するかタスクが未完了であれば、スキャン全体が失敗し、「そのファイルをスキップする」といった降格処理は行われません。

### `getSizeDuplicate`（内部）

```go
func getSizeDuplicate(fileInfoMap FileInfoMap) []string
```

第 1 段階：`FileInfo.Size` で集約し、**件数が 1 より大きく、かつサイズが 0 より大きい**グループだけを残し、グループ内のパスを 1 つのリストに平坦化して返します。

- 空ファイル（サイズ 0）は明示的に除外されるため、空ファイルが重複と判定されることは決してありません。
- 返されるのは候補パスで、グループ情報はこの段階では保持されません。

### `getSnapshotDuplicate`（内部）

```go
func getSnapshotDuplicate(fileSizeDuplicates []string, numTends int) ([]string, error)
```

第 2 段階：新しい plot `"SnapshotPlot"` を作成し、作業関数は `GetFileSnapshotSHA1`（先頭 4KB だけ読み取り）、並列度は `grow.WithTenders(numTends)`、`grow.NewPrintWatcher("Snapshoting files")` を付け、`Run(paths, "INFO")` で投入し、`harvestStatusMap` で収穫します。

その後、スナップショットハッシュで再びグループ化し、件数が 1 より大きいパスだけを返します（やはり平坦化）。

### `getHashDuplicate`（内部）

```go
func getHashDuplicate(fileSnapshotDuplicates []string, fileInfoMap FileInfoMap, numTends int) (map[FileInfo][]string, error)
```

第 3 段階：新しい plot `"HashPlot"` を作成し、作業関数は `GetFileSHA1`、watcher の文言は `"Hashing files"`、その他の流れは上記と同じです。

完全ハッシュでグループ化した後、件数が 1 より大きい各グループについてキーを構築します：

```go
FileInfo{Hash: hash, Size: fileInfoMap[paths[0]].Size}
```

つまりキー内の `Path` は空、`Mtime` はゼロ値で、`Size` はそのグループの最初のファイルが第 1 段階で収集されたサイズです（同じグループのファイルはサイズが必ず同じ）。

## 公開 API

### `ScanDuplicateFile`

```go
func ScanDuplicateFile(path string, numTends int) (map[FileInfo][]string, error)
```

ディレクトリ下の重複ファイルを、サイズ → スナップショットハッシュ → 完全ハッシュの 3 段階フィルタでスキャンします。

| 引数 | 型 | 説明 |
|------|------|------|
| `path` | `string` | スキャン対象のディレクトリ（単一ファイルも受け付けるが、その場合結果は必ず空になる） |
| `numTends` | `int` | 並列作業ゴルーチン数で、`grow.WithTenders` にそのまま渡される。`cmd/duplicate` のデフォルト値は 4 |

| 戻り値 | 型 | 説明 |
|--------|------|------|
| 重複グループ | `map[FileInfo][]string` | キーは `{Hash, Size}`、値はパスリスト |
| `error` | `error` | いずれかの段階で失敗すると返される |

エラーの出所：

- `GetFilesInfoRecursive`：例えば `目录不存在: ...`、`filepath.WalkDir` の走査エラー。
- 第 2・3 段階：`harvestStatusMap` がラップした単一ファイルのエラー、または plot 自体が返すエラー。

例（`cmd/duplicate/main.go` の書き方）：

```go
identicalMap, err := file.ScanDuplicateFile(*scanPath, *numTends)
if err != nil {
    fmt.Println("Error scanning duplicate files:", err)
    return
}
os.WriteFile(*outputPath, []byte(file.DuplicateReport(identicalMap)), 0644)
```

### `DuplicateReport`

```go
func DuplicateReport(identicalMap map[FileInfo][]string) string
```

スキャン結果をテキストレポートにレンダリングします。

**空入力**：`len(identicalMap) == 0` のとき **stdout** に `\nNo identical items found.` を 1 行出力し、空文字列 `""` を返します（呼び出し側が空内容を受け取るのは正常であり、エラーではありません）。

**ソート**：`Size × 份数` の降順、すなわちそのグループの重複項目が占有する総バイト数の大きい順。

**出力構造**（各要素は `\n` で連結）：

```text
(空行)
Identical items found:
(空行)
0.Hash: <hash> (Size: <该组总大小>)
Item  Size
----  ----
<path1>  <单文件大小>
<path2>  <单文件大小>
...
Total size of duplicate items: <所有组总大小之和>
Total number of duplicate items: <所有组份数之和>
Item with the most duplicates: <hash>(hash) <单文件大小>(size) <份数>(number)
```

詳細：

- 各グループのテーブルは `str.FormatTable(data, []string{"Item", "Size"})` で生成され、表内の `Size` 列は**単一ファイル**のサイズであり、グループの総サイズではありません。
- グループの総サイズ = `Size * units.NewHumanBytes(int64(份数))`。`HumanBytes` の内部は `int64` なので、乗算結果はそのまま総バイト数になります。
- "Total size" は各グループの総サイズを合計したもので、各グループの最初の 1 件も含み、「回収可能な空間」を意味するものではありません。
- "最多重複項目" は件数が最大のグループを取ります。件数が並ぶ場合は、ソート後に前方（すなわち総サイズがより大きい）のグループを取ります。

## 使用例

```go
package main

import (
	"fmt"
	"log"
	"os"

	"github.com/Mr-xiaotian/CelestialForge/pkg/file"
)

func main() {
	duplicates, err := file.ScanDuplicateFile("./photos", 8)
	if err != nil {
		log.Fatalf("扫描失败: %v", err)
	}

	report := file.DuplicateReport(duplicates)
	if report == "" {
		fmt.Println("没有发现重复文件")
		return
	}
	if err := os.WriteFile("duplicate_report.txt", []byte(report), 0o644); err != nil {
		log.Fatal(err)
	}
}
```

## 注意事項

- スキャン結果は「内容が完全に同一」のファイルグループです：サイズが同じ、先頭 4KB が同じ、完全な SHA1 が同じ。アルゴリズム自体はデバイスやマウントポイントをまたぐ判断を行いません。
- 第 3 段階の `GetFileSHA1` はファイル全体を読み取る必要があり、ディスク IO が主なコストです。`numTends` が大きすぎるとランダム読み取りの競合が激しくなります。
- パイプラインのいずれかのファイル読み取りが失敗するとスキャン全体が失敗します（`harvestStatusMap` を参照）。部分結果は返されません。
- レポートには重複グループだけが含まれ、一意のファイルは含まれません。「一意ファイルのリスト」が必要な場合は、`GetFilesInfoRecursive` の結果で差集合を自分で計算してください。

## 関連ファイル

- [api.md](api.md) —— `FileInfo` / `FileInfoMap`
- [info.md](info.md) —— 第 1 段階のデータ源 `GetFilesInfoRecursive`
- [hash.md](hash.md) —— `GetFileSnapshotSHA1`、`GetFileSHA1`
- [duplicate_test.md](duplicate_test.md) —— レポート関連のテスト
- [../str/table.md](../str/table.md) —— `str.FormatTable`
