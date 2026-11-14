package matrix

import "fmt"

// Matrix is a grid of values addressed by row and column, both numbered from
// 0. String prints the grid like fmt prints a [][]T: [[1 2] [3 4]].
type Matrix[T any] interface {
	fmt.Stringer
	// At returns the value at (row, col). It panics if the position is out
	// of range.
	At(row, col int) T
	// Set stores value at (row, col). It panics if the position is out of
	// range.
	Set(row, col int, value T)
	// Rows returns the number of rows.
	Rows() int
	// Cols returns the number of columns.
	Cols() int
}
