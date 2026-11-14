// Package quadtree implements Quadtree, a point-region (PR) quadtree: a tree
// that recursively cuts a fixed 2D bounding box into four quadrants so that
// point lookups, box range queries and nearest-neighbor queries do not scan
// every point. Point is its 2D point and Number the coordinate constraint it
// accepts.
package quadtree
