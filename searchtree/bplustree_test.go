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

// checkInvariants verifies the B+ tree properties: node fill (between
// ceil(m/2) and m children, between floor(m/2) and m-1 entries per leaf),
// every leaf at the same depth, each child's keys inside the range its
// separators give, values only in leaves, the subtree sizes, and a leaf
// chain linked both ways in key order.
func (t *BPlusTree[K, V]) checkInvariants() error {
	if t.root == nil {
		return nil
	}
	var leaves []*bplusNode[K, V]
	leafDepth := -1
	var walk func(x *bplusNode[K, V], depth int, lo, hi *K) (int, error)
	walk = func(x *bplusNode[K, V], depth int, lo, hi *K) (int, error) {
		for i, k := range x.keys {
			if (i > 0 && t.compare(x.keys[i-1], k) >= 0) || (lo != nil && t.compare(k, *lo) < 0) || (hi != nil && t.compare(k, *hi) >= 0) {
				return 0, fmt.Errorf("node %v: key %v out of range", x.keys, k)
			}
		}
		if x.leaf {
			n := len(x.keys)
			if n > t.order-1 || (x != t.root && n < t.order/2) || (x == t.root && n == 0) {
				return 0, fmt.Errorf("leaf %v: %d entries, want %d to %d", x.keys, n, t.order/2, t.order-1)
			}
			if len(x.values) != n || x.children != nil {
				return 0, fmt.Errorf("leaf %v: %d values, %d children", x.keys, len(x.values), len(x.children))
			}
			if leafDepth == -1 {
				leafDepth = depth
			}
			if depth != leafDepth {
				return 0, fmt.Errorf("leaf %v at depth %d, another at %d", x.keys, depth, leafDepth)
			}
			if x.size != n {
				return 0, fmt.Errorf("leaf %v: size %d, want %d", x.keys, x.size, n)
			}
			leaves = append(leaves, x)
			return n, nil
		}
		c := len(x.children)
		if c > t.order || (x != t.root && c < (t.order+1)/2) || c < 2 {
			return 0, fmt.Errorf("node %v: %d children, want %d to %d", x.keys, c, (t.order+1)/2, t.order)
		}
		if len(x.keys) != c-1 || x.values != nil {
			return 0, fmt.Errorf("node %v: %d keys and %d values for %d children", x.keys, len(x.keys), len(x.values), c)
		}
		if x.prev != nil || x.next != nil {
			return 0, fmt.Errorf("internal node %v is linked like a leaf", x.keys)
		}
		size := 0
		for i, child := range x.children {
			cl, ch := lo, hi
			if i > 0 {
				cl = &x.keys[i-1]
			}
			if i < len(x.keys) {
				ch = &x.keys[i]
			}
			s, err := walk(child, depth+1, cl, ch)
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
	if _, err := walk(t.root, 0, nil, nil); err != nil {
		return err
	}
	for i, x := range leaves {
		var prev, next *bplusNode[K, V]
		if i > 0 {
			prev = leaves[i-1]
		}
		if i+1 < len(leaves) {
			next = leaves[i+1]
		}
		if x.prev != prev || x.next != next {
			return fmt.Errorf("leaf %v: broken leaf chain", x.keys)
		}
	}
	if len(leaves) == 0 {
		return errors.New("no leaves")
	}
	return nil
}

func TestBPlusTree(t *testing.T) {
	for _, order := range []int{3, 4, 5, 8} {
		t.Run(fmt.Sprintf("m=%d", order), func(t *testing.T) {
			testSearchTree(t, func() SearchTree[int, string] { return NewBPlusTree[int, string](order) })
		})
	}
}

func TestBPlusTreeFunc(t *testing.T) {
	testReverseOrder(t, NewBPlusTreeFunc[int, string](3, func(a, b int) int { return cmp.Compare(b, a) }))
}

func TestBPlusTreeInvalidOrder(t *testing.T) {
	for _, order := range []int{math.MinInt, -1, 0, 1, 2} {
		mustPanic(t, fmt.Sprintf("NewBPlusTree(%d)", order), func() { NewBPlusTree[int, string](order) })
		mustPanic(t, fmt.Sprintf("NewBPlusTreeFunc(%d)", order), func() { NewBPlusTreeFunc[int, string](order, cmp.Compare[int]) })
	}
}

func TestBPlusTreeShape(t *testing.T) {
	// Order 3: leaves hold 1 or 2 entries, internal nodes 2 or 3 children.
	tests := []struct {
		name     string
		keys     []int
		del      []int
		wantRoot []int // separators in the root (entries when it is a leaf)
		leaves   [][]int
	}{
		{"one leaf", []int{2, 1}, nil, []int{1, 2}, [][]int{{1, 2}}},
		{"leaf split copies the separator up", []int{1, 2, 3}, nil, []int{2}, [][]int{{1}, {2, 3}}},
		{"internal split moves the separator up", []int{1, 2, 3, 4, 5}, nil, []int{3}, [][]int{{1}, {2}, {3}, {4, 5}}},
		{"borrow from the right leaf", []int{1, 2, 3}, []int{1}, []int{3}, [][]int{{2}, {3}}},
		{"merge leaves shrinks the tree", []int{1, 2, 3}, []int{3, 2}, []int{1}, [][]int{{1}}},
		{"separators may outlive their key", []int{1, 2, 3, 4}, []int{3}, []int{2, 3}, [][]int{{1}, {2}, {4}}},
		{"borrow from the left leaf", []int{1, 2, 3, 4, 0}, []int{2}, []int{1, 3}, [][]int{{0}, {1}, {3, 4}}},
		{"merge internal nodes", []int{1, 2, 3, 4, 5}, []int{1}, []int{3, 4}, [][]int{{2}, {3}, {4, 5}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tree := NewBPlusTree[int, string](3)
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
			var leaves [][]int
			for x := tree.first(); x != nil; x = x.next {
				leaves = append(leaves, x.keys)
			}
			if fmt.Sprint(leaves) != fmt.Sprint(tt.leaves) {
				t.Errorf("leaves = %v, want %v", leaves, tt.leaves)
			}
		})
	}
}

func TestBPlusTreeDifferential(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	for _, order := range []int{3, 4, 7} {
		runDifferential(t, NewBPlusTree[int, string](order), rng, 10000, 300)
	}
}
