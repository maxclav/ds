# Container

Shared interfaces and formatting helpers used throughout the module.

- `Container`: `Len()`, `Clear()`, and `String()`.
- `Collection[T]`: a container with an `All()` iterator.
- `String` and `String2`: format iterators like Go slices and maps.

```go
import (
	"fmt"
	"slices"

	"github.com/maxclav/ds/container"
)

values := slices.Values([]int{1, 2, 3})
fmt.Println(container.String(values)) // [1 2 3]
```

Avoid modifying a collection while iterating unless its documentation allows it.
