# pkg/file/api.go

> 📅 Last Updated: 2026/11/17

> Source file: `pkg/file/api.go`

## Purpose

`api.go` contains no logic; it only defines the two foundational types of the `file` package: `FileInfo` and `FileInfoMap`. They are the unified carrier for file metadata passed between `info.go`, `duplicate.go`, and `hash.go`.

## Core objects

### `FileInfo`

```go
type FileInfo struct {
	Path  string
	Size  units.HumanBytes
	Mtime time.Time
	Hash  string
}
```

| Field | Type | Description |
|-------|------|-------------|
| `Path` | `string` | Full path of the file |
| `Size` | `units.HumanBytes` | File size; underneath it is the byte count as an `int64` |
| `Mtime` | `time.Time` | Last modification time |
| `Hash` | `string` | Hexadecimal hash string |

Key points:

- `units.HumanBytes` is a named type over `int64`; `String()` outputs a human-readable form (such as `1KB 512B`, and `0B` when `<= 0`), and it provides `Add`/`Sub`/`Mul`/`Div`/`Mod` arithmetic methods.
- All fields are exported, there are no JSON tags, and the struct itself has no methods.
- All four fields are comparable, so `FileInfo` can be used directly as a map key — `duplicate.go` uses exactly `map[FileInfo][]string` to carry the scan results.

### `FileInfoMap`

```go
type FileInfoMap map[string]FileInfo
```

The keys are file paths and the values are the corresponding `FileInfo`. Note that the degree to which they are populated differs:

| Producer | `Path` | `Size` | `Mtime` | `Hash` |
|----------|--------|--------|---------|--------|
| `GetFilesInfoRecursive` | empty | ✅ | ✅ | empty |
| `getHashDuplicate` (key of the resulting map) | empty | ✅ | zero value | ✅ |

Path information is carried by the map keys, so before reading `FileInfo.Path` confirm where the data came from; don't assume it always holds a value.

## Usage example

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

## Notes

- When `FileInfo` is used as a map key, the `time.Time` field takes part in the comparison; time values that denote the same instant in different time zones are not equal. The reason `duplicate.go` can safely use it as a key is that only `Hash` and `Size` are populated.
- For arithmetic on `Size`, use the methods of `units.HumanBytes` or convert to `int64` first; don't mix it directly with a bare `int64`.

## Related files

- [info.md](info.md) — `GetFilesInfoRecursive` produces `FileInfoMap`
- [duplicate.md](duplicate.md) — uses `FileInfo` as the key and returns `map[FileInfo][]string`
- [size.md](size.md) — `GetFileSize`/`GetDirSize` return `units.HumanBytes`
- [mtime.md](mtime.md) — `GetFileMtime`/`GetDirMtime` return `time.Time`
- [../units/bytes.md](../units/bytes.md) — `HumanBytes` formatting and arithmetic
