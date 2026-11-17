# cmd/debug/main.go

> 📅 最后更新日期: 2026/11/17

> 源文件: `cmd/debug/main.go`

## 作用

`cmd/debug` 是本仓库的内部开发调试入口（`package main`），用来手动验证 `pkg/file` 与 `pkg/units` 的行为，**不是面向用户的命令行工具**。

它不解析任何命令行参数，也没有 `flag` 定义。所有调试目标都写死在源码里：每个调试函数对应一种能力，`main()` 中只保留一个未注释的调用，其余全部注释掉。切换调试目标的方式就是**手动修改 `main()` 的注释**，重新 `go run`。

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

即：当前默认运行 `debug_duplicate()`，其余五个调试函数处于注释状态。

## 函数一览

| 函数 | 调用的库 API | 作用对象 | 输出 |
|------|--------------|----------|------|
| `debug_info()` | `file.GetFilesInfoRecursive` | 硬编码目录 `Q:\Project\CelestialForge\tests\testdata` | 逐个打印 `FileInfo` 结构体 |
| `debug_duplicate()` | `file.ScanDuplicateFile`、`file.DuplicateReport` | 当前工作目录 `.`，4 个并发槽位 | 打印重复文件报告 |
| `debug_bytes()` | `units.HumanBytes` | 内存中的常量值，不触碰文件 | 打印 `HumanBytes` 的格式化结果与原始字节数 |
| `debug_size()` | `file.GetDirSize` | 当前工作目录 `.` | 打印目录总大小 |
| `debug_mtime()` | `file.GetDirMtime` | 当前工作目录 `.` | 打印目录的最新修改时间 |
| `debug_hash()` | `file.GetFileMD5`、`file.GetFileSnapshotMD5` | 硬编码文件 `.\temp\duplicate.txt` | 打印完整 MD5 与 4KB 快照 MD5 |
| `main()` | — | — | 程序入口，仅调度上述函数之一 |

## 各调试函数

### `debug_info()`

```go
files, _ := file.GetFilesInfoRecursive(`Q:\Project\CelestialForge\tests\testdata`)
for _, file := range files {
	fmt.Println(file)
}
```

- 递归遍历硬编码的 Windows 绝对路径，得到 `file.FileInfoMap`（`map[路径]FileInfo`）。
- 打印的是 `FileInfo` **值**而不是键（路径）：输出形如 `{ 1KB 2026-06-28 ... }`。`FileInfo` 的字段为 `Path/Size/Mtime/Hash`，而 `GetFilesInfoRecursive` 构造时只填了 `Size` 与 `Mtime`，所以 `Path` 与 `Hash` 都是空值——**输出里看不到文件路径**。
- 返回的 `error` 被 `_` 丢弃，路径不存在时只会打印空内容，没有任何错误提示。

### `debug_duplicate()`

```go
identicalMap, _ := file.ScanDuplicateFile(`.`, 4)
identicalReport := file.DuplicateReport(identicalMap)
fmt.Println(identicalReport)
```

- 以当前工作目录为根做三级重复检测（大小 → 4KB 快照哈希 → 完整 SHA1），并发数固定为 4。
- `DuplicateReport` 在无重复时向 stdout 打印 `No identical items found.` 并返回空串，此时 `fmt.Println("")` 会再输出一个空行。
- 与 `cmd/duplicate` 的区别：这里不写文件、参数全部硬编码、错误被忽略。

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

演示 `units.HumanBytes`（`int64` 的包装类型）的整数单位格式化与 `Add` 加法。注意 `String()` 的实现是「按 TB→B 逐级整除、余数继续降级、整数部分拼接」，**不做小数舍入**，因此实际输出与源码中的行内注释不同：

| 变量 | 字节数 | 实际输出 | 源码注释 |
|------|--------|----------|----------|
| `a` | 1572864000 | `1GB 476MB` | `1.50 GB` |
| `b` | 512000 | `500KB` | `500.00 MB` |
| `sum` | 1573376000 | `1GB 476MB 500KB` | `1.95 GB` |
| `sum.Int64()` | 1573376000 | `1573376000` | `2097152000` |

行内注释是旧版（带两位小数）实现的残留，以 `pkg/units/bytes.go` 的当前实现为准。

### `debug_size()`

```go
dirSize, err := file.GetDirSize(`.`)
if err != nil {
	fmt.Printf("GetDirSize error: %v\n", err)
	return
}
fmt.Printf("dirSize = %s\n", dirSize)
```

统计当前目录（递归）下所有文件的总字节数，返回 `units.HumanBytes`，按 `1GB 476MB` 这类格式输出（只累加文件，不含目录项本身）。这是本文件中完整处理了 `error` 的函数之一。

### `debug_mtime()`

```go
dirMtime, err := file.GetDirMtime(`.`)
if err != nil {
	fmt.Printf("GetDirMtime error: %v\n", err)
	return
}
fmt.Printf("dirMtime = %s\n", dirMtime)
```

返回 `time.Time`，打印当前目录下所有文件的最新修改时间（只比较文件，不含目录项），例如 `2026-11-17 10:20:30.123 +0800 CST`。空目录会返回零值时间 `0001-01-01 00:00:00 +0000 UTC`。同样处理了 `error`。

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

- `GetFileMD5` 计算整文件 MD5；`GetFileSnapshotMD5` 只对文件前 4KB 计算 MD5（用于重复文件的快速预筛）。
- 路径为相对当前工作目录的 `.\temp\duplicate.txt`，文件不存在时两次调用都返回错误。
- **错误覆盖问题**：两次调用共用同一个 `err` 变量，第二次赋值会覆盖第一次。文件读取失败时打印的两处错误信息都来自 `GetFileSnapshotMD5`，`GetFileMD5` 的错误被吞掉；提示文案固定为 `GetFileMD5 error:`，即使实际失败的是快照哈希。

### `main()`

无参数、无 `flag`，只按注释状态调用一个调试函数。编译运行即可，不需要（也不接受）自定义参数。

## 运行方式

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

> `debug_duplicate()`、`debug_size()`、`debug_mtime()` 使用的 `.` 是**进程的工作目录**。在项目根目录运行会扫描/统计整个仓库（含 `.git`）。若想让 `.` 指向别的目录，可以在模块内切换工作目录后再运行（例如 `cd cmd/debug` 然后 `go run .`），或临时改写源码中的 `.`。

## 关键流程

```mermaid
flowchart TD
    Main["main()<br/>手动注释切换"] --> Choice{取消注释的函数}
    Choice -->|debug_info| Info["GetFilesInfoRecursive<br/>硬编码 testdata 目录"]
    Choice -->|debug_duplicate| Dup["ScanDuplicateFile('.', 4)<br/>→ DuplicateReport"]
    Choice -->|debug_bytes| Bytes["HumanBytes.Add<br/>整数单位格式化"]
    Choice -->|debug_size| Size["GetDirSize('.')"]
    Choice -->|debug_mtime| Mtime["GetDirMtime('.')"]
    Choice -->|debug_hash| Hash["GetFileMD5 / GetFileSnapshotMD5<br/>temp/duplicate.txt"]
    Info --> Print["fmt 输出到 stdout"]
    Dup --> Print
    Bytes --> Print
    Size --> Print
    Mtime --> Print
    Hash --> Print
```

## 注意事项

- **无 CLI 参数**：本入口不解析参数，不要按 `cmd/duplicate` 的用法传 `-scan-path` 之类的 flag（`flag` 包未引入，参数会被忽略）。
- **硬编码路径**：`debug_info()` 的 `Q:\Project\CelestialForge\tests\testdata` 与 `debug_hash()` 的 `.\temp\duplicate.txt` 都需要按本机环境存在，否则结果为空或直接报错。
- **错误处理不完整**：`debug_info()`、`debug_duplicate()` 丢弃 `error`；`debug_hash()` 存在 `err` 覆盖；只有 `debug_size()` / `debug_mtime()` 完整检查了错误。
- **调试代码不参与生产**：该目录只用于开发期验证，不被其他包导入（`package main`）。
- **测试数据依赖**：`tests/testdata/` 在 `.gitignore` 中，全新克隆的仓库里不存在，`debug_info()` 与依赖它的 `pkg/file` 测试都需要自行准备数据。

## 关联文件

- [../../pkg/file/info.md](../../pkg/file/info.md) — `GetFilesInfoRecursive` 递归收集文件信息
- [../../pkg/file/duplicate.md](../../pkg/file/duplicate.md) — `ScanDuplicateFile` / `DuplicateReport` 重复文件扫描与报告
- [../../pkg/file/size.md](../../pkg/file/size.md) — `GetDirSize` 目录大小
- [../../pkg/file/mtime.md](../../pkg/file/mtime.md) — `GetDirMtime` 目录修改时间
- [../../pkg/file/hash.md](../../pkg/file/hash.md) — `GetFileMD5` 与 `GetFileSnapshotMD5`
- [../../pkg/units/bytes.md](../../pkg/units/bytes.md) — `HumanBytes` 单位格式化与算术
- [../duplicate/main.md](../duplicate/main.md) — 同一套扫描逻辑的正式 CLI 版本
