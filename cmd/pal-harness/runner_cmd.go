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
	"time"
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

// runnerPw is when a local account's password expires.
type runnerPw struct {
	Never   bool // the password never expires
	Expires time.Time
}

// runnerSC runs sc.exe with args and returns its output; tests replace it.
var runnerSC = func(args ...string) (string, error) {
	if runtime.GOOS != "windows" {
		return "", errNotWindows
	}
	out, err := exec.Command("sc.exe", args...).Output()
	if err != nil {
		if why := runnerLastLine(string(out)); why != "" {
			return "", errors.New(why)
		}
		return "", err
	}
	return string(out), nil
}

// runnerPassword reads when a local account's password expires; tests replace it.
var runnerPassword = localPasswordInfo

// runnerGitHub lists the runners at a GitHub API endpoint as name -> status; tests replace it.
var runnerGitHub = func(endpoint string) (map[string]string, error) {
	cmd := exec.Command("gh", "api", endpoint, "--paginate", "--jq", `.runners[] | "\(.name) \(.status)"`)
	var errOut bytes.Buffer
	cmd.Stderr = &errOut
	out, err := cmd.Output()
	if err != nil {
		if why := runnerLastLine(errOut.String()); why != "" {
			return nil, errors.New(why)
		}
		return nil, err
	}
	status := map[string]string{}
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if i := strings.LastIndex(line, " "); i > 0 {
			status[line[:i]] = line[i+1:]
		}
	}
	return status, nil
}

// runnerNow is the time the password check compares with; tests replace it.
var runnerNow = time.Now

// runnerLastLine is the last non-blank line of out, trimmed.
func runnerLastLine(out string) string {
	lines := strings.Split(strings.TrimSpace(out), "\n")
	return strings.TrimSpace(lines[len(lines)-1])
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

// runRunner checks each runner (devops_cicd.md, **Self-hosted runners**): its .env puts Git
// Bash first on PATH; for a runner service, the service is running and its local account's
// password does not expire within 14 days; and GitHub lists the runner online. It prints
// one line per runner, each fault with its fix and each check it could not make as a note.
// Exit 0 no runner needs a fix or there is none, 1 one does, 2 usage or an unreadable
// service list. It prints only the first PATH entry, never the rest, and changes nothing.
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
	gh := map[string]runnerGitHubList{}
	bad := 0
	allService, allGitHub, allPassword := true, true, true
	for _, r := range runners {
		rep := checkRunner(r, gh)
		printRunnerReport(stdout, rep)
		if len(rep.faults) > 0 {
			bad++
		}
		allService = allService && rep.serviceRead
		allGitHub = allGitHub && rep.gitHubRead
		allPassword = allPassword && rep.passwordRead
	}
	if bad > 0 {
		fmt.Fprintf(stdout, "runner check: %d of %d runners need a fix\n", bad, len(runners))
		return 1
	}
	last := fmt.Sprintf("runner check: %d runners, Git Bash first", len(runners))
	if allService {
		last += ", running"
	}
	if allGitHub {
		last += ", online"
	}
	if allPassword {
		last += ", passwords fine"
	}
	fmt.Fprintln(stdout, last)
	return 0
}

// runnerFinding is one fault of a runner and the lines that fix it.
type runnerFinding struct {
	text string
	fix  []string
}

// runnerReport is what the checks found for one runner: the checks that were fine (in the
// order they print), the faults, the notes on checks not made, and which checks were read.
type runnerReport struct {
	name, dir                             string
	fine                                  []string
	faults                                []runnerFinding
	notes                                 []string
	serviceRead, gitHubRead, passwordRead bool
}

// printRunnerReport prints one line when the runner is fine, else each fault with its fix,
// then each note.
func printRunnerReport(w io.Writer, rep runnerReport) {
	if len(rep.faults) == 0 {
		fmt.Fprintf(w, "runner %s (%s): %s\n", rep.name, rep.dir, strings.Join(rep.fine, ", "))
	}
	for _, f := range rep.faults {
		fmt.Fprintf(w, "runner %s (%s): %s\n", rep.name, rep.dir, f.text)
		fmt.Fprintln(w, "  fix (owner, admin PowerShell):")
		for _, line := range f.fix {
			fmt.Fprintln(w, "    "+line)
		}
	}
	for _, n := range rep.notes {
		fmt.Fprintf(w, "runner %s: %s\n", rep.name, n)
	}
}

// checkRunner runs every check on one runner; gh caches GitHub's runner list per endpoint.
func checkRunner(r runnerService, gh map[string]runnerGitHubList) runnerReport {
	rep := runnerReport{name: runnerName(r.Dir), dir: r.Dir}
	service := r.Service
	if service == "" {
		service = "<its actions.runner.* service>"
	}
	if fault := runnerFault(r.Dir); fault != "" {
		rep.faults = append(rep.faults, runnerFinding{fault, []string{
			"$m = [Environment]::GetEnvironmentVariable('Path','Machine')",
			fmt.Sprintf("[IO.File]::WriteAllText('%s', \"PATH=C:\\Program Files\\Git\\bin;C:\\Program Files\\PowerShell\\7;$m`n\", (New-Object Text.UTF8Encoding $false))",
				joinRunnerPath(r.Dir, ".env")),
			fmt.Sprintf("Restart-Service %q", service),
		}})
	} else {
		rep.fine = append(rep.fine, "Git Bash first")
	}
	if r.Service != "" {
		checkRunnerState(&rep, r.Service)
	}
	checkRunnerGitHub(&rep, r.Dir, service, gh)
	if r.Service != "" {
		checkRunnerAccount(&rep, r.Service)
	}
	return rep
}

// runnerStates names the service states sc reports by number, but for 4 (running).
var runnerStates = map[string]string{
	"1": "stopped", "2": "start pending", "3": "stop pending",
	"5": "continue pending", "6": "pause pending", "7": "paused",
}

// checkRunnerState reads the service state from `sc query` by its number, as the words
// after it may be translated.
func checkRunnerState(rep *runnerReport, service string) {
	out, err := runnerSC("query", service)
	if err != nil {
		rep.notes = append(rep.notes, fmt.Sprintf("service: not read (%v)", err))
		return
	}
	state, ok := scField(out, "STATE")
	fields := strings.Fields(state)
	if !ok || len(fields) == 0 {
		rep.notes = append(rep.notes, "service: not read (no STATE line)")
		return
	}
	rep.serviceRead = true
	if fields[0] == "4" {
		rep.fine = append(rep.fine, "running")
		return
	}
	word, known := runnerStates[fields[0]]
	if !known {
		word = "state " + fields[0]
	}
	rep.faults = append(rep.faults, runnerFinding{"service " + word, []string{fmt.Sprintf("Start-Service %q", service)}})
}

// scField is the value of the line "KEY : value" in sc output.
func scField(out, key string) (string, bool) {
	for _, line := range strings.Split(out, "\n") {
		k, v, ok := strings.Cut(line, ":")
		if ok && strings.TrimSpace(k) == key {
			return strings.TrimSpace(v), true
		}
	}
	return "", false
}

// runnerLocalUser is the user name of a local account (.\name or <this PC>\name), else "".
func runnerLocalUser(account string) string {
	domain, user, ok := strings.Cut(account, `\`)
	if !ok || user == "" {
		return ""
	}
	if domain == "." {
		return user
	}
	// sc names the PC by its NetBIOS name (COMPUTERNAME, at most 15 characters), which can
	// differ from the DNS host name os.Hostname returns.
	if nb := os.Getenv("COMPUTERNAME"); nb != "" && strings.EqualFold(domain, nb) {
		return user
	}
	if host, err := os.Hostname(); err == nil && strings.EqualFold(domain, host) {
		return user
	}
	return ""
}

// checkRunnerAccount checks that the service's local account password will not stop it
// logging on; built-in and domain accounts are not checked.
func checkRunnerAccount(rep *runnerReport, service string) {
	out, err := runnerSC("qc", service)
	if err != nil {
		rep.notes = append(rep.notes, fmt.Sprintf("password: not read (%v)", err))
		return
	}
	account, ok := scField(out, "SERVICE_START_NAME")
	if !ok {
		rep.notes = append(rep.notes, "password: not read (no SERVICE_START_NAME line)")
		return
	}
	user := runnerLocalUser(account)
	if user == "" {
		rep.notes = append(rep.notes, "password not checked ("+account+")")
		return
	}
	pw, err := runnerPassword(user)
	if err != nil {
		rep.notes = append(rep.notes, fmt.Sprintf("password: not read (%v)", err))
		return
	}
	rep.passwordRead = true
	if pw.Never {
		rep.fine = append(rep.fine, "password never expires")
		return
	}
	now := runnerNow()
	date := pw.Expires.Format("2006-01-02")
	left := pw.Expires.Sub(now)
	never := fmt.Sprintf("Set-LocalUser -Name %s -PasswordNeverExpires $true", user)
	switch {
	case left > 14*24*time.Hour:
		rep.fine = append(rep.fine, "password expires "+date)
	case left > 0:
		days := int((left + 24*time.Hour - 1) / (24 * time.Hour))
		rep.faults = append(rep.faults, runnerFinding{
			fmt.Sprintf("password of %s expires %s (in %d days)", user, date, days), []string{never}})
	default:
		rep.faults = append(rep.faults, runnerFinding{
			fmt.Sprintf("password of %s expired %s, so the service cannot log on", user, date), []string{
				never,
				fmt.Sprintf(`$c = Get-Credential .\%s   # its new password`, user),
				fmt.Sprintf("Set-LocalUser -Name %s -Password $c.Password", user),
				fmt.Sprintf(`Get-CimInstance Win32_Service -Filter "Name='%s'" | Invoke-CimMethod -MethodName Change -Arguments @{StartName='.\%s'; StartPassword=$c.GetNetworkCredential().Password}`, service, user),
				fmt.Sprintf("Start-Service %q", service),
			}})
	}
}

// runnerGitHubList is GitHub's runner list for one endpoint (name -> status), or why it
// was not read.
type runnerGitHubList struct {
	status map[string]string
	err    error
}

// runnerEndpoint is the GitHub API endpoint listing the runners of a .runner gitHubUrl and
// the owner/repo (or org) it names, or ok false.
func runnerEndpoint(url string) (endpoint, scope string, ok bool) {
	rest, found := strings.CutPrefix(strings.TrimRight(url, "/"), "https://github.com/")
	if !found || rest == "" {
		return "", "", false
	}
	parts := strings.Split(rest, "/")
	switch len(parts) {
	case 1:
		return "orgs/" + parts[0] + "/actions/runners", rest, true
	case 2:
		return "repos/" + rest + "/actions/runners", rest, true
	}
	return "", "", false
}

// checkRunnerGitHub checks that GitHub lists the runner online, asking once per endpoint.
func checkRunnerGitHub(rep *runnerReport, dir, service string, gh map[string]runnerGitHubList) {
	agent, url := readRunnerFile(dir)
	if url == "" {
		rep.notes = append(rep.notes, "github: no .runner file")
		return
	}
	endpoint, scope, ok := runnerEndpoint(url)
	if !ok {
		rep.notes = append(rep.notes, "github: not read (not a github.com repository or organization: "+url+")")
		return
	}
	list, cached := gh[endpoint]
	if !cached {
		list.status, list.err = runnerGitHub(endpoint)
		gh[endpoint] = list
	}
	if list.err != nil {
		rep.notes = append(rep.notes, fmt.Sprintf("github: not read (%v)", list.err))
		return
	}
	rep.gitHubRead = true
	if agent == "" {
		agent = rep.name
	}
	switch status, listed := list.status[agent]; {
	case !listed:
		rep.faults = append(rep.faults, runnerFinding{"not registered on GitHub (" + scope + ")",
			[]string{"# register it again: devops_cicd.md, Self-hosted runners"}})
	case status == "online":
		rep.fine = append(rep.fine, "online")
	default:
		rep.faults = append(rep.faults, runnerFinding{status + " on GitHub", []string{
			fmt.Sprintf("Restart-Service %q", service),
			"# then read the newest log in " + joinRunnerPath(dir, "_diag"),
		}})
	}
}

// joinRunnerPath joins a file to a runner folder, keeping a Windows folder's backslashes
// when this runs elsewhere.
func joinRunnerPath(dir, file string) string {
	if strings.Contains(dir, `\`) && !strings.Contains(dir, "/") {
		return strings.TrimRight(dir, `\`) + `\` + file
	}
	return filepath.Join(dir, file)
}

// runnerName is the runner's agentName from .runner, else the folder's name.
func runnerName(dir string) string {
	if agent, _ := readRunnerFile(dir); agent != "" {
		return agent
	}
	return filepath.Base(strings.ReplaceAll(dir, `\`, "/"))
}

// readRunnerFile reads agentName and gitHubUrl from the runner's .runner file (which may
// start with a BOM); both are "" when it is missing or unreadable.
func readRunnerFile(dir string) (agent, url string) {
	b, err := os.ReadFile(joinRunnerPath(dir, ".runner"))
	if err != nil {
		return "", ""
	}
	var r struct {
		AgentName string `json:"agentName"`
		GitHubURL string `json:"gitHubUrl"`
	}
	if json.Unmarshal(bytes.TrimPrefix(b, []byte("\ufeff")), &r) != nil {
		return "", ""
	}
	return r.AgentName, r.GitHubURL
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
