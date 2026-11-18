# Range Query

Answer sums, minima, or other aggregate queries over a range of positions.

- `FenwickTree`: numeric sums, with point updates and increments.
- `SegmentTree`: any associative combine function with an identity value.
- `LazySegmentTree`: also applies updates to a whole range at once.
- `PersistentSegmentTree`: a segment tree that keeps every version.
  `Update(version, i, value)` returns a new version and leaves the old ones
  intact, at a cost of O(log n) new nodes.
- `SparseTable`: O(1) queries over values that never change, for idempotent
  functions such as min, max, gcd, and bitwise and/or, after an O(n log n)
  build. It has no `Update`, so it is not a `RangeQuery`. Pick it over
  `SegmentTree` when values are fixed and queries dominate.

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
[More examples](example_test.go), including lazy update functions and
counting the values at most x in `a[l:r]` with a `PersistentSegmentTree`.
