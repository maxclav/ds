package tree

import (
	"iter"

	"github.com/maxclav/ds/container"
)

// NaryTreeNode is a node of a NaryTree. Its fields are exported so a tree can
// be built by hand, like LeetCode's N-ary Node. Children are visited in slice
// order and nil entries are skipped.
type NaryTreeNode[T any] struct {
	Value    T
	Children []*NaryTreeNode[T]
}

// NaryTree (or N-ary tree) is a rooted tree in which a node can have any
// number of ordered children. Root and the nodes are exported and may change
// at any time, so the tree caches nothing: Len and Height walk it. The zero
// value is an empty tree ready to use.
//
// The nodes must form a tree: a node reachable twice is visited twice, and a
// cycle makes every walk endless. The traversals use an explicit stack or
// queue instead of recursion, so a degenerate tree (a long chain) is fine.
type NaryTree[T any] struct {
	Root *NaryTreeNode[T]
}

var _ Tree[int] = (*NaryTree[int])(nil)

// NewNaryTree returns a tree rooted at root, which may be nil for an empty
// tree. NewNaryTree runs in O(1).
func NewNaryTree[T any](root *NaryTreeNode[T]) *NaryTree[T] {
	return &NaryTree[T]{Root: root}
}

// Len returns the number of nodes. Len runs in O(n): it walks the tree,
// since the exported nodes can change behind its back.
func (t *NaryTree[T]) Len() int {
	n := 0
	for range t.PreOrder() {
		n++
	}
	return n
}

// Height returns the number of levels: 0 for an empty tree, 1 for a single
// node. Height runs in O(n): it walks the tree level by level.
func (t *NaryTree[T]) Height() int {
	h := 0
	for range t.levels {
		h++
	}
	return h
}

// Clear empties the tree by dropping its root. Clear runs in O(1).
func (t *NaryTree[T]) Clear() {
	t.Root = nil
}

// String formats the values level by level, like [[1] [2 3] [4]]. String
// runs in O(n).
func (t *NaryTree[T]) String() string {
	return container.String(t.LevelOrder())
}

// PreOrder yields every value in pre-order: a node, then the subtree of each
// child in order. A full walk runs in O(n) time and O(h) extra space, h being
// the height.
func (t *NaryTree[T]) PreOrder() iter.Seq[T] {
	return func(yield func(T) bool) { t.walk(true, yield) }
}

// PostOrder yields every value in post-order: the subtree of each child in
// order, then the node. A full walk runs in O(n) time and O(h) extra space, h
// being the height.
func (t *NaryTree[T]) PostOrder() iter.Seq[T] {
	return func(yield func(T) bool) { t.walk(false, yield) }
}

// LevelOrder yields the values one level at a time, from the root down and
// left to right within a level. Each level is a fresh slice the caller may
// keep. A full walk runs in O(n) time and O(w) extra space, w being the width
// of the widest level.
func (t *NaryTree[T]) LevelOrder() iter.Seq[[]T] {
	return func(yield func([]T) bool) {
		for level := range t.levels {
			values := make([]T, len(level))
			for i, n := range level {
				values[i] = n.Value
			}
			if !yield(values) {
				return
			}
		}
	}
}

// naryFrame is an entry of the explicit stack of a depth-first walk: a node
// and the index of its next child to visit.
type naryFrame[T any] struct {
	node *NaryTreeNode[T]
	next int
}

// walk visits the values depth first, in pre-order when pre is true and in
// post-order otherwise, until yield returns false. The stack holds one frame
// per node of the current path, hence O(h) extra space.
func (t *NaryTree[T]) walk(pre bool, yield func(T) bool) {
	if t.Root == nil {
		return
	}
	if pre && !yield(t.Root.Value) {
		return
	}
	stack := []naryFrame[T]{{node: t.Root}}
	for len(stack) > 0 {
		top := &stack[len(stack)-1]
		if top.next < len(top.node.Children) {
			child := top.node.Children[top.next]
			top.next++
			if child == nil {
				continue
			}
			if pre && !yield(child.Value) {
				return
			}
			stack = append(stack, naryFrame[T]{node: child})
			continue
		}
		// Every child is done: leave the node.
		node := top.node
		stack = stack[:len(stack)-1]
		if !pre && !yield(node.Value) {
			return
		}
	}
}

// levels yields the nodes one level at a time with a breadth-first walk. The
// yielded slices are internal: only LevelOrder and Height see them.
func (t *NaryTree[T]) levels(yield func([]*NaryTreeNode[T]) bool) {
	if t.Root == nil {
		return
	}
	level := []*NaryTreeNode[T]{t.Root}
	for len(level) > 0 {
		if !yield(level) {
			return
		}
		var next []*NaryTreeNode[T]
		for _, n := range level {
			for _, c := range n.Children {
				if c != nil {
					next = append(next, c)
				}
			}
		}
		level = next
	}
}
