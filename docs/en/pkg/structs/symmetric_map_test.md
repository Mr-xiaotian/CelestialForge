# pkg/structs/symmetric_map_test.go

> 📅 Last Updated: 2026/11/17

> Source file: `pkg/structs/symmetric_map_test.go`

## Purpose

The black-box test suite for `SymmetricMap`, using the external test package `package structs_test` and verifying behavior only through the public API. There are 14 test functions in total, covering set/get, the self-pair switch, idempotence, rebinding, deletion, pop, view methods, clearing, panic, stringification, and the two construction methods.

## Test functions

| Test function | Covered behavior and key assertions |
|---------------|------------------------------------|
| `TestSymmetricMap_SetGet` | `Set("a","b")` does not error; `Get("a")` yields `"b", true` (forward); `Get("b")` yields `"a", true` (reverse); `Get("c")` returns `ok == false` |
| `TestSymmetricMap_SelfPair` | With `allowSelf=false`, `Set(1,1)` returns a non-nil error; with `allowSelf=true`, `Set(1,1)` succeeds and `Get(1)` yields `1, true` |
| `TestSymmetricMap_Idempotent` | After calling `Set("a","b")` twice in a row, `Len() == 1`; repeated setting does not create a new pair |
| `TestSymmetricMap_Rebind` | First `a<->b`, then `Set("a","c")`: `Get("a") == "c"`; `Contains("b") == false` (the old partner is released); `Len() == 1` |
| `TestSymmetricMap_Delete` | Establishes `a<->b` and `c<->d`; `Delete("a")` (representative-key side) returns `true` and neither `a` nor `b` exists any more; `Delete("d")` (partner side) returns `true` and both `c` and `d` are removed; `Delete("x")` returns `false`; finally `Len() == 0` |
| `TestSymmetricMap_Pop` | `Pop("a")` returns `"b", true` and `Len() == 0`; after rebuilding `c<->d`, `Pop("d")` returns `"c", true` (popping from the partner side works); `Pop("x")` returns `false` |
| `TestSymmetricMap_Contains` | With `1<->2`, both `Contains(1)` and `Contains(2)` are `true`, and `Contains(3)` is `false` |
| `TestSymmetricMap_KeysValuesItems` | With two pairs, `Keys()`, `Values()`, and `Items()` all have length 2; iterating `Items()`, every `p` satisfies `Get(p.A) == p.B, true`, verifying that the pairing content is self-consistent |
| `TestSymmetricMap_Clear` | After two pairs, `Clear()`: `Len() == 0`, and both `Contains(1)` and `Contains(2)` are `false` |
| `TestSymmetricMap_MustGet` | `MustGet("a") == "b"`; calling it on a nonexistent `"z"` asserts via `defer`/`recover` that a panic occurs (`recover()` is non-nil) |
| `TestSymmetricMap_String` | For an empty map `String() == "SymmetricMap()"`; after adding `1<->2`, `String()` no longer equals that value, and the actual content is printed with `t.Logf` |
| `TestSymmetricMap_FromMap` | `FromMap(map[string]string{"a":"b","c":"d"}, false)` does not error, `Len() == 2`, `Get("a") == "b", true` |
| `TestSymmetricMap_FromPairs` | Passing `{1,2}` and `{3,4}` to `FromPairs` does not error, `Len() == 2`, and `Get(2)` from the partner side yields `1, true` |
| `TestSymmetricMap_ConflictResolution` | First `a<->b`, then `Set("c","b")`: `Contains("a") == false` (`a` is released after `b` is taken away); `Get("c") == "b"`, `Get("b") == "c"`; `Len() == 1` |

## Assertion approach

- Everything uses the standard library `testing`, with no external dependencies, no testdata, and no calls to `t.Parallel`.
- On failure it uses `t.Fatalf` (precondition failed, stop immediately) or `t.Errorf` (continue with the remaining assertions).
- The panic of `MustGet` is caught with `defer` + `recover()`; only "a panic happened" is checked, not the message.
- `String` only checks the exact output of an empty map and "it is no longer the empty representation when non-empty"; the concrete pairing text is not asserted.

## Coverage gaps

The following behaviors have no assertions in the current tests, so pay extra attention when changing the implementation:

- overwriting an existing pair with a self-pair when `allowSelf=true`, and `Delete`/`Pop` on a self-pair;
- the paths where `FromMap`/`FromPairs` return an error (illegal self-pair), and the overwrite order under conflicting input;
- the concrete content and order of `Keys`/`Values` (only the length is checked);
- the panic message of `MustGet`, `SymmetricMap: key %v not found`;
- the idempotence detail that a reverse repeated call of `Set` (`Set(b, a)`) does not swap the representative key.

## How to run

```bash
go test ./pkg/structs/
```

## Related files

- [symmetric_map.md](symmetric_map.md) — the implementation and semantics of `SymmetricMap`
