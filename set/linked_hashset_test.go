package set

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"
)

// checkInvariants checks that All and Backward walk the same Len values,
// each present. Their order is checked against a model by orderChecker.
func (s *LinkedHashSet[T]) checkInvariants() error {
	if err := checkWalk(s); err != nil {
		return err
	}
	n := 0
	for v := range s.Backward() {
		if !s.Contains(v) {
			return fmt.Errorf("Backward yielded %v, which Contains reports absent", v)
		}
		n++
	}
	if n != s.Len() {
		return fmt.Errorf("Backward yielded %d values, Len() = %d", n, s.Len())
	}
	return nil
}

func TestLinkedHashSet(t *testing.T) {
	testSet(t, func() Set[int] { return NewLinkedHashSet[int]() })
}

func TestLinkedHashSetCollisions(t *testing.T) {
	testSet(t, func() Set[int] { return NewLinkedHashSetFunc[int](constHasher[int]{}) })
}

func TestLinkedHashSetRemoveWhileWalking(t *testing.T) {
	mustRemoveWhileWalking(t, NewLinkedHashSet[int]())
	mustRemoveWhileWalking(t, NewLinkedHashSetFunc[int](constHasher[int]{}))
}

// orderChecker returns a replay check that keeps the insertion order of
// the model and compares All with it after every op. On opExtra it also
// walks Backward with an early break.
func orderChecker(s *LinkedHashSet[int]) func(o op, want map[int]bool) error {
	var order []int // the model's values, oldest first
	return func(o op, want map[int]bool) error {
		switch i := slices.Index(order, o.value); {
		case o.kind == opAdd && i < 0:
			order = append(order, o.value)
		case o.kind == opRemove && i >= 0:
			order = slices.Delete(order, i, i+1)
		case o.kind == opClear:
			order = nil
		}
		if got := slices.Collect(s.All()); !slices.Equal(got, order) {
			return fmt.Errorf("All = %v, want %v", got, order)
		}
		if o.kind != opExtra {
			return nil
		}
		n := mod(o.value, len(order)+1)
		var got []int
		for v := range s.Backward() {
			if len(got) == n {
				break
			}
			got = append(got, v)
		}
		newest := slices.Clone(order[len(order)-n:])
		slices.Reverse(newest)
		if !slices.Equal(got, newest) {
			return fmt.Errorf("first %d values of Backward = %v, want %v", n, got, newest)
		}
		return nil
	}
}

func TestLinkedHashSetOrder(t *testing.T) {
	type step struct {
		add  bool // Add, or Remove
		v    int
		want bool // what Add or Remove returns
	}
	tests := []struct {
		name  string
		steps []step
		want  []int
	}{
		{"insertion order", []step{{true, 3, true}, {true, 1, true}, {true, 2, true}}, []int{3, 1, 2}},
		{"re-adding keeps the place", []step{{true, 3, true}, {true, 1, true}, {true, 3, false}}, []int{3, 1}},
		{"remove then add moves to the back", []step{{true, 3, true}, {true, 1, true}, {false, 3, true}, {true, 3, true}}, []int{1, 3}},
		{"remove the oldest", []step{{true, 3, true}, {true, 1, true}, {true, 2, true}, {false, 3, true}}, []int{1, 2}},
		{"remove the newest", []step{{true, 3, true}, {true, 1, true}, {false, 1, true}, {false, 1, false}}, []int{3}},
		{"negatives", []step{{true, -1, true}, {true, 0, true}, {true, -7, true}}, []int{-1, 0, -7}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewLinkedHashSet[int]()
			for _, st := range tt.steps {
				f, name := s.Add, "Add"
				if !st.add {
					f, name = s.Remove, "Remove"
				}
				if got := f(st.v); got != st.want {
					t.Fatalf("%s(%d) = %v, want %v", name, st.v, got, st.want)
				}
			}
			mustValid(t, s)
			if got := slices.Collect(s.All()); !slices.Equal(got, tt.want) {
				t.Errorf("All = %v, want %v", got, tt.want)
			}
			backward := slices.Clone(tt.want)
			slices.Reverse(backward)
			if got := slices.Collect(s.Backward()); !slices.Equal(got, backward) {
				t.Errorf("Backward = %v, want %v", got, backward)
			}
			if got, want := s.String(), fmt.Sprint(tt.want); got != want {
				t.Errorf("String() = %q, want %q", got, want)
			}
		})
	}
}

func TestNewLinkedHashSetFunc(t *testing.T) {
	// Equal values keep the first one, at the first one's position.
	s := NewLinkedHashSetFunc[string](caseInsensitive{}, "b", "A", "B", "c", "a")
	mustValid(t, s)
	if got := slices.Collect(s.All()); !slices.Equal(got, []string{"b", "A", "c"}) {
		t.Errorf("All = %q, want [b A c]", got)
	}
	if got := slices.Collect(s.Backward()); !slices.Equal(got, []string{"c", "A", "b"}) {
		t.Errorf("Backward = %q, want [c A b]", got)
	}
}

func TestLinkedHashSetRandom(t *testing.T) {
	// A differential test against a Go map and a slice in insertion order.
	rng := rand.New(rand.NewPCG(1, 2))
	s := NewLinkedHashSet[int]()
	replay(t, randomOps(rng, 3000, -50, 100), []Set[int]{s}, orderChecker(s))
}
