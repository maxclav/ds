package searchtree

import (
	"cmp"
	"math/rand/v2"
	"strconv"
	"testing"
)

func (t *BST[K, V]) checkInvariants() error { return checkBinaryTree(t.root, t.compare) }

func TestBST(t *testing.T) {
	testSearchTree(t, func() SearchTree[int, string] { return NewBST[int, string]() })
}

func TestBSTFunc(t *testing.T) {
	testReverseOrder(t, NewBSTFunc[int, string](func(a, b int) int { return cmp.Compare(b, a) }))
}

func TestBSTHeight(t *testing.T) {
	// A plain BST takes whatever shape the insertion order gives it.
	tests := []struct {
		name   string
		keys   []int
		height int
	}{
		{"empty", nil, 0},
		{"single", []int{1}, 1},
		{"balanced", []int{4, 2, 6, 1, 3, 5, 7}, 3},
		{"ascending", []int{1, 2, 3, 4, 5, 6, 7}, 7},
		{"descending", []int{7, 6, 5, 4, 3, 2, 1}, 7},
		{"zigzag", []int{1, 7, 2, 6, 3, 5, 4}, 7},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tree := NewBST[int, string]()
			for _, k := range tt.keys {
				tree.Insert(k, strconv.Itoa(k))
			}
			if h := height(tree.root); h != tt.height {
				t.Errorf("height = %d, want %d", h, tt.height)
			}
		})
	}
}

func TestBSTHibbardDeletion(t *testing.T) {
	// Deleting a node with two children puts its successor in its place.
	tests := []struct {
		name     string
		keys     []int
		del      int
		wantRoot int
	}{
		{"root with two children", []int{4, 2, 6, 5, 7}, 4, 5},
		{"successor is the right child", []int{4, 2, 6, 7}, 4, 6},
		{"root with only a left child", []int{4, 2, 1}, 4, 2},
		{"root with only a right child", []int{4, 6, 7}, 4, 6},
		{"inner node keeps the root", []int{4, 2, 6, 5, 7}, 6, 4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tree := NewBST[int, string]()
			for _, k := range tt.keys {
				tree.Insert(k, strconv.Itoa(k))
			}
			if !tree.Delete(tt.del) {
				t.Fatalf("Delete(%d) = false", tt.del)
			}
			if err := tree.checkInvariants(); err != nil {
				t.Fatal(err)
			}
			if tree.root.key != tt.wantRoot {
				t.Errorf("root = %d, want %d", tree.root.key, tt.wantRoot)
			}
		})
	}
}

func TestBSTDifferential(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	runDifferential(t, NewBST[int, string](), rng, 10000, 300)
}
