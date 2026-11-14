# DS

Generic data structures for Go, from everyday collections to spatial indexes.
Requires Go 1.27 or newer.

## Install

```sh
go get github.com/maxclav/ds
```

## Quick start

Import the package you need:

```go
package main

import (
	"fmt"

	"github.com/maxclav/ds/stack"
)

func main() {
	s := stack.NewArrayStack[string]()
	s.Push("first")
	s.Push("second")
	fmt.Println(s.Pop()) // second true
}
```

Use constructors to initialize structures. Many collections provide `All()`
iterators for use with `range`. `New...Func` constructors accept custom ordering
or hashing. Synchronize shared access and avoid changing a collection during iteration.

## Packages

| Package | What it provides |
| --- | --- |
| [cache](cache) | Bounded key/value stores with ten eviction policies |
| [container](container) | Shared interfaces and iterator formatting |
| [disjointset](disjointset) | Union-find for grouping connected elements |
| [filter](filter) | Bloom, counting Bloom, and cuckoo membership filters |
| [graph](graph) | Weighted directed graphs using lists or matrices |
| [heap](heap) | Five heaps for retrieving the smallest value |
| [intervaltree](intervaltree) | Find overlapping intervals or intervals containing a point |
| [kdtree](kdtree) | Nearest-neighbor and box queries in multiple dimensions |
| [linkedlist](linkedlist) | Singly linked, doubly linked, and circular lists |
| [maps](maps) | Hash, insertion-ordered, sorted, and persistent maps |
| [matrix](matrix) | Dense and sparse two-dimensional grids |
| [multimap](multimap) | Multiple values per key |
| [multiset](multiset) | Sets that count repeated values |
| [quadtree](quadtree) | Point queries within a fixed 2D area |
| [queue](queue) | FIFO queues, priority queues, deques, and ring buffers |
| [rangequery](rangequery) | Fenwick and segment trees for changing sequences |
| [rangeset](rangeset) | Track covered ranges, merging and splitting as needed |
| [rangetree](rangetree) | Rectangle queries over a fixed set of 2D points |
| [rtree](rtree) | Find rectangles intersecting a query window |
| [searchtree](searchtree) | Seven ordered search trees |
| [set](set) | Hash, insertion-ordered, sorted, and bit sets |
| [skiplist](skiplist) | A sorted map with rank and position queries |
| [stack](stack) | LIFO stacks, including min and max stacks |
| [suffixarray](suffixarray) | A guide to Go's built-in substring index |
| [textbuffer](textbuffer) | Gap buffers, piece tables, and ropes for editing text |
| [tree](tree) | Binary and N-ary trees with traversal iterators |
| [trie](trie) | String sets with prefix lookup |

Run tests with `go test ./...`. See [bench](bench) for benchmarks and
[LICENSE](LICENSE) for the license.
