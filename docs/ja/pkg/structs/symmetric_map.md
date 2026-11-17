# pkg/structs/symmetric_map.go

> 📅 最終更新日: 2026/11/17

> ソースファイル: `pkg/structs/symmetric_map.go`

## 役割

ジェネリックな双方向 1 対 1 マッピング `SymmetricMap[T comparable]` を定義します：各要素は最大 1 回だけ現れ、ただ 1 つの相手と結び付きます。どちらの側のキーからでも相手を引くことができ、`Keys()` などの走査インターフェースは各ペアを 1 回だけ出力します。

典型的な用途は「互いにペアになる」関係（例えばファイル重複排除における同じファイル、対になるデバイス/アカウント）を表現し、通常の `map[T]T` で 2 方向を手作業で維持することを避けることです。

## データ構造

```go
type SymmetricMap[T comparable] struct {
	forward   map[T]T // a -> b（代表键）
	reverse   map[T]T // b -> a
	allowSelf bool
}
```

| フィールド | 型 | 説明 |
|------|------|------|
| `forward` | `map[T]T` | 順方向テーブルで、キーは「代表キー」。`Len()`、`Keys()`、`Values()`、`Items()`、`String()` はいずれもこれを基準とする |
| `reverse` | `map[T]T` | 逆方向テーブルで、相手側からも引けることを保証する |
| `allowSelf` | `bool` | `a == b` の自己ペアを許容するか |

`Pair[T]` は付随する値型で、フィールド `A`、`B` はいずれも `T` です：

```go
type Pair[T comparable] struct {
	A, B T
}
```

## コンストラクタ

| 関数 | シグネチャ | 説明 |
|------|------|------|
| `NewSymmetricMap` | `func NewSymmetricMap[T comparable](allowSelf bool) *SymmetricMap[T]` | 空のマッピングを生成。`forward`/`reverse` は初期化済み |
| `FromMap` | `func FromMap[T comparable](m map[T]T, allowSelf bool) (*SymmetricMap[T], error)` | 通常の map を走査し、各キー値ペアに対して `Set` を呼ぶ |
| `FromPairs` | `func FromPairs[T comparable](pairs []Pair[T], allowSelf bool) (*SymmetricMap[T], error)` | スライスの順に各 `Pair` に対して `Set` を呼ぶ |

2 つのコンストラクタのエラーは `Set` の不正な自己ペアにのみ由来します。あるペアでエラーが起きると即座に `nil, err` を返し、処理済みのペアはすべて破棄されます。

> `FromMap` の走査順はランダムです。入力に衝突（同じ要素が複数のキー値ペアに現れる）がある場合、最終的にどのペアが残るかは不定です。`FromPairs` はスライスの順に処理し、後に現れたペアが先に現れたペアを上書きします。

## 基本操作

| メソッド | シグネチャ | 説明 |
|------|------|------|
| `Set` | `func (m *SymmetricMap[T]) Set(a, b T) error` | `a <-> b` を確立。重複設定は冪等。`a`、`b` それぞれの既存ペアを先に解除する |
| `Get` | `func (m *SymmetricMap[T]) Get(x T) (T, bool)` | 双方向に相手を引く。2 番目の戻り値は存在するか |
| `MustGet` | `func (m *SymmetricMap[T]) MustGet(x T) T` | `Get` の panic 版。見つからないとき panic：`SymmetricMap: key %v not found` |
| `Delete` | `func (m *SymmetricMap[T]) Delete(x T) bool` | `x` が属するペア全体（両側とも）を削除し、削除できたかを返す |
| `Pop` | `func (m *SymmetricMap[T]) Pop(x T) (T, bool)` | `x` が属するペア全体を削除して相手を返す。見つからなければゼロ値、`false` |

### `Set` の判定順序

```mermaid
flowchart TD
    A["Set(a, b)"] --> B{"allowSelf が false<br/>かつ a == b ?"}
    B -- はい --> E["error を返す<br/>self-pair is not allowed (a == b)"]
    B -- いいえ --> C{"Get(a) の結果が b と等しい ?"}
    C -- はい --> F["冪等：そのまま nil を返す"]
    C -- いいえ --> D["Delete(a)、Delete(b)<br/>各自の旧ペアを解除"]
    D --> G["forward[a] = b<br/>reverse[b] = a"]
```

見落としやすい意味をいくつか：

- **自己ペアのチェックが最初に実行される**：`allowSelf == false` のとき `Set(a, a)` は即座にエラーになり、既存データを一切変更しません。`allowSelf` は `a == b` が合法かどうかにだけ影響し、再バインドのルールには影響しません。
- **冪等は方向を区別しない**：判定条件は `Get(a) == b` です。すでに `a <-> b` がある場合、`Set(b, a)` を呼んでも重複設定とみなしてそのまま返し、代表キーは依然として `a` で、方向は交換されません。
- **再バインドは両端を同時に解除する**：`Set(a, b)` のとき `a` に旧相手、`b` に旧相手があれば、両方の旧ペアが解除されます。例えば先に `a <-> b`、`c <-> d` があり、次に `Set(a, c)` すると、結果は `a <-> c` だけが残り、`b`、`d` は解放されます。
- **自己ペアを許容する場合の再バインド**：`allowSelf == true` かつ `a == b` のとき、`a` が元々誰かとペアになっていれば、先に旧ペアを削除してから `forward[a] = a`、`reverse[a] = a` を書き込みます。

### 削除とゼロ値の返却

`Delete` はまず `forward` から探し、次に `reverse` から探し、どちらかの側でヒットすれば両方向をまとめて削除します。そのため代表キーから削除しても相手キーから削除しても効果は同じです。`Pop` のロジックも同じで、削除した相手を追加で返すだけです。キーが存在しないときは `T` のゼロ値と `false` を返します。

## ビューと便利メソッド

| メソッド | シグネチャ | 説明 |
|------|------|------|
| `Contains` | `func (m *SymmetricMap[T]) Contains(x T) bool` | `x` がどちらかの側に現れれば `true` |
| `Len` | `func (m *SymmetricMap[T]) Len() int` | ペア数（`len(forward)`）であり、要素数ではない |
| `Keys` | `func (m *SymmetricMap[T]) Keys() []T` | すべての代表キー。各ペアは 1 回だけ現れる |
| `Values` | `func (m *SymmetricMap[T]) Values() []T` | すべての代表値（代表キーの相手） |
| `Items` | `func (m *SymmetricMap[T]) Items() []Pair[T]` | すべてのペア。`A` が代表キー、`B` が相手 |
| `Clear` | `func (m *SymmetricMap[T]) Clear()` | 2 つの内部 map を空にし、`allowSelf` 設定は保持する |
| `String` | `func (m *SymmetricMap[T]) String() string` | 人間が読める表現、例えば `SymmetricMap(a <-> b, c <-> d)`。空のマッピングは `SymmetricMap()` |

> **順序は保証されない**：`Keys`、`Values`、`Items`、`String` はいずれも Go の map を直接走査するため、出力順はランダムで毎回異なる可能性があります。`Keys` と `Values` はそれぞれ独立に走査されるため、同じ添字でペアにすることはできません。ペアのデータが必要な場合は `Items` を使ってください。

`SymmetricMap` はロックをかけておらず、並行安全ではありません。複数の goroutine で読み書きする場合は呼び出し側が自身で同期する必要があります。

## 使用例

```go
package main

import (
	"fmt"

	"github.com/Mr-xiaotian/CelestialForge/pkg/structs"
)

func main() {
	// 不允许自配对
	sm := structs.NewSymmetricMap[string](false)
	_ = sm.Set("alice", "bob")
	_ = sm.Set("charlie", "diana")

	partner, ok := sm.Get("bob")
	fmt.Println(partner, ok) // alice true
	_, ok = sm.Get("nobody")
	fmt.Println(ok) // false

	// 重绑：alice 改绑 charlie，两对旧关系都被解除
	_ = sm.Set("alice", "charlie")
	fmt.Println(sm)                 // SymmetricMap(alice <-> charlie)
	fmt.Println(sm.Len())           // 1
	fmt.Println(sm.Contains("bob")) // false

	// 自配对报错
	fmt.Println(sm.Set("x", "x")) // self-pair is not allowed (a == b)

	// 允许自配对
	self := structs.NewSymmetricMap[int](true)
	_ = self.Set(7, 7)
	fmt.Println(self) // SymmetricMap(7 <-> 7)

	// 从配对切片构建
	m, err := structs.FromPairs([]structs.Pair[int]{
		{A: 1, B: 2},
		{A: 3, B: 4},
	}, false)
	if err != nil {
		panic(err)
	}
	for _, p := range m.Items() {
		fmt.Printf("%d <-> %d\n", p.A, p.B)
	}

	// Pop 删除并返回伙伴
	p, ok := m.Pop(1)
	fmt.Println(p, ok, m.Len()) // 2 true 1

	m.Clear()
	fmt.Println(m.String()) // SymmetricMap()
}
```

## 関連ファイル

- [symmetric_map_test.md](symmetric_map_test.md) —— `SymmetricMap` のブラックボックステストで、各メソッドの正常経路と衝突処理をカバー
