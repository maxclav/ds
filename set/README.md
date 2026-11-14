# Set

Store unique values with `Add`, `Remove`, and `Contains`.

- `HashSet`: a hash table with no iteration order.
- `LinkedHashSet`: keeps insertion order.
- `TreeSet`: keeps values sorted and supports ordered lookups.
- `Bitset`: stores non-negative integers as bits.

```go
import (
	"fmt"

	"github.com/maxclav/ds/set"
)

values := set.NewHashSet(1, 2, 2)
fmt.Println(values.Len())       // 2
fmt.Println(values.Contains(2)) // true
fmt.Println(values.Add(2))      // false
```

Package helpers such as `Union`, `Intersection`, and `Difference` combine sets,
even of different implementations. [More examples](example_test.go).
