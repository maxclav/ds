# Multimap

Map each key to multiple values. Values keep their insertion order, including duplicates.

- `HashMultimap`: keys have no iteration order.
- `TreeMultimap`: keys are visited in sorted order.

```go
import (
	"fmt"
	"slices"

	"github.com/maxclav/ds/multimap"
)

tags := multimap.NewHashMultimap[string, string]()
tags.Put("post", "go")
tags.Put("post", "generics")
fmt.Println(slices.Collect(tags.Get("post"))) // [go generics]
```

`Len()` counts key/value pairs. `Remove(key, value)` removes one pair;
`RemoveAll(key)` removes the key and all its values. [More examples](example_test.go).
