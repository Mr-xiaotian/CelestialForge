# bench/bench_hash_test.go

> 📅 Last Updated: 2026/11/17

> Source file: `bench/bench_hash_test.go`

## Purpose

The only file in the `bench` package (`package bench`), it is a set of **file hash performance benchmarks**. It does not verify hash correctness (that belongs to the tests in `pkg/file`); it only answers two questions:

1. How throughput changes for the same algorithm at different file sizes (1KB → 100MB).
2. The relative speed of the MD5 / SHA1 / SHA256 algorithms on the same file (10MB).

All benchmarks measure the elapsed time of real file reading + hashing through `pkg/file`'s `file.GetFileHash(path, hashType)`, and use `b.SetBytes` to declare the number of bytes processed per operation, so `go test -bench` prints an `MB/s` throughput column directly.

## Benchmark matrix

| Dimension | Values |
|-----------|--------|
| File size (`fileSizes`) | `1KB`(1<<10), `1MB`(1<<20), `10MB`(10<<20), `100MB`(100<<20) |
| Hash algorithm (`hashTypes`) | `MD5`(`file.MD5`), `SHA1`(`file.SHA1`), `SHA256`(`file.SHA256`) |
| Sub-benchmark naming | `BenchmarkFileHash/<大小>/<算法>`, for example `BenchmarkFileHash/10MB/SHA256` |

`file.HashType` is a string type, with the constants `"md5"`, `"sha1"`, and `"sha256"` respectively.

## Functions

### `generateTempFile(dir string, size int64) (string, error)`

Creates a temp file under `dir` with `os.CreateTemp(dir, "benchfile-*")`, then fills it with random data by looping `rand.Read` + `Write` using a **32KB buffer** until the number of bytes written reaches `size`.

- Each iteration writes only `min(32KB, size - written)` bytes, so files smaller than 32KB never get extra data written.
- On write failure it deletes the already-created file and returns the error; `defer f.Close()` guarantees the handle is released.
- Returns the full path of the temp file, so the benchmark can read it directly.

### `BenchmarkFileHash(b *testing.B)`

```go
// 结构简化示意：实际代码对每个 err 都做了 b.Fatalf 处理
tmpDir, _ := os.MkdirTemp("", "bench-hash-*")
defer os.RemoveAll(tmpDir)

// 每种大小只生成一次
for _, fs := range fileSizes {
	path, _ := generateTempFile(tmpDir, fs.size)
	testFiles[fs.name] = path
}

for _, fs := range fileSizes {
	for _, ht := range hashTypes {
		b.Run(fmt.Sprintf("%s/%s", fs.name, ht.name), func(b *testing.B) {
			info, _ := os.Stat(filePath)
			b.SetBytes(info.Size())
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				file.GetFileHash(filePath, ht.hashType)
			}
		})
	}
}
```

- The 4 test files (about 111MB of random data in total) are generated **only once** in the parent benchmark and shared by all sub-benchmarks.
- `b.SetBytes` uses the real size obtained from `os.Stat`; `b.ResetTimer` is called before timing, so the cost of file generation/stat is not counted in the sub-benchmarks.
- A hash failure calls `b.Fatalf`, aborting the entire benchmark.
- There are 4 × 3 = 12 sub-benchmarks in total; `b.N` is adapted by the testing framework, about 1 second per sub-benchmark by default.

### `BenchmarkHashComparison(b *testing.B)`

Generates a fixed **10MB** file inline in a separate temp directory (`os.MkdirTemp("", "bench-hash-cmp-*")`) (also a 32KB buffer filled with `rand.Read`, without reusing `generateTempFile`), then runs one sub-benchmark per algorithm, named simply `MD5` / `SHA1` / `SHA256`.

- Each sub-benchmark fixes `b.SetBytes(10 << 20)`, so throughput can be compared side by side in the same result table.
- Write errors are ignored here (`w, _ := f.Write`), and the hash result's `error` is not checked either — the benchmark only cares about speed; when something fails it shows up as an abnormally fast duration rather than a failure.
- Sub-benchmark names look like `BenchmarkHashComparison/SHA256`, commonly used for `benchstat` comparisons.

## How to run

```bash
# 运行 bench 包内全部基准（该包只有基准，没有 Test*，无需 -run 过滤）
go test -bench . ./bench/

# 等价写法
go test -bench=. -benchmem ./bench/

# 只跑 100MB 的 MD5 子基准
go test -bench 'BenchmarkFileHash/100MB/MD5$' ./bench/

# 只跑 10MB 这一档的全部算法
go test -bench 'BenchmarkFileHash/10MB/' ./bench/

# 只跑三算法横向对比
go test -bench 'BenchmarkHashComparison' ./bench/

# 固定迭代次数（快速冒烟，不做自适应）
go test -bench . -benchtime 10x ./bench/

# 每个基准跑 3 秒
go test -bench . -benchtime 3s ./bench/

# 重复 5 轮，便于 benchstat / 观察波动
go test -bench . -count 5 ./bench/ | tee bench.txt

# 不同 GOMAXPROCS 对比
go test -bench 'BenchmarkFileHash/10MB/' -cpu 1,4,8 ./bench/
```

Output example (the values vary with machine/disk; only the format is illustrative):

```text
BenchmarkFileHash/1KB/MD5-16        2000000      612.5 ns/op    1670.29 MB/s
BenchmarkFileHash/10MB/SHA256-16        500    21003456 ns/op     499.58 MB/s
BenchmarkHashComparison/SHA1-16         500    18003456 ns/op     582.61 MB/s
```

- The `MB/s` column is converted automatically by `b.SetBytes` and is the main metric when comparing across file sizes.
- `ns/op` is the total time of a single "read file + compute hash", including disk IO (it becomes noticeably lower when the OS page cache hits). `file.GetFileHash` streams with a 1MB buffer via `io.CopyBuffer`, so `ns/op` also includes the overhead of `os.Open` and the buffer copies.

## Notes

- **Disk usage**: a single run of `BenchmarkFileHash` writes about 111MB of random files into the system temp directory, and `-count N` repeats the generation/deletion N times; watch the temp disk space and write overhead.
- **Temp file cleanup**: both benchmarks create directories with `os.MkdirTemp` and delete them in `defer os.RemoveAll`; if the process is force-killed, `bench-hash-*` / `bench-hash-cmp-*` directories are left behind and can be cleaned up manually.
- **The data is random**: filled from the global `math/rand` source, so the content differs every time, but hash throughput is independent of content and does not affect the conclusion. The error return of `rand.Read` is ignored (it cannot fail in the current Go version).
- **Benchmark order and caching**: `BenchmarkFileHash` runs in the order 1KB→100MB, and each file is read repeatedly throughout the process; whether the OS page cache hits depends on the file size and available memory. As a result, `MB/s` is often noticeably lower in the large-file tiers (real disk IO dominates), so don't attribute all cross-tier differences to the algorithm.
- **Don't run benchmarks with `go test ./...`**: benchmarks only execute when `-bench` is added; a plain `go test ./bench/` only compiles the package and reports that there are no tests, producing no measurements.
- **Result variance**: mechanical hard drives / antivirus scans clearly disturb the large-file tiers; prefer several `-count` rounds and take the median, or compare with `benchstat`.

## Related files

- [../pkg/file/hash.md](../pkg/file/hash.md) — `GetFileHash`, `HashType`, and the MD5/SHA1/SHA256 implementations
- [../pkg/file/hash_test.md](../pkg/file/hash_test.md) — hash **correctness** tests (this file only measures performance)
- [../pkg/file/duplicate.md](../pkg/file/duplicate.md) — where SHA1 is actually used in duplicate file scanning
- [../cmd/debug/main.md](../cmd/debug/main.md) — `debug_hash()` computes the MD5 of a single file by hand
