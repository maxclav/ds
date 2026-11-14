package stack

import "testing"

// decode turns one fuzz byte into an operation: 0xff clears the stack, and
// otherwise the low two bits pick push (0 and 1, pushing b>>2, so 0 to 63),
// pop (2) or peek (3).
func decode(b byte) (o op, v int) {
	if b == 0xff {
		return opClear, 0
	}
	switch b % 4 {
	case 0, 1:
		return opPush, int(b >> 2)
	case 2:
		return opPop, 0
	default:
		return opPeek, 0
	}
}

// addSeeds gives every fuzz target the same seed corpus, so each one also
// runs as a normal test.
func addSeeds(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{2, 3})                                   // pop and peek on empty
	f.Add([]byte{0, 4, 8, 12, 3, 2, 2, 2, 2, 2})          // push four, drain past empty
	f.Add([]byte{40, 20, 21, 41, 2, 3, 2, 0xff, 1, 2, 2}) // clear in the middle
	f.Add([]byte{48, 52, 49, 53, 44, 2, 2, 3, 2, 2})      // values that tie under coarse
	f.Add([]byte{252, 248, 244, 4, 8, 12, 2, 2, 2, 2, 2, 2})
}

// fuzzStack replays data on s, which must be empty, comparing every result
// against a slice model and calling check (when not nil) after every step.
func fuzzStack(t *testing.T, data []byte, s Stack[int], check func(model []int)) {
	var model []int
	for _, b := range data {
		o, v := decode(b)
		model = step(t, s, model, o, v)
		if check != nil {
			check(model)
		}
	}
}

func FuzzArrayStack(f *testing.F) {
	addSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		s := NewArrayStack[int]()
		fuzzStack(t, data, s, func([]int) {
			if err := s.checkInvariants(); err != nil {
				t.Fatal(err)
			}
		})
	})
}

func FuzzLinkedListStack(f *testing.F) {
	addSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		fuzzStack(t, data, NewLinkedListStack[int](), nil)
	})
}

func FuzzMinStack(f *testing.F) {
	addSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		// The coarse order makes ties common, so the fuzzer also checks
		// which of several equal values Min returns.
		s := NewMinStackFunc(coarse)
		fuzzStack(t, data, s, func(model []int) {
			checkMin(t, s, model, coarse)
		})
	})
}

func FuzzMaxStack(f *testing.F) {
	addSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		s := NewMaxStackFunc(coarse)
		fuzzStack(t, data, s, func(model []int) {
			checkMax(t, s, model, coarse)
		})
	})
}
