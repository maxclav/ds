package queue

import (
	"fmt"
	"math/bits"
	"slices"
	"testing"
)

func TestArrayDeque(t *testing.T) {
	t.Run("constructor", func(t *testing.T) {
		testDeque(t, func() Deque[int] { return NewArrayDeque[int]() })
	})
	t.Run("zero value", func(t *testing.T) {
		testDeque(t, func() Deque[int] { return new(ArrayDeque[int]) })
	})
}

func TestArrayDequeZeroValue(t *testing.T) {
	var d ArrayDeque[string]
	d.PushBack("b")
	d.PushFront("a")
	if v, ok := d.PopBack(); !ok || v != "b" {
		t.Errorf("PopBack() = (%q, %t), want (%q, true)", v, ok, "b")
	}
	if got := d.String(); got != "[a]" {
		t.Errorf("String() = %q, want %q", got, "[a]")
	}
}

// TestArrayDequeGrowth checks that the ring starts at 8 slots and doubles
// when full, keeping the values in order whichever end they were pushed at.
func TestArrayDequeGrowth(t *testing.T) {
	tests := []struct {
		name    string
		front   int // values pushed at the front first
		back    int // then values pushed at the back
		wantCap int
	}{
		{"empty", 0, 0, 0},
		{"one value", 0, 1, 8},
		{"full ring", 4, 4, 8},
		{"one past full at the back", 0, 9, 16},
		{"one past full at the front", 9, 0, 16},
		{"grows while wrapped around", 3, 6, 16},
		{"two doublings", 10, 23, 64},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var d ArrayDeque[int]
			var model []int
			for i := range tt.front {
				d.PushFront(-i)
				model = append([]int{-i}, model...)
			}
			for i := range tt.back {
				d.PushBack(i)
				model = append(model, i)
			}
			if got := len(d.values); got != tt.wantCap {
				t.Errorf("ring has %d slots, want %d", got, tt.wantCap)
			}
			if err := d.checkInvariants(); err != nil {
				t.Fatal(err)
			}
			checkDeque(t, &d, model)
		})
	}
}

// TestArrayDequeDropsReferences checks that pops zero the slots they free
// and that Clear releases the ring.
func TestArrayDequeDropsReferences(t *testing.T) {
	var d ArrayDeque[*int]
	for i := range 10 {
		d.PushFront(&i)
	}
	for range 3 {
		d.PopFront()
		d.PopBack()
	}
	if err := d.checkInvariants(); err != nil {
		t.Fatal(err)
	}
	if got := len(d.values); got != 16 {
		t.Errorf("pops changed the ring to %d slots, want 16", got)
	}
	d.Clear()
	if d.values != nil {
		t.Errorf("Clear() kept a ring of %d slots", len(d.values))
	}
	if err := d.checkInvariants(); err != nil {
		t.Fatal(err)
	}
}

func TestArrayDequeAllAfterGrowth(t *testing.T) {
	var d ArrayDeque[int]
	for i := range 100 {
		if i%2 == 0 {
			d.PushFront(i)
		} else {
			d.PushBack(i)
		}
	}
	got := slices.Collect(d.All())
	if len(got) != 100 || got[0] != 98 || got[99] != 99 {
		t.Errorf("All() = %v", got)
	}
	back := slices.Collect(d.Backward())
	slices.Reverse(back)
	if !slices.Equal(back, got) {
		t.Errorf("Backward() reversed = %v, want %v", back, got)
	}
}

// TestArrayDequePushWhileWalking checks that All yields at most the values
// the deque held when the walk started, so pushing in the loop body ends.
func TestArrayDequePushWhileWalking(t *testing.T) {
	var d ArrayDeque[int]
	var start []int
	for i := range 8 { // fills the first ring of 8 slots
		d.PushBack(i)
		start = append(start, i)
	}
	n := 0
	for v := range d.All() {
		d.PushBack(v) // grows the ring on the first step
		if n++; n > len(start) {
			t.Fatal("All() kept walking into values pushed during the walk")
		}
	}
	checkDeque(t, &d, slices.Concat(start, start))
}

func TestArrayDequeRandom(t *testing.T) {
	d := NewArrayDeque[int]()
	runRandomDequeOps(t, d, 0, 5000, func([]int) {
		if err := d.checkInvariants(); err != nil {
			t.Fatal(err)
		}
	})
}

// checkInvariants reports an error unless the ring is empty or a power of
// two in size, head and size fit in it, and every free slot holds the zero
// value.
func (d *ArrayDeque[T]) checkInvariants() error {
	if n := len(d.values); n != 0 && bits.OnesCount(uint(n)) != 1 {
		return fmt.Errorf("ring has %d slots, want a power of two", n)
	}
	return checkRing(d.values, d.head, d.size)
}
