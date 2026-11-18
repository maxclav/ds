package hashring

import (
	"strconv"
	"testing"
)

// benchSizes are the node and bucket counts every benchmark runs at.
var benchSizes = []int{10, 100, 1000}

func BenchmarkRingGet(b *testing.B) {
	for _, n := range benchSizes {
		b.Run("nodes="+strconv.Itoa(n), func(b *testing.B) {
			r := NewRing(100, nodeNames(n)...)
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				r.Get(testKeys[i])
				i = (i + 1) % len(testKeys)
			}
		})
	}
}

func BenchmarkRendezvousGet(b *testing.B) {
	for _, n := range benchSizes {
		b.Run("nodes="+strconv.Itoa(n), func(b *testing.B) {
			r := NewRendezvous(nodeNames(n)...)
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				r.Get(testKeys[i])
				i = (i + 1) % len(testKeys)
			}
		})
	}
}

func BenchmarkJumpString(b *testing.B) {
	for _, n := range benchSizes {
		b.Run("buckets="+strconv.Itoa(n), func(b *testing.B) {
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				JumpString(testKeys[i], n)
				i = (i + 1) % len(testKeys)
			}
		})
	}
}
