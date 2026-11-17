# pkg/file/mtime.go

> 📅 最后更新日期: 2026/11/17

> 源文件: `pkg/file/mtime.go`

## 作用

查询修改时间：单文件用 `GetFileMtime`，整个目录（递归）用 `GetDirMtime` 取**最晚**的修改时间。前者会拒绝目录路径，后者只看文件、忽略目录条目。

## 核心函数

### `GetFileMtime`

```go
func GetFileMtime(path string) (time.Time, error)
```

| 参数 | 类型 | 说明 |
|------|------|------|
| `path` | `string` | 文件路径 |

| 返回值 | 类型 | 说明 |
|--------|------|------|
| 修改时间 | `time.Time` | `info.ModTime()` |
| `error` | `error` | 见下表 |

| 场景 | 返回 | 文案 |
|------|------|------|
| 路径不存在/无权限 | 零值 `time.Time` | `无法获取文件信息: <err>` |
| 路径是目录 | 零值 `time.Time` | `路径是目录而非文件: <path>` |
| 正常 | 文件修改时间 | — |

### `GetDirMtime`

```go
func GetDirMtime(path string) (time.Time, error)
```

| 参数 | 类型 | 说明 |
|------|------|------|
| `path` | `string` | 目录路径 |

| 返回值 | 类型 | 说明 |
|--------|------|------|
| 修改时间 | `time.Time` | 目录下所有文件中最晚的 `ModTime` |
| `error` | `error` | `filepath.WalkDir` 的错误 |

行为细节：

- 用 `filepath.WalkDir` 递归遍历，回调收到错误时直接返回，遍历中止。
- 只比较**非目录**条目，目录自身的 mtime 不参与。
- 以零值时间为起点，用 `time.Time.After` 逐步取最大。
- 目录下没有任何文件时返回零值时间且 `err == nil`；调用方应额外判断 `IsZero()`。
- 出错时返回的是"已遍历到的最晚时间 + 错误"，并不保证是完整目录的最大值。

## 使用示例

```go
package main

import (
	"fmt"
	"log"

	"github.com/Mr-xiaotian/CelestialForge/pkg/file"
)

func main() {
	mtime, err := file.GetFileMtime("data/config.yaml")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("文件修改时间:", mtime.Format("2006-01-02 15:04:05"))

	dirMtime, err := file.GetDirMtime("data/project")
	if err != nil {
		log.Fatal(err)
	}
	if dirMtime.IsZero() {
		fmt.Println("目录下没有文件")
		return
	}
	fmt.Println("目录最晚修改时间:", dirMtime.Format("2006-01-02 15:04:05"))
}
```

## 注意事项

- `GetDirMtime` 的语义是"内容最后一次被修改的时间"，而不是目录 inode 的 mtime；删除文件不会让结果变大。
- 时间带时区信息（来自文件系统），直接比较两个 `time.Time` 前请确认时区一致。

## 关联文件

- [api.md](api.md) —— `FileInfo.Mtime` 同类型
- [size.md](size.md) —— 同构的大小查询
- [mtime_test.md](mtime_test.md) —— 对应测试
