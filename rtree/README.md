# R-Tree

Index 2D rectangles with associated values. Use `Search` to find entries that
intersect a query window, such as map features visible on screen.

```go
import (
	"fmt"

	"github.com/maxclav/ds/rtree"
)

places := rtree.NewRTree[int, string]()
places.Insert(rtree.Rect[int]{MaxX: 4, MaxY: 4}, "park")
for _, name := range places.Search(rtree.Rect[int]{MinX: 1, MinY: 1, MaxX: 2, MaxY: 2}) {
	fmt.Println(name) // park
}
```

Rectangle bounds are inclusive, so touching edges count as intersections.
`Delete(rect, value)` removes one matching entry. [More examples](example_test.go).
