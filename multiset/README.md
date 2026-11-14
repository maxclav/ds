# Multiset (Bag)

Like a set, but repeated values are counted. Useful for frequencies and collections
where duplicates matter.

- `HashMultiset`: stores counts in a hash map, with no iteration order.
- `TreeMultiset`: visits values in sorted order and supports `Min`, `Max`, `Floor`, and `Ceiling`.

```go
import (
	"fmt"

	"github.com/maxclav/ds/multiset"
)

words := multiset.NewHashMultiset("go", "go", "rust")
fmt.Println(words.Count("go")) // 2
words.Remove("go")
fmt.Println(words.Count("go")) // 1
fmt.Println(words.Len())       // 2
```

`Remove` removes one occurrence. `Len()` counts repeats, and `All()` yields them.
[More examples](example_test.go).
