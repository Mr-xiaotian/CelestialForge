# pkg/file/api.go

> 📅 最后更新日期: 2026/11/17

> 源文件: `pkg/file/api.go`

## 作用

`api.go` 不包含任何逻辑，只定义 `file` 包的两个基础类型：`FileInfo` 与 `FileInfoMap`。它们是 `info.go`、`duplicate.go`、`hash.go` 之间传递文件元信息的统一载体。

## 核心对象

### `FileInfo`

```go
type FileInfo struct {
	Path  string
	Size  units.HumanBytes
	Mtime time.Time
	Hash  string
}
```

| 字段 | 类型 | 说明 |
|------|------|------|
| `Path` | `string` | 文件完整路径 |
| `Size` | `units.HumanBytes` | 文件大小，底层是 `int64` 字节数 |
| `Mtime` | `time.Time` | 最后修改时间 |
| `Hash` | `string` | 十六进制哈希字符串 |

要点：

- `units.HumanBytes` 是 `int64` 的命名类型，`String()` 输出人类可读形式（如 `1KB 512B`，`<= 0` 时为 `0B`），并提供 `Add`/`Sub`/`Mul`/`Div`/`Mod` 运算方法。
- 字段均为导出字段，没有 JSON 标签，结构体本身没有方法。
- 四个字段都可比较，因此 `FileInfo` 可以直接作为 map 的键 —— `duplicate.go` 正是用 `map[FileInfo][]string` 承载扫描结果。

### `FileInfoMap`

```go
type FileInfoMap map[string]FileInfo
```

键为文件路径，值为对应的 `FileInfo`。注意各处的填充程度并不相同：

| 生产者 | `Path` | `Size` | `Mtime` | `Hash` |
|--------|--------|--------|---------|--------|
| `GetFilesInfoRecursive` | 空 | ✅ | ✅ | 空 |
| `getHashDuplicate`（结果映射的键） | 空 | ✅ | 零值 | ✅ |

路径信息由 map 的键承载，因此读取 `FileInfo.Path` 前要先确认数据来源，不要假设它一定有值。

## 使用示例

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

## 注意事项

- `FileInfo` 作为 map 键时，`time.Time` 字段参与比较；不同时区表示同一时刻的时间值并不相等。`duplicate.go` 之所以能安全使用它作键，是因为只填了 `Hash` 与 `Size`。
- `Size` 的算术请使用 `units.HumanBytes` 的方法或先转 `int64`，不要与裸 `int64` 直接混用。

## 关联文件

- [info.md](info.md) —— `GetFilesInfoRecursive` 生产 `FileInfoMap`
- [duplicate.md](duplicate.md) —— 以 `FileInfo` 作键返回 `map[FileInfo][]string`
- [size.md](size.md) —— `GetFileSize`/`GetDirSize` 返回 `units.HumanBytes`
- [mtime.md](mtime.md) —— `GetFileMtime`/`GetDirMtime` 返回 `time.Time`
- [../units/bytes.md](../units/bytes.md) —— `HumanBytes` 的格式化与运算
