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
