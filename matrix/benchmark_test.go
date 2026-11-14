package matrix

import (
	"math/rand/v2"
	"testing"
)

const (
	benchN = 256       // DenseMatrix side
	benchM = 1_000_000 // SparseMatrix side
	benchK = 10_000    // SparseMatrix stored cells
)

func BenchmarkNewDenseMatrix(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		NewDenseMatrix[float64](benchN, benchN)
	}
}

func BenchmarkDenseMatrixSet(b *testing.B) {
	m := NewDenseMatrix[float64](benchN, benchN)
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		m.Set(i%benchN, i/benchN%benchN, float64(i))
		i++
	}
}

func BenchmarkDenseMatrixAt(b *testing.B) {
	m := NewDenseMatrix[float64](benchN, benchN)
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		m.At(i%benchN, i/benchN%benchN)
		i++
	}
}

func BenchmarkDenseMatrixTranspose(b *testing.B) {
	m := NewDenseMatrix[float64](benchN, benchN)
	b.ReportAllocs()
	for b.Loop() {
		m.Transpose()
	}
}

func BenchmarkDenseMatrixString(b *testing.B) {
	m := NewDenseMatrix[int](32, 32)
	b.ReportAllocs()
	for b.Loop() {
		_ = m.String()
	}
}

// benchPositions returns benchK random positions in a benchM x benchM matrix.
func benchPositions() []Position {
	rng := rand.New(rand.NewPCG(1, 2))
	ps := make([]Position, benchK)
	for i := range ps {
		ps[i] = Position{rng.IntN(benchM), rng.IntN(benchM)}
	}
	return ps
}

// benchSparse returns a benchM x benchM matrix holding a value at every ps.
func benchSparse(ps []Position) *SparseMatrix[float64] {
	m := NewSparseMatrix[float64](benchM, benchM)
	for i, p := range ps {
		m.Set(p.Row, p.Col, float64(i+1))
	}
	return m
}

func BenchmarkSparseMatrixSet(b *testing.B) {
	ps := benchPositions()
	m := NewSparseMatrix[float64](benchM, benchM)
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		p := ps[i%len(ps)]
		m.Set(p.Row, p.Col, float64(i+1))
		i++
	}
}

func BenchmarkSparseMatrixAt(b *testing.B) {
	ps := benchPositions()
	m := benchSparse(ps)
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		p := ps[i%len(ps)]
		m.At(p.Row, p.Col)
		i++
	}
}

func BenchmarkSparseMatrixTranspose(b *testing.B) {
	m := benchSparse(benchPositions())
	b.ReportAllocs()
	for b.Loop() {
		m.Transpose()
	}
}

func BenchmarkSparseMatrixAll(b *testing.B) {
	m := benchSparse(benchPositions())
	b.ReportAllocs()
	for b.Loop() {
		for range m.All() {
		}
	}
}
