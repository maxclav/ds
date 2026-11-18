package hashring

import (
	"slices"
	"testing"
)

func TestRing(t *testing.T) {
	testPlacer(t, func(nodes ...string) placer { return NewRing(1000, nodes...) })
}

func TestNewRingPanics(t *testing.T) {
	for _, replicas := range []int{0, -1} {
		mustPanic(t, "hashring: replicas must be at least 1", func() { NewRing(replicas) })
	}
}

func TestRingZeroValue(t *testing.T) {
	var r Ring
	if node, ok := r.Get("k"); ok || node != "" {
		t.Errorf("Get on zero value = %q, %v, want \"\", false", node, ok)
	}
	if r.Len() != 0 || r.String() != "[]" || r.Remove("a") {
		t.Errorf("zero value: Len %d, String %q, want 0 and []", r.Len(), r.String())
	}
	mustPanic(t, "hashring: Ring must be created with NewRing", func() { r.Add("a") })
}

func TestRingPoints(t *testing.T) {
	r := NewRing(3, "b", "a")
	want := []point{
		{pointHash("a", 0), "a"}, {pointHash("a", 1), "a"}, {pointHash("a", 2), "a"},
		{pointHash("b", 0), "b"}, {pointHash("b", 1), "b"}, {pointHash("b", 2), "b"},
	}
	slices.SortFunc(want, comparePoints)
	if !slices.Equal(r.points, want) {
		t.Fatalf("points = %v, want %v", r.points, want)
	}
	r.Clear()
	r.Add("c")
	if len(r.points) != 3 {
		t.Fatalf("Clear lost the replica count: %d points for one node, want 3", len(r.points))
	}
}

func TestRingGetWraps(t *testing.T) {
	r := NewRing(2, "a", "b")
	first, last := r.points[0], r.points[len(r.points)-1]
	tests := []struct {
		h    uint64
		want point
	}{
		{0, first},
		{first.hash, first},
		{first.hash + 1, r.points[1]},
		{last.hash, last},
		{last.hash + 1, first}, // past the last point, back to the first
		{^uint64(0), first},
	}
	for _, tt := range tests {
		if got, _ := r.get(tt.h); got != tt.want.node {
			t.Errorf("get(%#x) = %s, want %s", tt.h, got, tt.want.node)
		}
	}
}

// TestRingCollision puts every point at the same position: the node with the
// smaller name owns it, whichever node came first.
func TestRingCollision(t *testing.T) {
	for _, order := range [][]string{{"a", "b", "c"}, {"c", "b", "a"}} {
		r := NewRing(2, order...)
		for i := range r.points {
			r.points[i].hash = 42
		}
		slices.SortFunc(r.points, comparePoints)
		for _, h := range []uint64{0, 42, 43} {
			if got, _ := r.get(h); got != "a" {
				t.Errorf("added %v: get(%d) = %s, want a", order, h, got)
			}
			if got := r.getN(h, 3); !slices.Equal(got, []string{"a", "b", "c"}) {
				t.Errorf("added %v: getN(%d, 3) = %v, want [a b c]", order, h, got)
			}
		}
		r.Remove("a")
		if got, _ := r.get(42); got != "b" {
			t.Errorf("added %v, removed a: get(42) = %s, want b", order, got)
		}
	}
}
