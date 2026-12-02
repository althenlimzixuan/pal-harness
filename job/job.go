// Package job runs a long command (a native build, npm ci) detached from the caller, with its output
// in a log file, and waits on it in slices short enough for the Bash tool's foreground limit
// (devops_cicd.md, Long builds).
//
// Next to the log, Start writes <log>.pid (the wrapper's pid, then the command) and the wrapper writes
// <log>.exit (the command's exit code) when the command ends. A wrapper gone with no .exit was killed.
package job

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Status is how a job stands when Wait returns.
type Status int

const (
	// Done: the command exited 0.
	Done Status = iota
	// Failed: the command exited non-zero (Result.Code).
	Failed
	// Running: still running when the wait ended.
	Running
	// Killed: the wrapper is gone and left no exit code.
	Killed
)

// Result is what Wait found.
type Result struct {
	Status  Status
	Code    int
	Command string
	Pid     int
	Tail    []string
}

// WaitOptions configure Wait. Alive, Now and Sleep are the OS and the clock; tests replace them.
type WaitOptions struct {
	Log   string
	For   time.Duration
	Every time.Duration
	Tail  int
	Alive func(pid int) bool
	Now   func() time.Time
	Sleep func(time.Duration)
}

// StartOptions configure Start. Self is the argv prefix that runs this program (the wrapper is
// Self + "job run ..."); Alive tells whether an earlier job on the same log still runs.
type StartOptions struct {
	Log     string
	Dir     string
	Command []string
	Self    []string
	Alive   func(pid int) bool
}

// ErrNoJob is returned by Wait when the log has no readable .pid file.
var ErrNoJob = errors.New("no job")

func pidFile(log string) string  { return log + ".pid" }
func exitFile(log string) string { return log + ".exit" }

// readPid reads <log>.pid: the pid on line 1 and the command on line 2.
func readPid(log string) (int, string, error) {
	b, err := os.ReadFile(pidFile(log))
	if err != nil {
		return 0, "", fmt.Errorf("%w for %s (no %s)", ErrNoJob, log, filepath.Base(pidFile(log)))
	}
	first, rest, _ := strings.Cut(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n")
	pid, err := strconv.Atoi(strings.TrimSpace(first))
	if err != nil || pid <= 0 {
		return 0, "", fmt.Errorf("%w for %s (%s does not hold a pid)", ErrNoJob, log, filepath.Base(pidFile(log)))
	}
	cmd, _, _ := strings.Cut(rest, "\n")
	return pid, strings.TrimSpace(cmd), nil
}

// readExit reads <log>.exit; false when it is not there yet or not a number.
func readExit(log string) (int, bool) {
	b, err := os.ReadFile(exitFile(log))
	if err != nil {
		return 0, false
	}
	n, err := strconv.Atoi(strings.TrimSpace(string(b)))
	if err != nil {
		return 0, false
	}
	return n, true
}

// Wait waits until the job on o.Log ends, at most o.For, checking every o.Every.
func Wait(o WaitOptions) (Result, error) {
	pid, cmd, err := readPid(o.Log)
	if err != nil {
		return Result{}, err
	}
	r := Result{Command: cmd, Pid: pid}
	end := o.Now().Add(o.For)
	for {
		if code, ok := readExit(o.Log); ok {
			r.Code, r.Status = code, Done
			if code != 0 {
				r.Status = Failed
			}
			break
		}
		if !o.Alive(pid) {
			// The wrapper may have written .exit just before it ended: look once more.
			if code, ok := readExit(o.Log); ok {
				r.Code, r.Status = code, Done
				if code != 0 {
					r.Status = Failed
				}
			} else {
				r.Status = Killed
			}
			break
		}
		if !o.Now().Before(end) {
			r.Status = Running
			break
		}
		o.Sleep(min(o.Every, end.Sub(o.Now())))
	}
	r.Tail = tail(o.Log, o.Tail)
	return r, nil
}

// tailBytes is how much of the log's end tail reads.
const tailBytes = 64 << 10

// tail returns the last n lines of the file (CR dropped); nil when it cannot be read.
func tail(path string, n int) []string {
	if n <= 0 {
		return nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return nil
	}
	off := max(st.Size()-tailBytes, 0)
	b := make([]byte, st.Size()-off)
	if _, err := f.ReadAt(b, off); err != nil && err != io.EOF {
		return nil
	}
	lines := strings.Split(strings.TrimRight(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n"), "\n")
	if off > 0 && len(lines) > 1 {
		lines = lines[1:] // the first line is cut
	}
	if len(lines) == 1 && lines[0] == "" {
		return []string{}
	}
	return lines[max(len(lines)-n, 0):]
}

// Start launches the wrapper detached and writes <log>.pid. The note is non-empty when the wrapper
// could not leave the caller's job object (Windows) and may stop with the caller.
func Start(o StartOptions) (pid int, note string, err error) {
	if len(o.Command) == 0 {
		return 0, "", errors.New("no command")
	}
	log, err := filepath.Abs(o.Log)
	if err != nil {
		return 0, "", err
	}
	if st, err := os.Stat(filepath.Dir(log)); err != nil || !st.IsDir() {
		return 0, "", fmt.Errorf("the log's folder %s does not exist", filepath.Dir(log))
	}
	dir, err := filepath.Abs(o.Dir)
	if err != nil {
		return 0, "", err
	}
	if old, _, err := readPid(log); err == nil {
		if _, done := readExit(log); !done && o.Alive(old) {
			return 0, "", fmt.Errorf("a job is still running on %s (pid %d)", log, old)
		}
	}
	if err := os.Remove(exitFile(log)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return 0, "", err
	}
	args := append(append(append([]string{}, o.Self[1:]...), "job", "run", "--log", log, "--dir", dir, "--"), o.Command...)
	c, note, err := startDetached(o.Self[0], args, dir)
	if err != nil {
		return 0, "", fmt.Errorf("cannot start the job: %w", err)
	}
	pid = c.Process.Pid
	_ = c.Process.Release()
	body := strconv.Itoa(pid) + "\n" + strings.Join(o.Command, " ") + "\n"
	if err := os.WriteFile(pidFile(log), []byte(body), 0o644); err != nil {
		return 0, "", err
	}
	return pid, note, nil
}

// Run is the wrapper: it runs the command in dir with its output appended to log, then writes
// <log>.exit. It returns the command's exit code (127 when it cannot start).
func Run(log, dir string, command []string) int {
	f, err := os.OpenFile(log, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		writeExit(log, 127)
		return 127
	}
	defer f.Close()
	fmt.Fprintf(f, "== job: %s started %s ==\n", strings.Join(command, " "), time.Now().Format("2006-01-02 15:04:05"))
	c := exec.Command(command[0], command[1:]...)
	c.Dir, c.Stdout, c.Stderr = dir, f, f
	code := 0
	if err := c.Run(); err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			code = ee.ExitCode()
		} else {
			fmt.Fprintf(f, "job: cannot start: %v\n", err)
			code = 127
		}
	}
	fmt.Fprintf(f, "== job: exit %d ==\n", code)
	writeExit(log, code)
	return code
}

// writeExit writes <log>.exit whole: a temporary file renamed into place.
func writeExit(log string, code int) {
	tmp := exitFile(log) + ".tmp"
	if err := os.WriteFile(tmp, []byte(strconv.Itoa(code)+"\n"), 0o644); err != nil {
		return
	}
	_ = os.Rename(tmp, exitFile(log))
}
