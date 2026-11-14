package filter

import (
	"iter"
	"maps"
	"math"
	"math/rand/v2"
	"slices"
	"testing"
)

func TestBloomFilter(t *testing.T) {
	testFilter(t, func() Filter[int] { return NewBloomFilter[int](1000, 0.01) })
}

func TestNewBloomFilterSizing(t *testing.T) {
	tests := []struct {
		n      int
		p      float64
		bits   uint64
		hashes int
	}{
		{1000, 0.01, 9586, 7},
		{1_000_000, 0.01, 9585059, 7},
		{100, 0.001, 1438, 10},
		{1, 0.5, 2, 1},
		{10, 0.99, 1, 1}, // k would round to 0
	}
	for _, tt := range tests {
		f := NewBloomFilter[int](tt.n, tt.p)
		if f.m != tt.bits || f.k != tt.hashes {
			t.Errorf("NewBloomFilter(%d, %v): bits %d, hashes %d, want %d and %d", tt.n, tt.p, f.m, f.k, tt.bits, tt.hashes)
		}
		if want := int((tt.bits + 63) / 64); len(f.bits) != want {
			t.Errorf("NewBloomFilter(%d, %v): %d words, want %d", tt.n, tt.p, len(f.bits), want)
		}
	}
}

// invalidSizes lists arguments every Bloom filter constructor rejects.
var invalidSizes = []struct {
	name string
	n    int
	p    float64
	want string
}{
	{"n zero", 0, 0.01, "filter: n must be at least 1"},
	{"n negative", -5, 0.01, "filter: n must be at least 1"},
	{"rate zero", 10, 0, "filter: false positive rate must be in (0, 1)"},
	{"rate one", 10, 1, "filter: false positive rate must be in (0, 1)"},
	{"rate negative", 10, -0.1, "filter: false positive rate must be in (0, 1)"},
	{"rate above one", 10, 1.5, "filter: false positive rate must be in (0, 1)"},
	{"rate NaN", 10, math.NaN(), "filter: false positive rate must be in (0, 1)"},
	{"too large", math.MaxInt, 1e-300, "filter: filter too large"},
}

func TestNewBloomFilterPanics(t *testing.T) {
	for _, tt := range invalidSizes {
		t.Run(tt.name, func(t *testing.T) {
			mustPanic(t, tt.want, func() { NewBloomFilter[int](tt.n, tt.p) })
		})
	}
}

func TestBloomFilterFalsePositiveRate(t *testing.T) {
	tests := []struct {
		n int
		p float64
	}{
		{1000, 0.01},
		{2000, 0.05},
		{500, 0.1},
		{5000, 0.001},
	}
	for _, tt := range tests {
		rate := measureFalsePositiveRate(t, NewBloomFilter[int](tt.n, tt.p), tt.n, fpTrials(tt.p))
		t.Logf("n %d, target %v: measured %.4f", tt.n, tt.p, rate)
		if rate > 2*tt.p {
			t.Errorf("n %d, target %v: false positive rate %.4f, want at most %v", tt.n, tt.p, rate, 2*tt.p)
		}
	}
}

func TestBloomFilterCustomHasher(t *testing.T) {
	f := NewBloomFilterFunc(100, 0.01, caseInsensitive{})
	f.Add("Gopher")
	for _, s := range []string{"Gopher", "gopher", "GOPHER"} {
		if !f.MayContain(s) {
			t.Errorf("MayContain(%q) = false, want true", s)
		}
	}
}

func TestBloomFilterString(t *testing.T) {
	tests := []struct {
		n    int
		p    float64
		want string
	}{
		{1000, 0.01, "BloomFilter{bits: 9586, hashes: 7}"},
		{1, 0.5, "BloomFilter{bits: 2, hashes: 1}"},
	}
	for _, tt := range tests {
		if got := NewBloomFilter[int](tt.n, tt.p).String(); got != tt.want {
			t.Errorf("String() = %q, want %q", got, tt.want)
		}
	}
}

func TestDoubleHash(t *testing.T) {
	tests := []struct{ x, h1, h2 uint64 }{
		{0, 0, 1},
		{0x0000_0002_0000_0005, 5, 3},
		{0xffff_ffff_ffff_ffff, 0xffff_ffff, 0xffff_ffff},
	}
	for _, tt := range tests {
		if h1, h2 := doubleHash(tt.x); h1 != tt.h1 || h2 != tt.h2 {
			t.Errorf("doubleHash(%#x) = %#x, %#x, want %#x, %#x", tt.x, h1, h2, tt.h1, tt.h2)
		}
	}
}

// TestBloomFilterRandomized compares the filter with a Go map after every
// step of a random sequence of operations.
func TestBloomFilterRandomized(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	f := NewBloomFilter[int](100, 0.05)
	model := map[int]bool{}
	for range 1000 {
		v := r.IntN(300)
		if r.IntN(2) == 0 {
			f.Add(v)
			model[v] = true
		} else if model[v] && !f.MayContain(v) {
			t.Fatalf("false negative: MayContain(%d) = false", v)
		}
		f.checkInvariants(t, maps.Keys(model))
	}
}

// checkInvariants checks that the bit array is exactly the union of the k
// positions of the added values, so no bit was lost or set by mistake, and
// that every added value is found.
func (f *BloomFilter[T]) checkInvariants(t *testing.T, added iter.Seq[T]) {
	t.Helper()
	if want := (f.m + 63) / 64; uint64(len(f.bits)) != want {
		t.Fatalf("%d words for %d bits, want %d", len(f.bits), f.m, want)
	}
	if f.k < 1 {
		t.Fatalf("%d hash functions, want at least 1", f.k)
	}
	want := make([]uint64, len(f.bits))
	for v := range added {
		h1, h2 := doubleHash(hash64(f.hasher, f.seed, v))
		for i := range uint64(f.k) {
			pos := (h1 + i*h2) % f.m
			want[pos/64] |= 1 << (pos % 64)
		}
		if !f.MayContain(v) {
			t.Fatalf("false negative: MayContain(%v) = false", v)
		}
	}
	if !slices.Equal(f.bits, want) {
		t.Fatal("bits differ from the union of the added values' positions")
	}
}
