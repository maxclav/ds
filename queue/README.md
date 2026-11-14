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
