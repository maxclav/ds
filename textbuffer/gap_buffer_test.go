package textbuffer

import (
	"math/rand/v2"
	"testing"
)

func TestGapBuffer(t *testing.T) {
	t.Run("New", func(t *testing.T) {
		testTextBuffer(t, func(text string) TextBuffer { return NewGapBuffer(text) })
	})
	t.Run("ZeroValue", func(t *testing.T) {
		testTextBuffer(t, func(text string) TextBuffer {
			var g GapBuffer
			g.Insert(0, text)
			return &g
		})
	})
}

func TestGapBufferGapFollowsEdits(t *testing.T) {
	tests := []struct {
		name      string
		edit      func(g *GapBuffer)
		want      string
		wantStart int
	}{
		{"new puts the gap at the end", func(*GapBuffer) {}, "hello world", 11},
		{"insert leaves the gap after the new text", func(g *GapBuffer) { g.Insert(5, ",") }, "hello, world", 6},
		{"insert at the start", func(g *GapBuffer) { g.Insert(0, ">> ") }, ">> hello world", 3},
		{"delete leaves the gap where the text was", func(g *GapBuffer) { g.Delete(0, 6) }, "world", 0},
		{"delete then insert at the same place", func(g *GapBuffer) { g.Delete(5, 6); g.Insert(5, "!") }, "hello!", 6},
		{"slice does not move the gap", func(g *GapBuffer) { g.Insert(5, ","); g.Slice(0, 3) }, "hello, world", 6},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := NewGapBuffer("hello world")
			tt.edit(g)
			expectText(t, g, tt.want)
			if g.start != tt.wantStart {
				t.Errorf("gap starts at %d, want %d", g.start, tt.wantStart)
			}
		})
	}
}

func TestGapBufferGrowsGeometrically(t *testing.T) {
	var g GapBuffer
	grows := 0
	for range 10000 {
		size := len(g.buf)
		g.Insert(g.Len(), "x")
		if len(g.buf) != size {
			grows++
		}
	}
	// Doubling reaches 10000 bytes in about log2(10000) = 14 reallocations.
	if grows > 15 {
		t.Errorf("buffer reallocated %d times for 10000 one-byte inserts, want at most 15", grows)
	}
	g.checkInvariants(t)
}

func TestGapBufferRandom(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	text := randomText(rng, 1000)
	randomEdits(t, NewGapBuffer(text), text, rng, 3000, 100)
}

// checkInvariants checks that the gap lies inside the buffer.
func (g *GapBuffer) checkInvariants(t testing.TB) {
	t.Helper()
	if g.start < 0 || g.start > g.end || g.end > len(g.buf) {
		t.Fatalf("gap [%d, %d) is not inside the %d-byte buffer", g.start, g.end, len(g.buf))
	}
}
