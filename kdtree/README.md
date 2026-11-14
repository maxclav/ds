# K-d Tree

Store points with `k` numeric coordinates. Find exact matches, nearest neighbors,
the `KNearest` points, or all points within a box using `Range`.

```go
import (
	"fmt"

	"github.com/maxclav/ds/kdtree"
)

points := kdtree.NewKDTree(2, []int{2, 3}, []int{8, 1}, []int{5, 7})
fmt.Println(points.Nearest([]int{9, 2})) // [8 1] true
```

Every point must have exactly `k` coordinates. Box ranges include their boundaries.
Duplicate points are kept; `Delete` removes one copy. [More examples](example_test.go).
