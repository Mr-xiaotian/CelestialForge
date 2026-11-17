# pkg/structs/symmetric_map_test.go

> 📅 最終更新日: 2026/11/17

> ソースファイル: `pkg/structs/symmetric_map_test.go`

## 役割

`SymmetricMap` のブラックボックステストスイートで、外部テストパッケージ `package structs_test` を使用し、公開 API だけで挙動を検証します。テスト関数は全部で 14 個あり、アクセス、自己ペアのスイッチ、冪等、再バインド、削除、ポップ、ビューメソッド、クリア、panic、文字列化、そして 2 種類の構築方法をカバーします。

## テスト関数

| テスト関数 | カバーする挙動と重要なアサーション |
|---------|------------------|
| `TestSymmetricMap_SetGet` | `Set("a","b")` がエラーを出さない；`Get("a")` が `"b", true`（順方向）；`Get("b")` が `"a", true`（逆方向）；`Get("c")` が `ok == false` を返す |
| `TestSymmetricMap_SelfPair` | `allowSelf=false` のとき `Set(1,1)` が非 nil のエラーを返す；`allowSelf=true` のとき `Set(1,1)` が成功し、`Get(1)` が `1, true` を返す |
| `TestSymmetricMap_Idempotent` | `Set("a","b")` を連続 2 回行った後 `Len() == 1`、重複設定で新しいペアは生まれない |
| `TestSymmetricMap_Rebind` | 先に `a<->b`、次に `Set("a","c")`：`Get("a") == "c"`；`Contains("b") == false`（旧相手が解放される）；`Len() == 1` |
| `TestSymmetricMap_Delete` | `a<->b`、`c<->d` を確立；`Delete("a")`（代表キー側）が `true` を返し `a`、`b` がともに存在しなくなる；`Delete("d")`（相手側）が `true` を返し `c`、`d` がともに削除される；`Delete("x")` が `false` を返す；最終的に `Len() == 0` |
| `TestSymmetricMap_Pop` | `Pop("a")` が `"b", true` を返し `Len() == 0`；`c<->d` を再構築した後 `Pop("d")` が `"c", true` を返す（相手側からポップ可能）；`Pop("x")` が `false` を返す |
| `TestSymmetricMap_Contains` | `1<->2` のとき `Contains(1)`、`Contains(2)` がともに `true`、`Contains(3)` が `false` |
| `TestSymmetricMap_KeysValuesItems` | 2 ペアのとき `Keys()`、`Values()`、`Items()` の長さがすべて 2；`Items()` を走査し、各 `p` が `Get(p.A) == p.B, true` を満たし、ペア内容の自己整合性を検証 |
| `TestSymmetricMap_Clear` | 2 ペアの後に `Clear()`：`Len() == 0`、`Contains(1)`、`Contains(2)` がともに `false` |
| `TestSymmetricMap_MustGet` | `MustGet("a") == "b"`；存在しない `"z"` に対して呼ぶと `defer`/`recover` で panic の発生（`recover()` が非 nil）をアサート |
| `TestSymmetricMap_String` | 空のマッピングで `String() == "SymmetricMap()"`；`1<->2` を加えた後 `String()` がその値に等しくなくなり、`t.Logf` で実際の内容を出力 |
| `TestSymmetricMap_FromMap` | `FromMap(map[string]string{"a":"b","c":"d"}, false)` がエラーを出さず、`Len() == 2`、`Get("a") == "b", true` |
| `TestSymmetricMap_FromPairs` | `FromPairs` に `{1,2}`、`{3,4}` を渡してエラーを出さず、`Len() == 2`、相手側から `Get(2)` で `1, true` を得る |
| `TestSymmetricMap_ConflictResolution` | 先に `a<->b`、次に `Set("c","b")`：`Contains("a") == false`（`b` を奪われた後 `a` が解放される）；`Get("c") == "b"`、`Get("b") == "c"`；`Len() == 1` |

## アサーション方式

- すべて標準ライブラリの `testing` を使用し、外部依存なし、testdata なし、`t.Parallel` は呼び出しません。
- エラー時は `t.Fatalf`（前提条件の失敗、即座に終了）または `t.Errorf`（残りのアサーションを続行）を使用します。
- `MustGet` の panic は `defer` + `recover()` で捕捉し、「panic が発生した」ことだけを検証し、メッセージは検証しません。
- `String` は空のマッピングの正確な出力と「非空のときに空表現でなくなる」ことだけを検証し、具体的なペアのテキストはアサートしません。

## カバレッジの不足

以下の挙動は現在のテストでアサートされておらず、実装を変更する際は追加で注意が必要です：

- `allowSelf=true` のときに自己ペアで既存ペアを上書きする場合、および自己ペアに対する `Delete`/`Pop`；
- `FromMap`/`FromPairs` がエラー（不正な自己ペア）を返す経路、および衝突入力下での上書き順序；
- `Keys`/`Values` の具体的な内容と順序（長さのみ検証）；
- `MustGet` の panic メッセージ `SymmetricMap: key %v not found`；
- `Set` の逆方向の重複呼び出し（`Set(b, a)`）が代表キーを交換しない冪等の詳細。

## 実行方法

```bash
go test ./pkg/structs/
```

## 関連ファイル

- [symmetric_map.md](symmetric_map.md) —— `SymmetricMap` の実装と意味の説明
