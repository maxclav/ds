# Range Set

Track covered ranges. Adding merges overlapping or touching ranges; removing
can split a range. All ranges are half-open `[start, end)`, excluding the end.

```go
import (
	"fmt"

	"github.com/maxclav/ds/rangeset"
)

covered := rangeset.NewRangeSet[int]()
covered.Add(10, 20)
covered.Remove(14, 16)
fmt.Println(covered.ContainsRange(10, 14)) // true
fmt.Println(covered.Contains(15))          // false
```

`Len()` counts stored ranges. Use `All()` to visit them in order.
[More examples](example_test.go).
