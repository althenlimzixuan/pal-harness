// Package utf8check finds text files tracked by git that are not valid UTF-8,
// such as a Windows-1252 quote pasted into a Markdown file, and script files
// with a character-class range written as two literal non-ASCII characters.
package utf8check

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"
)

// ErrNotRepo is returned when the folder is not inside a git work tree.
var ErrNotRepo = errors.New("not a git repository")

// binarySniff is how many leading bytes are searched for a NUL, as git does
// to tell a binary file from a text file.
const binarySniff = 8000

// Finding is one tracked text file that is not UTF-8, or a script with a
// literal non-ASCII range, with the first bad line.
type Finding struct {
	Path   string // slash-separated, relative to the repo folder, as git lists it
	Line   int
	Reason string // empty: not UTF-8; else ReasonRange
}

// ReasonRange marks a script line whose character-class range has two literal
// non-ASCII ends, such as an emoji range. The Write and Edit tools turn escape
// sequences into the literal characters, so such ranges are built from code points.
const ReasonRange = "non-ASCII range: build it from code points"

func (f Finding) String() string {
	r := f.Reason
	if r == "" {
		r = "not UTF-8"
	}
	return fmt.Sprintf("%s:%d: %s", f.Path, f.Line, r)
}

// scriptExts are the files whose ranges are checked.
var scriptExts = map[string]bool{".js": true, ".ts": true, ".tsx": true, ".mjs": true, ".cjs": true,
	".py": true, ".sh": true, ".ps1": true, ".go": true}

// literalRange is a [...] class holding a range from one non-ASCII character to another.
var literalRange = regexp.MustCompile(`\[[^\]\n]*[^\x00-\x7F]-[^\x00-\x7F][^\]\n]*\]`)

// Check reads every file git tracks under dir and returns the text files that
// are not valid UTF-8, in git's order. Binary files (a NUL in the first 8000
// bytes), symlinks, submodules and tracked files missing from disk are skipped.
func Check(dir string) ([]Finding, error) {
	cmd := exec.Command("git", "-C", dir, "ls-files", "-z")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		if strings.Contains(stderr.String(), "not a git repository") {
			return nil, ErrNotRepo
		}
		return nil, fmt.Errorf("git ls-files: %v: %s", err, strings.TrimSpace(stderr.String()))
	}
	var found []Finding
	for _, p := range strings.Split(string(out), "\x00") {
		if p == "" {
			continue
		}
		full := filepath.Join(dir, filepath.FromSlash(p))
		info, err := os.Lstat(full)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if !info.Mode().IsRegular() {
			continue
		}
		b, err := os.ReadFile(full)
		if err != nil {
			return nil, err
		}
		if line, bad := firstBadLine(b); bad {
			found = append(found, Finding{Path: p, Line: line})
		} else if line, bad := firstRangeLine(p, b); bad {
			found = append(found, Finding{Path: p, Line: line, Reason: ReasonRange})
		}
	}
	return found, nil
}

// firstBadLine reports the 1-based line of the first invalid UTF-8 byte; a
// binary file is never bad.
func firstBadLine(b []byte) (int, bool) {
	if bytes.IndexByte(b[:min(len(b), binarySniff)], 0) >= 0 || utf8.Valid(b) {
		return 0, false
	}
	line := 1
	for i := 0; i < len(b); {
		r, size := utf8.DecodeRune(b[i:])
		if r == utf8.RuneError && size == 1 {
			return line, true
		}
		if r == '\n' {
			line++
		}
		i += size
	}
	return line, true
}

// firstRangeLine reports the 1-based line of the first literal non-ASCII range
// in a script file (by extension); other files, and binary ones, are never bad.
func firstRangeLine(p string, b []byte) (int, bool) {
	if !scriptExts[strings.ToLower(path.Ext(p))] || bytes.IndexByte(b[:min(len(b), binarySniff)], 0) >= 0 {
		return 0, false
	}
	for i, l := range strings.Split(string(b), "\n") {
		if literalRange.MatchString(l) {
			return i + 1, true
		}
	}
	return 0, false
}
