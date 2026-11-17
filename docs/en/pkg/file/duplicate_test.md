# pkg/file/duplicate_test.go

> 📅 Last Updated: 2026/11/17

> Source file: `pkg/file/duplicate_test.go`

## Purpose

A black-box test (`package file_test`) verifying the end-to-end behavior of `ScanDuplicateFile` + `DuplicateReport`: it scans `testdata/duplicate/` and checks that the report contains the key fields.

## Test functions

### `TestDuplicateReport`

```go
duplicates, err := file.ScanDuplicateFile(filepath.Join("../../testdata", "duplicate"), 4)
```

| Step | Assertion |
|------|-----------|
| Scan `testdata/duplicate/` with concurrency 4 | `err == nil`, otherwise `t.Fatalf("ScanDuplicateFile 失败: %v", err)` |
| Generate the report `file.DuplicateReport(duplicates)` | the report is not empty, otherwise `t.Fatal("DuplicateReport 返回了空报告")` |
| Check the report substrings | all 7 fragments in the table below must be present |

Fragments that must appear:

| Fragment | Source |
|----------|--------|
| `Identical items found:` | report title line |
| `Hash:` | the `N.Hash: ...` line of each group |
| `Total size of duplicate items:` | summary line |
| `Total number of duplicate items:` | summary line |
| `Item with the most duplicates:` | most-duplicated-item line |
| `dup_a1.txt` | duplicate file in the test data |
| `dup_b1.txt` | duplicate file in the test data |

Finally `t.Logf("生成的报告:\n%s", report)` outputs the full report to make troubleshooting easier.

> Asserting that `dup_a1.txt` and `dup_b1.txt` appear at the same time means the two must be judged as one duplicate group (exactly identical content), and the files must be non-empty — the first-stage filter excludes files of size 0.

### `TestDuplicateReportEmpty`

```go
report := file.DuplicateReport(nil)
```

| Input | Assertion |
|-------|-----------|
| `nil` | the return value is `""` (note that the implementation also prints `No identical items found.` to stdout) |

## Test data

Depends on `testdata/duplicate/`; this directory is ignored by `.gitignore` and does not exist in the repository, so **it cannot be run directly at the moment**.

Preparation (the content must be identical and the size must be greater than 0):

```powershell
New-Item -ItemType Directory -Force testdata/duplicate | Out-Null
Set-Content -Path testdata/duplicate/dup_a1.txt -Value "duplicate content" -NoNewline
Copy-Item testdata/duplicate/dup_a1.txt testdata/duplicate/dup_b1.txt
# 可选：再加一个不重复的文件，验证它不会出现在报告里
Set-Content -Path testdata/duplicate/unique.txt -Value "unique content" -NoNewline
```

Running (the data must be prepared first):

```bash
go test ./pkg/file -run 'TestDuplicateReport' -v
```

## Coverage and gaps

- Covered: the complete three-stage filtering chain (at least one duplicate group), the report format, the empty-input boundary.
- Not covered: the failure branches of `getSizeDuplicate` / `harvestStatusMap` (unreadable file, unfinished task), the boundary values of `numTends`, nested subdirectory scenarios.

## Related files

- [duplicate.md](duplicate.md) — the implementation under test
