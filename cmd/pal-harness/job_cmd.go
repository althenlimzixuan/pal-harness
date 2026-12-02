package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/althenlimzixuan/pal-harness/job"
)

// jobSelf is the argv prefix that runs this program as the job wrapper, and jobEvery how often
// job wait checks; tests replace them.
var (
	jobSelf = func() ([]string, error) {
		exe, err := os.Executable()
		return []string{exe}, err
	}
	jobEvery = 5 * time.Second
)

// runJob runs `job start`, `job wait` and the wrapper `job run`.
func runJob(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		return usageErr(stderr, "job takes start, wait or run")
	}
	switch args[0] {
	case "start":
		return runJobStart(args[1:], stdout, stderr)
	case "wait":
		return runJobWait(args[1:], stdout, stderr)
	case "run":
		return runJobRun(args[1:], stderr)
	}
	return usageErr(stderr, "job: unknown subcommand "+args[0])
}

// splitDash splits args at the first "--": the flags before it and the command after it.
func splitDash(args []string) ([]string, []string, bool) {
	for i, a := range args {
		if a == "--" {
			return args[:i], args[i+1:], true
		}
	}
	return args, nil, false
}

// runJobStart starts the command detached: 0 started, 2 usage, a job still running on the log, or a
// command it cannot start.
func runJobStart(args []string, stdout, stderr io.Writer) int {
	flagArgs, command, ok := splitDash(args)
	fs := flag.NewFlagSet("job start", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	logArg := fs.String("log", "", "")
	dir := fs.String("dir", ".", "")
	if err := fs.Parse(flagArgs); err != nil {
		return usageErr(stderr, "job start: "+err.Error())
	}
	if *logArg == "" || !ok || len(command) == 0 || fs.NArg() != 0 {
		return usageErr(stderr, "job start takes --log <file>, an optional --dir, then -- and the command")
	}
	self, err := jobSelf()
	if err != nil {
		fmt.Fprintf(stderr, "job start: cannot find this program: %v\n", err)
		return 2
	}
	pid, note, err := job.Start(job.StartOptions{Log: *logArg, Dir: *dir, Command: command, Self: self, Alive: job.Alive})
	if err != nil {
		fmt.Fprintf(stderr, "job start: %v\n", err)
		return 2
	}
	fmt.Fprintf(stdout, "job: started %d, log %s\n", pid, *logArg)
	if note != "" {
		fmt.Fprintf(stdout, "job: note: %s\n", note)
	}
	return 0
}

// runJobWait waits on a job: 0 exit 0, 1 a non-zero exit, 3 still running, 4 killed, 2 usage or no job.
func runJobWait(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("job wait", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	forArg := fs.Duration("for", 9*time.Minute, "")
	tailArg := fs.Int("tail", 20, "")
	if err := fs.Parse(args); err != nil {
		return usageErr(stderr, "job wait: "+err.Error())
	}
	if fs.NArg() != 1 || *forArg < 0 || *tailArg < 0 {
		return usageErr(stderr, "job wait takes an optional --for and --tail, then the log file")
	}
	log := fs.Arg(0)
	r, err := job.Wait(job.WaitOptions{Log: log, For: *forArg, Every: jobEvery, Tail: *tailArg,
		Alive: job.Alive, Now: now, Sleep: time.Sleep})
	if err != nil {
		fmt.Fprintf(stderr, "job wait: %v\n", err)
		return 2
	}
	for _, l := range r.Tail {
		fmt.Fprintln(stdout, l)
	}
	switch r.Status {
	case job.Done:
		fmt.Fprintf(stdout, "job: %s exit 0\n", r.Command)
		return 0
	case job.Failed:
		fmt.Fprintf(stdout, "job: %s exit %d\n", r.Command, r.Code)
		return 1
	case job.Running:
		fmt.Fprintf(stdout, "job: %s still running after %s (pid %d); run job wait again\n", r.Command, *forArg, r.Pid)
		return 3
	}
	fmt.Fprintf(stdout, "job: %s ended with no exit code (killed): a run cut short by low memory\n", r.Command)
	return 4
}

// runJobRun is the wrapper job start launches: it runs the command and writes the exit file.
func runJobRun(args []string, stderr io.Writer) int {
	flagArgs, command, ok := splitDash(args)
	fs := flag.NewFlagSet("job run", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	logArg := fs.String("log", "", "")
	dir := fs.String("dir", ".", "")
	if err := fs.Parse(flagArgs); err != nil || *logArg == "" || !ok || len(command) == 0 {
		return usageErr(stderr, "job run is started by job start: --log <file> --dir <dir> -- <command>")
	}
	return job.Run(*logArg, *dir, command)
}
