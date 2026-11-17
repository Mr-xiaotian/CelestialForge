# pkg/file/mtime_test.go

> 📅 最后更新日期: 2026/11/17

> 源文件: `pkg/file/mtime_test.go`

## 作用

黑盒测试（`package file_test`），校验 `GetFileMtime` 对正常文件与不存在文件的返回行为。

## 测试函数

### `TestGetFileMtime`

表驱动，5 个用例，路径均相对 `pkg/file` 包目录（`../../testdata/size_mtime/`）：

| 用例 | 路径 | 期望错误 |
|------|------|:--------:|
| 普通文本文件 | `../../testdata/size_mtime/testfile.txt` | 否 |
| 空文件 | `../../testdata/size_mtime/empty.txt` | 否 |
| 较大文件 | `../../testdata/size_mtime/large.bin` | 否 |
| JSON文件 | `../../testdata/size_mtime/data.json` | 否 |
| 不存在的文件 | `../../testdata/size_mtime/nonexistent.txt` | 是 |

断言逻辑（每个用例独立 `t.Run`）：

1. `(err != nil) != tt.wantErr` 时 `t.Fatalf`，只比较"是否出错"。
2. 成功用例额外两条断言：
   - `mtime.IsZero()` 为假（必须拿到真实时间）；
   - `mtime.After(time.Now())` 为假（不能是未来时间）。
3. 成功用例 `t.Logf("文件 %s 最后修改时间: %v", ...)` 输出实际值。
4. 失败用例不校验错误文案，也不使用返回的时间值。

> 只断言"不为零、不在未来"，不断言具体时间戳 —— 文件 mtime 由测试数据的落盘时间决定，写死会不稳定。

## 测试数据

依赖 `testdata/size_mtime/`，被 `.gitignore` 忽略，仓库中不存在，**当前无法直接运行**。该目录与 `size_test.go` 共用，文件大小需满足 [size_test.md](size_test.md) 中的精确值：

| 文件 | 字节数 |
|------|--------|
| `testfile.txt` | 97 |
| `empty.txt` | 0 |
| `large.bin` | 1008 |
| `data.json` | 81 |
| `nonexistent.txt` | 不要创建 |

内容不影响本测试（mtime 只看文件系统时间戳），因此可用任意内容按上述大小生成。

运行（需先备好数据）：

```bash
go test ./pkg/file -run 'TestGetFileMtime' -v
```

## 覆盖与缺口

- 覆盖：单文件 mtime 的正常路径与"文件不存在"分支。
- 未覆盖：`GetDirMtime`（目录遍历、取最大 mtime、空目录返回零值）、"路径是目录"的错误分支。

## 关联文件

- [mtime.md](mtime.md) —— 被测实现
- [size_test.md](size_test.md) —— 共用同一套 `testdata/size_mtime/` 数据
