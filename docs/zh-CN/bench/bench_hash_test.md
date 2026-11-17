# bench/bench_hash_test.go

> 📅 最后更新日期: 2026/11/17

> 源文件: `bench/bench_hash_test.go`

## 作用

`bench` 包（`package bench`）里唯一的文件，是一组**文件哈希性能基准测试**。它不验证哈希正确性（那属于 `pkg/file` 的测试），只回答两个问题：

1. 同一算法在不同文件规模下（1KB → 100MB）的吞吐量如何变化。
2. 同一文件（10MB）上 MD5 / SHA1 / SHA256 三种算法的相对快慢。

所有基准都通过 `pkg/file` 的 `file.GetFileHash(path, hashType)` 测量真实文件读取 + 哈希的耗时，并用 `b.SetBytes` 声明单次操作处理的字节数，让 `go test -bench` 直接输出 `MB/s` 吞吐列。

## 测试矩阵

| 维度 | 取值 |
|------|------|
| 文件大小（`fileSizes`） | `1KB`(1<<10)、`1MB`(1<<20)、`10MB`(10<<20)、`100MB`(100<<20) |
| 哈希算法（`hashTypes`） | `MD5`(`file.MD5`)、`SHA1`(`file.SHA1`)、`SHA256`(`file.SHA256`) |
| 子基准命名 | `BenchmarkFileHash/<大小>/<算法>`，例如 `BenchmarkFileHash/10MB/SHA256` |

`file.HashType` 是字符串类型，常量分别为 `"md5"`、`"sha1"`、`"sha256"`。

## 函数

### `generateTempFile(dir string, size int64) (string, error)`

在 `dir` 下用 `os.CreateTemp(dir, "benchfile-*")` 创建临时文件，并用 **32KB 缓冲区**循环 `rand.Read` + `Write` 填充随机数据，直到写入字节数达到 `size`。

- 每次只写 `min(32KB, size - written)` 字节，因此小于 32KB 的文件也不会写入多余数据。
- 写入失败时删除已创建的文件并返回错误；`defer f.Close()` 保证句柄释放。
- 返回临时文件完整路径，供基准测试直接读取。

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

- 4 个测试文件（合计约 111MB 随机数据）在父基准中**只生成一次**，所有子基准共享。
- `b.SetBytes` 用 `os.Stat` 得到的真实大小；`b.ResetTimer` 在计时前调用，文件生成/stat 的开销不计入子基准。
- 哈希失败会 `b.Fatalf` 终止整个基准。
- 共 4 × 3 = 12 个子基准；`b.N` 由测试框架自适应，默认约 1 秒/子基准。

### `BenchmarkHashComparison(b *testing.B)`

在独立临时目录（`os.MkdirTemp("", "bench-hash-cmp-*")`）中内联生成一个固定的 **10MB** 文件（同样 32KB 缓冲区、`rand.Read` 填充，没有复用 `generateTempFile`），然后对三种算法各跑一个子基准，名称就是 `MD5` / `SHA1` / `SHA256`。

- 每个子基准固定 `b.SetBytes(10 << 20)`，便于在同一张结果表里横向比较吞吐。
- 这里的写入错误被忽略（`w, _ := f.Write`），哈希结果也没有检查 `error`——基准只关心速度，出错时表现为异常快的耗时而非失败。
- 子基准名形如 `BenchmarkHashComparison/SHA256`，常用于 `benchstat` 对比。

## 运行方式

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

输出示例（数值随机器/磁盘变化，仅示意格式）：

```text
BenchmarkFileHash/1KB/MD5-16        2000000      612.5 ns/op    1670.29 MB/s
BenchmarkFileHash/10MB/SHA256-16        500    21003456 ns/op     499.58 MB/s
BenchmarkHashComparison/SHA1-16         500    18003456 ns/op     582.61 MB/s
```

- `MB/s` 列由 `b.SetBytes` 自动换算，是跨文件大小比较的主要指标。
- `ns/op` 是单次「读文件 + 算哈希」的总耗时，含磁盘 IO（OS 页缓存命中时会显著偏低）。`file.GetFileHash` 内部用 1MB 缓冲区的 `io.CopyBuffer` 流式读取，因此 `ns/op` 也包含了 `os.Open` 与缓冲拷贝的开销。

## 注意事项

- **磁盘占用**：`BenchmarkFileHash` 一次运行会在系统临时目录写入约 111MB 的随机文件，`-count N` 会重复 N 次生成/删除，注意临时盘空间与写盘开销。
- **临时文件清理**：两个基准都用 `os.MkdirTemp` 建目录并在 `defer os.RemoveAll` 中删除；进程被强杀时残留 `bench-hash-*` / `bench-hash-cmp-*` 目录，可手动清理。
- **数据是随机的**：`math/rand` 全局源填充，内容每次不同，但哈希算法的吞吐与内容无关，不影响结论。`rand.Read` 的错误返回值被忽略（当前 Go 版本下不会失败）。
- **基准顺序与缓存**：`BenchmarkFileHash` 按 1KB→100MB 顺序依次执行，每个文件在整个过程中被反复读取，是否命中 OS 页缓存取决于文件大小与内存容量。因此 `MB/s` 在大文件档位往往明显偏低（真实磁盘 IO 占主导），跨档对比时不要把差异全部归因于算法。
- **不要用 `go test ./...` 跑基准**：只有加 `-bench` 才会执行基准；普通 `go test ./bench/` 只编译包并报告无测试，不会产生测量数据。
- **结果波动**：机械硬盘/杀毒软件扫描会明显干扰大文件档位，建议 `-count` 多轮取中位数，或用 `benchstat` 对比。

## 关联文件

- [../pkg/file/hash.md](../pkg/file/hash.md) — `GetFileHash`、`HashType` 及 MD5/SHA1/SHA256 实现
- [../pkg/file/hash_test.md](../pkg/file/hash_test.md) — 哈希**正确性**测试（本文件只测性能）
- [../pkg/file/duplicate.md](../pkg/file/duplicate.md) — 重复文件扫描中 SHA1 的实际使用场景
- [../cmd/debug/main.md](../cmd/debug/main.md) — `debug_hash()` 手动计算单个文件的 MD5
