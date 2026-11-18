package sketch

import (
	"errors"
	"fmt"
	"math"
	"testing"
)

// identity is the weakest deterministic hash of an int: the statistical tests
// use it so they give the same result on every run, and so they show that
// mix64 makes even it work.
func identity(v int) uint64 { return uint64(v) }

// mustPanic checks that fn panics with the message want.
func mustPanic(t *testing.T, want string, fn func()) {
	t.Helper()
	defer func() {
		t.Helper()
		r := recover()
		if r == nil {
			t.Fatalf("no panic, want %q", want)
		}
		if got := fmt.Sprint(r); got != want {
			t.Fatalf("panic %q, want %q", got, want)
		}
	}()
	fn()
}

// mustIncompatible checks that err wraps ErrIncompatible and reads want.
func mustIncompatible(t *testing.T, err error, want string) {
	t.Helper()
	if !errors.Is(err, ErrIncompatible) || err.Error() != want {
		t.Fatalf("Merge error %v, want %q wrapping ErrIncompatible", err, want)
	}
}

func TestMix64(t *testing.T) {
	if mix64(0) != 0 || mix64(1) == 1 || mix64(1) == mix64(2) {
		t.Fatalf("mix64(0), mix64(1), mix64(2) = %#x, %#x, %#x", mix64(0), mix64(1), mix64(2))
	}
}

func TestAddTotal(t *testing.T) {
	if got := addTotal(math.MaxUint64-1, 1); got != math.MaxUint64 {
		t.Fatalf("addTotal(max-1, 1) = %d, want max", got)
	}
	mustPanic(t, "sketch: total count overflows uint64", func() { addTotal(math.MaxUint64, 1) })
}

func TestNilHashPanics(t *testing.T) {
	const want = "sketch: nil hash function"
	mustPanic(t, want, func() { NewHyperLogLogFunc[int](10, nil) })
	mustPanic(t, want, func() { NewCountMinSketchFunc[int](0.1, 0.1, nil) })
}
