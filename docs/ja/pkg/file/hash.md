# pkg/file/hash.go

> 📅 最終更新日: 2026/11/17

> ソースファイル: `pkg/file/hash.go`

## 役割

ファイルとディレクトリのハッシュ計算で、MD5、SHA1、SHA256 の 3 アルゴリズムをサポートします。用途は 2 種類：

- **ファイルハッシュ**：完全ハッシュ（ファイル全体をストリーミング読み取り、1MB バッファ）とスナップショットハッシュ（先頭 4KB だけ読み取り）。後者は重複ファイルスキャンの高速な事前スクリーニングに使用。
- **ディレクトリハッシュ**：子項目のハッシュを再帰的に組み合わせて安定したディレクトリの指紋を得る。ディレクトリ名、ファイル拡張子による除外をサポート。

## 中核オブジェクト

### `HashType` と定数

```go
type HashType string

const (
	MD5    HashType = "md5"
	SHA1   HashType = "sha1"
	SHA256 HashType = "sha256"
)
```

| 定数 | 値 | アルゴリズム |
|------|----|------|
| `MD5` | `"md5"` | MD5 |
| `SHA1` | `"sha1"` | SHA1 |
| `SHA256` | `"sha256"` | SHA256 |

他の値を渡すとエラー `不支持的哈希类型: <type>` になります。

### `newHash`（内部）

```go
func newHash(hashType HashType) (hash.Hash, error)
```

`HashType` に応じて `hash.Hash` を構築し、未知の型はエラーを返します。すべてのハッシュ入口の統一的な検証ポイントです。

### `hashBytes`（内部）

```go
func hashBytes(data []byte, hashType HashType) (string, error)
```

メモリ上のバイトスライスをハッシュし、小文字の 16 進数文字列を返します。ディレクトリハッシュにおける `[EMPTY]`、`[MISSING]` および子項目の連結文字列はすべてこれを通じて計算されます。

## ファイルハッシュ

### `GetFileHash`

```go
func GetFileHash(path string, hashType HashType) (string, error)
```

ファイル全体のハッシュを計算します。`os.Open` でファイルを開き、1MB バッファで `io.CopyBuffer` によりハッシュ器へストリーミングで流すため、メモリ使用量はファイルサイズに依存しません。

エラーメッセージ：

| シナリオ | メッセージ |
|------|------|
| ファイルのオープン失敗 | `打开文件失败: <err>` |
| 読み取り中の失敗 | `计算哈希失败: <err>` |
| 未サポートのアルゴリズム | `不支持的哈希类型: <type>` |

### `GetFileSnapshotHash`

```go
func GetFileSnapshotHash(path string, hashType HashType) (string, error)
```

ファイルのスナップショットハッシュを計算します：`io.LimitReader` で**先頭 4096 バイト**だけを読み取ります（4KB 未満のファイルは完全ハッシュの計算に等しい）。同じファイルで完全ハッシュが異なってもスナップショットハッシュが同じになるのは正常な現象であり、したがって「確実に異なる」ファイルを除外するためにしか使えません。

この関数のエラーメッセージは英語である点に注意してください（`GetFileHash` と一貫していません）：

| シナリオ | メッセージ |
|------|------|
| ファイルのオープン失敗 | `open file failed: <err>` |
| 読み取り中の失敗 | `calculate snapshot hash failed: <err>` |

### 便利関数

| 関数 | 等価 |
|------|--------|
| `GetFileMD5(path string) (string, error)` | `GetFileHash(path, MD5)` |
| `GetFileSHA1(path string) (string, error)` | `GetFileHash(path, SHA1)` |
| `GetFileSHA256(path string) (string, error)` | `GetFileHash(path, SHA256)` |
| `GetFileSnapshotMD5(path string) (string, error)` | `GetFileSnapshotHash(path, MD5)` |
| `GetFileSnapshotSHA1(path string) (string, error)` | `GetFileSnapshotHash(path, SHA1)` |
| `GetFileSnapshotSHA256(path string) (string, error)` | `GetFileSnapshotHash(path, SHA256)` |

## ディレクトリハッシュ

### `GetDirHash`

```go
func GetDirHash(dirPath string, hashType HashType, excludeDirs, excludeExts []string) (string, error)
```

ディレクトリ（すべての子項目を再帰的に含む）のハッシュを計算します。

| 引数 | 型 | 説明 |
|------|------|------|
| `dirPath` | `string` | ディレクトリパス。ファイルパスを渡すこともでき、その場合はファイルハッシュに等しい |
| `hashType` | `HashType` | アルゴリズム |
| `excludeDirs` | `[]string` | 除外する**ディレクトリ名**（`filepath.Base` の形式、パスを含まない、例 `.git`） |
| `excludeExts` | `[]string` | 除外する**拡張子**（ドットを含む、例 `.tmp`）、比較前に一律小文字に変換 |

内部の方法：

1. まず 2 つの除外リストを set に変換：ディレクトリ名はそのまま保存し、拡張子は小文字に変換して保存。
2. 再帰関数 `computeDirHash(path, ...)`：
   - `filepath.Base(path)` が `excludeDirs` にヒットした場合、空文字列を直接返す（サブツリー全体を読み取らない）。ルートディレクトリ自身もこの判定の対象。
   - `os.Stat` が失敗し「存在しない」場合、`hashBytes("[MISSING]")` を返す。その他のエラーは `获取路径信息失败: <err>` を返す。
   - ディレクトリでない場合：拡張子を小文字にした後 `excludeExts` にヒットすれば空文字列を返し、そうでなければ `GetFileHash` を返す。
   - ディレクトリの場合：`os.ReadDir` の後にソート —— **ディレクトリ優先、同種は名前のバイト順昇順**。1 つずつ再帰。
   - 子項目が空文字列を返すのは「除外された」ことを意味し、連結時にスキップされる。
   - 保持された各子項目は `D:<name>:<hash>`（ディレクトリ）または `F:<name>:<hash>`（ファイル）にエンコードされ、名前は `entry.Name()` のみを取り、パスは付けない。
   - 連結結果が空なら `[EMPTY]` を使い、最後に連結文字列をハッシュする。

これにより得られる性質：

| 現象 | 原因 |
|------|------|
| ファイル/ディレクトリの名前変更でディレクトリハッシュが変わる | 名前がエンコードに参加する |
| 同じファイルが異なるサブディレクトリ間で位置を交換するとハッシュが変わりうる | エンコードは各層でソートした後に層ごとに組み合わせる |
| 空ディレクトリと除外項目だけを含むディレクトリのハッシュが同じ | どちらも `[EMPTY]` に退化する |
| 存在しないパスでもハッシュが得られる | `[MISSING]` をハッシュする |
| ディレクトリ除外は大文字小文字を区別し、拡張子除外は区別しない | 前者はそのまま比較し、後者は両側を小文字に変換する |

### ディレクトリ便利関数

| 関数 | 等価 |
|------|--------|
| `GetDirMD5(dirPath string, excludeDirs, excludeExts []string) (string, error)` | `GetDirHash(dirPath, MD5, ...)` |
| `GetDirSHA1(dirPath string, excludeDirs, excludeExts []string) (string, error)` | `GetDirHash(dirPath, SHA1, ...)` |
| `GetDirSHA256(dirPath string, excludeDirs, excludeExts []string) (string, error)` | `GetDirHash(dirPath, SHA256, ...)` |

## 使用例

```go
package main

import (
	"fmt"
	"log"

	"github.com/Mr-xiaotian/CelestialForge/pkg/file"
)

func main() {
	// 完整哈希
	sum, err := file.GetFileSHA256("data/important.dat")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("完整哈希:", sum)

	// 快照哈希：只读前 4KB，用于快速比对
	snapshot, err := file.GetFileSnapshotSHA1("data/large.bin")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("快照哈希:", snapshot)

	// 显式指定算法
	md5sum, err := file.GetFileHash("data/important.dat", file.MD5)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("MD5:", md5sum)

	// 目录哈希：排除 .git、node_modules 目录与 .tmp、.log 文件
	dirHash, err := file.GetDirSHA256(
		"data/project",
		[]string{".git", "node_modules"},
		[]string{".tmp", ".log"},
	)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("目录哈希:", dirHash)
}
```

## 注意事項

- 戻り値はすべて小文字の 16 進数文字列です（`hex.EncodeToString`）。
- ディレクトリハッシュはファイルの**内容**と**名前/構造**に依存し、mtime、権限、所有者には依存しません。そのため内容の指紋には適しますが、バックアップの検証には適しません。
- ディレクトリ内にハッシュのキャッシュはなく、大きなディレクトリでは呼び出しのたびにすべてのファイルを再読み取りします。
- `GetDirHash` は読み取り不能なサブディレクトリに遭遇すると全体が失敗し（`读取目录失败: ...`）、黙ってスキップすることはありません。

## 関連ファイル

- [duplicate.md](duplicate.md) —— `getSnapshotDuplicate` は `GetFileSnapshotSHA1` を、`getHashDuplicate` は `GetFileSHA1` を使用
- [api.md](api.md) —— `FileInfo.Hash` に本モジュールの結果を格納
- [hash_test.md](hash_test.md) —— `GetFileSHA1` のテーブル駆動テスト
