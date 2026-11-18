package graph

import (
	"iter"
	"slices"
)

// BFS returns an iterator over the vertices that can be reached from start,
// each with its distance from start: the fewest edges on a path to it. They
// come in breadth-first order: start at distance 0, then every vertex at
// distance 1, then every vertex at distance 2, and so on. A vertex is reached
// from the first vertex yielded before it that has an edge to it; the vertices
// reached from an earlier vertex come first, and those reached from the same
// vertex come in the order its Neighbors yields them. Edge weights are
// ignored.
//
// Each vertex is yielded as soon as the walk reads the first edge to it, so
// breaking out of the loop stops the search at once: to find one vertex, break
// when it comes. It panics when start is not a vertex, both when it is called
// and when a walk starts (Clear may have removed start since). A full walk
// runs in O(V + E) on an AdjacencyListGraph and in O(V²) on an
// AdjacencyMatrixGraph, whose Neighbors scans a whole row, and uses O(V) extra
// space. The graph must not change during the walk.
func BFS[W any](g Graph[W], start int) iter.Seq2[int, int] {
	checkVertex(g, start)
	return func(yield func(int, int) bool) {
		checkVertex(g, start)
		if !yield(start, 0) {
			return
		}
		reached := make([]bool, g.Len())
		reached[start] = true
		// queue holds every vertex reached so far, in the order reached; the
		// edges leaving queue[head:] are still to be read. The vertices at
		// distance dist end before queue[end], and those from queue[end] on
		// are one edge further.
		queue := []int{start}
		for head, dist, end := 0, 0, 1; head < len(queue); head++ {
			if head == end {
				dist, end = dist+1, len(queue)
			}
			for to := range g.Neighbors(queue[head]) {
				if reached[to] {
					continue
				}
				reached[to] = true
				queue = append(queue, to)
				if !yield(to, dist+1) {
					return
				}
			}
		}
	}
}

// DFS returns an iterator over the vertices that can be reached from start,
// in depth-first preorder: each vertex comes before the vertices first
// reached through it. From each vertex the walk follows the edges in the order
// Neighbors yields them, and goes as deep as it can along one before it tries
// the next, skipping the vertices already yielded. That is the order of the
// recursive search
//
//	visit(v): yield v, then for each w in Neighbors(v), visit(w) unless w was yielded
//
// so the edges are followed in the order they were added on an
// AdjacencyListGraph and in ascending vertex order on an AdjacencyMatrixGraph.
// Edge weights are ignored.
//
// DFS keeps its own stack instead of recursing, so a long path costs heap
// memory, not goroutine stack. Once the loop body has run for a vertex, DFS
// reads its edges and pushes every neighbor not yet yielded, in reverse, so
// that the first one is popped next. A vertex pushed more than once is yielded
// when first popped and skipped after. The edges of a vertex are read once, so
// each edge pushes at most one vertex and the stack holds at most E + 1.
//
// Breaking out of the loop stops the walk at once. It panics when start is not
// a vertex, both when it is called and when a walk starts (Clear may have
// removed start since). A full walk runs in O(V + E) on an AdjacencyListGraph
// and in O(V²) on an AdjacencyMatrixGraph, whose Neighbors scans a whole row,
// and uses O(V + E) extra space in the worst case, most of it for the stack.
// The graph must not change during the walk.
func DFS[W any](g Graph[W], start int) iter.Seq[int] {
	checkVertex(g, start)
	return func(yield func(int) bool) {
		checkVertex(g, start)
		visited := make([]bool, g.Len())
		stack := []int{start}
		for len(stack) > 0 {
			v := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if visited[v] {
				continue // already yielded, from a later push
			}
			visited[v] = true
			if !yield(v) {
				return
			}
			top := len(stack)
			for to := range g.Neighbors(v) {
				if !visited[to] {
					stack = append(stack, to)
				}
			}
			slices.Reverse(stack[top:]) // the first neighbor is popped next
		}
	}
}

// TopologicalSort returns every vertex in an order where each edge leads from
// a vertex to a later one, and true; or nil and false when the graph has a
// cycle (a self loop is one), so that no such order exists. An undirected
// graph, whose edges go both ways, has one as soon as it has an edge. Edge
// weights are ignored.
//
// It uses Kahn's algorithm (A. B. Kahn, "Topological sorting of large
// networks", 1962): it counts the edges into each vertex, places the vertices
// with none, and for each vertex placed removes the edges leaving it, placing
// every vertex left with no edge in. So the order is fixed: first the vertices
// with no edge in, in ascending order, then each other vertex as soon as the
// last edge into it is removed, the edges being removed from the placed
// vertices in the order they were placed and, for one vertex, in the order
// Neighbors yields them.
//
// It runs in O(V + E) on an AdjacencyListGraph and in O(V²) on an
// AdjacencyMatrixGraph, whose Neighbors scans a whole row, and uses O(V) extra
// space besides the result.
func TopologicalSort[W any](g Graph[W]) ([]int, bool) {
	n := g.Len()
	in := make([]int, n) // in[v] counts the edges into v not removed yet
	for v := range n {
		for to := range g.Neighbors(v) {
			in[to]++
		}
	}
	// order doubles as the queue: the edges leaving order[head:] are still
	// to be removed.
	order := make([]int, 0, n)
	for v, edges := range in {
		if edges == 0 {
			order = append(order, v)
		}
	}
	for head := 0; head < len(order); head++ {
		for to := range g.Neighbors(order[head]) {
			in[to]--
			if in[to] == 0 {
				order = append(order, to)
			}
		}
	}
	if len(order) < n {
		return nil, false // the vertices left out are on a cycle or after one
	}
	return order, true
}

// checkVertex panics, as the methods of the implementations do, when v is not
// a vertex of g.
func checkVertex[W any](g Graph[W], v int) {
	if v < 0 || v >= g.Len() {
		panic("graph: vertex out of range")
	}
}
