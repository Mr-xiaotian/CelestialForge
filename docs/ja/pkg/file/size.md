# pkg/file/size.go

> 📅 最終更新日: 2026/11/17

> ソースファイル: `pkg/file/size.go`

## 役割

サイズの照会：単一ファイルは `GetFileSize` を、ディレクトリ全体（再帰）は `GetDirSize` で全ファイルのバイト数を累積します。戻り値は統一して `units.HumanBytes` で、そのまま演算に参加させることも、`String()` で人間が読めるテキストに出力することもできます。

## 中核関数

### `GetFileSize`

```go
func GetFileSize(path string) (units.HumanBytes, error)
```

| 引数 | 型 | 説明 |
|------|------|------|
| `path` | `string` | ファイルパス |

| 戻り値 | 型 | 説明 |
|--------|------|------|
| サイズ | `units.HumanBytes` | `info.Size()` のバイト数 |
| `error` | `error` | 下表を参照 |

| シナリオ | 戻り値 | メッセージ |
|------|------|------|
| パスが存在しない/権限なし | `0` | `无法获取文件信息: <err>` |
| パスがディレクトリ | `0` | `路径是目录而非文件: <path>` |
| 正常 | ファイルのバイト数 | — |

### `GetDirSize`

```go
func GetDirSize(path string) (units.HumanBytes, error)
```

ディレクトリ下のすべてのファイルのバイト数を再帰的に累積します。

| 引数 | 型 | 説明 |
|------|------|------|
| `path` | `string` | ディレクトリパス |

| 戻り値 | 型 | 説明 |
|--------|------|------|
| サイズ | `units.HumanBytes` | すべての非ディレクトリ項目のサイズの合計 |
| `error` | `error` | `filepath.WalkDir` のエラー |

挙動の詳細：

- `filepath.WalkDir` で走査し、コールバックがエラーを受け取ったら直接返し、走査を中止します。
- `!d.IsDir()` の項目だけを累積し、ディレクトリ自身のサイズは含めません。
- パスが存在しない場合、`WalkDir` はエラーをコールバックに渡し、コールバックはそのまま返すため、結果は `0B` とエラーになります。
- エラー時は「累積済みの部分サイズ + エラー」を返します。
- 累積は `Info().Size()`（論理サイズ）に基づき、ディスク占有量ではありません。スパースファイルや圧縮ファイルが特別扱いされることはありません。

## 使用例

```go
package main

import (
	"fmt"
	"log"

	"github.com/Mr-xiaotian/CelestialForge/pkg/file"
	"github.com/Mr-xiaotian/CelestialForge/pkg/units"
)

func main() {
	size, err := file.GetFileSize("data/archive.zip")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("文件大小: %s (%d 字节)\n", size, size.Int64())

	dirSize, err := file.GetDirSize("data/project")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("目录总大小: %s\n", dirSize)

	// HumanBytes 支持直接运算
	fmt.Println("平均每个 4 份:", dirSize.Div(4))
	fmt.Println("再加 1MB:", dirSize.Add(units.NewHumanBytes(1024*1024)))
}
```

## 注意事項

- `units.HumanBytes` の `String()` は `<= 0` の場合一律で `0B` を出力します。
- ディレクトリ内にアクセスできない子項目があると、走査が中断してエラーを返し、結果は不完全になります。
- 「各ファイルがどれくらいの大きさか」の明細が必要な場合は [info.md](info.md) の `GetFilesInfoRecursive` を使用してください。

## 関連ファイル

- [api.md](api.md) —— `FileInfo.Size` と同じ型
- [mtime.md](mtime.md) —— 同構造の更新時刻照会
- [size_test.md](size_test.md) —— 対応するテスト
- [../units/bytes.md](../units/bytes.md) —— `HumanBytes` のフォーマットと演算
