# pkg/file/info.go

> 📅 最終更新日: 2026/11/17

> ソースファイル: `pkg/file/info.go`

## 役割

ディレクトリを再帰的に走査し、すべてのファイルの**サイズ**と**更新時刻**を収集して `FileInfoMap` を生成します。重複ファイルスキャンパイプラインの最初の環であり、「ディレクトリにどんなファイルがあり、どれくらいの大きさで、いつ変更されたかだけを知りたい」ときの汎用入口でもあります。

## 中核関数

### `GetFilesInfoRecursive`

```go
func GetFilesInfoRecursive(root string) (FileInfoMap, error)
```

| 引数 | 型 | 説明 |
|------|------|------|
| `root` | `string` | 走査の起点。ディレクトリでも単一ファイルでもよい |

| 戻り値 | 型 | 説明 |
|--------|------|------|
| ファイル情報 | `FileInfoMap` | キーは走査で生成されたパス（`filepath.WalkDir` が返す形式で、プレフィックスは `root` と一致） |
| `error` | `error` | 事前チェックの失敗または走査エラー |

挙動の詳細：

1. まず `os.Stat(root)` で事前チェックし、エラーが返れば `目录不存在: <err>` にラップして返します（`os.IsExist` はこの分岐で常に false のため、「権限不足」など他の Stat エラーも同じ文言になります）。
2. `filepath.WalkDir` で走査し、コールバックでは：
   - コールバックが `err != nil` を受け取ったら**そのエラーを直接返し**、走査を中止します（コメントには「スキップ」とありますが、実際の挙動は中断です）。
   - `d.IsDir()` が真なら `nil` を返し、ディレクトリ自体は項目を生成しません。
   - その他の項目は `d.Info()` を読み取り、`files[path] = FileInfo{Size: units.NewHumanBytes(info.Size()), Mtime: info.ModTime()}` を書き込みます。
3. map と `WalkDir` のエラーを返します。エラー時も map には収集済みの部分が保持されます（呼び出し側が使用可能かどうかを自身で判断する必要があります）。

フィールドの埋め方：**`Size` と `Mtime` だけを埋め**、`Hash` は空、`Path` も空です（パスは map のキーが担います）。

`root` はファイルでもよい：この場合 `WalkDir` のコールバックが 1 回だけ呼ばれ、そのファイルは `root` をキーとして結果に加わります。

## 使用例

```go
package main

import (
	"fmt"
	"log"
	"sort"

	"github.com/Mr-xiaotian/CelestialForge/pkg/file"
)

func main() {
	files, err := file.GetFilesInfoRecursive("data")
	if err != nil {
		log.Fatalf("遍历失败: %v", err)
	}

	fmt.Printf("共发现 %d 个文件\n", len(files))

	paths := make([]string, 0, len(files))
	for path := range files {
		paths = append(paths, path)
	}
	sort.Strings(paths)

	for _, path := range paths {
		info := files[path]
		fmt.Printf("%s\t%s\t%s\n", path, info.Size, info.Mtime.Format("2006-01-02 15:04:05"))
	}
}
```

## 注意事項

- サイズは `DirEntry.Info()` に由来し、シンボリックリンクの場合はリンク自身の情報です（`WalkDir` はリンクを追跡しません）。リンク先には展開されません。
- 走査順序は `filepath.WalkDir` が決めます（辞書順）。map 自体は順序を持たないため、安定した出力が必要なら自身でソートしてください。
- `d.Info()` のエラーは無視されます。メタ情報の取得に失敗すると `nil` になり、ヌルポインタを引き起こします。これは既知の弱点です。
- `Hash` フィールドは常に空です。ハッシュが必要な場合は [hash.md](hash.md) の関数を併用して別途計算してください。

## 関連ファイル

- [api.md](api.md) —— 戻り値の型 `FileInfo` / `FileInfoMap`
- [duplicate.md](duplicate.md) —— `ScanDuplicateFile` の最初のステップ
- [size.md](size.md) / [mtime.md](mtime.md) —— 単一ファイル、単一ディレクトリ単位の照会
