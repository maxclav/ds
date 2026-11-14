# Tree

Build rooted trees from exported nodes and walk their values.

- `BinaryTree`: up to two children per node, with an extra `InOrder` traversal.
- `NaryTree`: any number of ordered children per node.

```go
import (
	"fmt"
	"slices"

	"github.com/maxclav/ds/tree"
)

t := tree.NewBinaryTree(&tree.BinaryTreeNode[int]{
	Value: 1,
	Left:  &tree.BinaryTreeNode[int]{Value: 2},
	Right: &tree.BinaryTreeNode[int]{Value: 3},
})
fmt.Println(slices.Collect(t.PreOrder())) // [1 2 3]
```

Both provide `PreOrder`, `PostOrder`, and `LevelOrder`. `LevelOrder` yields one
slice per level; `Height()` counts levels. [More examples](example_test.go).
