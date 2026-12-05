package geohash

import (
	"cmp"
	"math"
	"math/rand/v2"
	"slices"
	"testing"
)

func TestIndex(t *testing.T) {
	ix := NewIndex[string](5)
	if ix.Len() != 0 || len(ix.Nearby(0, 0, 1e7)) != 0 {
		t.Fatalf("new index is not empty: %v", ix)
	}
	ix.Add(48.8395, 2.3522, "A")
	ix.Add(48.8683, 2.3522, "B")
	ix.Add(48.8566, 2.3864, "C")
	ix.Add(48.8566, 2.2429, "D")
	if got, want := ix.String(), "Index{precision: 5, points: 4, cells: 4}"; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
	if got := names(ix.Nearby(48.8566, 2.3522, 2000)); !slices.Equal(got, []string{"B", "A"}) {
		t.Errorf("Nearby 2 km = %v, want [B A]", got)
	}
	if got := names(ix.Nearby(48.8566, 2.3522, 1e7)); !slices.Equal(got, []string{"B", "A", "C", "D"}) {
		t.Errorf("Nearby 10000 km = %v, want [B A C D]", got)
	}
	if ix.Remove(48.8683, 2.3522, "A") || ix.Remove(48.8683, 2.3523, "B") {
		t.Errorf("Remove of an absent point = true")
	}
	if !ix.Remove(48.8683, 2.3522, "B") || ix.Remove(48.8683, 2.3522, "B") {
		t.Errorf("Remove(B) twice: want true, then false")
	}
	if ix.Len() != 3 || len(ix.cells) != 3 {
		t.Errorf("after Remove: %v, want 3 points in 3 cells", ix)
	}
	ix.Clear()
	if ix.Len() != 0 || len(ix.Nearby(48.8566, 2.3522, 1e7)) != 0 {
		t.Errorf("Clear left %v", ix)
	}
	ix.Add(0, 0, "E")
	if got := names(ix.Nearby(0, 0, 0)); !slices.Equal(got, []string{"E"}) {
		t.Errorf("after Clear, Nearby = %v, want [E]", got)
	}
}

func names(hits []Hit[string]) []string {
	var out []string
	for _, h := range hits {
		out = append(out, h.Value)
	}
	return out
}

func TestIndexDuplicates(t *testing.T) {
	ix := NewIndex[int](7)
	for range 3 {
		ix.Add(10, 20, 1)
	}
	ix.Add(10, 20, 2)
	if !ix.Remove(10, 20, 1) || ix.Len() != 3 {
		t.Fatalf("Remove one copy: %v", ix)
	}
	hits := ix.Nearby(10, 20, 0)
	if len(hits) != 3 || hits[0].Meters != 0 {
		t.Errorf("Nearby = %v, want 3 hits at 0 m", hits)
	}
}

// TestIndexEdges checks that Nearby finds points across the antimeridian and
// around the poles, where the cells of the query and the point are far apart
// in the grid.
func TestIndexEdges(t *testing.T) {
	tests := []struct {
		name               string
		lat, lon, radius   float64
		pointLat, pointLon float64
		precision          int
	}{
		{"east of the antimeridian", 0, 179.99995, 20, 0, -179.99995, 8},
		{"west of the antimeridian", 0, -179.99995, 20, 0, 179.99995, 8},
		{"query at 180, point at -180", -40, 180, 1, -40, -180, 12},
		{"over the north pole", 89.9999, 0, 30, 89.9999, 180, 3},
		{"over the south pole", -89.9999, 90, 30, -89.9999, -90, 3},
		{"north pole, any longitude", 90, 0, 1, 90, 137, 3},
		{"pole at a fine precision (full scan)", 90, 0, 1, 90, 137, 12},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ix := NewIndex[int](tt.precision)
			for i := range 1000 { // more points than cells in the cover, which Nearby then reads
				ix.Add(-60+float64(i)*0.1, 0, i+1)
			}
			ix.Add(tt.pointLat, tt.pointLon, 0)
			hits := ix.Nearby(tt.lat, tt.lon, tt.radius)
			if len(hits) != 1 || hits[0].Value != 0 {
				t.Errorf("Nearby = %v, want the point at (%v, %v), %v m away", hits, tt.pointLat, tt.pointLon,
					Distance(tt.lat, tt.lon, tt.pointLat, tt.pointLon))
			}
		})
	}
}

// TestIndexMatchesScan compares Nearby with a scan of every point, for
// clustered points, radii from 1 m to 20,000 km and every precision, so both
// the cover and the full scan are used.
func TestIndexMatchesScan(t *testing.T) {
	r := rand.New(rand.NewPCG(7, 8))
	for p := 1; p <= MaxPrecision; p++ {
		ix := NewIndex[int](p)
		var all []Hit[int]
		for i := range 500 {
			lat, lon := randomNear(r)
			ix.Add(lat, lon, i)
			all = append(all, Hit[int]{Lat: lat, Lon: lon, Value: i})
		}
		for range 50 {
			lat, lon := randomNear(r)
			radius := math.Pow(10, 7.3*r.Float64())
			checkNearby(t, ix, all, lat, lon, radius)
		}
	}
}

// randomNear returns a point, often close to the poles or the antimeridian.
func randomNear(r *rand.Rand) (lat, lon float64) {
	lat, lon = r.Float64()*180-90, r.Float64()*360-180
	switch r.IntN(4) {
	case 0:
		lat = math.Copysign(90-r.Float64()*0.5, lat)
	case 1:
		lon = math.Copysign(180-r.Float64()*0.5, lon)
	}
	return lat, lon
}

// checkNearby compares ix.Nearby with a scan of all, the points in ix.
func checkNearby(t *testing.T, ix *Index[int], all []Hit[int], lat, lon, radius float64) {
	t.Helper()
	var want []Hit[int]
	for _, h := range all {
		if d := Distance(lat, lon, h.Lat, h.Lon); d <= radius {
			h.Meters = d
			want = append(want, h)
		}
	}
	got := ix.Nearby(lat, lon, radius)
	if !slices.IsSortedFunc(got, func(a, b Hit[int]) int { return cmp.Compare(a.Meters, b.Meters) }) {
		t.Fatalf("Nearby(%v, %v, %v) is not sorted by distance", lat, lon, radius)
	}
	// Compare as multisets: sort both in one total order.
	byAll := func(a, b Hit[int]) int {
		return cmp.Or(cmp.Compare(a.Value, b.Value), cmp.Compare(a.Lat, b.Lat), cmp.Compare(a.Lon, b.Lon))
	}
	slices.SortFunc(got, byAll)
	slices.SortFunc(want, byAll)
	if !slices.Equal(got, want) {
		t.Fatalf("Nearby(%v, %v, %v) at precision %d = %v, want %v", lat, lon, radius, ix.precision, got, want)
	}
}

func TestIndexPanics(t *testing.T) {
	ix := NewIndex[int](5)
	tests := []struct {
		name string
		want string
		f    func()
	}{
		{"NewIndex(0)", "geohash: precision must be in 1 to 12", func() { NewIndex[int](0) }},
		{"NewIndex(13)", "geohash: precision must be in 1 to 12", func() { NewIndex[int](13) }},
		{"Add NaN", "geohash: latitude must be in [-90, 90]", func() { ix.Add(math.NaN(), 0, 1) }},
		{"Remove out of range", "geohash: longitude must be in [-180, 180]", func() { ix.Remove(0, 200, 1) }},
		{"Nearby negative radius", "geohash: radius must be at least 0", func() { ix.Nearby(0, 0, -1) }},
		{"zero value", "geohash: precision must be in 1 to 12", func() { new(Index[int]).Add(0, 0, 1) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { mustPanic(t, tt.want, tt.f) })
	}
}
