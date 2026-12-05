package geohash

import (
	"math"
	"math/rand/v2"
	"slices"
	"testing"
)

// fold maps any float into [-limit, limit], keeping the values already there
// (both ends included), so fuzz inputs are always valid coordinates.
func fold(x, limit float64) float64 {
	if math.IsNaN(x) || math.IsInf(x, 0) {
		return 0
	}
	return math.Remainder(x, 2*limit)
}

// encodeReference is the textbook Encode: a single bisection loop that
// alternates longitude and latitude and writes a character every 5 bits. It
// shares no code with Encode, which bisects each axis on its own and then
// interleaves the bits.
func encodeReference(lat, lon float64, precision int) string {
	latLo, latHi, lonLo, lonHi := -90.0, 90.0, -180.0, 180.0
	var out []byte
	even := true
	for len(out) < precision {
		ch := 0
		for range 5 {
			ch <<= 1
			if even {
				if mid := (lonLo + lonHi) / 2; lon >= mid {
					ch |= 1
					lonLo = mid
				} else {
					lonHi = mid
				}
			} else {
				if mid := (latLo + latHi) / 2; lat >= mid {
					ch |= 1
					latLo = mid
				} else {
					latHi = mid
				}
			}
			even = !even
		}
		out = append(out, alphabet[ch])
	}
	return string(out)
}

func FuzzEncode(f *testing.F) {
	f.Add(42.6, -5.6, uint8(5))
	f.Add(90.0, 180.0, uint8(12))
	f.Add(-90.0, -180.0, uint8(1))
	f.Add(0.0, 0.0, uint8(7))
	f.Add(-1e-300, 1e-300, uint8(12))
	f.Add(89.99999999999999, -179.99999999999997, uint8(11))
	f.Fuzz(func(t *testing.T, lat, lon float64, precision uint8) {
		lat, lon = fold(lat, 90), fold(lon, 180)
		p := 1 + int(precision)%MaxPrecision
		h := Encode(lat, lon, p)
		if want := encodeReference(lat, lon, p); h != want {
			t.Fatalf("Encode(%v, %v, %d) = %q, the reference says %q", lat, lon, p, h, want)
		}
		checkCell(t, lat, lon, p)
		checkNeighbors(t, h)
	})
}

func FuzzCover(f *testing.F) {
	f.Add(48.8566, 2.3522, 48.8683, 2.3522, uint8(5))
	f.Add(0.0, 179.9999, 0.0, -179.9999, uint8(8))
	f.Add(0.0, -180.0, 0.0, 180.0, uint8(12))
	f.Add(89.99, 0.0, 89.995, 180.0, uint8(3))
	f.Add(-89.5, 10.0, -89.9, -170.0, uint8(2))
	f.Add(0.0, 0.0, 0.0, 180.0, uint8(0))
	f.Add(45.0, 45.0, -10.0, -100.0, uint8(1))
	f.Fuzz(func(t *testing.T, lat1, lon1, lat2, lon2 float64, precision uint8) {
		lat1, lon1 = fold(lat1, 90), fold(lon1, 180)
		lat2, lon2 = fold(lat2, 90), fold(lon2, 180)
		checkCover(t, lat1, lon1, lat2, lon2, 1+int(precision)%MaxPrecision)
	})
}

// FuzzIndex decodes its input as a precision byte, then operations of 6
// bytes: a kind, a latitude and a longitude of 2 bytes each, and a value or
// a radius byte. Coordinates span the whole globe, both ends included, so
// the poles and the antimeridian come up often; values are 0 to 7, so equal
// points and values repeat. Every Nearby is compared with a scan of a slice
// of all the points; the buckets are checked once at the end.
func FuzzIndex(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{4, 0, 0x80, 0, 0x80, 0, 1, 3, 0x80, 0, 0x80, 0, 200})
	// Points at both poles and on both sides of the antimeridian, then
	// queries there with growing radii.
	edges := []byte{2}
	for _, c := range [][4]byte{{0, 0, 0, 0}, {0xff, 0xff, 0, 0}, {0x80, 0, 0xff, 0xff}, {0x80, 0, 0, 0}, {0xff, 0xfe, 0x40, 0}} {
		edges = append(edges, 0, c[0], c[1], c[2], c[3], 1)
	}
	for r := byte(0); r < 250; r += 25 {
		edges = append(edges, 3, 0xff, 0xff, 0x80, 0, r, 3, 0x80, 0, 0, 0, r)
	}
	f.Add(edges)
	r := rand.New(rand.NewPCG(1, 2))
	for _, n := range []int{64, 256, 1024} {
		data := make([]byte, n)
		for i := range data {
			data[i] = byte(r.IntN(256))
		}
		f.Add(data)
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		p := 1
		if len(data) > 0 {
			p, data = 1+int(data[0])%MaxPrecision, data[1:]
		}
		ix := NewIndex[int](p)
		var model []Hit[int]
		for ; len(data) >= 6; data = data[6:] {
			latBits := uint16(data[1])<<8 | uint16(data[2])
			lat := -90 + 180*float64(latBits)/math.MaxUint16
			lon := -180 + 360*float64(uint16(data[3])<<8|uint16(data[4]))/math.MaxUint16
			value := int(data[5] % 8)
			switch data[0] % 4 {
			case 0, 1:
				ix.Add(lat, lon, value)
				model = append(model, Hit[int]{Lat: lat, Lon: lon, Value: value})
			case 2:
				if value%2 == 0 && len(model) > 0 { // remove a point that is there
					i := int(latBits) % len(model)
					lat, lon, value = model[i].Lat, model[i].Lon, model[i].Value
				}
				i := slices.Index(model, Hit[int]{Lat: lat, Lon: lon, Value: value})
				if got := ix.Remove(lat, lon, value); got != (i >= 0) {
					t.Fatalf("Remove(%v, %v, %d) = %v, want %v", lat, lon, value, got, i >= 0)
				}
				if i >= 0 {
					model = slices.Delete(model, i, i+1)
				}
			case 3:
				radius := math.Exp2(float64(data[5]) / 10) // 1 m to 47,000 km
				checkNearby(t, ix, model, lat, lon, radius)
			}
		}
		checkBuckets(t, ix, len(model))
	})
}

// checkBuckets checks that ix holds n points, each in the bucket of its own
// cell, with no empty bucket.
func checkBuckets(t *testing.T, ix *Index[int], n int) {
	t.Helper()
	if ix.Len() != n {
		t.Fatalf("Len() = %d, want %d", ix.Len(), n)
	}
	total := 0
	for h, bucket := range ix.cells {
		if len(bucket) == 0 {
			t.Fatalf("empty bucket %q", h)
		}
		for _, p := range bucket {
			if got := Encode(p.lat, p.lon, ix.precision); got != h {
				t.Fatalf("point (%v, %v) of cell %q is in cell %q", p.lat, p.lon, got, h)
			}
		}
		total += len(bucket)
	}
	if total != n {
		t.Fatalf("buckets hold %d points, want %d", total, n)
	}
}
