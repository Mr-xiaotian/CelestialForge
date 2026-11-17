# pkg/structs/symmetric_map.go

> 📅 最后更新日期: 2026/11/17

> 源文件: `pkg/structs/symmetric_map.go`

## 作用

定义泛型双向一对一映射 `SymmetricMap[T comparable]`：每个元素最多出现一次，且与唯一的伙伴绑定。任意一侧的键都能查到对方，`Keys()` 等遍历接口每对只输出一次。

典型用途是表达"互为配对"的关系（如文件去重中的相同文件、成对的设备/账号），避免在普通 `map[T]T` 中手工维护两个方向。

## 数据结构

```go
type SymmetricMap[T comparable] struct {
	forward   map[T]T // a -> b（代表键）
	reverse   map[T]T // b -> a
	allowSelf bool
}
```

| 字段 | 类型 | 说明 |
|------|------|------|
| `forward` | `map[T]T` | 正向表，键是"代表键"；`Len()`、`Keys()`、`Values()`、`Items()`、`String()` 都以它为准 |
| `reverse` | `map[T]T` | 反向表，保证从伙伴侧也能查到 |
| `allowSelf` | `bool` | 是否允许 `a == b` 的自配对 |

`Pair[T]` 是配套的值类型，字段 `A`、`B` 均为 `T`：

```go
type Pair[T comparable] struct {
	A, B T
}
```

## 构造函数

| 函数 | 签名 | 说明 |
|------|------|------|
| `NewSymmetricMap` | `func NewSymmetricMap[T comparable](allowSelf bool) *SymmetricMap[T]` | 创建空映射，`forward`/`reverse` 已初始化 |
| `FromMap` | `func FromMap[T comparable](m map[T]T, allowSelf bool) (*SymmetricMap[T], error)` | 遍历普通 map，对每个键值对调用 `Set` |
| `FromPairs` | `func FromPairs[T comparable](pairs []Pair[T], allowSelf bool) (*SymmetricMap[T], error)` | 按切片顺序对每个 `Pair` 调用 `Set` |

两个构造函数的错误只可能来自 `Set` 的非法自配对；一旦某对出错，立即返回 `nil, err`，已处理的配对全部丢弃。

> `FromMap` 的遍历顺序是随机的，若输入中存在冲突（同一个元素出现在多个键值对里），最终保留哪一对是不确定的；`FromPairs` 按切片顺序处理，后出现的配对覆盖先出现的配对。

## 基础操作

| 方法 | 签名 | 说明 |
|------|------|------|
| `Set` | `func (m *SymmetricMap[T]) Set(a, b T) error` | 建立 `a <-> b`；重复设置幂等；会先解除 `a`、`b` 各自原有的配对 |
| `Get` | `func (m *SymmetricMap[T]) Get(x T) (T, bool)` | 双向查找伙伴，第二个返回值表示是否存在 |
| `MustGet` | `func (m *SymmetricMap[T]) MustGet(x T) T` | `Get` 的 panic 版本，未找到时 panic：`SymmetricMap: key %v not found` |
| `Delete` | `func (m *SymmetricMap[T]) Delete(x T) bool` | 删除 `x` 所在的整对（两侧都删），返回是否删到 |
| `Pop` | `func (m *SymmetricMap[T]) Pop(x T) (T, bool)` | 删除 `x` 所在的整对并返回伙伴；未找到返回零值、`false` |

### `Set` 的判定顺序

```mermaid
flowchart TD
    A["Set(a, b)"] --> B{"allowSelf 为 false<br/>且 a == b ?"}
    B -- 是 --> E["返回 error<br/>self-pair is not allowed (a == b)"]
    B -- 否 --> C{"Get(a) 的结果等于 b ?"}
    C -- 是 --> F["幂等：直接返回 nil"]
    C -- 否 --> D["Delete(a)、Delete(b)<br/>解除各自旧配对"]
    D --> G["forward[a] = b<br/>reverse[b] = a"]
```

几个容易忽略的语义：

- **自配对检查最先执行**：`allowSelf == false` 时 `Set(a, a)` 直接报错，且不修改任何已有数据；`allowSelf` 只影响 `a == b` 是否合法，不影响重绑规则。
- **幂等不区分方向**：判定条件是 `Get(a) == b`。若已有 `a <-> b`，再调用 `Set(b, a)` 也视为重复设置并直接返回，代表键仍然是 `a`，方向不会交换。
- **重绑会同时解绑两端**：`Set(a, b)` 时若 `a` 已有旧伙伴、`b` 已有旧伙伴，两个旧配对都会被解除。例如先 `a <-> b`、`c <-> d`，再 `Set(a, c)`，结果是只剩 `a <-> c`，`b`、`d` 被释放。
- **允许自配对时的重绑**：`allowSelf == true` 且 `a == b` 时，若 `a` 原本与别人配对，会先删除旧配对，再写入 `forward[a] = a`、`reverse[a] = a`。

### 删除与返回零值

`Delete` 先从 `forward` 找，再从 `reverse` 找，命中任意一侧都会把两个方向一起删掉，因此从代表键或伙伴键删除效果相同。`Pop` 逻辑相同，只是额外返回被删除的伙伴；键不存在时返回 `T` 的零值与 `false`。

## 视图与便捷方法

| 方法 | 签名 | 说明 |
|------|------|------|
| `Contains` | `func (m *SymmetricMap[T]) Contains(x T) bool` | `x` 在任意一侧出现即为 `true` |
| `Len` | `func (m *SymmetricMap[T]) Len() int` | 配对数（`len(forward)`），不是元素个数 |
| `Keys` | `func (m *SymmetricMap[T]) Keys() []T` | 所有代表键，每对只出现一次 |
| `Values` | `func (m *SymmetricMap[T]) Values() []T` | 所有代表值（代表键的伙伴） |
| `Items` | `func (m *SymmetricMap[T]) Items() []Pair[T]` | 所有配对，`A` 为代表键、`B` 为伙伴 |
| `Clear` | `func (m *SymmetricMap[T]) Clear()` | 清空两个内部 map，保留 `allowSelf` 设置 |
| `String` | `func (m *SymmetricMap[T]) String() string` | 人类可读表示，如 `SymmetricMap(a <-> b, c <-> d)`；空映射为 `SymmetricMap()` |

> **顺序不保证**：`Keys`、`Values`、`Items`、`String` 都直接遍历 Go map，输出顺序随机且每次可能不同。`Keys` 与 `Values` 是各自独立遍历的，不能按相同下标配对；需要成对数据时请使用 `Items`。

`SymmetricMap` 没有加锁，不是并发安全的，多 goroutine 读写需要调用方自行同步。

## 使用示例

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

## 关联文件

- [symmetric_map_test.md](symmetric_map_test.md) —— `SymmetricMap` 的黑盒测试，覆盖各方法的正常路径与冲突处理
