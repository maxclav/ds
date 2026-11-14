# Range Query

Answer sums, minima, or other aggregate queries while values change.

- `FenwickTree`: numeric sums, with point updates and increments.
- `SegmentTree`: any associative combine function with an identity value.
- `LazySegmentTree`: also applies updates to a whole range at once.

```go
import (
	"fmt"

	"github.com/maxclav/ds/rangequery"
)

sums := rangequery.NewFenwickTree(3, 1, 4, 1, 5)
fmt.Println(sums.Query(1, 4)) // 6
sums.Update(2, 10)
fmt.Println(sums.Query(1, 4)) // 12
```

Indexes start at zero. `Query(l, r)` covers `[l, r)`, like a Go slice.
`Update(i, value)` replaces a value; `FenwickTree.Add(i, delta)` increments it.
[More examples](example_test.go), including lazy update functions.
