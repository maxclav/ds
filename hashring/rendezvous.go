package hashring

import (
	"cmp"
	"fmt"
	"iter"
	"slices"
	"strings"

	"github.com/maxclav/ds/container"
)

var _ container.Collection[string] = (*Rendezvous)(nil)

// Rendezvous is highest random weight hashing (Thaler and Ravishankar 1998),
// also called rendezvous hashing: every node gives each key a pseudo-random
// weight, and the key belongs to the node with the highest. A new node takes
// only the keys it now outweighs, about 1/(n+1) of them when joining n nodes,
// and a removed node hands each of its keys to that key's runner-up: no other
// key moves. GetN returns the nodes by decreasing weight, a replica list from
// which removing a node only drops that node.
//
// It balances keys evenly with no virtual nodes and no memory beyond the
// node names, but Get weighs every node, in O(n) against a binary search for
// a Ring: it suits up to a few hundred nodes.
//
// The weight of a node for a key is fmix64(hash(node) xor hash(key)), and
// equal weights go to the node with the smaller name.
//
// The zero value is an empty Rendezvous ready to use.
type Rendezvous struct {
	nodes []rendezvousNode // sorted by name
}

// rendezvousNode is a node name with its hash, computed once.
type rendezvousNode struct {
	name string
	hash uint64
}

// NewRendezvous returns a Rendezvous holding nodes. NewRendezvous runs in
// O(k^2) for k nodes.
func NewRendezvous(nodes ...string) *Rendezvous {
	r := new(Rendezvous)
	r.Add(nodes...)
	return r
}

// find returns the index of node in r.nodes, or where it would be inserted,
// and whether it is there.
func (r *Rendezvous) find(node string) (int, bool) {
	return slices.BinarySearchFunc(r.nodes, node, func(n rendezvousNode, node string) int {
		return strings.Compare(n.name, node)
	})
}

// Add adds each of nodes that is not present yet. Add runs in O(k n) for k
// nodes added and n nodes after.
func (r *Rendezvous) Add(nodes ...string) {
	for _, node := range nodes {
		if i, found := r.find(node); !found {
			r.nodes = slices.Insert(r.nodes, i, rendezvousNode{node, hash(node)})
		}
	}
}

// Remove removes node and reports whether it was present. Remove runs in
// O(n).
func (r *Rendezvous) Remove(node string) bool {
	i, found := r.find(node)
	if !found {
		return false
	}
	r.nodes = slices.Delete(r.nodes, i, i+1)
	return true
}

// Get returns the node that owns key, or false if there are no nodes. Get
// runs in O(n).
func (r *Rendezvous) Get(key string) (node string, ok bool) {
	return r.get(hash(key))
}

// get is Get for the key that hashes to h.
func (r *Rendezvous) get(h uint64) (string, bool) {
	if len(r.nodes) == 0 {
		return "", false
	}
	best, bestWeight := 0, weight(r.nodes[0].hash, h)
	for i := 1; i < len(r.nodes); i++ {
		// Strictly greater: on equal weights the earlier, smaller name stays.
		if w := weight(r.nodes[i].hash, h); w > bestWeight {
			best, bestWeight = i, w
		}
	}
	return r.nodes[best].name, true
}

// GetN returns the n nodes with the highest weights for key, owner first, or
// every node if there are fewer than n: the usual choice of replicas for
// key. It panics if n < 0. GetN runs in O(m log m) for m nodes.
func (r *Rendezvous) GetN(key string, n int) []string {
	return r.getN(hash(key), n)
}

// getN is GetN for the key that hashes to h.
func (r *Rendezvous) getN(h uint64, n int) []string {
	if n < 0 {
		panic(fmt.Sprintf("hashring: negative node count %d", n))
	}
	n = min(n, len(r.nodes))
	if n == 0 {
		return nil
	}
	type weighted struct {
		weight uint64
		name   string
	}
	ranked := make([]weighted, len(r.nodes))
	for i, node := range r.nodes {
		ranked[i] = weighted{weight(node.hash, h), node.name}
	}
	// ponytail: sorts every node; select the top n with a heap if n is
	// small next to thousands of nodes.
	slices.SortFunc(ranked, func(a, b weighted) int {
		return cmp.Or(cmp.Compare(b.weight, a.weight), strings.Compare(a.name, b.name))
	})
	nodes := make([]string, n)
	for i := range nodes {
		nodes[i] = ranked[i].name
	}
	return nodes
}

// Len returns the number of nodes. Len runs in O(1).
func (r *Rendezvous) Len() int {
	return len(r.nodes)
}

// Clear removes every node. Clear runs in O(1).
func (r *Rendezvous) Clear() {
	r.nodes = nil
}

// All returns an iterator over the node names in increasing order. A full
// iteration runs in O(n).
func (r *Rendezvous) All() iter.Seq[string] {
	return func(yield func(string) bool) {
		for _, node := range r.nodes {
			if !yield(node.name) {
				return
			}
		}
	}
}

// String formats the node names in increasing order, like [a b c]. String
// runs in O(n) plus the length of the names.
func (r *Rendezvous) String() string {
	return container.String(r.All())
}
