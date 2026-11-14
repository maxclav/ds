package trie

import (
	"slices"
	"strings"
	"testing"
	"unsafe"
)

func TestRadixTree(t *testing.T) {
	t.Run("New", func(t *testing.T) { testTrie(t, func() Trie { return NewRadixTree() }) })
	t.Run("ZeroValue", func(t *testing.T) { testTrie(t, func() Trie { return new(RadixTree) }) })
}

// checkInvariants verifies the shape of a compressed trie: only the root
// has an empty label, children are sorted by distinct first bytes, every
// node other than the root is a word or branches, and size counts words.
func (t *RadixTree) checkInvariants(tb testing.TB) {
	tb.Helper()
	if t.root.label != "" {
		tb.Fatalf("root label = %q, want empty", t.root.label)
	}
	var words int
	var visit func(n *radixNode, root bool)
	visit = func(n *radixNode, root bool) {
		if n.word {
			words++
		}
		if !root && n.label == "" {
			tb.Fatal("empty label below the root")
		}
		if !root && !n.word && len(n.children) < 2 {
			tb.Fatalf("node %q is not a word and has %d children", n.label, len(n.children))
		}
		for i, c := range n.children {
			if c.label != "" && i > 0 && n.children[i-1].label[0] >= c.label[0] {
				tb.Fatalf("children %q and %q out of order", n.children[i-1].label, c.label)
			}
			visit(c, false)
		}
	}
	visit(&t.root, true)
	if words != t.size {
		tb.Fatalf("size = %d, but %d words are marked", t.size, words)
	}
}

// dump prints the tree: each label, a * when it ends a word, and its
// children in parentheses.
func (t *RadixTree) dump() string {
	var b strings.Builder
	var visit func(n *radixNode)
	visit = func(n *radixNode) {
		b.WriteString(n.label)
		if n.word {
			b.WriteByte('*')
		}
		if len(n.children) > 0 {
			b.WriteByte('(')
			for i, c := range n.children {
				if i > 0 {
					b.WriteByte(' ')
				}
				visit(c)
			}
			b.WriteByte(')')
		}
	}
	visit(&t.root)
	return b.String()
}

func TestNewRadixTree(t *testing.T) {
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
		tr := NewRadixTree(tt.words...)
		if got := collect(tr); !slices.Equal(got, tt.want) || tr.Len() != len(tt.want) {
			t.Errorf("NewRadixTree(%q): All() = %q, Len() = %d, want %q", tt.words, got, tr.Len(), tt.want)
		}
		tr.checkInvariants(t)
	}
}

func TestRadixTreeStructure(t *testing.T) {
	latin := []string{"romane", "romanus", "romulus", "rubens", "ruber", "rubicon", "rubicundus"}
	tests := []struct {
		name           string
		insert, delete []string
		want           string
	}{
		{"Empty", nil, nil, ""},
		{"Leaf", []string{"test"}, nil, "(test*)"},
		{"SplitEdge", []string{"test", "team"}, nil, "(te(am* st*))"},
		{"SplitAtWordEnd", []string{"test", "te"}, nil, "(te*(st*))"},
		{"ExtendLeaf", []string{"te", "test"}, nil, "(te*(st*))"},
		{"EmptyWordAtRoot", []string{"", "a"}, nil, "*(a*)"},
		{"Latin", latin, nil, "(r(om(an(e* us*) ulus*) ub(e(ns* r*) ic(on* undus*))))"},
		{"DeleteLeafMergesParent", []string{"test", "team"}, []string{"team"}, "(test*)"},
		{"DeleteInnerMergesChild", []string{"test", "te"}, []string{"te"}, "(test*)"},
		{"DeleteBranchingKeepsNode", []string{"te", "test", "team"}, []string{"te"}, "(te(am* st*))"},
		{"DeleteKeepsWordParent", []string{"te", "test"}, []string{"test"}, "(te*)"},
		{"DeleteUnderRootNoMerge", []string{"a", "b"}, []string{"b"}, "(a*)"},
		{"DeleteMissingInsideEdge", []string{"test"}, []string{"tes", "testing", "x"}, "(test*)"},
		{"DeleteAll", latin, latin, ""},
		{"LatinDeleteSome", latin, []string{"romane", "rubicon", "ruber"}, "(r(om(anus* ulus*) ub(ens* icundus*)))"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tr := NewRadixTree(tt.insert...)
			for _, w := range tt.delete {
				tr.Delete(w)
			}
			if got := tr.dump(); got != tt.want {
				t.Errorf("dump() = %s, want %s", got, tt.want)
			}
			tr.checkInvariants(t)
		})
	}
}

func TestRadixTreeWithPrefixInsideEdge(t *testing.T) {
	tr := NewRadixTree("romane", "romanus", "rubens")
	tests := []struct {
		prefix string
		want   []string
	}{
		{"ro", []string{"romane", "romanus"}},
		{"roma", []string{"romane", "romanus"}},
		{"romanu", []string{"romanus"}},
		{"rox", nil},
		{"rubensx", nil},
		{"rube", []string{"rubens"}},
	}
	for _, tt := range tests {
		if got := slices.Collect(tr.WithPrefix(tt.prefix)); !slices.Equal(got, tt.want) {
			t.Errorf("WithPrefix(%q) = %q, want %q", tt.prefix, got, tt.want)
		}
		if got := tr.StartsWith(tt.prefix); got != (len(tt.want) > 0) {
			t.Errorf("StartsWith(%q) = %v", tt.prefix, got)
		}
	}
}

func TestRadixTreeRandom(t *testing.T) {
	tr := new(RadixTree)
	diffTrie(t, tr, "abcd", func(t *testing.T) { tr.checkInvariants(t) })
}

func TestRadixTreeRandomBytes(t *testing.T) {
	tr := new(RadixTree)
	diffTrie(t, tr, "\x00\x01a\x7f\x80\xff", func(t *testing.T) { tr.checkInvariants(t) })
}

// A split must copy the shared part of the label: otherwise the surviving
// short word keeps the memory of the long word alive after it is deleted.
func TestRadixTreeSplitDoesNotPinDeletedWord(t *testing.T) {
	long := strings.Repeat("a", 1<<16)
	tr := NewRadixTree(long, "a")
	tr.Delete(long)
	if got := tr.dump(); got != "(a*)" {
		t.Fatalf("dump() = %s, want (a*)", got)
	}
	start := uintptr(unsafe.Pointer(unsafe.StringData(long)))
	if p := uintptr(unsafe.Pointer(unsafe.StringData(tr.root.children[0].label))); p >= start && p < start+uintptr(len(long)) {
		t.Error(`label "a" still points into the deleted word`)
	}
}
