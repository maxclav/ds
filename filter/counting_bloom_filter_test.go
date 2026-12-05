package filter

import (
	"iter"
	"maps"
	"math"
	"math/rand/v2"
	"slices"
	"testing"
)

func TestCountingBloomFilter(t *testing.T) {
	testFilter(t, func() Filter[int] { return NewCountingBloomFilter[int](1000, 0.01) })
}

func TestNewCountingBloomFilterSizing(t *testing.T) {
	// Sized exactly like a Bloom filter, one counter per bit.
	for _, n := range []int{1, 100, 1000, 12345} {
		for _, p := range []float64{0.5, 0.01, 0.001} {
			b := NewBloomFilter[int](n, p)
			c := NewCountingBloomFilter[int](n, p)
			if uint64(len(c.counters)) != b.m || c.k != b.k {
				t.Errorf("(%d, %v): %d counters, %d hashes, want %d and %d", n, p, len(c.counters), c.k, b.m, b.k)
			}
		}
	}
}

func TestNewCountingBloomFilterPanics(t *testing.T) {
	for _, tt := range invalidSizes {
		t.Run(tt.name, func(t *testing.T) {
			mustPanic(t, tt.want, func() { NewCountingBloomFilter[int](tt.n, tt.p) })
		})
	}
}

func TestCountingBloomFilterFalsePositiveRate(t *testing.T) {
	tests := []struct {
		n int
		p float64
	}{
		{1000, 0.01},
		{2000, 0.05},
		{5000, 0.001},
	}
	for _, tt := range tests {
		rate := measureFalsePositiveRate(t, NewCountingBloomFilter[int](tt.n, tt.p), tt.n, fpTrials(tt.p))
		t.Logf("n %d, target %v: measured %.4f", tt.n, tt.p, rate)
		if rate > 2*tt.p {
			t.Errorf("n %d, target %v: false positive rate %.4f, want at most %v", tt.n, tt.p, rate, 2*tt.p)
		}
	}
}

func TestCountingBloomFilterRemove(t *testing.T) {
	// With 1000 values of room and 2 values in, a false positive is
	// astronomically unlikely, so absent values are reported absent.
	tests := []struct {
		name            string
		add, remove     []string
		present, absent []string
		left            int // occurrences still in the filter
	}{
		{"remove only value", []string{"a"}, []string{"a"}, nil, []string{"a"}, 0},
		{"remove one of two", []string{"a", "b"}, []string{"a"}, []string{"b"}, []string{"a"}, 1},
		{"duplicate removed once", []string{"a", "a"}, []string{"a"}, []string{"a"}, nil, 1},
		{"duplicate removed twice", []string{"a", "a"}, []string{"a", "a"}, nil, []string{"a"}, 0},
		{"remove absent value", []string{"a"}, []string{"b"}, []string{"a"}, []string{"b"}, 1},
		{"remove from empty", nil, []string{"a", "a"}, nil, []string{"a"}, 0},
		{"remove more than added", []string{"a", "b"}, []string{"a", "a"}, []string{"b"}, []string{"a"}, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := NewCountingBloomFilter[string](1000, 0.01)
			for _, v := range tt.add {
				f.Add(v)
			}
			for _, v := range tt.remove {
				f.Remove(v)
			}
			for _, v := range tt.present {
				if !f.MayContain(v) {
					t.Errorf("MayContain(%q) = false, want true", v)
				}
			}
			for _, v := range tt.absent {
				if f.MayContain(v) {
					t.Errorf("MayContain(%q) = true, want false", v)
				}
			}
			sum := 0
			for _, c := range f.counters {
				sum += int(c)
			}
			if want := tt.left * f.k; sum != want {
				t.Errorf("counters sum to %d, want %d", sum, want)
			}
		})
	}
}

func TestCountingBloomFilterRemoveAll(t *testing.T) {
	f := NewCountingBloomFilter[int](1000, 0.01)
	r := rand.New(rand.NewPCG(1, 2))
	values := make([]int, 1000)
	for i := range values {
		values[i] = r.IntN(300) // with duplicates
		f.Add(values[i])
	}
	for _, v := range values {
		f.Remove(v)
	}
	if i := slices.IndexFunc(f.counters, func(c uint8) bool { return c != 0 }); i >= 0 {
		t.Fatalf("counter %d is %d after removing every value, want 0", i, f.counters[i])
	}
}

func TestCountingBloomFilterSaturation(t *testing.T) {
	f := NewCountingBloomFilter[int](1000, 0.01)
	for range 300 {
		f.Add(7)
	}
	h1, h2 := doubleHash(f.hash(7))
	for i := range uint64(f.k) {
		if c := f.counters[f.position(h1, h2, i)]; c != math.MaxUint8 {
			t.Fatalf("counter %d is %d, want saturated at %d", i, c, math.MaxUint8)
		}
	}
	// A saturated counter has lost its true count and must never go down,
	// even after removing more than was added.
	for range 400 {
		f.Remove(7)
	}
	if !f.MayContain(7) {
		t.Fatal("MayContain(7) = false, saturated counters must stay set")
	}
}

func TestCountingBloomFilterCustomHasher(t *testing.T) {
	f := NewCountingBloomFilterFunc(100, 0.01, caseInsensitive{})
	f.Add("Gopher")
	if !f.MayContain("GOPHER") {
		t.Fatal(`MayContain("GOPHER") = false, want true`)
	}
	f.Remove("gopher")
	if f.MayContain("Gopher") {
		t.Fatal(`MayContain("Gopher") = true after Remove("gopher"), want false`)
	}
}

func TestCountingBloomFilterString(t *testing.T) {
	tests := []struct {
		n    int
		p    float64
		want string
	}{
		{1000, 0.01, "CountingBloomFilter{counters: 9586, hashes: 7}"},
		{1, 0.5, "CountingBloomFilter{counters: 2, hashes: 1}"},
	}
	for _, tt := range tests {
		if got := NewCountingBloomFilter[int](tt.n, tt.p).String(); got != tt.want {
			t.Errorf("String() = %q, want %q", got, tt.want)
		}
	}
}

// TestCountingBloomFilterRandomized compares the filter with a multiset (a Go
// map of counts) after every step of a random sequence of operations.
func TestCountingBloomFilterRandomized(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	f := NewCountingBloomFilter[int](100, 0.05)
	model := map[int]int{}
	for range 2000 {
		v := r.IntN(200)
		switch r.IntN(3) {
		case 0:
			f.Add(v)
			model[v]++
		case 1:
			countingRemove(f, model, v)
		case 2:
			if model[v] > 0 && !f.MayContain(v) {
				t.Fatalf("false negative: MayContain(%d) = false", v)
			}
		}
		f.checkInvariants(t, maps.All(model))
	}
}

// countingRemove removes v from f and model when that keeps the model exact:
// v was added, or f knows v is absent (Remove must then do nothing). Removing
// a false positive is skipped since it legitimately breaks the model.
func countingRemove(f *CountingBloomFilter[int], model map[int]int, v int) {
	switch {
	case model[v] > 0:
		f.Remove(v)
		if model[v]--; model[v] == 0 {
			delete(model, v)
		}
	case !f.MayContain(v):
		f.Remove(v)
	}
}

// checkInvariants checks every counter against the counts of the values in
// the filter: a counter below the maximum is exact, and a counter whose true
// count reached the maximum is saturated (it then stays saturated). It also
// checks that every value in the filter is found.
func (f *CountingBloomFilter[T]) checkInvariants(t *testing.T, counts iter.Seq2[T, int]) {
	t.Helper()
	if f.k < 1 {
		t.Fatalf("%d hash functions, want at least 1", f.k)
	}
	want := make([]int, len(f.counters))
	for v, c := range counts {
		h1, h2 := doubleHash(f.hash(v))
		for i := range uint64(f.k) {
			want[f.position(h1, h2, i)] += c
		}
		if c > 0 && !f.MayContain(v) {
			t.Fatalf("false negative: MayContain(%v) = false", v)
		}
	}
	for i, got := range f.counters {
		if got != math.MaxUint8 && int(got) != want[i] {
			t.Fatalf("counter %d is %d, want %d", i, got, want[i])
		}
		if want[i] >= math.MaxUint8 && got != math.MaxUint8 {
			t.Fatalf("counter %d is %d, want saturated at %d", i, got, math.MaxUint8)
		}
	}
}
