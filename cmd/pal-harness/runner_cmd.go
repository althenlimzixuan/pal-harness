package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// runnerService is one GitHub Actions runner service on this PC and its runner folder.
type runnerService struct {
	Service string // like actions.runner.owner-repo.pal-pc-2; empty when given by --dir
	Dir     string
}

var errNotWindows = errors.New("not Windows")

// runnerQuery lists the services whose data names RunnerService.exe; tests replace it.
var runnerQuery = func() (string, error) {
	if runtime.GOOS != "windows" {
		return "", errNotWindows
	}
	out, err := exec.Command("reg", "query", `HKLM\SYSTEM\CurrentControlSet\Services`,
		"/s", "/f", "RunnerService.exe", "/d").Output()
	if err != nil && !strings.Contains(string(out), "End of search") {
		return "", err
	}
	return string(out), nil // reg exits 1 when nothing matches
}

// parseRunnerServices reads `reg query` output: each service key whose ImagePath is a
// runner's bin\RunnerService.exe, with the runner folder (the parent of bin).
func parseRunnerServices(out string) []runnerService {
	var found []runnerService
	key := ""
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.HasPrefix(line, "HKEY_") {
			key = line[strings.LastIndex(line, `\`)+1:]
			continue
		}
		fields := strings.Fields(line)
		if key == "" || len(fields) < 3 || !strings.EqualFold(fields[0], "ImagePath") {
			continue
		}
		_, value, ok := strings.Cut(line, fields[1])
		if !ok {
			continue
		}
		value = strings.Trim(strings.TrimSpace(value), `"`)
		const tail = `\bin\runnerservice.exe`
		if i := strings.LastIndex(strings.ToLower(value), tail); i > 0 && i+len(tail) == len(value) {
			found = append(found, runnerService{Service: key, Dir: value[:i]})
		}
	}
	return found
}

// runRunner checks that each runner's .env puts Git Bash first on PATH (devops_cicd.md,
// **Self-hosted runners**): 0 every runner is fine or there is none, 1 one needs the fix,
// 2 usage or an unreadable service list. It prints only the first PATH entry, never the rest.
func runRunner(args []string, stdout, stderr io.Writer) int {
	const want = "expected: runner check [--dir <runner folder>]..."
	if len(args) == 0 || args[0] != "check" {
		return usageErr(stderr, want)
	}
	fs := flag.NewFlagSet("runner check", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var dirs stringList
	fs.Var(&dirs, "dir", "")
	if err := fs.Parse(args[1:]); err != nil {
		return usageErr(stderr, "runner check: "+err.Error())
	}
	if fs.NArg() > 0 {
		return usageErr(stderr, "runner check takes no arguments: give runner folders with --dir")
	}
	var runners []runnerService
	for _, d := range dirs {
		runners = append(runners, runnerService{Dir: d})
	}
	if len(runners) == 0 {
		out, err := runnerQuery()
		switch {
		case errors.Is(err, errNotWindows):
			return usageErr(stderr, "runner check: runner services are found on Windows only; give --dir <runner folder>")
		case err != nil:
			return fail(stderr, "runner check: cannot read the service list: %v", err)
		}
		runners = parseRunnerServices(out)
		if len(runners) == 0 {
			fmt.Fprintln(stdout, "runner check: no runner services on this PC")
			return 0
		}
	}
	bad := 0
	for _, r := range runners {
		name := runnerName(r.Dir)
		fault := runnerFault(r.Dir)
		if fault == "" {
			fmt.Fprintf(stdout, "runner %s (%s): Git Bash first\n", name, r.Dir)
			continue
		}
		bad++
		service := r.Service
		if service == "" {
			service = "<its actions.runner.* service>"
		}
		fmt.Fprintf(stdout, "runner %s (%s): %s\n", name, r.Dir, fault)
		fmt.Fprintln(stdout, "  fix (owner, admin PowerShell):")
		fmt.Fprintln(stdout, "    $m = [Environment]::GetEnvironmentVariable('Path','Machine')")
		fmt.Fprintf(stdout, "    [IO.File]::WriteAllText('%s', \"PATH=C:\\Program Files\\Git\\bin;C:\\Program Files\\PowerShell\\7;$m`n\", (New-Object Text.UTF8Encoding $false))\n",
			joinRunnerPath(r.Dir, ".env"))
		fmt.Fprintf(stdout, "    Restart-Service %q\n", service)
	}
	if bad > 0 {
		fmt.Fprintf(stdout, "runner check: %d of %d runners need Git Bash first\n", bad, len(runners))
		return 1
	}
	fmt.Fprintf(stdout, "runner check: %d runners, Git Bash first\n", len(runners))
	return 0
}

// joinRunnerPath joins a file to a runner folder, keeping a Windows folder's backslashes
// when this runs elsewhere.
func joinRunnerPath(dir, file string) string {
	if strings.Contains(dir, `\`) && !strings.Contains(dir, "/") {
		return strings.TrimRight(dir, `\`) + `\` + file
	}
	return filepath.Join(dir, file)
}

// runnerName is the runner's agentName from .runner (which may start with a BOM), else
// the folder's name.
func runnerName(dir string) string {
	if b, err := os.ReadFile(joinRunnerPath(dir, ".runner")); err == nil {
		var r struct {
			AgentName string `json:"agentName"`
		}
		if json.Unmarshal(bytes.TrimPrefix(b, []byte("\ufeff")), &r) == nil && r.AgentName != "" {
			return r.AgentName
		}
	}
	return filepath.Base(strings.ReplaceAll(dir, `\`, "/"))
}

// runnerFault is why the runner's bash steps would not run Git Bash, or "".
func runnerFault(dir string) string {
	b, err := os.ReadFile(joinRunnerPath(dir, ".env"))
	if err != nil {
		return "no .env file, so bash is the WSL launcher"
	}
	if bytes.HasPrefix(b, []byte("\ufeff")) {
		return "the .env file starts with a byte-order mark, so the runner cannot read its first line"
	}
	for _, line := range strings.Split(string(b), "\n") {
		k, v, ok := strings.Cut(strings.TrimRight(line, "\r"), "=")
		if !ok || !strings.EqualFold(strings.TrimSpace(k), "PATH") {
			continue
		}
		first, _, _ := strings.Cut(v, ";")
		first = strings.TrimSpace(first)
		norm := strings.ToLower(strings.TrimRight(strings.ReplaceAll(first, "/", `\`), `\`))
		if strings.HasSuffix(norm, `\git\bin`) || strings.HasSuffix(norm, `\git\usr\bin`) {
			return ""
		}
		return "PATH starts with " + first + ", not Git Bash"
	}
	return "no PATH= line in .env"
}
