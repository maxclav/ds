// Package graph provides the Graph abstract data type, numbered vertices
// joined by weighted directed edges, and two implementations of it:
// AdjacencyListGraph, which suits sparse graphs, and AdjacencyMatrixGraph,
// which suits dense ones. BFS, DFS and TopologicalSort work on any Graph:
// the first two walk the vertices reachable from one, breadth first with
// their distances or depth first, and the last orders a directed acyclic
// graph.
package graph
