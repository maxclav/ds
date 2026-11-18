# Linked List

Ordered values stored in linked nodes, with insertion at either end.

- `SinglyLinkedList`: forward links, with `PopFront` and `Reverse`.
- `DoublyLinkedList`: links both ways, adding `PopBack` and `Backward` iteration.
- `CircularLinkedList`: a ring whose starting point can move with `Rotate`.

```go
import (
	"fmt"

	"github.com/maxclav/ds/linkedlist"
)

list := linkedlist.NewDoublyLinkedList[string]()
list.PushBack("middle")
list.PushFront("first")
list.PushBack("last")
fmt.Println(list.PopBack()) // last true
```

[More examples](example_test.go). For a standard-library ring, see
[`container/ring`](https://pkg.go.dev/container/ring).

## Compared with the standard library

`DoublyLinkedList` against `container/list` and `CircularLinkedList` against
`container/ring`, with 1,000 `int` values:

| Workload | Time, ds vs stdlib | Allocs/op, ds vs stdlib |
| --- | --- | --- |
| `DoublyLinkedList`: build, and `PushBack` then `PopFront` | 1.2 to 2x faster | 1,000 vs 1,745 per build; 24 vs 48 B per node |
| `DoublyLinkedList.All` vs a `container/list` loop | about 1.5x slower | 0 vs 0 |
| `CircularLinkedList`: build, and `PushBack` then `PopFront` | 1.7 to 2.5x faster | 1,000 vs 1,744 per build; 16 vs 32 B per node |
| `CircularLinkedList.Rotate` vs `Ring.Move` | about 2.5x slower | 0 vs 0 |

`container/list` and `container/ring` store values as `any`, which allocates
for most values that are not pointers, so the generic lists build faster and
smaller. Walking them with `All` costs more than a hand-written loop (about the
same as `Ring.Do` for the ring). Use `container/list` when you need its
`*Element` handles to insert or remove in the middle in O(1); the lists here
keep their nodes private.

Measured on an Apple M4 (darwin/arm64) with Go 1.27.3: medians of 10
interleaved runs, rounded. Background load made single runs vary by 20% or
more, so treat the ratios as approximate. Reproduce with:

```sh
go test -run '^$' -bench VsStdlib -benchmem -count 6 ./linkedlist > vs.txt
go run golang.org/x/perf/cmd/benchstat@latest -col /impl vs.txt
```
