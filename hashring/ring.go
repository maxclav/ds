package hashring

import (
	"cmp"
	"fmt"
	"iter"
	"slices"
	"strings"

	"github.com/maxclav/ds/container"
)

var _ container.Collection[string] = (*Ring)(nil)

// Ring is a consistent hash ring (Karger et al. 1997). Each node is hashed to
// replicas points (its virtual nodes) on a circle of 2^64 positions, and a
// key belongs to the node of the first point at or after the key's hash,
// wrapping around past the last point. A new node takes over only the keys
// just before its points, about 1/(n+1) of all keys when joining n nodes, and
// a removed node hands only its own keys to the nodes after its points: no
// other key moves.
//
// More points per node spread the load more evenly: a node's share of the
// keys deviates from the mean by about 1/sqrt(replicas) of it (10% for 100
// replicas, 3% for 1000), at the cost of replicas points per node in memory
// and in every Add. Rendezvous balances evenly with no virtual nodes but
// looks up in O(n).
//
// The points are kept in a slice sorted by hash, so Get is a binary search.
// Two points at the same position are ordered by node name, so the smaller
// name owns that position whatever order the nodes were added in.
//
// The zero value is an empty ring with no replica count, on which Add
// panics: create one with NewRing.
type Ring struct {
	replicas int
	nodes    []string // node names, sorted
	points   []point  // sorted by hash, then node
}

// point is one of a node's virtual nodes on the ring.
type point struct {
	hash uint64
	node string
}

// comparePoints orders points by hash, then by node name.
func comparePoints(a, b point) int {
	return cmp.Or(cmp.Compare(a.hash, b.hash), strings.Compare(a.node, b.node))
}

// NewRing returns a ring that places replicas points per node, holding
// nodes. It panics if replicas < 1. NewRing runs in O(p log p) for
// p = replicas * len(nodes) points.
func NewRing(replicas int, nodes ...string) *Ring {
	if replicas < 1 {
		panic("hashring: replicas must be at least 1")
	}
	r := &Ring{replicas: replicas}
	r.Add(nodes...)
	return r
}

// Add adds each of nodes that is not on the ring yet, with its replicas
// points. It panics on a Ring not created with NewRing. Add re-sorts every
// point: it runs in O(p log p + k n) for k nodes added and p points and n
// nodes after, so add many nodes in one call rather than one per call.
// ponytail: full re-sort per call; sort only the new points and merge them
// in O(p) if rings of many points change often.
func (r *Ring) Add(nodes ...string) {
	if r.replicas < 1 {
		panic("hashring: Ring must be created with NewRing")
	}
	added := false
	for _, node := range nodes {
		i, found := slices.BinarySearch(r.nodes, node)
		if found {
			continue
		}
		r.nodes = slices.Insert(r.nodes, i, node)
		for j := range r.replicas {
			r.points = append(r.points, point{pointHash(node, j), node})
		}
		added = true
	}
	if added {
		slices.SortFunc(r.points, comparePoints)
	}
}

// Remove removes node and its points, and reports whether it was on the
// ring. Remove runs in O(p) for p points.
func (r *Ring) Remove(node string) bool {
	i, found := slices.BinarySearch(r.nodes, node)
	if !found {
		return false
	}
	r.nodes = slices.Delete(r.nodes, i, i+1)
	r.points = slices.DeleteFunc(r.points, func(p point) bool { return p.node == node })
	return true
}

// Get returns the node that owns key, or false if the ring is empty. Get
// runs in O(log p) for p points.
func (r *Ring) Get(key string) (node string, ok bool) {
	return r.get(hash(key))
}

// get returns the node of the first point at or after position h.
func (r *Ring) get(h uint64) (string, bool) {
	if len(r.points) == 0 {
		return "", false
	}
	return r.points[r.successor(h)].node, true
}

// successor returns the index of the first point at or after position h,
// wrapping around to 0 past the last point.
func (r *Ring) successor(h uint64) int {
	i, _ := slices.BinarySearchFunc(r.points, h, func(p point, h uint64) int {
		return cmp.Compare(p.hash, h)
	})
	if i == len(r.points) {
		return 0
	}
	return i
}

// GetN returns the first n distinct nodes met walking clockwise from key,
// owner first, or every node if the ring holds fewer than n: the usual
// choice of replicas for key. Removing a node only drops it from each list
// and appends the next node. It panics if n < 0. GetN runs in O(log p + w n)
// for p points, where w <= p is the number of points walked to meet n nodes.
func (r *Ring) GetN(key string, n int) []string {
	return r.getN(hash(key), n)
}

// getN is GetN for the key at position h.
func (r *Ring) getN(h uint64, n int) []string {
	if n < 0 {
		panic(fmt.Sprintf("hashring: negative node count %d", n))
	}
	n = min(n, len(r.nodes))
	if n == 0 {
		return nil
	}
	nodes := make([]string, 0, n)
	start := r.successor(h)
	for i := range r.points {
		node := r.points[(start+i)%len(r.points)].node
		if !slices.Contains(nodes, node) {
			nodes = append(nodes, node)
			if len(nodes) == n {
				break
			}
		}
	}
	return nodes
}

// Len returns the number of nodes. Len runs in O(1).
func (r *Ring) Len() int {
	return len(r.nodes)
}

// Clear removes every node, keeping the replica count. Clear runs in O(1).
func (r *Ring) Clear() {
	r.nodes, r.points = nil, nil
}

// All returns an iterator over the node names in increasing order. A full
// iteration runs in O(n).
func (r *Ring) All() iter.Seq[string] {
	return func(yield func(string) bool) {
		for _, node := range r.nodes {
			if !yield(node) {
				return
			}
		}
	}
}

// String formats the node names in increasing order, like [a b c]. String
// runs in O(n) plus the length of the names.
func (r *Ring) String() string {
	return container.String(r.All())
}
