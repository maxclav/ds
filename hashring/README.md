# Hash Ring (Consistent Hashing)

Map keys to nodes, as sharding and replica placement need, so that adding or
removing a node moves few keys.

- `Ring`: consistent hashing with virtual nodes; `Get` is a binary search.
- `Rendezvous`: highest random weight hashing; balanced with no virtual nodes, `Get` is O(n).
- `Jump`: jump consistent hashing for buckets numbered 0 to n-1; no memory, but only the last bucket can be removed.

```go
import (
	"fmt"

	"github.com/maxclav/ds/hashring"
)

r := hashring.NewRing(100, "cache-1", "cache-2", "cache-3")
node, _ := r.Get("user:4")
fmt.Println(node)                // cache-3
fmt.Println(r.GetN("user:4", 2)) // [cache-3 cache-2]: the owner, then a replica
```

Placement depends only on the strings, so every server agrees on it; the hash
is fixed by the package's compatibility contract. `GetN` lists distinct nodes
for replication. [More examples](example_test.go).
