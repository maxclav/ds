package crdt

import (
	"fmt"
	"testing"
)

func TestEmptyIDPanics(t *testing.T) {
	constructors := map[string]func(){
		"NewGCounter":    func() { NewGCounter("") },
		"NewPNCounter":   func() { NewPNCounter("") },
		"NewLWWRegister": func() { NewLWWRegister[int]("") },
		"NewORSet":       func() { NewORSet[int]("") },
	}
	for name, fn := range constructors {
		t.Run(name, func(t *testing.T) { mustPanic(t, "crdt: empty replica id", fn) })
	}
}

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
