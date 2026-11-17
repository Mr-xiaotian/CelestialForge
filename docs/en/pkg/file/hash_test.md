# pkg/file/hash_test.go

> 📅 Last Updated: 2026/11/17

> Source file: `pkg/file/hash_test.go`

## Purpose

A black-box test (`package file_test`) that uses known SHA1 values to verify the whole-file hash of `GetFileSHA1` (i.e. `GetFileHash(path, SHA1)`).

## Test functions

### `TestGetFileSHA1`

Table-driven, 5 cases, with paths relative to the `pkg/file` package directory (`../../testdata/hash/`):

| Case | Path | Expected SHA1 | Expected error |
|------|------|---------------|:--------------:|
| Ordinary text file | `../../testdata/hash/testfile.txt` | `98ce93c7ae27eb5e9e7c7933163ad5545a2fa2bf` | no |
| Empty file | `../../testdata/hash/empty.txt` | `da39a3ee5e6b4b0d3255bfef95601890afd80709` | no |
| Larger file | `../../testdata/hash/large.bin` | `bbd47d1d53d8150aba6f81feecba834292350e41` | no |
| JSON file | `../../testdata/hash/data.json` | `421337b7ed8ad2680a9c6044490cddc31c1f92f9` | no |
| Nonexistent file | `../../testdata/hash/nonexistent.txt` | empty | yes |

Assertion logic (each case runs in its own `t.Run`):

1. `t.Fatalf` when `(err != nil) != tt.wantErr`; what is compared is "whether an error occurred", not the error content.
2. The hash string is compared only when `wantErr == false`, and must be **exactly equal** (lowercase hexadecimal, 40 characters).
3. Error cases do not check the specific error message.

Note that the expected value for the empty file, `da39a3ee...`, is exactly the SHA1 of empty input, which can be used to confirm that the implementation does not do extra byte processing.

## Test data

Depends on `testdata/hash/`, which is ignored by `.gitignore` and does not exist in the repository, so **it cannot be run directly at the moment**. Four real files are required:

| File | Requirement |
|------|-------------|
| `testfile.txt` | any text, but the content must match the SHA1 in the table above |
| `empty.txt` | 0 bytes |
| `large.bin` | binary content; the SHA1 must be `bbd47d1d...` |
| `data.json` | JSON content; the SHA1 must be `421337b7...` |
| `nonexistent.txt` | **do not create it**; the case depends on it not existing |

The hash is determined by the content and cannot be reconstructed "by size"; it can only be restored from the original fixture (or you can change the expected values in the cases).

Running (the data must be prepared first):

```bash
go test ./pkg/file -run 'TestGetFileSHA1' -v
```

## Coverage and gaps

- Covered: the normal path of whole-file hashing, an empty file, a larger file, and open failure.
- Not covered: `MD5`/`SHA256`, `GetFileSnapshotHash` and the other 5 of the 6 convenience functions, the exclusion and sorting logic of `GetDirHash`, the error branch for an invalid `HashType`.

## Related files

- [hash.md](hash.md) — the implementation under test
