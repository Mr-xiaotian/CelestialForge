# pkg/str/table.go

> 📅 最后更新日期: 2026/11/17

> 源文件: `pkg/str/table.go`

## 作用

提供纯文本表格格式化函数 `FormatTable`：把二维字符串数据渲染成等宽文本表格，用于在报告中输出对齐的清单。仓库内的调用方是 `pkg/file/duplicate.go` 的 `DuplicateReport`，它用本函数打印重复文件的路径与大小。

## 核心函数

```go
func FormatTable(data [][]string, columns []string) string
```

| 参数 | 类型 | 说明 |
|------|------|------|
| `data` | `[][]string` | 数据行，每行是若干单元格 |
| `columns` | `[]string` | 表头列名，同时决定列数 |

返回值是完整的表格文本，**每一行都以 `\n` 结尾**，包括最后一行。

## 输出结构

输出固定由三部分组成：

1. **表头行**：按列顺序输出列名，左对齐并补齐到该列宽度，列与列之间写两个空格。
2. **分隔线行**：每列输出由 `strings.Repeat("-", 列宽)` 生成的连字符，列与列之间同样是两个空格。
3. **数据行**：按 `data` 顺序输出，单元格左对齐补齐，列间两个空格。

列宽计算规则：

- 初始宽度取列名的 `len()`；
- 遍历所有数据行，若 `len(cell) > widths[i]` 则更新，索引超出列数的单元格不参与宽度计算；
- 单元格格式化使用 `fmt.Sprintf("%-*s", widths[i], cell)`，即按宽度左对齐补空格。

例如：

```go
data := [][]string{
    {"/data/file1.txt", "1.2 MB"},
    {"/data/file2.txt", "3.4 MB"},
    {"/data/subdir/file3.txt", "567 KB"},
}
fmt.Print(str.FormatTable(data, []string{"Item", "Size"}))
```

实际输出（`Item` 列宽 22，`Size` 列宽 6；表头行末尾有两个补位空格）：

```text
Item                    Size
----------------------  ------
/data/file1.txt         1.2 MB
/data/file2.txt         3.4 MB
/data/subdir/file3.txt  567 KB
```

## 重要细节

### 宽度按字节长度计算，中文会错位

列宽来自 `len(cell)`，即 **UTF-8 字节数**，不是字符数，也不是终端显示宽度。而 `fmt` 的 `%-*s` 宽度以 **rune 数** 计，分隔线则直接重复字节数个 `-`。三者口径不一致，任何非 ASCII 单元格都会让内容与分隔线对不齐：

```go
fmt.Printf("%q\n", str.FormatTable(
    [][]string{{"中文", "1KB"}},
    []string{"名称", "大小"},
))
// "名称      大小    \n------  ------\n中文      1KB   \n"
```

`名称` 占 6 字节，于是列宽为 6，但实际字符只有 2 个；表头和分隔线看似 6 列，数据行的显示宽度却是 8 列。含中文、emoji、全角符号的表格都会出现这种错位，调用方需要自行按显示宽度预格式化单元格，或避免在表格中混用中英文。

### 行尾与列数不齐的行为

| 情况 | 实际行为 |
|------|---------|
| 最后一列 | 同样补齐到列宽，因此每行末尾通常带空格 |
| 数据行的单元格多于 `columns` | 多余单元格的内容被丢弃，但仍会为每个多余单元格输出列间分隔空格，行尾会多出若干空格 |
| 数据行的单元格少于 `columns` | 不补齐缺失列，该行比其他行短 |
| `data` 为空 | 仍然输出表头行与分隔线行 |
| `columns` 为空 | 输出退化为若干空行/空格行，调用方应保证列名非空 |

此外，单元格内容不会被转义或换行处理：单元格内含 `\n`、`\t` 或 ANSI 颜色码都会破坏表格结构。

### 使用 `fmt.Print` 而非 `fmt.Println`

因为返回值本身已以换行结尾，用 `fmt.Println(table)` 会在末尾多出一个空行，推荐直接 `fmt.Print(table)`。

## 使用示例

```go
package main

import (
	"fmt"

	"github.com/Mr-xiaotian/CelestialForge/pkg/str"
)

func main() {
	data := [][]string{
		{"/data/file1.txt", "1.2 MB"},
		{"/data/file2.txt", "3.4 MB"},
		{"/data/subdir/file3.txt", "567 KB"},
	}
	columns := []string{"Item", "Size"}

	table := str.FormatTable(data, columns)
	fmt.Print(table)
	// Item                    Size
	// ----------------------  ------
	// /data/file1.txt         1.2 MB
	// /data/file2.txt         3.4 MB
	// /data/subdir/file3.txt  567 KB
}
```

## 关联文件

- [../file/duplicate.md](../file/duplicate.md) —— `DuplicateReport` 使用 `FormatTable` 输出重复文件清单
