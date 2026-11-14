package searchtree

import (
	"cmp"
	"fmt"
	"iter"
	"slices"

	"github.com/maxclav/ds/container"
)

// BPlusTree is a B+ tree of order m: the entries live only in the leaves,
// which are linked both ways in key order, and the internal nodes hold
// separator keys that route a search down to the right leaf. Every node but
// the root has between ceil(m/2) and m children (internal) or between
// floor(m/2) and m-1 entries (leaf), and all leaves are at the same depth.
//
// Child i of an internal node holds the keys k with
// keys[i-1] <= k < keys[i]. Insert splits an overflowing node on the way
// back up and Delete fixes an underflowing one by borrowing from a sibling
// or merging with it. Each internal node also stores the number of entries
// in its subtree, which gives Rank and Select.
//
// Because the leaves form a doubly linked list, All and Backward walk the
// leaf chain without touching the internal nodes, which is why databases
// favor B+ trees for range scans. Operations cost O(m log_m n): O(log n) for
// a fixed order.
//
// The zero value is not usable: create a BPlusTree with NewBPlusTree or
// NewBPlusTreeFunc.
type BPlusTree[K, V any] struct {
	root    *bplusNode[K, V] // nil when the tree is empty
	order   int              // the maximum number of children m
	compare func(a, b K) int
}

type bplusNode[K, V any] struct {
	// keys holds the entries' keys in a leaf and the separators in an
	// internal node.
	keys       []K
	values     []V                // leaf only, values[i] goes with keys[i]
	children   []*bplusNode[K, V] // internal only, len(keys)+1 of them
	prev, next *bplusNode[K, V]   // leaf only, the neighbor leaves
	size       int                // entries in the subtree rooted here
	leaf       bool
}

var _ SearchTree[int, string] = (*BPlusTree[int, string])(nil)

// NewBPlusTree returns an empty BPlusTree of the given order (maximum number
// of children), ordered by cmp.Compare. It panics if order is less than 3.
func NewBPlusTree[K cmp.Ordered, V any](order int) *BPlusTree[K, V] {
	return NewBPlusTreeFunc[K, V](order, cmp.Compare[K])
}

// NewBPlusTreeFunc returns an empty BPlusTree of the given order (maximum
// number of children), ordered by compare, which returns a negative number,
// zero or a positive number like cmp.Compare. It panics if order is less
// than 3.
func NewBPlusTreeFunc[K, V any](order int, compare func(a, b K) int) *BPlusTree[K, V] {
	if order < 3 {
		panic(fmt.Sprintf("searchtree: B+ tree order %d is less than 3", order))
	}
	mustCompare(compare)
	return &BPlusTree[K, V]{order: order, compare: compare}
}

// Len returns the number of entries. Len runs in O(1).
func (t *BPlusTree[K, V]) Len() int {
	if t.root == nil {
		return 0
	}
	return t.root.size
}

// Clear removes every entry. Clear runs in O(1).
func (t *BPlusTree[K, V]) Clear() { t.root = nil }

// String formats the entries in key order like a map: map[1:a 2:b].
// String runs in O(n).
func (t *BPlusTree[K, V]) String() string { return container.String2(t.All()) }

// childIndex returns the index of the child of the internal node x whose
// range holds key: the number of separators less than or equal to key.
func (t *BPlusTree[K, V]) childIndex(x *bplusNode[K, V], key K) int {
	i, found := slices.BinarySearchFunc(x.keys, key, t.compare)
	if found {
		i++
	}
	return i
}

// findLeaf walks down to the leaf whose range holds key.
func (t *BPlusTree[K, V]) findLeaf(key K) *bplusNode[K, V] {
	x := t.root
	for x != nil && !x.leaf {
		x = x.children[t.childIndex(x, key)]
	}
	return x
}

// Insert adds key with value, replacing the value if key is already present.
// Insert runs in O(m log_m n).
func (t *BPlusTree[K, V]) Insert(key K, value V) {
	if t.root == nil {
		t.root = &bplusNode[K, V]{keys: []K{key}, values: []V{value}, size: 1, leaf: true}
		return
	}
	_, sep, right := t.insert(t.root, key, value)
	if right != nil {
		// The root split: the tree grows one level taller.
		left := t.root
		t.root = &bplusNode[K, V]{
			keys:     []K{sep},
			children: []*bplusNode[K, V]{left, right},
			size:     left.size + right.size,
		}
	}
}

// insert adds key to the subtree x and reports whether a new entry was
// added (false when an existing value was replaced). When x overflows it
// splits, and insert also returns the new right sibling together with the
// separator key the parent must place before it.
func (t *BPlusTree[K, V]) insert(x *bplusNode[K, V], key K, value V) (added bool, sep K, right *bplusNode[K, V]) {
	if x.leaf {
		i, found := slices.BinarySearchFunc(x.keys, key, t.compare)
		if found {
			x.values[i] = value
			return false, sep, nil
		}
		x.keys = slices.Insert(x.keys, i, key)
		x.values = slices.Insert(x.values, i, value)
		x.size++
		if len(x.keys) < t.order {
			return true, sep, nil
		}
		sep, right = t.splitLeaf(x)
		return true, sep, right
	}
	i := t.childIndex(x, key)
	added, sep, right = t.insert(x.children[i], key, value)
	if added {
		x.size++
	}
	if right == nil {
		return added, sep, nil
	}
	x.keys = slices.Insert(x.keys, i, sep)
	x.children = slices.Insert(x.children, i+1, right)
	if len(x.children) <= t.order {
		return added, sep, nil
	}
	sep, right = t.splitInternal(x)
	return added, sep, right
}

// splitLeaf moves the upper half of the overfull leaf x (m entries) into a
// new leaf linked right after it. The separator is a copy of the new leaf's
// first key: in a B+ tree every key stays in a leaf.
func (t *BPlusTree[K, V]) splitLeaf(x *bplusNode[K, V]) (K, *bplusNode[K, V]) {
	mid := len(x.keys) / 2
	right := &bplusNode[K, V]{
		keys:   slices.Clone(x.keys[mid:]),
		values: slices.Clone(x.values[mid:]),
		leaf:   true,
		prev:   x,
		next:   x.next,
	}
	if x.next != nil {
		x.next.prev = right
	}
	x.next = right
	clear(x.keys[mid:])
	clear(x.values[mid:])
	x.keys, x.values = x.keys[:mid], x.values[:mid]
	right.size, x.size = len(right.keys), len(x.keys)
	return right.keys[0], right
}

// splitInternal splits the overfull internal node x (m+1 children): the
// upper half of the children moves to a new node and the separator between
// the halves moves up to the parent.
func (t *BPlusTree[K, V]) splitInternal(x *bplusNode[K, V]) (K, *bplusNode[K, V]) {
	mid := (len(x.children) + 1) / 2 // children kept in x
	sep := x.keys[mid-1]
	right := &bplusNode[K, V]{
		keys:     slices.Clone(x.keys[mid:]),
		children: slices.Clone(x.children[mid:]),
	}
	for _, c := range right.children {
		right.size += c.size
	}
	clear(x.keys[mid-1:])
	clear(x.children[mid:])
	x.keys, x.children = x.keys[:mid-1], x.children[:mid]
	x.size -= right.size
	return sep, right
}

// Delete removes key and reports whether it was present. Delete runs in
// O(m log_m n).
func (t *BPlusTree[K, V]) Delete(key K) bool {
	if t.root == nil || !t.delete(t.root, key) {
		return false
	}
	switch {
	case t.root.leaf && len(t.root.keys) == 0:
		t.root = nil
	case !t.root.leaf && len(t.root.children) == 1:
		// The root lost its last separator: the tree gets one level shorter.
		t.root = t.root.children[0]
	}
	return true
}

// delete removes key from the subtree x and fixes any child left with too
// few entries.
func (t *BPlusTree[K, V]) delete(x *bplusNode[K, V], key K) bool {
	if x.leaf {
		i, found := slices.BinarySearchFunc(x.keys, key, t.compare)
		if !found {
			return false
		}
		x.keys = slices.Delete(x.keys, i, i+1)
		x.values = slices.Delete(x.values, i, i+1)
		x.size--
		return true
	}
	i := t.childIndex(x, key)
	if !t.delete(x.children[i], key) {
		return false
	}
	x.size--
	if t.underflow(x.children[i]) {
		t.rebalance(x, i)
	}
	return true
}

// minLeaf is the fewest entries a non-root leaf may hold, floor(m/2), and
// minChildren the fewest children of a non-root internal node, ceil(m/2).
func (t *BPlusTree[K, V]) minLeaf() int     { return t.order / 2 }
func (t *BPlusTree[K, V]) minChildren() int { return (t.order + 1) / 2 }

func (t *BPlusTree[K, V]) underflow(x *bplusNode[K, V]) bool {
	if x.leaf {
		return len(x.keys) < t.minLeaf()
	}
	return len(x.children) < t.minChildren()
}

// canLend reports whether x stays legal after giving one entry or child away.
func (t *BPlusTree[K, V]) canLend(x *bplusNode[K, V]) bool {
	if x.leaf {
		return len(x.keys) > t.minLeaf()
	}
	return len(x.children) > t.minChildren()
}

// rebalance fixes x.children[i], which has one entry or child too few:
// borrow from a sibling that can spare one, or else merge with a sibling.
func (t *BPlusTree[K, V]) rebalance(x *bplusNode[K, V], i int) {
	switch {
	case i > 0 && t.canLend(x.children[i-1]):
		t.borrowFromLeft(x, i)
	case i+1 < len(x.children) && t.canLend(x.children[i+1]):
		t.borrowFromRight(x, i)
	case i > 0:
		t.mergeChildren(x, i-1)
	default:
		t.mergeChildren(x, i)
	}
}

// borrowFromLeft moves the last entry (or child) of children[i-1] to the
// front of children[i] and updates the separator between them.
func (t *BPlusTree[K, V]) borrowFromLeft(x *bplusNode[K, V], i int) {
	left, c := x.children[i-1], x.children[i]
	last := len(left.keys) - 1
	if c.leaf {
		c.keys = slices.Insert(c.keys, 0, left.keys[last])
		c.values = slices.Insert(c.values, 0, left.values[last])
		left.keys = slices.Delete(left.keys, last, last+1)
		left.values = slices.Delete(left.values, last, last+1)
		left.size--
		c.size++
		x.keys[i-1] = c.keys[0]
		return
	}
	// The separator comes down in front of c and the left sibling's last
	// key goes up to replace it.
	child := left.children[last+1]
	c.keys = slices.Insert(c.keys, 0, x.keys[i-1])
	c.children = slices.Insert(c.children, 0, child)
	x.keys[i-1] = left.keys[last]
	left.keys = slices.Delete(left.keys, last, last+1)
	left.children = slices.Delete(left.children, last+1, last+2)
	left.size -= child.size
	c.size += child.size
}

// borrowFromRight moves the first entry (or child) of children[i+1] to the
// end of children[i] and updates the separator between them.
func (t *BPlusTree[K, V]) borrowFromRight(x *bplusNode[K, V], i int) {
	c, right := x.children[i], x.children[i+1]
	if c.leaf {
		c.keys = append(c.keys, right.keys[0])
		c.values = append(c.values, right.values[0])
		right.keys = slices.Delete(right.keys, 0, 1)
		right.values = slices.Delete(right.values, 0, 1)
		right.size--
		c.size++
		x.keys[i] = right.keys[0]
		return
	}
	child := right.children[0]
	c.keys = append(c.keys, x.keys[i])
	c.children = append(c.children, child)
	x.keys[i] = right.keys[0]
	right.keys = slices.Delete(right.keys, 0, 1)
	right.children = slices.Delete(right.children, 0, 1)
	right.size -= child.size
	c.size += child.size
}

// mergeChildren merges children[i+1] into children[i] and drops the
// separator between them. Leaves simply concatenate and unlink the right
// leaf from the chain; internal nodes pull the separator down between the
// two halves.
func (t *BPlusTree[K, V]) mergeChildren(x *bplusNode[K, V], i int) {
	left, right := x.children[i], x.children[i+1]
	if left.leaf {
		left.keys = append(left.keys, right.keys...)
		left.values = append(left.values, right.values...)
		left.next = right.next
		if right.next != nil {
			right.next.prev = left
		}
	} else {
		left.keys = append(append(left.keys, x.keys[i]), right.keys...)
		left.children = append(left.children, right.children...)
	}
	left.size += right.size
	x.keys = slices.Delete(x.keys, i, i+1)
	x.children = slices.Delete(x.children, i+1, i+2)
}

// first and last return the leftmost and rightmost leaves.
func (t *BPlusTree[K, V]) first() *bplusNode[K, V] {
	x := t.root
	for x != nil && !x.leaf {
		x = x.children[0]
	}
	return x
}

func (t *BPlusTree[K, V]) last() *bplusNode[K, V] {
	x := t.root
	for x != nil && !x.leaf {
		x = x.children[len(x.children)-1]
	}
	return x
}

// Search returns the value stored under key. Search runs in O(log n): a
// binary search in each node on the path down to the leaf.
func (t *BPlusTree[K, V]) Search(key K) (value V, ok bool) {
	x := t.findLeaf(key)
	if x == nil {
		return value, false
	}
	if i, found := slices.BinarySearchFunc(x.keys, key, t.compare); found {
		return x.values[i], true
	}
	return value, false
}

// Min returns the entry with the smallest key. Min runs in O(log_m n).
func (t *BPlusTree[K, V]) Min() (key K, value V, ok bool) {
	x := t.first()
	if x == nil {
		return key, value, false
	}
	return x.keys[0], x.values[0], true
}

// Max returns the entry with the largest key. Max runs in O(log_m n).
func (t *BPlusTree[K, V]) Max() (key K, value V, ok bool) {
	x := t.last()
	if x == nil {
		return key, value, false
	}
	n := len(x.keys) - 1
	return x.keys[n], x.values[n], true
}

// Floor returns the entry with the largest key less than or equal to key.
// When the leaf that would hold key has nothing small enough, the answer is
// the last entry of the previous leaf. Floor runs in O(log n).
func (t *BPlusTree[K, V]) Floor(key K) (k K, value V, ok bool) {
	x := t.findLeaf(key)
	if x == nil {
		return k, value, false
	}
	i, found := slices.BinarySearchFunc(x.keys, key, t.compare)
	if found {
		return x.keys[i], x.values[i], true
	}
	if i == 0 {
		if x = x.prev; x == nil {
			return k, value, false
		}
		i = len(x.keys)
	}
	return x.keys[i-1], x.values[i-1], true
}

// Ceiling returns the entry with the smallest key greater than or equal to
// key. When the leaf that would hold key has nothing large enough, the
// answer is the first entry of the next leaf. Ceiling runs in O(log n).
func (t *BPlusTree[K, V]) Ceiling(key K) (k K, value V, ok bool) {
	x := t.findLeaf(key)
	if x == nil {
		return k, value, false
	}
	i, _ := slices.BinarySearchFunc(x.keys, key, t.compare)
	if i == len(x.keys) {
		if x = x.next; x == nil {
			return k, value, false
		}
		i = 0
	}
	return x.keys[i], x.values[i], true
}

// Rank returns the number of keys less than key. Rank runs in O(m log_m n):
// it adds up the sizes of the subtrees left of the search path.
func (t *BPlusTree[K, V]) Rank(key K) int {
	rank := 0
	x := t.root
	for x != nil && !x.leaf {
		i := t.childIndex(x, key)
		for _, c := range x.children[:i] {
			rank += c.size
		}
		x = x.children[i]
	}
	if x != nil {
		i, _ := slices.BinarySearchFunc(x.keys, key, t.compare)
		rank += i
	}
	return rank
}

// Select returns the entry with the i-th smallest key, counting from 0.
// Select runs in O(m log_m n).
func (t *BPlusTree[K, V]) Select(i int) (key K, value V, ok bool) {
	if i < 0 || i >= t.Len() {
		return key, value, false
	}
	x := t.root
	for !x.leaf {
		j := 0
		for i >= x.children[j].size {
			i -= x.children[j].size
			j++
		}
		x = x.children[j]
	}
	return x.keys[i], x.values[i], true
}

// All yields the entries in key order by walking the leaf chain from the
// leftmost leaf. Walking all of them takes O(n).
func (t *BPlusTree[K, V]) All() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		for x := t.first(); x != nil; x = x.next {
			for i, k := range x.keys {
				if !yield(k, x.values[i]) {
					return
				}
			}
		}
	}
}

// Backward yields the entries in reverse key order by walking the leaf chain
// backward from the rightmost leaf. Walking all of them takes O(n).
func (t *BPlusTree[K, V]) Backward() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		for x := t.last(); x != nil; x = x.prev {
			for i := len(x.keys) - 1; i >= 0; i-- {
				if !yield(x.keys[i], x.values[i]) {
					return
				}
			}
		}
	}
}
