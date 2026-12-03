package utf8check

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
)

// repo makes a git repo with the tracked files committed and the untracked files only written.
func repo(t *testing.T, tracked, untracked map[string][]byte) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not on PATH")
	}
	dir := t.TempDir()
	put := func(files map[string][]byte) {
		for p, b := range files {
			full := filepath.Join(dir, filepath.FromSlash(p))
			if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(full, b, 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	put(tracked)
	for _, args := range [][]string{{"init", "-q"}, {"add", "-A"}, {"commit", "-q", "--allow-empty", "-m", "c"}} {
		cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com",
			"-c", "commit.gpgsign=false", "-c", "core.autocrlf=false"}, args...)...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	put(untracked)
	return dir
}

func TestCheck(t *testing.T) {
	dir := repo(t, map[string][]byte{
		"ok.md":          []byte("plain\nUTF-8: café ✓\n"),
		"docs/cp1252.md": []byte("line one\nline two\nquote \x93here\x94\n"),
		"logo.png":       append([]byte("\x89PNG\r\n\x1a\n\x00\x00"), 0x93, 0xff),
		"bom.txt":        []byte("\xef\xbb\xbfwith a BOM\n"),
		"late-nul.txt":   append(append([]byte("x\n\xff\n"), bytes.Repeat([]byte("a"), 9000)...), 0),
	}, map[string][]byte{
		"untracked.md": []byte("\x93untracked\n"),
	})
	got, err := Check(dir)
	if err != nil {
		t.Fatal(err)
	}
	// pal-harness 1.20.0: a NUL anywhere makes a file binary, as late-nul.txt's does (design G).
	want := []Finding{{Path: "docs/cp1252.md", Line: 3}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Check = %+v, want %+v", got, want)
	}
}

// pal-harness 1.20.0: binary files are told like git does, by NUL, extension or attribute (design G).
func TestBinaryFiles(t *testing.T) {
	notUTF8 := []byte{'t', 'e', 'x', 't', '\n', 0x93, 'x', 0x94, '\n'}
	rng := "R='[" + string(rune(0x1F600)) + "-" + string(rune(0x1F64F)) + "]'\n"
	dir := repo(t, map[string][]byte{
		".gitattributes":      []byte("*.dat binary\nlegacy.txt -text\nscripts/*.sh binary\n"),
		"testdata/pages.pdf":  append([]byte("%PDF-1.4\n%"), 0xe2, 0xe3, 0xcf, 0xd3, '\n'),
		"assets/LOGO.PNG":     append([]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}, 0x93, 0xff),
		"fonts/a.woff2":       notUTF8,
		"blob.dat":            notUTF8,
		"legacy.txt":          notUTF8,
		"late.txt":            append(append(append([]byte{}, notUTF8...), bytes.Repeat([]byte("a"), 9000)...), 0),
		"scripts/range.sh":    []byte(rng),
		"docs/still-text.md":  notUTF8,
		"tools/still-text.go": append([]byte("package tools\n// "), 0x93, '\n'),
	}, nil)
	got, err := Check(dir)
	if err != nil {
		t.Fatal(err)
	}
	want := []Finding{{Path: "docs/still-text.md", Line: 2}, {Path: "tools/still-text.go", Line: 2}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Check = %+v, want %+v", got, want)
	}
}

func TestCheckClean(t *testing.T) {
	dir := repo(t, map[string][]byte{"a.go": []byte("package a\n")}, nil)
	got, err := Check(dir)
	if err != nil || len(got) != 0 {
		t.Fatalf("Check = %v, %v; want none", got, err)
	}
}

func TestCheckNotARepo(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not on PATH")
	}
	_, err := Check(t.TempDir())
	if !errors.Is(err, ErrNotRepo) {
		t.Fatalf("err = %v, want ErrNotRepo", err)
	}
}

func TestFindingString(t *testing.T) {
	if got := (Finding{Path: "a/b.md", Line: 7}).String(); got != "a/b.md:7: not UTF-8" {
		t.Errorf("String = %q", got)
	}
}

// pal-harness 1.13.0: a literal non-ASCII range in a script is found (design J). The emoji are
// built from code points here too, for the reason the rule gives.
func TestRanges(t *testing.T) {
	lit := "[" + string(rune(0x1F600)) + "-" + string(rune(0x1F64F)) + "]"
	dir := repo(t, map[string][]byte{
		"lint/ban.js":   []byte("const ok = 1\nconst bad = /" + lit + "/\n"),
		"tools/x.py":    []byte("import re\nR = re.compile(r'" + lit + "')\n"),
		"doc/notes.md":  []byte("a range " + lit + " in prose\n"),
		"lint/ascii.ts": []byte("const r = /[a-z" + string(rune(0x00E9)) + "]/\n"),
		"lint/half.ts":  []byte("const r = /[a-" + string(rune(0x00E9)) + "]/\n"),
		"lint/good.mjs": []byte("const r = new RegExp(`[${String.fromCodePoint(0x1F600)}-${String.fromCodePoint(0x1F64F)}]`, 'u')\n"),
	}, nil)
	got, err := Check(dir)
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for _, f := range got {
		lines = append(lines, f.String())
	}
	want := []string{
		"lint/ban.js:2: non-ASCII range: build it from code points",
		"tools/x.py:2: non-ASCII range: build it from code points",
	}
	if !reflect.DeepEqual(lines, want) {
		t.Errorf("got %q, want %q", lines, want)
	}
}
