# pkg/file/hash.go

> 📅 Last Updated: 2026/11/17

> Source file: `pkg/file/hash.go`

## Purpose

Hash computation for files and directories, supporting the MD5, SHA1, and SHA256 algorithms. Two kinds of uses:

- **File hashing**: full hash (streams the whole file, 1MB buffer) and snapshot hash (reads only the first 4KB); the latter is used for fast pre-screening in duplicate file scanning.
- **Directory hashing**: recursively combines the hashes of child entries to obtain a stable directory fingerprint, supporting exclusion by directory name and file extension.

## Core objects

### `HashType` and constants

```go
type HashType string

const (
	MD5    HashType = "md5"
	SHA1   HashType = "sha1"
	SHA256 HashType = "sha256"
)
```

| Constant | Value | Algorithm |
|----------|-------|-----------|
| `MD5` | `"md5"` | MD5 |
| `SHA1` | `"sha1"` | SHA1 |
| `SHA256` | `"sha256"` | SHA256 |

Passing any other value produces the error `不支持的哈希类型: <type>`.

### `newHash` (internal)

```go
func newHash(hashType HashType) (hash.Hash, error)
```

Constructs a `hash.Hash` according to the `HashType`; an unknown type returns an error. It is the unified validation point for all hash entry points.

### `hashBytes` (internal)

```go
func hashBytes(data []byte, hashType HashType) (string, error)
```

Computes the hash of an in-memory byte slice and returns a lowercase hexadecimal string. In directory hashing, `[EMPTY]`, `[MISSING]`, and the concatenated child strings are all computed through it.

## File hashing

### `GetFileHash`

```go
func GetFileHash(path string, hashType HashType) (string, error)
```

Computes the full file hash. The file is opened with `os.Open` and streamed into the hasher with `io.CopyBuffer` using a 1MB buffer, so memory usage is independent of file size.

Error messages:

| Scenario | Message |
|----------|---------|
| Failed to open the file | `打开文件失败: <err>` |
| Failed while reading | `计算哈希失败: <err>` |
| Unsupported algorithm | `不支持的哈希类型: <type>` |

### `GetFileSnapshotHash`

```go
func GetFileSnapshotHash(path string, hashType HashType) (string, error)
```

Computes the file snapshot hash: it uses `io.LimitReader` to read only the **first 4096 bytes** (for files shorter than 4KB this equals the full hash). It is normal for the same file to have different full hashes but the same snapshot hash, so it can only be used to filter out files that are "definitely different".

Note that this function's error messages are in English (inconsistent with `GetFileHash`):

| Scenario | Message |
|----------|---------|
| Failed to open the file | `open file failed: <err>` |
| Failed while reading | `calculate snapshot hash failed: <err>` |

### Convenience functions

| Function | Equivalent to |
|----------|---------------|
| `GetFileMD5(path string) (string, error)` | `GetFileHash(path, MD5)` |
| `GetFileSHA1(path string) (string, error)` | `GetFileHash(path, SHA1)` |
| `GetFileSHA256(path string) (string, error)` | `GetFileHash(path, SHA256)` |
| `GetFileSnapshotMD5(path string) (string, error)` | `GetFileSnapshotHash(path, MD5)` |
| `GetFileSnapshotSHA1(path string) (string, error)` | `GetFileSnapshotHash(path, SHA1)` |
| `GetFileSnapshotSHA256(path string) (string, error)` | `GetFileSnapshotHash(path, SHA256)` |

## Directory hashing

### `GetDirHash`

```go
func GetDirHash(dirPath string, hashType HashType, excludeDirs, excludeExts []string) (string, error)
```

Computes the hash of a directory (recursively including all child entries).

| Parameter | Type | Description |
|-----------|------|-------------|
| `dirPath` | `string` | Directory path; a file path may also be passed, in which case it is equivalent to a file hash |
| `hashType` | `HashType` | Algorithm |
| `excludeDirs` | `[]string` | **Directory names** to exclude (`filepath.Base` form, without a path, e.g. `.git`) |
| `excludeExts` | `[]string` | **Extensions** to exclude (with the dot, e.g. `.tmp`); both sides are lowercased before comparison |

Internal approach:

1. The two exclusion lists are first converted into sets: directory names are stored as-is, extensions are stored lowercased.
2. The recursive function `computeDirHash(path, ...)`:
   - If `filepath.Base(path)` hits `excludeDirs`, return the empty string immediately (the entire subtree is not read). The root directory itself also takes part in this check.
   - If `os.Stat` fails and the reason is "does not exist", return `hashBytes("[MISSING]")`; other errors return `获取路径信息失败: <err>`.
   - Non-directory: if the lowercased extension hits `excludeExts`, return the empty string; otherwise return `GetFileHash`.
   - Directory: `os.ReadDir` and then sort — **directories first, and within the same kind in ascending byte order of the name**; recurse one by one.
   - A child returning the empty string means "excluded" and is skipped during concatenation.
   - Each kept child is encoded as `D:<name>:<hash>` (directory) or `F:<name>:<hash>` (file); the name is only `entry.Name()`, without a path.
   - If the concatenated result is empty, `[EMPTY]` is used; finally the hash of the concatenated string is computed.

The resulting properties:

| Behavior | Reason |
|----------|--------|
| Renaming a file/directory changes the directory hash | the name takes part in the encoding |
| Swapping the positions of the same file in different subdirectories may change the hash | the encoding is composed level by level after sorting each level |
| An empty directory has the same hash as a directory containing only excluded entries | both degrade to `[EMPTY]` |
| A nonexistent path also yields a hash | the hash of `[MISSING]` is computed |
| Directory exclusion is case-sensitive, extension exclusion is not | the former is compared as-is, the latter lowercases both sides |

### Directory convenience functions

| Function | Equivalent to |
|----------|---------------|
| `GetDirMD5(dirPath string, excludeDirs, excludeExts []string) (string, error)` | `GetDirHash(dirPath, MD5, ...)` |
| `GetDirSHA1(dirPath string, excludeDirs, excludeExts []string) (string, error)` | `GetDirHash(dirPath, SHA1, ...)` |
| `GetDirSHA256(dirPath string, excludeDirs, excludeExts []string) (string, error)` | `GetDirHash(dirPath, SHA256, ...)` |

## Usage example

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

## Notes

- All return values are lowercase hexadecimal strings (`hex.EncodeToString`).
- Directory hashing depends on the file **content** and the **names/structure**, not on mtime, permissions, or owner, so it is suitable as a content fingerprint rather than for backup verification.
- There is no hash cache for directories, so every call on a large directory re-reads all files.
- When `GetDirHash` encounters an unreadable subdirectory it fails as a whole (`读取目录失败: ...`) instead of silently skipping it.

## Related files

- [duplicate.md](duplicate.md) — `getSnapshotDuplicate` uses `GetFileSnapshotSHA1`, `getHashDuplicate` uses `GetFileSHA1`
- [api.md](api.md) — `FileInfo.Hash` holds this module's results
- [hash_test.md](hash_test.md) — the table-driven test of `GetFileSHA1`
