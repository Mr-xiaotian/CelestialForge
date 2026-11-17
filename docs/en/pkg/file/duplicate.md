# pkg/file/duplicate.go

> 📅 Last Updated: 2026/11/17

> Source file: `pkg/file/duplicate.go`

## Purpose

Duplicate file scanning. A three-stage filtering pipeline progressively narrows the candidate set, avoiding a full hash of every file in the directory:

1. **Group by size** — a pure in-memory operation, no extra IO.
2. **First 4KB snapshot hash** — only 4KB is read from each candidate.
3. **Full file hash** — performed only on the small number of files that pass the first two stages.

Stages 2 and 3 feed the file list to `grow`'s `SinglePlot` for parallel execution, with a watcher attached that prints progress. The final result is returned as `map[FileInfo][]string`; the key has only `Hash` and `Size` populated, and the value is the list of paths with identical content.

```mermaid
flowchart LR
    A[Directory] --> B[GetFilesInfoRecursive<br/>collect Size / Mtime]
    B --> C[getSizeDuplicate<br/>group by Size]
    C -->|size>0 and count>1| D[getSnapshotDuplicate<br/>compute 4KB SHA1 in parallel]
    D -->|same snapshot| E[getHashDuplicate<br/>compute full-file SHA1 in parallel]
    E -->|same hash| F[map[FileInfo][]string]
    F --> G[DuplicateReport<br/>generate text report]
```

> `grow` is an alias for the external package `github.com/Mr-xiaotian/CelestialGrow/pkg/api`; this file only uses it as a caller: `NewSinglePlot`, `WithTenders`, `AddWatcher`, `NewPrintWatcher`, `Run`, `Harvest`.

## Core functions

### `harvestStatusMap` (internal)

```go
func harvestStatusMap(plot *grow.SinglePlot[string, string]) (map[string]string, error)
```

Restores the plot's harvest results into `path -> hash`. `Harvest()` returns a slice of records, each with:

| Field | Purpose |
|-------|---------|
| `SeedJSON` | JSON-encoded input, i.e. the file path |
| `FruitJSON` | JSON-encoded output, i.e. the hash value |
| `Status` | Task status |
| `WitherMessage` | Failure reason |

Handling rules and error messages:

| Case | Behavior |
|------|----------|
| `Status == "ripen"` | deserialize `FruitJSON` to get the hash and write it into the result |
| `Status == "wither"` | return `处理文件失败 "<path>": <WitherMessage>` |
| any other status | return `任务 "<path>" 处于未完成状态: <Status>` |
| `SeedJSON` fails to parse | return `解析任务路径失败: <err>` |
| `FruitJSON` fails to parse | return `解析任务结果失败: <err>` |

That is: as long as a single file fails to read or a single task is unfinished, the whole scan fails; it never degrades into "skip that file".

### `getSizeDuplicate` (internal)

```go
func getSizeDuplicate(fileInfoMap FileInfoMap) []string
```

First stage: aggregates by `FileInfo.Size`, keeps only groups with **more than 1 copy and a size greater than 0**, and flattens the paths within those groups into a single list to return.

- Empty files (size 0) are explicitly excluded, so empty files are never judged as duplicates.
- What is returned is the candidate paths; the grouping information is not retained at this step.

### `getSnapshotDuplicate` (internal)

```go
func getSnapshotDuplicate(fileSizeDuplicates []string, numTends int) ([]string, error)
```

Second stage: creates a new plot `"SnapshotPlot"` whose worker function is `GetFileSnapshotSHA1` (reads only the first 4KB), with concurrency `grow.WithTenders(numTends)`, attaches `grow.NewPrintWatcher("Snapshoting files")`, feeds via `Run(paths, "INFO")`, and then harvests with `harvestStatusMap`.

It then groups again by snapshot hash and returns only the paths in groups with more than 1 copy (still flattened).

### `getHashDuplicate` (internal)

```go
func getHashDuplicate(fileSnapshotDuplicates []string, fileInfoMap FileInfoMap, numTends int) (map[FileInfo][]string, error)
```

Third stage: creates a new plot `"HashPlot"` with worker function `GetFileSHA1` and watcher text `"Hashing files"`; the rest of the flow is the same as above.

After grouping by full hash, it builds a key for each group with more than 1 copy:

```go
FileInfo{Hash: hash, Size: fileInfoMap[paths[0]].Size}
```

That is, `Path` in the key is empty and `Mtime` is the zero value, while `Size` is taken from the size collected in the first stage for the first file of the group (files in the same group necessarily have the same size).

## Public API

### `ScanDuplicateFile`

```go
func ScanDuplicateFile(path string, numTends int) (map[FileInfo][]string, error)
```

Scans a directory for duplicate files, filtering in three stages: size → snapshot hash → full hash.

| Parameter | Type | Description |
|-----------|------|-------------|
| `path` | `string` | Directory to scan (a single file is accepted too, in which case the result is necessarily empty) |
| `numTends` | `int` | Number of parallel worker goroutines, passed through to `grow.WithTenders`; the default in `cmd/duplicate` is 4 |

| Return value | Type | Description |
|--------------|------|-------------|
| Duplicate groups | `map[FileInfo][]string` | Keys are `{Hash, Size}`, values are path lists |
| `error` | `error` | Returned as soon as any stage fails |

Error sources:

- `GetFilesInfoRecursive`: e.g. `目录不存在: ...`, or traversal errors from `filepath.WalkDir`.
- Second and third stages: per-file errors wrapped by `harvestStatusMap`, or errors returned by the plot itself.

Example (the form used in `cmd/duplicate/main.go`):

```go
identicalMap, err := file.ScanDuplicateFile(*scanPath, *numTends)
if err != nil {
    fmt.Println("Error scanning duplicate files:", err)
    return
}
os.WriteFile(*outputPath, []byte(file.DuplicateReport(identicalMap)), 0644)
```

### `DuplicateReport`

```go
func DuplicateReport(identicalMap map[FileInfo][]string) string
```

Renders the scan result into a text report.

**Empty input**: when `len(identicalMap) == 0`, prints a line `\nNo identical items found.` to **stdout** and returns the empty string `""` (receiving empty content is normal for the caller, not an error).

**Sorting**: descending by `Size × 份数`, i.e. from the largest to the smallest total number of bytes occupied by that group of duplicates.

**Output structure** (elements joined with `\n`):

```text
(空行)
Identical items found:
(空行)
0.Hash: <hash> (Size: <该组总大小>)
Item  Size
----  ----
<path1>  <单文件大小>
<path2>  <单文件大小>
...
Total size of duplicate items: <所有组总大小之和>
Total number of duplicate items: <所有组份数之和>
Item with the most duplicates: <hash>(hash) <单文件大小>(size) <份数>(number)
```

Details:

- Each group's table is generated by `str.FormatTable(data, []string{"Item", "Size"})`; inside the table the `Size` column is the **single file** size, not the group total.
- Group total = `Size * units.NewHumanBytes(int64(份数))`; `HumanBytes` is `int64` underneath, so the multiplication result is the total byte count.
- "Total size" is the sum of the group totals, i.e. it includes the first copy of each group; it does not mean "reclaimable space".
- "Most duplicates" takes the group with the largest number of copies; when copy counts are tied, it takes the one that sorts earlier (i.e. the one with the larger total size).

## Usage example

```go
package main

import (
	"fmt"
	"log"
	"os"

	"github.com/Mr-xiaotian/CelestialForge/pkg/file"
)

func main() {
	duplicates, err := file.ScanDuplicateFile("./photos", 8)
	if err != nil {
		log.Fatalf("扫描失败: %v", err)
	}

	report := file.DuplicateReport(duplicates)
	if report == "" {
		fmt.Println("没有发现重复文件")
		return
	}
	if err := os.WriteFile("duplicate_report.txt", []byte(report), 0o644); err != nil {
		log.Fatal(err)
	}
}
```

## Notes

- The scan result is groups of files with "exactly the same content": same size, same first 4KB, same full SHA1. The algorithm itself makes no cross-device / cross-mount-point judgement.
- `GetFileSHA1` in the third stage has to read the entire file, so disk IO is the main cost; too large a `numTends` aggravates random read contention.
- A read failure of any file in the pipeline makes the whole scan fail (see `harvestStatusMap`); no partial results are returned.
- The report contains only duplicate groups, not unique files; if you need a "list of unique files", compute the difference yourself from the result of `GetFilesInfoRecursive`.

## Related files

- [api.md](api.md) — `FileInfo` / `FileInfoMap`
- [info.md](info.md) — first-stage data source `GetFilesInfoRecursive`
- [hash.md](hash.md) — `GetFileSnapshotSHA1`, `GetFileSHA1`
- [duplicate_test.md](duplicate_test.md) — the report-related tests
- [../str/table.md](../str/table.md) — `str.FormatTable`
