# Search Tree

Ordered key/value stores with `Insert`, `Search`, and `Delete`.
Inserting an existing key replaces its value.

- `BST`: a simple, unbalanced binary search tree.
- `AVLTree`: keeps subtree heights closely balanced.
- `RedBlackTree`: stays balanced using red/black links and rotations.
- `SplayTree`: moves accessed keys toward the root.
- `Treap`: uses random priorities to balance a search tree.
- `BTree`: stores several keys per node, with a configurable degree.
- `BPlusTree`: keeps values in linked leaves for sorted scans.

```go
import (
	"fmt"

	"github.com/maxclav/ds/searchtree"
)

scores := searchtree.NewAVLTree[int, string]()
scores.Insert(20, "bob")
scores.Insert(10, "alice")
fmt.Println(scores.Search(20)) // bob true
fmt.Println(scores.Min())      // 10 alice true
```

All variants iterate in key order and support `Min`, `Max`, `Floor`, `Ceiling`,
`Rank`, and `Select`. [More examples](example_test.go).
