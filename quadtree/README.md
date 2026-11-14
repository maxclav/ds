# Quadtree

Index 2D points by dividing a fixed area into four quadrants. Supports point
lookups, rectangular `Range` queries, and `Nearest` neighbor searches.

```go
import (
	"fmt"

	"github.com/maxclav/ds/quadtree"
)

points := quadtree.NewQuadtree(0, 0, 100, 100)
points.Insert(quadtree.Point[int]{X: 10, Y: 20})
fmt.Println(points.Nearest(quadtree.Point[int]{X: 12, Y: 18})) // {10 20} true
fmt.Println(points.Insert(quadtree.Point[int]{X: 150, Y: 20})) // false
```

Bounds are inclusive. Inserting outside them returns `false`. Duplicate points
are kept, and `Remove` removes one copy. [More examples](example_test.go).
