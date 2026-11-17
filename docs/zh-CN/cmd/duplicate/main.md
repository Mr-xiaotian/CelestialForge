# cmd/duplicate/main.go

> 📅 最后更新日期: 2026/11/17

> 源文件: `cmd/duplicate/main.go`

## 作用

`cmd/duplicate` 是仓库内**正式的命令行工具**：扫描指定目录下的重复文件，把格式化报告写入文件。

它本身只做三件事——解析 flag、调用 `pkg/file` 完成扫描与报告生成、写文件。全部业务逻辑在 `pkg/file` 中：

- `file.ScanDuplicateFile(path, numTends)`：三级过滤（文件大小 → 4KB 快照 SHA1 → 完整 SHA1），返回 `map[file.FileInfo][]string`（重复文件组 → 路径列表）。
- `file.DuplicateReport(identicalMap)`：把结果渲染成表格文本。
- `os.WriteFile(*outputPath, []byte(report), 0644)`：落盘。

## 命令行参数

| 参数 | 类型 | 默认值 | 说明 |
|------|------|--------|------|
| `-scan-path` | `string` | `""` | 要扫描的目录。**默认值无效，必须显式传入**（见「注意事项」） |
| `-output-path` | `string` | `duplicate_report.txt` | 报告输出文件路径，相对当前工作目录 |
| `-num-tends` | `int` | `4` | 并发数量，透传给 `CelestialGrow` 的 `grow.WithTenders` |

`flag` 包同时接受单横线与双横线写法（`-scan-path` 与 `--scan-path` 等价），查看帮助可执行 `go run ./cmd/duplicate -h`。

## 执行流程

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
    A["flag.Parse<br/>-scan-path / -output-path / -num-tends"] --> B["file.ScanDuplicateFile<br/>大小 → 4KB 快照 SHA1 → 完整 SHA1"]
    B -->|error| E1["fmt.Println 错误<br/>return（退出码 0）"]
    B --> C["file.DuplicateReport<br/>渲染表格文本"]
    C --> D["os.WriteFile<br/>0644 覆盖写入"]
    D -->|error| E2["fmt.Println 错误<br/>return（退出码 0）"]
    D --> F["完成（无任何成功提示）"]
```

## 报告内容

`DuplicateReport` 输出的文本结构（每个重复组一段；表格列左对齐、两列之间空两格，首行前有一个空行）：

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

- 每个重复组的序号从 `0` 开始，`Size` 是该组「单文件大小 × 副本数」的总占用；组之间按该值降序排序。
- **没有重复文件时**，`DuplicateReport` 向 stdout 打印 `No identical items found.` 并返回空字符串；`os.WriteFile` 仍会创建一个 0 字节的输出文件。

## 使用示例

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

在代码中复用同一套能力（不经过 CLI）：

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

## 注意事项

- **`-scan-path` 必须显式传入**：默认值是空字符串，`ScanDuplicateFile("")` 内部的 `os.Stat("")` 会失败，`pkg/file` 返回 `目录不存在: ...`，程序打印 `Error scanning duplicate files: 目录不存在: ...` 后直接 `return`。不传该参数时不会扫描当前目录。
- **退出码恒为 0**：两处错误分支都只是 `fmt.Println` + `return`，没有 `os.Exit(1)`，也没有 `log.Fatal`。脚本/CI 里不能靠退出码判断成功，需要自行检查输出文件是否生成、内容是否非空。
- **错误信息与正常输出混在 stdout**：成功时程序不打印任何内容，失败信息同样走 stdout（`fmt.Println`），因此重定向输出可以捕获错误但无法与正常输出区分。
- **输出文件每次覆盖**：`os.WriteFile` 会截断已有文件，权限参数 `0644`（实际受 umask 影响）。输出目录必须已存在，否则写入失败。
- **输出文件可能被自己扫到**：若 `-output-path` 位于 `-scan-path` 之内，上一次生成的报告会被当作普通文件参与下次扫描（内容相同则会被判为重复）。
- **扫描范围包含隐藏目录**：`GetFilesInfoRecursive` 用 `filepath.WalkDir` 全量遍历，`.git`、`node_modules` 等目录同样会被统计，大仓库下耗时与内存开销明显。
- **`-num-tends` 语义**：仅控制哈希阶段的并发槽位；磁盘 IO 是瓶颈时调大不一定更快。

## 关联文件

- [../../pkg/file/duplicate.md](../../pkg/file/duplicate.md) — `ScanDuplicateFile` 三级过滤与 `DuplicateReport` 报告格式
- [../../pkg/file/duplicate_test.md](../../pkg/file/duplicate_test.md) — `pkg/file` 中重复文件相关测试
- [../../pkg/file/api.md](../../pkg/file/api.md) — `FileInfo` / `FileInfoMap` 数据结构
- [../debug/main.md](../debug/main.md) — 调试入口中的 `debug_duplicate()`：同样的扫描逻辑，但不写文件、参数硬编码
