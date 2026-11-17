# pkg/file/hash.go

> 📅 最后更新日期: 2026/11/17

> 源文件: `pkg/file/hash.go`

## 作用

文件与目录的哈希计算，支持 MD5、SHA1、SHA256 三种算法。两类用途：

- **文件哈希**：完整哈希（流式读取全文件，1MB 缓冲）与快照哈希（只读前 4KB），后者用于重复文件扫描的快速预筛。
- **目录哈希**：递归组合子项哈希，得到一个稳定的目录指纹，支持按目录名、文件扩展名排除。

## 核心对象

### `HashType` 与常量

```go
type HashType string

const (
	MD5    HashType = "md5"
	SHA1   HashType = "sha1"
	SHA256 HashType = "sha256"
)
```

| 常量 | 值 | 算法 |
|------|----|------|
| `MD5` | `"md5"` | MD5 |
| `SHA1` | `"sha1"` | SHA1 |
| `SHA256` | `"sha256"` | SHA256 |

传入其他值会得到错误 `不支持的哈希类型: <type>`。

### `newHash`（内部）

```go
func newHash(hashType HashType) (hash.Hash, error)
```

按 `HashType` 构造 `hash.Hash`，未知类型返回错误。它是所有哈希入口的统一校验点。

### `hashBytes`（内部）

```go
func hashBytes(data []byte, hashType HashType) (string, error)
```

对内存字节切片求哈希，返回小写十六进制字符串。目录哈希中的 `[EMPTY]`、`[MISSING]` 以及子项拼接串都经它计算。

## 文件哈希

### `GetFileHash`

```go
func GetFileHash(path string, hashType HashType) (string, error)
```

计算完整文件哈希。用 `os.Open` 打开文件，以 1MB 缓冲区 `io.CopyBuffer` 流式喂给哈希器，内存占用与文件大小无关。

错误文案：

| 场景 | 文案 |
|------|------|
| 打开文件失败 | `打开文件失败: <err>` |
| 读取过程中失败 | `计算哈希失败: <err>` |
| 不支持的算法 | `不支持的哈希类型: <type>` |

### `GetFileSnapshotHash`

```go
func GetFileSnapshotHash(path string, hashType HashType) (string, error)
```

计算文件快照哈希：用 `io.LimitReader` 只读**前 4096 字节**（不足 4KB 的文件等于算完整哈希）。同一文件完整哈希不同但快照哈希相同是正常现象，因此它只能用于筛掉"肯定不同"的文件。

注意该函数的错误文案是英文（与 `GetFileHash` 不一致）：

| 场景 | 文案 |
|------|------|
| 打开文件失败 | `open file failed: <err>` |
| 读取过程中失败 | `calculate snapshot hash failed: <err>` |

### 便捷函数

| 函数 | 等价于 |
|------|--------|
| `GetFileMD5(path string) (string, error)` | `GetFileHash(path, MD5)` |
| `GetFileSHA1(path string) (string, error)` | `GetFileHash(path, SHA1)` |
| `GetFileSHA256(path string) (string, error)` | `GetFileHash(path, SHA256)` |
| `GetFileSnapshotMD5(path string) (string, error)` | `GetFileSnapshotHash(path, MD5)` |
| `GetFileSnapshotSHA1(path string) (string, error)` | `GetFileSnapshotHash(path, SHA1)` |
| `GetFileSnapshotSHA256(path string) (string, error)` | `GetFileSnapshotHash(path, SHA256)` |

## 目录哈希

### `GetDirHash`

```go
func GetDirHash(dirPath string, hashType HashType, excludeDirs, excludeExts []string) (string, error)
```

计算目录（递归包含所有子项）的哈希。

| 参数 | 类型 | 说明 |
|------|------|------|
| `dirPath` | `string` | 目录路径；也可传文件路径，此时等价于文件哈希 |
| `hashType` | `HashType` | 算法 |
| `excludeDirs` | `[]string` | 要排除的**目录名**（`filepath.Base` 形式，不含路径，如 `.git`） |
| `excludeExts` | `[]string` | 要排除的**扩展名**（含点，如 `.tmp`），比较前统一转小写 |

内部做法：

1. 两个排除列表先转成 set：目录名原样存储，扩展名转小写存储。
2. 递归函数 `computeDirHash(path, ...)`：
   - 若 `filepath.Base(path)` 命中 `excludeDirs`，直接返回空串（整个子树都不读取）。根目录自身也参与这项判断。
   - `os.Stat` 失败且为"不存在"时，返回 `hashBytes("[MISSING]")`；其他错误返回 `获取路径信息失败: <err>`。
   - 非目录：扩展名转小写后命中 `excludeExts` 则返回空串，否则返回 `GetFileHash`。
   - 目录：`os.ReadDir` 后排序 —— **目录优先，同类按名称字节序升序**；逐个递归。
   - 子项返回空串表示"被排除"，拼接时跳过。
   - 每个保留的子项编码为 `D:<name>:<hash>`（目录）或 `F:<name>:<hash>`（文件），名称只取 `entry.Name()`，不带路径。
   - 拼接结果为空则用 `[EMPTY]`，最后对拼接串求哈希。

由此得到的性质：

| 现象 | 原因 |
|------|------|
| 重命名文件/目录会改变目录哈希 | 名称参与编码 |
| 同一文件在不同子目录中位置互换可能改变哈希 | 编码按各层排序后逐层组合 |
| 空目录与只含被排除项的目录哈希相同 | 两者都退化为 `[EMPTY]` |
| 不存在的路径也能得到哈希 | 对 `[MISSING]` 求哈希 |
| 排除目录时大小写敏感、排除扩展名时不敏感 | 前者按原样比较，后者两侧都转小写 |

### 目录便捷函数

| 函数 | 等价于 |
|------|--------|
| `GetDirMD5(dirPath string, excludeDirs, excludeExts []string) (string, error)` | `GetDirHash(dirPath, MD5, ...)` |
| `GetDirSHA1(dirPath string, excludeDirs, excludeExts []string) (string, error)` | `GetDirHash(dirPath, SHA1, ...)` |
| `GetDirSHA256(dirPath string, excludeDirs, excludeExts []string) (string, error)` | `GetDirHash(dirPath, SHA256, ...)` |

## 使用示例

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

## 注意事项

- 所有返回值都是小写十六进制字符串（`hex.EncodeToString`）。
- 目录哈希依赖文件**内容**与**名称/结构**，不依赖 mtime、权限、属主，因此适合做内容指纹而非备份校验。
- 目录中没有哈希缓存，大目录每次调用都会重新读取所有文件。
- `GetDirHash` 遇到不可读的子目录会整体失败（`读取目录失败: ...`），不会静默跳过。

## 关联文件

- [duplicate.md](duplicate.md) —— `getSnapshotDuplicate` 用 `GetFileSnapshotSHA1`，`getHashDuplicate` 用 `GetFileSHA1`
- [api.md](api.md) —— `FileInfo.Hash` 存放本模块的结果
- [hash_test.md](hash_test.md) —— `GetFileSHA1` 的表驱动测试
