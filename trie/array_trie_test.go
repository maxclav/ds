package trie

import (
	"slices"
	"testing"
)

func TestArrayTrie(t *testing.T) {
	t.Run("New", func(t *testing.T) { testTrie(t, func() Trie { return NewArrayTrie() }) })
	t.Run("ZeroValue", func(t *testing.T) { testTrie(t, func() Trie { return new(ArrayTrie) }) })
}

// checkInvariants verifies that every node below the root leads to a word
// and that size counts the words.
func (t *ArrayTrie) checkInvariants(tb testing.TB) {
	tb.Helper()
	var words int
	var visit func(n *arrayNode, root bool)
	visit = func(n *arrayNode, root bool) {
		if n.word {
			words++
		}
		if !root && !n.word && n.isLeaf() {
			tb.Fatal("dead node: no word ends at or below it")
		}
		for _, c := range &n.children {
			if c != nil {
				visit(c, false)
			}
		}
	}
	visit(&t.root, true)
	if words != t.size {
		tb.Fatalf("size = %d, but %d words are marked", t.size, words)
	}
}

// nodes counts the nodes below the root.
func (t *ArrayTrie) nodes() int {
	var count func(n *arrayNode) int
	count = func(n *arrayNode) int {
		c := 0
		for _, ch := range &n.children {
			if ch != nil {
				c += 1 + count(ch)
			}
		}
		return c
	}
	return count(&t.root)
}

func TestNewArrayTrie(t *testing.T) {
	tests := []struct {
		words []string
		want  []string
	}{
		{nil, nil},
		{[]string{""}, []string{""}},
		{[]string{"b", "a", "b"}, []string{"a", "b"}},
		{[]string{"apple", "app", "", "zebra"}, []string{"", "app", "apple", "zebra"}},
	}
	for _, tt := range tests {
		tr := NewArrayTrie(tt.words...)
		if got := collect(tr); !slices.Equal(got, tt.want) || tr.Len() != len(tt.want) {
			t.Errorf("NewArrayTrie(%q): All() = %q, Len() = %d, want %q", tt.words, got, tr.Len(), tt.want)
		}
		tr.checkInvariants(t)
	}
}

func TestArrayTrieInsertPanics(t *testing.T) {
	for _, w := range []string{"A", "abC", "a1", "a b", "café", "a-z", "{", "`"} {
		tr := NewArrayTrie("ab")
		func() {
			defer func() {
				if r := recover(); r != "trie: ArrayTrie accepts only a-z" {
					t.Errorf("Insert(%q) recovered %v", w, r)
				}
			}()
			tr.Insert(w)
		}()
		if tr.Len() != 1 || tr.nodes() != 2 {
			t.Errorf("Insert(%q) changed the trie: Len() = %d, %d nodes", w, tr.Len(), tr.nodes())
		}
		tr.checkInvariants(t)
	}
}

func TestArrayTrieInvalidQueries(t *testing.T) {
	tr := NewArrayTrie("abc", "ab")
	for _, w := range []string{"A", "aB", "ab1", "\x00", "\xff", "ab{"} {
		if tr.Search(w) {
			t.Errorf("Search(%q) = true", w)
		}
		if tr.StartsWith(w) {
			t.Errorf("StartsWith(%q) = true", w)
		}
		if tr.Delete(w) {
			t.Errorf("Delete(%q) = true", w)
		}
		if got := slices.Collect(tr.WithPrefix(w)); len(got) != 0 {
			t.Errorf("WithPrefix(%q) = %q", w, got)
		}
	}
	if tr.Len() != 2 {
		t.Errorf("Len() = %d, want 2", tr.Len())
	}
}

func TestArrayTriePrune(t *testing.T) {
	tests := []struct {
		insert, delete []string
		nodes          int
	}{
		{[]string{"abc"}, []string{"abc"}, 0},
		{[]string{"abc", "ab"}, []string{"abc"}, 2},
		{[]string{"abc", "ab"}, []string{"ab"}, 3},
		{[]string{"abc", "abd"}, []string{"abc"}, 3},
		{[]string{"abc", "x"}, []string{"abc"}, 1},
		{[]string{"abc", ""}, []string{"abc"}, 0},
		{[]string{"abc", "abd", "ab"}, []string{"abc", "abd"}, 2},
		{[]string{"abc"}, []string{"ab", "abcd", "b"}, 3},
	}
	for _, tt := range tests {
		tr := NewArrayTrie(tt.insert...)
		for _, w := range tt.delete {
			tr.Delete(w)
		}
		if got := tr.nodes(); got != tt.nodes {
			t.Errorf("insert %q, delete %q: %d nodes, want %d", tt.insert, tt.delete, got, tt.nodes)
		}
		tr.checkInvariants(t)
	}
}

func TestArrayTrieRandom(t *testing.T) {
	tr := new(ArrayTrie)
	diffTrie(t, tr, "abcd", func(t *testing.T) { tr.checkInvariants(t) })
}
