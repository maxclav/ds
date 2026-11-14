package tree

import (
	"iter"

	"github.com/maxclav/ds/container"
)

// BinaryTreeNode is a node of a BinaryTree. Its fields are exported so a tree
// can be built by hand, like LeetCode's TreeNode. A nil child means none.
type BinaryTreeNode[T any] struct {
	Value       T
	Left, Right *BinaryTreeNode[T]
}

// BinaryTree is a rooted tree in which every node has at most two children,
// Left and Right. Root and the nodes are exported and may change at any time,
// so the tree caches nothing: Len and Height walk it. The zero value is an
// empty tree ready to use.
//
// The nodes must form a tree: a node reachable twice makes the walks disagree
// (PostOrder can visit it once where the others visit it twice), and a cycle
// makes every walk endless. The traversals use an explicit stack or queue
// instead of recursion, so a degenerate tree (a long chain) is fine.
type BinaryTree[T any] struct {
	Root *BinaryTreeNode[T]
}

var _ Tree[int] = (*BinaryTree[int])(nil)

// NewBinaryTree returns a tree rooted at root, which may be nil for an empty
// tree. NewBinaryTree runs in O(1).
func NewBinaryTree[T any](root *BinaryTreeNode[T]) *BinaryTree[T] {
	return &BinaryTree[T]{Root: root}
}

// Len returns the number of nodes. Len runs in O(n): it walks the tree,
// since the exported nodes can change behind its back.
func (t *BinaryTree[T]) Len() int {
	n := 0
	for range t.PreOrder() {
		n++
	}
	return n
}

// Height returns the number of levels: 0 for an empty tree, 1 for a single
// node. Height runs in O(n): it walks the tree level by level.
func (t *BinaryTree[T]) Height() int {
	h := 0
	for range t.levels {
		h++
	}
	return h
}

// Clear empties the tree by dropping its root. Clear runs in O(1).
func (t *BinaryTree[T]) Clear() {
	t.Root = nil
}

// String formats the values level by level, like [[1] [2 3] [4]]. String
// runs in O(n).
func (t *BinaryTree[T]) String() string {
	return container.String(t.LevelOrder())
}

// PreOrder yields every value in pre-order: a node, then its left subtree,
// then its right subtree. A full walk runs in O(n) time and O(h) extra space,
// h being the height.
func (t *BinaryTree[T]) PreOrder() iter.Seq[T] {
	return func(yield func(T) bool) {
		if t.Root == nil {
			return
		}
		stack := []*BinaryTreeNode[T]{t.Root}
		for len(stack) > 0 {
			n := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if !yield(n.Value) {
				return
			}
			// Push the right child first so the left subtree pops first.
			if n.Right != nil {
				stack = append(stack, n.Right)
			}
			if n.Left != nil {
				stack = append(stack, n.Left)
			}
		}
	}
}

// InOrder yields every value in in-order: the left subtree, then the node,
// then the right subtree. On a binary search tree that is ascending order. A
// full walk runs in O(n) time and O(h) extra space, h being the height.
func (t *BinaryTree[T]) InOrder() iter.Seq[T] {
	return func(yield func(T) bool) {
		var stack []*BinaryTreeNode[T]
		n := t.Root
		for n != nil || len(stack) > 0 {
			// Go as far left as possible, remembering the path.
			for n != nil {
				stack = append(stack, n)
				n = n.Left
			}
			n = stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if !yield(n.Value) {
				return
			}
			n = n.Right
		}
	}
}

// PostOrder yields every value in post-order: the left subtree, then the
// right subtree, then the node. A full walk runs in O(n) time and O(h) extra
// space, h being the height.
func (t *BinaryTree[T]) PostOrder() iter.Seq[T] {
	return func(yield func(T) bool) {
		var stack []*BinaryTreeNode[T]
		var last *BinaryTreeNode[T] // the node yielded last
		n := t.Root
		for n != nil || len(stack) > 0 {
			if n != nil {
				stack = append(stack, n)
				n = n.Left
				continue
			}
			top := stack[len(stack)-1]
			// Walk the right subtree first, unless we just came back from it.
			if top.Right != nil && top.Right != last {
				n = top.Right
				continue
			}
			stack = stack[:len(stack)-1]
			if !yield(top.Value) {
				return
			}
			last = top
		}
	}
}

// LevelOrder yields the values one level at a time, from the root down and
// left to right within a level. Each level is a fresh slice the caller may
// keep. A full walk runs in O(n) time and O(w) extra space, w being the width
// of the widest level.
func (t *BinaryTree[T]) LevelOrder() iter.Seq[[]T] {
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

// levels yields the nodes one level at a time with a breadth-first walk. The
// yielded slices are internal: only LevelOrder and Height see them.
func (t *BinaryTree[T]) levels(yield func([]*BinaryTreeNode[T]) bool) {
	if t.Root == nil {
		return
	}
	level := []*BinaryTreeNode[T]{t.Root}
	for len(level) > 0 {
		if !yield(level) {
			return
		}
		var next []*BinaryTreeNode[T]
		for _, n := range level {
			if n.Left != nil {
				next = append(next, n.Left)
			}
			if n.Right != nil {
				next = append(next, n.Right)
			}
		}
		level = next
	}
}
