# pkg/file/mtime.go

> 📅 Last Updated: 2026/11/17

> Source file: `pkg/file/mtime.go`

## Purpose

Query modification time: for a single file use `GetFileMtime`, and for a whole directory (recursively) use `GetDirMtime` to take the **latest** modification time. The former rejects directory paths; the latter looks only at files and ignores directory entries.

## Core functions

### `GetFileMtime`

```go
func GetFileMtime(path string) (time.Time, error)
```

| Parameter | Type | Description |
|-----------|------|-------------|
| `path` | `string` | File path |

| Return value | Type | Description |
|--------------|------|-------------|
| Modification time | `time.Time` | `info.ModTime()` |
| `error` | `error` | See the table below |

| Scenario | Return | Message |
|----------|--------|---------|
| Path does not exist / no permission | zero `time.Time` | `无法获取文件信息: <err>` |
| Path is a directory | zero `time.Time` | `路径是目录而非文件: <path>` |
| Normal | file modification time | — |

### `GetDirMtime`

```go
func GetDirMtime(path string) (time.Time, error)
```

| Parameter | Type | Description |
|-----------|------|-------------|
| `path` | `string` | Directory path |

| Return value | Type | Description |
|--------------|------|-------------|
| Modification time | `time.Time` | The latest `ModTime` among all files under the directory |
| `error` | `error` | The error from `filepath.WalkDir` |

Behavior details:

- It walks recursively with `filepath.WalkDir`; when the callback receives an error it returns directly and the walk aborts.
- Only **non-directory** entries are compared; the directory's own mtime does not take part.
- Starting from the zero time, it progressively takes the maximum with `time.Time.After`.
- When the directory contains no files at all it returns the zero time with `err == nil`; the caller should additionally check `IsZero()`.
- On error it returns "the latest time walked so far + the error", which is not guaranteed to be the maximum over the whole directory.

## Usage example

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

## Notes

- The semantics of `GetDirMtime` are "the time the content was last modified", not the mtime of the directory inode; deleting a file does not make the result larger.
- The time carries time zone information (from the file system); before comparing two `time.Time` values directly, make sure the time zones are the same.

## Related files

- [api.md](api.md) — `FileInfo.Mtime` is of the same type
- [size.md](size.md) — the isomorphic size query
- [mtime_test.md](mtime_test.md) — the corresponding tests
