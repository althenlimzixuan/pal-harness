package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/althenlimzixuan/pal-harness/gotimes"
	"github.com/althenlimzixuan/pal-harness/job"
)

// gotestCall is what the fake go test and go list were asked for.
type gotestCall struct {
	dir, listDir   string
	args, patterns []string
}

// fakeGotest makes gotest run this test binary as go test (TestGotestHelperProcess) playing script,
// one line each: a result or any other line to print, "stderr <text>", "sleep <duration>",
// "await <pkg>" (wait until the times file holds it), "child" (start a sleeping child and write both
// pids to the pids file) or "exit <code>". go list answers list.
func fakeGotest(t *testing.T, script string, list []string) *gotestCall {
	t.Helper()
	dir := t.TempDir()
	sf := filepath.Join(dir, "script.txt")
	if err := os.WriteFile(sf, []byte(script), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PAL_GOTEST_SCRIPT", sf)
	t.Setenv("PAL_GOTEST_SLEEPER", "")
	call := &gotestCall{}
	oldCmd, oldList, oldCache := gotestCommand, gotestList, gotestCacheDir
	gotestCommand = func(d string, args []string) *exec.Cmd {
		call.dir, call.args = d, args
		return exec.Command(os.Args[0], "-test.run=^TestGotestHelperProcess$")
	}
	gotestList = func(d string, patterns []string) ([]string, error) {
		call.listDir, call.patterns = d, patterns
		if list == nil {
			return nil, errors.New("go list failed")
		}
		return list, nil
	}
	cache := filepath.Join(dir, "cache")
	gotestCacheDir = func() (string, error) { return cache, nil }
	t.Cleanup(func() { gotestCommand, gotestList, gotestCacheDir = oldCmd, oldList, oldCache })
	return call
}

// TestGotestHelperProcess is the go test the gotest tests run.
func TestGotestHelperProcess(t *testing.T) {
	if os.Getenv("PAL_GOTEST_SLEEPER") == "1" {
		time.Sleep(30 * time.Second)
		os.Exit(0)
	}
	sf := os.Getenv("PAL_GOTEST_SCRIPT")
	if sf == "" {
		t.Skip("helper only")
	}
	b, err := os.ReadFile(sf)
	if err != nil {
		os.Exit(98)
	}
	for _, line := range strings.Split(strings.TrimSuffix(string(b), "\n"), "\n") {
		word, rest, _ := strings.Cut(line, " ")
		switch word {
		case "sleep":
			d, _ := time.ParseDuration(rest)
			time.Sleep(d)
		case "exit":
			code, _ := strconv.Atoi(rest)
			os.Exit(code)
		case "stderr":
			os.Stderr.WriteString(rest + "\n")
		case "await":
			found := false
			for i := 0; i < 100 && !found; i++ {
				tm, _ := gotimes.Load(os.Getenv("PAL_GOTEST_TIMES"))
				_, found = tm.Pkgs[rest]
				if !found {
					time.Sleep(50 * time.Millisecond)
				}
			}
			if !found {
				os.Stdout.WriteString("await failed: " + rest + "\n")
				os.Exit(99)
			}
		case "child":
			c := exec.Command(os.Args[0], "-test.run=^TestGotestHelperProcess$")
			c.Env = append(os.Environ(), "PAL_GOTEST_SLEEPER=1")
			if err := c.Start(); err != nil {
				os.Exit(97)
			}
			pids := strconv.Itoa(os.Getpid()) + " " + strconv.Itoa(c.Process.Pid) + "\n"
			if err := os.WriteFile(os.Getenv("PAL_GOTEST_PIDS"), []byte(pids), 0o644); err != nil {
				os.Exit(96)
			}
		default:
			os.Stdout.WriteString(line + "\n")
		}
	}
	os.Exit(0)
}

// timesFile points the helper's await at a times file in a fresh folder and returns it.
func timesFile(t *testing.T) string {
	t.Helper()
	f := filepath.Join(t.TempDir(), "times", "ex.json")
	t.Setenv("PAL_GOTEST_TIMES", f)
	return f
}

func loadTimes(t *testing.T, f string) *gotimes.Times {
	t.Helper()
	tm, err := gotimes.Load(f)
	if err != nil {
		t.Fatalf("times file: %v", err)
	}
	return tm
}

var lastLine = regexp.MustCompile(`gotest: (\d+) packages, \d+s, times in (.+)\n$`)

// pal-harness 1.24.0 (#208): run copies go test's output unchanged and passes its exit code through.
func TestGotestRunPassesExitCodes(t *testing.T) {
	t.Setenv("GOFLAGS", "-p=1")
	for _, code := range []int{0, 1, 2} {
		script := "=== RUN   TestX\n--- FAIL: TestX (0.00s)\nok  \tex/a\t0.10s\nstderr # ex/b\nFAIL\tex/b [build failed]\n?   \tex/c\t[no test files]\nFAIL\nexit " + strconv.Itoa(code) + "\n"
		call := fakeGotest(t, script, []string{"ex/a", "ex/b", "ex/c"})
		f := timesFile(t)
		got, out, errs := do(t, "gotest", "run", "--times", f, "--dir", "mod", "--", "-count=1", "./...")
		if got != code {
			t.Fatalf("exit %d, want %d: %q %q", got, code, out, errs)
		}
		want := "=== RUN   TestX\n--- FAIL: TestX (0.00s)\nok  \tex/a\t0.10s\n# ex/b\nFAIL\tex/b [build failed]\n?   \tex/c\t[no test files]\nFAIL\n"
		if !strings.HasPrefix(out, want) {
			t.Fatalf("output not copied unchanged:\n%q\nwant prefix\n%q", out, want)
		}
		m := lastLine.FindStringSubmatch(out)
		if m == nil || m[1] != "3" || m[2] != f {
			t.Fatalf("last line: %q", out)
		}
		if call.dir != "mod" || !reflect.DeepEqual(call.args, []string{"-count=1", "./..."}) {
			t.Fatalf("go test called with %+v", call)
		}
		tm := loadTimes(t, f)
		if len(tm.Pkgs) != 3 || tm.Pkgs["ex/a"][0].Status != "ok" || tm.Pkgs["ex/b"][0].Status != "FAIL" ||
			tm.Pkgs["ex/c"][0].Status != "?" || tm.Pkgs["ex/a"][0].TestSecs != 0.1 || tm.Pkgs["ex/a"][0].At.IsZero() {
			t.Fatalf("times %+v", tm.Pkgs)
		}
	}
}

func TestGotestRunSavesAfterEachLine(t *testing.T) {
	t.Setenv("GOFLAGS", "-p=1 -mod=mod")
	fakeGotest(t, "ok  \tex/a\t0.10s\nawait ex/a\nFAIL\tex/b\t0.20s\nawait ex/b\nexit 1\n", []string{"ex/a", "ex/b", "ex/c"})
	f := timesFile(t)
	code, out, errs := do(t, "gotest", "run", "--times", f, "--", "./...")
	if code != 1 || strings.Contains(out, "await failed") {
		t.Fatalf("%d %q %q", code, out, errs)
	}
	tm := loadTimes(t, f)
	if len(tm.Pkgs) != 2 || tm.Pkgs["ex/b"][0].Status != "FAIL" {
		t.Fatalf("times %+v", tm.Pkgs)
	}
}

func TestGotestRunCachedKeepsTheOldRun(t *testing.T) {
	t.Setenv("GOFLAGS", "-p=1")
	f := timesFile(t)
	old := gotimes.New()
	at := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	old.Add("ex/a", gotimes.Run{WallSecs: 77, Status: "ok", At: at})
	if err := old.Save(f); err != nil {
		t.Fatal(err)
	}
	fakeGotest(t, "ok  \tex/a\t(cached)\nok  \tex/b\t0.5s\n", []string{"ex/a", "ex/b"})
	if code, out, errs := do(t, "gotest", "run", "--times", f, "--", "./..."); code != 0 {
		t.Fatalf("%d %q %q", code, out, errs)
	}
	tm := loadTimes(t, f)
	if len(tm.Pkgs["ex/a"]) != 1 || tm.Pkgs["ex/a"][0].WallSecs != 77 || len(tm.Pkgs["ex/b"]) != 1 {
		t.Fatalf("times %+v", tm.Pkgs)
	}
}

func TestGotestRunCorruptTimesWarns(t *testing.T) {
	t.Setenv("GOFLAGS", "-p=1")
	f := timesFile(t)
	if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	fakeGotest(t, "ok  \tex/a\t0.10s\n", []string{"ex/a"})
	code, out, errs := do(t, "gotest", "run", "--times", f, "--", "./...")
	if code != 0 || !strings.Contains(errs, "gotest: warning: ") {
		t.Fatalf("%d %q %q", code, out, errs)
	}
	if tm := loadTimes(t, f); len(tm.Pkgs) != 1 {
		t.Fatalf("times %+v", tm.Pkgs)
	}
}

func TestGotestRunRecordsNothing(t *testing.T) {
	cases := []struct {
		goflags string
		args    []string
		want    string
	}{
		{"", []string{"./..."}, "gotest: times not recorded: GOFLAGS has no -p=1\n"},
		{"-p=4", []string{"./..."}, "gotest: times not recorded: GOFLAGS has no -p=1\n"},
		{"-p=1", []string{"-run", "TestX", "./..."}, "gotest: times not recorded: partial run (-run)\n"},
		{"-p=1", []string{"-run=TestX", "./..."}, "gotest: times not recorded: partial run (-run)\n"},
		{"-p=1", []string{"--run=TestX", "./..."}, "gotest: times not recorded: partial run (-run)\n"},
		{"-p=1", []string{"-skip", "TestY", "./..."}, "gotest: times not recorded: partial run (-skip)\n"},
		{"-p=1", []string{"-count=1", "-short", "./..."}, "gotest: times not recorded: partial run (-short)\n"},
	}
	for _, tc := range cases {
		t.Setenv("GOFLAGS", tc.goflags)
		fakeGotest(t, "ok  \tex/a\t0.10s\n", []string{"ex/a"})
		f := timesFile(t)
		code, out, errs := do(t, append([]string{"gotest", "run", "--times", f, "--"}, tc.args...)...)
		if code != 0 || !strings.Contains(out, tc.want) || !lastLine.MatchString(out) {
			t.Errorf("%q %v: %d %q %q", tc.goflags, tc.args, code, out, errs)
		}
		if _, err := os.Stat(f); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%q %v: times file written (%v)", tc.goflags, tc.args, err)
		}
	}
}

func TestGotestRunDefaultTimesFile(t *testing.T) {
	t.Setenv("GOFLAGS", "-p=1")
	call := fakeGotest(t, "ok  \tex/a\t0.10s\n", []string{"ex/a"})
	mod := t.TempDir()
	write(t, mod, "go.mod", "module example.com/ex/v2\n\ngo 1.26\n")
	sub := filepath.Join(mod, "internal", "x")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	cache, _ := gotestCacheDir()
	f := filepath.Join(cache, "pal-harness", "gotimes", "example.com_ex_v2.json")
	code, out, errs := do(t, "gotest", "run", "--dir", sub, "--", ".")
	if code != 0 || !strings.HasSuffix(out, "times in "+f+"\n") || call.dir != sub {
		t.Fatalf("%d %q %q %+v", code, out, errs, call)
	}
	if tm := loadTimes(t, f); len(tm.Pkgs) != 1 {
		t.Fatalf("times %+v", tm.Pkgs)
	}
}

// --for ends the whole process tree, records the package with no result yet as cut, and exits 124.
func TestGotestRunCut(t *testing.T) {
	t.Setenv("GOFLAGS", "-p=1")
	pids := filepath.Join(t.TempDir(), "pids")
	t.Setenv("PAL_GOTEST_PIDS", pids)
	call := fakeGotest(t, "ok  \tex/a\t0.10s\nchild\nsleep 30s\nok  \tex/b\t30s\n", []string{"ex/a", "ex/b", "ex/c"})
	f := timesFile(t)
	start := time.Now()
	code, out, errs := do(t, "gotest", "run", "--times", f, "--for", "2s", "--", "-count=1", "./...")
	if code != 124 || !strings.Contains(out, "gotest: cut at 2s: ex/b (recorded)\n") || !lastLine.MatchString(out) {
		t.Fatalf("%d %q %q", code, out, errs)
	}
	if took := time.Since(start); took > 10*time.Second {
		t.Fatalf("cut took %v", took)
	}
	if !reflect.DeepEqual(call.patterns, []string{"./..."}) {
		t.Fatalf("go list asked for %v", call.patterns)
	}
	tm := loadTimes(t, f)
	if len(tm.Pkgs) != 2 || tm.Pkgs["ex/a"][0].Status != "ok" || !tm.Pkgs["ex/b"][0].Cut || tm.Pkgs["ex/b"][0].WallSecs < 1 {
		t.Fatalf("times %+v", tm.Pkgs)
	}
	b, err := os.ReadFile(pids)
	if err != nil {
		t.Fatalf("the helper wrote no pids: %v", err)
	}
	for _, p := range strings.Fields(string(b)) {
		pid, _ := strconv.Atoi(p)
		gone := false
		for i := 0; i < 100 && !gone; i++ {
			if gone = !job.Alive(pid); !gone {
				time.Sleep(50 * time.Millisecond)
			}
		}
		if !gone {
			t.Errorf("process %d still running after the cut", pid)
		}
	}
}

func TestGotestRunCutUnknownPackage(t *testing.T) {
	t.Setenv("GOFLAGS", "-p=1")
	fakeGotest(t, "ok  \tex/a\t0.10s\nsleep 30s\n", nil)
	f := timesFile(t)
	code, out, errs := do(t, "gotest", "run", "--times", f, "--for", "1s", "--", "./...")
	if code != 124 || !strings.Contains(out, "gotest: cut at 1s: no package recorded\n") {
		t.Fatalf("%d %q %q", code, out, errs)
	}
	if tm := loadTimes(t, f); len(tm.Pkgs) != 1 {
		t.Fatalf("times %+v", tm.Pkgs)
	}
}

// groupsTimes writes the times the groups tests read.
func groupsTimes(t *testing.T) string {
	t.Helper()
	f := filepath.Join(t.TempDir(), "ex.json")
	tm := gotimes.New()
	d1 := time.Date(2026, 12, 5, 10, 0, 0, 0, time.FixedZone("", 8*3600))
	d2 := time.Date(2026, 12, 6, 23, 30, 0, 0, time.FixedZone("", 8*3600))
	for p, walls := range map[string][]float64{
		"ex/a": {100, 110, 90}, "ex/b": {100}, "ex/c": {115}, "ex/d": {60}, "ex/e": {100.4},
		"ex/heavy": {150, 130}, "ex/alone": {5}, "ex/gone": {999},
	} {
		for _, w := range walls {
			tm.Add(p, gotimes.Run{WallSecs: w, Status: "ok", At: d1})
		}
	}
	tm.Add("ex/cut", gotimes.Run{WallSecs: 90, Status: "cut", Cut: true, At: d2})
	if err := tm.Save(f); err != nil {
		t.Fatal(err)
	}
	return f
}

var groupsList = []string{"ex/a", "ex/b", "ex/c", "ex/d", "ex/e", "ex/heavy", "ex/cut", "ex/new1", "ex/new2", "ex/alone"}

func TestGotestGroups(t *testing.T) {
	call := fakeGotest(t, "", groupsList)
	f := groupsTimes(t)
	code, out, errs := do(t, "gotest", "groups", "--times", f, "--alone", "ex/alone", "--dir", "mod")
	want := "gotest: times from " + f + " (last run 2026-12-06), budget 400s, total 770s\n" +
		"heavy 150s: ex/heavy\n" +
		"heavy 90s: ex/cut\n" +
		"heavy 5s: ex/alone\n" +
		"group 1 385s: ex/a ex/c ex/d ex/e\n" +
		"group 2 140s: ex/b ex/new1 ex/new2\n" +
		"unknown: 2 packages at 20s\n"
	if code != 0 || out != want {
		t.Fatalf("%d %q\n%s\nwant\n%s", code, errs, out, want)
	}
	if call.listDir != "mod" || !reflect.DeepEqual(call.patterns, []string{"./..."}) {
		t.Fatalf("go list called with %+v", call)
	}
}

func TestGotestGroupsFlags(t *testing.T) {
	call := fakeGotest(t, "", []string{"ex/a", "ex/b", "ex/c"})
	f := filepath.Join(t.TempDir(), "ex.json")
	tm := gotimes.New()
	at := time.Date(2026, 12, 7, 8, 0, 0, 0, time.UTC)
	tm.Add("ex/a", gotimes.Run{WallSecs: 200, Status: "ok", At: at})
	tm.Add("ex/b", gotimes.Run{WallSecs: 100.5, Status: "ok", At: at})
	if err := tm.Save(f); err != nil {
		t.Fatal(err)
	}
	code, out, errs := do(t, "gotest", "groups", "--times", f, "--budget", "5m", "--heavy", "150s", "--unknown", "30s", "./x/...")
	want := "gotest: times from " + f + " (last run 2026-12-07), budget 300s, total 331s\n" +
		"heavy 200s: ex/a\n" +
		"group 1 131s: ex/b ex/c\n" +
		"unknown: 1 packages at 30s\n"
	if code != 0 || out != want {
		t.Fatalf("%d %q\n%s\nwant\n%s", code, errs, out, want)
	}
	if !reflect.DeepEqual(call.patterns, []string{"./x/..."}) || call.listDir != "." {
		t.Fatalf("go list called with %+v", call)
	}
}

func TestGotestGroupsNoTimesYet(t *testing.T) {
	fakeGotest(t, "", []string{"ex/a", "ex/b", "ex/c", "ex/alone"})
	f := filepath.Join(t.TempDir(), "none.json")
	code, out, errs := do(t, "gotest", "groups", "--times", f, "--alone", "ex/alone")
	want := "gotest: no times yet (" + f + "): first run splits the packages in two\n" +
		"heavy 20s: ex/alone\n" +
		"group 1 40s: ex/a ex/b\n" +
		"group 2 20s: ex/c\n"
	if code != 1 || out != want {
		t.Fatalf("%d %q\n%s\nwant\n%s", code, errs, out, want)
	}
}

func TestGotestUsage(t *testing.T) {
	fakeGotest(t, "", []string{"ex/a"})
	for _, c := range [][]string{
		{"gotest"}, {"gotest", "nope"},
		{"gotest", "groups", "--budget", "soon"}, {"gotest", "groups", "--budget", "0s"},
		{"gotest", "groups", "--heavy", "-1s"}, {"gotest", "groups", "--nope"},
		{"gotest", "run"}, {"gotest", "run", "--for", "1s"}, {"gotest", "run", "--"},
		{"gotest", "run", "--for", "0s", "--", "./..."}, {"gotest", "run", "--for", "x", "--", "./..."},
		{"gotest", "run", "--nope", "--", "./..."}, {"gotest", "run", "./...", "--", "./..."},
	} {
		if code, _, errs := do(t, c...); code != 2 || !strings.HasPrefix(errs, "gotest") || !strings.Contains(errs, "usage") {
			t.Errorf("%v: code %d err=%q", c, code, errs)
		}
	}
}

// A go test that already exited is never turned into a cut by --for firing during the output grace:
// its own exit code stands (review of 1.24.0).
func TestGotestFollowExitBeatsLateStop(t *testing.T) {
	old := gotestGrace
	gotestGrace = 20 * time.Millisecond
	defer func() { gotestGrace = old }()
	for i := 0; i < 50; i++ {
		waited := make(chan error, 1)
		waited <- nil
		stop := make(chan time.Time, 1)
		stop <- time.Now()
		r := &gotestRun{lines: make(chan string), waited: waited}
		if !r.follow(stop) {
			t.Fatalf("try %d: follow = false (a cut) after go test exited", i)
		}
	}
}
