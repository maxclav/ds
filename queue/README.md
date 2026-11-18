# Queue

Queues remove values in first-in, first-out order. Deques allow adding and
removing at both ends.

- `ArrayQueue`: a growing queue stored in a slice.
- `LinkedListQueue`: a queue stored in linked nodes.
- `PriorityQueue`: removes the smallest value first instead of the oldest.
- `CircularBuffer`: a fixed-size deque; pushing when full overwrites the opposite end.
- `ArrayDeque`: a growing deque stored in a ring buffer.
- `LinkedListDeque`: a deque stored in a doubly linked list.

```go
import (
	"fmt"

	"github.com/maxclav/ds/queue"
)

q := queue.NewArrayQueue[string]()
q.Enqueue("first")
q.Enqueue("second")
fmt.Println(q.Dequeue()) // first true
```

`Peek` reads without removing. `Drain(q)` consumes the queue as an iterator;
`All()` visits values without removing them. [More examples](example_test.go).

## Compared with the standard library

Each queue holds 1,024 `int` values while one value goes in and one comes out:

| Workload | Time, ds vs stdlib | Allocs/op, ds vs stdlib |
| --- | --- | --- |
| `ArrayQueue` vs a slice with a head index | about 2.5x slower | 0 vs 0 (24 B/op vs 0) |
| `PriorityQueue` vs `container/heap` | about 2x faster | 0 vs 1 |
| `CircularBuffer` vs a buffered channel in one goroutine | about 4x faster | 0 vs 0 |
| `ArrayDeque` vs `container/list`, pushing at one end and popping at the other | 3 to 5x faster | 0 vs 1 |

A slice with a head index that compacts now and then beats `ArrayQueue`, whose
`values[1:]` gives up capacity, so `append` keeps reallocating. `ArrayDeque`
runs the same queue workload in about 4 ns, against 9 ns for `ArrayQueue`.
Prefer `PriorityQueue` over `container/heap` for plain values, which
`container/heap` boxes in `any`. A channel also synchronizes goroutines: use
one to hand values between goroutines, not as a single-goroutine buffer, and
note that it blocks when full where `CircularBuffer` overwrites. Choose
`container/list` only when you need its `*Element` handles to remove from the
middle in O(1); walking it is about 1.6x faster than `ArrayDeque.All`.

Measured on an Apple M4 (darwin/arm64) with Go 1.27.3: medians of 10
interleaved runs, rounded. Background load made single runs vary by 20% or
more, so treat the ratios as approximate. Reproduce with:

```sh
go test -run '^$' -bench VsStdlib -benchmem -count 6 ./queue > vs.txt
go run golang.org/x/perf/cmd/benchstat@latest -col /impl vs.txt
```
