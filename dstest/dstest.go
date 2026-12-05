package dstest

import (
	"fmt"
	"iter"
	"strings"
)

// The optional methods a contract checks when the value under test has them.
type (
	clearer  interface{ Clear() }
	iterable interface{ All() iter.Seq[int] }
)

// historySize is how many of the latest operations an error lists.
const historySize = 8

// checker records the operations a contract runs and the first result that
// differs from the model. Every contract sends all of its checks through
// expect, so the first mismatch is the one reported.
type checker struct {
	name    string   // the case being run, such as "LIFO order"
	step    int      // operations run so far in this case
	history []string // the latest operations, oldest first
	err     error    // the first mismatch, nil while everything matches
}

// did records call, such as "Push(3)", as the latest operation.
func (c *checker) did(call string) {
	c.step++
	c.history = append(c.history, call)
	if len(c.history) > historySize {
		c.history = c.history[1:]
	}
}

// expect records a failure unless got equals want, keeping only the first
// one. what names the check, such as "Pop()".
func (c *checker) expect(what, got, want string) {
	if c.err == nil && got != want {
		c.err = fmt.Errorf("%s, step %d: %s = %s, want %s (last operations: %s)",
			c.name, c.step, what, got, want, strings.Join(c.history, ", "))
	}
}

// pair formats the two results of a call such as Pop: (3, true).
func pair(v int, ok bool) string {
	return fmt.Sprintf("(%d, %t)", v, ok)
}
