// Package textbuffer defines TextBuffer, text you can edit at any byte
// position like an editor's buffer, and three ways to store it: GapBuffer (one
// array with a movable gap at the cursor), PieceTable (pieces of a read-only
// original and an append-only add buffer) and Rope (a balanced tree of short
// strings).
package textbuffer
