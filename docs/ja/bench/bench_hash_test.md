# bench/bench_hash_test.go

> 📅 最終更新日: 2026/11/17

> ソースファイル: `bench/bench_hash_test.go`

## 役割

`bench` パッケージ（`package bench`）に存在する唯一のファイルで、**ファイルハッシュのパフォーマンスベンチマーク**の集合です。ハッシュの正しさ（それは `pkg/file` のテストの役割）は検証せず、次の 2 つの問いにだけ答えます：

1. 同一アルゴリズムがファイル規模の違い（1KB → 100MB）によってスループットがどう変化するか。
2. 同一ファイル（10MB）上で MD5 / SHA1 / SHA256 の 3 アルゴリズムの相対的な速さ。

すべてのベンチマークは `pkg/file` の `file.GetFileHash(path, hashType)` を通じて実際のファイル読み取り＋ハッシュの所要時間を計測し、`b.SetBytes` で 1 操作あたりに処理するバイト数を宣言することで、`go test -bench` に `MB/s` スループット列を直接出力させます。

## テストマトリクス

| 次元 | 値 |
|------|------|
| ファイルサイズ（`fileSizes`） | `1KB`(1<<10)、`1MB`(1<<20)、`10MB`(10<<20)、`100MB`(100<<20) |
| ハッシュアルゴリズム（`hashTypes`） | `MD5`(`file.MD5`)、`SHA1`(`file.SHA1`)、`SHA256`(`file.SHA256`) |
| サブベンチマーク名 | `BenchmarkFileHash/<大小>/<算法>`、例えば `BenchmarkFileHash/10MB/SHA256` |

`file.HashType` は文字列型で、定数はそれぞれ `"md5"`、`"sha1"`、`"sha256"` です。

## 関数

### `generateTempFile(dir string, size int64) (string, error)`

`dir` の下に `os.CreateTemp(dir, "benchfile-*")` で一時ファイルを作成し、**32KB バッファ**で `rand.Read` + `Write` を繰り返してランダムデータを書き込み、書き込みバイト数が `size` に達するまで続けます。

- 1 回につき `min(32KB, size - written)` バイトだけ書き込むため、32KB 未満のファイルでも余分なデータは書き込まれません。
- 書き込み失敗時は作成済みのファイルを削除してエラーを返します。`defer f.Close()` によりハンドルの解放を保証します。
- 一時ファイルの完全なパスを返し、ベンチマークが直接読み取れるようにします。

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

- 4 つのテストファイル（合計約 111MB のランダムデータ）は親ベンチマークで**一度だけ生成**され、すべてのサブベンチマークで共有されます。
- `b.SetBytes` には `os.Stat` で得た実際のサイズを使用します。`b.ResetTimer` は計測前に呼ぶため、ファイル生成や stat のオーバーヘッドはサブベンチマークに計上されません。
- ハッシュ失敗時は `b.Fatalf` でベンチマーク全体を終了します。
- 合計 4 × 3 = 12 個のサブベンチマークがあります。`b.N` はテストフレームワークが自動調整し、デフォルトで約 1 秒/サブベンチマークです。

### `BenchmarkHashComparison(b *testing.B)`

独立した一時ディレクトリ（`os.MkdirTemp("", "bench-hash-cmp-*")`）内で固定の **10MB** ファイルをインライン生成し（同じく 32KB バッファ、`rand.Read` で充填、`generateTempFile` は再利用しない）、その後 3 アルゴリズムそれぞれにサブベンチマークを 1 つずつ実行します。名前はそのまま `MD5` / `SHA1` / `SHA256` です。

- 各サブベンチマークは `b.SetBytes(10 << 20)` に固定され、同じ結果表の中でスループットを横並び比較できます。
- ここでは書き込みエラーが無視され（`w, _ := f.Write`）、ハッシュ結果の `error` も検査されません。ベンチマークは速度だけを気にするため、エラー時は「失敗」ではなく異常に速い所要時間として現れます。
- サブベンチマーク名は `BenchmarkHashComparison/SHA256` のような形で、`benchstat` による比較によく使われます。

## 実行方法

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

出力例（数値はマシン/ディスクにより変動、形式の例示のみ）：

```text
BenchmarkFileHash/1KB/MD5-16        2000000      612.5 ns/op    1670.29 MB/s
BenchmarkFileHash/10MB/SHA256-16        500    21003456 ns/op     499.58 MB/s
BenchmarkHashComparison/SHA1-16         500    18003456 ns/op     582.61 MB/s
```

- `MB/s` 列は `b.SetBytes` から自動換算され、ファイルサイズをまたぐ比較の主要指標です。
- `ns/op` は 1 回の「ファイル読み取り＋ハッシュ計算」の総所要時間で、ディスク IO を含みます（OS のページキャッシュにヒットすると大幅に低くなります）。`file.GetFileHash` は内部で 1MB バッファの `io.CopyBuffer` によるストリーミング読み取りを行うため、`ns/op` には `os.Open` とバッファコピーのオーバーヘッドも含まれます。

## 注意事項

- **ディスク占有**：`BenchmarkFileHash` は 1 回の実行でシステムの一時ディレクトリに約 111MB のランダムファイルを書き込み、`-count N` は生成/削除を N 回繰り返します。一時ディスクの空き容量と書き込みコストに注意してください。
- **一時ファイルのクリーンアップ**：両方のベンチマークとも `os.MkdirTemp` でディレクトリを作り、`defer os.RemoveAll` で削除します。プロセスが強制終了された場合は `bench-hash-*` / `bench-hash-cmp-*` ディレクトリが残るため、手動で削除できます。
- **データはランダム**：`math/rand` のグローバルソースで充填するため内容は毎回異なりますが、ハッシュアルゴリズムのスループットは内容に依存しないため結論には影響しません。`rand.Read` のエラー戻り値は無視されます（現在の Go バージョンでは失敗しません）。
- **ベンチマークの順序とキャッシュ**：`BenchmarkFileHash` は 1KB→100MB の順に実行され、各ファイルはその過程で繰り返し読み取られるため、OS のページキャッシュにヒットするかはファイルサイズとメモリ容量次第です。そのため大きなファイルの階層では `MB/s` が明らかに低くなりがち（実際のディスク IO が支配的）です。階層をまたいだ比較では、差異をすべてアルゴリズムに帰属させないでください。
- **`go test ./...` でベンチマークを実行しない**：`-bench` を付けたときだけベンチマークが実行されます。通常の `go test ./bench/` はパッケージをコンパイルしてテストなしと報告するだけで、計測データは生成されません。
- **結果の変動**：機械式 HDD やウイルス対策ソフトのスキャンは大きなファイルの階層に明確な影響を与えます。`-count` で複数ラウンドの中央値を取るか、`benchstat` で比較することを推奨します。

## 関連ファイル

- [../pkg/file/hash.md](../pkg/file/hash.md) — `GetFileHash`、`HashType` と MD5/SHA1/SHA256 の実装
- [../pkg/file/hash_test.md](../pkg/file/hash_test.md) — ハッシュ**正しさ**のテスト（本ファイルは性能のみを計測）
- [../pkg/file/duplicate.md](../pkg/file/duplicate.md) — 重複ファイルスキャンにおける SHA1 の実際の利用場面
- [../cmd/debug/main.md](../cmd/debug/main.md) — `debug_hash()` で単一ファイルの MD5 を手動計算
