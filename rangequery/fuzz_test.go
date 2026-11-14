package rangequery

import (
	"fmt"
	"math/rand/v2"
	"strconv"
	"strings"
	"testing"
)

// fuzzValues splits data into the initial values (a length byte, then that
// many int8 values) and the operations, four bytes each: a kind byte and three
// argument bytes.
func fuzzValues(data []byte) (values []int, ops []byte) {
	if len(data) == 0 {
		return nil, nil
	}
	n := min(int(data[0]%33), len(data)-1)
	values = make([]int, n)
	for i := range values {
		values[i] = int(int8(data[1+i]))
	}
	return values, data[1+n:]
}

// fuzzRange turns two bytes into a valid range of [0, n].
func fuzzRange(a, b byte, n int) (l, r int) {
	l, r = int(a)%(n+1), int(b)%(n+1)
	return min(l, r), max(l, r)
}

// addFuzzSeeds gives the fuzz targets inputs that reach every operation, so
// they also run as normal tests.
func addFuzzSeeds(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0, 0, 1, 2, 3, 1, 0, 0, 0, 2, 0, 0, 0, 3, 0, 0, 0}) // no positions
	f.Add([]byte{
		5, 3, 1, 4, 1, 5, // values
		0, 2, 9, 0, // kind 0 at position 2
		1, 1, 4, 0x35, // kind 1 on [1, 4)
		2, 0, 5, 0x0f, // kind 2 on [0, 5)
		3, 3, 0, 0, // kind 3
		2, 4, 2, 0x20, // kind 2 on [2, 4)
		1, 0, 5, 0, // kind 1 on [0, 5)
	})
	rng := rand.New(rand.NewPCG(1, 2))
	random := make([]byte, 1024)
	for i := range random {
		random[i] = byte(rng.IntN(256))
	}
	random[0] = 32
	f.Add(random)
}

func FuzzFenwickTree(f *testing.F) {
	addFuzzSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		model, ops := fuzzValues(data)
		n := len(model)
		tree := NewFenwickTree(model...)
		for ; len(ops) >= 4; ops = ops[4:] {
			kind, a, b := ops[0]%4, ops[1], ops[2]
			switch {
			case kind == 0 && n > 0:
				i, v := int(a)%n, int(int8(b))
				tree.Update(i, v)
				model[i] = v
			case kind == 1 && n > 0:
				i, d := int(a)%n, int(int8(b))
				tree.Add(i, d)
				model[i] += d
			case kind == 2:
				l, r := fuzzRange(a, b, n)
				if got, want := tree.Query(l, r), sum(model[l:r]); got != want {
					t.Fatalf("Query(%d, %d) = %d, want %d", l, r, got, want)
				}
			case kind == 3:
				i := int(a) % (n + 1)
				if got, want := tree.PrefixSum(i), sum(model[:i]); got != want {
					t.Fatalf("PrefixSum(%d) = %d, want %d", i, got, want)
				}
			}
			tree.checkInvariants(t)
		}
		if got, want := tree.String(), fmt.Sprint(model); got != want {
			t.Fatalf("String() = %q, want %q", got, want)
		}
	})
}

// FuzzSegmentTree uses concatenation, which is not commutative, so a value
// combined out of order shows up as a wrong string.
func FuzzSegmentTree(f *testing.F) {
	addFuzzSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		values, ops := fuzzValues(data)
		n := len(values)
		model := make([]string, n)
		for i, v := range values {
			model[i] = strconv.Itoa(v) + ","
		}
		tree := NewSegmentTree(model, concat, "")
		for ; len(ops) >= 4; ops = ops[4:] {
			kind, a, b := ops[0]%2, ops[1], ops[2]
			switch {
			case kind == 0 && n > 0:
				i, v := int(a)%n, strconv.Itoa(int(int8(b)))+","
				tree.Update(i, v)
				model[i] = v
			case kind == 1:
				l, r := fuzzRange(a, b, n)
				if got, want := tree.Query(l, r), strings.Join(model[l:r], ""); got != want {
					t.Fatalf("Query(%d, %d) = %q, want %q", l, r, got, want)
				}
			}
			tree.checkInvariants(t, equal)
		}
		if got, want := tree.String(), fmt.Sprint(model); got != want {
			t.Fatalf("String() = %q, want %q", got, want)
		}
	})
}

// FuzzLazySegmentTree uses range affine updates with range sums: affine
// updates do not commute, so composing them in the wrong order shows up.
func FuzzLazySegmentTree(f *testing.F) {
	addFuzzSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		model, ops := fuzzValues(data)
		n := len(model)
		tree := newAffineSum(model)
		for ; len(ops) >= 4; ops = ops[4:] {
			kind, a, b, c := ops[0]%3, ops[1], ops[2], ops[3]
			switch {
			case kind == 0 && n > 0:
				i, v := int(a)%n, int(int8(b))
				tree.Update(i, sumLen{v, 1})
				model[i] = v
			case kind == 1:
				l, r := fuzzRange(a, b, n)
				if got, want := tree.Query(l, r), (sumLen{sum(model[l:r]), r - l}); got != want {
					t.Fatalf("Query(%d, %d) = %v, want %v", l, r, got, want)
				}
			case kind == 2:
				l, r := fuzzRange(a, b, n)
				fn := affine{int(c>>4)%5 - 2, int(c&15) - 8}
				tree.Apply(l, r, fn)
				for i := l; i < r; i++ {
					model[i] = fn.a*model[i] + fn.b
				}
			}
			tree.checkInvariants(t, equal)
		}
		for i, v := range model {
			if got := tree.Query(i, i+1); got != (sumLen{v, 1}) {
				t.Fatalf("Query(%d, %d) = %v, want {%d 1}", i, i+1, got, v)
			}
		}
	})
}
