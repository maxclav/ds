# Concurrent

Thread-safe versions of common structures, built from plain `sync` locks: the
interview follow-up "now make it thread-safe."

- `ShardedMap`: splits keys over shards, each a map behind its own
  `sync.RWMutex`; `Update` does a read-modify-write atomically.
- `BlockingQueue`: a bounded FIFO queue (LeetCode 1188) from one `sync.Mutex`
  and two `sync.Cond`. `Put` waits while full, `Take` while empty, and `Close`
  wakes every waiter.
- `Cache`: wraps any [`cache.Cache`](../cache) behind one `sync.Mutex`. Not an
  `RWMutex`, because `Get` updates recency or frequency, so it is a write.

```go
import (
	"fmt"

	"github.com/maxclav/ds/concurrent"
)

counts := concurrent.NewShardedMap[string, int](16)
// Safe from many goroutines: no increment is lost.
counts.Update("go", func(old int, _ bool) (int, bool) { return old + 1, true })
fmt.Println(counts.Get("go")) // 1 true
```

Each single-key method is atomic; a sequence of calls is not, so use `Update`
instead of `Get` then `Put`. [More examples](example_test.go).

These exist to learn the techniques. In real code, use a buffered channel
(`make(chan T, n)`) as a bounded queue: it works with `select`, so it can also
stop on a `context.Context`. For maps, start with a `map` behind one
`sync.Mutex`, or use [`sync.Map`](https://pkg.go.dev/sync#Map) for keys
written once and read often.
