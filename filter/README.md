# Filter (Approximate Membership)

Check membership using less memory than a set. `MayContain` returning `true`
means "possibly present"; `false` means "absent."

- `BloomFilter`: compact membership checks without removal.
- `CountingBloomFilter`: uses counters to support removal.
- `CuckooFilter`: stores fingerprints and supports removal; `TryAdd` reports insertion success.

```go
import (
	"fmt"

	"github.com/maxclav/ds/filter"
)

seen := filter.NewBloomFilter[string](1000, 0.01)
seen.Add("apple")
fmt.Println(seen.MayContain("apple")) // true
```

The Bloom constructor takes the expected item count and target false-positive rate.
Only remove values you know are still present, or you may cause false negatives.
[More examples](example_test.go).
