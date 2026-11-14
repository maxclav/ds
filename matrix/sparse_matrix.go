package matrix

import (
	"cmp"
	"fmt"
	"iter"
	"maps"
	"slices"
)

var _ Matrix[int] = (*SparseMatrix[int])(nil)

// Position is the location of a cell, with Row and Col numbered from 0.
// SparseMatrix uses it as its map key, and All yields it with each value.
type Position struct {
	Row, Col int
}

// SparseMatrix is a matrix that stores only its non-zero cells, as a
// dictionary of keys: a Go map from Position to value. A cell missing from the
// map holds the zero value of T, and setting a cell to the zero value deletes
// its entry, so memory is O(k) for k non-zero cells whatever the dimensions.
// Access is expected O(1). Use it for large matrices that are mostly zero
// (graph adjacency, finite-element systems); DenseMatrix is faster and smaller
// when most cells are non-zero.
//
// The zero value is an empty 0x0 matrix; use NewSparseMatrix for any other
// size.
type SparseMatrix[T comparable] struct {
	rows, cols int
	data       map[Position]T // non-zero cells only
}

// NewSparseMatrix returns a rows x cols matrix with every cell set to the zero
// value of T. It panics if rows or cols is negative. Nothing is allocated per
// cell, so the dimensions can be huge. NewSparseMatrix runs in O(1).
func NewSparseMatrix[T comparable](rows, cols int) *SparseMatrix[T] {
	checkDims(rows, cols)
	return &SparseMatrix[T]{rows: rows, cols: cols, data: make(map[Position]T)}
}

// At returns the value at (row, col), the zero value of T when no entry is
// stored there. It panics if the position is out of range. At runs in
// expected O(1).
func (m *SparseMatrix[T]) At(row, col int) T {
	checkIndex(row, col, m.rows, m.cols)
	return m.data[Position{row, col}]
}

// Set stores value at (row, col). Setting a value equal (==) to the zero value
// of T deletes the entry instead, so only non-zero cells are ever stored. It
// panics if the position is out of range. Set runs in expected amortized O(1).
func (m *SparseMatrix[T]) Set(row, col int, value T) {
	checkIndex(row, col, m.rows, m.cols)
	var zero T
	if value == zero {
		delete(m.data, Position{row, col})
		return
	}
	m.data[Position{row, col}] = value
}

// Rows returns the number of rows. Rows runs in O(1).
func (m *SparseMatrix[T]) Rows() int { return m.rows }

// Cols returns the number of columns. Cols runs in O(1).
func (m *SparseMatrix[T]) Cols() int { return m.cols }

// NonZero returns the number of stored (non-zero) cells. NonZero runs in O(1).
func (m *SparseMatrix[T]) NonZero() int { return len(m.data) }

// Transpose returns a new cols x rows matrix t with t.At(c, r) == m.At(r, c).
// m is left unchanged. Transpose runs in expected O(k) for k stored cells.
func (m *SparseMatrix[T]) Transpose() *SparseMatrix[T] {
	t := NewSparseMatrix[T](m.cols, m.rows)
	for p, v := range m.data {
		t.data[Position{p.Col, p.Row}] = v
	}
	return t
}

// All returns an iterator over the stored (non-zero) cells in row-major order:
// by row, then by column within a row. Iteration starts by sorting the stored
// positions, so a full pass runs in O(k log k) for k stored cells. A cell
// removed during iteration is skipped; a cell added is not yielded.
func (m *SparseMatrix[T]) All() iter.Seq2[Position, T] {
	return func(yield func(Position, T) bool) {
		for _, p := range slices.SortedFunc(maps.Keys(m.data), comparePositions) {
			v, ok := m.data[p]
			if !ok {
				continue
			}
			if !yield(p, v) {
				return
			}
		}
	}
}

// String formats the matrix like fmt prints a [][]T, zeros included:
// [[1 0] [0 4]]. String runs in O(rows*cols), so avoid it on huge matrices.
func (m *SparseMatrix[T]) String() string {
	grid := make([][]T, m.rows)
	for r := range grid {
		grid[r] = make([]T, m.cols)
	}
	for p, v := range m.data {
		grid[p.Row][p.Col] = v
	}
	return fmt.Sprint(grid)
}

// comparePositions orders positions by row, then by column (row-major order).
func comparePositions(a, b Position) int {
	return cmp.Or(cmp.Compare(a.Row, b.Row), cmp.Compare(a.Col, b.Col))
}
