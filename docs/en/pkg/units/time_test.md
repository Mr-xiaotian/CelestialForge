# pkg/units/time_test.go

> 📅 Last Updated: 2026/11/17

> Source file: `pkg/units/time_test.go`

## Purpose

A black-box test of the formatted output of `units.HumanTime`, using the external test package `package units_test`. The whole file contains a single table-driven test that verifies the "seconds → `String()`" conversion result.

## `TestHumanTime`

The test structure is an anonymous table-driven slice of cases; the fields are, in order, the name, the input seconds, the expected string, and `wantErr`:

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

| Input (seconds) | Expected output | What it covers |
|-----------------|-----------------|----------------|
| `97` | `1m 37.00s` | Minutes + seconds with two decimal places |
| `0` | `0s` | The zero value going through the empty-result fallback branch |
| `1008` | `16m 48.00s` | A minute count greater than 10, whole seconds padded with `.00` |
| `81` | `1m 21.00s` | A general minutes + seconds combination |

Assertion approach:

- It constructs via `units.NewHumanTime(tt.time)` and then compares `humanTime.String() != tt.wantStr`;
- On failure it uses `t.Errorf("NewHumanTime(%v) = %s, want %s", tt.time, humanTime, tt.wantStr)`, where `%s` relies on the `HumanTime.String()` output;
- All case names are empty strings, so `t.Run` automatically generates the subtest names `#00` to `#03`.

## Coverage gaps

- Although the `wantErr` field is declared in the cases, the test body never uses it, so the field verifies nothing; `NewHumanTime` itself cannot fail either.
- It does not cover the `precision` and `showZero` parameters of `Format`, nor the day/hour units, negative numbers, or `ParseHumanTime`.
- It does not cover the behavior of "the seconds part is not output when the remaining seconds are 0" (e.g. `3600` → `1h`).

## How to run

```bash
go test ./pkg/units/
```

## Related files

- [time.md](time.md) — the implementation and formatting rules of `HumanTime`
