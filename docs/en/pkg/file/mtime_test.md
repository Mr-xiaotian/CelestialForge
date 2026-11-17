# pkg/file/mtime_test.go

> 📅 Last Updated: 2026/11/17

> Source file: `pkg/file/mtime_test.go`

## Purpose

A black-box test (`package file_test`) that checks the return behavior of `GetFileMtime` for a normal file and a nonexistent file.

## Test functions

### `TestGetFileMtime`

Table-driven, 5 cases, with paths relative to the `pkg/file` package directory (`../../testdata/size_mtime/`):

| Case | Path | Expected error |
|------|------|:--------------:|
| Ordinary text file | `../../testdata/size_mtime/testfile.txt` | no |
| Empty file | `../../testdata/size_mtime/empty.txt` | no |
| Larger file | `../../testdata/size_mtime/large.bin` | no |
| JSON file | `../../testdata/size_mtime/data.json` | no |
| Nonexistent file | `../../testdata/size_mtime/nonexistent.txt` | yes |

Assertion logic (each case runs in its own `t.Run`):

1. `t.Fatalf` when `(err != nil) != tt.wantErr`; only "whether an error occurred" is compared.
2. Successful cases have two extra assertions:
   - `mtime.IsZero()` is false (a real time must be obtained);
   - `mtime.After(time.Now())` is false (it must not be a future time).
3. For successful cases `t.Logf("文件 %s 最后修改时间: %v", ...)` outputs the actual value.
4. Failure cases do not check the error message and do not use the returned time value.

> It only asserts "not zero, not in the future" and does not assert a specific timestamp — a file's mtime is determined by when the test data was written to disk, and hardcoding it would be unstable.

## Test data

Depends on `testdata/size_mtime/`, which is ignored by `.gitignore` and does not exist in the repository, so **it cannot be run directly at the moment**. This directory is shared with `size_test.go`, and the file sizes must match the exact values in [size_test.md](size_test.md):

| File | Bytes |
|------|-------|
| `testfile.txt` | 97 |
| `empty.txt` | 0 |
| `large.bin` | 1008 |
| `data.json` | 81 |
| `nonexistent.txt` | do not create |

The content does not affect this test (mtime only looks at the file system timestamp), so any content can be used to generate files of the sizes above.

Running (the data must be prepared first):

```bash
go test ./pkg/file -run 'TestGetFileMtime' -v
```

## Coverage and gaps

- Covered: the normal path of single-file mtime and the "file does not exist" branch.
- Not covered: `GetDirMtime` (directory walk, taking the maximum mtime, empty directory returning zero) and the "path is a directory" error branch.

## Related files

- [mtime.md](mtime.md) — the implementation under test
- [size_test.md](size_test.md) — shares the same set of `testdata/size_mtime/` data
