package stack

import (
	"cmp"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/maxclav/ds/dstest"
)

// testStack checks the shared stack contract, dstest.TestStack, on the
// stacks newStack returns. newStack must return an empty stack. Every
// implementation test calls it.
func testStack(t *testing.T, newStack func() Stack[int]) {
	t.Helper()
	if err := dstest.TestStack(func() dstest.Stack { return newStack() }); err != nil {
		t.Fatal(err)
	}
}

// checkModel fails t unless s holds exactly the values of model, listed from
// the bottom of the stack to the top, as seen through Len, Peek and All.
func checkModel(t *testing.T, s Stack[int], model []int) {
	t.Helper()
	if got := s.Len(); got != len(model) {
		t.Fatalf("Len() = %d, want %d", got, len(model))
	}
	want := slices.Clone(model)
	slices.Reverse(want) // All yields from the top down
	if got := slices.Collect(s.All()); !slices.Equal(got, want) {
		t.Fatalf("All() = %v, want %v", got, want)
	}
	wantTop, wantOK := 0, len(model) > 0
	if wantOK {
		wantTop = model[len(model)-1]
	}
	if v, ok := s.Peek(); v != wantTop || ok != wantOK {
		t.Fatalf("Peek() = (%d, %t), want (%d, %t)", v, ok, wantTop, wantOK)
	}
}

// op is one Stack operation in a randomized or fuzzed sequence.
type op int

const (
	opPush op = iota
	opPop
	opPeek
	opClear
)

// step applies o (with value v for opPush) to s and to model, which lists the
// values from the bottom to the top, and fails t if s answers differently from
// the model. It returns the updated model.
func step(t *testing.T, s Stack[int], model []int, o op, v int) []int {
	t.Helper()
	wantTop, wantOK := 0, len(model) > 0
	if wantOK {
		wantTop = model[len(model)-1]
	}
	switch o {
	case opPush:
		s.Push(v)
		model = append(model, v)
	case opPop:
		if got, ok := s.Pop(); got != wantTop || ok != wantOK {
			t.Fatalf("Pop() = (%d, %t), want (%d, %t)", got, ok, wantTop, wantOK)
		}
		if wantOK {
			model = model[:len(model)-1]
		}
	case opPeek:
		if got, ok := s.Peek(); got != wantTop || ok != wantOK {
			t.Fatalf("Peek() = (%d, %t), want (%d, %t)", got, ok, wantTop, wantOK)
		}
	case opClear:
		s.Clear()
		model = nil
	}
	checkModel(t, s, model)
	return model
}

// runRandomOps applies steps seeded random operations to s, which must be
// empty, comparing every result against a slice model. When check is not nil
// it runs after every step with the current model (bottom to top), so an
// implementation test can verify its own extra methods and invariants.
func runRandomOps(t *testing.T, s Stack[int], steps int, check func(model []int)) {
	t.Helper()
	rng := rand.New(rand.NewPCG(1, 2))
	var model []int
	for range steps {
		var o op
		switch r := rng.IntN(100); {
		case r < 55:
			o = opPush
		case r < 90:
			o = opPop
		case r < 99:
			o = opPeek
		default:
			o = opClear
		}
		model = step(t, s, model, o, rng.IntN(40)-20)
		if check != nil {
			check(model)
		}
	}
}

// coarse orders ints by a/4, so neighbouring values compare equal. It lets
// the MinStack and MaxStack tests tell which of several tied values comes out.
func coarse(a, b int) int {
	return cmp.Compare(a/4, b/4)
}

// mustPanic fails t unless f panics with a message prefixed by "stack: ".
func mustPanic(t *testing.T, f func()) {
	t.Helper()
	defer func() {
		t.Helper()
		r := recover()
		if r == nil {
			t.Fatal("did not panic")
		}
		if msg := fmt.Sprint(r); !strings.HasPrefix(msg, "stack: ") {
			t.Fatalf("panic message %q does not start with %q", msg, "stack: ")
		}
	}()
	f()
}
