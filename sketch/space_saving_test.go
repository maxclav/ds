package sketch

import (
	"math"
	"slices"
	"testing"
)

// checkSpaceSaving checks s against the exact counts of its stream: the
// heap and index agree, every value more frequent than N/k is monitored,
// every estimate brackets the true count with a maximum overestimation of at
// most N/k, and Top yields the counters largest first.
func (s *SpaceSaving[T]) checkInvariants(t *testing.T, model map[T]uint64) {
	t.Helper()
	var n uint64
	for _, c := range model {
		n += c
	}
	if s.Total() != n {
		t.Fatalf("Total() = %d, want %d", s.Total(), n)
	}
	if s.Len() > s.k || len(s.index) != s.Len() {
		t.Fatalf("Len() = %d with %d indexed, k = %d", s.Len(), len(s.index), s.k)
	}
	for i, c := range s.heap {
		if s.index[c.value] != i {
			t.Fatalf("index[%v] = %d, want %d", c.value, s.index[c.value], i)
		}
		if i > 0 && s.heap[(i-1)/2].count > c.count {
			t.Fatalf("heap order broken at %d", i)
		}
	}
	threshold := float64(n) / float64(s.k)
	for v, f := range model {
		count, maxErr := s.Estimate(v)
		if _, ok := s.index[v]; !ok && float64(f) > threshold {
			t.Fatalf("value %v occurred %d > N/k = %v times but is not monitored", v, f, threshold)
		}
		if count < f || count-maxErr > f || float64(maxErr) > threshold {
			t.Fatalf("Estimate(%v) = %d, %d for a true count %d, N/k = %v", v, count, maxErr, f, threshold)
		}
	}
	var prev counter[T]
	i := 0
	for v, c := range s.Top() {
		cur := s.heap[s.index[v]]
		if c != cur.count || (i > 0 && byCountDesc(prev, cur) > 0) {
			t.Fatalf("Top out of order at %d: %v:%d after %v:%d", i, v, c, prev.value, prev.count)
		}
		prev = cur
		i++
	}
	if i != s.Len() {
		t.Fatalf("Top yielded %d values, want %d", i, s.Len())
	}
}

func TestSpaceSavingHeavyHitters(t *testing.T) {
	stream, model := zipfStream(100_000, 10_000, 7)
	for _, k := range []int{1, 2, 10, 100, 1000} {
		s := NewSpaceSaving[int](k)
		for _, v := range stream {
			s.Add(v, 1)
		}
		s.checkInvariants(t, model)
	}
}

func TestSpaceSavingWeighted(t *testing.T) {
	stream, _ := zipfStream(20_000, 500, 8)
	s := NewSpaceSaving[int](20)
	model := map[int]uint64{}
	for i, v := range stream {
		c := uint64(i % 4) // includes 0, which changes nothing
		s.Add(v, c)
		if c > 0 {
			model[v] += c
		}
		if i%1000 == 0 {
			s.checkInvariants(t, model)
		}
	}
	s.checkInvariants(t, model)
}

func TestSpaceSavingEstimateUnmonitored(t *testing.T) {
	s := NewSpaceSaving[string](2)
	if c, e := s.Estimate("x"); c != 0 || e != 0 {
		t.Fatalf("empty: Estimate = %d, %d, want 0, 0", c, e)
	}
	s.Add("a", 5)
	if c, e := s.Estimate("x"); c != 0 || e != 0 {
		t.Fatalf("not full: Estimate = %d, %d, want 0, 0", c, e)
	}
	s.Add("b", 3)
	s.Add("c", 1) // replaces b: count 4, error 3
	if c, e := s.Estimate("c"); c != 4 || e != 3 {
		t.Fatalf("Estimate(c) = %d, %d, want 4, 3", c, e)
	}
	if c, e := s.Estimate("b"); c != 4 || e != 4 {
		t.Fatalf("Estimate(b) = %d, %d, want the smallest count 4, 4", c, e)
	}
}

func TestSpaceSavingTopBreak(t *testing.T) {
	s := NewSpaceSaving[string](10)
	for i, v := range []string{"a", "b", "c", "d"} {
		s.Add(v, uint64(10-i))
	}
	var got []string
	for v := range s.Top() {
		got = append(got, v)
		if len(got) == 2 {
			break
		}
	}
	if !slices.Equal(got, []string{"a", "b"}) {
		t.Fatalf("first two of Top = %v, want [a b]", got)
	}
}

func TestSpaceSavingMerge(t *testing.T) {
	streamA, modelA := zipfStream(50_000, 5000, 9)
	streamB, modelB := zipfStream(30_000, 5000, 10)
	for _, k := range []int{1, 10, 100, 10_000} {
		a, b := NewSpaceSaving[int](k), NewSpaceSaving[int](k)
		for _, v := range streamA {
			a.Add(v, 1)
		}
		for _, v := range streamB {
			b.Add(v+100, 2) // shifted, so the two streams overlap only in part
		}
		model := map[int]uint64{}
		for v, c := range modelA {
			model[v] += c
		}
		for v, c := range modelB {
			model[v+100] += 2 * c
		}
		if err := a.Merge(b); err != nil {
			t.Fatalf("Merge: %v", err)
		}
		a.checkInvariants(t, model)
		// The guarantees survive further adds.
		for _, v := range streamA[:10_000] {
			a.Add(v, 1)
			model[v]++
		}
		a.checkInvariants(t, model)
	}
}

func TestSpaceSavingMergeSelfAndEmpty(t *testing.T) {
	s := NewSpaceSaving[string](3)
	s.Add("a", 2)
	s.Add("b", 1)
	if err := s.Merge(NewSpaceSaving[string](3)); err != nil {
		t.Fatalf("Merge(empty): %v", err)
	}
	s.checkInvariants(t, map[string]uint64{"a": 2, "b": 1})
	if err := s.Merge(s); err != nil {
		t.Fatalf("Merge(self): %v", err)
	}
	s.checkInvariants(t, map[string]uint64{"a": 4, "b": 2})
}

func TestSpaceSavingMergeIncompatible(t *testing.T) {
	err := NewSpaceSaving[int](3).Merge(NewSpaceSaving[int](4))
	mustIncompatible(t, err, "sketch: incompatible sketches: k 3 and 4")
}

func TestSpaceSavingOverflow(t *testing.T) {
	s := NewSpaceSaving[int](2)
	s.Add(1, math.MaxUint64)
	mustPanic(t, "sketch: total count overflows uint64", func() { s.Add(2, 1) })
	mustPanic(t, "sketch: total count overflows uint64", func() { _ = s.Merge(s) })
	s.checkInvariants(t, map[int]uint64{1: math.MaxUint64})
}

func TestSpaceSavingClear(t *testing.T) {
	s := NewSpaceSaving[string](2)
	s.Add("a", 1)
	s.Add("b", 1)
	s.Add("c", 1)
	s.Clear()
	s.checkInvariants(t, map[string]uint64{})
	s.Add("d", 1)
	s.checkInvariants(t, map[string]uint64{"d": 1})
}

func TestSpaceSavingString(t *testing.T) {
	s := NewSpaceSaving[string](3)
	if got := s.String(); got != "map[]" {
		t.Fatalf("String() = %q, want map[]", got)
	}
	s.Add("banana", 1)
	s.Add("apple", 3)
	s.Add("cherry", 1)
	if got, want := s.String(), "map[apple:3 banana:1 cherry:1]"; got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
}

func TestNewSpaceSavingPanics(t *testing.T) {
	for _, k := range []int{0, -1} {
		mustPanic(t, "sketch: k must be at least 1", func() { NewSpaceSaving[int](k) })
	}
}
