package rangequery

import (
	"fmt"
	"math/rand/v2"
	"slices"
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

// FuzzSparseTable combines spans, which is idempotent but not commutative, so
// a block combined out of order or off by one shows up.
func FuzzSparseTable(f *testing.F) {
	addFuzzSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		values, ops := fuzzValues(data)
		model := spans(values)
		table := NewSparseTable(model, combineSpans, span{})
		table.checkInvariants(t, equal)
		for ; len(ops) >= 4; ops = ops[4:] {
			l, r := fuzzRange(ops[1], ops[2], len(model))
			want := span{}
			for _, s := range model[l:r] {
				want = combineSpans(want, s)
			}
			if got := table.Query(l, r); got != want {
				t.Fatalf("Query(%d, %d) = %v, want %v", l, r, got, want)
			}
		}
		if got, want := table.String(), fmt.Sprint(model); got != want {
			t.Fatalf("String() = %q, want %q", got, want)
		}
	})
}

// FuzzPersistentSegmentTree keeps one model slice per version and queries
// random old versions after newer updates. It uses concatenation, like
// FuzzSegmentTree, so a value combined out of order shows up.
func FuzzPersistentSegmentTree(f *testing.F) {
	addFuzzSeeds(f)
	f.Fuzz(func(t *testing.T, data []byte) {
		values, ops := fuzzValues(data)
		n := len(values)
		models := [][]string{make([]string, n)}
		for i, v := range values {
			models[0][i] = strconv.Itoa(v) + ","
		}
		tree := NewPersistentSegmentTree(models[0], concat, "")
		tree.checkInvariants(t, 0, equal)
		for ; len(ops) >= 4; ops = ops[4:] {
			kind, a, b, c := ops[0]%2, ops[1], ops[2], ops[3]
			v := int(a) % len(models)
			switch {
			case kind == 0 && n > 0:
				i, value := int(b)%n, strconv.Itoa(int(int8(c)))+","
				model := slices.Clone(models[v])
				model[i] = value
				models = append(models, model)
				if got := tree.Update(v, i, value); got != len(models)-1 {
					t.Fatalf("Update(%d, %d, %q) = version %d, want %d", v, i, value, got, len(models)-1)
				}
				tree.checkInvariants(t, len(models)-1, equal)
			case kind == 1:
				l, r := fuzzRange(b, c, n)
				if got, want := tree.Query(v, l, r), strings.Join(models[v][l:r], ""); got != want {
					t.Fatalf("Query(%d, %d, %d) = %q, want %q", v, l, r, got, want)
				}
			}
		}
		for v, model := range models {
			if got, want := tree.Query(v, 0, n), strings.Join(model, ""); got != want {
				t.Fatalf("Query(%d, 0, %d) = %q, want %q", v, n, got, want)
			}
		}
		if got, want := tree.String(), fmt.Sprint(models[len(models)-1]); got != want {
			t.Fatalf("String() = %q, want %q", got, want)
		}
	})
}
