# Disjoint Set (Union Find)

Track groups of connected elements. `Union` joins groups; `Connected` tests
whether two elements belong to the same group.

- `QuickFind`: fast lookups, but joining groups scans all elements.
- `QuickUnion`: represents groups as parent trees, which can become deep.
- `WeightedQuickUnion`: joins smaller trees to larger ones and compresses paths.

```go
import (
	"fmt"

	"github.com/maxclav/ds/disjointset"
)

groups := disjointset.NewWeightedQuickUnion(5)
groups.Union(0, 1)
groups.Union(1, 2)
fmt.Println(groups.Connected(0, 2)) // true
fmt.Println(groups.Count())         // 3
```

Elements are numbered from zero. `Len()` counts elements; `Count()` counts groups.
[More examples](example_test.go).
