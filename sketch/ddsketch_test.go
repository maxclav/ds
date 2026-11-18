package sketch

import (
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"testing"
)

// quantiles lists the q checked against an exact sorted slice.
var quantiles = func() []float64 {
	qs := []float64{0.001, 0.999}
	for i := range 101 {
		qs = append(qs, float64(i)/100)
	}
	return qs
}()

// checkQuantiles checks every q in quantiles against the exact sorted values:
// the estimate is within alpha of the value of rank floor(q*(n-1)). A tiny
// slack absorbs float64 rounding at bucket boundaries.
func checkQuantiles(t *testing.T, s *DDSketch, values []float64) {
	t.Helper()
	sorted := slices.Sorted(slices.Values(values))
	if s.Count() != uint64(len(sorted)) {
		t.Fatalf("Count() = %d, want %d", s.Count(), len(sorted))
	}
	for _, q := range quantiles {
		got, ok := s.Quantile(q)
		if len(sorted) == 0 {
			if ok || got != 0 {
				t.Fatalf("empty: Quantile(%v) = %v, %v, want 0, false", q, got, ok)
			}
			continue
		}
		want := sorted[int(q*float64(len(sorted)-1))]
		if !ok || math.Abs(got-want) > s.alpha*math.Abs(want)*(1+1e-9) {
			t.Fatalf("alpha %v, n %d: Quantile(%v) = %v, %v, want %v within %v",
				s.alpha, len(sorted), q, got, ok, want, s.alpha)
		}
	}
}

func TestDDSketchAccuracy(t *testing.T) {
	r := rand.New(rand.NewPCG(11, 12))
	datasets := []struct {
		name string
		next func() float64
	}{
		{"lognormal", func() float64 { return math.Exp(2 * r.NormFloat64()) }},
		{"normal", func() float64 { return 100 * r.NormFloat64() }},
		{"integers", func() float64 { return float64(r.IntN(21) - 10) }}, // many zeros and ties
		{"extremes", func() float64 { return math.Copysign(math.Pow(10, 600*r.Float64()-300), r.NormFloat64()) }},
		{"constant", func() float64 { return 42 }},
	}
	for _, d := range datasets {
		for _, alpha := range []float64{0.001, 0.01, 0.05, 0.5} {
			s := NewDDSketch(alpha)
			values := make([]float64, 20_000)
			for i := range values {
				values[i] = d.next()
				s.Add(values[i])
			}
			t.Run(fmt.Sprintf("%s/alpha=%v", d.name, alpha), func(t *testing.T) { checkQuantiles(t, s, values) })
		}
	}
}

func TestDDSketchFloatLimits(t *testing.T) {
	s := NewDDSketch(0.01)
	values := []float64{
		math.MaxFloat64, -math.MaxFloat64, math.SmallestNonzeroFloat64 * (1 << 52), // smallest normal
		math.Copysign(0, -1), 1, -1,
	}
	for _, v := range values {
		s.Add(v)
	}
	checkQuantiles(t, s, values)
	if got, _ := s.Quantile(1); got != math.MaxFloat64 {
		t.Fatalf("Quantile(1) = %v, want MaxFloat64 (the bucket's value overflows)", got)
	}
}

func TestDDSketchStoreGrowth(t *testing.T) {
	// Descending values prepend buckets, ascending ones append.
	s := NewDDSketch(0.01)
	var values []float64
	for i := 1000; i > 0; i-- {
		values = append(values, float64(i), -float64(i))
	}
	for i := 1001; i < 2000; i++ {
		values = append(values, float64(i)/1e6)
	}
	for _, v := range values {
		s.Add(v)
	}
	checkQuantiles(t, s, values)
	if s.pos.total+s.neg.total+s.zero != s.Count() {
		t.Fatalf("store totals %d + %d + %d, want %d", s.pos.total, s.neg.total, s.zero, s.Count())
	}
}

func TestDDSketchMerge(t *testing.T) {
	r := rand.New(rand.NewPCG(13, 14))
	a, b, all := NewDDSketch(0.02), NewDDSketch(0.02), NewDDSketch(0.02)
	var values []float64
	for i := range 10_000 {
		v := math.Exp(3*r.NormFloat64()) - 5 // some negative
		if i%2 == 0 {
			v *= 1000 // b spans a wider range than a
			b.Add(v)
		} else {
			a.Add(v)
		}
		all.Add(v)
		values = append(values, v)
	}
	if err := a.Merge(b); err != nil {
		t.Fatalf("Merge: %v", err)
	}
	checkQuantiles(t, a, values)
	for _, q := range quantiles {
		got, _ := a.Quantile(q)
		want, _ := all.Quantile(q)
		if got != want {
			t.Fatalf("merged Quantile(%v) = %v, one sketch of both streams gives %v", q, got, want)
		}
	}
}

func TestDDSketchMergeSelfAndEmpty(t *testing.T) {
	s := NewDDSketch(0.01)
	empty := NewDDSketch(0.01)
	if err := empty.Merge(NewDDSketch(0.01)); err != nil {
		t.Fatalf("Merge(empty) into empty: %v", err)
	}
	checkQuantiles(t, empty, nil)
	values := []float64{3, -2, 0, 7}
	for _, v := range values {
		s.Add(v)
	}
	if err := empty.Merge(s); err != nil {
		t.Fatalf("Merge into empty: %v", err)
	}
	checkQuantiles(t, empty, values)
	if err := s.Merge(s); err != nil {
		t.Fatalf("Merge(self): %v", err)
	}
	checkQuantiles(t, s, append(values, values...))
}

func TestDDSketchMergeIncompatible(t *testing.T) {
	err := NewDDSketch(0.01).Merge(NewDDSketch(0.02))
	mustIncompatible(t, err, "sketch: incompatible sketches: relative accuracy 0.01 and 0.02")
}

func TestDDSketchClear(t *testing.T) {
	s := NewDDSketch(0.01)
	for _, v := range []float64{-5, 0, 5} {
		s.Add(v)
	}
	s.Clear()
	checkQuantiles(t, s, nil)
	s.Add(2)
	checkQuantiles(t, s, []float64{2})
}

func TestDDSketchString(t *testing.T) {
	s := NewDDSketch(0.01)
	s.Add(1)
	s.Add(2)
	if got, want := s.String(), "DDSketch{alpha: 0.01, count: 2}"; got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
}

func TestDDSketchPanics(t *testing.T) {
	for _, alpha := range []float64{0, 1, -0.1, 1e-10, math.NaN()} {
		mustPanic(t, "sketch: relative accuracy must be in [1e-9, 1)", func() { NewDDSketch(alpha) })
	}
	s := NewDDSketch(0.01)
	for _, x := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		mustPanic(t, "sketch: NaN or infinite value", func() { s.Add(x) })
	}
	for _, q := range []float64{-0.1, 1.1, math.NaN()} {
		mustPanic(t, "sketch: quantile must be in [0, 1]", func() { s.Quantile(q) })
	}
	if s.Count() != 0 {
		t.Fatalf("Count() = %d after rejected values, want 0", s.Count())
	}
}
