package matrix

import (
	"fmt"
	"testing"
)

const errIndex = "matrix: index out of range"

// testMatrix is the conformance suite every Matrix implementation runs.
// newMatrix must return a rows x cols matrix of zeros.
func testMatrix(t *testing.T, newMatrix func(rows, cols int) Matrix[int]) {
	t.Run("Empty", func(t *testing.T) {
		for _, d := range []struct{ rows, cols int }{{0, 0}, {0, 3}, {3, 0}, {1, 1}, {2, 3}, {4, 1}} {
			newRef(d.rows, d.cols).check(t, newMatrix(d.rows, d.cols))
		}
	})

	t.Run("SetAt", func(t *testing.T) {
		m, ref := newMatrix(3, 4), newRef(3, 4)
		for r := range 3 {
			for c := range 4 {
				m.Set(r, c, 10*r+c+1)
				ref.cells[r][c] = 10*r + c + 1
				ref.check(t, m)
			}
		}
		m.Set(1, 2, -7) // overwrite
		ref.cells[1][2] = -7
		ref.check(t, m)
		m.Set(2, 3, 0) // back to zero
		ref.cells[2][3] = 0
		ref.check(t, m)
		m.Set(2, 3, 5) // and set again
		ref.cells[2][3] = 5
		ref.check(t, m)
	})

	t.Run("SetIsolated", func(t *testing.T) {
		for r := range 3 {
			for c := range 2 {
				m, ref := newMatrix(3, 2), newRef(3, 2)
				m.Set(r, c, 9)
				ref.cells[r][c] = 9
				ref.check(t, m)
			}
		}
	})

	t.Run("OutOfRange", func(t *testing.T) {
		tests := []struct{ rows, cols, row, col int }{
			{0, 0, 0, 0},
			{0, 3, 0, 0},
			{3, 0, 0, 0},
			{2, 3, -1, 0},
			{2, 3, 0, -1},
			{2, 3, 2, 0},
			{2, 3, 0, 3},
			{2, 3, 2, 3},
			{2, 3, 3, 2}, // swapped dimensions
			{2, 3, -1, -1},
		}
		for _, tt := range tests {
			m := newMatrix(tt.rows, tt.cols)
			mustPanic(t, errIndex, func() { m.At(tt.row, tt.col) })
			mustPanic(t, errIndex, func() { m.Set(tt.row, tt.col, 1) })
			newRef(tt.rows, tt.cols).check(t, m) // a failed Set changes nothing
		}
	})

	t.Run("String", func(t *testing.T) {
		tests := []struct {
			rows, cols int
			set        [][3]int // row, col, value
			want       string
		}{
			{0, 0, nil, "[]"},
			{0, 2, nil, "[]"},
			{2, 0, nil, "[[] []]"},
			{1, 1, [][3]int{{0, 0, 7}}, "[[7]]"},
			{2, 2, [][3]int{{0, 0, 1}, {0, 1, 2}, {1, 0, 3}, {1, 1, 4}}, "[[1 2] [3 4]]"},
			{2, 3, [][3]int{{0, 2, -1}, {1, 0, 5}}, "[[0 0 -1] [5 0 0]]"},
			{3, 1, [][3]int{{1, 0, 8}}, "[[0] [8] [0]]"},
		}
		for _, tt := range tests {
			m := newMatrix(tt.rows, tt.cols)
			for _, s := range tt.set {
				m.Set(s[0], s[1], s[2])
			}
			if got := m.String(); got != tt.want {
				t.Errorf("%dx%d String() = %q, want %q", tt.rows, tt.cols, got, tt.want)
			}
		}
	})
}

// refMatrix is the reference model of the differential tests: a plain
// [][]int. The dimensions are kept apart because a 0 x n grid has no row to
// measure n with.
type refMatrix struct {
	rows, cols int
	cells      [][]int
}

func newRef(rows, cols int) *refMatrix {
	cells := make([][]int, rows)
	for r := range cells {
		cells[r] = make([]int, cols)
	}
	return &refMatrix{rows, cols, cells}
}

func (ref *refMatrix) inRange(row, col int) bool {
	return row >= 0 && row < ref.rows && col >= 0 && col < ref.cols
}

func (ref *refMatrix) transpose() *refMatrix {
	t := newRef(ref.cols, ref.rows)
	for r, row := range ref.cells {
		for c, v := range row {
			t.cells[c][r] = v
		}
	}
	return t
}

// check fails t unless m has the dimensions, cells and String of ref.
func (ref *refMatrix) check(t *testing.T, m Matrix[int]) {
	t.Helper()
	if m.Rows() != ref.rows || m.Cols() != ref.cols {
		t.Fatalf("size = %dx%d, want %dx%d", m.Rows(), m.Cols(), ref.rows, ref.cols)
	}
	for r, row := range ref.cells {
		for c, want := range row {
			if got := m.At(r, c); got != want {
				t.Fatalf("At(%d, %d) = %d, want %d", r, c, got, want)
			}
		}
	}
	if got, want := m.String(), fmt.Sprint(ref.cells); got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
}

// differential decodes data into operations, applies each one to the matrix
// returned by newMatrix and to a refMatrix, and compares the two after every
// step with ref.check, then with check (the implementation's own invariants).
//
// data is a header byte (rows = b%8, cols = b/8%8) followed by 4-byte
// operations [op, row, col, value]. The row byte maps to -1..rows and the col
// byte to -1..cols, so out-of-range positions, which must panic and change
// nothing, are frequent. Opcodes (op%8): 0 to 4 Set a value from 0 to 3 (so
// zeros are frequent), 5 and 6 At, 7 transpose. Only the first 200 operations
// are used, which keeps each run fast.
func differential[M Matrix[int]](t *testing.T, data []byte, newMatrix func(rows, cols int) M,
	transpose func(M) M, check func(*testing.T, M, *refMatrix)) {
	t.Helper()
	if len(data) == 0 {
		return
	}
	rows, cols := int(data[0]%8), int(data[0]/8%8)
	m, ref := newMatrix(rows, cols), newRef(rows, cols)
	data = data[1:]
	data = data[:min(len(data), 4*200)]
	for ; len(data) >= 4; data = data[4:] {
		op := data[0] % 8
		r, c := int(data[1])%(ref.rows+2)-1, int(data[2])%(ref.cols+2)-1
		v := int(data[3] % 4)
		switch {
		case op == 7:
			m, ref = transpose(m), ref.transpose()
		case !ref.inRange(r, c):
			mustPanic(t, errIndex, func() { m.At(r, c) })
			mustPanic(t, errIndex, func() { m.Set(r, c, v) })
		case op <= 4:
			m.Set(r, c, v)
			ref.cells[r][c] = v
		default:
			if got := m.At(r, c); got != ref.cells[r][c] {
				t.Fatalf("At(%d, %d) = %d, want %d", r, c, got, ref.cells[r][c])
			}
		}
		ref.check(t, m)
		check(t, m, ref)
	}
}

// mustPanic fails t unless f panics with the value want.
func mustPanic(t *testing.T, want string, f func()) {
	t.Helper()
	defer func() {
		if got := recover(); got != want {
			t.Errorf("panic = %v, want %q", got, want)
		}
	}()
	f()
}
