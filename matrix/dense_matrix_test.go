package matrix

import (
	"fmt"
	"math"
	"math/bits"
	"math/rand/v2"
	"testing"
)

func TestDenseMatrix(t *testing.T) {
	testMatrix(t, func(rows, cols int) Matrix[int] { return NewDenseMatrix[int](rows, cols) })
}

func TestDenseMatrixZeroValue(t *testing.T) {
	var m DenseMatrix[int]
	newRef(0, 0).check(t, &m)
	m.checkInvariants(t)
	mustPanic(t, errIndex, func() { m.At(0, 0) })
	mustPanic(t, errIndex, func() { m.Set(0, 0, 1) })
	newRef(0, 0).check(t, m.Transpose())
}

func TestNewDenseMatrixPanics(t *testing.T) {
	tests := []struct {
		name       string
		rows, cols int
		want       string
	}{
		{"negative rows", -1, 2, "matrix: negative dimension"},
		{"negative cols", 2, -1, "matrix: negative dimension"},
		{"both negative", -3, -3, "matrix: negative dimension"},
		{"product overflows", math.MaxInt, 2, "matrix: dimensions too large"},
		{"product wraps to zero", 1 << (bits.UintSize / 2), 1 << (bits.UintSize / 2), "matrix: dimensions too large"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mustPanic(t, tt.want, func() { NewDenseMatrix[int](tt.rows, tt.cols) })
		})
	}
}

func TestNewDenseMatrixFrom(t *testing.T) {
	tests := []struct {
		name       string
		in         [][]int
		rows, cols int
		want       string
	}{
		{"nil", nil, 0, 0, "[]"},
		{"no rows", [][]int{}, 0, 0, "[]"},
		{"empty rows", [][]int{{}, {}}, 2, 0, "[[] []]"},
		{"single cell", [][]int{{7}}, 1, 1, "[[7]]"},
		{"row vector", [][]int{{1, 2, 3}}, 1, 3, "[[1 2 3]]"},
		{"column vector", [][]int{{1}, {2}, {3}}, 3, 1, "[[1] [2] [3]]"},
		{"square", [][]int{{1, 2}, {3, 4}}, 2, 2, "[[1 2] [3 4]]"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := NewDenseMatrixFrom(tt.in)
			m.checkInvariants(t)
			if m.Rows() != tt.rows || m.Cols() != tt.cols {
				t.Fatalf("size = %dx%d, want %dx%d", m.Rows(), m.Cols(), tt.rows, tt.cols)
			}
			for r, row := range tt.in {
				for c, want := range row {
					if got := m.At(r, c); got != want {
						t.Errorf("At(%d, %d) = %d, want %d", r, c, got, want)
					}
				}
			}
			if got := m.String(); got != tt.want {
				t.Errorf("String() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestNewDenseMatrixFromCopies(t *testing.T) {
	in := [][]int{{1, 2}, {3, 4}}
	m := NewDenseMatrixFrom(in)
	in[0][0] = 99
	if got := m.At(0, 0); got != 1 {
		t.Errorf("At(0, 0) = %d after changing the input, want 1", got)
	}
	m.Set(1, 1, 42)
	if in[1][1] != 4 {
		t.Errorf("input changed to %d by Set, want 4", in[1][1])
	}
}

func TestNewDenseMatrixFromRagged(t *testing.T) {
	tests := []struct {
		name string
		in   [][]int
	}{
		{"short second row", [][]int{{1, 2}, {3}}},
		{"long second row", [][]int{{1}, {2, 3}}},
		{"empty then full", [][]int{{}, {1}}},
		{"short last row", [][]int{{1, 2}, {3, 4}, {5}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mustPanic(t, "matrix: ragged rows", func() { NewDenseMatrixFrom(tt.in) })
		})
	}
}

func TestDenseMatrixTranspose(t *testing.T) {
	tests := []struct {
		name     string
		in, want *DenseMatrix[int]
	}{
		{"empty", NewDenseMatrix[int](0, 0), NewDenseMatrix[int](0, 0)},
		{"no cols", NewDenseMatrix[int](3, 0), NewDenseMatrix[int](0, 3)},
		{"no rows", NewDenseMatrix[int](0, 3), NewDenseMatrix[int](3, 0)},
		{"single cell", NewDenseMatrixFrom([][]int{{5}}), NewDenseMatrixFrom([][]int{{5}})},
		{"row vector", NewDenseMatrixFrom([][]int{{1, 2, 3}}), NewDenseMatrixFrom([][]int{{1}, {2}, {3}})},
		{"square", NewDenseMatrixFrom([][]int{{1, 2}, {3, 4}}), NewDenseMatrixFrom([][]int{{1, 3}, {2, 4}})},
		{"wide", NewDenseMatrixFrom([][]int{{1, 2, 3}, {4, 5, 6}}), NewDenseMatrixFrom([][]int{{1, 4}, {2, 5}, {3, 6}})},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := tt.in.String()
			got := tt.in.Transpose()
			got.checkInvariants(t)
			if got.Rows() != tt.want.Rows() || got.Cols() != tt.want.Cols() || got.String() != tt.want.String() {
				t.Errorf("Transpose() = %dx%d %v, want %dx%d %v",
					got.Rows(), got.Cols(), got, tt.want.Rows(), tt.want.Cols(), tt.want)
			}
			if again := got.Transpose().String(); again != before {
				t.Errorf("Transpose twice = %v, want %v", again, before)
			}
			if after := tt.in.String(); after != before {
				t.Errorf("Transpose changed the matrix from %v to %v", before, after)
			}
		})
	}
}

func TestDenseMatrixTransposeIsACopy(t *testing.T) {
	m := NewDenseMatrixFrom([][]int{{1, 2}, {3, 4}})
	tr := m.Transpose()
	tr.Set(0, 1, 99)
	m.Set(1, 1, -1)
	if got := m.String(); got != "[[1 2] [3 -1]]" {
		t.Errorf("m = %v, want [[1 2] [3 -1]]", got)
	}
	if got := tr.String(); got != "[[1 99] [2 4]]" {
		t.Errorf("transpose = %v, want [[1 99] [2 4]]", got)
	}
}

func TestDenseMatrixStringMatchesFmt(t *testing.T) {
	tests := []struct {
		name string
		got  string
		in   any
	}{
		{"strings", NewDenseMatrixFrom([][]string{{"a", "b"}, {"c", ""}}).String(), [][]string{{"a", "b"}, {"c", ""}}},
		{"floats", NewDenseMatrixFrom([][]float64{{1.5, 0}, {-2, 1e21}}).String(), [][]float64{{1.5, 0}, {-2, 1e21}}},
		{"bools", NewDenseMatrixFrom([][]bool{{true, false}}).String(), [][]bool{{true, false}}},
		{"structs", NewDenseMatrixFrom([][]struct{ X int }{{{1}, {2}}}).String(), [][]struct{ X int }{{{1}, {2}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if want := fmt.Sprint(tt.in); tt.got != want {
				t.Errorf("String() = %q, want %q", tt.got, want)
			}
		})
	}
}

func TestDenseMatrixRandom(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	for range 100 {
		data := make([]byte, 1+4*200)
		for i := range data {
			data[i] = byte(rng.Uint32())
		}
		differential(t, data, NewDenseMatrix[int], (*DenseMatrix[int]).Transpose, checkDense)
	}
}

// checkDense is the differential check of DenseMatrix: its layout invariant.
func checkDense(t *testing.T, m *DenseMatrix[int], _ *refMatrix) {
	t.Helper()
	m.checkInvariants(t)
}

// checkInvariants fails t unless the dimensions are non-negative and the
// row-major slice holds exactly rows*cols cells.
func (m *DenseMatrix[T]) checkInvariants(t *testing.T) {
	t.Helper()
	if m.rows < 0 || m.cols < 0 || len(m.data) != m.rows*m.cols {
		t.Fatalf("broken layout: %dx%d matrix with %d cells", m.rows, m.cols, len(m.data))
	}
}
