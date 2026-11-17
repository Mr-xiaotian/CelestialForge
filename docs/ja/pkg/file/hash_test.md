# pkg/file/hash_test.go

> 📅 最終更新日: 2026/11/17

> ソースファイル: `pkg/file/hash_test.go`

## 役割

ブラックボックステスト（`package file_test`）で、既知の SHA1 値を用いて `GetFileSHA1`（すなわち `GetFileHash(path, SHA1)`）のファイル全体のハッシュを検証します。

## テスト関数

### `TestGetFileSHA1`

テーブル駆動で 5 つのケースがあり、パスはいずれも `pkg/file` パッケージディレクトリからの相対パス（`../../testdata/hash/`）です：

| ケース | パス | 期待 SHA1 | エラー期待 |
|------|------|-----------|:--------:|
| 通常のテキストファイル | `../../testdata/hash/testfile.txt` | `98ce93c7ae27eb5e9e7c7933163ad5545a2fa2bf` | なし |
| 空ファイル | `../../testdata/hash/empty.txt` | `da39a3ee5e6b4b0d3255bfef95601890afd80709` | なし |
| 比較的大きなファイル | `../../testdata/hash/large.bin` | `bbd47d1d53d8150aba6f81feecba834292350e41` | なし |
| JSON ファイル | `../../testdata/hash/data.json` | `421337b7ed8ad2680a9c6044490cddc31c1f92f9` | なし |
| 存在しないファイル | `../../testdata/hash/nonexistent.txt` | 空 | あり |

アサーションロジック（各ケースは独立した `t.Run`）：

1. `(err != nil) != tt.wantErr` のとき `t.Fatalf`。比較するのは「エラーが出たかどうか」であり、エラー内容ではありません。
2. `wantErr == false` のときだけハッシュ文字列を比較し、**完全に一致**する必要があります（小文字の 16 進数、40 文字）。
3. エラーケースでは具体的なエラーメッセージを検証しません。

空ファイルの期待値 `da39a3ee...` はまさに空入力の SHA1 であり、実装が余計なバイト処理をしていないことの確認に使えます。

## テストデータ

`testdata/hash/` に依存しますが、`.gitignore` で無視され、リポジトリには存在しないため、**現状そのままでは実行できません**。4 つの実ファイルが必要です：

| ファイル | 要件 |
|------|------|
| `testfile.txt` | 任意のテキストだが、内容は上表の SHA1 に対応している必要がある |
| `empty.txt` | 0 バイト |
| `large.bin` | バイナリ内容、SHA1 は `bbd47d1d...` でなければならない |
| `data.json` | JSON 内容、SHA1 は `421337b7...` でなければならない |
| `nonexistent.txt` | **作成しないこと**、ケースはその不存在に依存している |

ハッシュは内容で決まるため「サイズで」再構築することはできず、元の fixture から復元する（またはケース内の期待値を変更する）しかありません。

実行（事前にデータを用意する必要があります）：

```bash
go test ./pkg/file -run 'TestGetFileSHA1' -v
```

## カバレッジと不足

- カバー：ファイル全体のハッシュの正常経路、空ファイル、比較的大きなファイル、オープン失敗。
- 未カバー：`MD5`/`SHA256`、`GetFileSnapshotHash` および 6 つの便利関数の残り 5 つ、`GetDirHash` の除外とソートのロジック、不正な `HashType` のエラー分岐。

## 関連ファイル

- [hash.md](hash.md) —— テスト対象の実装
