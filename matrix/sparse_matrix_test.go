package matrix

import (
	"math"
	"math/rand/v2"
	"slices"
	"testing"
)

func TestSparseMatrix(t *testing.T) {
	testMatrix(t, func(rows, cols int) Matrix[int] { return NewSparseMatrix[int](rows, cols) })
}

func TestSparseMatrixZeroValue(t *testing.T) {
	var m SparseMatrix[int]
	newRef(0, 0).check(t, &m)
	m.checkInvariants(t)
	if n := m.NonZero(); n != 0 {
		t.Errorf("NonZero() = %d, want 0", n)
	}
	if got := entries(&m); len(got) != 0 {
		t.Errorf("All() yielded %v, want nothing", got)
	}
	mustPanic(t, errIndex, func() { m.At(0, 0) })
	mustPanic(t, errIndex, func() { m.Set(0, 0, 1) })
	newRef(0, 0).check(t, m.Transpose())
}

func TestNewSparseMatrixPanics(t *testing.T) {
	tests := []struct {
		name       string
		rows, cols int
	}{
		{"negative rows", -1, 2},
		{"negative cols", 2, -1},
		{"both negative", math.MinInt, math.MinInt},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mustPanic(t, "matrix: negative dimension", func() { NewSparseMatrix[int](tt.rows, tt.cols) })
		})
	}
}

func TestSparseMatrixSet(t *testing.T) {
	tests := []struct {
		name string
		set  [][3]int // row, col, value
		want []entry
	}{
		{"nothing", nil, nil},
		{"one value", [][3]int{{1, 2, 5}}, []entry{{Position{1, 2}, 5}}},
		{"zero is not stored", [][3]int{{1, 2, 0}}, nil},
		{"zero deletes", [][3]int{{1, 2, 5}, {1, 2, 0}}, nil},
		{"overwrite", [][3]int{{1, 2, 5}, {1, 2, -3}}, []entry{{Position{1, 2}, -3}}},
		{"delete then set again", [][3]int{{0, 0, 1}, {0, 0, 0}, {0, 0, 2}}, []entry{{Position{0, 0}, 2}}},
		{"delete one of several", [][3]int{{0, 0, 1}, {2, 3, 2}, {1, 1, 3}, {2, 3, 0}},
			[]entry{{Position{0, 0}, 1}, {Position{1, 1}, 3}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := NewSparseMatrix[int](3, 4)
			for _, s := range tt.set {
				m.Set(s[0], s[1], s[2])
			}
			m.checkInvariants(t)
			if got := m.NonZero(); got != len(tt.want) {
				t.Errorf("NonZero() = %d, want %d", got, len(tt.want))
			}
			if got := entries(m); !slices.Equal(got, tt.want) {
				t.Errorf("All() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSparseMatrixSetString(t *testing.T) {
	m := NewSparseMatrix[string](2, 2)
	m.Set(0, 1, "x")
	m.Set(1, 0, "")
	if got := m.NonZero(); got != 1 {
		t.Errorf("NonZero() = %d, want 1", got)
	}
	m.Set(0, 1, "")
	if got := m.NonZero(); got != 0 {
		t.Errorf("NonZero() = %d after setting \"\", want 0", got)
	}
	m.checkInvariants(t)
}

func TestSparseMatrixAll(t *testing.T) {
	m := NewSparseMatrix[int](4, 4)
	// Set in a scrambled order: All must still yield row by row, column by column.
	for _, s := range [][3]int{{3, 0, 7}, {0, 3, 4}, {1, 1, 5}, {0, 0, 1}, {3, 3, 9}, {1, 0, 2}} {
		m.Set(s[0], s[1], s[2])
	}
	want := []entry{
		{Position{0, 0}, 1}, {Position{0, 3}, 4}, {Position{1, 0}, 2},
		{Position{1, 1}, 5}, {Position{3, 0}, 7}, {Position{3, 3}, 9},
	}
	if got := entries(m); !slices.Equal(got, want) {
		t.Fatalf("All() = %v, want %v", got, want)
	}

	t.Run("EarlyBreak", func(t *testing.T) {
		for stop := range len(want) {
			var got []entry
			for p, v := range m.All() {
				got = append(got, entry{p, v})
				if len(got) == stop+1 {
					break
				}
			}
			if !slices.Equal(got, want[:stop+1]) {
				t.Errorf("All() stopped after %d = %v, want %v", stop+1, got, want[:stop+1])
			}
		}
	})

	t.Run("Restartable", func(t *testing.T) {
		seq := m.All()
		for range 2 {
			var got []entry
			for p, v := range seq {
				got = append(got, entry{p, v})
			}
			if !slices.Equal(got, want) {
				t.Errorf("All() = %v, want %v", got, want)
			}
		}
	})

	t.Run("RemoveDuringIteration", func(t *testing.T) {
		c := NewSparseMatrix[int](2, 2)
		c.Set(0, 0, 1)
		c.Set(0, 1, 2)
		c.Set(1, 1, 3)
		var got []entry
		for p, v := range c.All() {
			got = append(got, entry{p, v})
			c.Set(0, 1, 0) // removes a cell not reached yet
			c.Set(1, 0, 8) // adds a cell: not yielded
		}
		want := []entry{{Position{0, 0}, 1}, {Position{1, 1}, 3}}
		if !slices.Equal(got, want) {
			t.Errorf("All() = %v, want %v", got, want)
		}
	})
}

func TestSparseMatrixTranspose(t *testing.T) {
	tests := []struct {
		name       string
		rows, cols int
		set        [][3]int // row, col, value
		want       string
	}{
		{"empty", 0, 0, nil, "[]"},
		{"no cols", 3, 0, nil, "[]"},
		{"no rows", 0, 3, nil, "[[] [] []]"},
		{"all zero", 2, 3, nil, "[[0 0] [0 0] [0 0]]"},
		{"wide", 2, 3, [][3]int{{0, 0, 1}, {0, 2, 3}, {1, 1, 5}}, "[[1 0] [0 5] [3 0]]"},
		{"tall", 3, 1, [][3]int{{2, 0, 4}}, "[[0 0 4]]"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := NewSparseMatrix[int](tt.rows, tt.cols)
			for _, s := range tt.set {
				m.Set(s[0], s[1], s[2])
			}
			before := m.String()
			tr := m.Transpose()
			tr.checkInvariants(t)
			if tr.Rows() != tt.cols || tr.Cols() != tt.rows {
				t.Errorf("Transpose() size = %dx%d, want %dx%d", tr.Rows(), tr.Cols(), tt.cols, tt.rows)
			}
			if got := tr.String(); got != tt.want {
				t.Errorf("Transpose() = %v, want %v", got, tt.want)
			}
			if tr.NonZero() != m.NonZero() {
				t.Errorf("Transpose().NonZero() = %d, want %d", tr.NonZero(), m.NonZero())
			}
			if again := tr.Transpose().String(); again != before {
				t.Errorf("Transpose twice = %v, want %v", again, before)
			}
			if tr.Rows() > 0 && tr.Cols() > 0 {
				tr.Set(0, 0, 42) // the transpose is a copy
			}
			if after := m.String(); after != before {
				t.Errorf("m changed from %v to %v", before, after)
			}
		})
	}
}

// TestSparseMatrixHuge shows the point of a sparse matrix: memory depends on
// the stored cells, not on the dimensions.
func TestSparseMatrixHuge(t *testing.T) {
	const n = math.MaxInt
	m := NewSparseMatrix[int](n, n)
	m.Set(0, 0, 1)
	m.Set(n-1, n-1, 2)
	m.Set(n-1, 0, 3)
	if m.Rows() != n || m.Cols() != n {
		t.Fatalf("size = %dx%d, want %dx%d", m.Rows(), m.Cols(), n, n)
	}
	if got := m.At(n-1, n-1); got != 2 {
		t.Errorf("At(n-1, n-1) = %d, want 2", got)
	}
	if got := m.At(12345, 67890); got != 0 {
		t.Errorf("At(12345, 67890) = %d, want 0", got)
	}
	want := []entry{{Position{0, 0}, 1}, {Position{n - 1, 0}, 3}, {Position{n - 1, n - 1}, 2}}
	if got := entries(m); !slices.Equal(got, want) {
		t.Errorf("All() = %v, want %v", got, want)
	}
	tr := m.Transpose()
	if got := tr.At(0, n-1); got != 3 {
		t.Errorf("Transpose().At(0, n-1) = %d, want 3", got)
	}
	m.checkInvariants(t)
	tr.checkInvariants(t)
}

func TestSparseMatrixRandom(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	for range 100 {
		data := make([]byte, 1+4*200)
		for i := range data {
			data[i] = byte(rng.Uint32())
		}
		differential(t, data, NewSparseMatrix[int], (*SparseMatrix[int]).Transpose, checkSparse)
	}
}

// entry is one stored cell as All yields it.
type entry struct {
	pos Position
	val int
}

// entries collects All into a slice.
func entries(m *SparseMatrix[int]) []entry {
	var es []entry
	for p, v := range m.All() {
		es = append(es, entry{p, v})
	}
	return es
}

// checkSparse is the differential check of SparseMatrix: its invariants,
// NonZero, and All yielding exactly the non-zero cells of ref in row-major
// order.
func checkSparse(t *testing.T, m *SparseMatrix[int], ref *refMatrix) {
	t.Helper()
	m.checkInvariants(t)
	var want []entry
	for r, row := range ref.cells {
		for c, v := range row {
			if v != 0 {
				want = append(want, entry{Position{r, c}, v})
			}
		}
	}
	if got := entries(m); !slices.Equal(got, want) {
		t.Fatalf("All() = %v, want %v", got, want)
	}
	if got := m.NonZero(); got != len(want) {
		t.Fatalf("NonZero() = %d, want %d", got, len(want))
	}
}

// checkInvariants fails t unless every stored entry lies inside the matrix
// and holds a non-zero value.
func (m *SparseMatrix[T]) checkInvariants(t *testing.T) {
	t.Helper()
	var zero T
	for p, v := range m.data {
		if p.Row < 0 || p.Row >= m.rows || p.Col < 0 || p.Col >= m.cols {
			t.Fatalf("entry %v outside the %dx%d matrix", p, m.rows, m.cols)
		}
		if v == zero {
			t.Fatalf("zero value stored at %v", p)
		}
	}
	if m.NonZero() != len(m.data) {
		t.Fatalf("NonZero() = %d, want %d", m.NonZero(), len(m.data))
	}
}
