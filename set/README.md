# Set

Store unique values with `Add`, `Remove`, and `Contains`.

- `HashSet`: a hash table with no iteration order.
- `LinkedHashSet`: keeps insertion order.
- `TreeSet`: keeps values sorted and supports ordered lookups.
- `Bitset`: stores non-negative integers as bits.

```go
import (
	"fmt"

	"github.com/maxclav/ds/set"
)

values := set.NewHashSet(1, 2, 2)
fmt.Println(values.Len())       // 2
fmt.Println(values.Contains(2)) // true
fmt.Println(values.Add(2))      // false
```

Package helpers such as `Union`, `Intersection`, and `Difference` combine sets,
even of different implementations. [More examples](example_test.go).

## Compared with the standard library

`HashSet` against `map[int]struct{}` with 10,000 `int` values, and `Bitset`
against the same map and a `[]bool` indexed by value, on the dense values 0 to
9,999:

| Workload | Time, ds vs stdlib | Allocs/op, ds vs stdlib |
| --- | --- | --- |
| `HashSet`: build with 10,000 `Add` | about 1.1x slower | 10,016 vs 79 |
| `HashSet.Contains`, half hits | about 2x slower | 0 vs 0 |
| `Bitset`: build with 10,000 `Add` | about 35x faster than the map, 1.5 to 2x faster than `[]bool` | 4 vs 79 (map) and 4 (`[]bool`) |
| `Bitset.Contains`, half hits | about 3x faster than the map, the same as `[]bool` | 0 vs 0 |

Use `map[T]struct{}` for a plain set: `HashSet` is about 2x slower on
lookups. `HashSet` is worth it for a custom `maphash.Hasher` (`NewHashSetFunc`,
which allocates on every hash) or to share the `Set` interface and helpers
such as `Union` with other sets. For dense, small, non-negative integers,
`Bitset` beats both: building it allocates 1.6 KB where `[]bool` allocates
25 KB and the map 590 KB, and `UnionWith` and friends combine 64 values per
step.

Measured on an Apple M4 (darwin/arm64) with Go 1.27.3: medians of 10
interleaved runs, rounded. Background load made single runs vary by 20% or
more, so treat the ratios as approximate. Reproduce with:

```sh
go test -run '^$' -bench VsStdlib -benchmem -count 6 ./set > vs.txt
go run golang.org/x/perf/cmd/benchstat@latest -col /impl vs.txt
```
