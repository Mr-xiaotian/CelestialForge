# pkg/file/duplicate_test.go

> 📅 最后更新日期: 2026/11/17

> 源文件: `pkg/file/duplicate_test.go`

## 作用

黑盒测试（`package file_test`），验证 `ScanDuplicateFile` + `DuplicateReport` 的端到端行为：扫描 `testdata/duplicate/`，检查报告包含关键字段。

## 测试函数

### `TestDuplicateReport`

```go
duplicates, err := file.ScanDuplicateFile(filepath.Join("../../testdata", "duplicate"), 4)
```

| 步骤 | 断言 |
|------|------|
| 扫描 `testdata/duplicate/`，并发度 4 | `err == nil`，否则 `t.Fatalf("ScanDuplicateFile 失败: %v", err)` |
| 生成报告 `file.DuplicateReport(duplicates)` | 报告不为空，否则 `t.Fatal("DuplicateReport 返回了空报告")` |
| 检查报告子串 | 必须同时包含下表 7 个片段 |

必须出现的片段：

| 片段 | 来源 |
|------|------|
| `Identical items found:` | 报告标题行 |
| `Hash:` | 每组的 `N.Hash: ...` 行 |
| `Total size of duplicate items:` | 总计行 |
| `Total number of duplicate items:` | 总计行 |
| `Item with the most duplicates:` | 最多重复项行 |
| `dup_a1.txt` | 测试数据中的重复文件 |
| `dup_b1.txt` | 测试数据中的重复文件 |

最后 `t.Logf("生成的报告:\n%s", report)` 输出完整报告，便于排查。

> 断言 `dup_a1.txt` 与 `dup_b1.txt` 同时出现，意味着二者必须被判定为同一组重复文件（内容完全相同），且文件非空 —— 第一级过滤会排除大小为 0 的文件。

### `TestDuplicateReportEmpty`

```go
report := file.DuplicateReport(nil)
```

| 输入 | 断言 |
|------|------|
| `nil` | 返回值为 `""`（注意实现会顺带向 stdout 打印 `No identical items found.`） |

## 测试数据

依赖 `testdata/duplicate/`，该目录被 `.gitignore` 忽略，仓库中不存在，**当前无法直接运行**。

准备方式（内容必须一致、大小必须大于 0）：

```powershell
New-Item -ItemType Directory -Force testdata/duplicate | Out-Null
Set-Content -Path testdata/duplicate/dup_a1.txt -Value "duplicate content" -NoNewline
Copy-Item testdata/duplicate/dup_a1.txt testdata/duplicate/dup_b1.txt
# 可选：再加一个不重复的文件，验证它不会出现在报告里
Set-Content -Path testdata/duplicate/unique.txt -Value "unique content" -NoNewline
```

运行（需先备好数据）：

```bash
go test ./pkg/file -run 'TestDuplicateReport' -v
```

## 覆盖与缺口

- 覆盖：三级过滤的完整链路（至少一组重复）、报告格式、空输入边界。
- 未覆盖：`getSizeDuplicate` / `harvestStatusMap` 的失败分支（文件不可读、任务未完成）、`numTends` 的边界值、嵌套子目录场景。

## 关联文件

- [duplicate.md](duplicate.md) —— 被测实现
