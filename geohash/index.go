package geohash

import (
	"cmp"
	"fmt"
	"slices"
)

// Index buckets points by their geohash at one fixed precision: a hash map
// from cell to the points inside it, each paired with a value. Nearby reads
// only the cells that Cover returns for the query circle, then keeps the
// points whose exact Distance is within the radius. Equal points and values
// may be added more than once.
//
// Choose the precision so that a cell is about as large as a typical query
// radius: smaller cells make Nearby read many cells, larger ones many points.
//
// The zero value is not usable: create one with NewIndex.
type Index[T comparable] struct {
	precision int
	cells     map[string][]point[T]
	n         int // number of points
}

type point[T comparable] struct {
	lat, lon float64
	value    T
}

// Hit is a point found by Index.Nearby: its position, its value and its
// distance from the query in meters.
type Hit[T any] struct {
	Lat, Lon float64
	Value    T
	Meters   float64
}

// NewIndex returns an empty index that buckets points by their geohash of
// the given precision. It panics if precision is not in 1 to 12. NewIndex
// runs in O(1).
func NewIndex[T comparable](precision int) *Index[T] {
	checkPrecision(precision)
	return &Index[T]{precision: precision, cells: make(map[string][]point[T])}
}

// Len returns the number of points. Len runs in O(1).
func (ix *Index[T]) Len() int { return ix.n }

// Clear removes every point and keeps the precision. Clear runs in O(1).
func (ix *Index[T]) Clear() {
	ix.cells = make(map[string][]point[T])
	ix.n = 0
}

// Add adds value at (lat, lon). It panics if lat is not in [-90, 90] or lon
// is not in [-180, 180] (NaN included). Add runs in O(p) amortized for
// precision p.
func (ix *Index[T]) Add(lat, lon float64, value T) {
	h := Encode(lat, lon, ix.precision)
	ix.cells[h] = append(ix.cells[h], point[T]{lat, lon, value})
	ix.n++
}

// Remove deletes one copy of value at exactly (lat, lon) and reports whether
// there was one. It panics like Add on invalid coordinates. Remove runs in
// O(p + b), where b is the number of points in the cell.
func (ix *Index[T]) Remove(lat, lon float64, value T) bool {
	h := Encode(lat, lon, ix.precision)
	bucket := ix.cells[h]
	i := slices.Index(bucket, point[T]{lat, lon, value})
	if i < 0 {
		return false
	}
	if len(bucket) == 1 {
		delete(ix.cells, h) // keep only non-empty cells in the map
	} else {
		ix.cells[h] = slices.Delete(bucket, i, i+1)
	}
	ix.n--
	return true
}

// Nearby returns the points within radiusMeters of (lat, lon) by Distance,
// nearest first; points at the same distance come in no particular order.
// It reads the k cells of Cover when k <= n and otherwise every point, which
// is cheaper then, so it is correct for any radius, across the antimeridian
// and around the poles. It panics if lat or lon is out of range, or
// radiusMeters is negative or NaN. Nearby runs in O(p min(k, n) + c +
// m log m) expected, where c is the number of points read and m the number
// returned.
func (ix *Index[T]) Nearby(lat, lon, radiusMeters float64) []Hit[T] {
	c := newCover(lat, lon, radiusMeters, ix.precision)
	var hits []Hit[T]
	scan := func(bucket []point[T]) {
		for _, p := range bucket {
			if d := Distance(lat, lon, p.lat, p.lon); d <= radiusMeters {
				hits = append(hits, Hit[T]{Lat: p.lat, Lon: p.lon, Value: p.value, Meters: d})
			}
		}
	}
	if c.atMost(ix.n) {
		// ponytail: one small string per cell read; build the key in a
		// reused []byte and look up ix.cells[string(key)] if it shows in
		// profiles.
		for h := range c.cells {
			scan(ix.cells[h])
		}
	} else {
		for _, bucket := range ix.cells {
			scan(bucket)
		}
	}
	slices.SortFunc(hits, func(a, b Hit[T]) int { return cmp.Compare(a.Meters, b.Meters) })
	return hits
}

// String returns the size of the index, like
// Index{precision: 5, points: 3, cells: 2}. String runs in O(1).
func (ix *Index[T]) String() string {
	return fmt.Sprintf("Index{precision: %d, points: %d, cells: %d}", ix.precision, ix.n, len(ix.cells))
}
