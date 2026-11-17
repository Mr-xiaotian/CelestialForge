# pkg/file/size.go

> 📅 最后更新日期: 2026/11/17

> 源文件: `pkg/file/size.go`

## 作用

查询大小：单文件用 `GetFileSize`，整个目录（递归）用 `GetDirSize` 累加所有文件字节数。返回值统一为 `units.HumanBytes`，既可直接参与运算，也可 `String()` 输出为人类可读文本。

## 核心函数

### `GetFileSize`

```go
func GetFileSize(path string) (units.HumanBytes, error)
```

| 参数 | 类型 | 说明 |
|------|------|------|
| `path` | `string` | 文件路径 |

| 返回值 | 类型 | 说明 |
|--------|------|------|
| 大小 | `units.HumanBytes` | `info.Size()` 字节数 |
| `error` | `error` | 见下表 |

| 场景 | 返回 | 文案 |
|------|------|------|
| 路径不存在/无权限 | `0` | `无法获取文件信息: <err>` |
| 路径是目录 | `0` | `路径是目录而非文件: <path>` |
| 正常 | 文件字节数 | — |

### `GetDirSize`

```go
func GetDirSize(path string) (units.HumanBytes, error)
```

递归累加目录下所有文件的字节数。

| 参数 | 类型 | 说明 |
|------|------|------|
| `path` | `string` | 目录路径 |

| 返回值 | 类型 | 说明 |
|--------|------|------|
| 大小 | `units.HumanBytes` | 所有非目录条目大小之和 |
| `error` | `error` | `filepath.WalkDir` 的错误 |

行为细节：

- `filepath.WalkDir` 遍历，回调收到错误时直接返回，遍历中止。
- 只累加 `!d.IsDir()` 的条目；目录自身的大小不计入。
- 路径不存在时 `WalkDir` 会把错误交给回调，回调原样返回，因此结果是 `0B` 加一个错误。
- 出错时返回的是"已累加的部分大小 + 错误"。
- 累加基于 `Info().Size()`（逻辑大小），不是磁盘占用，稀疏文件与压缩文件不会被特别处理。

## 使用示例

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

## 注意事项

- `units.HumanBytes` 的 `String()` 对 `<= 0` 一律输出 `0B`。
- 目录中若有无法访问的子项，遍历会中断并返回错误，此时结果不完整。
- 需要"每个文件多大"的明细请用 [info.md](info.md) 的 `GetFilesInfoRecursive`。

## 关联文件

- [api.md](api.md) —— `FileInfo.Size` 同类型
- [mtime.md](mtime.md) —— 同构的修改时间查询
- [size_test.md](size_test.md) —— 对应测试
- [../units/bytes.md](../units/bytes.md) —— `HumanBytes` 的格式化与运算
