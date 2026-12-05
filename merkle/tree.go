package merkle

import (
	"fmt"
	"math/bits"
)

// Tree is a Merkle tree (Merkle 1987) over an ordered list of leaves, shaped
// and hashed as in RFC 9162 section 2.1: leaves hash as SHA-256(0x00 || data),
// interior nodes as SHA-256(0x01 || left || right), and a tree of n > 1
// leaves puts the largest power of two smaller than n in its left subtree.
// An odd leaf count needs no padding and no duplicated node, so two
// different leaf lists share a root only through a hash collision.
//
// The tree stores the hash of every node, level by level: level 0 holds the
// leaf hashes, and node i of level h is the hash of nodes 2i and 2i+1 of
// level h-1, or a copy of node 2i when it is the last node of an odd-length
// level. Copying an unpaired node up builds exactly the RFC shape: node i of
// level h covers the leaves from i*2^h to min((i+1)*2^h, n) - 1. The tree
// keeps only hashes, never the leaf data.
//
// The zero value is an empty tree, ready to use.
//
// ponytail: every level is stored, about 2n hashes (64 MB for a million
// leaves), and Append rehashes the right edge. A log that needs only its
// current root keeps the O(log n) stack of RFC 9162 section 2.1.2 instead; a
// server short on memory stores the upper levels and rehashes lower subtrees
// when a proof needs them.
type Tree struct {
	levels [][][32]byte // levels[0] holds the leaf hashes, the last level the root
}

// NewTree returns a tree over the given leaves, in order. It hashes each leaf
// once and each interior node once: O(n) hashes for n leaves, plus the time
// to read the data.
func NewTree(leaves ...[]byte) *Tree {
	t := &Tree{}
	if len(leaves) == 0 {
		return t
	}
	level := make([][32]byte, len(leaves))
	for i, data := range leaves {
		level[i] = leafHash(data)
	}
	t.levels = append(t.levels, level)
	for len(level) > 1 {
		next := make([][32]byte, (len(level)+1)/2)
		for i := range next {
			next[i] = parent(level, i)
		}
		t.levels = append(t.levels, next)
		level = next
	}
	return t
}

// parent returns node i of the level above lower: the hash of its two
// children, or its lone child itself when that child ends an odd-length level.
func parent(lower [][32]byte, i int) [32]byte {
	if 2*i+1 == len(lower) {
		return lower[2*i]
	}
	return nodeHash(lower[2*i], lower[2*i+1])
}

// Append adds data as the last leaf and updates the nodes on its path to the
// root, so Root stays current as leaves stream in. Each level up is a copy
// when the path node is a left child and a hash when it is a right child,
// so Append costs one node hash per 1 bit of Len(): O(log n), plus amortized
// O(log n) slice growth.
func (t *Tree) Append(data []byte) {
	if len(t.levels) == 0 {
		t.levels = [][][32]byte{nil}
	}
	t.levels[0] = append(t.levels[0], leafHash(data))
	i := len(t.levels[0]) - 1
	for h := 1; len(t.levels[h-1]) > 1; h++ {
		if h == len(t.levels) {
			t.levels = append(t.levels, nil) // the old root got a neighbor: grow a level
		}
		i /= 2
		node := parent(t.levels[h-1], i)
		if i == len(t.levels[h]) {
			t.levels[h] = append(t.levels[h], node)
		} else {
			t.levels[h][i] = node // the last node of the level, recomputed
		}
	}
}

// Len returns the number of leaves. Len runs in O(1).
func (t *Tree) Len() int {
	if len(t.levels) == 0 {
		return 0
	}
	return len(t.levels[0])
}

// Root returns the Merkle Tree Hash of the leaves, MTH in RFC 9162: the
// SHA-256 hash of the empty string for an empty tree. Root runs in O(1).
func (t *Tree) Root() [32]byte {
	if len(t.levels) == 0 {
		return emptyRoot
	}
	return t.levels[len(t.levels)-1][0]
}

// String returns the size and root of the tree, like
// Tree{len: 0, root: e3b0c442...b855} with all 64 hex digits of the root.
// String runs in O(1).
func (t *Tree) String() string {
	return fmt.Sprintf("Tree{len: %d, root: %x}", t.Len(), t.Root())
}

// InclusionProof returns the inclusion proof (audit path) of the leaf at
// index: the sibling hashes on its path to the root, deepest first, as
// PATH in RFC 9162 section 2.1.3.1. A node that ends an odd-length level has
// no sibling there, so the proof has at most ceil(log2 n) hashes. Check it
// with VerifyInclusion. It panics if index is not in [0, Len()).
// InclusionProof runs in O(log n).
func (t *Tree) InclusionProof(index int) [][32]byte {
	if index < 0 || index >= t.Len() {
		panic("merkle: index out of range")
	}
	proof := make([][32]byte, 0, len(t.levels)-1)
	for h := 0; h < len(t.levels)-1; h++ {
		if sibling := index ^ 1; sibling < len(t.levels[h]) {
			proof = append(proof, t.levels[h][sibling])
		}
		index /= 2
	}
	return proof
}

// ConsistencyProof returns the consistency proof that this tree extends its
// own first oldSize leaves, PROOF in RFC 9162 section 2.1.4.1: at most
// ceil(log2 n) + 1 subtree hashes from which a verifier holding the old root
// rebuilds both roots. The proof is empty when oldSize is 0 or Len(). Check
// it with VerifyConsistency. It panics if oldSize is not in [0, Len()].
// ConsistencyProof runs in O(log n).
func (t *Tree) ConsistencyProof(oldSize int) [][32]byte {
	n := t.Len()
	if oldSize < 0 || oldSize > n {
		panic("merkle: old size out of range")
	}
	if oldSize == 0 || oldSize == n {
		return nil
	}
	return t.subproof(oldSize, 0, n, true)
}

// subproof is SUBPROOF(m, D[lo:hi], complete) of RFC 9162 section 2.1.4.1,
// with m counted from lo. complete reports whether D[lo:lo+m] is still the
// whole old tree, whose root the verifier already holds.
func (t *Tree) subproof(m, lo, hi int, complete bool) [][32]byte {
	if m == hi-lo {
		if complete {
			return nil
		}
		return [][32]byte{t.subtree(lo, hi)}
	}
	k := split(hi - lo)
	if m <= k {
		// The old leaves all sit in the left subtree; the right one is new.
		return append(t.subproof(m, lo, lo+k, complete), t.subtree(lo+k, hi))
	}
	// The left subtree is in both trees; the old tree ends in the right one.
	return append(t.subproof(m-k, lo+k, hi, false), t.subtree(lo, lo+k))
}

// subtree returns MTH(D[lo:hi]) for a subtree of the RFC tree. Every such
// subtree starts at a multiple of 2^h, where h = ceil(log2(hi-lo)), so it is
// stored as node lo>>h of level h. subtree runs in O(1).
func (t *Tree) subtree(lo, hi int) [32]byte {
	h := bits.Len(uint(hi - lo - 1))
	return t.levels[h][lo>>h]
}

// Diff returns, in increasing order, the indexes of the leaves whose hashes
// differ between a and b, as two replicas do in anti-entropy repair. It
// compares the roots and descends only into children whose hashes differ,
// so d differing leaves cost O(d log n) hash comparisons. It panics if the
// trees have different sizes, since only trees of the same shape line up.
func Diff(a, b *Tree) []int {
	if a.Len() != b.Len() {
		panic("merkle: Diff of trees with different sizes")
	}
	if a.Len() == 0 {
		return nil
	}
	return diff(a, b, len(a.levels)-1, 0, nil)
}

// diff appends to out the differing leaves under node i of level h.
func diff(a, b *Tree, h, i int, out []int) []int {
	if a.levels[h][i] == b.levels[h][i] {
		return out // equal hashes: the whole subtree is equal
	}
	if h == 0 {
		return append(out, i)
	}
	for child := 2 * i; child <= 2*i+1 && child < len(a.levels[h-1]); child++ {
		out = diff(a, b, h-1, child, out)
	}
	return out
}
