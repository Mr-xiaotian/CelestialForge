# pkg/file/mtime.go

> 📅 最終更新日: 2026/11/17

> ソースファイル: `pkg/file/mtime.go`

## 役割

更新時刻の照会：単一ファイルは `GetFileMtime` を、ディレクトリ全体（再帰）は `GetDirMtime` を使って**最も遅い**更新時刻を取得します。前者はディレクトリパスを拒否し、後者はファイルだけを見てディレクトリ項目を無視します。

## 中核関数

### `GetFileMtime`

```go
func GetFileMtime(path string) (time.Time, error)
```

| 引数 | 型 | 説明 |
|------|------|------|
| `path` | `string` | ファイルパス |

| 戻り値 | 型 | 説明 |
|--------|------|------|
| 更新時刻 | `time.Time` | `info.ModTime()` |
| `error` | `error` | 下表を参照 |

| シナリオ | 戻り値 | メッセージ |
|------|------|------|
| パスが存在しない/権限なし | ゼロ値の `time.Time` | `无法获取文件信息: <err>` |
| パスがディレクトリ | ゼロ値の `time.Time` | `路径是目录而非文件: <path>` |
| 正常 | ファイルの更新時刻 | — |

### `GetDirMtime`

```go
func GetDirMtime(path string) (time.Time, error)
```

| 引数 | 型 | 説明 |
|------|------|------|
| `path` | `string` | ディレクトリパス |

| 戻り値 | 型 | 説明 |
|--------|------|------|
| 更新時刻 | `time.Time` | ディレクトリ下のすべてのファイルの中で最も遅い `ModTime` |
| `error` | `error` | `filepath.WalkDir` のエラー |

挙動の詳細：

- `filepath.WalkDir` で再帰的に走査し、コールバックがエラーを受け取ったら直接返し、走査を中止します。
- **非ディレクトリ**の項目だけを比較し、ディレクトリ自身の mtime は参加しません。
- ゼロ値の時刻を起点に、`time.Time.After` で順次最大値を取ります。
- ディレクトリ下にファイルが 1 つもない場合はゼロ値の時刻を返し、`err == nil` になります。呼び出し側は追加で `IsZero()` を判定してください。
- エラー時は「走査済みの最も遅い時刻 + エラー」を返し、ディレクトリ全体の最大値であることは保証されません。

## 使用例

```go
package main

import (
	"fmt"
	"log"

	"github.com/Mr-xiaotian/CelestialForge/pkg/file"
)

func main() {
	mtime, err := file.GetFileMtime("data/config.yaml")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("文件修改时间:", mtime.Format("2006-01-02 15:04:05"))

	dirMtime, err := file.GetDirMtime("data/project")
	if err != nil {
		log.Fatal(err)
	}
	if dirMtime.IsZero() {
		fmt.Println("目录下没有文件")
		return
	}
	fmt.Println("目录最晚修改时间:", dirMtime.Format("2006-01-02 15:04:05"))
}
```

## 注意事項

- `GetDirMtime` の意味は「内容が最後に変更された時刻」であり、ディレクトリ inode の mtime ではありません。ファイルを削除しても結果が大きくなることはありません。
- 時刻にはタイムゾーン情報が付きます（ファイルシステム由来）。2 つの `time.Time` を直接比較する前に、タイムゾーンが一致していることを確認してください。

## 関連ファイル

- [api.md](api.md) —— `FileInfo.Mtime` と同じ型
- [size.md](size.md) —— 同構造のサイズ照会
- [mtime_test.md](mtime_test.md) —— 対応するテスト
