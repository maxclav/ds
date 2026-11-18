# Sketch (Streaming Summaries)

Answer approximate questions about a stream in fixed memory. Each sketch can
merge with another of the same shape, so a stream can be summarized in parts.

- `HyperLogLog`: counts distinct values, with a standard error of 1.04/sqrt(2^p).
- `CountMinSketch`: estimates how often a value occurred; never under-counts.
- `SpaceSaving`: finds the most frequent values (heavy hitters and top-k) with k counters.
- `DDSketch`: estimates quantiles within a relative error alpha.

```go
import (
	"fmt"

	"github.com/maxclav/ds/sketch"
)

latencies := sketch.NewDDSketch(0.01) // within 1%
for ms := 1; ms <= 1000; ms++ {
	latencies.Add(float64(ms))
}
p99, _ := latencies.Quantile(0.99)
fmt.Printf("%.1f\n", p99) // 982.6, the exact p99 is 990
```

The default constructors hash with one seed per process, so their sketches
merge within a process; pass a deterministic hash to the `...Func`
constructors to merge sketches across processes.
[More examples](example_test.go).
