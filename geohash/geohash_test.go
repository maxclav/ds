package geohash

import (
	"math"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

func TestEncodeVectors(t *testing.T) {
	for _, tt := range encodeVectors {
		if got := Encode(tt.lat, tt.lon, tt.precision); got != tt.want {
			t.Errorf("Encode(%v, %v, %d) = %q, want %q", tt.lat, tt.lon, tt.precision, got, tt.want)
		}
	}
}

// TestWikipedia checks the two examples of the Wikipedia Geohash article
// (https://en.wikipedia.org/wiki/Geohash, read 2026-11-17). Its decoded
// values are rounded to 3 decimals.
func TestWikipedia(t *testing.T) {
	if got := Encode(57.64911, 10.40744, 11); got != "u4pruydqqvj" {
		t.Errorf("Encode(57.64911, 10.40744, 11) = %q, want u4pruydqqvj", got)
	}
	if got := Encode(42.6, -5.6, 5); got != "ezs42" {
		t.Errorf("Encode(42.6, -5.6, 5) = %q, want ezs42", got)
	}
	lat, lon, latErr, lonErr := Decode("ezs42")
	got := []float64{lat, lon, latErr, lonErr}
	want := []float64{42.605, -5.603, 0.022, 0.022}
	for i := range got {
		if math.Abs(got[i]-want[i]) > 0.0005 {
			t.Errorf("Decode(ezs42) = %v, want %v to 3 decimals", got, want)
			break
		}
	}
}

func TestBoundsVectors(t *testing.T) {
	for _, tt := range boundsVectors {
		if got := Bounds(tt.hash); got != tt.want {
			t.Errorf("Bounds(%q) = %+v, want %+v", tt.hash, got, tt.want)
		}
		lat, lon, latErr, lonErr := Decode(tt.hash)
		b := tt.want
		if lat-latErr != b.MinLat || lat+latErr != b.MaxLat || lon-lonErr != b.MinLon || lon+lonErr != b.MaxLon {
			t.Errorf("Decode(%q) = %v +- %v, %v +- %v, want the box %+v", tt.hash, lat, latErr, lon, lonErr, b)
		}
	}
}

func TestNeighborsVectors(t *testing.T) {
	for _, tt := range neighborVectors {
		if got := Neighbors(tt.hash); !slices.Equal(got, tt.want) {
			t.Errorf("Neighbors(%q) = %v, want %v", tt.hash, got, tt.want)
		}
	}
}

func TestDistanceVectors(t *testing.T) {
	for _, tt := range distanceVectors {
		got := Distance(tt.lat1, tt.lon1, tt.lat2, tt.lon2)
		if math.Abs(got-tt.want) > 1e-6+1e-12*tt.want {
			t.Errorf("Distance(%v, %v, %v, %v) = %v, want %v", tt.lat1, tt.lon1, tt.lat2, tt.lon2, got, tt.want)
		}
		if back := Distance(tt.lat2, tt.lon2, tt.lat1, tt.lon1); back != got {
			t.Errorf("Distance is not symmetric: %v and %v", got, back)
		}
	}
}

func TestCoverVectors(t *testing.T) {
	for _, tt := range coverVectors {
		got := slices.Collect(Cover(tt.lat, tt.lon, tt.radius, tt.precision))
		if sorted := slices.Sorted(slices.Values(got)); !slices.Equal(sorted, tt.want) {
			t.Errorf("Cover(%v, %v, %v, %d) = %v, want %v", tt.lat, tt.lon, tt.radius, tt.precision, got, tt.want)
		}
	}
}

// TestRoundTrip encodes random points at every precision: the point lies in
// its cell, the cell's center encodes back to the same hash, and a shorter
// hash of the point is a prefix.
func TestRoundTrip(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for range 2000 {
		lat, lon := r.Float64()*180-90, r.Float64()*360-180
		for p := 1; p <= MaxPrecision; p++ {
			checkCell(t, lat, lon, p)
		}
	}
}

// checkCell checks Encode, Bounds and Decode against each other at (lat, lon).
func checkCell(t *testing.T, lat, lon float64, p int) {
	t.Helper()
	h := Encode(lat, lon, p)
	if len(h) != p || !Valid(h) {
		t.Fatalf("Encode(%v, %v, %d) = %q", lat, lon, p, h)
	}
	if b := Bounds(h); !inCell(b, lat, lon) {
		t.Fatalf("Encode(%v, %v, %d) = %q, whose cell %+v does not hold the point", lat, lon, p, h, b)
	}
	cLat, cLon, _, _ := Decode(h)
	if got := Encode(cLat, cLon, p); got != h {
		t.Fatalf("Encode(Decode(%q)) = %q", h, got)
	}
	if p > 1 {
		if prefix := Encode(lat, lon, p-1); !strings.HasPrefix(h, prefix) {
			t.Fatalf("Encode(%v, %v, %d) = %q, not a prefix of %q", lat, lon, p-1, prefix, h)
		}
	}
}

// inCell reports whether (lat, lon) belongs to the cell b: half-open,
// except that the last row holds 90 and the last column 180.
func inCell(b Box, lat, lon float64) bool {
	return b.MinLat <= lat && (lat < b.MaxLat || b.MaxLat == 90) &&
		b.MinLon <= lon && (lon < b.MaxLon || b.MaxLon == 180)
}

func TestCellBoundaries(t *testing.T) {
	for p := 1; p <= MaxPrecision; p++ {
		// A point on an edge belongs to the cell to its north and east.
		if b := Bounds(Encode(0, 0, p)); b.MinLat != 0 || b.MinLon != 0 {
			t.Errorf("precision %d: (0, 0) is in %+v, want the cell starting at (0, 0)", p, b)
		}
		edge := Bounds(Encode(10, 20, p))
		if b := Bounds(Encode(edge.MaxLat, edge.MaxLon, p)); b.MinLat != edge.MaxLat || b.MinLon != edge.MaxLon {
			t.Errorf("precision %d: the north-east corner of %+v is in %+v", p, edge, b)
		}
		// The poles and the antimeridian land in the outermost cells.
		if b := Bounds(Encode(90, 180, p)); b.MaxLat != 90 || b.MaxLon != 180 {
			t.Errorf("precision %d: (90, 180) is in %+v", p, b)
		}
		if b := Bounds(Encode(-90, -180, p)); b.MinLat != -90 || b.MinLon != -180 {
			t.Errorf("precision %d: (-90, -180) is in %+v", p, b)
		}
	}
}

func TestNeighborsTouch(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4))
	for range 500 {
		p := 1 + r.IntN(MaxPrecision)
		h := Encode(r.Float64()*180-90, r.Float64()*360-180, p)
		checkNeighbors(t, h)
	}
	// Corners of the world: 5 neighbors each, wrapping in longitude.
	for _, h := range []string{"0", "b", "p", "z", "000000000000", "zzzzzzzzzzzz"} {
		checkNeighbors(t, h)
	}
}

// checkNeighbors checks that the neighbors of h are distinct cells of the
// same size that touch h, 8 of them, or 5 in a row next to a pole.
func checkNeighbors(t *testing.T, h string) {
	t.Helper()
	b := Bounds(h)
	want := 8
	if b.MinLat == -90 || b.MaxLat == 90 {
		want = 5
	}
	got := Neighbors(h)
	if len(got) != want {
		t.Fatalf("Neighbors(%q) = %v, want %d cells", h, got, want)
	}
	seen := map[string]bool{h: true}
	for _, g := range got {
		if seen[g] {
			t.Fatalf("Neighbors(%q) = %v: %q repeats", h, got, g)
		}
		seen[g] = true
		nb := Bounds(g)
		if nb.MaxLat-nb.MinLat != b.MaxLat-b.MinLat || nb.MaxLon-nb.MinLon != b.MaxLon-b.MinLon {
			t.Fatalf("Neighbors(%q): %q has another size", h, g)
		}
		latTouch := nb.MaxLat == b.MinLat || nb.MinLat == b.MaxLat || nb.MinLat == b.MinLat
		lonTouch := nb.MaxLon == b.MinLon || nb.MinLon == b.MaxLon || nb.MinLon == b.MinLon ||
			nb.MaxLon == 180 && b.MinLon == -180 || nb.MinLon == -180 && b.MaxLon == 180
		if !latTouch || !lonTouch {
			t.Fatalf("Neighbors(%q): %q at %+v does not touch %+v", h, g, nb, b)
		}
	}
}

func TestValid(t *testing.T) {
	tests := []struct {
		hash string
		want bool
	}{
		{"", false},
		{"0", true},
		{"ezs42", true},
		{"zzzzzzzzzzzz", true},
		{"zzzzzzzzzzzzz", false}, // 13 characters
		{"EZS42", false},         // uppercase
		{"ezs4a", false},         // a is not in the alphabet
		{"ezs4i", false},
		{"ezs4l", false},
		{"ezs4o", false},
		{"ezs4 ", false},
		{"ezs4\x00", false},
	}
	for _, tt := range tests {
		if got := Valid(tt.hash); got != tt.want {
			t.Errorf("Valid(%q) = %v, want %v", tt.hash, got, tt.want)
		}
	}
}

func TestDistance(t *testing.T) {
	half := math.Pi * earthRadius
	tests := []struct {
		name                   string
		lat1, lon1, lat2, lon2 float64
		want, tol              float64
	}{
		{"same point", 48.8566, 2.3522, 48.8566, 2.3522, 0, 0},
		{"one degree of latitude", 0, 0, 1, 0, half / 180, 1e-6},
		{"antimeridian", 0, 179.9, 0, -179.9, half / 900, 1e-6},
		{"360 degrees apart", 10, -180, 10, 180, 0, 1e-6},
		{"antipodes", 30, 40, -30, -140, half, 1}, // asin magnifies rounding next to 1
		{"north pole, any longitude", 90, 0, 90, 137, 0, 1e-6},
	}
	for _, tt := range tests {
		if got := Distance(tt.lat1, tt.lon1, tt.lat2, tt.lon2); math.Abs(got-tt.want) > tt.tol {
			t.Errorf("%s: Distance = %v, want %v", tt.name, got, tt.want)
		}
	}
}

// TestCoverEdges checks the cases where a 3 by 3 block of cells goes wrong:
// the antimeridian, the poles, radius 0 and huge radii.
func TestCoverEdges(t *testing.T) {
	tests := []struct {
		name                 string
		lat, lon, radius     float64
		precision            int
		pointLat, pointLon   float64 // a point within radius
		cells                int     // the size of the cover, or 0 to skip
		wantWholeRowAtTheTop bool
	}{
		{"query at -180, point at 180", 10, -180, 1, 8, 10, 180, 2, false},
		{"query at 180, point at -180", 10, 180, 1, 8, 10, -180, 2, false},
		{"west across the antimeridian", 10, -179.99999, 5, 9, 10, 179.99999, 0, false},
		{"query at the north pole", 90, 0, 1, 3, 90, 137, 256, true},
		{"query at the south pole", -90, 0, 1, 3, -90, -137, 256, false},
		{"just below the pole, reaching it", 89.99, 0, 2000, 3, 89.995, 180, 256, true},
		{"radius 0", 48.8566, 2.3522, 0, 9, 48.8566, 2.3522, 1, false},
		{"more than half the circumference", 0, 0, 3e7, 2, -60, 179, 1024, false},
		{"infinite radius", 0, 0, math.Inf(1), 2, 45, 90, 1024, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if d := Distance(tt.lat, tt.lon, tt.pointLat, tt.pointLon); d > tt.radius {
				t.Fatalf("bad test: the point is %v m away", d)
			}
			cells := slices.Collect(Cover(tt.lat, tt.lon, tt.radius, tt.precision))
			if h := Encode(tt.pointLat, tt.pointLon, tt.precision); !slices.Contains(cells, h) {
				t.Errorf("cover %v misses %q", cells, h)
			}
			if tt.cells != 0 && len(cells) != tt.cells {
				t.Errorf("cover has %d cells, want %d", len(cells), tt.cells)
			}
			checkDistinct(t, cells)
			if tt.wantWholeRowAtTheTop {
				for _, h := range cells {
					if Bounds(h).MaxLat != 90 {
						t.Errorf("cover holds %q, not in the top row", h)
					}
				}
			}
		})
	}
}

func checkDistinct(t *testing.T, cells []string) {
	t.Helper()
	seen := map[string]bool{}
	for _, h := range cells {
		if seen[h] {
			t.Fatalf("cover repeats %q", h)
		}
		seen[h] = true
	}
}

// TestCoverBeyondNeighbors shows the bug Cover avoids: with a radius larger
// than a cell, points within the radius lie outside the 3 by 3 block.
func TestCoverBeyondNeighbors(t *testing.T) {
	const lat, lon, radius, p = 48.8566, 2.3522, 2000, 6 // cells 611 m tall
	h := Encode(lat, lon, p)
	block := append(Neighbors(h), h)
	cells := slices.Collect(Cover(lat, lon, radius, p))
	pointLat := lat + 1900/earthRadius/rad // 1.9 km north
	far := Encode(pointLat, lon, p)
	if slices.Contains(block, far) {
		t.Fatalf("bad test: %q is in the 3 by 3 block", far)
	}
	if !slices.Contains(cells, far) {
		t.Errorf("Cover misses %q, 1.9 km away", far)
	}
	if len(cells) <= 9 {
		t.Errorf("Cover has %d cells, want more than 9", len(cells))
	}
}

// TestCoverHoldsCircle picks random queries and points, sets the radius to
// their exact distance, and checks that the point's cell is in the cover.
func TestCoverHoldsCircle(t *testing.T) {
	r := rand.New(rand.NewPCG(5, 6))
	for range 3000 {
		lat1, lon1 := r.Float64()*180-90, r.Float64()*360-180
		// Points nearby, from meters to thousands of km away.
		spread := math.Pow(10, -5+6*r.Float64())
		lat2 := max(-90, min(90, lat1+(r.Float64()*2-1)*spread))
		lon2 := math.Remainder(lon1+(r.Float64()*2-1)*spread, 360)
		checkCover(t, lat1, lon1, lat2, lon2, 1+r.IntN(MaxPrecision))
	}
}

// TestCoverTangent puts a point where the circle is widest in longitude,
// exactly on a column edge, so it belongs to the column east of the edge:
// the cover must reach that column. The half-width comes from the atan2 form
// atan2(sin d, sqrt(cos(lat+d) cos(lat-d))), not the asin form Cover uses,
// and the radii go up to a hair short of a pole, where asin is least
// accurate.
func TestCoverTangent(t *testing.T) {
	checked := 0
	for _, lat := range []float64{0, 30, 60, 89, 89.9, 89.99, 89.999, 89.99999, 89.9999999, -45, -89.99, -89.99999} {
		for _, frac := range []float64{1e-9, 1e-6, 1e-3, 0.1, 0.5, 0.9, 0.999, 1 - 1e-6, 1 - 1e-9, 1 - 1e-12} {
			d := frac * (90 - math.Abs(lat)) * rad // angular radius, short of the pole
			phi := lat * rad
			halfWidth := math.Atan2(math.Sin(d), math.Sqrt(max(0, math.Cos(phi+d)*math.Cos(phi-d)))) / rad
			tangentLat := math.Asin(math.Sin(phi)/math.Cos(d)) / rad
			for p := 1; p <= MaxPrecision; p++ {
				_, lonBits := bitsFor(p)
				edge := 360 / float64(int(1)<<lonBits) // the east edge of column 0 east of 0
				if checkCover(t, lat, edge-halfWidth, tangentLat, edge, p) {
					checked++
				}
			}
		}
	}
	if checked < 200 {
		t.Errorf("only %d covers were small enough to check", checked)
	}
}

// checkCover checks that Cover around (lat1, lon1) with the radius set to
// the distance to (lat2, lon2) holds the cell of (lat2, lon2), and that each
// of its cells reaches the latitudes of the circle. It skips covers of more
// than 4096 cells and reports whether it checked.
func checkCover(t *testing.T, lat1, lon1, lat2, lon2 float64, p int) bool {
	t.Helper()
	radius := Distance(lat1, lon1, lat2, lon2)
	c := newCover(lat1, lon1, radius, p)
	if !c.atMost(4096) {
		return false
	}
	cells := slices.Collect(c.cells)
	if h := Encode(lat2, lon2, p); !slices.Contains(cells, h) {
		t.Errorf("Cover(%v, %v, %v, %d) misses %q, the cell of (%v, %v)", lat1, lon1, radius, p, h, lat2, lon2)
	}
	checkDistinct(t, cells)
	dLat := (radius/earthRadius*(1+padRel) + pad*rad) / rad
	for _, h := range cells {
		if b := Bounds(h); b.MinLat > lat1+dLat || b.MaxLat < lat1-dLat {
			t.Fatalf("Cover(%v, %v, %v, %d) holds %q at %+v, beyond the circle's latitudes", lat1, lon1, radius, p, h, b)
		}
	}
	return true
}

func TestCoverStopsEarly(t *testing.T) {
	n := 0
	for range Cover(0, 0, 3e7, 1) {
		n++
		if n == 3 {
			break
		}
	}
	if n != 3 {
		t.Errorf("iterated %d cells after break, want 3", n)
	}
}

func TestCoverAtMost(t *testing.T) {
	c := newCover(48.8566, 2.3522, 2000, 5) // 2 rows of 3 cells
	if c.atMost(5) || !c.atMost(6) || c.atMost(0) {
		t.Errorf("atMost is wrong for a cover of 6 cells")
	}
	whole := newCover(0, 0, math.Inf(1), MaxPrecision) // 2^60 cells
	if whole.atMost(math.MaxInt32) {
		t.Errorf("atMost(MaxInt32) = true for 2^60 cells")
	}
}

func TestPanics(t *testing.T) {
	nan := math.NaN()
	tests := []struct {
		name string
		want string
		f    func()
	}{
		{"precision 0", "geohash: precision must be in 1 to 12", func() { Encode(0, 0, 0) }},
		{"precision 13", "geohash: precision must be in 1 to 12", func() { Encode(0, 0, 13) }},
		{"latitude 91", "geohash: latitude must be in [-90, 90]", func() { Encode(91, 0, 5) }},
		{"latitude -91", "geohash: latitude must be in [-90, 90]", func() { Encode(-91, 0, 5) }},
		{"latitude NaN", "geohash: latitude must be in [-90, 90]", func() { Encode(nan, 0, 5) }},
		{"longitude 181", "geohash: longitude must be in [-180, 180]", func() { Encode(0, 181, 5) }},
		{"longitude NaN", "geohash: longitude must be in [-180, 180]", func() { Encode(0, nan, 5) }},
		{"Decode empty", `geohash: invalid hash ""`, func() { Decode("") }},
		{"Bounds uppercase", `geohash: invalid hash "EZS42"`, func() { Bounds("EZS42") }},
		{"Neighbors too long", `geohash: invalid hash "0000000000000"`, func() { Neighbors("0000000000000") }},
		{"Cover negative radius", "geohash: radius must be at least 0", func() { Cover(0, 0, -1, 5) }},
		{"Cover NaN radius", "geohash: radius must be at least 0", func() { Cover(0, 0, nan, 5) }},
		{"Cover precision", "geohash: precision must be in 1 to 12", func() { Cover(0, 0, 1, 0) }},
		{"Cover latitude", "geohash: latitude must be in [-90, 90]", func() { Cover(100, 0, 1, 5) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { mustPanic(t, tt.want, tt.f) })
	}
}

// mustPanic checks that f panics with the message want.
func mustPanic(t *testing.T, want string, f func()) {
	t.Helper()
	defer func() {
		t.Helper()
		if got := recover(); got != want {
			t.Errorf("panic %v, want %q", got, want)
		}
	}()
	f()
}
