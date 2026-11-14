package matrix

import (
	"fmt"
	"math"
)

var _ Matrix[int] = (*DenseMatrix[int])(nil)

// DenseMatrix is a matrix that stores every cell, row after row, in a single
// slice (row-major order): cell (r, c) lives at index r*cols + c. Access is
// O(1) and memory is O(rows*cols) whatever the values. Use it when most cells
// matter; for a large matrix that is mostly zero, SparseMatrix uses far less
// memory.
//
// The zero value is an empty 0x0 matrix; use NewDenseMatrix or
// NewDenseMatrixFrom for any other size.
type DenseMatrix[T any] struct {
	rows, cols int
	data       []T // row-major cells, len(data) == rows*cols
}

// NewDenseMatrix returns a rows x cols matrix with every cell set to the zero
// value of T. It panics if rows or cols is negative, or if rows*cols does not
// fit in an int. NewDenseMatrix runs in O(rows*cols).
func NewDenseMatrix[T any](rows, cols int) *DenseMatrix[T] {
	checkDims(rows, cols)
	if cols > 0 && rows > math.MaxInt/cols {
		panic("matrix: dimensions too large")
	}
	return &DenseMatrix[T]{rows: rows, cols: cols, data: make([]T, rows*cols)}
}

// NewDenseMatrixFrom returns a matrix holding a copy of rows: rows[r][c]
// becomes cell (r, c). Every row must have the same length, otherwise it
// panics. NewDenseMatrixFrom runs in O(rows*cols).
func NewDenseMatrixFrom[T any](rows [][]T) *DenseMatrix[T] {
	cols := 0
	if len(rows) > 0 {
		cols = len(rows[0])
	}
	m := NewDenseMatrix[T](len(rows), cols)
	for r, row := range rows {
		if len(row) != cols {
			panic("matrix: ragged rows")
		}
		copy(m.data[r*cols:], row)
	}
	return m
}

// At returns the value at (row, col). It panics if the position is out of
// range. At runs in O(1).
func (m *DenseMatrix[T]) At(row, col int) T {
	checkIndex(row, col, m.rows, m.cols)
	return m.data[row*m.cols+col]
}

// Set stores value at (row, col). It panics if the position is out of range.
// Set runs in O(1).
func (m *DenseMatrix[T]) Set(row, col int, value T) {
	checkIndex(row, col, m.rows, m.cols)
	m.data[row*m.cols+col] = value
}

// Rows returns the number of rows. Rows runs in O(1).
func (m *DenseMatrix[T]) Rows() int { return m.rows }

// Cols returns the number of columns. Cols runs in O(1).
func (m *DenseMatrix[T]) Cols() int { return m.cols }

// Transpose returns a new cols x rows matrix t with t.At(c, r) == m.At(r, c).
// m is left unchanged. Transpose runs in O(rows*cols).
func (m *DenseMatrix[T]) Transpose() *DenseMatrix[T] {
	t := NewDenseMatrix[T](m.cols, m.rows)
	for r := range m.rows {
		for c := range m.cols {
			t.data[c*m.rows+r] = m.data[r*m.cols+c]
		}
	}
	return t
}

// String formats the matrix like fmt prints a [][]T: [[1 2] [3 4]]. String
// runs in O(rows*cols).
func (m *DenseMatrix[T]) String() string {
	grid := make([][]T, m.rows)
	for r := range grid {
		grid[r] = m.data[r*m.cols : (r+1)*m.cols]
	}
	return fmt.Sprint(grid)
}

// checkDims panics if rows or cols is negative.
func checkDims(rows, cols int) {
	if rows < 0 || cols < 0 {
		panic("matrix: negative dimension")
	}
}

// checkIndex panics unless 0 <= row < rows and 0 <= col < cols.
func checkIndex(row, col, rows, cols int) {
	if row < 0 || row >= rows || col < 0 || col >= cols {
		panic("matrix: index out of range")
	}
}
