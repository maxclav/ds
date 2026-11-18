package hashring

import (
	"slices"
	"testing"
)

func TestRendezvous(t *testing.T) {
	testPlacer(t, func(nodes ...string) placer { return NewRendezvous(nodes...) })
}

func TestRendezvousZeroValue(t *testing.T) {
	var r Rendezvous
	if _, ok := r.Get("k"); ok {
		t.Fatal("Get on zero value found a node")
	}
	r.Add("a")
	if node, ok := r.Get("k"); !ok || node != "a" {
		t.Fatalf("Get after Add(a) on zero value = %q, %v, want a, true", node, ok)
	}
}

// TestRendezvousTies gives every node the same hash, so every weight ties:
// the node with the smaller name wins, whichever node came first.
func TestRendezvousTies(t *testing.T) {
	for _, order := range [][]string{{"a", "b", "c"}, {"c", "b", "a"}} {
		r := NewRendezvous(order...)
		for i := range r.nodes {
			r.nodes[i].hash = 42
		}
		for _, key := range []string{"", "k", "user:1"} {
			if got, _ := r.Get(key); got != "a" {
				t.Errorf("added %v: Get(%q) = %s, want a", order, key, got)
			}
			if got := r.GetN(key, 3); !slices.Equal(got, []string{"a", "b", "c"}) {
				t.Errorf("added %v: GetN(%q, 3) = %v, want [a b c]", order, key, got)
			}
		}
	}
}
