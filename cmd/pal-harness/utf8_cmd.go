package main

import (
	"errors"
	"fmt"
	"io"

	"github.com/althenlimzixuan/pal-harness/utf8check"
)

// runUTF8 lists the tracked text files that are not UTF-8, and the scripts with a literal
// non-ASCII range: 0 clean, 1 found, 2 otherwise.
func runUTF8(dir string, stdout, stderr io.Writer) int {
	found, err := utf8check.Check(dir)
	if errors.Is(err, utf8check.ErrNotRepo) {
		return fail(stderr, "%s: not a git repository", dir)
	}
	if err != nil {
		return fail(stderr, "%v", err)
	}
	ranges := 0
	for _, f := range found {
		fmt.Fprintln(stdout, f)
		if f.Reason == utf8check.ReasonRange {
			ranges++
		}
	}
	if n := len(found) - ranges; n > 0 {
		fmt.Fprintf(stdout, "%d file(s) are not UTF-8: save them as UTF-8\n", n)
	}
	if ranges > 0 {
		fmt.Fprintf(stdout, "%d script(s) hold a literal non-ASCII range: build it from code points"+
			" (String.fromCodePoint(0x1F300), chr(0x1F300), rune(0x1F300))\n", ranges)
	}
	if len(found) > 0 {
		return 1
	}
	fmt.Fprintln(stdout, "every tracked text file is UTF-8, with no literal non-ASCII range in a script")
	return 0
}
