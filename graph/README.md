# Graph

Weighted directed graphs with vertices numbered from zero.

- `AdjacencyListGraph`: stores only existing edges, suitable for sparse graphs.
- `AdjacencyMatrixGraph`: stores a grid of edges, suitable for dense graphs.

```go
import (
	"fmt"

	"github.com/maxclav/ds/graph"
)

g := graph.NewAdjacencyListGraph[int](3)
g.AddEdge(0, 1, 7)
fmt.Println(g.HasEdge(0, 1)) // true
fmt.Println(g.HasEdge(1, 0)) // false
```

For an undirected graph, add each edge in both directions. `Neighbors(v)` yields
neighbor/weight pairs. `Len()` counts vertices. [More examples](example_test.go).
