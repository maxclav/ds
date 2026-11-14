package filter

import (
	"iter"
	"maps"
	"math/rand/v2"
	"slices"
	"testing"
)

func TestCuckooFilter(t *testing.T) {
	testFilter(t, func() Filter[int] { return NewCuckooFilter[int](1000) })
}

func TestNewCuckooFilterSizing(t *testing.T) {
	tests := []struct{ capacity, buckets int }{
		{1, 1},
		{3, 1},
		{4, 2}, // 4 slots would be 100% full
		{5, 2},
		{8, 4},
		{980, 256}, // 95.7% full at capacity
		{1000, 512},
		{1 << 14, 1 << 13},
	}
	for _, tt := range tests {
		if got := len(NewCuckooFilter[int](tt.capacity).buckets); got != tt.buckets {
			t.Errorf("NewCuckooFilter(%d): %d buckets, want %d", tt.capacity, got, tt.buckets)
		}
	}
}

func TestNewCuckooFilterPanics(t *testing.T) {
	for _, capacity := range []int{0, -1} {
		mustPanic(t, "filter: capacity must be at least 1", func() { NewCuckooFilter[int](capacity) })
	}
}

func TestCuckooFilterAddPanicsWhenFull(t *testing.T) {
	f := NewCuckooFilter[int](1) // one bucket: every value competes for 4 slots
	for v := range bucketSize {
		f.Add(v)
	}
	mustPanic(t, "filter: cuckoo filter is full", func() { f.Add(99) })
	if f.Len() != bucketSize {
		t.Fatalf("Len() = %d after a failed Add, want %d", f.Len(), bucketSize)
	}
	for v := range bucketSize {
		if !f.MayContain(v) {
			t.Fatalf("MayContain(%d) = false after a failed Add", v)
		}
	}
}

// TestCuckooFilterFillUntilFull adds values until TryAdd fails, then checks
// that the failed insertion lost none of the stored fingerprints.
func TestCuckooFilterFillUntilFull(t *testing.T) {
	for _, capacity := range []int{1, 100, 1 << 14} {
		f := NewCuckooFilter[int](capacity)
		r := rand.New(rand.NewPCG(1, 2))
		model := map[int]int{}
		var added []int
		for {
			v := r.Int()
			if !f.TryAdd(v) {
				break
			}
			added = append(added, v)
			model[v]++
		}
		if f.Len() != len(added) {
			t.Fatalf("capacity %d: Len() = %d, want %d", capacity, f.Len(), len(added))
		}
		for _, v := range added {
			if !f.MayContain(v) {
				t.Fatalf("capacity %d: MayContain(%d) = false after a failed TryAdd", capacity, v)
			}
		}
		f.checkInvariants(t, maps.All(model))

		slots := len(f.buckets) * bucketSize
		load := float64(len(added)) / float64(slots)
		t.Logf("capacity %d: %d of %d slots used (%.1f%%)", capacity, len(added), slots, 100*load)
		switch {
		case capacity == 1 && len(added) != bucketSize:
			t.Errorf("capacity 1: %d values fit, want %d", len(added), bucketSize)
		case capacity == 1<<14 && load < 0.9:
			t.Errorf("capacity %d: load %.3f when full, want at least 0.9", capacity, load)
		}
	}
}

func TestCuckooFilterFailedTryAddLeavesTableUnchanged(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4))
	for range 20 {
		f := NewCuckooFilter[int](64)
		for {
			before := slices.Clone(f.buckets)
			if !f.TryAdd(r.Int()) {
				if !slices.Equal(f.buckets, before) {
					t.Fatal("a failed TryAdd changed the table")
				}
				break
			}
		}
	}
}

func TestCuckooFilterRemove(t *testing.T) {
	// With 1000 values of room and 2 values in, a false positive is
	// astronomically unlikely, so absent values are reported absent.
	tests := []struct {
		name            string
		add, remove     []string
		removed         []bool
		present, absent []string
	}{
		{"remove only value", []string{"a"}, []string{"a"}, []bool{true}, nil, []string{"a"}},
		{"remove one of two", []string{"a", "b"}, []string{"a"}, []bool{true}, []string{"b"}, []string{"a"}},
		{"duplicate removed once", []string{"a", "a"}, []string{"a"}, []bool{true}, []string{"a"}, nil},
		{"duplicate removed twice", []string{"a", "a"}, []string{"a", "a"}, []bool{true, true}, nil, []string{"a"}},
		{"remove absent value", []string{"a"}, []string{"b"}, []bool{false}, []string{"a"}, []string{"b"}},
		{"remove from empty", nil, []string{"a"}, []bool{false}, nil, []string{"a"}},
		{"remove more than added", []string{"a", "b"}, []string{"a", "a"}, []bool{true, false}, []string{"b"}, []string{"a"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := NewCuckooFilter[string](1000)
			for _, v := range tt.add {
				f.Add(v)
			}
			removed := 0
			for i, v := range tt.remove {
				if got := f.Remove(v); got != tt.removed[i] {
					t.Errorf("Remove(%q) #%d = %v, want %v", v, i, got, tt.removed[i])
				} else if got {
					removed++
				}
			}
			if want := len(tt.add) - removed; f.Len() != want {
				t.Errorf("Len() = %d, want %d", f.Len(), want)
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
		})
	}
}

func TestCuckooFilterDuplicates(t *testing.T) {
	// One value can be stored once per slot of its two buckets: 8 times, or
	// 4 when both candidate buckets happen to be the same.
	for v := range 50 {
		f := NewCuckooFilter[int](1000)
		i1, fp := f.locate(v)
		want := 2 * bucketSize
		if f.altIndex(i1, fp) == i1 {
			want = bucketSize
		}
		copies := 0
		for f.TryAdd(v) {
			copies++
		}
		if copies != want || f.Len() != want {
			t.Fatalf("value %d: stored %d copies (Len %d), want %d", v, copies, f.Len(), want)
		}
		for range copies {
			if !f.Remove(v) {
				t.Fatalf("value %d: Remove = false while copies remain", v)
			}
		}
		if f.Remove(v) || f.MayContain(v) || f.Len() != 0 {
			t.Fatalf("value %d: still present after removing every copy", v)
		}
	}
}

func TestCuckooFilterAltIndexIsInvolution(t *testing.T) {
	for _, capacity := range []int{1, 100, 1000} {
		f := NewCuckooFilter[int](capacity)
		for x := range 1<<16 - 1 {
			fp := uint16(x + 1) // fingerprints are 1 to 0xffff
			for _, i := range []uint64{0, 1, f.mask()} {
				i &= f.mask()
				j := f.altIndex(i, fp)
				if j > f.mask() || f.altIndex(j, fp) != i {
					t.Fatalf("capacity %d, fingerprint %d: altIndex(%d) = %d, back to %d", capacity, fp, i, j, f.altIndex(j, fp))
				}
			}
		}
	}
}

func TestCuckooFilterFalsePositiveRate(t *testing.T) {
	// 15600 values of room give 4096 buckets; 14000 values fill 85% of the
	// slots. The target is the bound for a full table, 8 slots compared per
	// lookup: 8/65535. It is about 100 times lower than a Bloom filter's, so
	// it takes far more than 10000 queries to measure.
	target := 2 * bucketSize / float64(1<<16-1)
	rate := measureFalsePositiveRate(t, NewCuckooFilter[int](15600), 14000, 300_000)
	t.Logf("target %.6f: measured %.6f", target, rate)
	if rate > 2*target {
		t.Errorf("false positive rate %.6f, want at most %.6f", rate, 2*target)
	}
}

func TestCuckooFilterCustomHasher(t *testing.T) {
	f := NewCuckooFilterFunc(100, caseInsensitive{})
	f.Add("Gopher")
	if !f.MayContain("GOPHER") {
		t.Fatal(`MayContain("GOPHER") = false, want true`)
	}
	if !f.Remove("gopher") || f.MayContain("Gopher") {
		t.Fatal(`Remove("gopher") did not remove "Gopher"`)
	}
}

func TestCuckooFilterString(t *testing.T) {
	f := NewCuckooFilter[int](1000)
	if got, want := f.String(), "CuckooFilter{buckets: 512, fingerprints: 0}"; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
	f.Add(1)
	f.Add(1)
	f.Add(2)
	if got, want := f.String(), "CuckooFilter{buckets: 512, fingerprints: 3}"; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
}

// TestCuckooFilterRandomized compares the filter with a multiset (a Go map of
// counts) after every step of a random sequence of operations, on a table
// small enough to fill up, kick fingerprints around and reject insertions.
func TestCuckooFilterRandomized(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	f := NewCuckooFilter[int](64)
	model := map[int]int{}
	for range 2000 {
		cuckooStep(t, f, model, r.IntN(4), r.IntN(200))
		f.checkInvariants(t, maps.All(model))
	}
}

// cuckooStep applies one operation to f and model and checks its result:
// op 0 is TryAdd, 1 is Remove, 2 is MayContain, 3 is Add.
func cuckooStep(t *testing.T, f *CuckooFilter[int], model map[int]int, op, v int) {
	t.Helper()
	switch op {
	case 0, 3:
		before := slices.Clone(f.buckets)
		added := true
		if op == 0 {
			added = f.TryAdd(v)
		} else {
			func() {
				defer func() {
					if r := recover(); r != nil {
						if r != "filter: cuckoo filter is full" {
							panic(r)
						}
						added = false
					}
				}()
				f.Add(v)
			}()
		}
		if added {
			model[v]++
		} else if !slices.Equal(f.buckets, before) {
			t.Fatalf("a failed insertion of %d changed the table", v)
		}
	case 1:
		switch {
		case model[v] > 0:
			if !f.Remove(v) {
				t.Fatalf("Remove(%d) = false, want true", v)
			}
			if model[v]--; model[v] == 0 {
				delete(model, v)
			}
		case !f.MayContain(v):
			if f.Remove(v) {
				t.Fatalf("Remove(%d) = true for a value MayContain rejects", v)
			}
		}
		// Removing a false positive is skipped: it legitimately deletes the
		// fingerprint of another value and breaks the model.
	case 2:
		if model[v] > 0 && !f.MayContain(v) {
			t.Fatalf("false negative: MayContain(%d) = false", v)
		}
	}
}

// checkInvariants checks that the table has a power-of-two size, that Len
// counts the stored fingerprints, and that the stored fingerprints are
// exactly those of the values in the filter, each in one of its two buckets.
// Fingerprints are grouped by (fingerprint, bucket pair) since equal
// fingerprints sharing a pair of buckets cannot be told apart.
func (f *CuckooFilter[T]) checkInvariants(t *testing.T, counts iter.Seq2[T, int]) {
	t.Helper()
	if n := len(f.buckets); n == 0 || n&(n-1) != 0 {
		t.Fatalf("%d buckets, want a power of two", n)
	}
	type key struct {
		fp   uint16
		pair uint64 // the smaller bucket index of the pair
	}
	stored := make(map[key]int, f.count)
	n := 0
	for i, b := range f.buckets {
		for _, fp := range b {
			if fp != 0 {
				n++
				stored[key{fp, min(uint64(i), f.altIndex(uint64(i), fp))}]++
			}
		}
	}
	if n != f.count {
		t.Fatalf("Len() = %d, but %d fingerprints are stored", f.count, n)
	}
	want := make(map[key]int, f.count)
	for v, c := range counts {
		if c == 0 {
			continue
		}
		i1, fp := f.locate(v)
		want[key{fp, min(i1, f.altIndex(i1, fp))}] += c
		if !f.MayContain(v) {
			t.Fatalf("false negative: MayContain(%v) = false", v)
		}
	}
	if !maps.Equal(stored, want) {
		t.Fatalf("stored fingerprints %v, want %v", stored, want)
	}
}
