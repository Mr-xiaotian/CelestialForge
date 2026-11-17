# pkg/file/hash_test.go

> 📅 最后更新日期: 2026/11/17

> 源文件: `pkg/file/hash_test.go`

## 作用

黑盒测试（`package file_test`），用已知 SHA1 值校验 `GetFileSHA1`（即 `GetFileHash(path, SHA1)`）的完整文件哈希。

## 测试函数

### `TestGetFileSHA1`

表驱动，5 个用例，路径均相对 `pkg/file` 包目录（`../../testdata/hash/`）：

| 用例 | 路径 | 期望 SHA1 | 期望错误 |
|------|------|-----------|:--------:|
| 普通文本文件 | `../../testdata/hash/testfile.txt` | `98ce93c7ae27eb5e9e7c7933163ad5545a2fa2bf` | 否 |
| 空文件 | `../../testdata/hash/empty.txt` | `da39a3ee5e6b4b0d3255bfef95601890afd80709` | 否 |
| 较大文件 | `../../testdata/hash/large.bin` | `bbd47d1d53d8150aba6f81feecba834292350e41` | 否 |
| JSON文件 | `../../testdata/hash/data.json` | `421337b7ed8ad2680a9c6044490cddc31c1f92f9` | 否 |
| 不存在的文件 | `../../testdata/hash/nonexistent.txt` | 空 | 是 |

断言逻辑（每个用例独立 `t.Run`）：

1. `(err != nil) != tt.wantErr` 时 `t.Fatalf`，比较的是"是否出错"而不是错误内容。
2. 仅在 `wantErr == false` 时比较哈希字符串，必须**完全相等**（小写十六进制，40 字符）。
3. 出错用例不校验具体错误文案。

注意空文件的期望值 `da39a3ee...` 正是空输入的 SHA1，可用于确认实现没有多做字节处理。

## 测试数据

依赖 `testdata/hash/`，被 `.gitignore` 忽略，仓库中不存在，**当前无法直接运行**。需要四个真实文件：

| 文件 | 要求 |
|------|------|
| `testfile.txt` | 任意文本，但内容必须与上表 SHA1 对应 |
| `empty.txt` | 0 字节 |
| `large.bin` | 二进制内容，SHA1 必须为 `bbd47d1d...` |
| `data.json` | JSON 内容，SHA1 必须为 `421337b7...` |
| `nonexistent.txt` | **不要创建**，用例依赖它不存在 |

哈希由内容决定，无法"按大小"重建，只能从原始 fixture 恢复（或改动用例中的期望值）。

运行（需先备好数据）：

```bash
go test ./pkg/file -run 'TestGetFileSHA1' -v
```

## 覆盖与缺口

- 覆盖：完整文件哈希的正常路径、空文件、较大文件、打开失败。
- 未覆盖：`MD5`/`SHA256`、`GetFileSnapshotHash` 及 6 个便捷函数中的其余 5 个、`GetDirHash` 的排除与排序逻辑、非法 `HashType` 的错误分支。

## 关联文件

- [hash.md](hash.md) —— 被测实现
