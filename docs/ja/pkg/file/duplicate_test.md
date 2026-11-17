# pkg/file/duplicate_test.go

> 📅 最終更新日: 2026/11/17

> ソースファイル: `pkg/file/duplicate_test.go`

## 役割

ブラックボックステスト（`package file_test`）で、`ScanDuplicateFile` + `DuplicateReport` のエンドツーエンドの挙動を検証します：`testdata/duplicate/` をスキャンし、レポートが重要フィールドを含むかを確認します。

## テスト関数

### `TestDuplicateReport`

```go
duplicates, err := file.ScanDuplicateFile(filepath.Join("../../testdata", "duplicate"), 4)
```

| ステップ | アサーション |
|------|------|
| `testdata/duplicate/` を並列度 4 でスキャン | `err == nil`、そうでなければ `t.Fatalf("ScanDuplicateFile 失败: %v", err)` |
| レポートを生成 `file.DuplicateReport(duplicates)` | レポートが空でない、そうでなければ `t.Fatal("DuplicateReport 返回了空报告")` |
| レポートの部分文字列をチェック | 下表の 7 つの断片をすべて含む必要がある |

必ず出現すべき断片：

| 断片 | 出所 |
|------|------|
| `Identical items found:` | レポートのタイトル行 |
| `Hash:` | 各グループの `N.Hash: ...` 行 |
| `Total size of duplicate items:` | 合計行 |
| `Total number of duplicate items:` | 合計行 |
| `Item with the most duplicates:` | 最多重複項目の行 |
| `dup_a1.txt` | テストデータ中の重複ファイル |
| `dup_b1.txt` | テストデータ中の重複ファイル |

最後に `t.Logf("生成的报告:\n%s", report)` で完全なレポートを出力し、調査を容易にします。

> `dup_a1.txt` と `dup_b1.txt` が同時に出現することをアサートするのは、両者が同一の重複グループと判定される（内容が完全に同一）必要があり、かつファイルが空でないことを意味します —— 第 1 段階のフィルタはサイズ 0 のファイルを除外します。

### `TestDuplicateReportEmpty`

```go
report := file.DuplicateReport(nil)
```

| 入力 | アサーション |
|------|------|
| `nil` | 戻り値が `""`（実装はついでに stdout に `No identical items found.` を出力する点に注意） |

## テストデータ

`testdata/duplicate/` に依存しますが、このディレクトリは `.gitignore` で無視され、リポジトリには存在しないため、**現状そのままでは実行できません**。

準備方法（内容は一致し、サイズは 0 より大きい必要があります）：

```powershell
New-Item -ItemType Directory -Force testdata/duplicate | Out-Null
Set-Content -Path testdata/duplicate/dup_a1.txt -Value "duplicate content" -NoNewline
Copy-Item testdata/duplicate/dup_a1.txt testdata/duplicate/dup_b1.txt
# 可选：再加一个不重复的文件，验证它不会出现在报告里
Set-Content -Path testdata/duplicate/unique.txt -Value "unique content" -NoNewline
```

実行（事前にデータを用意する必要があります）：

```bash
go test ./pkg/file -run 'TestDuplicateReport' -v
```

## カバレッジと不足

- カバー：3 段階フィルタの完全な経路（少なくとも 1 組の重複）、レポート形式、空入力の境界。
- 未カバー：`getSizeDuplicate` / `harvestStatusMap` の失敗分岐（ファイルが読み取れない、タスクが未完了）、`numTends` の境界値、ネストしたサブディレクトリのシナリオ。

## 関連ファイル

- [duplicate.md](duplicate.md) —— テスト対象の実装
