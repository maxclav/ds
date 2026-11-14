package matrix

import (
	"math/rand/v2"
	"testing"
)

// addSeeds gives a fuzz target its seed corpus in the format differential
// decodes: a header byte (rows = b%8, cols = b/8%8) and 4-byte operations.
func addSeeds(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0, 0, 0, 0, 0})       // 0x0: every access is out of range
	f.Add([]byte{3 + 8*0, 7, 0, 0, 0}) // 3x0, then transpose to 0x3
	f.Add([]byte{
		2 + 8*3,    // 2x3
		0, 1, 1, 1, // Set(0, 0, 1)
		1, 2, 3, 2, // Set(1, 2, 2)
		5, 2, 3, 0, // At(1, 2)
		7, 0, 0, 0, // transpose to 3x2
		2, 3, 2, 3, // Set(2, 1, 3)
		3, 0, 1, 0, // Set(-1, 0, 0): out of range
		4, 1, 1, 0, // Set(0, 0, 0): back to zero
		7, 0, 0, 0, // transpose back to 2x3
	})
	rng := rand.New(rand.NewPCG(1, 2))
	for range 4 {
		seed := make([]byte, 1+4*100)
		for i := range seed {
			seed[i] = byte(rng.Uint32())
		}
		f.Add(seed)
	}
}

// FuzzDenseMatrix checks DenseMatrix against the [][]int model on operation
// sequences decoded by differential.
func FuzzDenseMatrix(f *testing.F) {
	addSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		differential(t, data, NewDenseMatrix[int], (*DenseMatrix[int]).Transpose, checkDense)
	})
}

// FuzzNewDenseMatrixFrom decodes data into a [][]int, ragged or not (each row
// is a length byte, length%5, followed by that many values), and checks that
// NewDenseMatrixFrom panics on ragged rows and otherwise copies every cell.
func FuzzNewDenseMatrixFrom(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0, 0, 0})                // three empty rows: 3x0
	f.Add([]byte{2, 1, 2, 2, 3, 4})       // [[1 2] [3 4]]
	f.Add([]byte{2, 1, 2, 1, 3})          // ragged: [[1 2] [3]]
	f.Add([]byte{0, 1, 7})                // ragged: [[] [7]]
	f.Add([]byte{3, 1, 2, 3, 3, 4, 5, 6}) // [[1 2 3] [4 5 6]]
	f.Fuzz(func(t *testing.T, data []byte) {
		var in [][]int
		for len(data) > 0 && len(in) < 8 {
			n := min(int(data[0]%5), len(data)-1)
			row := make([]int, n)
			for i := range n {
				row[i] = int(data[1+i])
			}
			in = append(in, row)
			data = data[1+n:]
		}
		cols := 0
		if len(in) > 0 {
			cols = len(in[0])
		}
		for _, row := range in {
			if len(row) != cols {
				mustPanic(t, "matrix: ragged rows", func() { NewDenseMatrixFrom(in) })
				return
			}
		}
		m := NewDenseMatrixFrom(in)
		m.checkInvariants(t)
		ref := newRef(len(in), cols)
		for r, row := range in {
			copy(ref.cells[r], row)
			clear(row) // m holds a copy: changing the input must not show
		}
		ref.check(t, m)
	})
}

// FuzzSparseMatrix checks SparseMatrix against the [][]int model on operation
// sequences decoded by differential, including NonZero and the order of All.
func FuzzSparseMatrix(f *testing.F) {
	addSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		differential(t, data, NewSparseMatrix[int], (*SparseMatrix[int]).Transpose, checkSparse)
	})
}
