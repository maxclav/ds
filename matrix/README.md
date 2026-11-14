# Matrix

Two-dimensional grids with zero-based row and column indexes.

- `DenseMatrix`: stores every cell in one slice.
- `SparseMatrix`: stores only non-zero cells, useful for large, mostly empty grids.

```go
import (
	"fmt"

	"github.com/maxclav/ds/matrix"
)

m := matrix.NewSparseMatrix[int](1000, 1000)
m.Set(10, 20, 5)
fmt.Println(m.At(10, 20)) // 5
fmt.Println(m.At(0, 0))   // 0
fmt.Println(m.NonZero())  // 1
```

Both support `At`, `Set`, and `Transpose`. Setting a sparse cell to zero removes
its stored entry. [More examples](example_test.go).
