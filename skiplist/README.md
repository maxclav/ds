# Skip List

A sorted key/value map built from linked lists with randomized shortcut levels.
Supports `Put`, `Get`, and `Remove`, plus ordered lookups and iteration in either direction.

```go
import (
	"fmt"

	"github.com/maxclav/ds/skiplist"
)

scores := skiplist.NewSkipList[int, string]()
scores.Put(20, "bob")
scores.Put(10, "alice")
fmt.Println(scores.Rank(20))  // 1
fmt.Println(scores.Select(0)) // 10 alice true
```

`Rank(key)` counts smaller keys; `Select(i)` finds the entry at a zero-based
position. Also supports `Min`, `Max`, `Floor`, and `Ceiling`. [More examples](example_test.go).
