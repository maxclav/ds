package trie

import (
	"iter"

	"github.com/maxclav/ds/container"
)

var _ Trie = (*TernarySearchTree)(nil)

// TernarySearchTree is Sedgewick's ternary search trie (TST) over bytes. Each
// node holds one byte and three links: left and right lead to siblings with a
// smaller or larger byte at the same position (a binary search tree), and mid
// leads to the next byte of the words going through the node. It uses far
// less memory than a 256-way trie. The empty word, which has no node, is kept
// as a flag. Every node is a word or has a mid child, because Delete prunes
// dead nodes.
//
// The zero value is an empty tree ready to use. Modifying the tree while
// iterating over it is not supported. In the complexities below, L is the
// length of the word or prefix and n the number of words. Like a
// binary search tree, a TST is not balanced: the sibling trees cost
// O(log n) compares in total for words inserted in random order, and at
// most 256 compares per byte in the worst case.
type TernarySearchTree struct {
	root     *tstNode
	hasEmpty bool // the empty word is present
	size     int
}

type tstNode struct {
	c                byte
	left, mid, right *tstNode
	word             bool // a word ends with this byte
}

// NewTernarySearchTree returns a tree holding words. It runs in the cost of
// one Insert per word.
func NewTernarySearchTree(words ...string) *TernarySearchTree {
	t := new(TernarySearchTree)
	for _, w := range words {
		t.Insert(w)
	}
	return t
}

// Insert adds word. Inserting a word already present does nothing.
// Insert runs in O(L + log n) for random words and O(256 L) in the worst case.
func (t *TernarySearchTree) Insert(word string) {
	if word == "" {
		if !t.hasEmpty {
			t.hasEmpty = true
			t.size++
		}
		return
	}
	t.root = t.insert(t.root, word, 0)
}

func (t *TernarySearchTree) insert(n *tstNode, word string, d int) *tstNode {
	c := word[d]
	if n == nil {
		n = &tstNode{c: c}
	}
	switch {
	case c < n.c:
		n.left = t.insert(n.left, word, d)
	case c > n.c:
		n.right = t.insert(n.right, word, d)
	case d < len(word)-1:
		n.mid = t.insert(n.mid, word, d+1)
	case !n.word:
		n.word = true
		t.size++
	}
	return n
}

// find returns the node of the last byte of the non-empty key, or nil.
func (t *TernarySearchTree) find(key string) *tstNode {
	n, d := t.root, 0
	for n != nil {
		c := key[d]
		switch {
		case c < n.c:
			n = n.left
		case c > n.c:
			n = n.right
		case d < len(key)-1:
			n, d = n.mid, d+1
		default:
			return n
		}
	}
	return nil
}

// Search reports whether word is in the tree. Search runs in O(L + log n)
// for random words and O(256 L) in the worst case.
func (t *TernarySearchTree) Search(word string) bool {
	if word == "" {
		return t.hasEmpty
	}
	n := t.find(word)
	return n != nil && n.word
}

// StartsWith reports whether some word in the tree starts with prefix.
// StartsWith runs in O(L + log n) for random words and O(256 L) in the
// worst case.
func (t *TernarySearchTree) StartsWith(prefix string) bool {
	if prefix == "" {
		return t.size > 0
	}
	// Every node is a word or has a mid child leading to one.
	return t.find(prefix) != nil
}

// Delete removes word and reports whether it was present. Nodes left with no
// word and no mid child are unlinked from their sibling tree, the way a
// binary search tree deletes a key (Hibbard deletion).
// Delete runs in O(L + log n) for random words and O(256 L) in the worst case.
func (t *TernarySearchTree) Delete(word string) bool {
	if word == "" {
		if !t.hasEmpty {
			return false
		}
		t.hasEmpty = false
		t.size--
		return true
	}
	var ok bool
	t.root, ok = t.delete(t.root, word, 0)
	if ok {
		t.size--
	}
	return ok
}

func (t *TernarySearchTree) delete(n *tstNode, word string, d int) (*tstNode, bool) {
	if n == nil {
		return nil, false
	}
	var ok bool
	c := word[d]
	switch {
	case c < n.c:
		n.left, ok = t.delete(n.left, word, d)
	case c > n.c:
		n.right, ok = t.delete(n.right, word, d)
	case d < len(word)-1:
		n.mid, ok = t.delete(n.mid, word, d+1)
	default:
		ok = n.word
		n.word = false
	}
	if n.word || n.mid != nil {
		return n, ok
	}
	return unlink(n), ok
}

// unlink removes the dead node n from its sibling tree and returns the root
// that replaces it.
func unlink(n *tstNode) *tstNode {
	switch {
	case n.left == nil:
		return n.right
	case n.right == nil:
		return n.left
	}
	// Two siblings: the smallest node of the right tree takes n's place.
	if n.right.left == nil {
		n.right.left = n.left
		return n.right
	}
	p := n.right
	for p.left.left != nil {
		p = p.left
	}
	s := p.left
	p.left = s.right
	s.left, s.right = n.left, n.right
	return s
}

// WithPrefix yields the words that start with prefix, in sorted order. It
// runs in the cost of Search plus O(1) per node visited below the prefix and
// the cost of building each yielded string.
func (t *TernarySearchTree) WithPrefix(prefix string) iter.Seq[string] {
	return func(yield func(string) bool) {
		if prefix == "" {
			if t.hasEmpty && !yield("") {
				return
			}
			walkTST(t.root, nil, yield)
			return
		}
		n := t.find(prefix)
		if n == nil || (n.word && !yield(prefix)) {
			return
		}
		walkTST(n.mid, []byte(prefix), yield)
	}
}

// walkTST yields the words of the tree rooted at n in sorted order, buf
// holding the bytes before n. It reports false once yield has asked to stop.
func walkTST(n *tstNode, buf []byte, yield func(string) bool) bool {
	if n == nil {
		return true
	}
	if !walkTST(n.left, buf, yield) {
		return false
	}
	path := append(buf, n.c)
	if n.word && !yield(string(path)) {
		return false
	}
	return walkTST(n.mid, path, yield) && walkTST(n.right, buf, yield)
}

// All yields every word in sorted order. A full walk runs in O(N) for N
// nodes, plus the cost of building each yielded string.
func (t *TernarySearchTree) All() iter.Seq[string] { return t.WithPrefix("") }

// Len returns the number of words. Len runs in O(1).
func (t *TernarySearchTree) Len() int { return t.size }

// Clear removes every word. Clear runs in O(1).
func (t *TernarySearchTree) Clear() {
	t.root = nil
	t.hasEmpty = false
	t.size = 0
}

// String formats the words in sorted order, like [car cat]. String runs in
// O(N) for N nodes, plus the length of the output.
func (t *TernarySearchTree) String() string { return container.String(t.All()) }
