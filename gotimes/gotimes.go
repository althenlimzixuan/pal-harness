// Package gotimes keeps each Go package's last test times and packs packages into groups that fit a
// time budget (testing.md, Groups sized by last time). It parses go test's result lines, records the
// wall time between them (build, link and run under -p=1), and plans the groups; it runs nothing.
package gotimes

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Keep is how many runs per package the times file keeps.
const Keep = 3

// Result is one go test result line: "ok", "FAIL" or "?" for a package.
type Result struct {
	Pkg      string
	Status   string
	TestSecs float64
	Cached   bool
}

// ParseResult reads a go test result line ("ok  \t<pkg>\t3.358s", "ok  \t<pkg>\t(cached)",
// "FAIL\t<pkg>\t1.2s", "FAIL\t<pkg> [build failed]", "?   \t<pkg>\t[no test files]"). Any other line,
// a test's own "--- FAIL:" or the closing bare "FAIL" included, is no result.
func ParseResult(line string) (Result, bool) {
	f := strings.Split(strings.TrimRight(line, "\r\n"), "\t")
	if len(f) < 2 {
		return Result{}, false
	}
	r := Result{Status: strings.TrimRight(f[0], " ")}
	pkg := f[1]
	switch r.Status {
	case "ok":
		if len(f) < 3 {
			return Result{}, false
		}
		// go test adds " [no tests to run]" or " [no fuzz tests to fuzz]" after a space.
		t, _, _ := strings.Cut(f[2], " ")
		if t == "(cached)" {
			r.Cached = true
		} else if s, ok := seconds(t); ok {
			r.TestSecs = s
		} else {
			return Result{}, false
		}
	case "FAIL":
		if p, _, ok := strings.Cut(pkg, " ["); ok && len(f) == 2 {
			pkg = p
		} else if len(f) > 2 {
			r.TestSecs, _ = seconds(f[2])
		}
	case "?":
	case "":
		// Under -cover a package with no test files prints "	<pkg>		coverage: ...".
		if len(f) < 4 || f[2] != "" || !strings.HasPrefix(f[3], "coverage:") {
			return Result{}, false
		}
		r.Status = "?"
	default:
		return Result{}, false
	}
	if pkg == "" || strings.ContainsAny(pkg, " \t") {
		return Result{}, false
	}
	r.Pkg = pkg
	return r, true
}

// seconds reads go test's "3.358s".
func seconds(s string) (float64, bool) {
	if !strings.HasSuffix(s, "s") {
		return 0, false
	}
	v, err := strconv.ParseFloat(strings.TrimSuffix(s, "s"), 64)
	return v, err == nil && v >= 0
}

// Run is one package's time in one go test run: the wall time since the previous result line, go's
// own test time, the status, whether --for cut it, and when it ended.
type Run struct {
	WallSecs float64   `json:"wall_secs"`
	TestSecs float64   `json:"test_secs"`
	Status   string    `json:"status"`
	Cut      bool      `json:"cut,omitempty"`
	At       time.Time `json:"at"`
}

// Times is the times file: each package's last runs, oldest first.
type Times struct {
	Pkgs map[string][]Run `json:"packages"`
}

// New returns empty times.
func New() *Times { return &Times{Pkgs: map[string][]Run{}} }

// Add records a run for pkg and keeps the last Keep.
func (t *Times) Add(pkg string, r Run) {
	runs := append(t.Pkgs[pkg], r)
	if len(runs) > Keep {
		runs = slices.Clone(runs[len(runs)-Keep:])
	}
	t.Pkgs[pkg] = runs
}

// Last is when the latest run ended (zero with none).
func (t *Times) Last() time.Time {
	var last time.Time
	for _, runs := range t.Pkgs {
		for _, r := range runs {
			if r.At.After(last) {
				last = r.At
			}
		}
	}
	return last
}

// Load reads the times file. A missing file gives empty times and an error that wraps
// os.ErrNotExist; a corrupt one gives empty times and an error naming the file.
func Load(path string) (*Times, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return New(), err
	}
	t := New()
	if err := json.Unmarshal(b, t); err != nil {
		return New(), fmt.Errorf("%s is not a times file: %v", path, err)
	}
	if t.Pkgs == nil {
		t.Pkgs = map[string][]Run{}
	}
	return t, nil
}

// Save writes the times file whole: a temp file in the same folder, renamed into place.
func (t *Times) Save(path string) error {
	b, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(path)+".*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	_, werr := tmp.Write(append(b, '\n'))
	if cerr := tmp.Close(); werr == nil {
		werr = cerr
	}
	if werr == nil {
		werr = os.Rename(name, path)
	}
	if werr != nil {
		_ = os.Remove(name)
	}
	return werr
}

// Recorder turns go test's output, line by line, into runs: a result line's wall time is the time
// since the previous result line, or since the recorder started for the first.
type Recorder struct {
	now     func() time.Time
	last    time.Time
	seen    map[string]bool
	results int
}

// NewRecorder starts a recorder on the clock now.
func NewRecorder(now func() time.Time) *Recorder {
	return &Recorder{now: now, last: now(), seen: map[string]bool{}}
}

// Line reads one output line. ok says it is a result line; run is the run to record, nil for a
// cached result (the old record stands) and for any other line.
func (r *Recorder) Line(line string) (res Result, run *Run, ok bool) {
	res, ok = ParseResult(line)
	if !ok {
		return res, nil, false
	}
	t := r.now()
	wall := t.Sub(r.last).Seconds()
	r.last = t
	r.seen[res.Pkg] = true
	r.results++
	if res.Cached {
		return res, nil, true
	}
	return res, &Run{WallSecs: wall, TestSecs: res.TestSecs, Status: res.Status, At: t}, true
}

// Cut is the run of the package running when --for ran out: the time since the last result line.
func (r *Recorder) Cut() Run {
	t := r.now()
	return Run{WallSecs: t.Sub(r.last).Seconds(), Status: "cut", Cut: true, At: t}
}

// Seen reports whether pkg had a result line.
func (r *Recorder) Seen(pkg string) bool { return r.seen[pkg] }

// Results is the number of result lines read.
func (r *Recorder) Results() int { return r.results }

// Item is a package and its estimated seconds.
type Item struct {
	Pkg  string
	Secs float64
}

// Plan is how to run the packages: each heavy one alone, then the groups. Unknown counts the
// packages with no times, estimated at the default; Total is every estimate added up.
type Plan struct {
	Heavy   []Item
	Groups  [][]Item
	Unknown int
	Total   float64
}

// Sum adds up the items' seconds.
func Sum(items []Item) float64 {
	s := 0.0
	for _, i := range items {
		s += i.Secs
	}
	return s
}

// bySizeThenName orders the largest first, ties by name.
func bySizeThenName(a, b Item) int {
	if a.Secs != b.Secs {
		if a.Secs > b.Secs {
			return -1
		}
		return 1
	}
	return strings.Compare(a.Pkg, b.Pkg)
}

func byName(a, b Item) int { return strings.Compare(a.Pkg, b.Pkg) }

// total adds the plan up in its own order, so it does not depend on the order of the list.
func (p *Plan) total() {
	p.Total = Sum(p.Heavy)
	for _, g := range p.Groups {
		p.Total += Sum(g)
	}
}

// Pack plans pkgs. A package's estimate is the slowest wall time of its last Keep runs, or unknown
// with none. A package is heavy, and runs alone, at heavy or above, with a cut run, or when named in
// alone; heavy ones come largest first. The rest go first-fit-decreasing into groups of at most
// budget (a package over budget gets a group of its own), names sorted inside a group.
func Pack(pkgs []string, t *Times, budget, heavy, unknown time.Duration, alone []string) Plan {
	var p Plan
	var rest []Item
	for _, pkg := range pkgs {
		runs := t.Pkgs[pkg]
		if len(runs) > Keep {
			runs = runs[len(runs)-Keep:]
		}
		it := Item{Pkg: pkg, Secs: unknown.Seconds()}
		cut := false
		if len(runs) == 0 {
			p.Unknown++
		} else {
			it.Secs = 0
			for _, r := range runs {
				it.Secs = math.Max(it.Secs, r.WallSecs)
				cut = cut || r.Cut
			}
		}
		if cut || it.Secs >= heavy.Seconds() || slices.Contains(alone, pkg) {
			p.Heavy = append(p.Heavy, it)
		} else {
			rest = append(rest, it)
		}
	}
	slices.SortFunc(p.Heavy, bySizeThenName)
	slices.SortFunc(rest, bySizeThenName)
	var sums []float64
	for _, it := range rest {
		placed := false
		for i := range p.Groups {
			if sums[i]+it.Secs <= budget.Seconds() {
				p.Groups[i] = append(p.Groups[i], it)
				sums[i] += it.Secs
				placed = true
				break
			}
		}
		if !placed {
			p.Groups = append(p.Groups, []Item{it})
			sums = append(sums, it.Secs)
		}
	}
	for _, g := range p.Groups {
		slices.SortFunc(g, byName)
	}
	p.total()
	return p
}

// Fallback plans pkgs with no times yet: each package in alone heavy, the rest split in two by
// count, every package estimated at unknown.
func Fallback(pkgs []string, unknown time.Duration, alone []string) Plan {
	var p Plan
	var rest []Item
	for _, pkg := range pkgs {
		it := Item{Pkg: pkg, Secs: unknown.Seconds()}
		if slices.Contains(alone, pkg) {
			p.Heavy = append(p.Heavy, it)
		} else {
			rest = append(rest, it)
		}
	}
	slices.SortFunc(p.Heavy, byName)
	slices.SortFunc(rest, byName)
	if half := (len(rest) + 1) / 2; half > 0 {
		p.Groups = append(p.Groups, rest[:half])
		if len(rest) > half {
			p.Groups = append(p.Groups, rest[half:])
		}
	}
	p.total()
	return p
}
