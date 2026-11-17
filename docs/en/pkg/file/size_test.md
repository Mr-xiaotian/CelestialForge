# pkg/file/size_test.go

> 📅 Last Updated: 2026/11/17

> Source file: `pkg/file/size_test.go`

## Purpose

A black-box test (`package file_test`) that checks the exact byte counts returned by `GetFileSize` and its error branches (file does not exist, path is a directory).

## Test functions

### `TestGetFileSize`

Table-driven, 6 cases, with paths relative to the `pkg/file` package directory (`../../testdata/size_mtime/`):

| Case | Path | Expected bytes | Expected error |
|------|------|---------------:|:--------------:|
| Ordinary text file | `../../testdata/size_mtime/testfile.txt` | 97 | no |
| Empty file | `../../testdata/size_mtime/empty.txt` | 0 | no |
| Larger file | `../../testdata/size_mtime/large.bin` | 1008 | no |
| JSON file | `../../testdata/size_mtime/data.json` | 81 | no |
| Nonexistent file | `../../testdata/size_mtime/nonexistent.txt` | 0 | yes |
| Directory instead of a file | `../../testdata/size_mtime` | 0 | yes |

Assertion logic (each case runs in its own `t.Run`):

1. `t.Fatalf` when `(err != nil) != tt.wantErr`; only "whether an error occurred" is compared.
2. Successful cases compare the exact byte count with `int64(size) != tt.wantSize` (`units.HumanBytes` is `int64` underneath).
3. Failure cases do not check the error message and do not check the returned size — the `0` in the table is only a placeholder and does not constitute an assertion.

The "directory instead of a file" case points directly at the `testdata/size_mtime` directory itself, verifying that `GetFileSize` rejects directory paths.

## Test data

Depends on `testdata/size_mtime/`, which is ignored by `.gitignore` and does not exist in the repository, so **it cannot be run directly at the moment**. The file sizes must be exact:

```powershell
New-Item -ItemType Directory -Force testdata/size_mtime | Out-Null
[IO.File]::WriteAllBytes("testdata/size_mtime/testfile.txt", (New-Object byte[] 97))
[IO.File]::WriteAllBytes("testdata/size_mtime/empty.txt", (New-Object byte[] 0))
[IO.File]::WriteAllBytes("testdata/size_mtime/large.bin", (New-Object byte[] 1008))
[IO.File]::WriteAllBytes("testdata/size_mtime/data.json", (New-Object byte[] 81))
# 不要创建 nonexistent.txt
```

This test only cares about size, so the content can be anything; the same directory is shared with [mtime_test.md](mtime_test.md), and that test likewise depends only on timestamps, not on content.

Running (the data must be prepared first):

```bash
go test ./pkg/file -run 'TestGetFileSize' -v
```

## Coverage and gaps

- Covered: sizes of ordinary/empty/larger files, a nonexistent file, and a directory being rejected.
- Not covered: `GetDirSize` (recursive accumulation, empty directory, inaccessible child entries), and the other `os.Stat` error branches such as no permission.

## Related files

- [size.md](size.md) — the implementation under test
- [mtime_test.md](mtime_test.md) — shares the same set of `testdata/size_mtime/` data
