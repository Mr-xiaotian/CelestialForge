# cmd/duplicate/main.go

> 📅 Last Updated: 2026/11/17

> Source file: `cmd/duplicate/main.go`

## Purpose

`cmd/duplicate` is the repository's **formal command-line tool**: it scans the specified directory for duplicate files and writes a formatted report to a file.

The tool itself does only three things — parse flags, call `pkg/file` to perform the scanning and report generation, and write the file. All business logic lives in `pkg/file`:

- `file.ScanDuplicateFile(path, numTends)`: three-stage filtering (file size → 4KB snapshot SHA1 → full SHA1), returns `map[file.FileInfo][]string` (duplicate file group → list of paths).
- `file.DuplicateReport(identicalMap)`: renders the result as table text.
- `os.WriteFile(*outputPath, []byte(report), 0644)`: writes it to disk.

## Command-line arguments

| Argument | Type | Default | Description |
|----------|------|---------|-------------|
| `-scan-path` | `string` | `""` | Directory to scan. **The default value is invalid; it must be passed explicitly** (see "Notes") |
| `-output-path` | `string` | `duplicate_report.txt` | Report output file path, relative to the current working directory |
| `-num-tends` | `int` | `4` | Number of concurrent slots, passed through to `grow.WithTenders` of `CelestialGrow` |

The `flag` package accepts both single-dash and double-dash forms (`-scan-path` and `--scan-path` are equivalent); run `go run ./cmd/duplicate -h` to view the help.

## Execution flow

```go
func main() {
	scanPath := flag.String("scan-path", "", "path to scan")
	outputPath := flag.String("output-path", "duplicate_report.txt", "output file path")
	numTends := flag.Int("num-tends", 4, "number of tends to use")
	flag.Parse()

	var err error

	identicalMap, err := file.ScanDuplicateFile(*scanPath, *numTends)
	if err != nil {
		fmt.Println("Error scanning duplicate files:", err)
		return
	}
	identicalReport := file.DuplicateReport(identicalMap)

	err = os.WriteFile(*outputPath, []byte(identicalReport), 0644)
	if err != nil {
		fmt.Println("Error writing output file:", err)
		return
	}
}
```

```mermaid
flowchart TD
    A["flag.Parse<br/>-scan-path / -output-path / -num-tends"] --> B["file.ScanDuplicateFile<br/>size → 4KB snapshot SHA1 → full SHA1"]
    B -->|error| E1["fmt.Println error<br/>return (exit code 0)"]
    B --> C["file.DuplicateReport<br/>render table text"]
    C --> D["os.WriteFile<br/>0644 overwrite"]
    D -->|error| E2["fmt.Println error<br/>return (exit code 0)"]
    D --> F["Done (no success message at all)"]
```

## Report content

The text structure produced by `DuplicateReport` (one section per duplicate group; table columns are left-aligned with two spaces between the two columns, and there is one blank line before the first line):

```text
Identical items found:
0.Hash: <完整 SHA1> (Size: <该组总占用>)
Item            Size
--------------  ------
path/to/a.txt   12KB
path/to/b.txt   12KB
...
Total size of duplicate items: 1GB 476MB
Total number of duplicate items: 128
Item with the most duplicates: <hash>(hash) 12KB(size) 3(number)
```

- The index of each duplicate group starts at `0`, and `Size` is the total occupancy of that group ("single file size × number of copies"); groups are sorted in descending order of that value.
- **When there are no duplicate files**, `DuplicateReport` prints `No identical items found.` to stdout and returns an empty string; `os.WriteFile` still creates a 0-byte output file.

## Usage examples

```bash
# 在项目根目录：扫描当前仓库，报告写入默认的 duplicate_report.txt
go run ./cmd/duplicate -scan-path .

# 扫描指定目录，自定义输出文件与并发数
go run ./cmd/duplicate -scan-path "D:\Data\Photos" -output-path photos_dup.txt -num-tends 8

# 双横线写法等价
go run ./cmd/duplicate --scan-path ./tests --output-path report_2.txt

# 先编译再运行（适合反复扫描大目录）
go build -o duplicate.exe ./cmd/duplicate
.\duplicate.exe -scan-path "D:\Data" -output-path report.txt -num-tends 16

# 查看参数说明
go run ./cmd/duplicate -h
```

Reusing the same capabilities in code (without going through the CLI):

```go
package main

import (
	"fmt"
	"os"

	"github.com/Mr-xiaotian/CelestialForge/pkg/file"
)

func main() {
	identicalMap, err := file.ScanDuplicateFile(`./tests`, 4)
	if err != nil {
		fmt.Println("scan error:", err)
		return
	}

	report := file.DuplicateReport(identicalMap)
	if err := os.WriteFile("duplicate_report.txt", []byte(report), 0644); err != nil {
		fmt.Println("write error:", err)
	}
}
```

## Notes

- **`-scan-path` must be passed explicitly**: the default value is an empty string, so the `os.Stat("")` inside `ScanDuplicateFile("")` fails and `pkg/file` returns `目录不存在: ...`; the program prints `Error scanning duplicate files: 目录不存在: ...` and then `return`s immediately. If the argument is omitted, the current directory is not scanned.
- **The exit code is always 0**: both error branches are only `fmt.Println` + `return`, with no `os.Exit(1)` and no `log.Fatal`. Scripts/CI cannot rely on the exit code to judge success; you have to check yourself whether the output file was created and whether its content is non-empty.
- **Error messages are mixed with normal output on stdout**: on success the program prints nothing, and failure messages also go to stdout (`fmt.Println`), so redirecting the output captures errors but cannot distinguish them from normal output.
- **The output file is overwritten every run**: `os.WriteFile` truncates an existing file; the permission argument is `0644` (in practice affected by umask). The output directory must already exist, otherwise the write fails.
- **The output file may be picked up by the scan itself**: if `-output-path` lies inside `-scan-path`, the report generated last time takes part in the next scan as an ordinary file (and will be judged a duplicate if the content is identical).
- **The scan scope includes hidden directories**: `GetFilesInfoRecursive` walks everything with `filepath.WalkDir`, so directories such as `.git` and `node_modules` are counted as well; the time and memory cost is significant in large repositories.
- **`-num-tends` semantics**: it only controls the concurrency slots of the hashing stage; raising it is not necessarily faster when disk IO is the bottleneck.

## Related files

- [../../pkg/file/duplicate.md](../../pkg/file/duplicate.md) — the three-stage filtering of `ScanDuplicateFile` and the `DuplicateReport` report format
- [../../pkg/file/duplicate_test.md](../../pkg/file/duplicate_test.md) — the duplicate-related tests in `pkg/file`
- [../../pkg/file/api.md](../../pkg/file/api.md) — the `FileInfo` / `FileInfoMap` data structures
- [../debug/main.md](../debug/main.md) — `debug_duplicate()` in the debug entry point: the same scanning logic, but it writes no file and hardcodes the parameters
