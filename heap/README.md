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

## Compared with the standard library

`BinaryHeap` against `container/heap` over a `[]int` type, with 1,024 random
`int` values:

| Workload | Time, ds vs stdlib | Allocs/op, ds vs stdlib |
| --- | --- | --- |
| `Push` | about 3x faster | 0 vs 1 |
| `Pop` | about 1.5x faster | 0 vs 1 |
| Push 1,024 values, then pop them all | about 2x faster | 14 vs 2,061 |

`container/heap` calls `Less` and `Swap` through an interface and passes values
as `any`, which allocates for most values that are not pointers. Prefer
`BinaryHeap` for plain values. `container/heap` still fits when you already
manage the slice yourself or need `heap.Fix` and `heap.Remove` at an index you
track; here, `FibonacciHeap` and `PairingHeap` cover changing a value through
node handles.

Measured on an Apple M4 (darwin/arm64) with Go 1.27.3: medians of 10
interleaved runs, rounded. Background load made single runs vary by 20% or
more, so treat the ratios as approximate. Reproduce with:

```sh
go test -run '^$' -bench VsStdlib -benchmem -count 6 ./heap > vs.txt
go run golang.org/x/perf/cmd/benchstat@latest -col /impl vs.txt
```
