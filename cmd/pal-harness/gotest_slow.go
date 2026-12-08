package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"slices"
	"strings"
	"time"
)

// gotestEvent is one line of go test -json.
type gotestEvent struct {
	Action, Package, Test, Output string
	Elapsed                       float64
}

// gotestSlowTest is one top-level test: whether it paused (t.Parallel), ended, failed, and its time.
type gotestSlowTest struct {
	name                   string
	parallel, done, failed bool
	secs                   float64
}

// gotestSlow is one `gotest slow`: go test -json's output as it arrives, and the tests it names.
type gotestSlow struct {
	stderr  io.Writer
	tests   []*gotestSlowTest
	byName  map[string]*gotestSlowTest
	pkgOut  []string
	lines   <-chan string
	waited  <-chan error
	waitErr error
	exited  bool
}

// runGotestSlow runs `go test -count=1 -json <package>` and prints its slowest top-level tests:
// 0 go test passed, 1 a test failed or go test exited non-zero, 2 usage or a go test it cannot
// start, 124 cut at --for.
func runGotestSlow(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("gotest slow", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	dir := fs.String("dir", ".", "")
	top := fs.Int("top", 25, "")
	minArg := fs.Duration("min", time.Second, "")
	forArg := fs.Duration("for", 570*time.Second, "")
	if err := fs.Parse(args); err != nil {
		return usageErr(stderr, "gotest slow: "+err.Error())
	}
	if fs.NArg() == 1 && strings.Contains(fs.Arg(0), "...") {
		return usageErr(stderr, "gotest slow takes one package, not a pattern")
	}
	if fs.NArg() != 1 || *top <= 0 || *minArg < 0 || *forArg <= 0 {
		return usageErr(stderr, "gotest slow takes an optional --dir, --top (above 0), --min (not below 0) and --for (above 0), then one package")
	}
	pkg := fs.Arg(0)

	c := gotestCommand(*dir, []string{"-count=1", "-json", pkg})
	gotestPrepare(c)
	pr, pw, err := os.Pipe()
	if err != nil {
		return fail(stderr, "gotest: %v", err)
	}
	defer pr.Close()
	c.Stdout, c.Stderr = pw, pw
	start := now()
	if err := c.Start(); err != nil {
		pw.Close()
		return fail(stderr, "gotest: cannot start go test: %v", err)
	}
	pw.Close()
	done := make(chan struct{})
	defer close(done)
	s := &gotestSlow{stderr: stderr, byName: map[string]*gotestSlowTest{}}
	s.lines = gotestLines(pr, done)
	waited := make(chan error, 1)
	go func() { waited <- c.Wait() }()
	s.waited = waited

	timer := time.NewTimer(*forArg)
	defer timer.Stop()
	if !s.follow(timer.C) {
		at := now().Sub(start)
		if err := gotestKill(c.Process); err != nil {
			fmt.Fprintf(stderr, "gotest: warning: cannot end go test's process tree: %v\n", err)
		}
		if !s.follow(time.After(gotestGrace)) {
			fmt.Fprintf(stderr, "gotest: warning: go test still running or its output still open %s after the cut\n", gotestGrace)
		}
		s.report(stdout, pkg, *top, *minArg, false)
		fmt.Fprintf(stdout, "gotest slow: cut at %s\n", gotestSecs(at.Seconds()))
		return 124
	}
	code := 0
	if s.waitErr != nil {
		var ee *exec.ExitError
		if !errors.As(s.waitErr, &ee) {
			fmt.Fprintf(stderr, "gotest: go test: %v\n", s.waitErr)
		}
		code = 1
	}
	s.report(stdout, pkg, *top, *minArg, code != 0 && !s.anyFailed())
	if code == 0 && s.anyFailed() {
		code = 1
	}
	return code
}

// gotestLines sends each line read from r until r ends or done closes.
func gotestLines(r io.Reader, done <-chan struct{}) <-chan string {
	lines := make(chan string)
	go func() {
		defer close(lines)
		br := bufio.NewReader(r)
		for {
			l, err := br.ReadString('\n')
			if l != "" {
				select {
				case lines <- l:
				case <-done:
					return
				}
			}
			if err != nil {
				return
			}
		}
	}()
	return lines
}

// follow takes go test's output until it ends and go test exits (true), or stop fires first
// (false), with the same grace and exit-wins rules as gotestRun.follow.
func (s *gotestSlow) follow(stop <-chan time.Time) bool {
	var grace <-chan time.Time
	for s.lines != nil || !s.exited {
		select {
		case l, more := <-s.lines:
			if !more {
				s.lines = nil
				continue
			}
			s.line(l)
		case s.waitErr = <-s.waited:
			s.exited = true
			grace = time.After(gotestGrace)
			stop = nil
		case <-grace:
			s.lines = nil
		case <-stop:
			select {
			case s.waitErr = <-s.waited:
				s.exited = true
				grace = time.After(gotestGrace)
				stop = nil
			default:
				return false
			}
		}
	}
	return true
}

// line takes one line of go test -json: a line that is not JSON goes to stderr unchanged, a
// package's output is kept, and a top-level test's pause and result are noted.
func (s *gotestSlow) line(l string) {
	var e gotestEvent
	if err := json.Unmarshal([]byte(l), &e); err != nil {
		io.WriteString(s.stderr, l)
		return
	}
	if e.Test == "" {
		if e.Output != "" {
			s.pkgOut = append(s.pkgOut, e.Output)
		}
		return
	}
	if strings.Contains(e.Test, "/") {
		return
	}
	t := s.byName[e.Test]
	if t == nil {
		t = &gotestSlowTest{name: e.Test}
		s.byName[e.Test] = t
		s.tests = append(s.tests, t)
	}
	switch e.Action {
	case "pause":
		t.parallel = true
	case "pass", "fail", "skip":
		t.done, t.failed, t.secs = true, e.Action == "fail", e.Elapsed
	}
}

func (s *gotestSlow) anyFailed() bool {
	return slices.ContainsFunc(s.tests, func(t *gotestSlowTest) bool { return t.failed })
}

// report prints the package's output when asked (a build error), the slow lines, the summary line
// and each failed test.
func (s *gotestSlow) report(w io.Writer, pkg string, top int, minDur time.Duration, pkgOut bool) {
	if pkgOut {
		for _, o := range s.pkgOut {
			io.WriteString(w, o)
		}
	}
	var ended []*gotestSlowTest
	parallel, total := 0, 0.0
	for _, t := range s.tests {
		if t.parallel {
			parallel++
		}
		if t.done {
			ended = append(ended, t)
			total += t.secs
		}
	}
	slices.SortStableFunc(ended, func(a, b *gotestSlowTest) int {
		switch {
		case a.secs > b.secs:
			return -1
		case a.secs < b.secs:
			return 1
		}
		return 0
	})
	n, sum := 0, 0.0
	for _, t := range ended {
		if n == top || t.secs < minDur.Seconds() {
			break
		}
		kind := "serial"
		if t.parallel {
			kind = "parallel"
		}
		fmt.Fprintf(w, "slow %.1fs %s %s\n", t.secs, kind, t.name)
		n++
		sum += t.secs
	}
	if n == 0 {
		fmt.Fprintf(w, "gotest slow: %s: %d tests, %d parallel, none over %s, total %.1fs\n",
			pkg, len(s.tests), parallel, minDur, total)
	} else {
		pct := 0
		if total > 0 {
			pct = int(math.Round(100 * sum / total))
		}
		fmt.Fprintf(w, "gotest slow: %s: %d tests, %d parallel, top %d = %.1fs of %.1fs (%d%%)\n",
			pkg, len(s.tests), parallel, n, sum, total, pct)
	}
	for _, t := range s.tests {
		if t.failed {
			fmt.Fprintf(w, "fail %s\n", t.name)
		}
	}
}
