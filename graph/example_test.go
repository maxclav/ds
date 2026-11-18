package graph

import (
	"fmt"
	"slices"
)

func ExampleNewAdjacencyListGraph() {
	// An undirected triangle: each edge is added in both directions.
	g := NewAdjacencyListGraph[int](3)
	for _, e := range [][3]int{{0, 1, 4}, {1, 2, 5}, {2, 0, 6}} {
		g.AddEdge(e[0], e[1], e[2])
		g.AddEdge(e[1], e[0], e[2])
	}
	fmt.Println(g.Len(), g.EdgeCount())
	fmt.Println(g)
	// Output:
	// 3 6
	// map[0:map[1:4 2:6] 1:map[0:4 2:5] 2:map[1:5 0:6]]
}

func ExampleAdjacencyListGraph() {
	// The zero value is an empty graph ready to use.
	var g AdjacencyListGraph[string]
	paris, lyon := g.AddVertex(), g.AddVertex()
	g.AddEdge(paris, lyon, "A6")
	fmt.Println(g.HasEdge(paris, lyon), g.HasEdge(lyon, paris))
	fmt.Println(&g)
	// Output:
	// true false
	// map[0:map[1:A6] 1:map[]]
}

func ExampleAdjacencyListGraph_Neighbors() {
	g := NewAdjacencyListGraph[int](4)
	g.AddEdge(0, 3, 30)
	g.AddEdge(0, 1, 10)
	g.AddEdge(0, 2, 20)
	g.AddEdge(0, 3, 35) // replacing a weight keeps the edge's place
	for to, w := range g.Neighbors(0) {
		fmt.Println(to, w)
	}
	// Output:
	// 3 35
	// 1 10
	// 2 20
}

func ExampleAdjacencyListGraph_RemoveEdge() {
	g := NewAdjacencyListGraph[int](2)
	g.AddEdge(0, 1, 7)
	fmt.Println(g.RemoveEdge(0, 1), g.RemoveEdge(0, 1), g.EdgeCount())
	// Output: true false 0
}

func ExampleNewAdjacencyMatrixGraph() {
	g := NewAdjacencyMatrixGraph[float64](3)
	g.AddEdge(0, 1, 0.5)
	g.AddEdge(1, 1, 1.5) // a self loop
	g.AddEdge(2, 0, 2)
	fmt.Println(g.Len(), g.EdgeCount())
	fmt.Println(g)
	// Output:
	// 3 3
	// map[0:map[1:0.5] 1:map[1:1.5] 2:map[0:2]]
}

func ExampleAdjacencyMatrixGraph_Neighbors() {
	g := NewAdjacencyMatrixGraph[int](4)
	g.AddEdge(0, 3, 30)
	g.AddEdge(0, 1, 10)
	g.AddEdge(0, 2, 20)
	for to, w := range g.Neighbors(0) { // ascending vertex order
		fmt.Println(to, w)
	}
	// Output:
	// 1 10
	// 2 20
	// 3 30
}

func ExampleAdjacencyMatrixGraph_AddVertex() {
	var g AdjacencyMatrixGraph[int]
	a, b := g.AddVertex(), g.AddVertex()
	g.AddEdge(a, b, 1)
	c := g.AddVertex() // the matrix grows, the edge stays
	g.AddEdge(c, a, 2)
	fmt.Println(c, &g)
	// Output: 2 map[0:map[1:1] 1:map[] 2:map[0:2]]
}

// shortestPath returns the vertices of a path from source to target with the
// fewest edges, or nil when target can't be reached. Breadth-first search
// visits the vertices in order of distance from source, so the first time it
// reaches a vertex it has found a shortest way there. It runs in O(V + E) on
// an AdjacencyListGraph and O(V²) on an AdjacencyMatrixGraph.
func shortestPath[W any](g Graph[W], source, target int) []int {
	parent := make([]int, g.Len()) // parent[v] is the vertex v was reached from
	for v := range parent {
		parent[v] = -1
	}
	parent[source] = source
	queue := []int{source}
	for len(queue) > 0 && parent[target] == -1 {
		v := queue[0]
		queue = queue[1:]
		for to := range g.Neighbors(v) {
			if parent[to] == -1 {
				parent[to] = v
				queue = append(queue, to)
			}
		}
	}
	if parent[target] == -1 {
		return nil
	}
	path := []int{target}
	for v := target; v != source; v = parent[v] {
		path = append(path, parent[v])
	}
	slices.Reverse(path)
	return path
}

func Example_breadthFirstSearch() {
	//  0 -- 1 -- 2
	//  |         |
	//  3 -- 4 -- 5    6
	g := NewAdjacencyListGraph[struct{}](7)
	for _, e := range [][2]int{{0, 1}, {1, 2}, {0, 3}, {3, 4}, {4, 5}, {2, 5}} {
		g.AddEdge(e[0], e[1], struct{}{})
		g.AddEdge(e[1], e[0], struct{}{})
	}
	fmt.Println(shortestPath(g, 0, 5))
	fmt.Println(shortestPath(g, 4, 1))
	fmt.Println(shortestPath(g, 0, 6))
	// Output:
	// [0 1 2 5]
	// [4 3 0 1]
	// []
}

// dijkstra returns the length of the shortest path from source to every
// vertex, or -1 for a vertex it can't reach. Weights must not be negative.
// Each round finishes the closest vertex not finished yet, whose distance can
// no longer improve, and relaxes its edges. This version finds that vertex by
// scanning them all, in O(V²) overall; a binary heap of vertices (see
// container/heap) brings it down to O((V + E) log V) on sparse graphs.
func dijkstra(g Graph[int], source int) []int {
	dist := make([]int, g.Len())
	for v := range dist {
		dist[v] = -1
	}
	dist[source] = 0
	done := make([]bool, g.Len())
	for {
		u := -1
		for v, d := range dist {
			if !done[v] && d >= 0 && (u == -1 || d < dist[u]) {
				u = v
			}
		}
		if u == -1 {
			return dist
		}
		done[u] = true
		for v, w := range g.Neighbors(u) {
			if d := dist[u] + w; dist[v] == -1 || d < dist[v] {
				dist[v] = d
			}
		}
	}
}

func Example_dijkstra() {
	// The same directed road map in both implementations.
	for _, g := range []Graph[int]{NewAdjacencyListGraph[int](6), NewAdjacencyMatrixGraph[int](6)} {
		g.AddEdge(0, 1, 7)
		g.AddEdge(0, 2, 9)
		g.AddEdge(0, 5, 14)
		g.AddEdge(1, 2, 10)
		g.AddEdge(1, 3, 15)
		g.AddEdge(2, 3, 11)
		g.AddEdge(2, 5, 2)
		g.AddEdge(5, 4, 9)
		g.AddEdge(3, 4, 6)
		fmt.Println(dijkstra(g, 0), dijkstra(g, 3))
	}
	// Output:
	// [0 7 9 20 20 11] [-1 -1 -1 0 6 -1]
	// [0 7 9 20 20 11] [-1 -1 -1 0 6 -1]
}

func ExampleBFS() {
	// The fewest edges between two vertices of an undirected graph:
	//
	//  0 -- 1 -- 2
	//  |         |
	//  3 -- 4 -- 5    6
	g := NewAdjacencyListGraph[struct{}](7)
	for _, e := range [][2]int{{0, 1}, {1, 2}, {0, 3}, {3, 4}, {4, 5}, {2, 5}} {
		g.AddEdge(e[0], e[1], struct{}{})
		g.AddEdge(e[1], e[0], struct{}{})
	}
	pathLength := func(source, target int) int {
		// BFS yields the vertices in order of distance, so the first time
		// it yields target is the shortest way there.
		for v, dist := range BFS(g, source) {
			if v == target {
				return dist // breaking here ends the search
			}
		}
		return -1 // target can't be reached
	}
	fmt.Println(pathLength(0, 5), pathLength(4, 1), pathLength(6, 6), pathLength(0, 6))

	var walk [][2]int // vertex, distance
	for v, dist := range BFS(g, 0) {
		walk = append(walk, [2]int{v, dist})
	}
	fmt.Println(walk)
	// Output:
	// 3 3 0 -1
	// [[0 0] [1 1] [3 1] [2 2] [4 2] [5 3]]
}

func ExampleDFS() {
	// DFS goes as deep as it can along the first edge before it tries the
	// next; BFS reaches every vertex one edge away first.
	//
	//  0 -> 1 -> 3
	//  |
	//  v
	//  2 -> 4
	g := NewAdjacencyMatrixGraph[int](5)
	for _, e := range [][2]int{{0, 1}, {0, 2}, {1, 3}, {2, 4}} {
		g.AddEdge(e[0], e[1], 1)
	}
	fmt.Println(slices.Collect(DFS(g, 0)))
	var bfs []int
	for v := range BFS(g, 0) {
		bfs = append(bfs, v)
	}
	fmt.Println(bfs)
	// Output:
	// [0 1 3 2 4]
	// [0 1 2 3 4]
}

func ExampleTopologicalSort() {
	// Course Schedule (LeetCode 207 and 210): take numCourses courses, where
	// each pair [a, b] means course b must come before course a. An edge
	// b -> a says so, and a topological order is a valid schedule; there is
	// none when some courses depend on each other in a cycle.
	schedule := func(numCourses int, prerequisites [][2]int) ([]int, bool) {
		g := NewAdjacencyListGraph[struct{}](numCourses)
		for _, p := range prerequisites {
			g.AddEdge(p[1], p[0], struct{}{})
		}
		return TopologicalSort(g)
	}
	fmt.Println(schedule(4, [][2]int{{1, 0}, {2, 0}, {3, 1}, {3, 2}}))
	fmt.Println(schedule(3, [][2]int{{1, 0}, {2, 1}, {0, 2}}))
	// Output:
	// [0 1 2 3] true
	// [] false
}
