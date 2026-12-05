# Maps

Key/value collections with `Put`, `Get`, `Remove`, and `All` iteration.
Putting an existing key replaces its value.

- `HashMap`: a hash table with no iteration order.
- `LinkedHashMap`: keeps keys in insertion order.
- `TreeMap`: keeps keys sorted and supports ordered lookups such as `Floor` and `Ceiling`.
- `HAMT`: a persistent hash map with cheap, independent snapshots via `Clone`.

```go
import (
	"fmt"

	"github.com/maxclav/ds/maps"
)

scores := maps.NewTreeMap[string, int]()
scores.Put("bob", 7)
scores.Put("alice", 9)
for name, score := range scores.All() {
	fmt.Println(name, score)
}
// Output:
// alice 9
// bob 7
```

[More examples](example_test.go). Go also has built-in
[`map`](https://go.dev/ref/spec#Map_types) and
[`sync.Map`](https://pkg.go.dev/sync#Map).

## Compared with the standard library

`HashMap` against the built-in `map`, and `TreeMap` against a sorted slice
searched with `slices.BinarySearch`, with 10,000 `int` keys:

| Workload | Time, ds vs stdlib | Allocs/op, ds vs stdlib |
| --- | --- | --- |
| `HashMap`: build with 10,000 `Put` | about 1.1x slower | 10,015 vs 81 |
| `HashMap.Get`, hit or miss | about 2x slower | 0 vs 0 |
| `HashMap.Remove`, then `Put` back | about 1.7x slower | 1 vs 0 |
| `TreeMap.Get` and `Floor` | about 2x slower | 0 vs 0 |

Use the built-in `map` for comparable keys: it is still faster on lookups.
`HashMap` earns its place when keys need their own `maphash.Hasher`
(`NewHashMapFunc`, which allocates 160 bytes on every hash), for example
case-insensitive strings or keys that are not comparable. For keys known up
front, a sorted slice answers lookups faster than `TreeMap`; pick `TreeMap`
when keys come and go (a sorted slice inserts in O(n)) or for `Ceiling`,
`Rank` and `Select`.

Measured on an Apple M4 (darwin/arm64) with Go 1.27.3: medians of 10
interleaved runs, rounded. Background load made single runs vary by 20% or
more, so treat the ratios as approximate. Reproduce with:

```sh
go test -run '^$' -bench VsStdlib -benchmem -count 6 ./maps > vs.txt
go run golang.org/x/perf/cmd/benchstat@latest -col /impl vs.txt
```
