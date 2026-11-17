# pkg/file/size.go

> 📅 Last Updated: 2026/11/17

> Source file: `pkg/file/size.go`

## Purpose

Query size: for a single file use `GetFileSize`, and for a whole directory (recursively) use `GetDirSize` to accumulate the byte count of all files. The return value is uniformly `units.HumanBytes`, which can both take part in arithmetic directly and be output as human-readable text via `String()`.

## Core functions

### `GetFileSize`

```go
func GetFileSize(path string) (units.HumanBytes, error)
```

| Parameter | Type | Description |
|-----------|------|-------------|
| `path` | `string` | File path |

| Return value | Type | Description |
|--------------|------|-------------|
| Size | `units.HumanBytes` | The byte count of `info.Size()` |
| `error` | `error` | See the table below |

| Scenario | Return | Message |
|----------|--------|---------|
| Path does not exist / no permission | `0` | `无法获取文件信息: <err>` |
| Path is a directory | `0` | `路径是目录而非文件: <path>` |
| Normal | file byte count | — |

### `GetDirSize`

```go
func GetDirSize(path string) (units.HumanBytes, error)
```

Recursively accumulates the byte count of all files under a directory.

| Parameter | Type | Description |
|-----------|------|-------------|
| `path` | `string` | Directory path |

| Return value | Type | Description |
|--------------|------|-------------|
| Size | `units.HumanBytes` | The sum of the sizes of all non-directory entries |
| `error` | `error` | The error from `filepath.WalkDir` |

Behavior details:

- It walks with `filepath.WalkDir`; when the callback receives an error it returns directly and the walk aborts.
- Only entries with `!d.IsDir()` are accumulated; the size of the directory itself is not counted.
- When the path does not exist, `WalkDir` hands the error to the callback, which returns it as-is, so the result is `0B` plus an error.
- On error it returns "the partial size accumulated so far + the error".
- Accumulation is based on `Info().Size()` (logical size), not disk usage; sparse files and compressed files are not handled specially.

## Usage example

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

## Notes

- `String()` of `units.HumanBytes` always outputs `0B` for `<= 0`.
- If the directory contains an inaccessible child entry, the walk is interrupted and returns an error, in which case the result is incomplete.
- If you need the per-file breakdown of "how big each file is", use `GetFilesInfoRecursive` from [info.md](info.md).

## Related files

- [api.md](api.md) — `FileInfo.Size` is of the same type
- [mtime.md](mtime.md) — the isomorphic modification time query
- [size_test.md](size_test.md) — the corresponding tests
- [../units/bytes.md](../units/bytes.md) — `HumanBytes` formatting and arithmetic
