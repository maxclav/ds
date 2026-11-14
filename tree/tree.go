package tree

import (
	"iter"

	"github.com/maxclav/ds/container"
)

// Tree is a rooted tree. Len counts nodes.
type Tree[T any] interface {
	container.Container
	// PreOrder yields every value, each node before its children.
	PreOrder() iter.Seq[T]
	// PostOrder yields every value, each node after its children.
	PostOrder() iter.Seq[T]
	// LevelOrder yields the values one level at a time, from the root down.
	LevelOrder() iter.Seq[[]T]
	// Height returns the number of levels (0 for an empty tree).
	Height() int
}
