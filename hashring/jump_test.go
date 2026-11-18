package hashring

import (
	"math"
	"testing"
)

// TestJumpReference checks Jump against outputs of the paper's reference
// code, as also used by github.com/dgryski/go-jump.
func TestJumpReference(t *testing.T) {
	tests := []struct {
		key           uint64
		buckets, want int
	}{
		{1, 1, 0},
		{42, 57, 43},
		{0xDEAD10CC, 1, 0},
		{0xDEAD10CC, 666, 361},
		{256, 1024, 520},
		{0, 10, 0},
		{math.MaxUint64, math.MaxInt32, 699554662},
	}
	for _, tt := range tests {
		if got := Jump(tt.key, tt.buckets); got != tt.want {
			t.Errorf("Jump(%#x, %d) = %d, want %d", tt.key, tt.buckets, got, tt.want)
		}
	}
}

func TestJumpPanics(t *testing.T) {
	for _, buckets := range []int{0, -1, math.MaxInt32 + 1} {
		mustPanic(t, "hashring: buckets must be in [1, math.MaxInt32]", func() { Jump(1, buckets) })
	}
}

func TestJumpBalance(t *testing.T) {
	const buckets = 10
	counts := make([]int, buckets)
	for _, key := range testKeys {
		counts[JumpString(key, buckets)]++
	}
	want := float64(len(testKeys)) / buckets
	for b, c := range counts {
		if share := float64(c) / want; share < 0.95 || share > 1.05 {
			t.Errorf("bucket %d holds %d keys, %.3f of an equal share, want within 5%%", b, c, share)
		}
	}
}

// TestJumpGrowth checks that growing from n to n+1 buckets moves keys only
// into bucket n, about 1/(n+1) of them.
func TestJumpGrowth(t *testing.T) {
	keys := testKeys[:20_000]
	before := make([]int, len(keys))
	for i, key := range keys {
		before[i] = JumpString(key, 1)
	}
	for n := 1; n < 64; n++ {
		moved := 0
		for i, key := range keys {
			b := JumpString(key, n+1)
			if b != before[i] {
				if b != n {
					t.Fatalf("growing to %d buckets moved %q from %d to %d", n+1, key, before[i], b)
				}
				moved++
			}
			before[i] = b
		}
		if share := float64(moved) / float64(len(keys)) * float64(n+1); share < 0.8 || share > 1.2 {
			t.Errorf("growing to %d buckets moved %d keys, %.3f of 1/(n+1)", n+1, moved, share)
		}
	}
}
