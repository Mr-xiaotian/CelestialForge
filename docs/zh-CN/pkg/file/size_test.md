# pkg/file/size_test.go

> 📅 最后更新日期: 2026/11/17

> 源文件: `pkg/file/size_test.go`

## 作用

黑盒测试（`package file_test`），校验 `GetFileSize` 的精确字节数与错误分支（文件不存在、路径是目录）。

## 测试函数

### `TestGetFileSize`

表驱动，6 个用例，路径均相对 `pkg/file` 包目录（`../../testdata/size_mtime/`）：

| 用例 | 路径 | 期望字节数 | 期望错误 |
|------|------|-----------:|:--------:|
| 普通文本文件 | `../../testdata/size_mtime/testfile.txt` | 97 | 否 |
| 空文件 | `../../testdata/size_mtime/empty.txt` | 0 | 否 |
| 较大文件 | `../../testdata/size_mtime/large.bin` | 1008 | 否 |
| JSON文件 | `../../testdata/size_mtime/data.json` | 81 | 否 |
| 不存在的文件 | `../../testdata/size_mtime/nonexistent.txt` | 0 | 是 |
| 目录而非文件 | `../../testdata/size_mtime` | 0 | 是 |

断言逻辑（每个用例独立 `t.Run`）：

1. `(err != nil) != tt.wantErr` 时 `t.Fatalf`，只比较"是否出错"。
2. 成功用例使用 `int64(size) != tt.wantSize` 比对精确字节数（`units.HumanBytes` 底层即 `int64`）。
3. 失败用例不校验错误文案，也不校验返回值大小 —— 表中 `0` 只是占位，不构成断言。

"目录而非文件"用例直接指向 `testdata/size_mtime` 目录本身，用于验证 `GetFileSize` 拒绝目录路径。

## 测试数据

依赖 `testdata/size_mtime/`，被 `.gitignore` 忽略，仓库中不存在，**当前无法直接运行**。文件大小必须精确：

```powershell
New-Item -ItemType Directory -Force testdata/size_mtime | Out-Null
[IO.File]::WriteAllBytes("testdata/size_mtime/testfile.txt", (New-Object byte[] 97))
[IO.File]::WriteAllBytes("testdata/size_mtime/empty.txt", (New-Object byte[] 0))
[IO.File]::WriteAllBytes("testdata/size_mtime/large.bin", (New-Object byte[] 1008))
[IO.File]::WriteAllBytes("testdata/size_mtime/data.json", (New-Object byte[] 81))
# 不要创建 nonexistent.txt
```

本测试只关心大小，内容任意；同一目录被 [mtime_test.md](mtime_test.md) 共用，该测试同样只依赖时间戳，不依赖内容。

运行（需先备好数据）：

```bash
go test ./pkg/file -run 'TestGetFileSize' -v
```

## 覆盖与缺口

- 覆盖：普通/空/较大文件大小、文件不存在、目录被拒绝。
- 未覆盖：`GetDirSize`（递归累加、空目录、不可访问子项）、无权限等 `os.Stat` 的其他错误分支。

## 关联文件

- [size.md](size.md) —— 被测实现
- [mtime_test.md](mtime_test.md) —— 共用同一套 `testdata/size_mtime/` 数据
