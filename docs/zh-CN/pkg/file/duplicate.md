# pkg/file/duplicate.go

> 📅 最后更新日期: 2026/11/17

> 源文件: `pkg/file/duplicate.go`

## 作用

重复文件扫描。采用三级过滤流水线逐步缩小候选集，避免对目录下所有文件都做完整哈希：

1. **按大小分组** —— 纯内存操作，无额外 IO。
2. **前 4KB 快照哈希** —— 每份候选只读 4KB。
3. **完整文件哈希** —— 只对通过前两级的少量文件执行。

第 2、3 级把文件列表投喂给 `grow` 的 `SinglePlot` 并行执行，并挂一个打印进度的 watcher。最终结果以 `map[FileInfo][]string` 返回，键只填了 `Hash` 与 `Size`，值是内容相同的文件路径列表。

```mermaid
flowchart LR
    A[目录] --> B[GetFilesInfoRecursive<br/>收集 Size / Mtime]
    B --> C[getSizeDuplicate<br/>按 Size 分组]
    C -->|size>0 且份数>1| D[getSnapshotDuplicate<br/>4KB SHA1 并行计算]
    D -->|快照相同| E[getHashDuplicate<br/>全文件 SHA1 并行计算]
    E -->|哈希相同| F[map[FileInfo][]string]
    F --> G[DuplicateReport<br/>生成文本报告]
```

> `grow` 是外部包 `github.com/Mr-xiaotian/CelestialGrow/pkg/api` 的别名，本文件只做调用方使用：`NewSinglePlot`、`WithTenders`、`AddWatcher`、`NewPrintWatcher`、`Run`、`Harvest`。

## 核心函数

### `harvestStatusMap`（内部）

```go
func harvestStatusMap(plot *grow.SinglePlot[string, string]) (map[string]string, error)
```

把 plot 的收割结果还原成 `path -> hash`。`Harvest()` 返回记录切片，每条记录中：

| 字段 | 用途 |
|------|------|
| `SeedJSON` | JSON 编码的输入，即文件路径 |
| `FruitJSON` | JSON 编码的输出，即哈希值 |
| `Status` | 任务状态 |
| `WitherMessage` | 失败原因 |

处理规则与错误文案：

| 情况 | 行为 |
|------|------|
| `Status == "ripen"` | 反序列化 `FruitJSON` 得到哈希，写入结果 |
| `Status == "wither"` | 返回 `处理文件失败 "<path>": <WitherMessage>` |
| 其他状态 | 返回 `任务 "<path>" 处于未完成状态: <Status>` |
| `SeedJSON` 解析失败 | 返回 `解析任务路径失败: <err>` |
| `FruitJSON` 解析失败 | 返回 `解析任务结果失败: <err>` |

即：只要有一个文件读取失败或任务未完成，整个扫描就失败，不会降级为"跳过该文件"。

### `getSizeDuplicate`（内部）

```go
func getSizeDuplicate(fileInfoMap FileInfoMap) []string
```

第一级：按 `FileInfo.Size` 聚合，只保留**份数大于 1 且大小大于 0** 的分组，并把组内路径平铺成一个列表返回。

- 空文件（大小为 0）被显式排除，因此空文件永远不会被判为重复项。
- 返回的是候选路径，分组信息在这一步不保留。

### `getSnapshotDuplicate`（内部）

```go
func getSnapshotDuplicate(fileSizeDuplicates []string, numTends int) ([]string, error)
```

第二级：新建 plot `"SnapshotPlot"`，工作函数为 `GetFileSnapshotSHA1`（只读前 4KB），并发度 `grow.WithTenders(numTends)`，挂 `grow.NewPrintWatcher("Snapshoting files")`，用 `Run(paths, "INFO")` 投喂，再用 `harvestStatusMap` 收割。

随后按快照哈希再次分组，只返回份数大于 1 的路径（仍平铺）。

### `getHashDuplicate`（内部）

```go
func getHashDuplicate(fileSnapshotDuplicates []string, fileInfoMap FileInfoMap, numTends int) (map[FileInfo][]string, error)
```

第三级：新建 plot `"HashPlot"`，工作函数为 `GetFileSHA1`，watcher 文案 `"Hashing files"`，其余流程同上。

按完整哈希分组后，为每个份数大于 1 的分组构造键：

```go
FileInfo{Hash: hash, Size: fileInfoMap[paths[0]].Size}
```

即键里的 `Path` 为空、`Mtime` 为零值，`Size` 取自该组第一个文件在第一级收集到的大小（同组文件大小必然相同）。

## 公开 API

### `ScanDuplicateFile`

```go
func ScanDuplicateFile(path string, numTends int) (map[FileInfo][]string, error)
```

扫描目录下的重复文件，按 大小 → 快照哈希 → 完整哈希 三级过滤。

| 参数 | 类型 | 说明 |
|------|------|------|
| `path` | `string` | 要扫描的目录（也接受单个文件，此时结果必然为空） |
| `numTends` | `int` | 并行工作协程数，透传给 `grow.WithTenders`；`cmd/duplicate` 的默认值为 4 |

| 返回值 | 类型 | 说明 |
|--------|------|------|
| 重复分组 | `map[FileInfo][]string` | 键为 `{Hash, Size}`，值为路径列表 |
| `error` | `error` | 任一阶段失败即返回 |

错误来源：

- `GetFilesInfoRecursive`：如 `目录不存在: ...`、`filepath.WalkDir` 的遍历错误。
- 第二、三级：`harvestStatusMap` 包装的单文件错误，或 plot 本身返回的错误。

示例（`cmd/duplicate/main.go` 的写法）：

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

把扫描结果渲染成文本报告。

**空输入**：`len(identicalMap) == 0` 时向 **stdout** 打印一行 `\nNo identical items found.`，并返回空字符串 `""`（调用方拿到空内容属正常，不是错误）。

**排序**：按 `Size × 份数` 降序，即按该组重复项占用的总字节数从大到小。

**输出结构**（各元素以 `\n` 连接）：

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

细节：

- 每组表格由 `str.FormatTable(data, []string{"Item", "Size"})` 生成，表内 `Size` 列是**单文件**大小，不是组总大小。
- 组总大小 = `Size * units.NewHumanBytes(int64(份数))`；`HumanBytes` 底层为 `int64`，乘法结果就是总字节数。
- "Total size" 是把每组总大小相加，即包含每组的第一份，并不表示"可回收空间"。
- "最多重复项"取份数最大的组；份数并列时，取排序后靠前（即总大小更大）的那一组。

## 使用示例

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

## 注意事项

- 扫描结果是"内容完全相同"的文件组：大小相同、前 4KB 相同、完整 SHA1 相同。算法本身不做跨设备/跨挂载点判断。
- 第三级的 `GetFileSHA1` 需读取整个文件，磁盘 IO 是主要开销；`numTends` 过大会加剧随机读竞争。
- 管道任一文件读取失败会让整体扫描失败（见 `harvestStatusMap`），不会返回部分结果。
- 报告只包含重复组，不包含唯一文件；需要"唯一文件列表"时应自行用 `GetFilesInfoRecursive` 的结果做差集。

## 关联文件

- [api.md](api.md) —— `FileInfo` / `FileInfoMap`
- [info.md](info.md) —— 第一级数据来源 `GetFilesInfoRecursive`
- [hash.md](hash.md) —— `GetFileSnapshotSHA1`、`GetFileSHA1`
- [duplicate_test.md](duplicate_test.md) —— 报告相关测试
- [../str/table.md](../str/table.md) —— `str.FormatTable`
