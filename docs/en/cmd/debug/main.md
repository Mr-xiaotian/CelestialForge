# cmd/debug/main.go

> 📅 Last Updated: 2026/11/17

> Source file: `cmd/debug/main.go`

## Purpose

`cmd/debug` is this repository's internal development/debug entry point (`package main`), used to manually verify the behavior of `pkg/file` and `pkg/units`; it is **not a user-facing command-line tool**.

It parses no command-line arguments and defines no `flag`s. Every debug target is hardcoded in the source: each debug function corresponds to one capability, and only one call is left uncommented in `main()`, with all the others commented out. Switching the debug target means **manually editing the comments in `main()`** and running `go run` again.

```go
func main() {
	// debug_info()
	debug_duplicate()
	// debug_bytes()
	// debug_size()
	// debug_mtime()
	// debug_hash()
}
```

In other words: currently `debug_duplicate()` runs by default, and the other five debug functions are commented out.

## Function overview

| Function | Library API called | Target | Output |
|----------|--------------------|--------|--------|
| `debug_info()` | `file.GetFilesInfoRecursive` | Hardcoded directory `Q:\Project\CelestialForge\tests\testdata` | Prints each `FileInfo` struct |
| `debug_duplicate()` | `file.ScanDuplicateFile`, `file.DuplicateReport` | Current working directory `.`, 4 concurrency slots | Prints the duplicate file report |
| `debug_bytes()` | `units.HumanBytes` | Constant values in memory, no file access | Prints the formatted `HumanBytes` result and the raw byte count |
| `debug_size()` | `file.GetDirSize` | Current working directory `.` | Prints the total directory size |
| `debug_mtime()` | `file.GetDirMtime` | Current working directory `.` | Prints the latest modification time of the directory |
| `debug_hash()` | `file.GetFileMD5`, `file.GetFileSnapshotMD5` | Hardcoded file `.\temp\duplicate.txt` | Prints the full MD5 and the 4KB snapshot MD5 |
| `main()` | — | — | Program entry point, dispatches only one of the functions above |

## The debug functions

### `debug_info()`

```go
files, _ := file.GetFilesInfoRecursive(`Q:\Project\CelestialForge\tests\testdata`)
for _, file := range files {
	fmt.Println(file)
}
```

- Recursively walks the hardcoded Windows absolute path and gets a `file.FileInfoMap` (`map[路径]FileInfo`).
- What is printed is the `FileInfo` **value** rather than the key (path): the output looks like `{ 1KB 2026-06-28 ... }`. The fields of `FileInfo` are `Path/Size/Mtime/Hash`, but `GetFilesInfoRecursive` only fills in `Size` and `Mtime` when constructing it, so both `Path` and `Hash` are empty — **no file path is visible in the output**.
- The returned `error` is discarded with `_`; if the path does not exist, only empty content is printed, with no error indication at all.

### `debug_duplicate()`

```go
identicalMap, _ := file.ScanDuplicateFile(`.`, 4)
identicalReport := file.DuplicateReport(identicalMap)
fmt.Println(identicalReport)
```

- Performs three-stage duplicate detection rooted at the current working directory (size → 4KB snapshot hash → full SHA1), with the concurrency count fixed at 4.
- When there are no duplicates, `DuplicateReport` prints `No identical items found.` to stdout and returns an empty string; in that case `fmt.Println("")` outputs one more blank line.
- Difference from `cmd/duplicate`: nothing is written to disk here, all parameters are hardcoded, and errors are ignored.

### `debug_bytes()`

```go
a := units.HumanBytes(1500 * 1024 * 1024)
b := 500 * units.HumanBytes(1024)
sum := a.Add(b)
fmt.Printf("a = %s\n", a)
fmt.Printf("b = %s\n", b)
fmt.Printf("sum = %s\n", sum)
fmt.Printf("bytes = %d\n", sum.Int64())
```

Demonstrates integer-unit formatting and `Add` addition of `units.HumanBytes` (a wrapper type over `int64`). Note that `String()` is implemented as "divide level by level from TB→B, keep degrading the remainder, concatenate the integer parts", and **does not round decimals**, so the actual output differs from the inline comments in the source:

| Variable | Bytes | Actual output | Source comment |
|----------|-------|---------------|----------------|
| `a` | 1572864000 | `1GB 476MB` | `1.50 GB` |
| `b` | 512000 | `500KB` | `500.00 MB` |
| `sum` | 1573376000 | `1GB 476MB 500KB` | `1.95 GB` |
| `sum.Int64()` | 1573376000 | `1573376000` | `2097152000` |

The inline comments are leftovers from an older implementation (with two decimal places); the current implementation in `pkg/units/bytes.go` is authoritative.

### `debug_size()`

```go
dirSize, err := file.GetDirSize(`.`)
if err != nil {
	fmt.Printf("GetDirSize error: %v\n", err)
	return
}
fmt.Printf("dirSize = %s\n", dirSize)
```

Counts the total number of bytes of all files under the current directory (recursively), returns `units.HumanBytes`, and prints it in a format such as `1GB 476MB` (only files are accumulated, directory entries themselves are not included). This is one of the functions in this file that handles `error` completely.

### `debug_mtime()`

```go
dirMtime, err := file.GetDirMtime(`.`)
if err != nil {
	fmt.Printf("GetDirMtime error: %v\n", err)
	return
}
fmt.Printf("dirMtime = %s\n", dirMtime)
```

Returns `time.Time` and prints the latest modification time among all files under the current directory (only files are compared, directory entries are not included), for example `2026-11-17 10:20:30.123 +0800 CST`. An empty directory returns the zero time `0001-01-01 00:00:00 +0000 UTC`. Errors are handled here as well.

### `debug_hash()`

```go
filePath := `.\temp\duplicate.txt`
md5, err := file.GetFileMD5(filePath)
snapshotMD5, err := file.GetFileSnapshotMD5(filePath)
if err != nil {
	fmt.Printf("GetFileMD5 error: %v\n", err)
	return
}
fmt.Printf("md5 = %s\n", md5)
fmt.Printf("snapshotMD5 = %s\n", snapshotMD5)
```

- `GetFileMD5` computes the MD5 of the entire file; `GetFileSnapshotMD5` computes the MD5 of only the first 4KB of the file (used for fast pre-screening of duplicate files).
- The path is `.\temp\duplicate.txt`, relative to the current working directory; if the file does not exist, both calls return an error.
- **Error overwrite problem**: the two calls share the same `err` variable, so the second assignment overwrites the first. When file reading fails, both printed error messages come from `GetFileSnapshotMD5`, and the error from `GetFileMD5` is swallowed; the message prefix is always `GetFileMD5 error:`, even if what actually failed is the snapshot hash.

### `main()`

No parameters, no `flag`; it only calls one debug function according to its comment state. Just compile and run — no custom arguments are needed (or accepted).

## How to run

```bash
# 在项目根目录执行，运行当前未注释的调试函数（默认是 debug_duplicate）
go run ./cmd/debug

# 等价写法：直接指定文件
go run ./cmd/debug/main.go

# 切换调试目标：编辑 cmd/debug/main.go 的 main()，
# 注释掉 debug_duplicate()，取消目标函数前的注释，再重新运行。
# 例如调试目录大小时：
#   // debug_duplicate()
#   debug_size()
#   // debug_bytes()
```

> The `.` used by `debug_duplicate()`, `debug_size()`, and `debug_mtime()` is the **process working directory**. Running in the project root scans/stats the whole repository (including `.git`). To make `.` point at another directory, change the working directory inside the module before running (for example `cd cmd/debug` and then `go run .`), or temporarily rewrite the `.` in the source.

## Key flow

```mermaid
flowchart TD
    Main["main()<br/>switch by manually commenting"] --> Choice{Uncommented function}
    Choice -->|debug_info| Info["GetFilesInfoRecursive<br/>hardcoded testdata directory"]
    Choice -->|debug_duplicate| Dup["ScanDuplicateFile('.', 4)<br/>→ DuplicateReport"]
    Choice -->|debug_bytes| Bytes["HumanBytes.Add<br/>integer unit formatting"]
    Choice -->|debug_size| Size["GetDirSize('.')"]
    Choice -->|debug_mtime| Mtime["GetDirMtime('.')"]
    Choice -->|debug_hash| Hash["GetFileMD5 / GetFileSnapshotMD5<br/>temp/duplicate.txt"]
    Info --> Print["fmt output to stdout"]
    Dup --> Print
    Bytes --> Print
    Size --> Print
    Mtime --> Print
    Hash --> Print
```

## Notes

- **No CLI arguments**: this entry point parses no arguments; don't pass flags such as `-scan-path` the way you would with `cmd/duplicate` (the `flag` package is not imported, so arguments are ignored).
- **Hardcoded paths**: `Q:\Project\CelestialForge\tests\testdata` in `debug_info()` and `.\temp\duplicate.txt` in `debug_hash()` must exist in the local environment, otherwise the result is empty or an error is reported directly.
- **Incomplete error handling**: `debug_info()` and `debug_duplicate()` discard `error`; `debug_hash()` suffers from `err` overwriting; only `debug_size()` / `debug_mtime()` check errors completely.
- **Debug code is not part of production**: this directory is only used for validation during development and is not imported by other packages (`package main`).
- **Test data dependency**: `tests/testdata/` is in `.gitignore` and does not exist in a fresh clone; both `debug_info()` and the `pkg/file` tests that depend on it require you to prepare the data yourself.

## Related files

- [../../pkg/file/info.md](../../pkg/file/info.md) — `GetFilesInfoRecursive` collects file information recursively
- [../../pkg/file/duplicate.md](../../pkg/file/duplicate.md) — `ScanDuplicateFile` / `DuplicateReport` duplicate file scanning and reporting
- [../../pkg/file/size.md](../../pkg/file/size.md) — `GetDirSize` directory size
- [../../pkg/file/mtime.md](../../pkg/file/mtime.md) — `GetDirMtime` directory modification time
- [../../pkg/file/hash.md](../../pkg/file/hash.md) — `GetFileMD5` and `GetFileSnapshotMD5`
- [../../pkg/units/bytes.md](../../pkg/units/bytes.md) — `HumanBytes` unit formatting and arithmetic
- [../duplicate/main.md](../duplicate/main.md) — the formal CLI version of the same scanning logic
