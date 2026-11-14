// Package matrix defines Matrix, a two-dimensional grid of values addressed by
// row and column, and two implementations: DenseMatrix stores every cell in
// one row-major slice, and SparseMatrix is a dictionary of keys that stores
// only the non-zero cells, for large matrices that are mostly zero.
package matrix
