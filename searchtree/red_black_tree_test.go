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

// checkInvariants verifies that the root is black, that red links lean left
// and never come two in a row, that every path has the same number of black
// links, the BST order and the sizes.
func (t *RedBlackTree[K, V]) checkInvariants() error {
	if t.root.isRed() {
		return errors.New("red root")
	}
	if err := checkBinaryTree(t.root, t.compare); err != nil {
		return err
	}
	var walk func(n *rbNode[K, V]) (int, error)
	walk = func(n *rbNode[K, V]) (int, error) {
		if n == nil {
			return 0, nil
		}
		if n.right.isRed() {
			return 0, fmt.Errorf("node %v: right-leaning red link", n.key)
		}
		if n.red && n.left.isRed() {
			return 0, fmt.Errorf("node %v: two red links in a row", n.key)
		}
		lb, err := walk(n.left)
		if err != nil {
			return 0, err
		}
		rb, err := walk(n.right)
		if err != nil {
			return 0, err
		}
		if lb != rb {
			return 0, fmt.Errorf("node %v: black heights %d and %d", n.key, lb, rb)
		}
		if !n.red {
			lb++
		}
		return lb, nil
	}
	_, err := walk(t.root)
	return err
}

func TestRedBlackTree(t *testing.T) {
	testSearchTree(t, func() SearchTree[int, string] { return NewRedBlackTree[int, string]() })
}

func TestRedBlackTreeFunc(t *testing.T) {
	testReverseOrder(t, NewRedBlackTreeFunc[int, string](func(a, b int) int { return cmp.Compare(b, a) }))
}

func TestRedBlackTreeShape(t *testing.T) {
	// In a left-leaning red-black tree, a 3-node is a black node with a red
	// left child.
	tests := []struct {
		name     string
		keys     []int
		wantRoot int
		redLeft  bool // whether the root's left child is red
	}{
		{"one key", []int{1}, 1, false},
		{"3-node", []int{1, 2}, 2, true},
		{"3-node, insert order reversed", []int{2, 1}, 2, true},
		{"split 4-node", []int{1, 2, 3}, 2, false},
		{"split 4-node, middle first", []int{2, 3, 1}, 2, false},
		{"root becomes a 3-node", []int{1, 2, 3, 4, 5}, 4, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tree := NewRedBlackTree[int, string]()
			for _, k := range tt.keys {
				tree.Insert(k, strconv.Itoa(k))
			}
			if err := tree.checkInvariants(); err != nil {
				t.Fatal(err)
			}
			if tree.root.key != tt.wantRoot {
				t.Errorf("root = %d, want %d", tree.root.key, tt.wantRoot)
			}
			if got := tree.root.left.isRed(); got != tt.redLeft {
				t.Errorf("root.left red = %v, want %v", got, tt.redLeft)
			}
		})
	}
}

func TestRedBlackTreeHeightBound(t *testing.T) {
	for _, n := range []int{1, 2, 10, 100, 1000, 5000} {
		tree := NewRedBlackTree[int, string]()
		for k := range n {
			tree.Insert(k, "")
		}
		bound := int(2 * math.Log2(float64(n)+1))
		if h := height(tree.root); h > bound {
			t.Errorf("n = %d: height %d exceeds 2 log2(n+1) = %d", n, h, bound)
		}
	}
}

func TestRedBlackTreeDifferential(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	runDifferential(t, NewRedBlackTree[int, string](), rng, 10000, 300)
}
