package heap

import "github.com/maxclav/ds/container"

// Heap gives back its values smallest first, by its compare function.
type Heap[T any] interface {
	container.Container
	Push(value T)
	Pop() (value T, ok bool)
	Peek() (value T, ok bool)
}

// mustCompare panics if compare is nil, so a missing compare function fails
// in the constructor rather than on a later Push.
func mustCompare[T any](compare func(a, b T) int) {
	if compare == nil {
		panic("heap: nil compare function")
	}
}
