package searchtree

import (
	"cmp"
	"fmt"
	"math"
	"math/rand/v2"
	"strconv"
	"testing"
)

// checkInvariants verifies the BST order on keys, the sizes and the
// max-heap order on priorities.
func (t *Treap[K, V]) checkInvariants() error {
	if err := checkBinaryTree(t.root, t.compare); err != nil {
		return err
	}
	var walk func(n *treapNode[K, V]) error
	walk = func(n *treapNode[K, V]) error {
		if n == nil {
			return nil
		}
		for _, c := range []*treapNode[K, V]{n.left, n.right} {
			if c != nil && c.priority > n.priority {
				return fmt.Errorf("node %v: child %v has a higher priority", n.key, c.key)
			}
		}
		if err := walk(n.left); err != nil {
			return err
		}
		return walk(n.right)
	}
	return walk(t.root)
}

func TestTreap(t *testing.T) {
	testSearchTree(t, func() SearchTree[int, string] { return NewTreap[int, string]() })
}

func TestTreapFunc(t *testing.T) {
	testReverseOrder(t, NewTreapFunc[int, string](func(a, b int) int { return cmp.Compare(b, a) }))
}

func TestTreapSplitMerge(t *testing.T) {
	tests := []struct {
		name        string
		keys        []int
		at          int
		less, other int // sizes of the two parts
	}{
		{"empty", nil, 5, 0, 0},
		{"below every key", []int{1, 2, 3}, 0, 0, 3},
		{"above every key", []int{1, 2, 3}, 9, 3, 0},
		{"on a key", []int{1, 2, 3, 4, 5}, 3, 2, 3},
		{"between keys", []int{10, 20, 30, 40}, 25, 2, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tree := NewTreap[int, string]()
			for _, k := range tt.keys {
				tree.Insert(k, strconv.Itoa(k))
			}
			less, other := tree.split(tree.root, tt.at)
			if less.count() != tt.less || other.count() != tt.other {
				t.Fatalf("split sizes = %d, %d, want %d, %d", less.count(), other.count(), tt.less, tt.other)
			}
			for _, part := range []*Treap[int, string]{{root: less, compare: tree.compare}, {root: other, compare: tree.compare}} {
				if err := part.checkInvariants(); err != nil {
					t.Fatal(err)
				}
			}
			if k, _, ok := maxNode(less); ok && k >= tt.at {
				t.Errorf("left part holds %d, not less than %d", k, tt.at)
			}
			if k, _, ok := minNode(other); ok && k < tt.at {
				t.Errorf("right part holds %d, less than %d", k, tt.at)
			}
			tree.root = merge(less, other)
			if err := tree.checkInvariants(); err != nil {
				t.Fatal(err)
			}
			mustEntries(t, tree, tt.keys)
		})
	}
}

func TestTreapExpectedHeight(t *testing.T) {
	// Sorted input does not hurt a treap: its shape depends only on the
	// random priorities. The expected height of a random BST is about
	// 4.3 ln n (close to 3 log2 n), so 4 log2 n leaves plenty of room.
	for _, n := range []int{100, 1000, 10000} {
		tree := NewTreap[int, string]()
		for k := range n {
			tree.Insert(k, "")
		}
		bound := int(4 * math.Log2(float64(n)))
		if h := height(tree.root); h > bound {
			t.Errorf("n = %d: height %d exceeds 4 log2(n) = %d", n, h, bound)
		}
	}
}

func TestTreapDifferential(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	runDifferential(t, NewTreap[int, string](), rng, 10000, 300)
}
