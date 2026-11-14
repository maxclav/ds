package trie

import (
	"slices"
	"testing"
)

func TestTernarySearchTree(t *testing.T) {
	t.Run("New", func(t *testing.T) { testTrie(t, func() Trie { return NewTernarySearchTree() }) })
	t.Run("ZeroValue", func(t *testing.T) { testTrie(t, func() Trie { return new(TernarySearchTree) }) })
}

// checkInvariants verifies that each sibling tree is a binary search tree
// on its bytes, that every node is a word or has a mid child, and that size
// counts the words.
func (t *TernarySearchTree) checkInvariants(tb testing.TB) {
	tb.Helper()
	words := 0
	if t.hasEmpty {
		words++
	}
	// visit checks the sibling tree rooted at n, whose bytes lie in [lo, hi].
	var visit func(n *tstNode, lo, hi int)
	visit = func(n *tstNode, lo, hi int) {
		if n == nil {
			return
		}
		if int(n.c) < lo || int(n.c) > hi {
			tb.Fatalf("byte %q outside its sibling range [%d, %d]", n.c, lo, hi)
		}
		if !n.word && n.mid == nil {
			tb.Fatalf("dead node %q: no word and no mid child", n.c)
		}
		if n.word {
			words++
		}
		visit(n.left, lo, int(n.c)-1)
		visit(n.mid, 0, 255)
		visit(n.right, int(n.c)+1, hi)
	}
	visit(t.root, 0, 255)
	if words != t.size {
		tb.Fatalf("size = %d, but %d words are marked", t.size, words)
	}
}

// nodes counts the nodes of the tree.
func (t *TernarySearchTree) nodes() int {
	var count func(n *tstNode) int
	count = func(n *tstNode) int {
		if n == nil {
			return 0
		}
		return 1 + count(n.left) + count(n.mid) + count(n.right)
	}
	return count(t.root)
}

func TestNewTernarySearchTree(t *testing.T) {
	tests := []struct {
		words []string
		want  []string
	}{
		{nil, nil},
		{[]string{""}, []string{""}},
		{[]string{"b", "a", "b"}, []string{"a", "b"}},
		{[]string{"\xff", "\x00", "A", "a", ""}, []string{"", "\x00", "A", "a", "\xff"}},
	}
	for _, tt := range tests {
		tr := NewTernarySearchTree(tt.words...)
		if got := collect(tr); !slices.Equal(got, tt.want) || tr.Len() != len(tt.want) {
			t.Errorf("NewTernarySearchTree(%q): All() = %q, Len() = %d, want %q", tt.words, got, tr.Len(), tt.want)
		}
		tr.checkInvariants(t)
	}
}

func TestTernarySearchTreeDelete(t *testing.T) {
	// The one-letter words form a single sibling tree rooted at m:
	//
	//	      m
	//	    /   \
	//	   c     x
	//	  / \   /
	//	 a   g p
	//	    /   \
	//	   e     r
	//	    \
	//	     f
	siblings := []string{"m", "c", "x", "a", "g", "e", "f", "p", "r"}
	tests := []struct {
		name           string
		insert, delete []string
		nodes          int
	}{
		{"Leaf", siblings, []string{"a"}, 8},
		{"OnlyRight", siblings, []string{"p"}, 8},
		{"OnlyLeft", siblings, []string{"x"}, 8},
		{"TwoChildrenSuccessorDeep", siblings, []string{"c"}, 8},
		{"RootTwoChildren", siblings, []string{"m"}, 8},
		{"TwoChildrenSuccessorIsRight", siblings, []string{"e", "f", "c"}, 6},
		{"All", siblings, siblings, 0},
		{"PrunesChain", []string{"abc", "x"}, []string{"abc"}, 1},
		{"KeepsPrefixWord", []string{"abc", "ab"}, []string{"abc"}, 2},
		{"KeepsLongerWord", []string{"abc", "ab"}, []string{"ab"}, 3},
		{"PrunesBranch", []string{"abc", "abd"}, []string{"abd"}, 3},
		{"PrunesChainBelowWord", []string{"m", "c", "x", "mid"}, []string{"mid"}, 3},
		{"DeadInnerNodeWithSiblings", []string{"mx", "cx", "xx"}, []string{"mx"}, 4},
		{"UnmarkKeepsMid", []string{"m", "c", "x", "mid"}, []string{"m"}, 5},
		{"Missing", []string{"abc"}, []string{"ab", "abcd", "b", ""}, 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tr := NewTernarySearchTree(tt.insert...)
			var m model
			for _, w := range tt.insert {
				m.insert(w)
			}
			for _, w := range tt.delete {
				if got, want := tr.Delete(w), m.delete(w); got != want {
					t.Errorf("Delete(%q) = %v, want %v", w, got, want)
				}
				tr.checkInvariants(t)
			}
			if got := tr.nodes(); got != tt.nodes {
				t.Errorf("%d nodes, want %d", got, tt.nodes)
			}
			if got := collect(tr); !slices.Equal(got, m) {
				t.Errorf("All() = %q, want %q", got, m)
			}
		})
	}
}

func TestTernarySearchTreeRandom(t *testing.T) {
	tr := new(TernarySearchTree)
	diffTrie(t, tr, "abcd", func(t *testing.T) { tr.checkInvariants(t) })
}

func TestTernarySearchTreeRandomBytes(t *testing.T) {
	tr := new(TernarySearchTree)
	diffTrie(t, tr, "\x00\x01a\x7f\x80\xff", func(t *testing.T) { tr.checkInvariants(t) })
}
