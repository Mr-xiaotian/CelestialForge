# pkg/file/info.go

> 📅 最后更新日期: 2026/11/17

> 源文件: `pkg/file/info.go`

## 作用

递归遍历目录，收集所有文件的**大小**与**修改时间**，生成 `FileInfoMap`。它是重复文件扫描流水线的第一环，也是"只想知道目录里有哪些文件、多大、什么时候改过"时的通用入口。

## 核心函数

### `GetFilesInfoRecursive`

```go
func GetFilesInfoRecursive(root string) (FileInfoMap, error)
```

| 参数 | 类型 | 说明 |
|------|------|------|
| `root` | `string` | 遍历起点，可以是目录，也可以是单个文件 |

| 返回值 | 类型 | 说明 |
|--------|------|------|
| 文件信息 | `FileInfoMap` | 键为遍历产生的路径（`filepath.WalkDir` 给出的形式，前缀与 `root` 一致） |
| `error` | `error` | 预检失败或遍历出错 |

行为细节：

1. 先用 `os.Stat(root)` 预检，只要返回错误就包装成 `目录不存在: <err>` 返回（`os.IsExist` 在该分支恒为 false，因此"权限不足"等其他 Stat 错误也会被冠以同样文案）。
2. 用 `filepath.WalkDir` 遍历，回调中：
   - 回调收到 `err != nil` 时**直接返回该错误**，遍历中止（注释写的是"跳过"，实际行为是中断）。
   - `d.IsDir()` 为真则返回 `nil`，目录本身不产生条目。
   - 其余条目读取 `d.Info()`，写入 `files[path] = FileInfo{Size: units.NewHumanBytes(info.Size()), Mtime: info.ModTime()}`。
3. 返回 map 与 `WalkDir` 的错误；出错时 map 中仍保留已收集到的部分（调用方需要自行判断是否可用）。

字段填充：**只填 `Size` 与 `Mtime`**，`Hash` 为空、`Path` 为空（路径由 map 键承载）。

由于 `root` 也可以是文件：此时 `WalkDir` 回调一次，该文件会以 `root` 为键加入结果。

## 使用示例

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

## 注意事项

- 大小来自 `DirEntry.Info()`，对符号链接而言是链接自身的信息（`WalkDir` 不跟随链接），不会展开到目标。
- 遍历顺序由 `filepath.WalkDir` 决定（词法顺序），map 本身无序，需要稳定输出时自行排序。
- `d.Info()` 的错误被忽略；一旦取元信息失败会得到 `nil` 并触发空指针，属于已知薄弱点。
- `Hash` 字段恒为空，需要哈希请配合 [hash.md](hash.md) 中的函数另行计算。

## 关联文件

- [api.md](api.md) —— 返回类型 `FileInfo` / `FileInfoMap`
- [duplicate.md](duplicate.md) —— `ScanDuplicateFile` 的第一步
- [size.md](size.md) / [mtime.md](mtime.md) —— 单文件、单目录维度的查询
