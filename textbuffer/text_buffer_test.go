package textbuffer

import (
	"fmt"
	"math"
	"math/rand/v2"
	"strings"
	"testing"
)

// testTextBuffer checks the TextBuffer contract on buffers made by newBuffer,
// which returns a buffer holding text.
func testTextBuffer(t *testing.T, newBuffer func(text string) TextBuffer) {
	t.Run("Empty", func(t *testing.T) {
		b := newBuffer("")
		expectText(t, b, "")
		if got := b.Slice(0, 0); got != "" {
			t.Errorf("Slice(0, 0) = %q, want empty", got)
		}
		b.Insert(0, "")
		b.Delete(0, 0)
		b.Clear()
		expectText(t, b, "")
	})

	t.Run("New", func(t *testing.T) {
		for _, text := range []string{"a", "hello", "héllo", strings.Repeat("abc", 1000)} {
			expectText(t, newBuffer(text), text)
		}
	})

	t.Run("Insert", func(t *testing.T) {
		long := strings.Repeat("xyz", 400)
		tests := []struct {
			name, text string
			i          int
			s, want    string
		}{
			{"into empty", "", 0, "abc", "abc"},
			{"at the start", "world", 0, "hello ", "hello world"},
			{"in the middle", "helo", 2, "l", "hello"},
			{"at the end", "hello", 5, " world", "hello world"},
			{"empty string", "hello", 3, "", "hello"},
			{"inside a multibyte rune", "é", 1, "x", "\xc3x\xa9"},
			{"long text in the middle", "<>", 1, long, "<" + long + ">"},
			{"into long text", long, 600, "|", long[:600] + "|" + long[600:]},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				b := newBuffer(tt.text)
				b.Insert(tt.i, tt.s)
				expectText(t, b, tt.want)
			})
		}
	})

	t.Run("Delete", func(t *testing.T) {
		long := strings.Repeat("ab", 1000)
		tests := []struct {
			name, text string
			i, n       int
			want       string
		}{
			{"nothing", "hello", 2, 0, "hello"},
			{"nothing at the end", "hello", 5, 0, "hello"},
			{"from the start", "hello world", 0, 6, "world"},
			{"from the middle", "hello", 1, 3, "ho"},
			{"to the end", "hello world", 5, 6, "hello"},
			{"everything", "hello", 0, 5, ""},
			{"one byte of a multibyte rune", "é", 0, 1, "\xa9"},
			{"long range", long, 1, 1998, "ab"},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				b := newBuffer(tt.text)
				b.Delete(tt.i, tt.n)
				expectText(t, b, tt.want)
			})
		}
	})

	t.Run("Slice", func(t *testing.T) {
		tests := []struct {
			i, j int
			want string
		}{
			{0, 0, ""},
			{0, 5, "hello"},
			{4, 8, "o, w"},
			{7, 12, "world"},
			{12, 12, ""},
			{0, 12, "hello, world"},
		}
		b := newBuffer("hello, world")
		for _, tt := range tests {
			if got := b.Slice(tt.i, tt.j); got != tt.want {
				t.Errorf("Slice(%d, %d) = %q, want %q", tt.i, tt.j, got, tt.want)
			}
		}
	})

	t.Run("SliceAfterEdits", func(t *testing.T) {
		// Every range of a text stitched together from several edits.
		b := newBuffer("hello world")
		b.Insert(5, ",")
		b.Delete(0, 1)
		b.Insert(0, "J")
		b.Insert(b.Len(), "!")
		want := "Jello, world!"
		expectText(t, b, want)
		for i := range len(want) + 1 {
			for j := i; j <= len(want); j++ {
				if got := b.Slice(i, j); got != want[i:j] {
					t.Fatalf("Slice(%d, %d) = %q, want %q", i, j, got, want[i:j])
				}
			}
		}
	})

	t.Run("Edits", func(t *testing.T) {
		b := newBuffer("")
		steps := []struct {
			name string
			edit func()
			want string
		}{
			{"type", func() { b.Insert(0, "helo") }, "helo"},
			{"fix typo", func() { b.Insert(3, "l") }, "hello"},
			{"append", func() { b.Insert(5, " world") }, "hello world"},
			{"capitalize", func() { b.Delete(0, 1); b.Insert(0, "H") }, "Hello world"},
			{"punctuate", func() { b.Insert(5, ","); b.Insert(b.Len(), "!") }, "Hello, world!"},
			{"cut the middle", func() { b.Delete(5, 7) }, "Hello!"},
			{"delete all", func() { b.Delete(0, b.Len()) }, ""},
			{"type again", func() { b.Insert(0, "again") }, "again"},
		}
		for _, step := range steps {
			step.edit()
			if got := b.String(); got != step.want {
				t.Fatalf("after %s: String() = %q, want %q", step.name, got, step.want)
			}
			expectText(t, b, step.want)
		}
	})

	t.Run("ClearThenReuse", func(t *testing.T) {
		b := newBuffer("hello world")
		b.Insert(5, ",")
		b.Clear()
		expectText(t, b, "")
		b.Insert(0, "again")
		b.Insert(5, "!")
		b.Delete(0, 1)
		expectText(t, b, "gain!")
	})

	t.Run("String", func(t *testing.T) {
		b := newBuffer("hello")
		b.Insert(5, " world")
		if got := fmt.Sprint(b); got != "hello world" {
			t.Errorf("fmt.Sprint = %q, want %q", got, "hello world")
		}
		if got := fmt.Sprintf("%q", b); got != `"hello world"` {
			t.Errorf("fmt %%q = %s, want %q", got, "hello world")
		}
	})

	t.Run("Panics", func(t *testing.T) {
		tests := []struct {
			name string
			op   func(TextBuffer)
			want string
		}{
			{"insert before the start", func(b TextBuffer) { b.Insert(-1, "x") }, "textbuffer: insert position"},
			{"insert past the end", func(b TextBuffer) { b.Insert(6, "x") }, "textbuffer: insert position"},
			{"delete negative count", func(b TextBuffer) { b.Delete(0, -1) }, "textbuffer: negative delete count"},
			{"delete before the start", func(b TextBuffer) { b.Delete(-1, 1) }, "textbuffer: delete range"},
			{"delete past the end", func(b TextBuffer) { b.Delete(3, 3) }, "textbuffer: delete range"},
			{"delete starting past the end", func(b TextBuffer) { b.Delete(6, 0) }, "textbuffer: delete range"},
			{"delete overflowing count", func(b TextBuffer) { b.Delete(1, math.MaxInt) }, "textbuffer: delete range"},
			{"slice end past the end", func(b TextBuffer) { b.Slice(0, 6) }, "textbuffer: slice bounds out of range [:6] with length 5"},
			{"slice negative end", func(b TextBuffer) { b.Slice(0, -1) }, "textbuffer: slice bounds out of range [:-1]"},
			{"slice start after end", func(b TextBuffer) { b.Slice(3, 2) }, "textbuffer: slice bounds out of range [3:2]"},
			{"slice negative start", func(b TextBuffer) { b.Slice(-1, 2) }, "textbuffer: slice bounds out of range [-1:]"},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				b := newBuffer("hello")
				expectPanic(t, tt.want, func() { tt.op(b) })
				expectText(t, b, "hello") // a rejected call changes nothing
			})
		}
	})

	t.Run("SlicePanicsLikeStrings", func(t *testing.T) {
		// Every bad pair of bounds gives the runtime's own message for s[i:j].
		const text = "hello"
		b := newBuffer(text)
		for i := -2; i <= len(text)+2; i++ {
			for j := -2; j <= len(text)+2; j++ {
				want := panicMessage(func() { _ = text[i:j] })
				if want != "" {
					want = "textbuffer: " + strings.TrimPrefix(want, "runtime error: ")
				}
				if got := panicMessage(func() { b.Slice(i, j) }); got != want {
					t.Errorf("Slice(%d, %d) panic = %q, want %q", i, j, got, want)
				}
			}
		}
	})

	t.Run("Random", func(t *testing.T) {
		rng := rand.New(rand.NewPCG(1, 2))
		randomEdits(t, newBuffer(""), "", rng, 1000, 16)
		text := randomText(rng, 2000)
		randomEdits(t, newBuffer(text), text, rng, 1000, 200)
	})
}

// randomEdits applies steps random inserts (of up to maxInsert bytes), deletes
// (of about as many), slices and out-of-range calls to b, which holds want, and
// mirrors each one on a plain string. It fails as soon as b disagrees with the
// string, breaks its invariants, or accepts a bad call. Inserts and deletes
// balance out, so the text drifts in size instead of growing without bound.
func randomEdits(t *testing.T, b TextBuffer, want string, rng *rand.Rand, steps, maxInsert int) {
	t.Helper()
	for step := range steps {
		n := len(want)
		i := rng.IntN(n + 1)
		switch op := rng.IntN(10); {
		case op < 4:
			s := randomText(rng, rng.IntN(maxInsert+1))
			b.Insert(i, s)
			want = want[:i] + s + want[i:]
		case op < 8:
			k := rng.IntN(min(n-i, maxInsert) + 1)
			b.Delete(i, k)
			want = want[:i] + want[i+k:]
		case op < 9:
			j := i + rng.IntN(n-i+1)
			if got := b.Slice(i, j); got != want[i:j] {
				t.Fatalf("step %d: Slice(%d, %d) = %q, want %q", step, i, j, got, want[i:j])
			}
		default:
			// A bad call must panic and leave the text as it was.
			past, neg := n+1+rng.IntN(3), -1-rng.IntN(3)
			bad := []struct {
				name string
				call func()
			}{
				{fmt.Sprintf("Insert(%d)", past), func() { b.Insert(past, "x") }},
				{fmt.Sprintf("Insert(%d)", neg), func() { b.Insert(neg, "x") }},
				{fmt.Sprintf("Delete(%d, %d)", i, n-i+1), func() { b.Delete(i, n-i+1) }},
				{fmt.Sprintf("Delete(%d, %d)", i, neg), func() { b.Delete(i, neg) }},
				{fmt.Sprintf("Slice(%d, %d)", i, past), func() { b.Slice(i, past) }},
			}
			if c := bad[rng.IntN(len(bad))]; panicMessage(c.call) == "" {
				t.Fatalf("step %d: %s on %d bytes did not panic", step, c.name, n)
			}
		}
		expectText(t, b, want)
	}
}

// randomText returns n random lowercase letters.
func randomText(rng *rand.Rand, n int) string {
	b := make([]byte, n)
	for k := range b {
		b[k] = 'a' + byte(rng.IntN(26))
	}
	return string(b)
}

// expectText fails unless b holds exactly want and keeps its invariants.
func expectText(t testing.TB, b TextBuffer, want string) {
	t.Helper()
	if got := b.Len(); got != len(want) {
		t.Fatalf("Len() = %d, want %d", got, len(want))
	}
	if got := b.String(); got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
	checkInvariants(t, b)
}

// checkInvariants checks b's internal invariants when its type has a
// checkInvariants method (every type in this package does, in its test file).
func checkInvariants(t testing.TB, b TextBuffer) {
	t.Helper()
	if c, ok := b.(interface{ checkInvariants(testing.TB) }); ok {
		c.checkInvariants(t)
	}
}

// panicMessage returns what f panics with, formatted by fmt, or "" when it
// does not panic.
func panicMessage(f func()) (msg string) {
	defer func() {
		if r := recover(); r != nil {
			msg = fmt.Sprint(r)
		}
	}()
	f()
	return ""
}

// expectPanic fails unless f panics with a string starting with want.
func expectPanic(t *testing.T, want string, f func()) {
	t.Helper()
	defer func() {
		t.Helper()
		r := recover()
		if msg, _ := r.(string); !strings.HasPrefix(msg, want) {
			t.Errorf("panic = %#v, want a message starting with %q", r, want)
		}
	}()
	f()
}
