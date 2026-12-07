package gotimes

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

// pal-harness 1.24.0 (#208): go test's per-package result lines, and nothing else.
func TestParseResult(t *testing.T) {
	tests := []struct {
		line string
		want Result
	}{
		{"ok  \tex/a\t3.358s", Result{Pkg: "ex/a", Status: "ok", TestSecs: 3.358}},
		{"ok  \tex/a\t3.358s\n", Result{Pkg: "ex/a", Status: "ok", TestSecs: 3.358}},
		{"ok  \tex/a\t3.358s\r\n", Result{Pkg: "ex/a", Status: "ok", TestSecs: 3.358}},
		{"ok  \tex/a\t(cached)", Result{Pkg: "ex/a", Status: "ok", Cached: true}},
		{"ok  \tex/a\t0.5s\tcoverage: 80.0% of statements", Result{Pkg: "ex/a", Status: "ok", TestSecs: 0.5}},
		{"ok  \tex/a\t(cached)\tcoverage: 80.0% of statements", Result{Pkg: "ex/a", Status: "ok", Cached: true}},
		{"ok  \tex/a\t0.012s\t[no tests to run]", Result{Pkg: "ex/a", Status: "ok", TestSecs: 0.012}},
		// go test prints these suffixes after a space, not a tab (cmd/go/internal/test).
		{"ok  \tex/a\t0.624s [no tests to run]", Result{Pkg: "ex/a", Status: "ok", TestSecs: 0.624}},
		{"ok  \tex/a\t(cached) [no tests to run]", Result{Pkg: "ex/a", Status: "ok", Cached: true}},
		{"ok  \tex/a\t0.5s [no fuzz tests to fuzz]", Result{Pkg: "ex/a", Status: "ok", TestSecs: 0.5}},
		{"ok  \tex/a\t0.7s\tcoverage: 0.0% of statements [no tests to run]", Result{Pkg: "ex/a", Status: "ok", TestSecs: 0.7}},
		// Under -cover a package with no test files prints its coverage line instead of "?".
		{"\tex/c\t\tcoverage: 0.0% of statements", Result{Pkg: "ex/c", Status: "?"}},
		{"FAIL\tex/b\t1.2s", Result{Pkg: "ex/b", Status: "FAIL", TestSecs: 1.2}},
		{"FAIL\tex/b [build failed]", Result{Pkg: "ex/b", Status: "FAIL"}},
		{"FAIL\tex/b [setup failed]", Result{Pkg: "ex/b", Status: "FAIL"}},
		{"?   \tex/c\t[no test files]", Result{Pkg: "ex/c", Status: "?"}},
	}
	for _, tc := range tests {
		got, ok := ParseResult(tc.line)
		if !ok || got != tc.want {
			t.Errorf("ParseResult(%q) = %+v, %v; want %+v", tc.line, got, ok, tc.want)
		}
	}
	for _, line := range []string{
		"", "FAIL", "FAIL\n", "--- FAIL: TestX (0.00s)", "PASS", "panic: boom", "ok", "ok  ",
		"    ok  \tex/a\t1.0s", "say ok  \tex/a\t1.0s", "ok  \tex/a", "ok  \tex/a\tsoon",
		"ok  \t\t1.0s", "FAIL\t", "=== RUN   TestX", "--- PASS: TestX (0.00s)", "?   \t",
	} {
		if got, ok := ParseResult(line); ok {
			t.Errorf("ParseResult(%q) = %+v, want no result", line, got)
		}
	}
}

// stepClock is a clock that moves only when the test says so.
type stepClock struct{ t time.Time }

func (c *stepClock) now() time.Time         { return c.t }
func (c *stepClock) add(d time.Duration)    { c.t = c.t.Add(d) }
func (c *stepClock) secs(s float64) float64 { c.add(time.Duration(s * float64(time.Second))); return s }

func TestRecorderWallsAreTheGaps(t *testing.T) {
	c := &stepClock{t: time.Date(2026, 12, 7, 9, 0, 0, 0, time.UTC)}
	r := NewRecorder(c.now)
	c.secs(30)
	if _, run, ok := r.Line("# building ex/a"); ok || run != nil {
		t.Fatalf("a build line is no result: %v %+v", ok, run)
	}
	c.secs(12)
	res, run, ok := r.Line("ok  \tex/a\t3.5s")
	if !ok || res.Pkg != "ex/a" || run == nil {
		t.Fatalf("first result: %+v %+v %v", res, run, ok)
	}
	want := Run{WallSecs: 42, TestSecs: 3.5, Status: "ok", At: c.t}
	if *run != want {
		t.Fatalf("first run %+v, want %+v", *run, want)
	}
	c.secs(1)
	if res, run, ok := r.Line("ok  \tex/b\t(cached)"); !ok || run != nil || !res.Cached {
		t.Fatalf("cached: %+v %+v %v", res, run, ok)
	}
	c.secs(20)
	_, run, ok = r.Line("FAIL\tex/c\t4s")
	if !ok || run == nil || run.WallSecs != 20 || run.Status != "FAIL" || run.TestSecs != 4 {
		t.Fatalf("after a cached line the wall starts at that line: %+v", run)
	}
	c.secs(7)
	cut := r.Cut()
	if !cut.Cut || cut.WallSecs != 7 || !cut.At.Equal(c.t) {
		t.Fatalf("cut %+v", cut)
	}
	for _, p := range []string{"ex/a", "ex/b", "ex/c"} {
		if !r.Seen(p) {
			t.Errorf("%s not seen", p)
		}
	}
	if r.Seen("ex/d") {
		t.Error("ex/d seen")
	}
	if r.Results() != 3 {
		t.Errorf("results %d, want 3", r.Results())
	}
}

func TestAddKeepsThree(t *testing.T) {
	tm := New()
	for i := 1; i <= 5; i++ {
		tm.Add("ex/a", Run{WallSecs: float64(i), Status: "ok"})
	}
	var walls []float64
	for _, r := range tm.Pkgs["ex/a"] {
		walls = append(walls, r.WallSecs)
	}
	if !reflect.DeepEqual(walls, []float64{3, 4, 5}) {
		t.Fatalf("walls %v, want the last 3", walls)
	}
}

func TestLastRun(t *testing.T) {
	tm := New()
	if !tm.Last().IsZero() {
		t.Fatal("empty times have no last run")
	}
	d1 := time.Date(2026, 12, 5, 10, 0, 0, 0, time.UTC)
	d2 := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	tm.Add("ex/a", Run{At: d2})
	tm.Add("ex/b", Run{At: d1})
	if !tm.Last().Equal(d2) {
		t.Fatalf("last %v, want %v", tm.Last(), d2)
	}
}

func TestLoadSave(t *testing.T) {
	path := filepath.Join(t.TempDir(), "deep", "er", "ex.json")
	tm, err := Load(path)
	if !errors.Is(err, os.ErrNotExist) || tm == nil || len(tm.Pkgs) != 0 || tm.Pkgs == nil {
		t.Fatalf("missing: %+v %v", tm, err)
	}
	at := time.Date(2026, 12, 7, 9, 0, 0, 0, time.FixedZone("", 8*3600))
	tm.Add("ex/a", Run{WallSecs: 42.5, TestSecs: 3.1, Status: "ok", At: at})
	tm.Add("ex/b", Run{WallSecs: 9, Status: "cut", Cut: true, At: at})
	if err := tm.Save(path); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Pkgs) != 2 || len(got.Pkgs["ex/a"]) != 1 || !got.Pkgs["ex/b"][0].Cut ||
		got.Pkgs["ex/a"][0].WallSecs != 42.5 || !got.Pkgs["ex/a"][0].At.Equal(at) {
		t.Fatalf("round trip %+v", got.Pkgs)
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil || len(entries) != 1 {
		t.Fatalf("the folder holds only the times file: %v %v", entries, err)
	}
	if err := os.WriteFile(path, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	tm, err = Load(path)
	if err == nil || errors.Is(err, os.ErrNotExist) || tm == nil || tm.Pkgs == nil || len(tm.Pkgs) != 0 {
		t.Fatalf("corrupt: %+v %v", tm, err)
	}
}

func items(pkgs ...any) []Item {
	var out []Item
	for i := 0; i < len(pkgs); i += 2 {
		out = append(out, Item{Pkg: pkgs[i].(string), Secs: pkgs[i+1].(float64)})
	}
	return out
}

func timesOf(walls map[string][]float64) *Times {
	tm := New()
	for p, ws := range walls {
		for _, w := range ws {
			tm.Pkgs[p] = append(tm.Pkgs[p], Run{WallSecs: w, Status: "ok"})
		}
	}
	return tm
}

func names(it []Item) []string {
	var out []string
	for _, i := range it {
		out = append(out, i.Pkg)
	}
	return out
}

func TestPack(t *testing.T) {
	const s = time.Second
	tm := timesOf(map[string][]float64{
		"ex/a": {100, 110, 90}, "ex/b": {100}, "ex/c": {115}, "ex/d": {60}, "ex/e": {100.4},
		"ex/heavy": {150, 130}, "ex/alone": {5}, "ex/gone": {999},
		"ex/four": {500, 10, 20, 30},
	})
	tm.Pkgs["ex/cut"] = []Run{{WallSecs: 90, Status: "cut", Cut: true}}
	pkgs := []string{"ex/a", "ex/b", "ex/c", "ex/d", "ex/e", "ex/heavy", "ex/cut", "ex/new2", "ex/new1", "ex/alone", "ex/four"}
	p := Pack(pkgs, tm, 400*s, 120*s, 20*s, []string{"ex/alone"})
	if want := items("ex/heavy", 150.0, "ex/cut", 90.0, "ex/alone", 5.0); !reflect.DeepEqual(p.Heavy, want) {
		t.Errorf("heavy %+v, want %+v", p.Heavy, want)
	}
	var got [][]string
	for _, g := range p.Groups {
		got = append(got, names(g))
	}
	want := [][]string{{"ex/a", "ex/c", "ex/d", "ex/e"}, {"ex/b", "ex/four", "ex/new1", "ex/new2"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("groups %v, want %v", got, want)
	}
	if p.Unknown != 2 {
		t.Errorf("unknown %d, want 2", p.Unknown)
	}
	if !near(p.Total, 800.4) {
		t.Errorf("total %v", p.Total)
	}
	if !near(Sum(p.Groups[0]), 385.4) || !near(Sum(p.Groups[1]), 170) {
		t.Errorf("sums %v %v", Sum(p.Groups[0]), Sum(p.Groups[1]))
	}
	again := Pack([]string{"ex/four", "ex/alone", "ex/new1", "ex/new2", "ex/cut", "ex/heavy", "ex/e", "ex/d", "ex/c", "ex/b", "ex/a"},
		tm, 400*s, 120*s, 20*s, []string{"ex/alone"})
	if !reflect.DeepEqual(again, p) {
		t.Errorf("the order of the list changed the plan:\n%+v\n%+v", again, p)
	}
	if e := Pack(nil, New(), time.Minute, time.Minute, time.Second, nil); len(e.Heavy) != 0 || len(e.Groups) != 0 || e.Unknown != 0 || e.Total != 0 {
		t.Errorf("empty list: plan %+v", e)
	}
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestPackOverBudgetGetsItsOwnGroup(t *testing.T) {
	const s = time.Second
	tm := timesOf(map[string][]float64{"ex/big": {150}, "ex/x": {50}, "ex/y": {50}})
	p := Pack([]string{"ex/x", "ex/big", "ex/y"}, tm, 100*s, 10*60*s, 20*s, nil)
	if len(p.Heavy) != 0 || len(p.Groups) != 2 || !reflect.DeepEqual(names(p.Groups[0]), []string{"ex/big"}) ||
		!reflect.DeepEqual(names(p.Groups[1]), []string{"ex/x", "ex/y"}) {
		t.Fatalf("plan %+v", p)
	}
}

func TestPackTiesByName(t *testing.T) {
	const s = time.Second
	p := Pack([]string{"ex/c", "ex/b", "ex/a"}, New(), 40*s, 120*s, 20*s, nil)
	if p.Unknown != 3 || len(p.Groups) != 2 || !reflect.DeepEqual(names(p.Groups[0]), []string{"ex/a", "ex/b"}) ||
		!reflect.DeepEqual(names(p.Groups[1]), []string{"ex/c"}) {
		t.Fatalf("plan %+v", p)
	}
	tm := timesOf(map[string][]float64{"ex/h2": {200}, "ex/h1": {200}})
	p = Pack([]string{"ex/h2", "ex/h1"}, tm, 400*s, 120*s, 20*s, nil)
	if !reflect.DeepEqual(names(p.Heavy), []string{"ex/h1", "ex/h2"}) {
		t.Fatalf("heavy ties %v", names(p.Heavy))
	}
}

func TestFallback(t *testing.T) {
	const s = time.Second
	p := Fallback([]string{"ex/e", "ex/a", "ex/alone", "ex/c", "ex/b", "ex/d"}, 20*s, []string{"ex/alone", "ex/missing"})
	if !reflect.DeepEqual(p.Heavy, items("ex/alone", 20.0)) {
		t.Errorf("heavy %+v", p.Heavy)
	}
	if len(p.Groups) != 2 || !reflect.DeepEqual(names(p.Groups[0]), []string{"ex/a", "ex/b", "ex/c"}) ||
		!reflect.DeepEqual(names(p.Groups[1]), []string{"ex/d", "ex/e"}) {
		t.Errorf("groups %+v", p.Groups)
	}
	if !near(p.Total, 120) {
		t.Errorf("total %v", p.Total)
	}
	if p := Fallback([]string{"ex/a"}, 20*s, nil); len(p.Groups) != 1 {
		t.Errorf("one package, one group: %+v", p.Groups)
	}
	if p := Fallback(nil, 20*s, nil); len(p.Groups) != 0 {
		t.Errorf("no packages, no group: %+v", p.Groups)
	}
}
