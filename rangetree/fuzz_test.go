package rangetree

import (
	"slices"
	"testing"
)

// FuzzRangeTree decodes data into a tree and a sequence of queries. The first
// byte is the number of points, the next two bytes per point are its
// coordinates, and every following group of five bytes is one operation (an
// opcode and a rectangle). Coordinates fall in [-8, 7] so duplicates and
// degenerate rectangles are common. Every result is checked against a linear
// scan.
func FuzzRangeTree(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0, 0, 0, 0, 15, 15})
	f.Add([]byte{1, 3, 3, 0, 3, 3, 3, 3, 1, 0, 0, 15, 15})
	f.Add([]byte{
		6, 1, 2, 3, 4, 3, 4, 9, 9, 0, 15, 8, 8,
		0, 0, 0, 15, 15,
		1, 3, 0, 3, 15,
		0, 0, 4, 15, 4,
		2, 0, 0, 15, 15,
		5, 0, 0, 15, 15,
		1, 9, 9, 2, 2,
	})
	f.Fuzz(func(t *testing.T, data []byte) {
		coord := func(b byte) int { return int(b%16) - 8 }
		n := 0
		if len(data) > 0 {
			n, data = int(data[0]), data[1:]
		}
		n = min(n, len(data)/2)
		pts := make([]Point[int], n)
		for i := range pts {
			pts[i] = Point[int]{coord(data[2*i]), coord(data[2*i+1])}
		}
		data = data[2*n:]

		tr := NewRangeTree(pts...)
		checkInvariants(t, tr)
		if tr.Len() != n {
			t.Fatalf("Len() = %d, want %d", tr.Len(), n)
		}
		want := slices.SortedFunc(slices.Values(pts), compareXY[int])
		if got := slices.Collect(tr.All()); !slices.Equal(got, want) {
			t.Fatalf("All() = %v, want %v", got, want)
		}

		for ; len(data) >= 5; data = data[5:] {
			op := data[0]
			r := rect{coord(data[1]), coord(data[2]), coord(data[3]), coord(data[4])}
			want := bruteQuery(pts, r)
			switch op % 3 {
			case 0:
				if got := sorted(tr.Query(r.minX, r.minY, r.maxX, r.maxY)); !slices.Equal(got, want) {
					t.Fatalf("Query(%v) = %v, want %v", r, got, want)
				}
			case 1:
				if got := tr.Count(r.minX, r.minY, r.maxX, r.maxY); got != len(want) {
					t.Fatalf("Count(%v) = %d, want %d", r, got, len(want))
				}
			case 2: // stop the iterator early
				limit, got := int(op/3)%8+1, 0
				for p := range tr.Query(r.minX, r.minY, r.maxX, r.maxY) {
					if !r.contains(p) {
						t.Fatalf("Query(%v) yielded %v", r, p)
					}
					if got++; got == limit {
						break
					}
				}
				if got != min(limit, len(want)) {
					t.Fatalf("Query(%v) with break after %d yielded %d points, want %d", r, limit, got, min(limit, len(want)))
				}
			}
		}
	})
}
