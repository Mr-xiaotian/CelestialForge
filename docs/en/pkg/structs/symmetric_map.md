# pkg/structs/symmetric_map.go

> 📅 Last Updated: 2026/11/17

> Source file: `pkg/structs/symmetric_map.go`

## Purpose

Defines the generic bidirectional one-to-one mapping `SymmetricMap[T comparable]`: each element appears at most once and is bound to a unique partner. A key on either side can look up the other side, and iteration interfaces such as `Keys()` output each pair only once.

A typical use is to express "mutually paired" relationships (such as identical files in file deduplication, or paired devices/accounts), avoiding the need to maintain both directions by hand in a plain `map[T]T`.

## Data structure

```go
type SymmetricMap[T comparable] struct {
	forward   map[T]T // a -> b（代表键）
	reverse   map[T]T // b -> a
	allowSelf bool
}
```

| Field | Type | Description |
|-------|------|-------------|
| `forward` | `map[T]T` | Forward table whose keys are the "representative keys"; `Len()`, `Keys()`, `Values()`, `Items()`, and `String()` all use it as the basis |
| `reverse` | `map[T]T` | Reverse table, ensuring lookups also work from the partner side |
| `allowSelf` | `bool` | Whether `a == b` self-pairing is allowed |

`Pair[T]` is the accompanying value type, with the fields `A` and `B` both of type `T`:

```go
type Pair[T comparable] struct {
	A, B T
}
```

## Constructors

| Function | Signature | Description |
|----------|-----------|-------------|
| `NewSymmetricMap` | `func NewSymmetricMap[T comparable](allowSelf bool) *SymmetricMap[T]` | Creates an empty map with `forward`/`reverse` already initialized |
| `FromMap` | `func FromMap[T comparable](m map[T]T, allowSelf bool) (*SymmetricMap[T], error)` | Iterates a plain map and calls `Set` for each key-value pair |
| `FromPairs` | `func FromPairs[T comparable](pairs []Pair[T], allowSelf bool) (*SymmetricMap[T], error)` | Calls `Set` for each `Pair` in slice order |

The errors of the two constructors can only come from an illegal self-pair in `Set`; as soon as one pair fails, it returns `nil, err` immediately and all pairs processed so far are discarded.

> The iteration order of `FromMap` is random; if the input contains conflicts (the same element appearing in multiple key-value pairs), which pair finally survives is undetermined. `FromPairs` processes in slice order, so a later pair overwrites an earlier one.

## Basic operations

| Method | Signature | Description |
|--------|-----------|-------------|
| `Set` | `func (m *SymmetricMap[T]) Set(a, b T) error` | Establishes `a <-> b`; repeated setting is idempotent; the old pairs of `a` and `b` are released first |
| `Get` | `func (m *SymmetricMap[T]) Get(x T) (T, bool)` | Looks up the partner in both directions; the second return value indicates whether it exists |
| `MustGet` | `func (m *SymmetricMap[T]) MustGet(x T) T` | The panic version of `Get`; panics when not found: `SymmetricMap: key %v not found` |
| `Delete` | `func (m *SymmetricMap[T]) Delete(x T) bool` | Deletes the whole pair containing `x` (both sides) and returns whether anything was deleted |
| `Pop` | `func (m *SymmetricMap[T]) Pop(x T) (T, bool)` | Deletes the whole pair containing `x` and returns the partner; returns the zero value and `false` when not found |

### The decision order of `Set`

```mermaid
flowchart TD
    A["Set(a, b)"] --> B{"allowSelf is false<br/>and a == b ?"}
    B -- Yes --> E["return error<br/>self-pair is not allowed (a == b)"]
    B -- No --> C{"result of Get(a) equals b ?"}
    C -- Yes --> F["Idempotent: return nil directly"]
    C -- No --> D["Delete(a), Delete(b)<br/>release their old pairs"]
    D --> G["forward[a] = b<br/>reverse[b] = a"]
```

A few easily overlooked semantics:

- **The self-pair check runs first**: when `allowSelf == false`, `Set(a, a)` reports an error directly and does not modify any existing data; `allowSelf` only affects whether `a == b` is legal, not the rebinding rules.
- **Idempotence is direction-agnostic**: the condition is `Get(a) == b`. If `a <-> b` already exists, calling `Set(b, a)` is also treated as a repeated setting and returns immediately; the representative key is still `a`, and the direction is not swapped.
- **Rebinding unbinds both ends**: in `Set(a, b)`, if `a` already has an old partner and `b` already has an old partner, both old pairs are released. For example, after `a <-> b` and `c <-> d`, calling `Set(a, c)` leaves only `a <-> c`, and `b` and `d` are released.
- **Rebinding when self-pairing is allowed**: when `allowSelf == true` and `a == b`, if `a` was originally paired with someone else, the old pair is deleted first, and then `forward[a] = a` and `reverse[a] = a` are written.

### Deletion and returning zero values

`Delete` first looks in `forward` and then in `reverse`; hitting either side deletes both directions together, so deleting from the representative key or from the partner key has the same effect. `Pop` works the same way but additionally returns the deleted partner; when the key does not exist it returns the zero value of `T` and `false`.

## Views and convenience methods

| Method | Signature | Description |
|--------|-----------|-------------|
| `Contains` | `func (m *SymmetricMap[T]) Contains(x T) bool` | `true` if `x` appears on either side |
| `Len` | `func (m *SymmetricMap[T]) Len() int` | Number of pairs (`len(forward)`), not the number of elements |
| `Keys` | `func (m *SymmetricMap[T]) Keys() []T` | All representative keys, each pair appearing only once |
| `Values` | `func (m *SymmetricMap[T]) Values() []T` | All representative values (the partners of the representative keys) |
| `Items` | `func (m *SymmetricMap[T]) Items() []Pair[T]` | All pairs; `A` is the representative key and `B` is the partner |
| `Clear` | `func (m *SymmetricMap[T]) Clear()` | Clears both internal maps, keeping the `allowSelf` setting |
| `String` | `func (m *SymmetricMap[T]) String() string` | Human-readable representation, e.g. `SymmetricMap(a <-> b, c <-> d)`; an empty map is `SymmetricMap()` |

> **Order is not guaranteed**: `Keys`, `Values`, `Items`, and `String` all iterate the Go map directly, so the output order is random and can differ each time. `Keys` and `Values` are iterated independently and cannot be paired by the same index; use `Items` when you need paired data.

`SymmetricMap` has no locking and is not concurrency-safe; concurrent reads and writes from multiple goroutines require the caller to synchronize.

## Usage example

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

## Related files

- [symmetric_map_test.md](symmetric_map_test.md) — the black-box tests of `SymmetricMap`, covering the normal paths of each method and conflict handling
