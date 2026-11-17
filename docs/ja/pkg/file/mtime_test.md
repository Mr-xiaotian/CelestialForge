# pkg/file/mtime_test.go

> 📅 最終更新日: 2026/11/17

> ソースファイル: `pkg/file/mtime_test.go`

## 役割

ブラックボックステスト（`package file_test`）で、`GetFileMtime` が正常なファイルと存在しないファイルに対して返す挙動を検証します。

## テスト関数

### `TestGetFileMtime`

テーブル駆動で 5 つのケースがあり、パスはいずれも `pkg/file` パッケージディレクトリからの相対パス（`../../testdata/size_mtime/`）です：

| ケース | パス | エラー期待 |
|------|------|:--------:|
| 通常のテキストファイル | `../../testdata/size_mtime/testfile.txt` | なし |
| 空ファイル | `../../testdata/size_mtime/empty.txt` | なし |
| 比較的大きなファイル | `../../testdata/size_mtime/large.bin` | なし |
| JSON ファイル | `../../testdata/size_mtime/data.json` | なし |
| 存在しないファイル | `../../testdata/size_mtime/nonexistent.txt` | あり |

アサーションロジック（各ケースは独立した `t.Run`）：

1. `(err != nil) != tt.wantErr` のとき `t.Fatalf`。「エラーが出たかどうか」だけを比較します。
2. 成功ケースには追加の 2 つのアサーションがあります：
   - `mtime.IsZero()` が偽（実際の時刻を取得できている必要がある）；
   - `mtime.After(time.Now())` が偽（未来の時刻であってはならない）。
3. 成功ケースは `t.Logf("文件 %s 最后修改时间: %v", ...)` で実際の値を出力します。
4. 失敗ケースはエラーメッセージを検証せず、返された時刻も使用しません。

> 「ゼロでない、未来でない」だけをアサートし、具体的なタイムスタンプはアサートしません —— ファイルの mtime はテストデータを書き込んだ時刻で決まるため、固定値にすると不安定になります。

## テストデータ

`testdata/size_mtime/` に依存しますが、`.gitignore` で無視され、リポジトリには存在しないため、**現状そのままでは実行できません**。このディレクトリは `size_test.go` と共有され、ファイルサイズは [size_test.md](size_test.md) の正確な値を満たす必要があります：

| ファイル | バイト数 |
|------|--------|
| `testfile.txt` | 97 |
| `empty.txt` | 0 |
| `large.bin` | 1008 |
| `data.json` | 81 |
| `nonexistent.txt` | 作成しないこと |

内容は本テストに影響しません（mtime はファイルシステムのタイムスタンプだけを見る）ため、任意の内容で上記のサイズを満たすように生成できます。

実行（事前にデータを用意する必要があります）：

```bash
go test ./pkg/file -run 'TestGetFileMtime' -v
```

## カバレッジと不足

- カバー：単一ファイル mtime の正常経路と「ファイルが存在しない」分岐。
- 未カバー：`GetDirMtime`（ディレクトリ走査、最大 mtime の取得、空ディレクトリでのゼロ値返却）、「パスがディレクトリ」のエラー分岐。

## 関連ファイル

- [mtime.md](mtime.md) —— テスト対象の実装
- [size_test.md](size_test.md) —— 同じ `testdata/size_mtime/` データを共有
