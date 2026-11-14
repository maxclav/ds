# Range Tree

Find or count 2D points inside a rectangle. Built once from a fixed set of points;
to change the data, build a new tree.

```go
import (
	"fmt"

	"github.com/maxclav/ds/rangetree"
)

points := rangetree.NewRangeTree(
	rangetree.Point[int]{X: 1, Y: 2},
	rangetree.Point[int]{X: 8, Y: 9},
)
fmt.Println(points.Count(0, 0, 5, 5)) // 1
```

`Query(minX, minY, maxX, maxY)` yields matching points. Bounds are inclusive,
and duplicate points are counted separately. [More examples](example_test.go).
