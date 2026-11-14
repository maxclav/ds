package searchtree

import (
	"cmp"
	"math/rand/v2"
	"strconv"
	"testing"
)

func (t *SplayTree[K, V]) checkInvariants() error { return checkBinaryTree(t.root, t.compare) }

func TestSplayTree(t *testing.T) {
	testSearchTree(t, func() SearchTree[int, string] { return NewSplayTree[int, string]() })
}

func TestSplayTreeFunc(t *testing.T) {
	testReverseOrder(t, NewSplayTreeFunc[int, string](func(a, b int) int { return cmp.Compare(b, a) }))
}

func TestSplayTreeSplaysAccessedNode(t *testing.T) {
	// Every access, reads included, leaves the node it reached at the root.
	tests := []struct {
		name     string
		access   func(*SplayTree[int, string])
		wantRoot int
	}{
		{"Insert", func(s *SplayTree[int, string]) { s.Insert(25, "25") }, 25},
		{"Insert existing", func(s *SplayTree[int, string]) { s.Insert(30, "x") }, 30},
		{"Search hit", func(s *SplayTree[int, string]) { s.Search(70) }, 70},
		{"Search miss splays a neighbor", func(s *SplayTree[int, string]) { s.Search(45) }, 40},
		{"Min", func(s *SplayTree[int, string]) { s.Min() }, 10},
		{"Max", func(s *SplayTree[int, string]) { s.Max() }, 90},
		{"Floor", func(s *SplayTree[int, string]) { s.Floor(66) }, 60},
		{"Floor below a successor", func(s *SplayTree[int, string]) { s.Floor(55) }, 50},
		{"Ceiling", func(s *SplayTree[int, string]) { s.Ceiling(34) }, 40},
		{"Ceiling above a predecessor", func(s *SplayTree[int, string]) { s.Ceiling(45) }, 50},
		{"Select", func(s *SplayTree[int, string]) { s.Select(2) }, 30},
		{"Rank", func(s *SplayTree[int, string]) { s.Rank(80) }, 80},
		{"Delete joins under the predecessor", func(s *SplayTree[int, string]) { s.Delete(50) }, 40},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tree := NewSplayTree[int, string]()
			for _, k := range []int{50, 30, 70, 20, 40, 60, 80, 10, 90} {
				tree.Insert(k, strconv.Itoa(k))
			}
			tt.access(tree)
			if err := tree.checkInvariants(); err != nil {
				t.Fatal(err)
			}
			if tree.root.key != tt.wantRoot {
				t.Errorf("root = %d, want %d", tree.root.key, tt.wantRoot)
			}
		})
	}
}

func TestSplayTreeHalvesDepth(t *testing.T) {
	// Ascending inserts build a single left path of n nodes. Splaying the
	// deepest node roughly halves the depth of every node on that path,
	// which is where the amortized O(log n) bound comes from.
	const n = 1024
	tree := NewSplayTree[int, string]()
	for k := range n {
		tree.Insert(k, "")
	}
	if h := height(tree.root); h != n {
		t.Fatalf("height after ascending inserts = %d, want %d", h, n)
	}
	tree.Search(0)
	if h := height(tree.root); h > n/2+2 {
		t.Errorf("height after splaying the deepest node = %d, want at most %d", h, n/2+2)
	}
	for k := range n {
		tree.Search(k)
	}
	if err := tree.checkInvariants(); err != nil {
		t.Fatal(err)
	}
}

func TestSplayTreeDifferential(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	runDifferential(t, NewSplayTree[int, string](), rng, 10000, 300)
}
