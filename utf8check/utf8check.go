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

// binaryExts are extensions that always mean a binary file, whatever bytes it
// starts with (a PDF's first lines are often plain text).
var binaryExts = map[string]bool{}

func init() {
	for _, e := range strings.Fields(`.pdf .png .jpg .jpeg .gif .webp .bmp .ico .icns .tif .tiff
		.avif .heic .psd .zip .gz .tgz .bz2 .xz .7z .rar .tar .jar .war .apk .aab .ipa .keystore .jks
		.p12 .pfx .der .woff .woff2 .ttf .otf .eot .mp3 .mp4 .m4a .wav .ogg .webm .mov .avi .flac .exe
		.dll .so .dylib .a .lib .o .obj .wasm .class .pyc .db .sqlite .sqlite3 .xls .xlsx .doc .docx
		.ppt .pptx .bin`) {
		binaryExts[e] = true
	}
}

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
// are not valid UTF-8, in git's order. Binary files (a NUL anywhere, a binary
// extension, or .gitattributes binary or -text), symlinks, submodules and
// tracked files missing from disk are skipped.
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
	var paths []string
	for _, p := range strings.Split(string(out), "\x00") {
		if p != "" {
			paths = append(paths, p)
		}
	}
	notText, err := binaryByAttr(dir, paths)
	if err != nil {
		return nil, err
	}
	var found []Finding
	for _, p := range paths {
		if notText[p] || binaryExts[strings.ToLower(path.Ext(p))] {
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
		if bytes.IndexByte(b, 0) >= 0 {
			continue // a NUL anywhere: binary
		}
		if line, bad := firstBadLine(b); bad {
			found = append(found, Finding{Path: p, Line: line})
		} else if line, bad := firstRangeLine(p, b); bad {
			found = append(found, Finding{Path: p, Line: line, Reason: ReasonRange})
		}
	}
	return found, nil
}

// binaryByAttr returns the paths .gitattributes marks binary or -text (the
// binary macro unsets text), read for all paths at once with git check-attr.
func binaryByAttr(dir string, paths []string) (map[string]bool, error) {
	marked := map[string]bool{}
	if len(paths) == 0 {
		return marked, nil
	}
	cmd := exec.Command("git", "-C", dir, "check-attr", "-z", "--stdin", "text")
	cmd.Stdin = strings.NewReader(strings.Join(paths, "\x00") + "\x00")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git check-attr: %v: %s", err, strings.TrimSpace(stderr.String()))
	}
	// With -z each path gives three fields: <path> NUL <attribute> NUL <value> NUL.
	f := strings.Split(string(out), "\x00")
	for i := 0; i+2 < len(f); i += 3 {
		if f[i+2] == "unset" {
			marked[f[i]] = true
		}
	}
	return marked, nil
}

// firstBadLine reports the 1-based line of the first invalid UTF-8 byte.
func firstBadLine(b []byte) (int, bool) {
	if utf8.Valid(b) {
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
// in a script file (by extension); other files are never bad. Check has
// already skipped binary files.
func firstRangeLine(p string, b []byte) (int, bool) {
	if !scriptExts[strings.ToLower(path.Ext(p))] {
		return 0, false
	}
	for i, l := range strings.Split(string(b), "\n") {
		if literalRange.MatchString(l) {
			return i + 1, true
		}
	}
	return 0, false
}
