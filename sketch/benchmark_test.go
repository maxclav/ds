package sketch

import (
	"math"
	"math/rand/v2"
	"testing"
)

const benchSize = 1 << 16

func BenchmarkHyperLogLogAdd(b *testing.B) {
	h := NewHyperLogLog[int](14)
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		h.Add(i)
		i++
	}
}

func BenchmarkHyperLogLogCount(b *testing.B) {
	h := NewHyperLogLog[int](14)
	for i := range benchSize {
		h.Add(i)
	}
	b.ReportAllocs()
	for b.Loop() {
		h.Count()
	}
}

func BenchmarkCountMinSketchAdd(b *testing.B) {
	s := NewCountMinSketch[int](0.001, 0.01)
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		s.Add(i, 1)
		i++
	}
}

func BenchmarkCountMinSketchEstimate(b *testing.B) {
	s := NewCountMinSketch[int](0.001, 0.01)
	for i := range benchSize {
		s.Add(i, 1)
	}
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		s.Estimate(i)
		i = (i + 1) % (2 * benchSize) // half present, half absent
	}
}

func BenchmarkSpaceSavingAdd(b *testing.B) {
	stream, _ := zipfStream(benchSize, benchSize, 1)
	s := NewSpaceSaving[int](100)
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		s.Add(stream[i%benchSize], 1) // mostly increments, some replacements
		i++
	}
}

func BenchmarkSpaceSavingEstimate(b *testing.B) {
	stream, _ := zipfStream(benchSize, benchSize, 1)
	s := NewSpaceSaving[int](100)
	for _, v := range stream {
		s.Add(v, 1)
	}
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		s.Estimate(stream[i%benchSize])
		i++
	}
}

func BenchmarkSpaceSavingTop(b *testing.B) {
	stream, _ := zipfStream(benchSize, benchSize, 1)
	s := NewSpaceSaving[int](100)
	for _, v := range stream {
		s.Add(v, 1)
	}
	b.ReportAllocs()
	for b.Loop() {
		for range s.Top() { // sorts all k counters
		}
	}
}

// lognormal returns n fixed values spread over several orders of magnitude.
func lognormal(n int) []float64 {
	r := rand.New(rand.NewPCG(1, 2))
	values := make([]float64, n)
	for i := range values {
		values[i] = math.Exp(2 * r.NormFloat64())
	}
	return values
}

func BenchmarkDDSketchAdd(b *testing.B) {
	values := lognormal(benchSize)
	s := NewDDSketch(0.01)
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		s.Add(values[i%benchSize])
		i++
	}
}

func BenchmarkDDSketchQuantile(b *testing.B) {
	s := NewDDSketch(0.01)
	for _, v := range lognormal(benchSize) {
		s.Add(v)
	}
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		s.Quantile(float64(i%101) / 100)
		i++
	}
}
