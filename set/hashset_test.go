package set

import (
	"hash/maphash"
	"math"
	"math/rand/v2"
	"slices"
	"testing"
)

// checkInvariants checks that All and Len agree: the hash table's own
// invariants are the maps package's to test.
func (s *HashSet[T]) checkInvariants() error { return checkWalk(s) }

// constHasher gives every value the same hash: the worst case, where all
// values collide.
type constHasher[T comparable] struct{}

func (constHasher[T]) Hash(*maphash.Hash, T) {}
func (constHasher[T]) Equal(x, y T) bool     { return x == y }

func TestHashSet(t *testing.T) {
	testSet(t, func() Set[int] { return NewHashSet[int]() })
}

func TestHashSetCollisions(t *testing.T) {
	testSet(t, func() Set[int] { return NewHashSetFunc[int](constHasher[int]{}) })
}

func TestHashSetRemoveWhileWalking(t *testing.T) {
	mustRemoveWhileWalking(t, NewHashSet[int]())
	mustRemoveWhileWalking(t, NewHashSetFunc[int](constHasher[int]{}))
}

func TestNewHashSet(t *testing.T) {
	tests := []struct {
		name   string
		values []int
		want   []int
	}{
		{"none", nil, nil},
		{"negatives", []int{-5, 0, 5, -5}, []int{-5, 0, 5}},
		{"extremes", []int{math.MaxInt, math.MinInt, math.MaxInt}, []int{math.MinInt, math.MaxInt}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewHashSet(tt.values...)
			mustValid(t, s)
			mustEqual(t, s, model(tt.want...))
			if got := slices.Sorted(s.All()); !slices.Equal(got, tt.want) {
				t.Errorf("All = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestHashSetCaseInsensitive(t *testing.T) {
	s := NewHashSetFunc[string](caseInsensitive{}, "Go", "rust", "GO")
	mustValid(t, s)
	if n := s.Len(); n != 2 {
		t.Errorf("Len() = %d, want 2", n)
	}
	for _, v := range []string{"go", "Go", "GO", "gO", "RUST"} {
		if !s.Contains(v) {
			t.Errorf("Contains(%q) = false, want true", v)
		}
	}
	if s.Add("gO") {
		t.Error(`Add("gO") = true, want false: "Go" is present`)
	}
	// The value stored first keeps its spelling.
	if got := slices.Sorted(s.All()); !slices.Equal(got, []string{"Go", "rust"}) {
		t.Errorf("All = %q, want [Go rust]", got)
	}
	if !s.Remove("GO") || s.Remove("go") {
		t.Error(`Remove("GO") then Remove("go") must report true then false`)
	}
	mustValid(t, s)
}

func TestHashSetRandom(t *testing.T) {
	// A differential test against a Go map, on negative values too, with
	// the default hasher and with every value colliding.
	rng := rand.New(rand.NewPCG(1, 2))
	ss := []Set[int]{NewHashSet[int](), NewHashSetFunc[int](constHasher[int]{})}
	replay(t, randomOps(rng, 3000, -100, 100), ss, nil)
}
