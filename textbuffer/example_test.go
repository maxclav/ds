package textbuffer

import (
	"fmt"
	"strings"
)

func ExampleNewGapBuffer() {
	g := NewGapBuffer("hello world")
	g.Insert(5, ",")
	fmt.Println(g, g.Len())
	// Output: hello, world 12
}

func ExampleGapBuffer_Delete() {
	g := NewGapBuffer("hello, world")
	g.Delete(5, 7)
	fmt.Println(g)
	// Output: hello
}

// textEditor solves LeetCode 2296 "Design a Text Editor" with a GapBuffer:
// every edit happens at the cursor, so the gap never moves far.
type textEditor struct {
	text   GapBuffer
	cursor int
}

func (e *textEditor) addText(s string) {
	e.text.Insert(e.cursor, s)
	e.cursor += len(s)
}

func (e *textEditor) deleteText(k int) int {
	k = min(k, e.cursor)
	e.cursor -= k
	e.text.Delete(e.cursor, k)
	return k
}

func (e *textEditor) cursorLeft(k int) string {
	e.cursor = max(e.cursor-k, 0)
	return e.text.Slice(max(e.cursor-10, 0), e.cursor)
}

func (e *textEditor) cursorRight(k int) string {
	e.cursor = min(e.cursor+k, e.text.Len())
	return e.text.Slice(max(e.cursor-10, 0), e.cursor)
}

func ExampleGapBuffer_textEditor() {
	var e textEditor
	e.addText("leetcode")
	fmt.Println(e.deleteText(4))
	e.addText("practice")
	fmt.Println(e.cursorRight(3))
	fmt.Println(e.cursorLeft(8))
	fmt.Println(e.deleteText(10))
	fmt.Printf("%q\n", e.cursorLeft(2))
	fmt.Println(e.cursorRight(6))
	// Output:
	// 4
	// etpractice
	// leet
	// 4
	// ""
	// practi
}

func ExampleNewPieceTable() {
	p := NewPieceTable("the original text")
	p.Insert(4, "edited ")
	fmt.Println(p)
	p.Delete(11, 9)
	fmt.Println(p)
	// Output:
	// the edited original text
	// the edited text
}

func ExamplePieceTable_Slice() {
	p := NewPieceTable("hello world")
	p.Insert(5, ",")
	fmt.Println(p.Slice(3, 8))
	// Output: lo, w
}

func ExampleNewRope() {
	r := NewRope(strings.Repeat("ab", 100))
	r.Insert(100, "MIDDLE")
	fmt.Println(r.Len())
	fmt.Println(r.Slice(96, 110))
	// Output:
	// 206
	// ababMIDDLEabab
}

func ExampleRope_Delete() {
	r := NewRope("hello, world")
	r.Delete(0, 7)
	fmt.Println(r)
	// Output: world
}
