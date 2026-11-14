# Interval Tree

Store intervals with values and find overlaps. Ranges are half-open `[start, end)`:
the start is included, the end is excluded, and touching intervals do not overlap.

```go
import (
	"fmt"

	"github.com/maxclav/ds/intervaltree"
)

meetings := intervaltree.NewIntervalTree[int, string]()
meetings.Insert(9, 10, "standup")
meetings.Insert(14, 16, "review")
for meeting := range meetings.Overlapping(15, 17) {
	fmt.Println(meeting.Value) // review
}
```

`Stab(point)` finds intervals containing a point. Inserting the same start and
end replaces its value. [More examples](example_test.go).
