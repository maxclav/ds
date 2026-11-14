package matrix

import "fmt"

// Code written against Matrix works with every implementation.
func Example() {
	trace := func(m Matrix[int]) int {
		sum := 0
		for i := range min(m.Rows(), m.Cols()) {
			sum += m.At(i, i)
		}
		return sum
	}

	dense := NewDenseMatrixFrom([][]int{{1, 2}, {3, 4}})
	sparse := NewSparseMatrix[int](1000, 1000)
	sparse.Set(10, 10, 5)
	sparse.Set(999, 999, 6)
	fmt.Println(trace(dense), trace(sparse))
	// Output: 5 11
}

func ExampleNewDenseMatrix() {
	m := NewDenseMatrix[int](2, 3)
	m.Set(1, 2, 5)
	fmt.Println(m.Rows(), m.Cols())
	fmt.Println(m)
	// Output:
	// 2 3
	// [[0 0 0] [0 0 5]]
}

func ExampleNewDenseMatrixFrom() {
	m := NewDenseMatrixFrom([][]float64{{1, 2.5}, {3, 4}})
	fmt.Println(m.At(0, 1), m.At(1, 0))
	fmt.Println(m)
	// Output:
	// 2.5 3
	// [[1 2.5] [3 4]]
}

func ExampleDenseMatrix_Transpose() {
	m := NewDenseMatrixFrom([][]int{{1, 2, 3}, {4, 5, 6}})
	fmt.Println(m.Transpose())
	// Output: [[1 4] [2 5] [3 6]]
}

func ExampleNewSparseMatrix() {
	// Stored densely, this matrix would need 10^12 cells.
	m := NewSparseMatrix[int](1_000_000, 1_000_000)
	m.Set(0, 0, 1)
	m.Set(999_999, 999_999, 1)
	fmt.Println(m.NonZero(), m.At(999_999, 999_999), m.At(5, 5))
	// Output: 2 1 0
}

func ExampleSparseMatrix_Set() {
	m := NewSparseMatrix[string](2, 2)
	m.Set(0, 1, "x")
	fmt.Println(m.NonZero())
	m.Set(0, 1, "") // the zero value deletes the entry
	fmt.Println(m.NonZero())
	// Output:
	// 1
	// 0
}

func ExampleSparseMatrix_All() {
	m := NewSparseMatrix[int](3, 3)
	m.Set(2, 0, 7)
	m.Set(0, 2, 5)
	m.Set(0, 1, 4)
	for p, v := range m.All() {
		fmt.Printf("(%d, %d) = %d\n", p.Row, p.Col, v)
	}
	// Output:
	// (0, 1) = 4
	// (0, 2) = 5
	// (2, 0) = 7
}

func ExampleSparseMatrix_Transpose() {
	m := NewSparseMatrix[int](2, 3)
	m.Set(0, 2, 9)
	fmt.Println(m)
	fmt.Println(m.Transpose())
	// Output:
	// [[0 0 9] [0 0 0]]
	// [[0 0] [0 0] [9 0]]
}
