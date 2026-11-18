package sketch

import (
	"math"
	"slices"
	"testing"
)

// hllWithin reports whether estimate is within 3 standard errors
// (3 * 1.04/sqrt(m)) of n.
func hllWithin(estimate uint64, n, p int) bool {
	bound := 3 * 1.04 / math.Sqrt(float64(int(1)<<p)) * float64(n)
	return math.Abs(float64(estimate)-float64(n)) <= bound
}

func TestHyperLogLogAccuracy(t *testing.T) {
	const n = 100_000
	for p := 4; p <= 18; p++ {
		h := NewHyperLogLogFunc(p, identity)
		for v := range n {
			h.Add(v)
		}
		got := h.Count()
		t.Logf("p %d: %d distinct estimated as %d (%+.2f%%)", p, n, got, 100*(float64(got)-n)/n)
		if !hllWithin(got, n, p) {
			t.Errorf("p %d: Count() = %d, want within 3 standard errors of %d", p, got, n)
		}
	}
}

func TestHyperLogLogSmallCounts(t *testing.T) {
	// Linear counting makes small counts nearly exact.
	for _, n := range []int{0, 1, 2, 10, 100, 1000} {
		h := NewHyperLogLogFunc(14, identity)
		for v := range n {
			h.Add(v)
		}
		if got := h.Count(); !hllWithin(got, n, 14) {
			t.Errorf("Count() = %d after %d distinct values", got, n)
		}
	}
}

func TestHyperLogLogDuplicates(t *testing.T) {
	once := NewHyperLogLog[int](10)
	many := NewHyperLogLog[int](10)
	for v := range 1000 {
		once.Add(v)
		for range 3 {
			many.Add(v)
		}
	}
	if !slices.Equal(once.registers, many.registers) {
		t.Fatal("adding each value three times changed the registers")
	}
}

func TestHyperLogLogRegisters(t *testing.T) {
	// Recompute each register bit by bit: the top p bits of the mixed hash
	// pick it, and it keeps the largest position of the first 1 bit after
	// them, capped at 64-p+1 when they are all 0.
	for _, p := range []int{4, 10, 18} {
		h := NewHyperLogLogFunc(p, identity)
		want := make([]uint8, 1<<p)
		for v := range 5000 {
			h.Add(v)
			x := mix64(uint64(v))
			rank := uint8(1)
			for b := 63 - p; b >= 0 && x>>b&1 == 0; b-- {
				rank++
			}
			want[x>>(64-p)] = max(want[x>>(64-p)], rank)
		}
		h.Add(0) // mix64(0) = 0: register 0, rank capped
		want[0] = uint8(64 - p + 1)
		if !slices.Equal(h.registers, want) {
			t.Fatalf("p %d: registers differ from the bit-by-bit model", p)
		}
	}
}

func TestHyperLogLogMerge(t *testing.T) {
	a := NewHyperLogLogFunc(12, identity)
	b := NewHyperLogLogFunc(12, identity)
	all := NewHyperLogLogFunc(12, identity)
	for v := range 60_000 {
		a.Add(v)
		all.Add(v)
	}
	for v := 40_000; v < 100_000; v++ {
		b.Add(v)
		all.Add(v)
	}
	if err := a.Merge(b); err != nil {
		t.Fatalf("Merge: %v", err)
	}
	if !slices.Equal(a.registers, all.registers) {
		t.Fatal("merged registers differ from one sketch of both streams")
	}
	if got := a.Count(); !hllWithin(got, 100_000, 12) {
		t.Errorf("merged Count() = %d, want about 100000", got)
	}
	if err := a.Merge(a); err != nil || !slices.Equal(a.registers, all.registers) {
		t.Fatalf("merging a sketch with itself changed it (err %v)", err)
	}
}

func TestHyperLogLogMergeDefault(t *testing.T) {
	// Default sketches share one seed, so they merge exactly.
	a, b, all := NewHyperLogLog[string](8), NewHyperLogLog[string](8), NewHyperLogLog[string](8)
	for _, s := range []string{"a", "b", "c"} {
		a.Add(s)
		all.Add(s)
	}
	for _, s := range []string{"c", "d"} {
		b.Add(s)
		all.Add(s)
	}
	if err := a.Merge(b); err != nil || !slices.Equal(a.registers, all.registers) {
		t.Fatalf("Merge of default sketches differs from one sketch of both (err %v)", err)
	}
}

func TestHyperLogLogMergeIncompatible(t *testing.T) {
	err := NewHyperLogLog[int](10).Merge(NewHyperLogLog[int](11))
	mustIncompatible(t, err, "sketch: incompatible sketches: precision 10 and 11")
}

func TestHyperLogLogClear(t *testing.T) {
	h := NewHyperLogLog[int](6)
	for v := range 100 {
		h.Add(v)
	}
	h.Clear()
	if got := h.Count(); got != 0 {
		t.Fatalf("Count() = %d after Clear, want 0", got)
	}
	h.Add(1)
	if got := h.Count(); got != 1 {
		t.Fatalf("Count() = %d after Clear and one Add, want 1", got)
	}
}

func TestHyperLogLogString(t *testing.T) {
	if got, want := NewHyperLogLog[int](14).String(), "HyperLogLog{precision: 14, registers: 16384}"; got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
}

func TestNewHyperLogLogPanics(t *testing.T) {
	for _, p := range []int{-1, 0, 3, 19, 64} {
		mustPanic(t, "sketch: precision must be in [4, 18]", func() { NewHyperLogLog[int](p) })
	}
}

func TestHLLAlpha(t *testing.T) {
	tests := []struct {
		m    int
		want float64
	}{
		{16, 0.673},
		{32, 0.697},
		{64, 0.709},
		{128, 0.7213 / (1 + 1.079/128)},
	}
	for _, tt := range tests {
		if got := hllAlpha(tt.m); got != tt.want {
			t.Errorf("hllAlpha(%d) = %v, want %v", tt.m, got, tt.want)
		}
	}
}
