# pkg/file/info.go

> 📅 Last Updated: 2026/11/17

> Source file: `pkg/file/info.go`

## Purpose

Recursively walks a directory, collects the **size** and **modification time** of every file, and produces a `FileInfoMap`. It is the first link in the duplicate file scanning pipeline, and also the general entry point when you just want to know "which files are in a directory, how big they are, and when they were changed".

## Core function

### `GetFilesInfoRecursive`

```go
func GetFilesInfoRecursive(root string) (FileInfoMap, error)
```

| Parameter | Type | Description |
|-----------|------|-------------|
| `root` | `string` | Starting point of the walk; can be a directory or a single file |

| Return value | Type | Description |
|--------------|------|-------------|
| File information | `FileInfoMap` | Keys are the paths produced by the walk (in the form given by `filepath.WalkDir`, with the prefix matching `root`) |
| `error` | `error` | Pre-check failure or walk error |

Behavior details:

1. It first pre-checks with `os.Stat(root)`; any returned error is wrapped as `目录不存在: <err>` and returned (`os.IsExist` is always false in that branch, so other Stat errors such as "permission denied" get the same message too).
2. It walks with `filepath.WalkDir`; in the callback:
   - When the callback receives `err != nil`, it **returns that error directly** and the walk aborts (the comment says "skip", but the actual behavior is to abort).
   - If `d.IsDir()` is true it returns `nil`; the directory itself produces no entry.
   - For other entries it reads `d.Info()` and writes `files[path] = FileInfo{Size: units.NewHumanBytes(info.Size()), Mtime: info.ModTime()}`.
3. It returns the map and the error from `WalkDir`; on error the map still keeps the part collected so far (the caller must decide whether it is usable).

Field population: **only `Size` and `Mtime` are filled**; `Hash` is empty and `Path` is empty (the path is carried by the map key).

Since `root` can also be a file: in that case the `WalkDir` callback fires once and the file is added to the result under the key `root`.

## Usage example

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

## Notes

- The size comes from `DirEntry.Info()`; for symbolic links it is the information of the link itself (`WalkDir` does not follow links), so it does not expand to the target.
- The walk order is determined by `filepath.WalkDir` (lexical order); the map itself is unordered, so sort it yourself when you need stable output.
- Errors from `d.Info()` are ignored; if fetching the metadata fails you get `nil` and a nil-pointer dereference follows — a known weak spot.
- The `Hash` field is always empty; if you need hashes, compute them separately with the functions in [hash.md](hash.md).

## Related files

- [api.md](api.md) — the return types `FileInfo` / `FileInfoMap`
- [duplicate.md](duplicate.md) — the first step of `ScanDuplicateFile`
- [size.md](size.md) / [mtime.md](mtime.md) — queries along the single-file, single-directory dimensions
