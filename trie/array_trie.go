package trie

import (
	"iter"

	"github.com/maxclav/ds/container"
)

var _ Trie = (*ArrayTrie)(nil)

// ArrayTrie is the textbook trie (LeetCode 208): every node holds one child
// pointer per lowercase letter, so finding a child is a single array index.
// It only stores words made of the bytes 'a' to 'z' (the empty word
// included). Every node other than the root leads to at least one word,
// because Delete prunes nodes that no longer do.
//
// The zero value is an empty trie ready to use. Modifying the trie while
// iterating over it is not supported. In the complexities below, L is the
// length of the word or prefix.
type ArrayTrie struct {
	root arrayNode
	size int
}

type arrayNode struct {
	children [26]*arrayNode
	word     bool // a word ends at this node
}

// NewArrayTrie returns a trie holding words. It panics like Insert if a word
// contains a byte outside 'a' to 'z'. It runs in O(total length of words).
func NewArrayTrie(words ...string) *ArrayTrie {
	t := new(ArrayTrie)
	for _, w := range words {
		t.Insert(w)
	}
	return t
}

// letterIndex returns the child slot of b and whether b is in 'a' to 'z'.
func letterIndex(b byte) (int, bool) {
	if b < 'a' || b > 'z' {
		return 0, false
	}
	return int(b - 'a'), true
}

// Insert adds word. Inserting a word already present does nothing. It panics
// if word contains a byte outside 'a' to 'z', leaving the trie unchanged.
// Insert runs in O(L).
func (t *ArrayTrie) Insert(word string) {
	for i := range len(word) {
		if _, ok := letterIndex(word[i]); !ok {
			panic("trie: ArrayTrie accepts only a-z")
		}
	}
	n := &t.root
	for i := range len(word) {
		k := int(word[i] - 'a')
		if n.children[k] == nil {
			n.children[k] = new(arrayNode)
		}
		n = n.children[k]
	}
	if !n.word {
		n.word = true
		t.size++
	}
}

// find returns the node reached by following key, or nil.
func (t *ArrayTrie) find(key string) *arrayNode {
	n := &t.root
	for i := 0; i < len(key) && n != nil; i++ {
		k, ok := letterIndex(key[i])
		if !ok {
			return nil
		}
		n = n.children[k]
	}
	return n
}

// Search reports whether word is in the trie. Search runs in O(L).
func (t *ArrayTrie) Search(word string) bool {
	n := t.find(word)
	return n != nil && n.word
}

// StartsWith reports whether some word in the trie starts with prefix.
// StartsWith runs in O(L).
func (t *ArrayTrie) StartsWith(prefix string) bool {
	if prefix == "" {
		return t.size > 0
	}
	// Pruning guarantees that every node below the root leads to a word.
	return t.find(prefix) != nil
}

// Delete removes word and reports whether it was present. Nodes left without
// a word below them are unlinked. Delete runs in O(L).
func (t *ArrayTrie) Delete(word string) bool {
	if !t.root.delete(word) {
		return false
	}
	t.size--
	return true
}

// delete unmarks word below n and unlinks the children it leaves dead.
func (n *arrayNode) delete(word string) bool {
	if word == "" {
		if !n.word {
			return false
		}
		n.word = false
		return true
	}
	k, ok := letterIndex(word[0])
	if !ok || n.children[k] == nil {
		return false
	}
	c := n.children[k]
	if !c.delete(word[1:]) {
		return false
	}
	if !c.word && c.isLeaf() {
		n.children[k] = nil
	}
	return true
}

func (n *arrayNode) isLeaf() bool {
	for _, c := range &n.children {
		if c != nil {
			return false
		}
	}
	return true
}

// WithPrefix yields the words that start with prefix, in sorted order. It
// runs in O(L) plus O(26) per node visited below the prefix and the cost of
// building each yielded string.
func (t *ArrayTrie) WithPrefix(prefix string) iter.Seq[string] {
	return func(yield func(string) bool) {
		if n := t.find(prefix); n != nil {
			n.walk([]byte(prefix), yield)
		}
	}
}

// walk yields the words below n in sorted order, buf holding the path to n.
// It reports false once yield has asked to stop.
func (n *arrayNode) walk(buf []byte, yield func(string) bool) bool {
	if n.word && !yield(string(buf)) {
		return false
	}
	for i, c := range &n.children {
		if c != nil && !c.walk(append(buf, 'a'+byte(i)), yield) {
			return false
		}
	}
	return true
}

// All yields every word in sorted order. A full walk runs in O(26 N) for N
// nodes, plus the cost of building each yielded string.
func (t *ArrayTrie) All() iter.Seq[string] { return t.WithPrefix("") }

// Len returns the number of words. Len runs in O(1).
func (t *ArrayTrie) Len() int { return t.size }

// Clear removes every word. Clear runs in O(1).
func (t *ArrayTrie) Clear() {
	t.root = arrayNode{}
	t.size = 0
}

// String formats the words in sorted order, like [car cat]. String runs in
// O(26 N) for N nodes.
func (t *ArrayTrie) String() string { return container.String(t.All()) }
