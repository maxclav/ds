package geohash

import (
	"math/rand/v2"
	"testing"
)

const benchSize = 1 << 16

func BenchmarkEncode(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		Encode(48.8566, 2.3522, MaxPrecision)
	}
}

func BenchmarkDecode(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		Decode("u09tvw0f6szq")
	}
}

func BenchmarkNeighbors(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		Neighbors("u09tvw")
	}
}

func BenchmarkDistance(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		Distance(48.8566, 2.3522, 51.5074, -0.1278)
	}
}

func BenchmarkCover(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		for range Cover(48.8566, 2.3522, 2000, 5) {
		}
	}
}

// benchIndex returns an index of benchSize points spread over a 50 km
// square around Paris, about 26 points per km².
func benchIndex(precision int) *Index[int] {
	ix := NewIndex[int](precision)
	r := rand.New(rand.NewPCG(1, 2))
	for i := range benchSize {
		ix.Add(48.65+0.45*r.Float64(), 2.0+0.7*r.Float64(), i)
	}
	return ix
}

func BenchmarkIndexAdd(b *testing.B) {
	ix := NewIndex[int](6)
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		ix.Add(48.65+float64(i%1000)*0.00045, 2.0+float64(i/1000%1000)*0.0007, i)
		i++
	}
}

func BenchmarkIndexRemove(b *testing.B) {
	ix := benchIndex(6)
	b.ReportAllocs()
	for b.Loop() {
		ix.Add(48.8566, 2.3522, -1) // then take it out again
		ix.Remove(48.8566, 2.3522, -1)
	}
}

func BenchmarkIndexNearby(b *testing.B) {
	ix := benchIndex(6) // cells 611 m tall, 800 m wide
	b.ReportAllocs()
	for b.Loop() {
		ix.Nearby(48.8566, 2.3522, 1000) // about 80 hits
	}
}
