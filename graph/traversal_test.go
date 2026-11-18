package graph

import (
	"cmp"
	"fmt"
	"iter"
	"math/rand/v2"
	"slices"
	"testing"
)

// graphImpls lists the implementations every traversal test runs on.
// ascending tells whether Neighbors yields in ascending vertex order rather
// than in the order the edges were added.
var graphImpls = []struct {
	name      string
	new       func(n int) Graph[int]
	ascending bool
}{
	{"AdjacencyListGraph", func(n int) Graph[int] { return NewAdjacencyListGraph[int](n) }, false},
	{"AdjacencyMatrixGraph", func(n int) Graph[int] { return NewAdjacencyMatrixGraph[int](n) }, true},
}

// reached is one vertex as BFS yields it.
type reached struct{ v, dist int }

// walkBFS returns what seq yields, stopping after limit pairs when limit > 0.
func walkBFS(seq iter.Seq2[int, int], limit int) []reached {
	var got []reached
	for v, dist := range seq {
		got = append(got, reached{v, dist})
		if len(got) == limit {
			break
		}
	}
	return got
}

// walkDFS returns what seq yields, stopping after limit vertices when
// limit > 0.
func walkDFS(seq iter.Seq[int], limit int) []int {
	var got []int
	for v := range seq {
		got = append(got, v)
		if len(got) == limit {
			break
		}
	}
	return got
}

// traversalCase is a graph to traverse, and how: the tests build it with each
// implementation and compare the traversals with the models below.
type traversalCase struct {
	n     int
	edges [][2]int // from, to: added in this order, a repeated one replacing the weight
	start int      // n when it is out of range
	limit int      // BFS and DFS stop after limit vertices; 0 walks them all
}

// sortedCase returns the case of n vertices and the given edges, added both
// ways when undirected, in ascending order: then every implementation yields
// neighbors in the same order, and the tests share their expectations.
func sortedCase(n int, edges [][2]int, undirected bool) traversalCase {
	c := traversalCase{n: n}
	for _, e := range edges {
		c.edges = append(c.edges, e)
		if undirected {
			c.edges = append(c.edges, [2]int{e[1], e[0]})
		}
	}
	slices.SortFunc(c.edges, func(a, b [2]int) int { return cmp.Or(cmp.Compare(a[0], b[0]), cmp.Compare(a[1], b[1])) })
	return c
}

// build returns the graph of c made by newGraph, each edge weighing its
// index.
func (c traversalCase) build(newGraph func(n int) Graph[int]) Graph[int] {
	g := newGraph(c.n)
	for i, e := range c.edges {
		g.AddEdge(e[0], e[1], i)
	}
	return g
}

// adjacency returns, for each vertex, the vertices its edges lead to, in the
// order Neighbors yields them: ascending, or in the order the edges were first
// added.
func (c traversalCase) adjacency(ascending bool) [][]int {
	adj := make([][]int, c.n)
	for _, e := range c.edges {
		if !slices.Contains(adj[e[0]], e[1]) {
			adj[e[0]] = append(adj[e[0]], e[1])
		}
	}
	if ascending {
		for _, out := range adj {
			slices.Sort(out)
		}
	}
	return adj
}

// modelDistances returns the fewest edges on a path from start to each
// vertex, or -1 when there is no path, by relaxing every edge until nothing
// changes (Bellman-Ford): slow, but it needs no queue.
func modelDistances(adj [][]int, start int) []int {
	dist := make([]int, len(adj))
	for v := range dist {
		dist[v] = -1
	}
	dist[start] = 0
	for changed := true; changed; {
		changed = false
		for from, out := range adj {
			for _, to := range out {
				if dist[from] >= 0 && (dist[to] < 0 || dist[from]+1 < dist[to]) {
					dist[to] = dist[from] + 1
					changed = true
				}
			}
		}
	}
	return dist
}

// modelBFS returns what BFS must yield: start, then level after level the
// vertices not seen yet that the previous level leads to, in the order of the
// previous level and then of each adjacency list.
func modelBFS(adj [][]int, start int) []reached {
	seen := map[int]bool{start: true}
	want := []reached{{start, 0}}
	for level, dist := []int{start}, 1; len(level) > 0; dist++ {
		var next []int
		for _, from := range level {
			for _, to := range adj[from] {
				if !seen[to] {
					seen[to] = true
					next = append(next, to)
					want = append(want, reached{to, dist})
				}
			}
		}
		level = next
	}
	return want
}

// modelDFS returns what DFS must yield: the preorder of a recursive search.
func modelDFS(adj [][]int, start int) []int {
	seen := make([]bool, len(adj))
	var order []int
	var visit func(v int)
	visit = func(v int) {
		seen[v] = true
		order = append(order, v)
		for _, to := range adj[v] {
			if !seen[to] {
				visit(to)
			}
		}
	}
	visit(start)
	return order
}

// hasCycle reports whether adj has a cycle: whether a recursive search finds
// an edge back to a vertex on its current path.
func hasCycle(adj [][]int) bool {
	const (
		unseen = iota
		onPath
		done
	)
	state := make([]int, len(adj))
	var visit func(v int) bool
	visit = func(v int) bool {
		state[v] = onPath
		for _, to := range adj[v] {
			if state[to] == onPath || state[to] == unseen && visit(to) {
				return true
			}
		}
		state[v] = done
		return false
	}
	for v := range adj {
		if state[v] == unseen && visit(v) {
			return true
		}
	}
	return false
}

// modelTopologicalSort returns what TopologicalSort must return for an
// acyclic adj: the order Kahn's algorithm gives with a first in, first out
// queue of the vertices left with no edge in.
func modelTopologicalSort(adj [][]int) []int {
	in := make([]int, len(adj))
	for _, out := range adj {
		for _, to := range out {
			in[to]++
		}
	}
	var queue, order []int
	for v, edges := range in {
		if edges == 0 {
			queue = append(queue, v)
		}
	}
	for len(queue) > 0 {
		v := queue[0]
		queue = queue[1:]
		order = append(order, v)
		for _, to := range adj[v] {
			if in[to]--; in[to] == 0 {
				queue = append(queue, to)
			}
		}
	}
	return order
}

// checkTopologicalOrder fails unless order lists every vertex of adj once,
// with each edge leading to a later vertex.
func checkTopologicalOrder(t *testing.T, order []int, adj [][]int) {
	t.Helper()
	if len(order) != len(adj) {
		t.Fatalf("order %v has %d vertices, want %d", order, len(order), len(adj))
	}
	at := make([]int, len(adj)) // at[v] is the position of v, plus one
	for i, v := range order {
		if v < 0 || v >= len(adj) || at[v] != 0 {
			t.Fatalf("order %v: vertex %d is out of range or repeated", order, v)
		}
		at[v] = i + 1
	}
	for from, out := range adj {
		for _, to := range out {
			if at[from] >= at[to] {
				t.Fatalf("order %v: edge %d -> %d leads backward", order, from, to)
			}
		}
	}
}

// checkBFS fails unless BFS on c, built by each implementation, yields what
// modelBFS gives, cut to c.limit, with the distances of modelDistances.
func checkBFS(t *testing.T, c traversalCase) {
	t.Helper()
	for _, k := range graphImpls {
		g := c.build(k.new)
		if c.start == c.n {
			mustPanic(t, fmt.Sprintf("%s: BFS(%d) on %d vertices", k.name, c.start, c.n), outOfRange, func() { BFS(g, c.start) })
			continue
		}
		want := modelBFS(c.adjacency(k.ascending), c.start)
		dist := modelDistances(c.adjacency(false), c.start)
		if c.limit == 0 {
			if n := len(slices.DeleteFunc(slices.Clone(dist), func(d int) bool { return d < 0 })); len(want) != n {
				t.Fatalf("%s: modelBFS reaches %d vertices, modelDistances %d", k.name, len(want), n)
			}
		} else {
			want = want[:min(c.limit, len(want))]
		}
		got := walkBFS(BFS(g, c.start), c.limit)
		if !slices.Equal(got, want) {
			t.Fatalf("%s: BFS(%d) with limit %d = %v, want %v, edges %v", k.name, c.start, c.limit, got, want, c.edges)
		}
		for _, r := range got {
			if r.dist != dist[r.v] {
				t.Fatalf("%s: BFS(%d) yielded %v, but the distance to %d is %d", k.name, c.start, r, r.v, dist[r.v])
			}
		}
	}
}

// checkDFS fails unless DFS on c, built by each implementation, yields what
// modelDFS gives, cut to c.limit.
func checkDFS(t *testing.T, c traversalCase) {
	t.Helper()
	for _, k := range graphImpls {
		g := c.build(k.new)
		if c.start == c.n {
			mustPanic(t, fmt.Sprintf("%s: DFS(%d) on %d vertices", k.name, c.start, c.n), outOfRange, func() { DFS(g, c.start) })
			continue
		}
		want := modelDFS(c.adjacency(k.ascending), c.start)
		if c.limit > 0 {
			want = want[:min(c.limit, len(want))]
		}
		if got := walkDFS(DFS(g, c.start), c.limit); !slices.Equal(got, want) {
			t.Fatalf("%s: DFS(%d) with limit %d = %v, want %v, edges %v", k.name, c.start, c.limit, got, want, c.edges)
		}
	}
}

// checkTopologicalSort fails unless TopologicalSort on c, built by each
// implementation, reports a cycle when hasCycle finds one, and otherwise
// returns a valid order, the one modelTopologicalSort gives.
func checkTopologicalSort(t *testing.T, c traversalCase) {
	t.Helper()
	for _, k := range graphImpls {
		adj := c.adjacency(k.ascending)
		got, ok := TopologicalSort(c.build(k.new))
		if cyclic := hasCycle(adj); ok == cyclic {
			t.Fatalf("%s: TopologicalSort() = %v, %t, but hasCycle = %t, edges %v", k.name, got, ok, cyclic, c.edges)
		}
		if !ok {
			if got != nil {
				t.Fatalf("%s: TopologicalSort() of a cyclic graph = %v, want nil", k.name, got)
			}
			continue
		}
		checkTopologicalOrder(t, got, adj)
		if want := modelTopologicalSort(adj); !slices.Equal(got, want) {
			t.Fatalf("%s: TopologicalSort() = %v, want %v, edges %v", k.name, got, want, c.edges)
		}
	}
}

func TestBFS(t *testing.T) {
	tests := []struct {
		name       string
		n          int
		edges      [][2]int
		undirected bool
		start      int
		want       []reached
	}{
		{"single vertex", 1, nil, false, 0, []reached{{0, 0}}},
		{"isolated start", 3, [][2]int{{1, 2}, {2, 1}}, false, 0, []reached{{0, 0}}},
		{"directed path", 4, [][2]int{{0, 1}, {1, 2}, {2, 3}}, false, 0, []reached{{0, 0}, {1, 1}, {2, 2}, {3, 3}}},
		{"edges are not followed backward", 4, [][2]int{{0, 1}, {1, 2}, {2, 3}}, false, 2, []reached{{2, 0}, {3, 1}}},
		{"undirected path from the middle", 4, [][2]int{{0, 1}, {1, 2}, {2, 3}}, true, 2, []reached{{2, 0}, {1, 1}, {3, 1}, {0, 2}}},
		{"shortcut", 4, [][2]int{{0, 1}, {1, 2}, {2, 3}, {0, 3}}, false, 0, []reached{{0, 0}, {1, 1}, {3, 1}, {2, 2}}},
		{"next level in the order of its parents", 5, [][2]int{{0, 1}, {0, 2}, {1, 4}, {2, 3}}, false, 0, []reached{{0, 0}, {1, 1}, {2, 1}, {4, 2}, {3, 2}}},
		{"cycle", 3, [][2]int{{0, 1}, {1, 2}, {2, 0}}, false, 1, []reached{{1, 0}, {2, 1}, {0, 2}}},
		{"self loops", 2, [][2]int{{0, 0}, {0, 1}, {1, 1}}, false, 0, []reached{{0, 0}, {1, 1}}},
		{"two components", 5, [][2]int{{0, 1}, {2, 3}, {3, 4}}, true, 3, []reached{{3, 0}, {2, 1}, {4, 1}}},
		{"complete", 4, completeEdges(4), false, 2, []reached{{2, 0}, {0, 1}, {1, 1}, {3, 1}}},
	}
	for _, k := range graphImpls {
		for _, tt := range tests {
			t.Run(k.name+"/"+tt.name, func(t *testing.T) {
				g := sortedCase(tt.n, tt.edges, tt.undirected).build(k.new)
				seq := BFS(g, tt.start)
				for walk := range 2 { // a sequence can be walked again
					if got := walkBFS(seq, 0); !slices.Equal(got, tt.want) {
						t.Errorf("walk %d of BFS(%d) = %v, want %v", walk, tt.start, got, tt.want)
					}
				}
			})
		}
	}
}

func TestDFS(t *testing.T) {
	tests := []struct {
		name       string
		n          int
		edges      [][2]int
		undirected bool
		start      int
		want       []int
	}{
		{"single vertex", 1, nil, false, 0, []int{0}},
		{"isolated start", 3, [][2]int{{1, 2}, {2, 1}}, false, 0, []int{0}},
		{"directed path", 4, [][2]int{{0, 1}, {1, 2}, {2, 3}}, false, 0, []int{0, 1, 2, 3}},
		{"edges are not followed backward", 4, [][2]int{{0, 1}, {1, 2}, {2, 3}}, false, 2, []int{2, 3}},
		{"undirected path from the middle", 4, [][2]int{{0, 1}, {1, 2}, {2, 3}}, true, 2, []int{2, 1, 0, 3}},
		{"deep before wide", 5, [][2]int{{0, 1}, {0, 2}, {1, 3}, {2, 4}}, false, 0, []int{0, 1, 3, 2, 4}},
		{"reached first through an earlier branch", 4, [][2]int{{0, 1}, {0, 2}, {1, 2}, {2, 3}}, false, 0, []int{0, 1, 2, 3}},
		{"undirected star from a leaf", 4, [][2]int{{0, 1}, {0, 2}, {0, 3}}, true, 2, []int{2, 0, 1, 3}},
		{"cycle", 3, [][2]int{{0, 1}, {1, 2}, {2, 0}}, false, 1, []int{1, 2, 0}},
		{"self loops", 2, [][2]int{{0, 0}, {0, 1}, {1, 1}}, false, 0, []int{0, 1}},
		{"two components", 5, [][2]int{{0, 1}, {2, 3}, {3, 4}}, true, 3, []int{3, 2, 4}},
		{"complete", 4, completeEdges(4), false, 2, []int{2, 0, 1, 3}},
	}
	for _, k := range graphImpls {
		for _, tt := range tests {
			t.Run(k.name+"/"+tt.name, func(t *testing.T) {
				g := sortedCase(tt.n, tt.edges, tt.undirected).build(k.new)
				seq := DFS(g, tt.start)
				for walk := range 2 { // a sequence can be walked again
					if got := walkDFS(seq, 0); !slices.Equal(got, tt.want) {
						t.Errorf("walk %d of DFS(%d) = %v, want %v", walk, tt.start, got, tt.want)
					}
				}
			})
		}
	}
}

func TestTopologicalSort(t *testing.T) {
	tests := []struct {
		name       string
		n          int
		edges      [][2]int
		undirected bool
		want       []int // nil for a cycle
	}{
		{"no vertices", 0, nil, false, []int{}},
		{"no edges", 3, nil, false, []int{0, 1, 2}},
		{"chain against vertex order", 3, [][2]int{{2, 1}, {1, 0}}, false, []int{2, 1, 0}},
		{"diamond", 4, [][2]int{{0, 1}, {0, 2}, {1, 3}, {2, 3}}, false, []int{0, 1, 2, 3}},
		{"first in, first out", 5, [][2]int{{1, 0}, {3, 0}, {3, 2}, {4, 2}}, false, []int{1, 3, 4, 0, 2}},
		{"isolated vertices", 5, [][2]int{{3, 1}}, false, []int{0, 2, 3, 4, 1}},
		{"two chains", 6, [][2]int{{0, 1}, {1, 2}, {3, 4}, {4, 5}}, false, []int{0, 3, 1, 4, 2, 5}},
		{"shortcut", 3, [][2]int{{0, 1}, {0, 2}, {1, 2}}, false, []int{0, 1, 2}},
		{"cycle", 3, [][2]int{{0, 1}, {1, 2}, {2, 0}}, false, nil},
		{"two-vertex cycle", 2, [][2]int{{0, 1}, {1, 0}}, false, nil},
		{"self loop", 2, [][2]int{{0, 1}, {1, 1}}, false, nil},
		{"cycle after a source", 4, [][2]int{{0, 1}, {1, 2}, {2, 1}, {2, 3}}, false, nil},
		{"cycle beside a chain", 5, [][2]int{{0, 1}, {2, 3}, {3, 4}, {4, 2}}, false, nil},
		{"undirected edge", 2, [][2]int{{0, 1}}, true, nil},
		{"complete", 3, completeEdges(3), false, nil},
	}
	for _, k := range graphImpls {
		for _, tt := range tests {
			t.Run(k.name+"/"+tt.name, func(t *testing.T) {
				c := sortedCase(tt.n, tt.edges, tt.undirected)
				got, ok := TopologicalSort(c.build(k.new))
				if !slices.Equal(got, tt.want) || ok != (tt.want != nil) || (got == nil) != (tt.want == nil) {
					t.Fatalf("TopologicalSort() = %v, %t, want %v, %t", got, ok, tt.want, tt.want != nil)
				}
				if ok {
					checkTopologicalOrder(t, got, c.adjacency(false))
				}
			})
		}
	}
}

// completeEdges returns every edge between two distinct vertices of n, both
// ways.
func completeEdges(n int) [][2]int {
	var edges [][2]int
	for from := range n {
		for to := range n {
			if from != to {
				edges = append(edges, [2]int{from, to})
			}
		}
	}
	return edges
}

func TestTraversalNeighborsOrder(t *testing.T) {
	// Edges added out of vertex order: an AdjacencyListGraph follows them in
	// that order, an AdjacencyMatrixGraph in ascending order.
	//
	//	0 -> 3 -> 5
	//	0 -> 1 -> 4
	//	0 -> 2
	c := traversalCase{n: 6, edges: [][2]int{{0, 3}, {0, 1}, {0, 2}, {3, 5}, {1, 4}}}
	want := map[string]struct {
		bfs      []reached
		dfs, top []int
	}{
		"AdjacencyListGraph": {
			[]reached{{0, 0}, {3, 1}, {1, 1}, {2, 1}, {5, 2}, {4, 2}},
			[]int{0, 3, 5, 1, 4, 2},
			[]int{0, 3, 1, 2, 5, 4},
		},
		"AdjacencyMatrixGraph": {
			[]reached{{0, 0}, {1, 1}, {2, 1}, {3, 1}, {4, 2}, {5, 2}},
			[]int{0, 1, 4, 2, 3, 5},
			[]int{0, 1, 2, 3, 4, 5},
		},
	}
	for _, k := range graphImpls {
		t.Run(k.name, func(t *testing.T) {
			g, w := c.build(k.new), want[k.name]
			if got := walkBFS(BFS(g, 0), 0); !slices.Equal(got, w.bfs) {
				t.Errorf("BFS(0) = %v, want %v", got, w.bfs)
			}
			if got := walkDFS(DFS(g, 0), 0); !slices.Equal(got, w.dfs) {
				t.Errorf("DFS(0) = %v, want %v", got, w.dfs)
			}
			if got, ok := TopologicalSort(g); !ok || !slices.Equal(got, w.top) {
				t.Errorf("TopologicalSort() = %v, %t, want %v, true", got, ok, w.top)
			}
		})
	}
}

// countingGraph is a Graph that counts the neighbors its Neighbors walks
// yield, to measure how much of the graph a traversal reads.
type countingGraph struct {
	Graph[int]
	read int
}

func (g *countingGraph) Neighbors(v int) iter.Seq2[int, int] {
	seq := g.Graph.Neighbors(v)
	return func(yield func(int, int) bool) {
		for to, w := range seq {
			g.read++
			if !yield(to, w) {
				return
			}
		}
	}
}

func TestTraversalEarlyBreak(t *testing.T) {
	const n = 4
	for _, k := range graphImpls {
		t.Run(k.name, func(t *testing.T) {
			g := &countingGraph{Graph: sortedCase(n, completeEdges(n), false).build(k.new)}
			fullBFS, fullDFS := walkBFS(BFS(g, 0), 0), walkDFS(DFS(g, 0), 0)
			if g.read != 2*n*(n-1) {
				t.Fatalf("full walks of BFS and DFS read %d edges, want each of the %d edges twice", g.read, n*(n-1))
			}
			for limit := 1; limit <= n; limit++ {
				g.read = 0
				if got := walkBFS(BFS(g, 0), limit); !slices.Equal(got, fullBFS[:limit]) {
					t.Errorf("BFS(0) stopped after %d = %v, want %v", limit, got, fullBFS[:limit])
				}
				// BFS yields a vertex as soon as it reads the edge to it: here
				// the edges leaving 0, one per vertex after 0.
				if want := limit - 1; g.read != want {
					t.Errorf("BFS(0) stopped after %d read %d edges, want %d", limit, g.read, want)
				}
				g.read = 0
				if got := walkDFS(DFS(g, 0), limit); !slices.Equal(got, fullDFS[:limit]) {
					t.Errorf("DFS(0) stopped after %d = %v, want %v", limit, got, fullDFS[:limit])
				}
				// DFS reads every edge leaving a vertex once the loop body has
				// run for it, so not those of the last vertex yielded.
				if want := (limit - 1) * (n - 1); g.read != want {
					t.Errorf("DFS(0) stopped after %d read %d edges, want %d", limit, g.read, want)
				}
			}
		})
	}
}

func TestTraversalOutOfRange(t *testing.T) {
	for _, k := range graphImpls {
		t.Run(k.name, func(t *testing.T) {
			for _, n := range []int{0, 1, 3} {
				g := k.new(n)
				for _, bad := range []int{-1, n, n + 1} {
					mustPanic(t, fmt.Sprintf("n=%d: BFS(%d)", n, bad), outOfRange, func() { BFS(g, bad) })
					mustPanic(t, fmt.Sprintf("n=%d: DFS(%d)", n, bad), outOfRange, func() { DFS(g, bad) })
				}
			}

			// A walk checks start again when it starts, and sees the graph
			// as it is then.
			g := k.new(3)
			g.AddEdge(2, 0, 1)
			bfs, dfs := BFS(g, 2), DFS(g, 2)
			g.Clear()
			mustPanic(t, "walk of BFS(2) after Clear", outOfRange, func() { walkBFS(bfs, 0) })
			mustPanic(t, "walk of DFS(2) after Clear", outOfRange, func() { walkDFS(dfs, 0) })
			for range 3 {
				g.AddVertex()
			}
			g.AddEdge(2, 1, 1)
			if got, want := walkBFS(bfs, 0), []reached{{2, 0}, {1, 1}}; !slices.Equal(got, want) {
				t.Errorf("walk of BFS(2) after Clear and AddVertex = %v, want %v", got, want)
			}
			if got, want := walkDFS(dfs, 0), []int{2, 1}; !slices.Equal(got, want) {
				t.Errorf("walk of DFS(2) after Clear and AddVertex = %v, want %v", got, want)
			}
		})
	}
}

func TestTraversalRandom(t *testing.T) {
	rng := rand.New(rand.NewPCG(3, 4))
	for range 1 << 10 {
		data := make([]byte, 4+rng.IntN(2*maxTraversalEdges+1))
		for i := range data {
			data[i] = byte(rng.Uint32())
		}
		c := decodeTraversal(data)
		checkBFS(t, c)
		checkDFS(t, c)
		checkTopologicalSort(t, c)
	}
}
