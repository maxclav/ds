package textbuffer

import "strings"

var _ TextBuffer = (*Rope)(nil)

// maxLeaf is the most bytes a rope leaf holds.
const maxLeaf = 64

// Rope is a TextBuffer stored as a binary tree whose leaves hold short
// strings (at most 64 bytes each) that, read left to right, make up the text.
// Each internal node stores the length of its left subtree, its weight, so
// finding position i follows one root-to-leaf path: go left when i < weight,
// otherwise subtract the weight and go right. Insert and Delete split the tree
// at the edit points and concatenate the parts back, and concatenation keeps
// the tree AVL-balanced, so Delete runs in O(log n) and Insert in
// O(log n + m) for m inserted bytes.
//
// A persistent rope is the same tree with path copying: an edit copies only
// the nodes on the paths it changes, so every earlier version stays readable.
//
// The zero value is an empty rope ready to use.
type Rope struct {
	root *ropeNode
	n    int
}

// ropeNode is a leaf holding text, or an internal node with two children.
type ropeNode struct {
	left, right *ropeNode
	leaf        string // text of a leaf, empty for an internal node
	weight      int    // length of the left subtree, for an internal node
	height      int    // 0 for a leaf
}

// NewRope returns a perfectly balanced rope holding text. It runs in O(n).
func NewRope(text string) *Rope {
	return &Rope{root: build(text), n: len(text)}
}

// Len returns the length of the text in bytes. It runs in O(1).
func (r *Rope) Len() int { return r.n }

// Insert inserts s before position i: it splits the rope at i and
// concatenates the left part, a tree built from s, and the right part. It
// runs in O(log n + m), where m = len(s). It panics unless 0 <= i <= Len.
func (r *Rope) Insert(i int, s string) {
	checkInsert(i, r.n)
	if s == "" {
		return
	}
	left, right := split(r.root, r.n, i)
	r.root = join(join(left, i, build(s), len(s)), i+len(s), right, r.n-i)
	r.n += len(s)
}

// Delete removes n bytes starting at position i: it splits the rope at i and
// i+n and concatenates the outer parts. It runs in O(log n). It panics if
// n < 0 or [i, i+n) is not inside [0, Len].
func (r *Rope) Delete(i, n int) {
	checkDelete(i, n, r.n)
	if n == 0 {
		return
	}
	left, rest := split(r.root, r.n, i)
	_, right := split(rest, r.n-i, n)
	r.root = join(left, i, right, r.n-i-n)
	r.n -= n
}

// Slice returns the text from position i to j-1, like s[i:j]. It runs in
// O(log n + j - i) and panics like s[i:j] would when the bounds are out of
// range.
func (r *Rope) Slice(i, j int) string {
	checkSlice(i, j, r.n)
	if i == j {
		return ""
	}
	var b strings.Builder
	b.Grow(j - i)
	r.root.write(&b, i, j)
	return b.String()
}

// String returns the whole text. It runs in O(n).
func (r *Rope) String() string { return r.Slice(0, r.n) }

// Clear empties the rope and drops its tree. It runs in O(1).
func (r *Rope) Clear() { *r = Rope{} }

func (t *ropeNode) isLeaf() bool { return t != nil && t.left == nil }

// write writes the bytes of t from position i to j-1, for 0 <= i < j <= len(t).
func (t *ropeNode) write(b *strings.Builder, i, j int) {
	if t.isLeaf() {
		b.WriteString(t.leaf[i:j])
		return
	}
	if i < t.weight {
		t.left.write(b, i, min(j, t.weight))
	}
	if j > t.weight {
		t.right.write(b, max(i-t.weight, 0), j-t.weight)
	}
}

// build returns a perfectly balanced tree of full leaves holding s, or nil
// when s is empty.
func build(s string) *ropeNode {
	if s == "" {
		return nil
	}
	if len(s) <= maxLeaf {
		return &ropeNode{leaf: s}
	}
	leaves := (len(s) + maxLeaf - 1) / maxLeaf
	mid := leaves / 2 * maxLeaf
	return newNode(build(s[:mid]), mid, build(s[mid:]))
}

// newNode returns an internal node over l, which holds ln bytes, and r.
func newNode(l *ropeNode, ln int, r *ropeNode) *ropeNode {
	return &ropeNode{left: l, right: r, weight: ln, height: max(l.height, r.height) + 1}
}

// split splits t, which holds n bytes, into a tree of its first i bytes and a
// tree of the rest, for 0 <= i <= n. On the way back up, each level joins the
// part split off below with the sibling subtree; each join costs the height
// difference of its inputs, and those differences add up to O(log n) along
// the path, so split runs in O(log n).
func split(t *ropeNode, n, i int) (*ropeNode, *ropeNode) {
	switch {
	case i == 0:
		return nil, t
	case i == n:
		return t, nil
	case t.isLeaf():
		right := &ropeNode{leaf: t.leaf[i:]}
		t.leaf = t.leaf[:i]
		return t, right
	case i < t.weight:
		l, r := split(t.left, t.weight, i)
		return l, join(r, t.weight-i, t.right, n-t.weight)
	case i > t.weight:
		l, r := split(t.right, n-t.weight, i-t.weight)
		return join(t.left, t.weight, l, i-t.weight), r
	}
	return t.left, t.right
}

// join concatenates l, which holds ln bytes, and r, which holds rn bytes,
// into one AVL-balanced tree. When one tree is more than one level taller, the
// other is joined into its spine at the level where the heights match, and the
// nodes on the way back up are rebalanced. The result is as tall as the taller
// input or one level taller, and join runs in O(|height(l) - height(r)| + 1).
func join(l *ropeNode, ln int, r *ropeNode, rn int) *ropeNode {
	switch {
	case l == nil:
		return r
	case r == nil:
		return l
	case l.height > r.height+1:
		l.right = join(l.right, ln-l.weight, r, rn)
		return rebalance(l)
	case r.height > l.height+1:
		r.left = join(l, ln, r.left, r.weight)
		r.weight += ln
		return rebalance(r)
	}
	// The heights now differ by at most one. When the two leaves that meet at
	// the seam fit in one, merge them, so typing one byte at a time fills
	// leaves instead of leaving a trail of 1-byte ones. Heights do not change.
	switch {
	case l.isLeaf() && r.isLeaf() && ln+rn <= maxLeaf:
		l.leaf += r.leaf
		return l
	case r.isLeaf() && l.right.isLeaf() && len(l.right.leaf)+rn <= maxLeaf:
		l.right.leaf += r.leaf
		return l
	case l.isLeaf() && r.left.isLeaf() && ln+len(r.left.leaf) <= maxLeaf:
		r.left.leaf = l.leaf + r.left.leaf
		r.weight += ln
		return r
	}
	return newNode(l, ln, r)
}

// rebalance restores the AVL property at t, whose children are balanced and
// differ in height by at most two, with one or two rotations, and returns the
// new root of the subtree.
func rebalance(t *ropeNode) *ropeNode {
	t.height = max(t.left.height, t.right.height) + 1
	switch bf := t.left.height - t.right.height; {
	case bf > 1:
		if t.left.left.height < t.left.right.height {
			t.left = rotateLeft(t.left)
		}
		return rotateRight(t)
	case bf < -1:
		if t.right.right.height < t.right.left.height {
			t.right = rotateRight(t.right)
		}
		return rotateLeft(t)
	}
	return t
}

// rotateLeft lifts t.right above t and returns it.
func rotateLeft(t *ropeNode) *ropeNode {
	r := t.right
	t.right, r.left = r.left, t
	r.weight += t.weight // r's left subtree is now t, which holds t.weight + old r.weight bytes
	t.height = max(t.left.height, t.right.height) + 1
	r.height = max(r.left.height, r.right.height) + 1
	return r
}

// rotateRight lifts t.left above t and returns it.
func rotateRight(t *ropeNode) *ropeNode {
	l := t.left
	t.left, l.right = l.right, t
	t.weight -= l.weight // t's left subtree is now l's old right subtree
	t.height = max(t.left.height, t.right.height) + 1
	l.height = max(l.left.height, l.right.height) + 1
	return l
}
