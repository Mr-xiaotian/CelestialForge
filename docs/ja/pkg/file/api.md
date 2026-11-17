# pkg/file/api.go

> 📅 最終更新日: 2026/11/17

> ソースファイル: `pkg/file/api.go`

## 役割

`api.go` はロジックを一切含まず、`file` パッケージの 2 つの基本型 `FileInfo` と `FileInfoMap` を定義するだけです。これらは `info.go`、`duplicate.go`、`hash.go` の間でファイルメタ情報をやり取りする共通の器です。

## 中核オブジェクト

### `FileInfo`

```go
type FileInfo struct {
	Path  string
	Size  units.HumanBytes
	Mtime time.Time
	Hash  string
}
```

| フィールド | 型 | 説明 |
|------|------|------|
| `Path` | `string` | ファイルの完全なパス |
| `Size` | `units.HumanBytes` | ファイルサイズ、内部は `int64` のバイト数 |
| `Mtime` | `time.Time` | 最終更新時刻 |
| `Hash` | `string` | 16 進数のハッシュ文字列 |

要点：

- `units.HumanBytes` は `int64` の名前付き型で、`String()` は人間が読める形式（例 `1KB 512B`、`<= 0` のとき `0B`）を出力し、`Add`/`Sub`/`Mul`/`Div`/`Mod` の演算メソッドを提供します。
- フィールドはすべてエクスポートされたフィールドで、JSON タグはなく、構造体自体にメソッドはありません。
- 4 つのフィールドはすべて比較可能なため、`FileInfo` はそのまま map のキーにできます —— `duplicate.go` はまさに `map[FileInfo][]string` でスキャン結果を保持しています。

### `FileInfoMap`

```go
type FileInfoMap map[string]FileInfo
```

キーはファイルパス、値は対応する `FileInfo` です。各所で埋まり方が異なる点に注意してください：

| 生成元 | `Path` | `Size` | `Mtime` | `Hash` |
|--------|--------|--------|---------|--------|
| `GetFilesInfoRecursive` | 空 | ✅ | ✅ | 空 |
| `getHashDuplicate`（結果マップのキー） | 空 | ✅ | ゼロ値 | ✅ |

パス情報は map のキーが担うため、`FileInfo.Path` を読む前にデータの出所を確認し、必ず値があると仮定しないでください。

## 使用例

```go
package main

import (
	"fmt"
	"time"

	"github.com/Mr-xiaotian/CelestialForge/pkg/file"
	"github.com/Mr-xiaotian/CelestialForge/pkg/units"
)

func main() {
	info := file.FileInfo{
		Path:  "data/example.txt",
		Size:  units.NewHumanBytes(1536),
		Mtime: time.Now(),
		Hash:  "abc123",
	}
	fmt.Println(info.Size.String()) // 1KB 512B

	files := file.FileInfoMap{info.Path: info}
	files["data/empty.txt"] = file.FileInfo{Size: units.NewHumanBytes(0)}

	for path, fi := range files {
		fmt.Printf("%s -> %s, 修改时间 %s\n", path, fi.Size, fi.Mtime.Format(time.RFC3339))
	}
}
```

## 注意事項

- `FileInfo` を map のキーにする場合、`time.Time` フィールドが比較に参加します。同じ瞬間を表していてもタイムゾーンが異なる時刻値は等しくありません。`duplicate.go` が安全にキーとして使えるのは、`Hash` と `Size` だけを埋めているからです。
- `Size` の算術には `units.HumanBytes` のメソッドを使うか、先に `int64` に変換してください。裸の `int64` と直接混在させないでください。

## 関連ファイル

- [info.md](info.md) —— `GetFilesInfoRecursive` が `FileInfoMap` を生成
- [duplicate.md](duplicate.md) —— `FileInfo` をキーとして `map[FileInfo][]string` を返す
- [size.md](size.md) —— `GetFileSize`/`GetDirSize` が `units.HumanBytes` を返す
- [mtime.md](mtime.md) —— `GetFileMtime`/`GetDirMtime` が `time.Time` を返す
- [../units/bytes.md](../units/bytes.md) —— `HumanBytes` のフォーマットと演算
