package trie

import (
	"cmp"
	"iter"
	"slices"
	"strings"

	"github.com/maxclav/ds/container"
)

var _ Trie = (*RadixTree)(nil)

// RadixTree is a compressed trie (also called a Patricia trie or compact
// prefix tree) over arbitrary bytes. Every chain of nodes with a single child
// and no word is collapsed into one edge labelled with a string, so the tree
// has at most 2n+1 nodes for n words. Each node keeps its children sorted by
// the first byte of their label, and no two children share that byte.
//
// The zero value is an empty tree ready to use. Modifying the tree while
// iterating over it is not supported. In the complexities below, L is the
// length of the word or prefix; finding a child is a binary search over at
// most 256 edges, which counts as constant.
type RadixTree struct {
	root radixNode // its label is always empty
	size int
}

type radixNode struct {
	label    string // edge label from the parent; empty only for the root
	children []*radixNode
	word     bool // a word ends at this node
}

// NewRadixTree returns a tree holding words. It runs in O(total length of
// words).
func NewRadixTree(words ...string) *RadixTree {
	t := new(RadixTree)
	for _, w := range words {
		t.Insert(w)
	}
	return t
}

// child returns the index of the child whose label starts with b, or the
// index where such a child would be inserted, and whether it exists.
func (n *radixNode) child(b byte) (int, bool) {
	return slices.BinarySearchFunc(n.children, b, func(c *radixNode, b byte) int {
		return cmp.Compare(c.label[0], b)
	})
}

// commonPrefixLen returns the length of the longest common prefix of a and b.
func commonPrefixLen(a, b string) int {
	n := min(len(a), len(b))
	for i := range n {
		if a[i] != b[i] {
			return i
		}
	}
	return n
}

// Insert adds word. Inserting a word already present does nothing. When word
// leaves an edge part way along its label, the edge is split in two.
// Insert runs in O(L).
func (t *RadixTree) Insert(word string) {
	n := &t.root
	for word != "" {
		i, ok := n.child(word[0])
		if !ok {
			n.children = slices.Insert(n.children, i, &radixNode{label: word, word: true})
			t.size++
			return
		}
		c := n.children[i]
		l := commonPrefixLen(c.label, word)
		if l < len(c.label) {
			// Split c: a new node takes the shared part of the label. It gets
			// its own copy, so it does not pin c's label after c is deleted.
			mid := &radixNode{label: strings.Clone(c.label[:l]), children: []*radixNode{c}}
			c.label = c.label[l:]
			n.children[i] = mid
			c = mid
		}
		n, word = c, word[l:]
	}
	if !n.word {
		n.word = true
		t.size++
	}
}

// find returns the node whose path is exactly key, or nil.
func (t *RadixTree) find(key string) *radixNode {
	n := &t.root
	for key != "" {
		i, ok := n.child(key[0])
		if !ok || !strings.HasPrefix(key, n.children[i].label) {
			return nil
		}
		n = n.children[i]
		key = key[len(n.label):]
	}
	return n
}

// Search reports whether word is in the tree. Search runs in O(L).
func (t *RadixTree) Search(word string) bool {
	n := t.find(word)
	return n != nil && n.word
}

// locate returns the highest node whose path starts with prefix, together
// with that path, which extends prefix when prefix ends inside an edge.
func (t *RadixTree) locate(prefix string) (*radixNode, string) {
	n, rest := &t.root, prefix
	for rest != "" {
		i, ok := n.child(rest[0])
		if !ok {
			return nil, ""
		}
		c := n.children[i]
		switch {
		case strings.HasPrefix(rest, c.label):
			n, rest = c, rest[len(c.label):]
		case strings.HasPrefix(c.label, rest):
			return c, prefix + c.label[len(rest):]
		default:
			return nil, ""
		}
	}
	return n, prefix
}

// StartsWith reports whether some word in the tree starts with prefix.
// StartsWith runs in O(L).
func (t *RadixTree) StartsWith(prefix string) bool {
	if prefix == "" {
		return t.size > 0
	}
	// Every node below the root is a word or has a word below it.
	n, _ := t.locate(prefix)
	return n != nil
}

// Delete removes word and reports whether it was present. A node left with
// no word and a single child is merged with that child, and a leaf left with
// no word is removed (which may in turn let its parent merge).
// Delete runs in O(L + M), where M is the length of the label built by a
// merge (at most one merge happens).
func (t *RadixTree) Delete(word string) bool {
	var parent *radixNode
	var idx int
	n := &t.root
	for word != "" {
		i, ok := n.child(word[0])
		if !ok || !strings.HasPrefix(word, n.children[i].label) {
			return false
		}
		parent, idx, n = n, i, n.children[i]
		word = word[len(n.label):]
	}
	if !n.word {
		return false
	}
	n.word = false
	t.size--
	switch {
	case n == &t.root:
		// The root has no label to merge into.
	case len(n.children) == 0:
		parent.children = slices.Delete(parent.children, idx, idx+1)
		if parent != &t.root && !parent.word && len(parent.children) == 1 {
			parent.mergeChild()
		}
	case len(n.children) == 1:
		n.mergeChild()
	}
	return true
}

// mergeChild absorbs the only child of n into n.
func (n *radixNode) mergeChild() {
	c := n.children[0]
	n.label += c.label
	n.word = c.word
	n.children = c.children
}

// WithPrefix yields the words that start with prefix, in sorted order. It
// runs in O(L) plus O(1) per node visited below the prefix and the cost of
// building each yielded string.
func (t *RadixTree) WithPrefix(prefix string) iter.Seq[string] {
	return func(yield func(string) bool) {
		if n, path := t.locate(prefix); n != nil {
			n.walk([]byte(path), yield)
		}
	}
}

// walk yields the words below n in sorted order, buf holding the path to n.
// It reports false once yield has asked to stop.
func (n *radixNode) walk(buf []byte, yield func(string) bool) bool {
	if n.word && !yield(string(buf)) {
		return false
	}
	for _, c := range n.children {
		if !c.walk(append(buf, c.label...), yield) {
			return false
		}
	}
	return true
}

// All yields every word in sorted order. A full walk runs in O(n) for n
// words, plus the cost of building each yielded string.
func (t *RadixTree) All() iter.Seq[string] { return t.WithPrefix("") }

// Len returns the number of words. Len runs in O(1).
func (t *RadixTree) Len() int { return t.size }

// Clear removes every word. Clear runs in O(1).
func (t *RadixTree) Clear() {
	t.root = radixNode{}
	t.size = 0
}

// String formats the words in sorted order, like [car cat]. String runs in
// O(n) for n words, plus the length of the output.
func (t *RadixTree) String() string { return container.String(t.All()) }
