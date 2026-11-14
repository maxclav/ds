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
