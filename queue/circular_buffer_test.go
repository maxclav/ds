package queue

import (
	"fmt"
	"reflect"
	"slices"
	"testing"
)

func TestCircularBuffer(t *testing.T) {
	for _, capacity := range []int{16, 17, 100} {
		t.Run(fmt.Sprint("capacity ", capacity), func(t *testing.T) {
			testDeque(t, func() Deque[int] { return NewCircularBuffer[int](capacity) })
		})
	}
}

func TestNewCircularBufferPanics(t *testing.T) {
	for _, capacity := range []int{0, -1, -100} {
		t.Run(fmt.Sprint(capacity), func(t *testing.T) {
			mustPanic(t, func() { NewCircularBuffer[int](capacity) })
		})
	}
}

// TestCircularBufferZeroValue checks that the zero value, which has no slot,
// reads as empty and panics with a clear message on a push instead of
// dividing by zero.
func TestCircularBufferZeroValue(t *testing.T) {
	var b CircularBuffer[int]
	checkDeque(t, &b, nil)
	mustPanic(t, func() { b.PushBack(1) })
	mustPanic(t, func() { b.PushFront(1) })
	mustPanic(t, func() { b.Enqueue(1) })
}

// TestCircularBufferOverwrite checks what a push into a full buffer drops:
// PushBack and Enqueue drop the front value, PushFront the back value.
func TestCircularBufferOverwrite(t *testing.T) {
	pf := func(v int) call { return call{opPushFront, v} }
	pb := func(v int) call { return call{opPushBack, v} }
	e := func(v int) call { return call{opEnqueue, v} }
	popf, popb := call{op: opPopFront}, call{op: opPopBack}
	tests := []struct {
		name     string
		capacity int
		calls    []call
		want     []int
	}{
		{"capacity 1 push back", 1, []call{pb(1), pb(2)}, []int{2}},
		{"capacity 1 push front", 1, []call{pf(1), pf(2)}, []int{2}},
		{"capacity 1 both ends", 1, []call{pb(1), pf(2), pb(3)}, []int{3}},
		{"push back keeps the last values", 3, []call{pb(1), pb(2), pb(3), pb(4), pb(5)}, []int{3, 4, 5}},
		{"push front keeps the last values", 3, []call{pf(1), pf(2), pf(3), pf(4), pf(5)}, []int{5, 4, 3}},
		{"enqueue drops the front", 3, []call{e(1), e(2), e(3), e(4)}, []int{2, 3, 4}},
		{"push front drops the back", 3, []call{pb(1), pb(2), pb(3), pf(0)}, []int{0, 1, 2}},
		{"push back drops the front", 3, []call{pf(1), pf(2), pf(3), pb(0)}, []int{2, 1, 0}},
		{"pop makes room again", 3, []call{pb(1), pb(2), pb(3), pb(4), popf, pb(5)}, []int{3, 4, 5}},
		{"overwrite after wrapping", 4, []call{pb(1), pb(2), popf, popf, pb(3), pb(4), pb(5), pb(6), pb(7)}, []int{4, 5, 6, 7}},
		{"overwrite from both ends", 2, []call{pb(1), pb(2), pf(3), pb(4), popb, pf(5)}, []int{5, 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := NewCircularBuffer[int](tt.capacity)
			var model []int
			for _, c := range tt.calls {
				model = stepDeque(t, b, model, tt.capacity, c)
				if err := b.checkInvariants(); err != nil {
					t.Fatal(err)
				}
			}
			if !slices.Equal(model, tt.want) {
				t.Fatalf("model = %v, want %v: the test table is wrong", model, tt.want)
			}
		})
	}
}

func TestCircularBufferCapIsFull(t *testing.T) {
	tests := []struct {
		capacity, pushes int
		wantLen          int
		wantFull         bool
	}{
		{1, 0, 0, false},
		{1, 1, 1, true},
		{1, 5, 1, true},
		{4, 3, 3, false},
		{4, 4, 4, true},
		{4, 9, 4, true},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("cap %d pushes %d", tt.capacity, tt.pushes), func(t *testing.T) {
			b := NewCircularBuffer[int](tt.capacity)
			for i := range tt.pushes {
				b.PushBack(i)
			}
			if got := b.Cap(); got != tt.capacity {
				t.Errorf("Cap() = %d, want %d", got, tt.capacity)
			}
			if got := b.Len(); got != tt.wantLen {
				t.Errorf("Len() = %d, want %d", got, tt.wantLen)
			}
			if got := b.IsFull(); got != tt.wantFull {
				t.Errorf("IsFull() = %t, want %t", got, tt.wantFull)
			}
			b.Clear()
			if b.Cap() != tt.capacity || b.Len() != 0 || b.IsFull() {
				t.Errorf("after Clear: Cap() = %d, Len() = %d, IsFull() = %t", b.Cap(), b.Len(), b.IsFull())
			}
			if err := b.checkInvariants(); err != nil {
				t.Error(err)
			}
		})
	}
}

// TestCircularBufferDropsReferences checks that pops, overwrites and Clear
// leave no stale pointer in a free slot.
func TestCircularBufferDropsReferences(t *testing.T) {
	b := NewCircularBuffer[*int](3)
	for i := range 5 {
		b.PushBack(&i)
	}
	b.PopFront()
	b.PopBack()
	if err := b.checkInvariants(); err != nil {
		t.Fatal(err)
	}
	b.Clear()
	for i, p := range b.values {
		if p != nil {
			t.Errorf("slot %d still holds a value after Clear", i)
		}
	}
}

func TestCircularBufferRandom(t *testing.T) {
	for _, capacity := range []int{1, 2, 3, 7, 16, 64} {
		t.Run(fmt.Sprint("capacity ", capacity), func(t *testing.T) {
			b := NewCircularBuffer[int](capacity)
			runRandomDequeOps(t, b, capacity, 3000, func([]int) {
				if err := b.checkInvariants(); err != nil {
					t.Fatal(err)
				}
			})
		})
	}
}

// checkInvariants reports an error unless the ring has at least one slot,
// head and size fit in it, and every free slot holds the zero value.
func (b *CircularBuffer[T]) checkInvariants() error {
	if len(b.values) < 1 {
		return fmt.Errorf("ring has %d slots, want at least 1", len(b.values))
	}
	return checkRing(b.values, b.head, b.size)
}

// checkRing reports an error unless 0 <= head < len(values) (or both are 0),
// 0 <= size <= len(values), and every slot outside the size values from head
// onward, wrapping around, holds the zero value, which is what pops and
// Clear must leave behind so the GC can collect the values.
func checkRing[T any](values []T, head, size int) error {
	if head < 0 || head >= max(len(values), 1) {
		return fmt.Errorf("head = %d, out of a ring of %d slots", head, len(values))
	}
	if size < 0 || size > len(values) {
		return fmt.Errorf("size = %d, out of a ring of %d slots", size, len(values))
	}
	for i := size; i < len(values); i++ {
		slot := (head + i) % len(values)
		if !reflect.ValueOf(&values[slot]).Elem().IsZero() {
			return fmt.Errorf("free slot %d still holds %v", slot, values[slot])
		}
	}
	return nil
}
