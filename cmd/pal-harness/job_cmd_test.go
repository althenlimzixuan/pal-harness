package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// jobTestSelf makes job start launch this test binary as the wrapper (TestJobWrapperProcess).
func jobTestSelf(t *testing.T) {
	t.Helper()
	old, oldEvery := jobSelf, jobEvery
	jobSelf = func() ([]string, error) {
		return []string{os.Args[0], "-test.run=^TestJobWrapperProcess$", "--"}, nil
	}
	jobEvery = 50 * time.Millisecond
	t.Setenv("PAL_JOB_WRAPPER", "1")
	t.Cleanup(func() { jobSelf, jobEvery = old, oldEvery })
}

// TestJobWrapperProcess is the wrapper job start launches in these tests: it runs `job run` with the
// arguments after "--".
func TestJobWrapperProcess(t *testing.T) {
	if os.Getenv("PAL_JOB_WRAPPER") != "1" {
		t.Skip("wrapper only")
	}
	args := os.Args
	for i, a := range args {
		if a == "--" {
			args = args[i+1:]
			break
		}
	}
	os.Exit(run(args, os.Stdout, os.Stderr))
}

// TestJobHelperCommand is the command the jobs run: it prints a line and exits with PAL_JOB_EXIT.
func TestJobHelperCommand(t *testing.T) {
	v := os.Getenv("PAL_JOB_EXIT")
	if v == "" {
		t.Skip("helper only")
	}
	if d := os.Getenv("PAL_JOB_SLEEP"); d != "" {
		p, _ := time.ParseDuration(d)
		time.Sleep(p)
	}
	os.Stdout.WriteString("hello from the job\n")
	code, _ := strconv.Atoi(v)
	os.Exit(code)
}

func helperCommand() []string {
	return []string{os.Args[0], "-test.run=^TestJobHelperCommand$"}
}

func TestJobStartAndWait(t *testing.T) {
	jobTestSelf(t)
	t.Setenv("PAL_JOB_EXIT", "0")
	l := filepath.Join(t.TempDir(), "build.log")
	code, out, errs := do(t, append([]string{"job", "start", "--log", l, "--"}, helperCommand()...)...)
	if code != 0 || !strings.HasPrefix(out, "job: started ") || !strings.Contains(out, "log "+l) {
		t.Fatalf("start: %d %q %q", code, out, errs)
	}
	code, out, errs = do(t, "job", "wait", "--for", "60s", l)
	if code != 0 || !strings.Contains(out, "hello from the job") || !strings.Contains(out, "exit 0\n") {
		t.Fatalf("wait: %d %q %q", code, out, errs)
	}
}

func TestJobFailedCommand(t *testing.T) {
	jobTestSelf(t)
	t.Setenv("PAL_JOB_EXIT", "3")
	l := filepath.Join(t.TempDir(), "build.log")
	if code, out, errs := do(t, append([]string{"job", "start", "--log", l, "--"}, helperCommand()...)...); code != 0 {
		t.Fatalf("start: %d %q %q", code, out, errs)
	}
	code, out, _ := do(t, "job", "wait", "--for", "60s", l)
	if code != 1 || !strings.Contains(out, "exit 3\n") {
		t.Fatalf("wait: %d %q", code, out)
	}
}

func TestJobStillRunningAndRefused(t *testing.T) {
	jobTestSelf(t)
	t.Setenv("PAL_JOB_EXIT", "0")
	t.Setenv("PAL_JOB_SLEEP", "3s")
	l := filepath.Join(t.TempDir(), "build.log")
	if code, out, errs := do(t, append([]string{"job", "start", "--log", l, "--"}, helperCommand()...)...); code != 0 {
		t.Fatalf("start: %d %q %q", code, out, errs)
	}
	code, out, _ := do(t, "job", "wait", "--for", "200ms", l)
	if code != 3 || !strings.Contains(out, "still running after 200ms") {
		t.Fatalf("wait: %d %q", code, out)
	}
	code, _, errs := do(t, append([]string{"job", "start", "--log", l, "--"}, helperCommand()...)...)
	if code != 2 || !strings.Contains(errs, "still running") {
		t.Fatalf("second start: %d %q", code, errs)
	}
	if code, out, _ := do(t, "job", "wait", "--for", "60s", l); code != 0 {
		t.Fatalf("final wait: %d %q", code, out)
	}
}

func TestJobUsage(t *testing.T) {
	l := filepath.Join(t.TempDir(), "x.log")
	for _, c := range [][]string{
		{"job"}, {"job", "nope"}, {"job", "start", "--", "x"}, {"job", "start", "--log", l},
		{"job", "start", "--log", filepath.Join(t.TempDir(), "missing", "x.log"), "--", "x"},
		{"job", "wait"}, {"job", "wait", "--for", "soon", l}, {"job", "wait", "--tail", "-1", l},
		{"job", "wait", l},
	} {
		if code, _, errs := do(t, c...); code != 2 || errs == "" {
			t.Errorf("%v: code %d err=%q", c, code, errs)
		}
	}
}
