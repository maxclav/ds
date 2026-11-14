# Heap

Retrieve the smallest value first. `Push` adds a value, `Peek` reads the minimum,
and `Pop` removes it.

- `BinaryHeap`: a compact heap stored in a slice.
- `DaryHeap`: a slice-backed heap with a configurable number of children per node.
- `BinomialHeap`: a forest of trees that supports merging heaps.
- `FibonacciHeap`: supports merging and decreasing values through node handles.
- `PairingHeap`: a simpler tree-based heap with merging and node handles.

```go
import (
	"fmt"

	"github.com/maxclav/ds/heap"
)

h := heap.NewBinaryHeap(3, 1, 2)
fmt.Println(h.Pop())  // 1 true
fmt.Println(h.Peek()) // 2 true
```

Use a `New...Func` constructor with a reversed comparison for a max-heap.
[More examples](example_test.go). Go also provides
[`container/heap`](https://pkg.go.dev/container/heap).
