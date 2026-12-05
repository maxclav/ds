# CRDT (Conflict-free Replicated Data Types)

Keep a value on several replicas that update it without coordination and
still agree once they exchange states. `Merge` joins another replica's state;
it gives the same result in any order and any number of times.

- `GCounter`: a counter that only grows, with one entry per replica.
- `PNCounter`: a counter that goes up and down, made of two `GCounter`s.
- `LWWRegister`: one value; the write with the larger (timestamp, replica id) wins.
- `ORSet`: a set where an add wins over a concurrent remove; every add leaves a
  dot, kept forever, live or as a tombstone.

```go
import (
	"fmt"

	"github.com/maxclav/ds/crdt"
)

eu, us := crdt.NewGCounter("eu"), crdt.NewGCounter("us")
eu.Inc(3)
us.Inc(5)
eu.Merge(us)
eu.Merge(us) // a redelivered state changes nothing
fmt.Println(eu.Value()) // 8
```

Give each replica its own id, and a new one after a restart that lost state.
The types have no wire format, so replicas live in one process. The standard
library has no equivalent. [More examples](example_test.go).
