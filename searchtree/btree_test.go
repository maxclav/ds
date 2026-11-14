package searchtree

import (
	"cmp"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"strconv"
	"testing"
)

// checkInvariants verifies the CLRS B-tree properties: key counts between
// t-1 and 2t-1 (at least 1 in the root), k+1 children for k keys, every
// leaf at the same depth, keys sorted within the bounds set by the parent,
// and the stored subtree sizes.
func (t *BTree[K, V]) checkInvariants() error {
	if t.root == nil {
		return nil
	}
	if len(t.root.keys) == 0 {
		return errors.New("empty root")
	}
	leafDepth := -1
	var walk func(x *btreeNode[K, V], depth int, lo, hi *K) (int, error)
	walk = func(x *btreeNode[K, V], depth int, lo, hi *K) (int, error) {
		n := len(x.keys)
		if n > 2*t.degree-1 || (x != t.root && n < t.degree-1) {
			return 0, fmt.Errorf("node %v: %d keys, want %d to %d", x.keys, n, t.degree-1, 2*t.degree-1)
		}
		if len(x.values) != n {
			return 0, fmt.Errorf("node %v: %d values for %d keys", x.keys, len(x.values), n)
		}
		for i, k := range x.keys {
			if (i > 0 && t.compare(x.keys[i-1], k) >= 0) || (lo != nil && t.compare(*lo, k) >= 0) || (hi != nil && t.compare(k, *hi) >= 0) {
				return 0, fmt.Errorf("node %v: key %v out of order", x.keys, k)
			}
		}
		if x.leaf() {
			if leafDepth == -1 {
				leafDepth = depth
			}
			if depth != leafDepth {
				return 0, fmt.Errorf("leaf %v at depth %d, another at %d", x.keys, depth, leafDepth)
			}
			if x.size != n {
				return 0, fmt.Errorf("leaf %v: size %d, want %d", x.keys, x.size, n)
			}
			return n, nil
		}
		if len(x.children) != n+1 {
			return 0, fmt.Errorf("node %v: %d children, want %d", x.keys, len(x.children), n+1)
		}
		size := n
		for i, c := range x.children {
			cl, ch := lo, hi
			if i > 0 {
				cl = &x.keys[i-1]
			}
			if i < n {
				ch = &x.keys[i]
			}
			s, err := walk(c, depth+1, cl, ch)
			if err != nil {
				return 0, err
			}
			size += s
		}
		if x.size != size {
			return 0, fmt.Errorf("node %v: size %d, want %d", x.keys, x.size, size)
		}
		return size, nil
	}
	_, err := walk(t.root, 0, nil, nil)
	return err
}

func TestBTree(t *testing.T) {
	for _, degree := range []int{2, 3, 4, 7} {
		t.Run(fmt.Sprintf("t=%d", degree), func(t *testing.T) {
			testSearchTree(t, func() SearchTree[int, string] { return NewBTree[int, string](degree) })
		})
	}
}

func TestBTreeFunc(t *testing.T) {
	testReverseOrder(t, NewBTreeFunc[int, string](2, func(a, b int) int { return cmp.Compare(b, a) }))
}

func TestBTreeInvalidDegree(t *testing.T) {
	for _, degree := range []int{math.MinInt, -1, 0, 1} {
		mustPanic(t, fmt.Sprintf("NewBTree(%d)", degree), func() { NewBTree[int, string](degree) })
		mustPanic(t, fmt.Sprintf("NewBTreeFunc(%d)", degree), func() { NewBTreeFunc[int, string](degree, cmp.Compare[int]) })
	}
}

func TestBTreeShape(t *testing.T) {
	// Proactive splitting on degree 2 (a 2-3-4 tree).
	tests := []struct {
		name     string
		keys     []int
		del      []int
		wantRoot []int
		height   int
	}{
		{"one leaf", []int{1, 2, 3}, nil, []int{1, 2, 3}, 1},
		{"full root splits on the next insert", []int{1, 2, 3, 4}, nil, []int{2}, 2},
		{"two levels", []int{1, 2, 3, 4, 5, 6, 7}, nil, []int{2, 4}, 2},
		{"insert the median of a full child", []int{1, 3, 5, 2, 4}, nil, []int{3}, 2},
		// Root [2 4] over leaves [1] [3] [5 6 7], plus [0] in the first
		// leaf for case 2a.
		{"case 1 deletes from a leaf", []int{1, 2, 3, 4, 5, 6, 7}, []int{7}, []int{2, 4}, 2},
		{"case 2a takes the predecessor", []int{1, 2, 3, 4, 5, 6, 7, 0}, []int{2}, []int{1, 4}, 2},
		{"case 2b takes the successor", []int{1, 2, 3, 4, 5, 6, 7}, []int{4}, []int{2, 5}, 2},
		{"case 2c merges both children", []int{1, 2, 3, 4, 5, 6, 7}, []int{2}, []int{4}, 2},
		{"case 3a borrows from a sibling", []int{1, 2, 3, 4, 5, 6, 7}, []int{3}, []int{2, 5}, 2},
		{"case 3b merges with a sibling", []int{1, 2, 3, 4, 5, 6, 7}, []int{1}, []int{4}, 2},
		{"merging under the root shrinks the tree", []int{1, 2, 3, 4}, []int{4, 1}, []int{2, 3}, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tree := NewBTree[int, string](2)
			for _, k := range tt.keys {
				tree.Insert(k, strconv.Itoa(k))
			}
			for _, k := range tt.del {
				if !tree.Delete(k) {
					t.Fatalf("Delete(%d) = false", k)
				}
			}
			if err := tree.checkInvariants(); err != nil {
				t.Fatal(err)
			}
			if got := fmt.Sprint(tree.root.keys); got != fmt.Sprint(tt.wantRoot) {
				t.Errorf("root keys = %s, want %v", got, tt.wantRoot)
			}
			h := 0
			for x := tree.root; x != nil; x = x.children[0] {
				h++
				if x.leaf() {
					break
				}
			}
			if h != tt.height {
				t.Errorf("height = %d, want %d", h, tt.height)
			}
		})
	}
}

func TestBTreeHeightBound(t *testing.T) {
	// CLRS theorem 18.1: h <= log_t((n+1)/2), counting edges.
	for _, degree := range []int{2, 3, 10} {
		tree := NewBTree[int, string](degree)
		const n = 5000
		for k := range n {
			tree.Insert(k, "")
		}
		edges := 0
		for x := tree.root; !x.leaf(); x = x.children[0] {
			edges++
		}
		bound := math.Log((n+1)/2.0) / math.Log(float64(degree))
		if float64(edges) > bound {
			t.Errorf("t = %d: height %d exceeds log_t((n+1)/2) = %.2f", degree, edges, bound)
		}
	}
}

func TestBTreeDifferential(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	for _, degree := range []int{2, 3, 5} {
		runDifferential(t, NewBTree[int, string](degree), rng, 10000, 300)
	}
}
