package geohash

import (
	"fmt"
	"iter"
	"math"
	"strings"
)

// alphabet is the geohash base32 alphabet: the digits and the lowercase
// letters except a, i, l and o.
const alphabet = "0123456789bcdefghjkmnpqrstuvwxyz"

// MaxPrecision is the longest geohash this package handles: 12 characters,
// 60 bits, cells about 3.7 cm wide and 1.9 cm tall at the equator.
const MaxPrecision = 12

const (
	earthRadius = 6371008.8     // mean Earth radius in meters (IUGG)
	rad         = math.Pi / 180 // radians per degree
	padRel      = 1e-9          // a cover's radius grows by this fraction...
	pad         = 1e-9          // ...plus this many degrees (about 0.1 mm), against rounding
	nearlyOne   = 1 - 1e-9      // where asin starts to magnify rounding errors
)

// Box is the cell a geohash names: the points with MinLat <= lat < MaxLat
// and MinLon <= lon < MaxLon, in degrees. The northernmost row of cells also
// holds latitude 90 and the easternmost column longitude 180, so every valid
// point is in exactly one cell of each precision.
type Box struct {
	MinLat, MinLon, MaxLat, MaxLon float64
}

// Encode returns the geohash of the point (lat, lon) with precision
// characters. Starting from [-90, 90] and [-180, 180], every bit halves an
// interval, longitude first and then alternating, and is 1 when the point is
// in the upper half. A point on a cell edge therefore belongs to the cell to
// its north or east. It panics if precision is not in 1 to 12, lat is not in
// [-90, 90] or lon is not in [-180, 180] (NaN included). Encode runs in O(p)
// for precision p.
func Encode(lat, lon float64, precision int) string {
	checkPrecision(precision)
	checkPoint(lat, lon)
	latBits, lonBits := bitsFor(precision)
	row := slot(lat, -90, 90, latBits)
	col := slot(lon, -180, 180, lonBits)
	return hashOf(row, col, precision)
}

// Valid reports whether hash is a geohash this package accepts: 1 to 12
// characters of the lowercase alphabet "0123456789bcdefghjkmnpqrstuvwxyz".
// Check untrusted input with it before calling Decode, Bounds or Neighbors,
// which panic. Valid runs in O(p).
func Valid(hash string) bool {
	if len(hash) < 1 || len(hash) > MaxPrecision {
		return false
	}
	for i := range len(hash) {
		if strings.IndexByte(alphabet, hash[i]) < 0 {
			return false
		}
	}
	return true
}

// Bounds returns the cell that hash names. It panics if hash is not Valid.
// Bounds runs in O(p).
func Bounds(hash string) Box {
	row, col := parse(hash)
	latBits, lonBits := bitsFor(len(hash))
	height := 180 / float64(int(1)<<latBits)
	width := 360 / float64(int(1)<<lonBits)
	// Every bound is a multiple of the cell size, exact in float64.
	minLat := -90 + float64(row)*height
	minLon := -180 + float64(col)*width
	return Box{MinLat: minLat, MinLon: minLon, MaxLat: minLat + height, MaxLon: minLon + width}
}

// Decode returns the center of the cell that hash names and its error
// margins, half the cell's height and width: every point of the cell is
// within latErr degrees of lat and lonErr degrees of lon. Decode("ezs42") is
// about (42.605, -5.603) with margins of 0.022. It panics if hash is not
// Valid. Decode runs in O(p).
func Decode(hash string) (lat, lon, latErr, lonErr float64) {
	b := Bounds(hash)
	latErr, lonErr = (b.MaxLat-b.MinLat)/2, (b.MaxLon-b.MinLon)/2
	return b.MinLat + latErr, b.MinLon + lonErr, latErr, lonErr
}

// Neighbors returns the cells that touch hash, at the same precision, in
// reading order: the row to the north from west to east, then west and east,
// then the row to the south from west to east.
//
// Longitude wraps: the cell east of one that ends at longitude 180 starts at
// -180, so cells on the antimeridian get neighbors on the other side.
// Latitude does not wrap: a cell in the northernmost or southernmost row has
// no row beyond the pole, so it has 5 neighbors instead of 8. Every cell of
// that row meets the others at the pole itself, but only the two beside it
// count as neighbors here; Cover handles circles that reach a pole.
//
// It panics if hash is not Valid. Neighbors runs in O(p).
func Neighbors(hash string) []string {
	row, col := parse(hash)
	latBits, lonBits := bitsFor(len(hash))
	rows, cols := 1<<latBits, 1<<lonBits
	out := make([]string, 0, 8)
	for dRow := 1; dRow >= -1; dRow-- {
		r := row + dRow
		if r < 0 || r >= rows {
			continue // no row beyond a pole
		}
		for dCol := -1; dCol <= 1; dCol++ {
			if dRow == 0 && dCol == 0 {
				continue
			}
			c := (col + dCol + cols) % cols // wrap at the antimeridian
			out = append(out, hashOf(r, c, len(hash)))
		}
	}
	return out
}

// Distance returns the great-circle distance in meters between two points,
// by the haversine formula (Sinnott 1984) on a sphere of the Earth's mean
// radius, 6371008.8 m. The sphere is a model: against the real Earth the
// result can be off by about 0.5%. Longitudes need no wrapping, since the
// formula only uses the squared sine of half their difference. Distance runs
// in O(1).
func Distance(lat1, lon1, lat2, lon2 float64) float64 {
	sinLat := math.Sin((lat2 - lat1) * rad / 2)
	sinLon := math.Sin((lon2 - lon1) * rad / 2)
	a := sinLat*sinLat + math.Cos(lat1*rad)*math.Cos(lat2*rad)*sinLon*sinLon
	return 2 * earthRadius * math.Asin(math.Sqrt(min(a, 1))) // rounding can push a past 1
}

// Cover returns the cells of the given precision that intersect the bounding
// box of the circle of radiusMeters around (lat, lon). That box holds every
// point within radiusMeters (by Distance), so the cover holds every cell
// where such a point can be, whatever the radius: unlike the query's cell
// and its 8 neighbors, it stays complete when the radius is larger than a
// cell, and it has fewer cells when the circle is small.
//
// The box (Matuschek 2010) spans latitudes lat - d to lat + d and longitudes
// lon - w to lon + w, where d is the angular radius and w = asin(sin d /
// cos lat), a little more than d / cos lat. When the box crosses the
// antimeridian it continues on the other side. When the circle reaches a
// pole, it holds points of every longitude, so the cover takes whole rows up
// to that pole. The radius is padded by a hair (a billionth, plus 1e-9
// degrees) so that rounding does not drop a point at exactly radiusMeters.
//
// Cells come row by row from south to north, and from west to east in a row.
// Their number k grows with the square of the radius over the cell size. At
// a precision whose cells are at least as tall and as wide as the radius at
// that latitude, k is usually at most 9; cells narrow toward the poles, so
// the same precision takes more columns there, and a circle that reaches a
// pole takes whole rows: 2^18 cells per row at precision 7.
//
// Cover panics if precision is not in 1 to 12, the point is out of range or
// radiusMeters is negative or NaN, when called rather than when iterated.
// Cover runs in O(1), and iterating over it in O(k p).
func Cover(lat, lon, radiusMeters float64, precision int) iter.Seq[string] {
	return newCover(lat, lon, radiusMeters, precision).cells
}

// cover is a block of cells: the rows rowLo to rowHi, and in each row the
// column ranges in cols (one, or two when the block crosses the
// antimeridian), all inclusive.
type cover struct {
	precision    int
	rowLo, rowHi int
	cols         [][2]int
}

// newCover returns the cells that intersect the bounding box of a circle,
// as documented on Cover.
func newCover(lat, lon, radiusMeters float64, precision int) cover {
	checkPrecision(precision)
	checkPoint(lat, lon)
	if !(radiusMeters >= 0) { // also rejects NaN
		panic("geohash: radius must be at least 0")
	}
	latBits, lonBits := bitsFor(precision)
	lastCol := 1<<lonBits - 1
	// d is the angular radius in radians, padded against rounding here and
	// in Distance. Padding the radius rather than the box widens the box
	// most where asin below is most sensitive: a circle nearly reaching a pole.
	d := radiusMeters/earthRadius*(1+padRel) + pad*rad
	dLat := d / rad
	c := cover{
		precision: precision,
		rowLo:     slot(lat-dLat, -90, 90, latBits),
		rowHi:     slot(lat+dLat, -90, 90, latBits),
	}
	// sinLon is the sine of the circle's half-width in longitude. It reaches
	// 1 when the circle reaches a pole, and asin magnifies rounding errors
	// close to 1, so a circle within rounding of a pole counts as reaching it.
	sinLon := math.Sin(d) / math.Cos(lat*rad)
	if lat-dLat <= -90 || lat+dLat >= 90 || sinLon > nearlyOne {
		c.cols = [][2]int{{0, lastCol}} // around a pole lie all longitudes
		return c
	}
	dLon := math.Asin(sinLon) / rad
	west, east := lon-dLon, lon+dLon
	colOf := func(lon float64) int { return slot(lon, -180, 180, lonBits) }
	// Longitudes -180 and 180 are the same meridian, in the first and the
	// last column: a box that touches it takes both.
	switch {
	case west <= -180:
		c.cols = [][2]int{{colOf(west + 360), lastCol}, {0, colOf(east)}}
	case east >= 180:
		c.cols = [][2]int{{colOf(west), lastCol}, {0, colOf(east - 360)}}
	default:
		c.cols = [][2]int{{colOf(west), colOf(east)}}
	}
	return c
}

// cells yields the hash of every cell of c, row by row from south to north
// and west to east within a row.
func (c cover) cells(yield func(string) bool) {
	for row := c.rowLo; row <= c.rowHi; row++ {
		for _, span := range c.cols {
			for col := span[0]; col <= span[1]; col++ {
				if !yield(hashOf(row, col, c.precision)) {
					return
				}
			}
		}
	}
}

// atMost reports whether c has at most n cells: rows * cols <= n, computed
// without overflow.
func (c cover) atMost(n int) bool {
	cols := 0
	for _, span := range c.cols {
		cols += span[1] - span[0] + 1
	}
	return c.rowHi-c.rowLo+1 <= n/cols
}

// bitsFor returns how many of the 5p bits of a hash of precision p encode
// latitude, floor(5p/2), and longitude, ceil(5p/2): longitude gets the odd
// one out because it comes first.
func bitsFor(precision int) (latBits, lonBits int) {
	latBits = 5 * precision / 2
	return latBits, 5*precision - latBits
}

// slot returns which of the 2^bits equal slices of [lo, hi] holds x, by
// bisection: each step halves the interval and appends a 1 bit when x lies
// in the upper half (x >= mid). A value on a boundary goes to the upper
// slice, x >= hi to the last one and x < lo to the first. The midpoints are
// exact in float64, so this is exactly floor((x-lo) / (hi-lo) * 2^bits) for
// x in [lo, hi).
func slot(x, lo, hi float64, bits int) int {
	i := 0
	for range bits {
		mid := (lo + hi) / 2
		i <<= 1
		if x >= mid {
			i |= 1
			lo = mid
		} else {
			hi = mid
		}
	}
	return i
}

// hashOf returns the geohash of the cell in row and col at precision: it
// interleaves their bits, from the most significant, longitude first, and
// writes them 5 at a time with the base32 alphabet.
func hashOf(row, col, precision int) string {
	latLeft, lonLeft := bitsFor(precision) // bits still to write
	b := make([]byte, precision)
	for i := range b {
		v := 0
		for j := range 5 {
			v <<= 1
			if (5*i+j)%2 == 0 { // even positions hold longitude bits
				lonLeft--
				v |= col >> lonLeft & 1
			} else {
				latLeft--
				v |= row >> latLeft & 1
			}
		}
		b[i] = alphabet[v]
	}
	return string(b)
}

// parse returns the row and the column of the cell that hash names: it
// reads the bits back, even positions into the column and odd positions into
// the row. It panics if hash is not Valid.
func parse(hash string) (row, col int) {
	if !Valid(hash) {
		panic(fmt.Sprintf("geohash: invalid hash %q", hash))
	}
	pos := 0
	for i := range len(hash) {
		v := strings.IndexByte(alphabet, hash[i])
		for shift := 4; shift >= 0; shift-- {
			bit := v >> shift & 1
			if pos%2 == 0 {
				col = col<<1 | bit
			} else {
				row = row<<1 | bit
			}
			pos++
		}
	}
	return row, col
}

// checkPrecision panics if precision is not in 1 to MaxPrecision.
func checkPrecision(precision int) {
	if precision < 1 || precision > MaxPrecision {
		panic("geohash: precision must be in 1 to 12")
	}
}

// checkPoint panics if lat is not in [-90, 90] or lon not in [-180, 180]
// (NaN included).
func checkPoint(lat, lon float64) {
	if !(lat >= -90 && lat <= 90) {
		panic("geohash: latitude must be in [-90, 90]")
	}
	if !(lon >= -180 && lon <= 180) {
		panic("geohash: longitude must be in [-180, 180]")
	}
}
