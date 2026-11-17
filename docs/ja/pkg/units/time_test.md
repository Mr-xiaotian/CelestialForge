# pkg/units/time_test.go

> 📅 最終更新日: 2026/11/17

> ソースファイル: `pkg/units/time_test.go`

## 役割

`units.HumanTime` の整形出力のブラックボックステストで、外部テストパッケージ `package units_test` を使用します。ファイル全体にテーブル駆動テストが 1 つだけあり、「秒数 → `String()`」の変換結果を検証します。

## `TestHumanTime`

テスト構造は無名のテーブル駆動ケーススライスで、フィールドは順に名前、入力秒数、期待文字列、`wantErr` です：

```go
tests := []struct {
	name    string
	time    float64
	wantStr string
	wantErr bool
}{
	{"", 97, "1m 37.00s", false},
	{"", 0, "0s", false},
	{"", 1008, "16m 48.00s", false},
	{"", 81, "1m 21.00s", false},
}
```

| 入力（秒） | 期待出力 | カバー点 |
|-----------|---------|--------|
| `97` | `1m 37.00s` | 分 + 小数 2 桁の秒 |
| `0` | `0s` | ゼロ値が空結果のフォールバック分岐を通る |
| `1008` | `16m 48.00s` | 分数が 10 より大きく、整数秒に `.00` を補う |
| `81` | `1m 21.00s` | 分 + 秒の一般的な組み合わせ |

アサーション方式：

- `units.NewHumanTime(tt.time)` で構築した後、`humanTime.String() != tt.wantStr` を比較する；
- 失敗時は `t.Errorf("NewHumanTime(%v) = %s, want %s", tt.time, humanTime, tt.wantStr)` を使い、`%s` は `HumanTime.String()` の出力に依存する；
- ケース名はすべて空文字列で、`t.Run` が自動的に `#00`～`#03` のサブテスト名を生成する。

## カバレッジの不足

- `wantErr` フィールドはケース内で宣言されているが、テスト本体ではまったく使われていないため、このフィールドには検証の役割がありません。`NewHumanTime` 自体も失敗しません。
- `Format` の `precision`、`showZero` 引数、および日/時間単位、負数、`ParseHumanTime` は未カバーです。
- 残りの秒が 0 のときに「秒の部分を出力しない」挙動（例えば `3600` → `1h`）は未カバーです。

## 実行方法

```bash
go test ./pkg/units/
```

## 関連ファイル

- [time.md](time.md) —— `HumanTime` の実装と整形ルール
