package hashring

import (
	"hash/fnv"
	"slices"
	"testing"
)

// The golden values below lock the compatibility contract in the package
// documentation: they were computed by an independent implementation of it,
// and a change to any of them moves keys between nodes on every deployment.

func TestHashGolden(t *testing.T) {
	tests := []struct {
		s         string
		fnv, hash uint64
	}{
		{"", 0xcbf29ce484222325, 0xefd01f60ba992926},
		{"a", 0xaf63dc4c8601ec8c, 0x82a2a958a9bece5b},
		{"node-1#0", 0x09cf7ed2fb1d09b0, 0xf28b65a604900cc8},
		{"node-1#1", 0x09cf7fd2fb1d0b63, 0x76bf9b9e79ab6fc2},
		{"hello world", 0x779a65e7023cd2e7, 0x7c6d8c019b6ee5d5},
	}
	for _, tt := range tests {
		std := fnv.New64a()
		std.Write([]byte(tt.s))
		if got := fnv1a(tt.s); got != tt.fnv || got != std.Sum64() {
			t.Errorf("fnv1a(%q) = %#x, want %#x (hash/fnv: %#x)", tt.s, got, tt.fnv, std.Sum64())
		}
		if got := hash(tt.s); got != tt.hash {
			t.Errorf("hash(%q) = %#x, want %#x", tt.s, got, tt.hash)
		}
	}
	if got := pointHash("node-1", 1); got != 0x76bf9b9e79ab6fc2 {
		t.Errorf("pointHash(node-1, 1) = %#x, want the hash of node-1#1", got)
	}
	if got := weight(hash("cache-1"), hash("user:1")); got != 0x9b6df6395037ca32 {
		t.Errorf("weight(cache-1, user:1) = %#x, want 0x9b6df6395037ca32", got)
	}
}

func TestPlacementGolden(t *testing.T) {
	nodes := []string{"cache-1", "cache-2", "cache-3"}
	ring := NewRing(100, nodes...)
	rendezvous := NewRendezvous(nodes...)
	tests := []struct {
		key              string
		ring, rendezvous []string // GetN(key, 2)
	}{
		{"user:1", []string{"cache-1", "cache-2"}, []string{"cache-2", "cache-1"}},
		{"user:2", []string{"cache-1", "cache-3"}, []string{"cache-2", "cache-1"}},
		{"user:3", []string{"cache-1", "cache-2"}, []string{"cache-2", "cache-1"}},
		{"user:4", []string{"cache-3", "cache-2"}, []string{"cache-3", "cache-1"}},
		{"user:5", []string{"cache-3", "cache-1"}, []string{"cache-1", "cache-3"}},
		{"user:6", []string{"cache-1", "cache-2"}, []string{"cache-3", "cache-1"}},
	}
	for _, tt := range tests {
		if got := ring.GetN(tt.key, 2); !slices.Equal(got, tt.ring) {
			t.Errorf("Ring.GetN(%q, 2) = %v, want %v", tt.key, got, tt.ring)
		}
		if got := rendezvous.GetN(tt.key, 2); !slices.Equal(got, tt.rendezvous) {
			t.Errorf("Rendezvous.GetN(%q, 2) = %v, want %v", tt.key, got, tt.rendezvous)
		}
	}
	for _, tt := range []struct {
		key  string
		want int
	}{{"user:42", 34}, {"a", 99}, {"hello world", 49}} {
		if got := JumpString(tt.key, 100); got != tt.want {
			t.Errorf("JumpString(%q, 100) = %d, want %d", tt.key, got, tt.want)
		}
	}
}
