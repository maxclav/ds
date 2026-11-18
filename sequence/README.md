# Sequence

A list indexed like a slice, where inserting, deleting, and reversing a range
anywhere take expected O(log n) instead of O(n).

- `ImplicitTreap`: a treap ordered by position, with lazy range reversal.

```go
import (
	"fmt"

	"github.com/maxclav/ds/sequence"
)

s := sequence.NewImplicitTreap(1, 2, 3, 4, 5)
s.Insert(2, 10)
fmt.Println(s)                    // [1 2 10 3 4 5]
fmt.Println(s.Delete(0), s.At(1)) // 1 10
s.Reverse(1, 4)
fmt.Println(s)                    // [2 4 3 10 5]
```

`Reverse(l, r)` reverses `[l, r)`. Indexes out of range panic, like a slice's.
Prefer a slice when edits are rare or happen at the end: it indexes in O(1).
[More examples](example_test.go).
