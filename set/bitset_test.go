package set

import (
	"fmt"
	"maps"
	"math"
	"math/bits"
	"math/rand/v2"
	"slices"
	"testing"
)

// checkInvariants checks that the count is the popcount of the words and
// that All yields strictly increasing values.
func (b *Bitset) checkInvariants() error {
	n := 0
	for _, w := range b.words {
		n += bits.OnesCount64(w)
	}
	if n != b.n {
		return fmt.Errorf("count = %d, but the words hold %d bits", b.n, n)
	}
	prev := -1
	for v := range b.All() {
		if v <= prev {
			return fmt.Errorf("All yielded %d after %d", v, prev)
		}
		prev = v
	}
	return checkWalk(b)
}

func TestBitset(t *testing.T) {
	testSet(t, func() Set[int] { return new(Bitset) }) // the zero value
}

func TestBitsetZeroValue(t *testing.T) {
	var b Bitset
	if b.Len() != 0 || b.Contains(0) || b.Remove(0) || b.String() != "[]" {
		t.Errorf("zero Bitset = %v with Len %d, want empty", &b, b.Len())
	}
	b.UnionWith(NewBitset(2))
	b.Add(130)
	mustValid(t, &b)
	mustEqual(t, &b, model(2, 130))
}

func TestBitsetNegative(t *testing.T) {
	b := NewBitset(0, 1)
	mustPanic(t, "set: negative value", func() { b.Add(-1) })
	mustPanic(t, "set: negative value", func() { b.Add(math.MinInt) })
	for _, v := range []int{-1, -64, math.MinInt} {
		if b.Contains(v) {
			t.Errorf("Contains(%d) = true", v)
		}
		if b.Remove(v) {
			t.Errorf("Remove(%d) = true", v)
		}
	}
	mustValid(t, b)
	mustEqual(t, b, model(0, 1))
}

func TestBitsetWordBoundaries(t *testing.T) {
	tests := []struct {
		values []int
		want   string
	}{
		{[]int{63, 0}, "[0 63]"},
		{[]int{64, 63}, "[63 64]"},
		{[]int{128, 127, 64, 0}, "[0 64 127 128]"},
		{[]int{1_000, 5}, "[5 1000]"},
		{[]int{191, 192, 190}, "[190 191 192]"},
	}
	for _, tt := range tests {
		b := NewBitset(tt.values...)
		mustValid(t, b)
		if got := b.String(); got != tt.want {
			t.Errorf("NewBitset(%v) = %s, want %s", tt.values, got, tt.want)
		}
		for _, v := range tt.values {
			if !b.Remove(v) {
				t.Errorf("Remove(%d) = false", v)
			}
		}
		mustValid(t, b)
		mustEqual(t, b, model())
	}
}

func TestBitsetWordOps(t *testing.T) {
	ops := map[string]func(b, other *Bitset){
		"UnionWith":      (*Bitset).UnionWith,
		"IntersectWith":  (*Bitset).IntersectWith,
		"DifferenceWith": (*Bitset).DifferenceWith,
	}
	tests := []struct {
		op      string
		a, b    []int
		want    []int
		wantLen int // len(words) afterwards
	}{
		{"UnionWith", []int{1, 2, 3}, []int{3, 4, 200}, []int{1, 2, 3, 4, 200}, 4},
		{"UnionWith", nil, []int{64}, []int{64}, 2},
		{"UnionWith", []int{500}, nil, []int{500}, 8},
		{"UnionWith", nil, nil, nil, 0},
		{"IntersectWith", []int{1, 64, 200}, []int{1, 64, 65}, []int{1, 64}, 2},
		{"IntersectWith", []int{1, 64}, []int{0, 1, 300}, []int{1}, 2},
		{"IntersectWith", []int{1, 2}, nil, nil, 0},
		{"IntersectWith", nil, []int{1}, nil, 0},
		{"DifferenceWith", []int{1, 2, 3, 200}, []int{2, 200, 300}, []int{1, 3}, 4},
		{"DifferenceWith", []int{1, 2}, []int{500}, []int{1, 2}, 1},
		{"DifferenceWith", []int{1, 2}, nil, []int{1, 2}, 1},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%s(%v,%v)", tt.op, tt.a, tt.b), func(t *testing.T) {
			a, b := NewBitset(tt.a...), NewBitset(tt.b...)
			ops[tt.op](a, b)
			mustValid(t, a)
			mustEqual(t, a, model(tt.want...))
			if len(a.words) != tt.wantLen {
				t.Errorf("len(words) = %d, want %d", len(a.words), tt.wantLen)
			}
			mustValid(t, b)
			mustEqual(t, b, model(tt.b...)) // other is unchanged
		})
	}
	for name, f := range ops {
		t.Run(name+" with itself", func(t *testing.T) {
			a := NewBitset(1, 70, 300)
			f(a, a)
			want := model(1, 70, 300)
			if name == "DifferenceWith" {
				want = model()
			}
			mustValid(t, a)
			mustEqual(t, a, want)
		})
	}
}

func TestBitsetGrowAfterIntersect(t *testing.T) {
	// IntersectWith drops words, which a later Add reuses: they must come
	// back empty.
	b := NewBitset(1, 200, 250)
	b.IntersectWith(NewBitset(1))
	b.Add(255)
	mustValid(t, b)
	mustEqual(t, b, model(1, 255))
	b.UnionWith(NewBitset(130))
	mustValid(t, b)
	mustEqual(t, b, model(1, 130, 255))
}

func TestBitsetUnionWithEmptyWords(t *testing.T) {
	// Remove never shrinks the words, so other can be empty but wide: b
	// must not grow for words that hold nothing.
	other := NewBitset(3, 1_000)
	other.Remove(1_000)
	b := NewBitset(1)
	b.UnionWith(other)
	mustValid(t, b)
	mustEqual(t, b, model(1, 3))
	if len(b.words) != 1 {
		t.Errorf("len(words) = %d, want 1", len(b.words))
	}
	other.Remove(3)
	b.UnionWith(other)
	mustEqual(t, b, model(1, 3))
	if len(b.words) != 1 {
		t.Errorf("len(words) = %d after a union with an empty bitset, want 1", len(b.words))
	}
}

func TestBitsetClearReleases(t *testing.T) {
	b := NewBitset(10_000)
	b.Clear()
	if b.words != nil {
		t.Errorf("Clear kept %d words", len(b.words))
	}
}

// otherValues returns the values of the bitset an opExtra on value combines
// with: every (v%7+1)-th integer from 0 to v, so its length varies with v.
func otherValues(v int) []int {
	var values []int
	for x := 0; x <= v; x += v%7 + 1 {
		values = append(values, x)
	}
	return values
}

// wordOpChecker returns a replay check that makes sure negative values are
// never present and, on opExtra, applies UnionWith, IntersectWith or
// DifferenceWith (picked by the value) to b and to the model.
func wordOpChecker(b *Bitset) func(o op, want map[int]bool) error {
	return func(o op, want map[int]bool) error {
		if neg := -1 - o.value; b.Contains(neg) || b.Remove(neg) {
			return fmt.Errorf("negative value %d reported present", neg)
		}
		if o.kind != opExtra {
			return nil
		}
		values := otherValues(o.value)
		other, keep := NewBitset(values...), model(values...)
		switch o.value % 3 {
		case 0:
			b.UnionWith(other)
			maps.Copy(want, keep)
		case 1:
			b.IntersectWith(other)
			maps.DeleteFunc(want, func(v int, _ bool) bool { return !keep[v] })
		case 2:
			b.DifferenceWith(other)
			maps.DeleteFunc(want, func(v int, _ bool) bool { return keep[v] })
		}
		return sameSet(other, keep) // other is unchanged
	}
}

func TestBitsetRandom(t *testing.T) {
	// A differential test against a Go map, with the word operations mixed
	// in and the values checked in increasing order.
	rng := rand.New(rand.NewPCG(1, 2))
	b := new(Bitset)
	replay(t, randomOps(rng, 4000, 0, 400), []Set[int]{b}, func(o op, want map[int]bool) error {
		if err := wordOpChecker(b)(o, want); err != nil {
			return err
		}
		if got, sorted := slices.Collect(b.All()), slices.Sorted(maps.Keys(want)); !slices.Equal(got, sorted) {
			return fmt.Errorf("All = %v, want %v", got, sorted)
		}
		return nil
	})
}
