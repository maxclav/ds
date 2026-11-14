package searchtree

import (
	"cmp"
	"fmt"
	"iter"
	"slices"

	"github.com/maxclav/ds/container"
)

// BTree is the B-tree of CLRS (Introduction to Algorithms, chapter 18) with
// minimum degree t: every node but the root holds between t-1 and 2t-1 keys,
// an internal node with k keys has k+1 children, and all leaves are at the
// same depth, so the height is at most log_t((n+1)/2). Each node also stores
// the number of entries in its subtree, which gives Rank and Select.
//
// Insert splits full nodes proactively on the way down, so it never has to
// walk back up. Delete follows the CLRS cases and, on the way down, makes
// sure every node it enters has at least t keys, so a key can always be
// removed from a leaf without underflow.
//
// Operations cost O(t log_t n): O(log n) for a fixed degree. A wide node
// (large t) means fewer, larger nodes, which is what makes B-trees the
// classic on-disk index.
//
// The zero value is not usable: create a BTree with NewBTree or NewBTreeFunc.
type BTree[K, V any] struct {
	root    *btreeNode[K, V] // nil when the tree is empty
	degree  int              // the minimum degree t
	compare func(a, b K) int
}

type btreeNode[K, V any] struct {
	keys     []K
	values   []V
	children []*btreeNode[K, V] // empty for a leaf, len(keys)+1 otherwise
	size     int                // entries in the subtree rooted here
}

var _ SearchTree[int, string] = (*BTree[int, string])(nil)

// NewBTree returns an empty BTree of minimum degree t, ordered by
// cmp.Compare. It panics if degree is less than 2.
func NewBTree[K cmp.Ordered, V any](degree int) *BTree[K, V] {
	return NewBTreeFunc[K, V](degree, cmp.Compare[K])
}

// NewBTreeFunc returns an empty BTree of minimum degree t, ordered by
// compare, which returns a negative number, zero or a positive number like
// cmp.Compare. It panics if degree is less than 2.
func NewBTreeFunc[K, V any](degree int, compare func(a, b K) int) *BTree[K, V] {
	if degree < 2 {
		panic(fmt.Sprintf("searchtree: B-tree degree %d is less than 2", degree))
	}
	mustCompare(compare)
	return &BTree[K, V]{degree: degree, compare: compare}
}

// Len returns the number of entries. Len runs in O(1).
func (t *BTree[K, V]) Len() int {
	if t.root == nil {
		return 0
	}
	return t.root.size
}

// Clear removes every entry. Clear runs in O(1).
func (t *BTree[K, V]) Clear() { t.root = nil }

// String formats the entries in key order like a map: map[1:a 2:b].
// String runs in O(n).
func (t *BTree[K, V]) String() string { return container.String2(t.All()) }

func (x *btreeNode[K, V]) leaf() bool { return len(x.children) == 0 }

// childSize returns the number of entries under children[i], 0 in a leaf.
func (x *btreeNode[K, V]) childSize(i int) int {
	if x.leaf() {
		return 0
	}
	return x.children[i].size
}

// search returns the index of the first key of x that is not less than key
// and whether it equals key.
func (t *BTree[K, V]) search(x *btreeNode[K, V], key K) (int, bool) {
	return slices.BinarySearchFunc(x.keys, key, t.compare)
}

func (t *BTree[K, V]) full(x *btreeNode[K, V]) bool { return len(x.keys) == 2*t.degree-1 }

// Insert adds key with value, replacing the value if key is already present.
// Insert runs in O(t log_t n).
func (t *BTree[K, V]) Insert(key K, value V) {
	if t.root == nil {
		t.root = &btreeNode[K, V]{keys: []K{key}, values: []V{value}, size: 1}
		return
	}
	if t.full(t.root) {
		// The only way a B-tree grows taller: split the root.
		old := t.root
		t.root = &btreeNode[K, V]{children: []*btreeNode[K, V]{old}, size: old.size}
		t.splitChild(t.root, 0)
	}
	t.insertNonFull(t.root, key, value)
}

// insertNonFull inserts into the subtree x, which is not full, splitting any
// full child before descending into it. It reports whether a new entry was
// added (false when an existing value was replaced).
func (t *BTree[K, V]) insertNonFull(x *btreeNode[K, V], key K, value V) bool {
	i, found := t.search(x, key)
	if found {
		x.values[i] = value
		return false
	}
	if x.leaf() {
		x.keys = slices.Insert(x.keys, i, key)
		x.values = slices.Insert(x.values, i, value)
		x.size++
		return true
	}
	if t.full(x.children[i]) {
		t.splitChild(x, i)
		switch c := t.compare(key, x.keys[i]); {
		case c == 0: // key was the median that moved up
			x.values[i] = value
			return false
		case c > 0:
			i++
		}
	}
	if !t.insertNonFull(x.children[i], key, value) {
		return false
	}
	x.size++
	return true
}

// splitChild splits the full child y = x.children[i] around its median key,
// which moves up into x, and puts y's upper half in a new right sibling.
func (t *BTree[K, V]) splitChild(x *btreeNode[K, V], i int) {
	y, d := x.children[i], t.degree
	z := &btreeNode[K, V]{
		keys:   slices.Clone(y.keys[d:]),
		values: slices.Clone(y.values[d:]),
	}
	if !y.leaf() {
		z.children = slices.Clone(y.children[d:])
		clear(y.children[d:])
		y.children = y.children[:d]
	}
	z.size = len(z.keys)
	for _, c := range z.children {
		z.size += c.size
	}
	x.keys = slices.Insert(x.keys, i, y.keys[d-1])
	x.values = slices.Insert(x.values, i, y.values[d-1])
	x.children = slices.Insert(x.children, i+1, z)
	clear(y.keys[d-1:])
	clear(y.values[d-1:])
	y.keys, y.values = y.keys[:d-1], y.values[:d-1]
	y.size -= z.size + 1
}

// Delete removes key and reports whether it was present. Delete runs in
// O(t log_t n).
func (t *BTree[K, V]) Delete(key K) bool {
	if t.root == nil {
		return false
	}
	ok := t.delete(t.root, key)
	if len(t.root.keys) == 0 {
		// The only way a B-tree gets shorter: the root lost its last key.
		if t.root.leaf() {
			t.root = nil
		} else {
			t.root = t.root.children[0]
		}
	}
	return ok
}

// delete removes key from the subtree x. Every node it is called on, except
// the root, has at least t keys, so removing one key never underflows.
func (t *BTree[K, V]) delete(x *btreeNode[K, V], key K) bool {
	i, found := t.search(x, key)
	if x.leaf() {
		if !found {
			return false
		}
		// Case 1: key is in a leaf.
		x.keys = slices.Delete(x.keys, i, i+1)
		x.values = slices.Delete(x.values, i, i+1)
		x.size--
		return true
	}
	if found {
		y, z := x.children[i], x.children[i+1]
		switch {
		case len(y.keys) >= t.degree:
			// Case 2a: replace key by its predecessor, the largest key
			// under y, and delete that one from y.
			k, v := t.maxEntry(y)
			x.keys[i], x.values[i] = k, v
			t.delete(y, k)
		case len(z.keys) >= t.degree:
			// Case 2b: symmetric, with the successor from z.
			k, v := t.minEntry(z)
			x.keys[i], x.values[i] = k, v
			t.delete(z, k)
		default:
			// Case 2c: both children have t-1 keys: merge key and z into
			// y, then delete key from y.
			t.mergeChildren(x, i)
			t.delete(y, key)
		}
		x.size--
		return true
	}
	// Case 3: key can only be under children[i]. Make sure that child has
	// at least t keys before descending.
	if len(x.children[i].keys) < t.degree {
		switch {
		case i > 0 && len(x.children[i-1].keys) >= t.degree:
			t.rotateRight(x, i-1) // case 3a, borrow from the left sibling
		case i < len(x.keys) && len(x.children[i+1].keys) >= t.degree:
			t.rotateLeft(x, i) // case 3a, borrow from the right sibling
		case i < len(x.keys):
			t.mergeChildren(x, i) // case 3b, merge with the right sibling
		default:
			t.mergeChildren(x, i-1) // case 3b, merge with the left sibling
			i--
		}
	}
	if !t.delete(x.children[i], key) {
		return false
	}
	x.size--
	return true
}

// rotateRight moves the separator x.keys[i] down to the front of
// children[i+1] and the last key of children[i] up in its place, along with
// the last child of children[i].
func (t *BTree[K, V]) rotateRight(x *btreeNode[K, V], i int) {
	left, right := x.children[i], x.children[i+1]
	last := len(left.keys) - 1
	right.keys = slices.Insert(right.keys, 0, x.keys[i])
	right.values = slices.Insert(right.values, 0, x.values[i])
	x.keys[i], x.values[i] = left.keys[last], left.values[last]
	left.keys = slices.Delete(left.keys, last, last+1)
	left.values = slices.Delete(left.values, last, last+1)
	moved := 1
	if !left.leaf() {
		child := left.children[last+1]
		moved += child.size
		right.children = slices.Insert(right.children, 0, child)
		left.children = slices.Delete(left.children, last+1, last+2)
	}
	left.size -= moved
	right.size += moved
}

// rotateLeft is the mirror image of rotateRight: the first key of
// children[i+1] moves up and the separator x.keys[i] moves down to the end of
// children[i].
func (t *BTree[K, V]) rotateLeft(x *btreeNode[K, V], i int) {
	left, right := x.children[i], x.children[i+1]
	left.keys = append(left.keys, x.keys[i])
	left.values = append(left.values, x.values[i])
	x.keys[i], x.values[i] = right.keys[0], right.values[0]
	right.keys = slices.Delete(right.keys, 0, 1)
	right.values = slices.Delete(right.values, 0, 1)
	moved := 1
	if !right.leaf() {
		child := right.children[0]
		moved += child.size
		left.children = append(left.children, child)
		right.children = slices.Delete(right.children, 0, 1)
	}
	left.size += moved
	right.size -= moved
}

// mergeChildren merges x.keys[i] and children[i+1] into children[i]. Both
// children have t-1 keys, so the result has 2t-1.
func (t *BTree[K, V]) mergeChildren(x *btreeNode[K, V], i int) {
	left, right := x.children[i], x.children[i+1]
	left.keys = append(append(left.keys, x.keys[i]), right.keys...)
	left.values = append(append(left.values, x.values[i]), right.values...)
	left.children = append(left.children, right.children...)
	left.size += 1 + right.size
	x.keys = slices.Delete(x.keys, i, i+1)
	x.values = slices.Delete(x.values, i, i+1)
	x.children = slices.Delete(x.children, i+1, i+2)
}

func (t *BTree[K, V]) minEntry(x *btreeNode[K, V]) (K, V) {
	for !x.leaf() {
		x = x.children[0]
	}
	return x.keys[0], x.values[0]
}

func (t *BTree[K, V]) maxEntry(x *btreeNode[K, V]) (K, V) {
	for !x.leaf() {
		x = x.children[len(x.children)-1]
	}
	last := len(x.keys) - 1
	return x.keys[last], x.values[last]
}

// Search returns the value stored under key. Search runs in O(log n): a
// binary search in each of the O(log_t n) nodes on the path.
func (t *BTree[K, V]) Search(key K) (value V, ok bool) {
	for x := t.root; x != nil; {
		i, found := t.search(x, key)
		if found {
			return x.values[i], true
		}
		if x.leaf() {
			break
		}
		x = x.children[i]
	}
	return value, false
}

// Min returns the entry with the smallest key. Min runs in O(log_t n).
func (t *BTree[K, V]) Min() (key K, value V, ok bool) {
	if t.root == nil {
		return key, value, false
	}
	key, value = t.minEntry(t.root)
	return key, value, true
}

// Max returns the entry with the largest key. Max runs in O(log_t n).
func (t *BTree[K, V]) Max() (key K, value V, ok bool) {
	if t.root == nil {
		return key, value, false
	}
	key, value = t.maxEntry(t.root)
	return key, value, true
}

// Floor returns the entry with the largest key less than or equal to key.
// Floor runs in O(log n).
func (t *BTree[K, V]) Floor(key K) (k K, value V, ok bool) {
	for x := t.root; x != nil; {
		i, found := t.search(x, key)
		if found {
			return x.keys[i], x.values[i], true
		}
		if i > 0 {
			// The best so far: anything closer is under children[i].
			k, value, ok = x.keys[i-1], x.values[i-1], true
		}
		if x.leaf() {
			break
		}
		x = x.children[i]
	}
	return k, value, ok
}

// Ceiling returns the entry with the smallest key greater than or equal to
// key. Ceiling runs in O(log n).
func (t *BTree[K, V]) Ceiling(key K) (k K, value V, ok bool) {
	for x := t.root; x != nil; {
		i, found := t.search(x, key)
		if found {
			return x.keys[i], x.values[i], true
		}
		if i < len(x.keys) {
			k, value, ok = x.keys[i], x.values[i], true
		}
		if x.leaf() {
			break
		}
		x = x.children[i]
	}
	return k, value, ok
}

// Rank returns the number of keys less than key. Rank runs in
// O(t log_t n): it adds up the subtree sizes left of the search path.
func (t *BTree[K, V]) Rank(key K) int {
	rank := 0
	for x := t.root; x != nil; {
		i, found := t.search(x, key)
		for j := range i {
			rank += x.childSize(j) + 1
		}
		if found {
			return rank + x.childSize(i)
		}
		if x.leaf() {
			break
		}
		x = x.children[i]
	}
	return rank
}

// Select returns the entry with the i-th smallest key, counting from 0.
// Select runs in O(t log_t n).
func (t *BTree[K, V]) Select(i int) (key K, value V, ok bool) {
	if i < 0 || i >= t.Len() {
		return key, value, false
	}
	x := t.root
	for {
		j := 0
		for ; j < len(x.keys); j++ {
			size := x.childSize(j)
			if i < size {
				break
			}
			if i == size {
				return x.keys[j], x.values[j], true
			}
			i -= size + 1
		}
		x = x.children[j]
	}
}

// All yields the entries in key order. Walking all of them takes O(n).
func (t *BTree[K, V]) All() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		if t.root != nil {
			t.root.all(yield)
		}
	}
}

func (x *btreeNode[K, V]) all(yield func(K, V) bool) bool {
	for i := range x.keys {
		if !x.leaf() && !x.children[i].all(yield) {
			return false
		}
		if !yield(x.keys[i], x.values[i]) {
			return false
		}
	}
	return x.leaf() || x.children[len(x.keys)].all(yield)
}

// Backward yields the entries in reverse key order. Walking all of them
// takes O(n).
func (t *BTree[K, V]) Backward() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		if t.root != nil {
			t.root.backward(yield)
		}
	}
}

func (x *btreeNode[K, V]) backward(yield func(K, V) bool) bool {
	for i := len(x.keys) - 1; i >= 0; i-- {
		if !x.leaf() && !x.children[i+1].backward(yield) {
			return false
		}
		if !yield(x.keys[i], x.values[i]) {
			return false
		}
	}
	return x.leaf() || x.children[0].backward(yield)
}
