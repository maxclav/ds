package sketch

import (
	"math"
	"math/rand/v2"
	"slices"
	"testing"
)

// zipfStream returns n values in [0, imax] drawn from a fixed Zipf
// distribution, and the exact count of each.
func zipfStream(n int, imax uint64, seed uint64) ([]int, map[int]uint64) {
	z := rand.NewZipf(rand.New(rand.NewPCG(seed, 1)), 1.1, 1, imax)
	stream := make([]int, n)
	model := map[int]uint64{}
	for i := range stream {
		stream[i] = int(z.Uint64())
		model[stream[i]]++
	}
	return stream, model
}

func TestNewCountMinSketchSizing(t *testing.T) {
	tests := []struct {
		epsilon, delta float64
		width, depth   uint64
	}{
		{0.01, 0.01, 272, 5},
		{0.001, 0.001, 2719, 7},
		{0.5, 0.5, 6, 1},
		{0.9, 0.9, 4, 1},
	}
	for _, tt := range tests {
		s := NewCountMinSketch[int](tt.epsilon, tt.delta)
		if s.width != tt.width || s.depth != tt.depth || uint64(len(s.counts)) != tt.width*tt.depth {
			t.Errorf("NewCountMinSketch(%v, %v): width %d, depth %d, %d counters, want %d and %d",
				tt.epsilon, tt.delta, s.width, s.depth, len(s.counts), tt.width, tt.depth)
		}
	}
}

func TestNewCountMinSketchPanics(t *testing.T) {
	tests := []struct {
		name           string
		epsilon, delta float64
		want           string
	}{
		{"epsilon zero", 0, 0.1, "sketch: epsilon must be in (0, 1)"},
		{"epsilon one", 1, 0.1, "sketch: epsilon must be in (0, 1)"},
		{"epsilon NaN", math.NaN(), 0.1, "sketch: epsilon must be in (0, 1)"},
		{"delta zero", 0.1, 0, "sketch: delta must be in (0, 1)"},
		{"delta one", 0.1, 1, "sketch: delta must be in (0, 1)"},
		{"delta NaN", 0.1, math.NaN(), "sketch: delta must be in (0, 1)"},
		{"too large", 1e-300, 0.5, "sketch: sketch too large"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mustPanic(t, tt.want, func() { NewCountMinSketch[int](tt.epsilon, tt.delta) })
		})
	}
}

// checkCountMin checks every value in [0, imax] against model: the estimate
// never under-counts nor exceeds Total, and returns how many values exceed
// the true count by more than epsilon*Total.
func checkCountMin(t *testing.T, s *CountMinSketch[int], model map[int]uint64, imax int, epsilon float64) (over int) {
	t.Helper()
	var total uint64
	for _, c := range model {
		total += c
	}
	if s.Total() != total {
		t.Fatalf("Total() = %d, want %d", s.Total(), total)
	}
	for v := range imax + 1 {
		got := s.Estimate(v)
		if got < model[v] || got > total {
			t.Fatalf("Estimate(%d) = %d, want in [%d, %d]", v, got, model[v], total)
		}
		if float64(got-model[v]) > epsilon*float64(total) {
			over++
		}
	}
	return over
}

func TestCountMinSketchBound(t *testing.T) {
	const epsilon, delta, imax = 0.001, 0.01, 20_000
	s := NewCountMinSketchFunc(epsilon, delta, identity)
	stream, model := zipfStream(200_000, imax, 1)
	for _, v := range stream {
		s.Add(v, 1)
	}
	over := checkCountMin(t, s, model, imax, epsilon) // values never added too
	t.Logf("%d of %d values over-counted by more than epsilon*N", over, imax+1)
	if float64(over) > delta*(imax+1) {
		t.Fatalf("%d values over the bound, want at most %v of %d", over, delta, imax+1)
	}
}

func TestCountMinSketchWeighted(t *testing.T) {
	// The default constructor's seed varies, but never under-counting does not.
	s := NewCountMinSketch[int](0.05, 0.1)
	r := rand.New(rand.NewPCG(3, 4))
	model := map[int]uint64{}
	for range 5000 {
		v, c := r.IntN(500), uint64(r.IntN(10))
		s.Add(v, c)
		model[v] += c
	}
	checkCountMin(t, s, model, 600, 0.05)
}

func TestCountMinSketchMerge(t *testing.T) {
	a := NewCountMinSketchFunc(0.01, 0.01, identity)
	b := NewCountMinSketchFunc(0.01, 0.01, identity)
	all := NewCountMinSketchFunc(0.01, 0.01, identity)
	streamA, _ := zipfStream(10_000, 1000, 5)
	streamB, _ := zipfStream(10_000, 1000, 6)
	for _, v := range streamA {
		a.Add(v, 1)
		all.Add(v, 1)
	}
	for _, v := range streamB {
		b.Add(v, 2)
		all.Add(v, 2)
	}
	if err := a.Merge(b); err != nil {
		t.Fatalf("Merge: %v", err)
	}
	if !slices.Equal(a.counts, all.counts) || a.Total() != all.Total() {
		t.Fatal("merged counters differ from one sketch of both streams")
	}
}

func TestCountMinSketchMergeIncompatible(t *testing.T) {
	err := NewCountMinSketch[int](0.01, 0.01).Merge(NewCountMinSketch[int](0.01, 0.001))
	mustIncompatible(t, err, "sketch: incompatible sketches: width 272 and 272, depth 5 and 7")
	err = NewCountMinSketch[int](0.01, 0.01).Merge(NewCountMinSketch[int](0.02, 0.01))
	mustIncompatible(t, err, "sketch: incompatible sketches: width 272 and 136, depth 5 and 5")
}

func TestCountMinSketchOverflow(t *testing.T) {
	s := NewCountMinSketch[int](0.1, 0.1)
	s.Add(1, math.MaxUint64)
	mustPanic(t, "sketch: total count overflows uint64", func() { s.Add(2, 1) })
	if got := s.Estimate(1); got != math.MaxUint64 {
		t.Fatalf("Estimate(1) = %d after a failed Add, want max", got)
	}
	mustPanic(t, "sketch: total count overflows uint64", func() { _ = s.Merge(s) })
}

func TestCountMinSketchClear(t *testing.T) {
	s := NewCountMinSketch[string](0.1, 0.1)
	s.Add("a", 5)
	s.Clear()
	if s.Total() != 0 || s.Estimate("a") != 0 {
		t.Fatalf("after Clear: Total() = %d, Estimate(a) = %d, want 0 and 0", s.Total(), s.Estimate("a"))
	}
}

func TestCountMinSketchString(t *testing.T) {
	if got, want := NewCountMinSketch[int](0.01, 0.01).String(), "CountMinSketch{width: 272, depth: 5}"; got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
}
