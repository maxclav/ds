// Package rtree implements RTree, a 2D R-tree (Guttman 1984) with quadratic
// split: a balanced tree of bounding rectangles that answers "which entries
// intersect this window?" without scanning every entry. Rect is its
// axis-aligned rectangle, generic over any Number type.
package rtree
