package searchtree

import (
	"cmp"
	"fmt"
	"math"
	"math/rand/v2"
	"strconv"
	"testing"
)

// checkInvariants verifies the BST order, the sizes, the stored heights and
// the AVL balance condition.
func (t *AVLTree[K, V]) checkInvariants() error {
	if err := checkBinaryTree(t.root, t.compare); err != nil {
		return err
	}
	var walk func(n *avlNode[K, V]) (int, error)
	walk = func(n *avlNode[K, V]) (int, error) {
		if n == nil {
			return 0, nil
		}
		lh, err := walk(n.left)
		if err != nil {
			return 0, err
		}
		rh, err := walk(n.right)
		if err != nil {
			return 0, err
		}
		if lh-rh > 1 || rh-lh > 1 {
			return 0, fmt.Errorf("node %v: subtree heights %d and %d", n.key, lh, rh)
		}
		if h := 1 + max(lh, rh); n.height != h {
			return 0, fmt.Errorf("node %v: height %d, want %d", n.key, n.height, h)
		}
		return n.height, nil
	}
	_, err := walk(t.root)
	return err
}

func TestAVLTree(t *testing.T) {
	testSearchTree(t, func() SearchTree[int, string] { return NewAVLTree[int, string]() })
}

func TestAVLTreeFunc(t *testing.T) {
	testReverseOrder(t, NewAVLTreeFunc[int, string](func(a, b int) int { return cmp.Compare(b, a) }))
}

func TestAVLTreeRotations(t *testing.T) {
	// Each sequence triggers one rotation case; the middle key ends up at
	// the root with the others as its children.
	tests := []struct {
		name     string
		insert   []int
		del      []int
		wantRoot int
	}{
		{"left-left on insert", []int{3, 2, 1}, nil, 2},
		{"right-right on insert", []int{1, 2, 3}, nil, 2},
		{"left-right on insert", []int{3, 1, 2}, nil, 2},
		{"right-left on insert", []int{1, 3, 2}, nil, 2},
		{"right-right on delete", []int{2, 1, 3, 4}, []int{1}, 3},
		{"left-left on delete", []int{3, 2, 4, 1}, []int{4}, 2},
		{"right-left on delete", []int{2, 1, 4, 3}, []int{1}, 3},
		{"left-right on delete", []int{3, 1, 4, 2}, []int{4}, 2},
		{"single rotation when the child is balanced", []int{2, 1, 4, 3, 5}, []int{1}, 4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tree := NewAVLTree[int, string]()
			for _, k := range tt.insert {
				tree.Insert(k, strconv.Itoa(k))
			}
			for _, k := range tt.del {
				tree.Delete(k)
			}
			if err := tree.checkInvariants(); err != nil {
				t.Fatal(err)
			}
			if tree.root.key != tt.wantRoot {
				t.Errorf("root = %d, want %d (tree %v)", tree.root.key, tt.wantRoot, tree)
			}
		})
	}
}

func TestAVLTreeHeightBound(t *testing.T) {
	for _, n := range []int{1, 2, 10, 100, 1000, 5000} {
		tree := NewAVLTree[int, string]()
		for k := range n {
			tree.Insert(k, "")
		}
		bound := int(1.4405 * math.Log2(float64(n)+2))
		if h := tree.root.height; h > bound {
			t.Errorf("n = %d: height %d exceeds 1.44 log2(n+2) = %d", n, h, bound)
		}
	}
}

func TestAVLTreeDifferential(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	runDifferential(t, NewAVLTree[int, string](), rng, 10000, 300)
}
