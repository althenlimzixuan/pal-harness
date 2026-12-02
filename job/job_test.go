package job

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fakeClock gives Wait a clock that only moves when it sleeps.
func fakeClock(o *WaitOptions) {
	t0 := time.Date(2026, 12, 2, 18, 0, 0, 0, time.UTC)
	o.Now = func() time.Time { return t0 }
	o.Sleep = func(d time.Duration) { t0 = t0.Add(d) }
	if o.Every == 0 {
		o.Every = 5 * time.Second
	}
}

func writeJob(t *testing.T, pid string, exit string, log string) string {
	t.Helper()
	l := filepath.Join(t.TempDir(), "build.log")
	if err := os.WriteFile(l, []byte(log), 0o644); err != nil {
		t.Fatal(err)
	}
	if pid != "" {
		if err := os.WriteFile(l+".pid", []byte(pid), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if exit != "" {
		if err := os.WriteFile(l+".exit", []byte(exit), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return l
}

func TestWaitDone(t *testing.T) {
	l := writeJob(t, "42\nnpm ci\n", "0\n", "a\nb\nc\n")
	o := WaitOptions{Log: l, For: time.Minute, Tail: 2, Alive: func(int) bool { return false }}
	fakeClock(&o)
	r, err := Wait(o)
	if err != nil || r.Status != Done || r.Code != 0 || r.Command != "npm ci" || r.Pid != 42 {
		t.Fatalf("%+v %v", r, err)
	}
	if strings.Join(r.Tail, "|") != "b|c" {
		t.Fatalf("tail %q", r.Tail)
	}
}

func TestWaitFailed(t *testing.T) {
	l := writeJob(t, "42\ngradlew assembleDebug\n", "3\n", "")
	o := WaitOptions{Log: l, For: time.Minute, Tail: 20, Alive: func(int) bool { return true }}
	fakeClock(&o)
	r, err := Wait(o)
	if err != nil || r.Status != Failed || r.Code != 3 {
		t.Fatalf("%+v %v", r, err)
	}
}

func TestWaitKilled(t *testing.T) {
	l := writeJob(t, "42\nnpm ci\n", "", "x\n")
	o := WaitOptions{Log: l, For: time.Minute, Tail: 20, Alive: func(int) bool { return false }}
	fakeClock(&o)
	r, err := Wait(o)
	if err != nil || r.Status != Killed {
		t.Fatalf("%+v %v", r, err)
	}
}

func TestWaitStillRunning(t *testing.T) {
	l := writeJob(t, "42\nnpm ci\n", "", "")
	o := WaitOptions{Log: l, For: 9 * time.Minute, Tail: 20, Alive: func(int) bool { return true }}
	fakeClock(&o)
	r, err := Wait(o)
	if err != nil || r.Status != Running {
		t.Fatalf("%+v %v", r, err)
	}
}

// An exit file written after the first look but before the pid is found dead is still a finished job.
func TestWaitExitWrittenBetweenChecks(t *testing.T) {
	l := writeJob(t, "42\nnpm ci\n", "", "")
	alive := func(int) bool {
		if err := os.WriteFile(l+".exit", []byte("0\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		return false
	}
	o := WaitOptions{Log: l, For: time.Minute, Tail: 20, Alive: alive}
	fakeClock(&o)
	r, err := Wait(o)
	if err != nil || r.Status != Done {
		t.Fatalf("%+v %v", r, err)
	}
}

// The job finishes while Wait sleeps.
func TestWaitFinishesLater(t *testing.T) {
	l := writeJob(t, "42\nnpm ci\n", "", "")
	o := WaitOptions{Log: l, For: time.Minute, Tail: 20, Alive: func(int) bool { return true }}
	fakeClock(&o)
	sleep := o.Sleep
	o.Sleep = func(d time.Duration) {
		sleep(d)
		_ = os.WriteFile(l+".exit", []byte("0\n"), 0o644)
	}
	r, err := Wait(o)
	if err != nil || r.Status != Done {
		t.Fatalf("%+v %v", r, err)
	}
}

func TestWaitNoSuchJob(t *testing.T) {
	l := writeJob(t, "", "", "")
	o := WaitOptions{Log: l, For: time.Minute, Alive: func(int) bool { return true }}
	fakeClock(&o)
	if _, err := Wait(o); err == nil {
		t.Fatal("no .pid: want an error")
	}
	if err := os.WriteFile(l+".pid", []byte("not a pid\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Wait(o); err == nil {
		t.Fatal("bad .pid: want an error")
	}
}

func TestTailLongLog(t *testing.T) {
	var b strings.Builder
	for i := 0; i < 20000; i++ {
		b.WriteString("line\n")
	}
	b.WriteString("last\r\n")
	l := writeJob(t, "", "", b.String())
	got := tail(l, 3)
	if len(got) != 3 || got[2] != "last" {
		t.Fatalf("%q", got)
	}
	if tail(filepath.Join(t.TempDir(), "none.log"), 3) != nil {
		t.Fatal("a missing log has no tail")
	}
}

func TestRunWritesLogAndExit(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("PAL_JOB_HELPER", "4")
	l := filepath.Join(t.TempDir(), "run.log")
	code := Run(l, t.TempDir(), []string{exe, "-test.run=^TestHelperCommand$"})
	if code != 4 {
		t.Fatalf("code %d", code)
	}
	b, _ := os.ReadFile(l)
	if !strings.Contains(string(b), "hello from the job") || !strings.Contains(string(b), "== job: exit 4 ==") {
		t.Fatalf("log %q", b)
	}
	e, _ := os.ReadFile(l + ".exit")
	if strings.TrimSpace(string(e)) != "4" {
		t.Fatalf("exit file %q", e)
	}
	if code := Run(l, t.TempDir(), []string{filepath.Join(t.TempDir(), "no-such-program")}); code != 127 {
		t.Fatalf("missing program: code %d", code)
	}
}

// TestHelperCommand is the command the jobs run in these tests: it prints a line and exits with
// PAL_JOB_HELPER's code.
func TestHelperCommand(t *testing.T) {
	v := os.Getenv("PAL_JOB_HELPER")
	if v == "" {
		t.Skip("helper only")
	}
	os.Stdout.WriteString("hello from the job\n")
	code := 0
	for _, c := range v {
		code = code*10 + int(c-'0')
	}
	os.Exit(code)
}
