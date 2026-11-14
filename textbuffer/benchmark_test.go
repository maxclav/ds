package textbuffer

import (
	"math/rand/v2"
	"strings"
	"testing"
)

func BenchmarkGapBuffer(b *testing.B) {
	benchmarkTextBuffer(b, func(text string) TextBuffer { return NewGapBuffer(text) })
}

func BenchmarkPieceTable(b *testing.B) {
	benchmarkTextBuffer(b, func(text string) TextBuffer { return NewPieceTable(text) })
}

func BenchmarkRope(b *testing.B) {
	benchmarkTextBuffer(b, func(text string) TextBuffer { return NewRope(text) })
}

// benchText is 45 KB of text, about the size of a long source file.
var benchText = strings.Repeat("The quick brown fox jumps over the lazy dog.\n", 1000)

// benchmarkTextBuffer measures the main operations on buffers made by
// newBuffer, which returns a buffer holding text.
func benchmarkTextBuffer(b *testing.B, newBuffer func(text string) TextBuffer) {
	b.Run("New", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			newBuffer(benchText)
		}
	})
	b.Run("Typing", func(b *testing.B) {
		// One byte at a time at a cursor that moves forward, like a person typing.
		buf := newBuffer(benchText)
		cursor := len(benchText) / 2
		b.ReportAllocs()
		for b.Loop() {
			buf.Insert(cursor, "x")
			cursor++
		}
	})
	b.Run("RandomEdit", func(b *testing.B) {
		// An insert and a delete at random places. Start over every 1000 edits
		// so the piece table's piece count stays bounded.
		rng := rand.New(rand.NewPCG(1, 2))
		var buf TextBuffer
		b.ReportAllocs()
		for k := 0; b.Loop(); k++ {
			if k%1000 == 0 {
				buf = newBuffer(benchText)
			}
			buf.Insert(rng.IntN(buf.Len()+1), "x")
			buf.Delete(rng.IntN(buf.Len()), 1)
		}
	})
	b.Run("Slice", func(b *testing.B) {
		buf := editedBuffer(newBuffer)
		rng := rand.New(rand.NewPCG(1, 2))
		b.ReportAllocs()
		for b.Loop() {
			i := rng.IntN(buf.Len() - 80)
			buf.Slice(i, i+80)
		}
	})
	b.Run("String", func(b *testing.B) {
		buf := editedBuffer(newBuffer)
		b.ReportAllocs()
		for b.Loop() {
			_ = buf.String()
		}
	})
}

// editedBuffer returns a buffer holding benchText after 1000 one-byte inserts
// at random places, so its text is no longer one contiguous block.
func editedBuffer(newBuffer func(text string) TextBuffer) TextBuffer {
	rng := rand.New(rand.NewPCG(1, 2))
	buf := newBuffer(benchText)
	for range 1000 {
		buf.Insert(rng.IntN(buf.Len()+1), "x")
	}
	return buf
}
