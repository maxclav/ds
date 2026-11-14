# Cache

Fixed-capacity key/value stores. Adding a new key to a full cache evicts an entry.

| Type | Policy |
| --- | --- |
| `FIFO` | Evicts the oldest inserted entry |
| `LIFO` | Evicts the newest inserted entry |
| `LRU` | Evicts the least recently used entry |
| `MRU` | Evicts the most recently used entry |
| `LFU` | Evicts the least frequently used entry, then the least recent on ties |
| `MFU` | Evicts the most frequently used entry, then the most recent on ties |
| `SLRU` | Protects entries that are used again in a separate LRU segment |
| `TwoQueue` | Remembers evicted keys to separate one-time and repeat use |
| `ARC` | Adapts the balance between recent and frequent use |
| `Sieve` | Gives visited entries a second chance before eviction |

```go
import (
	"fmt"

	"github.com/maxclav/ds/cache"
)

c := cache.NewLRU[string, int](2)
c.Put("a", 1)
c.Put("b", 2)
c.Get("a")              // a becomes the most recently used
c.Put("c", 3)           // evicts b
fmt.Println(c.Get("b")) // 0 false
```

All types share `Get`, `Put`, and `Remove`. Capacities must be positive;
`NewSLRU` needs at least two slots. [More examples](example_test.go).
