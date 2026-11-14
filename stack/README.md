# Stack

Last in, first out: the most recently pushed value is the first one popped.

- `ArrayStack`: a growing stack stored in a slice.
- `LinkedListStack`: a stack stored in linked nodes.
- `MinStack`: also reads the smallest value in constant time.
- `MaxStack`: also reads the largest value in constant time.

```go
import (
	"fmt"

	"github.com/maxclav/ds/stack"
)

s := stack.NewArrayStack[string]()
s.Push("first")
s.Push("second")
fmt.Println(s.Pop())  // second true
fmt.Println(s.Peek()) // first true
```

`Pop` and `Peek` return `ok == false` when empty. `All()` visits values from the
top down without removing them. [More examples](example_test.go).
