package main

import (
	"bufio"
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/althenlimzixuan/pal-harness/gotimes"
)

// gotestCommand builds `go test <args>` in dir, gotestList runs `go list <patterns>` in dir and
// gotestCacheDir is the user cache folder the times file goes under; tests replace them.
var (
	gotestCommand = func(dir string, args []string) *exec.Cmd {
		c := exec.Command("go", append([]string{"test"}, args...)...)
		c.Dir = dir
		return c
	}
	gotestList = func(dir string, patterns []string) ([]string, error) {
		c := exec.Command("go", append([]string{"list"}, patterns...)...)
		c.Dir = dir
		var errb bytes.Buffer
		c.Stderr = &errb
		out, err := c.Output()
		if err != nil {
			return nil, fmt.Errorf("go list: %v: %s", err, strings.TrimSpace(errb.String()))
		}
		return strings.Fields(string(out)), nil
	}
	gotestCacheDir = os.UserCacheDir
)

// gotestGrace is how long gotest waits for output and exit after the process tree is ended.
var gotestGrace = 5 * time.Second

// runGotest runs `gotest groups`, `gotest run` and `gotest slow`.
func runGotest(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		return usageErr(stderr, "gotest takes groups, run or slow")
	}
	switch args[0] {
	case "groups":
		return runGotestGroups(args[1:], stdout, stderr)
	case "run":
		return runGotestRun(args[1:], stdout, stderr)
	case "slow":
		return runGotestSlow(args[1:], stdout, stderr)
	}
	return usageErr(stderr, "gotest: unknown subcommand "+args[0])
}

// gotestSecs prints seconds rounded to a whole number: "42s".
func gotestSecs(s float64) string { return fmt.Sprintf("%ds", int(math.Round(s))) }

// gotestTimesFile is --times, else <user cache>/pal-harness/gotimes/<module path>.json for the
// go.mod in dir or the nearest folder above it.
func gotestTimesFile(times, dir string) (string, error) {
	if times != "" {
		return times, nil
	}
	mod, err := gotestModule(dir)
	if err != nil {
		return "", err
	}
	cache, err := gotestCacheDir()
	if err != nil {
		return "", fmt.Errorf("no user cache folder (%v): pass --times <file>", err)
	}
	name := strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '.' || r == '-' || r == '_' {
			return r
		}
		return '_'
	}, mod)
	return filepath.Join(cache, "pal-harness", "gotimes", name+".json"), nil
}

// gotestModule is the module path of the go.mod in dir or the nearest folder above it.
func gotestModule(dir string) (string, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	for d := abs; ; d = filepath.Dir(d) {
		b, err := os.ReadFile(filepath.Join(d, "go.mod"))
		if err == nil {
			for _, l := range strings.Split(string(b), "\n") {
				l, _, _ = strings.Cut(l, "//")
				if f := strings.Fields(l); len(f) == 2 && f[0] == "module" {
					return strings.Trim(f[1], "\"`"), nil
				}
			}
			return "", fmt.Errorf("%s has no module line: pass --times <file>", filepath.Join(d, "go.mod"))
		}
		if filepath.Dir(d) == d {
			return "", fmt.Errorf("no go.mod in %s or above: pass --times <file>", dir)
		}
	}
}

// runGotestGroups prints the groups to run: 0 from the times file, 1 with no times yet (a fallback
// split), 2 usage or go list failing.
func runGotestGroups(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("gotest groups", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	timesArg := fs.String("times", "", "")
	budget := fs.Duration("budget", 400*time.Second, "")
	heavy := fs.Duration("heavy", 2*time.Minute, "")
	unknown := fs.Duration("unknown", 20*time.Second, "")
	dir := fs.String("dir", ".", "")
	var alone stringList
	fs.Var(&alone, "alone", "")
	if err := fs.Parse(args); err != nil {
		return usageErr(stderr, "gotest groups: "+err.Error())
	}
	if *budget <= 0 || *heavy <= 0 || *unknown < 0 {
		return usageErr(stderr, "gotest groups: --budget and --heavy must be above 0 and --unknown not below 0")
	}
	patterns := fs.Args()
	if len(patterns) == 0 {
		patterns = []string{"./..."}
	}
	file, err := gotestTimesFile(*timesArg, *dir)
	if err != nil {
		return fail(stderr, "gotest: %v", err)
	}
	pkgs, err := gotestList(*dir, patterns)
	if err != nil {
		return fail(stderr, "gotest: %v", err)
	}
	tm, err := gotimes.Load(file)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		fmt.Fprintf(stderr, "gotest: warning: %v\n", err)
	}
	if err != nil || len(tm.Pkgs) == 0 {
		fmt.Fprintf(stdout, "gotest: no times yet (%s): first run splits the packages in two\n", file)
		gotestPrintPlan(stdout, gotimes.Fallback(pkgs, *unknown, alone))
		return 1
	}
	p := gotimes.Pack(pkgs, tm, *budget, *heavy, *unknown, alone)
	fmt.Fprintf(stdout, "gotest: times from %s (last run %s), budget %s, total %s\n",
		file, tm.Last().Format("2006-01-02"), gotestSecs(budget.Seconds()), gotestSecs(p.Total))
	gotestPrintPlan(stdout, p)
	if p.Unknown > 0 {
		fmt.Fprintf(stdout, "unknown: %d packages at %s\n", p.Unknown, gotestSecs(unknown.Seconds()))
	}
	return 0
}

// gotestPrintPlan prints the heavy lines, then the group lines.
func gotestPrintPlan(w io.Writer, p gotimes.Plan) {
	for _, h := range p.Heavy {
		fmt.Fprintf(w, "heavy %s: %s\n", gotestSecs(h.Secs), h.Pkg)
	}
	for i, g := range p.Groups {
		names := make([]string, len(g))
		for j, it := range g {
			names[j] = it.Pkg
		}
		fmt.Fprintf(w, "group %d %s: %s\n", i+1, gotestSecs(gotimes.Sum(g)), strings.Join(names, " "))
	}
}

// gotestFlag splits a command-line flag into its name (no leading dashes) and value.
func gotestFlag(a string) (name, value string, hasValue bool) {
	name = strings.TrimPrefix(strings.TrimPrefix(a, "-"), "-")
	name, value, hasValue = strings.Cut(name, "=")
	return name, value, hasValue
}

// gotestNoRecord is why a run records no times ("" when it records): GOFLAGS without -p=1 (the
// walls would overlap), or a partial run.
func gotestNoRecord(goflags string, args []string) string {
	if !slices.Contains(strings.Fields(goflags), "-p=1") {
		return "GOFLAGS has no -p=1"
	}
	for _, a := range args {
		if a == "-args" || a == "--args" {
			break
		}
		if !strings.HasPrefix(a, "-") {
			continue
		}
		name, value, hasValue := gotestFlag(a)
		name = strings.TrimPrefix(name, "test.")
		switch {
		case name == "run" || name == "skip":
			return "partial run (-" + name + ")"
		case name == "short" && !(hasValue && value == "false"):
			return "partial run (-short)"
		}
	}
	return ""
}

// gotestBoolFlags are go test's and go build's flags that take no separate value.
var gotestBoolFlags = map[string]bool{
	"a": true, "asan": true, "benchmem": true, "cover": true, "failfast": true, "json": true,
	"linkshared": true, "msan": true, "n": true, "race": true, "short": true, "trimpath": true,
	"v": true, "work": true, "x": true, "i": true, "fullpath": true,
}

// gotestPackages is the package arguments among go test's args: what is not a flag or a flag's value.
func gotestPackages(args []string) []string {
	var pkgs []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "-args" || a == "--args" {
			break
		}
		if strings.HasPrefix(a, "-") {
			name, _, hasValue := gotestFlag(a)
			if !hasValue && !gotestBoolFlags[strings.TrimPrefix(name, "test.")] {
				i++
			}
			continue
		}
		pkgs = append(pkgs, a)
	}
	return pkgs
}

type gotestListed struct {
	pkgs []string
	err  error
}

// gotestRun is one `gotest run`: go test's output as it arrives, and what it records.
type gotestRun struct {
	stdout, stderr         io.Writer
	file, noRecord         string
	start                  time.Time
	rec                    *gotimes.Recorder
	lines                  <-chan string
	waited                 <-chan error
	waitErr                error
	exited                 bool
	listed                 <-chan gotestListed
	loadWarned, saveWarned bool
}

// runGotestRun runs go test, copies its output, records each package's time, and at --for ends the
// process tree: go test's exit code, 124 cut, 2 usage or a go test it cannot start.
func runGotestRun(args []string, stdout, stderr io.Writer) int {
	flagArgs, goArgs, ok := splitDash(args)
	fs := flag.NewFlagSet("gotest run", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	timesArg := fs.String("times", "", "")
	forArg := fs.Duration("for", 570*time.Second, "")
	dir := fs.String("dir", ".", "")
	if err := fs.Parse(flagArgs); err != nil {
		return usageErr(stderr, "gotest run: "+err.Error())
	}
	if !ok || len(goArgs) == 0 || fs.NArg() != 0 || *forArg <= 0 {
		return usageErr(stderr, "gotest run takes an optional --times, --for (above 0) and --dir, then -- and go test's flags and packages")
	}
	file, err := gotestTimesFile(*timesArg, *dir)
	if err != nil {
		return fail(stderr, "gotest: %v", err)
	}
	r := &gotestRun{stdout: stdout, stderr: stderr, file: file, noRecord: gotestNoRecord(os.Getenv("GOFLAGS"), goArgs)}
	listed := make(chan gotestListed, 1)
	r.listed = listed
	if r.noRecord == "" {
		go func() {
			pkgs, err := gotestList(*dir, gotestPackages(goArgs))
			listed <- gotestListed{pkgs, err}
		}()
	}

	c := gotestCommand(*dir, goArgs)
	gotestPrepare(c)
	pr, pw, err := os.Pipe()
	if err != nil {
		return fail(stderr, "gotest: %v", err)
	}
	defer pr.Close()
	c.Stdout, c.Stderr = pw, pw
	r.start = now()
	if err := c.Start(); err != nil {
		pw.Close()
		return fail(stderr, "gotest: cannot start go test: %v", err)
	}
	pw.Close()
	r.rec = gotimes.NewRecorder(now)
	done := make(chan struct{})
	defer close(done)
	lines := make(chan string)
	go func() {
		defer close(lines)
		br := bufio.NewReader(pr)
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
	waited := make(chan error, 1)
	go func() { waited <- c.Wait() }()
	r.lines, r.waited = lines, waited

	timer := time.NewTimer(*forArg)
	defer timer.Stop()
	if !r.follow(timer.C) {
		return r.cut(c.Process)
	}
	code := 0
	if r.waitErr != nil {
		var ee *exec.ExitError
		if !errors.As(r.waitErr, &ee) {
			fmt.Fprintf(stderr, "gotest: go test: %v\n", r.waitErr)
		}
		code = 1
		if ee != nil && ee.ExitCode() > 0 {
			code = ee.ExitCode()
		}
	}
	r.finish()
	return code
}

// follow copies and records go test's output until its output ends and it exits (true), or stop
// fires first (false). Output still open gotestGrace after the exit is left, and once go test has
// exited stop is no longer watched, so its own exit code stands.
func (r *gotestRun) follow(stop <-chan time.Time) bool {
	var grace <-chan time.Time
	for r.lines != nil || !r.exited {
		select {
		case l, more := <-r.lines:
			if !more {
				r.lines = nil
				continue
			}
			r.handle(l)
		case r.waitErr = <-r.waited:
			r.exited = true
			grace = time.After(gotestGrace)
			stop = nil
		case <-grace:
			r.lines = nil
		case <-stop:
			select {
			case r.waitErr = <-r.waited: // it exited as stop fired: not a cut
				r.exited = true
				grace = time.After(gotestGrace)
				stop = nil
			default:
				return false
			}
		}
	}
	return true
}

// handle copies one line to stdout unchanged and records a result line's run.
func (r *gotestRun) handle(l string) {
	io.WriteString(r.stdout, l)
	if res, run, ok := r.rec.Line(l); ok && run != nil && r.noRecord == "" {
		r.record(res.Pkg, *run)
	}
}

// record adds pkg's run to the times file as it stands now and writes it back.
func (r *gotestRun) record(pkg string, run gotimes.Run) {
	tm, err := gotimes.Load(r.file)
	if err != nil && !errors.Is(err, os.ErrNotExist) && !r.loadWarned {
		fmt.Fprintf(r.stderr, "gotest: warning: %v; starting it again\n", err)
		r.loadWarned = true
	}
	tm.Add(pkg, run)
	if err := tm.Save(r.file); err != nil && !r.saveWarned {
		fmt.Fprintf(r.stderr, "gotest: warning: cannot save the times: %v\n", err)
		r.saveWarned = true
	}
}

// finish prints why nothing was recorded, if so, then the last line.
func (r *gotestRun) finish() {
	if r.noRecord != "" {
		fmt.Fprintf(r.stdout, "gotest: times not recorded: %s\n", r.noRecord)
	}
	fmt.Fprintf(r.stdout, "gotest: %d packages, %s, times in %s\n",
		r.rec.Results(), gotestSecs(now().Sub(r.start).Seconds()), r.file)
}

// cut ends go test's process tree at --for, takes the output already written, records the first
// requested package with no result line as cut, and returns 124.
func (r *gotestRun) cut(p *os.Process) int {
	at := now().Sub(r.start)
	if err := gotestKill(p); err != nil {
		fmt.Fprintf(r.stderr, "gotest: warning: cannot end go test's process tree: %v\n", err)
	}
	if !r.follow(time.After(gotestGrace)) {
		fmt.Fprintf(r.stderr, "gotest: warning: go test still running or its output still open %s after the cut\n", gotestGrace)
	}
	pkg := ""
	if r.noRecord == "" {
		select {
		case l := <-r.listed:
			if l.err == nil {
				for _, p := range l.pkgs {
					if !r.rec.Seen(p) {
						pkg = p
						break
					}
				}
			}
		case <-time.After(gotestGrace):
		}
	}
	if pkg != "" {
		r.record(pkg, r.rec.Cut())
		fmt.Fprintf(r.stdout, "gotest: cut at %s: %s (recorded)\n", gotestSecs(at.Seconds()), pkg)
	} else {
		fmt.Fprintf(r.stdout, "gotest: cut at %s: no package recorded\n", gotestSecs(at.Seconds()))
	}
	r.finish()
	return 124
}
