package hashring

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"testing"

	"github.com/maxclav/ds/container"
)

// placer is what Ring and Rendezvous have in common, for the shared suite.
type placer interface {
	container.Collection[string]
	Add(nodes ...string)
	Remove(node string) bool
	Get(key string) (string, bool)
	GetN(key string, n int) []string
}

// testKeys are the keys the suite places: key-0, key-1 and so on.
var testKeys = func() []string {
	keys := make([]string, 100_000)
	for i := range keys {
		keys[i] = "key-" + strconv.Itoa(i)
	}
	return keys
}()

// nodeNames returns n node names like those of real shards: node-0 to node-(n-1).
func nodeNames(n int) []string {
	names := make([]string, n)
	for i := range names {
		names[i] = "node-" + strconv.Itoa(i)
	}
	return names
}

// owners returns the owner of every test key.
func owners(t *testing.T, p placer) []string {
	t.Helper()
	got := make([]string, len(testKeys))
	for i, key := range testKeys {
		node, ok := p.Get(key)
		if !ok {
			t.Fatalf("Get(%q) found no node on %v", key, p)
		}
		got[i] = node
	}
	return got
}

// testPlacer is the suite Ring and Rendezvous both run. newPlacer must
// return a placer holding nodes whose shares of the keys are within 10% of
// equal.
func testPlacer(t *testing.T, newPlacer func(nodes ...string) placer) {
	t.Helper()

	t.Run("Empty", func(t *testing.T) {
		p := newPlacer()
		if node, ok := p.Get("k"); ok || node != "" {
			t.Errorf("Get on empty = %q, %v, want \"\", false", node, ok)
		}
		if got := p.GetN("k", 3); got != nil {
			t.Errorf("GetN on empty = %v, want nil", got)
		}
		if p.Remove("a") {
			t.Error("Remove on empty = true")
		}
		if p.Len() != 0 || p.String() != "[]" {
			t.Errorf("empty: Len %d, String %q, want 0 and []", p.Len(), p.String())
		}
	})

	t.Run("AddRemove", func(t *testing.T) {
		p := newPlacer("b")
		p.Add("c", "a", "c")
		p.Add("a")
		p.Add()
		if got := slices.Collect(p.All()); !slices.Equal(got, []string{"a", "b", "c"}) {
			t.Fatalf("All = %v, want [a b c]", got)
		}
		if p.Len() != 3 || p.String() != "[a b c]" || fmt.Sprint(p) != "[a b c]" {
			t.Fatalf("Len %d, String %q, want 3 and [a b c]", p.Len(), p.String())
		}
		if !p.Remove("b") || p.Remove("b") || p.Remove("x") {
			t.Fatal("Remove(b), Remove(b), Remove(x): want true, false, false")
		}
		for _, key := range testKeys[:1000] {
			if node, _ := p.Get(key); node == "b" {
				t.Fatalf("Get(%q) = b after removing b", key)
			}
		}
		p.Clear()
		if p.Len() != 0 {
			t.Fatalf("Len after Clear = %d", p.Len())
		}
		p.Add("z")
		if node, ok := p.Get("k"); !ok || node != "z" {
			t.Fatalf("Get after Clear and Add(z) = %q, %v", node, ok)
		}
	})

	t.Run("AllStops", func(t *testing.T) {
		var got []string
		for node := range newPlacer("a", "b", "c").All() {
			got = append(got, node)
			if len(got) == 2 {
				break
			}
		}
		if !slices.Equal(got, []string{"a", "b"}) {
			t.Fatalf("All with break = %v, want [a b]", got)
		}
	})

	t.Run("OrderIndependent", func(t *testing.T) {
		names := nodeNames(8)
		want := owners(t, newPlacer(names...))
		reversed := slices.Clone(names)
		slices.Reverse(reversed)
		p := newPlacer()
		for _, node := range reversed {
			p.Add(node)
		}
		if got := owners(t, p); !slices.Equal(got, want) {
			t.Fatal("placement depends on the order nodes were added in")
		}
	})

	t.Run("GetN", func(t *testing.T) {
		p := newPlacer(nodeNames(5)...)
		for _, key := range testKeys[:1000] {
			all := p.GetN(key, 10)
			if len(all) != 5 || len(slices.Compact(slices.Sorted(slices.Values(all)))) != 5 {
				t.Fatalf("GetN(%q, 10) = %v, want each of the 5 nodes once", key, all)
			}
			for n := range 6 {
				if got := p.GetN(key, n); n == 0 && got != nil || !slices.Equal(got, all[:n]) {
					t.Fatalf("GetN(%q, %d) = %v, want %v", key, n, got, all[:n])
				}
			}
			if owner, _ := p.Get(key); owner != all[0] {
				t.Fatalf("Get(%q) = %q, but GetN starts with %q", key, owner, all[0])
			}
		}
		mustPanic(t, "hashring: negative node count -1", func() { p.GetN("k", -1) })
	})

	t.Run("Balance", func(t *testing.T) {
		const n = 10
		counts := map[string]int{}
		for _, node := range owners(t, newPlacer(nodeNames(n)...)) {
			counts[node]++
		}
		want := float64(len(testKeys)) / n
		for _, node := range slices.Sorted(maps.Keys(counts)) {
			share := float64(counts[node]) / want
			t.Logf("%s: %.3f of an equal share", node, share)
			if share < 0.9 || share > 1.1 {
				t.Errorf("%s holds %d keys, %.3f of an equal share, want within 10%%", node, counts[node], share)
			}
		}
	})

	t.Run("AddMovesFewKeys", func(t *testing.T) {
		const n = 10
		p := newPlacer(nodeNames(n)...)
		before := owners(t, p)
		p.Add("node-new")
		moved := 0
		for i, node := range owners(t, p) {
			if node != before[i] {
				if node != "node-new" {
					t.Fatalf("key %q moved from %s to %s, not to the new node", testKeys[i], before[i], node)
				}
				moved++
			}
		}
		share := float64(moved) / float64(len(testKeys)) * (n + 1)
		t.Logf("moved %d keys, %.3f of 1/(n+1)", moved, share)
		if share < 0.8 || share > 1.2 {
			t.Errorf("moved %d keys, %.3f of 1/(n+1), want within 20%%", moved, share)
		}
	})

	t.Run("RemoveMovesOnlyItsKeys", func(t *testing.T) {
		p := newPlacer(nodeNames(10)...)
		before := owners(t, p)
		p.Remove("node-3")
		for i, node := range owners(t, p) {
			switch {
			case node == "node-3":
				t.Fatalf("key %q still on node-3 after removing it", testKeys[i])
			case before[i] != "node-3" && node != before[i]:
				t.Fatalf("key %q moved from %s to %s after removing node-3", testKeys[i], before[i], node)
			}
		}
	})

	t.Run("RemoveDropsFromGetN", func(t *testing.T) {
		p := newPlacer(nodeNames(6)...)
		var before [][]string
		for _, key := range testKeys[:1000] {
			before = append(before, p.GetN(key, 4))
		}
		p.Remove("node-2")
		for i, key := range testKeys[:1000] {
			want := slices.DeleteFunc(before[i], func(s string) bool { return s == "node-2" })[:3]
			if got := p.GetN(key, 3); !slices.Equal(got, want) {
				t.Fatalf("GetN(%q, 3) after removing node-2 = %v, want %v", key, got, want)
			}
		}
	})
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
