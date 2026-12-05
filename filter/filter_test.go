package filter

import (
	"fmt"
	"math"
	"math/rand/v2"
	"testing"
)

// testFilter is the conformance suite every Filter implementation runs.
// newFilter must return an empty filter sized for at least 1000 values with a
// false positive rate of at most 1%.
func testFilter(t *testing.T, newFilter func() Filter[int]) {
	t.Helper()

	t.Run("Empty", func(t *testing.T) {
		f := newFilter()
		for v := range 1000 {
			if f.MayContain(v) {
				t.Fatalf("empty filter: MayContain(%d) = true", v)
			}
		}
	})

	t.Run("NoFalseNegatives", func(t *testing.T) {
		f := newFilter()
		r := rand.New(rand.NewPCG(1, 2))
		values := make([]int, 1000)
		for i := range values {
			values[i] = r.Int()
			f.Add(values[i])
			if !f.MayContain(values[i]) {
				t.Fatalf("MayContain(%d) = false right after Add", values[i])
			}
		}
		for _, v := range values {
			if !f.MayContain(v) {
				t.Fatalf("MayContain(%d) = false after adding 1000 values", v)
			}
		}
	})

	t.Run("AddTwice", func(t *testing.T) {
		f := newFilter()
		f.Add(42)
		f.Add(42)
		if !f.MayContain(42) {
			t.Fatal("MayContain(42) = false after adding it twice")
		}
	})

	t.Run("FalsePositivesAreRare", func(t *testing.T) {
		// A loose bound: each implementation checks its own target rate.
		if rate := measureFalsePositiveRate(t, newFilter(), 1000, 10000); rate > 0.05 {
			t.Fatalf("false positive rate %.4f, want at most 0.05", rate)
		}
	})

	t.Run("String", func(t *testing.T) {
		f := newFilter()
		f.Add(1)
		s := f.String()
		if s == "" || s != f.String() || fmt.Sprint(f) != s {
			t.Fatalf("String() = %q, want a non-empty deterministic string also used by fmt", s)
		}
	})
}

// measureFalsePositiveRate adds n distinct random values to f, checks that
// they are all found, then queries trials random values that were not added
// and returns the share reported as present.
func measureFalsePositiveRate(t *testing.T, f Filter[int], n, trials int) float64 {
	t.Helper()
	r := rand.New(rand.NewPCG(1, 2))
	added := make(map[int]bool, n)
	for len(added) < n {
		v := r.Int()
		if !added[v] {
			added[v] = true
			f.Add(v)
		}
	}
	for v := range added {
		if !f.MayContain(v) {
			t.Fatalf("false negative: MayContain(%d) = false", v)
		}
	}
	positives := 0
	for q := 0; q < trials; {
		v := r.Int()
		if added[v] {
			continue
		}
		q++
		if f.MayContain(v) {
			positives++
		}
	}
	return float64(positives) / float64(trials)
}

// fpTrials returns how many absent values to query to check a false positive
// rate p against the bound 2p: 10000, or more when that would expect fewer
// than 100 false positives. With only 10 expected (p = 0.001), the hash seed
// drawn by each filter pushes the count past 20 in about 0.3% of runs.
func fpTrials(p float64) int {
	return max(10000, int(math.Ceil(100/p)))
}

// mustPanic checks that fn panics with the message want.
func mustPanic(t *testing.T, want string, fn func()) {
	t.Helper()
	defer func() {
		t.Helper()
		r := recover()
		if r == nil {
			t.Fatalf("no panic, want %q", want)
		}
		if got := fmt.Sprint(r); got != want {
			t.Fatalf("panic %q, want %q", got, want)
		}
	}()
	fn()
}

// mustNotAllocate fails t if MayContain allocates on f, for a hit or a miss.
func mustNotAllocate[T any](t *testing.T, f Filter[T], hit, miss T) {
	t.Helper()
	f.Add(hit)
	if n := testing.AllocsPerRun(100, func() { f.MayContain(hit); f.MayContain(miss) }); n != 0 {
		t.Errorf("%T: MayContain allocates %v times per run, want 0", f, n)
	}
}

// TestComparableMayContainDoesNotAllocate guards the comparable
// constructors: maphash.Comparable hashes ints and strings without
// allocating.
func TestComparableMayContainDoesNotAllocate(t *testing.T) {
	mustNotAllocate(t, NewBloomFilter[int](100, 0.01), 1, 2)
	mustNotAllocate(t, NewBloomFilter[string](100, 0.01), "one", "two")
	mustNotAllocate(t, NewCountingBloomFilter[int](100, 0.01), 1, 2)
	mustNotAllocate(t, NewCountingBloomFilter[string](100, 0.01), "one", "two")
	mustNotAllocate(t, NewCuckooFilter[int](100), 1, 2)
	mustNotAllocate(t, NewCuckooFilter[string](100), "one", "two")
}
