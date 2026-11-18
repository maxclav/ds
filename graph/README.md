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
neighbor/weight pairs. `Len()` counts vertices.

Three functions work on either implementation and ignore weights:

- `BFS(g, start)` yields each vertex reachable from `start` with its distance in
  edges, nearest first.
- `DFS(g, start)` yields them in depth-first preorder, with an explicit stack.
- `TopologicalSort(g)` orders the vertices so every edge points forward (Kahn's
  algorithm), or reports a cycle.

```go
g.AddEdge(1, 2, 3)
for v, dist := range graph.BFS(g, 0) {
	fmt.Println(v, dist) // 0 0, then 1 1, then 2 2
}
order, ok := graph.TopologicalSort(g) // [0 1 2] true
```

Each runs in O(V + E) on an `AdjacencyListGraph` and O(V²) on an
`AdjacencyMatrixGraph`. [More examples](example_test.go).
