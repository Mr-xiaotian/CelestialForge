# pkg/structs/symmetric_map_test.go

> 📅 最后更新日期: 2026/11/17

> 源文件: `pkg/structs/symmetric_map_test.go`

## 作用

`SymmetricMap` 的黑盒测试套件，使用外部测试包 `package structs_test`，只通过公开 API 验证行为。共 14 个测试函数，覆盖存取、自配对开关、幂等、重绑、删除、弹出、视图方法、清空、panic、字符串化以及两种构造方式。

## 测试函数

| 测试函数 | 覆盖行为与关键断言 |
|---------|------------------|
| `TestSymmetricMap_SetGet` | `Set("a","b")` 不报错；`Get("a")` 得到 `"b", true`（正向）；`Get("b")` 得到 `"a", true`（反向）；`Get("c")` 返回 `ok == false` |
| `TestSymmetricMap_SelfPair` | `allowSelf=false` 时 `Set(1,1)` 返回非 nil error；`allowSelf=true` 时 `Set(1,1)` 成功，且 `Get(1)` 得到 `1, true` |
| `TestSymmetricMap_Idempotent` | 连续两次 `Set("a","b")` 后 `Len() == 1`，重复设置不产生新配对 |
| `TestSymmetricMap_Rebind` | 先 `a<->b` 再 `Set("a","c")`：`Get("a") == "c"`；`Contains("b") == false`（旧伙伴被释放）；`Len() == 1` |
| `TestSymmetricMap_Delete` | 建立 `a<->b`、`c<->d`；`Delete("a")`（代表键侧）返回 `true` 且 `a`、`b` 都不再存在；`Delete("d")`（伙伴侧）返回 `true` 且 `c`、`d` 都被移除；`Delete("x")` 返回 `false`；最终 `Len() == 0` |
| `TestSymmetricMap_Pop` | `Pop("a")` 返回 `"b", true` 且 `Len() == 0`；重建 `c<->d` 后 `Pop("d")` 返回 `"c", true`（可从伙伴侧弹出）；`Pop("x")` 返回 `false` |
| `TestSymmetricMap_Contains` | `1<->2` 时 `Contains(1)`、`Contains(2)` 均为 `true`，`Contains(3)` 为 `false` |
| `TestSymmetricMap_KeysValuesItems` | 两对配对时 `Keys()`、`Values()`、`Items()` 长度都为 2；遍历 `Items()`，每个 `p` 都满足 `Get(p.A) == p.B, true`，验证配对内容自洽 |
| `TestSymmetricMap_Clear` | 两对配对后 `Clear()`：`Len() == 0`，`Contains(1)`、`Contains(2)` 均为 `false` |
| `TestSymmetricMap_MustGet` | `MustGet("a") == "b"`；对不存在的 `"z"` 调用时通过 `defer`/`recover` 断言发生 panic（`recover()` 非 nil） |
| `TestSymmetricMap_String` | 空映射 `String() == "SymmetricMap()"`；加入 `1<->2` 后 `String()` 不再等于该值，并用 `t.Logf` 打印实际内容 |
| `TestSymmetricMap_FromMap` | `FromMap(map[string]string{"a":"b","c":"d"}, false)` 不报错，`Len() == 2`，`Get("a") == "b", true` |
| `TestSymmetricMap_FromPairs` | `FromPairs` 传入 `{1,2}`、`{3,4}` 不报错，`Len() == 2`，从伙伴侧 `Get(2)` 得到 `1, true` |
| `TestSymmetricMap_ConflictResolution` | 先 `a<->b`，再 `Set("c","b")`：`Contains("a") == false`（`b` 被抢走后 `a` 被释放）；`Get("c") == "b"`、`Get("b") == "c"`；`Len() == 1` |

## 断言方式

- 全部使用标准库 `testing`，无外部依赖、无 testdata、未调用 `t.Parallel`。
- 出错时用 `t.Fatalf`（前置条件失败，立即终止）或 `t.Errorf`（继续执行剩余断言）。
- `MustGet` 的 panic 用 `defer` + `recover()` 捕获，只校验"发生了 panic"，未校验文案。
- `String` 只校验空映射的精确输出与"非空时不再是空表示"，未断言具体配对文本。

## 覆盖缺口

以下行为在当前测试中没有断言，修改实现时需额外留意：

- `allowSelf=true` 时用自配对覆盖已有配对、以及自配对上的 `Delete`/`Pop`；
- `FromMap`/`FromPairs` 返回错误（非法自配对）的路径，以及冲突输入下的覆盖顺序；
- `Keys`/`Values` 的具体内容与顺序（仅校验长度）；
- `MustGet` 的 panic 文案 `SymmetricMap: key %v not found`；
- `Set` 反向重复调用（`Set(b, a)`）不交换代表键的幂等细节。

## 运行方式

```bash
go test ./pkg/structs/
```

## 关联文件

- [symmetric_map.md](symmetric_map.md) —— `SymmetricMap` 的实现与语义说明
