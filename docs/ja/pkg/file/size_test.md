# pkg/file/size_test.go

> 📅 最終更新日: 2026/11/17

> ソースファイル: `pkg/file/size_test.go`

## 役割

ブラックボックステスト（`package file_test`）で、`GetFileSize` の正確なバイト数とエラー分岐（ファイルが存在しない、パスがディレクトリ）を検証します。

## テスト関数

### `TestGetFileSize`

テーブル駆動で 6 つのケースがあり、パスはいずれも `pkg/file` パッケージディレクトリからの相対パス（`../../testdata/size_mtime/`）です：

| ケース | パス | 期待バイト数 | エラー期待 |
|------|------|-----------:|:--------:|
| 通常のテキストファイル | `../../testdata/size_mtime/testfile.txt` | 97 | なし |
| 空ファイル | `../../testdata/size_mtime/empty.txt` | 0 | なし |
| 比較的大きなファイル | `../../testdata/size_mtime/large.bin` | 1008 | なし |
| JSON ファイル | `../../testdata/size_mtime/data.json` | 81 | なし |
| 存在しないファイル | `../../testdata/size_mtime/nonexistent.txt` | 0 | あり |
| ファイルではなくディレクトリ | `../../testdata/size_mtime` | 0 | あり |

アサーションロジック（各ケースは独立した `t.Run`）：

1. `(err != nil) != tt.wantErr` のとき `t.Fatalf`。「エラーが出たかどうか」だけを比較します。
2. 成功ケースは `int64(size) != tt.wantSize` で正確なバイト数を比較します（`units.HumanBytes` の内部は `int64`）。
3. 失敗ケースはエラーメッセージも戻り値のサイズも検証しません —— 表中の `0` は単なるプレースホルダで、アサーションにはなりません。

「ファイルではなくディレクトリ」のケースは `testdata/size_mtime` ディレクトリ自体を直接指し、`GetFileSize` がディレクトリパスを拒否することを検証します。

## テストデータ

`testdata/size_mtime/` に依存しますが、`.gitignore` で無視され、リポジトリには存在しないため、**現状そのままでは実行できません**。ファイルサイズは正確でなければなりません：

```powershell
New-Item -ItemType Directory -Force testdata/size_mtime | Out-Null
[IO.File]::WriteAllBytes("testdata/size_mtime/testfile.txt", (New-Object byte[] 97))
[IO.File]::WriteAllBytes("testdata/size_mtime/empty.txt", (New-Object byte[] 0))
[IO.File]::WriteAllBytes("testdata/size_mtime/large.bin", (New-Object byte[] 1008))
[IO.File]::WriteAllBytes("testdata/size_mtime/data.json", (New-Object byte[] 81))
# 不要创建 nonexistent.txt
```

本テストはサイズだけを気にするため内容は任意です。同じディレクトリは [mtime_test.md](mtime_test.md) と共有され、そのテストも同様にタイムスタンプだけに依存し、内容には依存しません。

実行（事前にデータを用意する必要があります）：

```bash
go test ./pkg/file -run 'TestGetFileSize' -v
```

## カバレッジと不足

- カバー：通常/空/比較的大きなファイルのサイズ、ファイルが存在しない、ディレクトリが拒否される。
- 未カバー：`GetDirSize`（再帰累積、空ディレクトリ、アクセス不能な子項目）、権限なしなど `os.Stat` のその他のエラー分岐。

## 関連ファイル

- [size.md](size.md) —— テスト対象の実装
- [mtime_test.md](mtime_test.md) —— 同じ `testdata/size_mtime/` データを共有
