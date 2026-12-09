package main

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/althenlimzixuan/pal-harness/job"
)

// slowEv is one go test -json line for a test: action, test name and elapsed seconds.
func slowEv(action, test string, elapsed float64) string {
	return `{"Action":"` + action + `","Package":"ex/a","Test":"` + test + `","Elapsed":` +
		strconv.FormatFloat(elapsed, 'f', -1, 64) + "}\n"
}

// slowOut is one go test -json output line with no test.
func slowOut(text string) string {
	return `{"Action":"output","Package":"ex/a","Output":"` + text + `\n"}` + "\n"
}

func TestGotestSlowListsSlowestFirst(t *testing.T) {
	script := slowEv("run", "TestA", 0) + slowEv("pass", "TestA", 1.2) +
		slowEv("run", "TestB", 0) + slowEv("run", "TestB/sub", 0) + slowEv("pass", "TestB/sub", 50) +
		slowEv("pass", "TestB", 11.7) +
		"warning: not json\n" +
		slowEv("pass", "TestC", 3.14) + slowEv("pass", "TestD", 0.2) +
		slowOut("ok  \\tex/a\\t16.3s") + `{"Action":"pass","Package":"ex/a","Elapsed":16.3}` + "\n"
	fakeGotest(t, script, nil)
	code, out, errs := do(t, "gotest", "slow", "./x")
	want := "slow 11.7s serial TestB\n" +
		"slow 3.1s serial TestC\n" +
		"slow 1.2s serial TestA\n" +
		"gotest slow: ./x: 4 tests, 0 parallel, top 3 = 16.0s of 16.2s (99%)\n"
	if code != 0 || out != want || errs != "warning: not json\n" {
		t.Fatalf("%d %q\n%s\nwant\n%s", code, errs, out, want)
	}
}

func TestGotestSlowMarksParallel(t *testing.T) {
	script := slowEv("run", "TestP", 0) + slowEv("pause", "TestP", 0) +
		slowEv("run", "TestS", 0) + slowEv("pass", "TestS", 2) +
		slowEv("cont", "TestP", 0) + slowEv("pass", "TestP", 3.1)
	fakeGotest(t, script, nil)
	code, out, errs := do(t, "gotest", "slow", "./x")
	want := "slow 3.1s parallel TestP\n" +
		"slow 2.0s serial TestS\n" +
		"gotest slow: ./x: 2 tests, 1 parallel, top 2 = 5.1s of 5.1s (100%)\n"
	if code != 0 || out != want {
		t.Fatalf("%d %q\n%s\nwant\n%s", code, errs, out, want)
	}
}

func TestGotestSlowTopAndMin(t *testing.T) {
	script := slowEv("pass", "TestA", 5) + slowEv("pass", "TestB", 4) +
		slowEv("skip", "TestC", 3) + slowEv("pass", "TestD", 0.5)
	fakeGotest(t, script, nil)
	code, out, errs := do(t, "gotest", "slow", "--top", "2", "--min", "1s", "./x")
	want := "slow 5.0s serial TestA\n" +
		"slow 4.0s serial TestB\n" +
		"gotest slow: ./x: 4 tests, 0 parallel, top 2 = 9.0s of 12.5s (72%)\n"
	if code != 0 || out != want {
		t.Fatalf("%d %q\n%s\nwant\n%s", code, errs, out, want)
	}
	code, out, errs = do(t, "gotest", "slow", "--min", "10s", "./x")
	want = "gotest slow: ./x: 4 tests, 0 parallel, none over 10s, total 12.5s\n"
	if code != 0 || out != want {
		t.Fatalf("%d %q\n%s\nwant\n%s", code, errs, out, want)
	}
}

func TestGotestSlowFailedTestExit1(t *testing.T) {
	script := slowEv("run", "TestA", 0) + slowEv("fail", "TestA", 2.5) +
		slowEv("run", "TestB", 0) + slowEv("pass", "TestB", 1.5) +
		slowOut("FAIL\\tex/a\\t4.0s") + `{"Action":"fail","Package":"ex/a","Elapsed":4}` + "\nexit 1\n"
	fakeGotest(t, script, nil)
	code, out, errs := do(t, "gotest", "slow", "./x")
	want := "slow 2.5s serial TestA\n" +
		"slow 1.5s serial TestB\n" +
		"gotest slow: ./x: 2 tests, 0 parallel, top 2 = 4.0s of 4.0s (100%)\n" +
		"fail TestA\n"
	if code != 1 || out != want {
		t.Fatalf("%d %q\n%s\nwant\n%s", code, errs, out, want)
	}
}

func TestGotestSlowBuildErrorPrintsOutput(t *testing.T) {
	script := `{"ImportPath":"ex/a [ex/a.test]","Action":"build-output","Output":"# ex/a\n"}` + "\n" +
		`{"ImportPath":"ex/a [ex/a.test]","Action":"build-output","Output":"a.go:3:1: syntax error\n"}` + "\n" +
		`{"Action":"start","Package":"ex/a"}` + "\n" +
		slowOut("FAIL\\tex/a [build failed]") +
		`{"Action":"fail","Package":"ex/a","Elapsed":0,"FailedBuild":"ex/a [ex/a.test]"}` + "\nexit 1\n"
	fakeGotest(t, script, nil)
	code, out, errs := do(t, "gotest", "slow", "./x")
	want := "# ex/a\n" +
		"a.go:3:1: syntax error\n" +
		"FAIL\tex/a [build failed]\n" +
		"gotest slow: ./x: 0 tests, 0 parallel, none over 1s, total 0.0s\n"
	if code != 1 || out != want {
		t.Fatalf("%d %q\n%s\nwant\n%s", code, errs, out, want)
	}
}

func TestGotestSlowUsage(t *testing.T) {
	call := fakeGotest(t, "", nil)
	for _, c := range [][]string{
		{"gotest", "slow"}, {"gotest", "slow", "./a", "./b"},
		{"gotest", "slow", "--top", "0", "./x"}, {"gotest", "slow", "--top", "-1", "./x"},
		{"gotest", "slow", "--min", "-1s", "./x"}, {"gotest", "slow", "--for", "0s", "./x"},
		{"gotest", "slow", "--for", "x", "./x"}, {"gotest", "slow", "--nope", "./x"},
	} {
		if code, _, errs := do(t, c...); code != 2 || !strings.HasPrefix(errs, "gotest slow") || !strings.Contains(errs, "usage") {
			t.Errorf("%v: code %d err=%q", c, code, errs)
		}
	}
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"gotest", "slow", "./..."}, "gotest slow takes one package, not a pattern\n"},
		{[]string{"gotest", "slow", "./cmd/..."}, "gotest slow takes one package, not a pattern\n"},
		{[]string{"gotest"}, "gotest takes groups, run or slow\n"},
	} {
		if code, _, errs := do(t, c.args...); code != 2 || !strings.HasPrefix(errs, c.want) || !strings.Contains(errs, "usage") {
			t.Errorf("%v: code %d err=%q", c.args, code, errs)
		}
	}
	if call.args != nil {
		t.Fatalf("go test called with %v", call.args)
	}
}

// --for ends the whole process tree, prints what was collected and exits 124.
func TestGotestSlowCut(t *testing.T) {
	pids := filepath.Join(t.TempDir(), "pids")
	t.Setenv("PAL_GOTEST_PIDS", pids)
	script := slowEv("run", "TestA", 0) + slowEv("pass", "TestA", 1.5) + slowEv("run", "TestB", 0) +
		"child\nsleep 30s\n" + slowEv("pass", "TestB", 30)
	fakeGotest(t, script, nil)
	start := time.Now()
	code, out, errs := do(t, "gotest", "slow", "--for", "2s", "./x")
	want := "slow 1.5s serial TestA\n" +
		"gotest slow: ./x: 2 tests, 0 parallel, top 1 = 1.5s of 1.5s (100%)\n" +
		"gotest slow: cut at 2s\n"
	if code != 124 || out != want {
		t.Fatalf("%d %q\n%s\nwant\n%s", code, errs, out, want)
	}
	if took := time.Since(start); took > 10*time.Second {
		t.Fatalf("cut took %v", took)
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

// slow never reads or writes the times file: a -count=1 run of one package would skew gotest groups.
func TestGotestSlowRecordsNoTimes(t *testing.T) {
	t.Setenv("GOFLAGS", "-p=1")
	fakeGotest(t, slowEv("pass", "TestA", 1.5), []string{"ex/a"})
	mod := t.TempDir()
	write(t, mod, "go.mod", "module example.com/ex\n\ngo 1.26\n")
	code, out, errs := do(t, "gotest", "slow", "--dir", mod, ".")
	if code != 0 || !strings.HasPrefix(out, "slow 1.5s serial TestA\n") {
		t.Fatalf("%d %q %q", code, out, errs)
	}
	cache, _ := gotestCacheDir()
	if _, err := os.Stat(cache); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("something written under the cache folder %s (%v)", cache, err)
	}
}

func TestGotestSlowPassesJSONFlags(t *testing.T) {
	call := fakeGotest(t, slowEv("pass", "TestA", 1.5), nil)
	code, out, errs := do(t, "gotest", "slow", "--dir", "mod", "./cmd/x")
	if code != 0 || out == "" {
		t.Fatalf("%d %q %q", code, out, errs)
	}
	if call.dir != "mod" || !reflect.DeepEqual(call.args, []string{"-count=1", "-json", "./cmd/x"}) {
		t.Fatalf("go test called with %+v", call)
	}
}
