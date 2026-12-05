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
| [concurrent](concurrent) | A sharded map, a blocking queue, and a locked cache, safe to share between goroutines |
| [container](container) | Shared interfaces and iterator formatting |
| [crdt](crdt) | Counters, a last-write-wins register, and an add-wins set that merge without coordination |
| [disjointset](disjointset) | Union-find for grouping connected elements |
| [dstest](dstest) | Contract tests for your own implementations, in the style of `testing/fstest` |
| [filter](filter) | Bloom, counting Bloom, and cuckoo membership filters |
| [geohash](geohash) | Geohash cells and a nearby-search index built on them |
| [graph](graph) | Weighted directed graphs using lists or matrices, with BFS, DFS, and topological sort |
| [hashring](hashring) | Consistent, rendezvous, and jump hashing for sharding |
| [heap](heap) | Five heaps for retrieving the smallest value |
| [intervaltree](intervaltree) | Find overlapping intervals or intervals containing a point |
| [kdtree](kdtree) | Nearest-neighbor and box queries in multiple dimensions |
| [linkedlist](linkedlist) | Singly linked, doubly linked, and circular lists |
| [maps](maps) | Hash, insertion-ordered, sorted, and persistent maps |
| [matrix](matrix) | Dense and sparse two-dimensional grids |
| [merkle](merkle) | RFC 9162 Merkle trees with inclusion and consistency proofs |
| [multimap](multimap) | Multiple values per key |
| [multiset](multiset) | Sets that count repeated values |
| [quadtree](quadtree) | Point queries within a fixed 2D area |
| [queue](queue) | FIFO queues, priority queues, deques, and ring buffers |
| [rangequery](rangequery) | Fenwick, segment, and persistent segment trees, and sparse tables for static data |
| [rangeset](rangeset) | Track covered ranges, merging and splitting as needed |
| [rangetree](rangetree) | Rectangle queries over a fixed set of 2D points |
| [rtree](rtree) | Find rectangles intersecting a query window |
| [searchtree](searchtree) | Seven ordered search trees |
| [sequence](sequence) | An indexed list with O(log n) insert, delete, and range reversal anywhere |
| [set](set) | Hash, insertion-ordered, sorted, and bit sets |
| [sketch](sketch) | Streaming summaries: distinct counts, frequencies, top-k, and quantiles |
| [skiplist](skiplist) | A sorted map with rank and position queries |
| [stack](stack) | LIFO stacks, including min and max stacks |
| [suffixarray](suffixarray) | Suffix and LCP arrays for substring queries |
| [textbuffer](textbuffer) | Gap buffers, piece tables, and ropes for editing text |
| [tree](tree) | Binary and N-ary trees with traversal iterators |
| [trie](trie) | String sets with prefix lookup |

Run tests with `go test ./...`. See [bench](bench) for benchmarks and
[LICENSE](LICENSE) for the license.
