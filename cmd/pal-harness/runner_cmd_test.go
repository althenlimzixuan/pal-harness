package main

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

// runnerDir makes a runner folder with the given .env and .runner contents ("" leaves the file out).
func runnerDir(t *testing.T, name, env, runner string) string {
	t.Helper()
	d := filepath.Join(t.TempDir(), name)
	if err := os.MkdirAll(d, 0o755); err != nil {
		t.Fatal(err)
	}
	for f, body := range map[string]string{".env": env, ".runner": runner} {
		if body == "" {
			continue
		}
		if err := os.WriteFile(filepath.Join(d, f), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return d
}

const gitFirst = "PATH=C:\\Program Files\\Git\\bin;C:\\Program Files\\PowerShell\\7;C:\\Windows\\system32\n"

func TestRunnerCheckGitBashFirst(t *testing.T) {
	d := runnerDir(t, "actions-runner-2", gitFirst, "\ufeff{\"agentId\": 7, \"agentName\": \"pal-pc-2\", \"poolId\": 1}")
	code, out, errOut := do(t, "runner", "check", "--dir", d)
	if code != 0 || errOut != "" {
		t.Fatalf("got %d %q %q, want 0", code, out, errOut)
	}
	for _, want := range []string{"runner pal-pc-2 (" + d + "): Git Bash first", "runner check: 1 runners, Git Bash first"} {
		if !strings.Contains(out, want) {
			t.Errorf("output %q lacks %q", out, want)
		}
	}
}

func TestRunnerCheckAcceptsOtherGitForms(t *testing.T) {
	for _, env := range []string{
		"LANG=en_US.UTF-8\r\nPath=c:\\program files\\git\\usr\\bin\\;C:\\Windows\r\n",
		"PATH=D:\\Tools\\Git\\bin\n",
	} {
		d := runnerDir(t, "r", env, "")
		if code, out, _ := do(t, "runner", "check", "--dir", d); code != 0 {
			t.Errorf("env %q: got %d %q, want 0", env, code, out)
		}
	}
}

func TestRunnerCheckFaults(t *testing.T) {
	for _, c := range []struct {
		name, env, want string
	}{
		{"no env", "", "no .env file, so bash is the WSL launcher"},
		{"bom", "\ufeff" + gitFirst, "the .env file starts with a byte-order mark"},
		{"no path line", "LANG=en_US.UTF-8\n", "no PATH= line in .env"},
		{"system32 first", "PATH=C:\\Windows\\system32;C:\\Program Files\\Git\\bin\n", "PATH starts with C:\\Windows\\system32, not Git Bash"},
	} {
		t.Run(c.name, func(t *testing.T) {
			d := runnerDir(t, "actions-runner-2", c.env, "")
			code, out, _ := do(t, "runner", "check", "--dir", d)
			if code != 1 {
				t.Fatalf("got %d %q, want 1", code, out)
			}
			for _, want := range []string{
				"runner actions-runner-2 (" + d + "): " + c.want,
				"fix (owner, admin PowerShell):",
				"[IO.File]::WriteAllText('" + filepath.Join(d, ".env") + "', \"PATH=C:\\Program Files\\Git\\bin;C:\\Program Files\\PowerShell\\7;$m`n\", (New-Object Text.UTF8Encoding $false))",
				"Restart-Service",
				"runner check: 1 of 1 runners need a fix",
			} {
				if !strings.Contains(out, want) {
					t.Errorf("output %q lacks %q", out, want)
				}
			}
		})
	}
}

func TestRunnerCheckSeveral(t *testing.T) {
	good := runnerDir(t, "actions-runner", gitFirst, "")
	bad := runnerDir(t, "actions-runner-2", "", "")
	code, out, _ := do(t, "runner", "check", "--dir", good, "--dir", bad)
	if code != 1 || !strings.Contains(out, "runner check: 1 of 2 runners need a fix") {
		t.Fatalf("got %d %q", code, out)
	}
}

const regOut = "\r\nHKEY_LOCAL_MACHINE\\SYSTEM\\CurrentControlSet\\Services\\actions.runner.owner-repo.pal-pc\r\n" +
	"    ImagePath    REG_EXPAND_SZ    \"C:\\actions-runner\\bin\\RunnerService.exe\"\r\n\r\n" +
	"HKEY_LOCAL_MACHINE\\SYSTEM\\CurrentControlSet\\Services\\actions.runner.owner-repo.pal-pc-2\r\n" +
	"    ImagePath    REG_EXPAND_SZ    \"C:\\actions-runner-2\\bin\\RunnerService.exe\"\r\n\r\n" +
	"HKEY_LOCAL_MACHINE\\SYSTEM\\CurrentControlSet\\Services\\Other\r\n" +
	"    Description    REG_SZ    mentions RunnerService.exe in text\r\n\r\n" +
	"End of search: 3 match(es) found.\r\n"

func TestParseRunnerServices(t *testing.T) {
	got := parseRunnerServices(regOut)
	want := []runnerService{
		{Service: "actions.runner.owner-repo.pal-pc", Dir: `C:\actions-runner`},
		{Service: "actions.runner.owner-repo.pal-pc-2", Dir: `C:\actions-runner-2`},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("parseRunnerServices = %+v, want %+v", got, want)
	}
}

func TestRunnerCheckDiscovers(t *testing.T) {
	runnerFakes(t)
	d := runnerDir(t, "actions-runner", gitFirst, "")
	old := runnerQuery
	t.Cleanup(func() { runnerQuery = old })

	runnerQuery = func() (string, error) {
		return "HKEY_LOCAL_MACHINE\\SYSTEM\\CurrentControlSet\\Services\\actions.runner.o-r.pal-pc\r\n" +
			"    ImagePath    REG_EXPAND_SZ    \"" + d + "\\bin\\RunnerService.exe\"\r\n", nil
	}
	code, out, _ := do(t, "runner", "check")
	if code != 0 || !strings.Contains(out, "runner check: 1 runners, Git Bash first") {
		t.Fatalf("discovered: got %d %q", code, out)
	}

	runnerQuery = func() (string, error) { return "End of search: 0 match(es) found.\r\n", nil }
	code, out, _ = do(t, "runner", "check")
	if code != 0 || !strings.Contains(out, "runner check: no runner services on this PC") {
		t.Fatalf("none: got %d %q", code, out)
	}

	runnerQuery = func() (string, error) { return "", errNotWindows }
	if code, _, errOut := do(t, "runner", "check"); code != 2 || !strings.Contains(errOut, "--dir") {
		t.Fatalf("off Windows: got %d %q", code, errOut)
	}

	runnerQuery = func() (string, error) { return "", errors.New("access denied") }
	if code, _, errOut := do(t, "runner", "check"); code != 2 || !strings.Contains(errOut, "cannot read the service list") {
		t.Fatalf("query error: got %d %q", code, errOut)
	}
}

func TestRunnerCheckServiceInFix(t *testing.T) {
	runnerFakes(t)
	d := runnerDir(t, "actions-runner-2", "", "")
	old := runnerQuery
	t.Cleanup(func() { runnerQuery = old })
	runnerQuery = func() (string, error) {
		return "HKEY_LOCAL_MACHINE\\SYSTEM\\CurrentControlSet\\Services\\actions.runner.o-r.pal-pc-2\r\n" +
			"    ImagePath    REG_EXPAND_SZ    \"" + d + "\\bin\\RunnerService.exe\"\r\n", nil
	}
	_, out, _ := do(t, "runner", "check")
	if !strings.Contains(out, `Restart-Service "actions.runner.o-r.pal-pc-2"`) {
		t.Errorf("output %q lacks the service in the fix", out)
	}
}

func TestRunnerCheckUsage(t *testing.T) {
	for _, args := range [][]string{{"runner"}, {"runner", "list"}, {"runner", "check", "extra"}} {
		if code, _, _ := do(t, args...); code != 2 {
			t.Errorf("%v: got %d, want 2", args, code)
		}
	}
}

// runnerTestNow is the time the health checks read in tests.
var runnerTestNow = time.Date(2026, 12, 9, 12, 0, 0, 0, time.Local)

// scQueryOut is `sc query` output with the given STATE line.
func scQueryOut(state string) string {
	return "\r\nSERVICE_NAME: svc\r\n        TYPE               : 10  WIN32_OWN_PROCESS\r\n" +
		"        STATE              : " + state + "\r\n" +
		"                                (STOPPABLE, NOT_PAUSABLE, ACCEPTS_SHUTDOWN)\r\n" +
		"        WIN32_EXIT_CODE    : 0  (0x0)\r\n"
}

// scQCOut is `sc qc` output with the given SERVICE_START_NAME.
func scQCOut(account string) string {
	return "[SC] QueryServiceConfig SUCCESS\r\n\r\nSERVICE_NAME: svc\r\n" +
		"        BINARY_PATH_NAME   : \"C:\\actions-runner\\bin\\RunnerService.exe\"\r\n" +
		"        DISPLAY_NAME       : GitHub Actions Runner\r\n" +
		"        SERVICE_START_NAME : " + account + "\r\n"
}

// runnerFakes sets every runner health check to "all fine" (running, a local account
// whose password never expires, pal-pc and pal-pc-2 online) and restores them after the test.
func runnerFakes(t *testing.T) {
	t.Helper()
	oldQuery, oldSC, oldPw, oldGH, oldNow := runnerQuery, runnerSC, runnerPassword, runnerGitHub, runnerNow
	t.Cleanup(func() {
		runnerQuery, runnerSC, runnerPassword, runnerGitHub, runnerNow = oldQuery, oldSC, oldPw, oldGH, oldNow
	})
	runnerNow = func() time.Time { return runnerTestNow }
	runnerSC = func(args ...string) (string, error) {
		if args[0] == "query" {
			return scQueryOut("4  RUNNING"), nil
		}
		return scQCOut(`.\runner`), nil
	}
	runnerPassword = func(string) (runnerPw, error) { return runnerPw{Never: true}, nil }
	runnerGitHub = func(string) (map[string]string, error) {
		return map[string]string{"pal-pc": "online", "pal-pc-2": "online"}, nil
	}
}

// runnerServices makes the service list name one actions.runner.o-r.<folder> service per folder.
func runnerServices(dirs ...string) {
	out := ""
	for _, d := range dirs {
		out += "HKEY_LOCAL_MACHINE\\SYSTEM\\CurrentControlSet\\Services\\actions.runner.o-r." + filepath.Base(d) + "\r\n" +
			"    ImagePath    REG_EXPAND_SZ    \"" + d + "\\bin\\RunnerService.exe\"\r\n\r\n"
	}
	runnerQuery = func() (string, error) { return out, nil }
}

// runnerJSON is a .runner file (with a BOM) for the agent at the GitHub URL.
func runnerJSON(agent, url string) string {
	return "\ufeff{\"agentId\": 7, \"agentName\": \"" + agent + "\", \"poolId\": 1, \"gitHubUrl\": \"" + url + "\"}"
}

const repoURL = "https://github.com/owner/repo"

// wantAll fails the test when out lacks any of want.
func wantAll(t *testing.T, out string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(out, w) {
			t.Errorf("output %q lacks %q", out, w)
		}
	}
}

func TestRunnerCheckServiceStopped(t *testing.T) {
	runnerFakes(t)
	d := runnerDir(t, "actions-runner", gitFirst, runnerJSON("pal-pc", repoURL))
	runnerServices(d)
	runnerSC = func(args ...string) (string, error) {
		if args[0] == "query" {
			return scQueryOut("1  ANGEHALTEN"), nil
		}
		return scQCOut(`.\runner`), nil
	}
	code, out, _ := do(t, "runner", "check")
	if code != 1 {
		t.Fatalf("got %d %q, want 1", code, out)
	}
	wantAll(t, out,
		"runner pal-pc ("+d+"): service stopped\n  fix (owner, admin PowerShell):\n    Start-Service \"actions.runner.o-r.actions-runner\"\n",
		"runner check: 1 of 1 runners need a fix")

	runnerSC = func(args ...string) (string, error) {
		if args[0] == "query" {
			return "", errors.New("access denied")
		}
		return scQCOut(`.\runner`), nil
	}
	code, out, _ = do(t, "runner", "check")
	if code != 0 {
		t.Fatalf("sc error: got %d %q, want 0", code, out)
	}
	wantAll(t, out, "runner pal-pc: service: not read (access denied)",
		"runner check: 1 runners, Git Bash first, online, passwords fine\n")
}

func TestRunnerCheckPasswordNearExpiry(t *testing.T) {
	runnerFakes(t)
	d := runnerDir(t, "actions-runner", gitFirst, runnerJSON("pal-pc", repoURL))
	runnerServices(d)
	asked := ""
	runnerPassword = func(user string) (runnerPw, error) {
		asked = user
		return runnerPw{Expires: runnerTestNow.Add(5 * 24 * time.Hour)}, nil
	}
	code, out, _ := do(t, "runner", "check")
	if code != 1 || asked != "runner" {
		t.Fatalf("got %d %q (asked %q), want 1 for runner", code, out, asked)
	}
	wantAll(t, out,
		"runner pal-pc ("+d+"): password of runner expires 2026-12-14 (in 5 days)\n  fix (owner, admin PowerShell):\n    Set-LocalUser -Name runner -PasswordNeverExpires $true\n",
		"runner check: 1 of 1 runners need a fix")
	if strings.Contains(out, "Get-Credential") {
		t.Errorf("output %q has the new-password lines for a password not yet expired", out)
	}
}

func TestRunnerCheckPasswordExpired(t *testing.T) {
	runnerFakes(t)
	d := runnerDir(t, "actions-runner", gitFirst, runnerJSON("pal-pc", repoURL))
	runnerServices(d)
	host, _ := os.Hostname()
	runnerSC = func(args ...string) (string, error) {
		if args[0] == "query" {
			return scQueryOut("4  RUNNING"), nil
		}
		return scQCOut(strings.ToLower(host) + `\runner`), nil
	}
	runnerPassword = func(string) (runnerPw, error) {
		return runnerPw{Expires: runnerTestNow.Add(-2 * 24 * time.Hour)}, nil
	}
	code, out, _ := do(t, "runner", "check")
	if code != 1 {
		t.Fatalf("got %d %q, want 1", code, out)
	}
	wantAll(t, out,
		"runner pal-pc ("+d+"): password of runner expired 2026-12-07, so the service cannot log on\n"+
			"  fix (owner, admin PowerShell):\n"+
			"    Set-LocalUser -Name runner -PasswordNeverExpires $true\n"+
			"    $c = Get-Credential .\\runner   # its new password\n"+
			"    Set-LocalUser -Name runner -Password $c.Password\n"+
			"    Get-CimInstance Win32_Service -Filter \"Name='actions.runner.o-r.actions-runner'\" | Invoke-CimMethod -MethodName Change -Arguments @{StartName='.\\runner'; StartPassword=$c.GetNetworkCredential().Password}\n"+
			"    Start-Service \"actions.runner.o-r.actions-runner\"\n",
		"runner check: 1 of 1 runners need a fix")
}

func TestRunnerCheckPasswordNeverExpires(t *testing.T) {
	runnerFakes(t)
	d := runnerDir(t, "actions-runner", gitFirst, runnerJSON("pal-pc", repoURL))
	runnerServices(d)
	code, out, _ := do(t, "runner", "check")
	if code != 0 {
		t.Fatalf("got %d %q, want 0", code, out)
	}
	wantAll(t, out, "runner pal-pc ("+d+"): Git Bash first, running, online, password never expires\n")

	runnerPassword = func(string) (runnerPw, error) {
		return runnerPw{Expires: runnerTestNow.Add(60 * 24 * time.Hour)}, nil
	}
	code, out, _ = do(t, "runner", "check")
	if code != 0 {
		t.Fatalf("far expiry: got %d %q, want 0", code, out)
	}
	wantAll(t, out, "runner pal-pc ("+d+"): Git Bash first, running, online, password expires 2027-02-07\n",
		"runner check: 1 runners, Git Bash first, running, online, passwords fine\n")

	runnerPassword = func(string) (runnerPw, error) { return runnerPw{}, errors.New("NetUserGetInfo returned 2221") }
	code, out, _ = do(t, "runner", "check")
	if code != 0 {
		t.Fatalf("password error: got %d %q, want 0", code, out)
	}
	wantAll(t, out, "runner pal-pc: password: not read (NetUserGetInfo returned 2221)",
		"runner check: 1 runners, Git Bash first, running, online\n")
}

func TestRunnerCheckDomainAccountNotChecked(t *testing.T) {
	runnerFakes(t)
	d := runnerDir(t, "actions-runner", gitFirst, runnerJSON("pal-pc", repoURL))
	runnerServices(d)
	runnerPassword = func(user string) (runnerPw, error) {
		t.Errorf("runnerPassword(%q) called for a service account that is not local", user)
		return runnerPw{Never: true}, nil
	}
	for _, account := range []string{"LocalSystem", `NT AUTHORITY\LocalService`, `NT AUTHORITY\NetworkService`, `NT SERVICE\svc`, `CORP\runner`} {
		runnerSC = func(args ...string) (string, error) {
			if args[0] == "query" {
				return scQueryOut("4  RUNNING"), nil
			}
			return scQCOut(account), nil
		}
		code, out, _ := do(t, "runner", "check")
		if code != 0 {
			t.Fatalf("%s: got %d %q, want 0", account, code, out)
		}
		wantAll(t, out, "runner pal-pc: password not checked ("+account+")",
			"runner pal-pc ("+d+"): Git Bash first, running, online\n",
			"runner check: 1 runners, Git Bash first, running, online\n")
	}
}

func TestRunnerCheckGitHubOffline(t *testing.T) {
	runnerFakes(t)
	d := runnerDir(t, "actions-runner", gitFirst, runnerJSON("pal-pc", repoURL))
	runnerServices(d)
	runnerGitHub = func(string) (map[string]string, error) { return map[string]string{"pal-pc": "offline"}, nil }
	code, out, _ := do(t, "runner", "check")
	if code != 1 {
		t.Fatalf("got %d %q, want 1", code, out)
	}
	wantAll(t, out,
		"runner pal-pc ("+d+"): offline on GitHub\n  fix (owner, admin PowerShell):\n"+
			"    Restart-Service \"actions.runner.o-r.actions-runner\"\n"+
			"    # then read the newest log in "+filepath.Join(d, "_diag")+"\n",
		"runner check: 1 of 1 runners need a fix")

	code, out, _ = do(t, "runner", "check", "--dir", d)
	if code != 1 || !strings.Contains(out, "    Restart-Service \"<its actions.runner.* service>\"\n") {
		t.Fatalf("--dir: got %d %q, want 1 with the unknown service", code, out)
	}
}

func TestRunnerCheckGitHubMissing(t *testing.T) {
	runnerFakes(t)
	d := runnerDir(t, "actions-runner", gitFirst, runnerJSON("pal-pc", repoURL))
	runnerServices(d)
	runnerGitHub = func(string) (map[string]string, error) { return map[string]string{"other": "online"}, nil }
	code, out, _ := do(t, "runner", "check")
	if code != 1 {
		t.Fatalf("got %d %q, want 1", code, out)
	}
	wantAll(t, out,
		"runner pal-pc ("+d+"): not registered on GitHub (owner/repo)\n  fix (owner, admin PowerShell):\n"+
			"    # register it again: devops_cicd.md, Self-hosted runners\n",
		"runner check: 1 of 1 runners need a fix")
}

func TestRunnerCheckGitHubUnreadableIsANote(t *testing.T) {
	runnerFakes(t)
	d := runnerDir(t, "actions-runner", gitFirst, runnerJSON("pal-pc", repoURL))
	runnerServices(d)
	runnerGitHub = func(string) (map[string]string, error) { return nil, errors.New("gh: not logged in") }
	code, out, _ := do(t, "runner", "check")
	if code != 0 {
		t.Fatalf("got %d %q, want 0", code, out)
	}
	wantAll(t, out, "runner pal-pc: github: not read (gh: not logged in)\n",
		"runner pal-pc ("+d+"): Git Bash first, running, password never expires\n",
		"runner check: 1 runners, Git Bash first, running, passwords fine\n")

	bare := runnerDir(t, "actions-runner-2", gitFirst, "")
	runnerServices(bare)
	code, out, _ = do(t, "runner", "check")
	if code != 0 || !strings.Contains(out, "runner actions-runner-2: github: no .runner file\n") {
		t.Fatalf("no .runner: got %d %q, want 0 with a note", code, out)
	}
}

func TestRunnerCheckGitHubOncePerRepo(t *testing.T) {
	runnerFakes(t)
	a := runnerDir(t, "actions-runner", gitFirst, runnerJSON("pal-pc", repoURL))
	b := runnerDir(t, "actions-runner-2", gitFirst, runnerJSON("pal-pc-2", repoURL))
	c := runnerDir(t, "actions-runner-3", gitFirst, runnerJSON("pal-pc-3", "https://github.com/owner/other"))
	calls := map[string]int{}
	runnerGitHub = func(endpoint string) (map[string]string, error) {
		calls[endpoint]++
		return map[string]string{"pal-pc": "online", "pal-pc-2": "online", "pal-pc-3": "online"}, nil
	}
	code, out, _ := do(t, "runner", "check", "--dir", a, "--dir", b, "--dir", c)
	if code != 0 {
		t.Fatalf("got %d %q, want 0", code, out)
	}
	want := map[string]int{"repos/owner/repo/actions/runners": 1, "repos/owner/other/actions/runners": 1}
	if !reflect.DeepEqual(calls, want) {
		t.Errorf("runnerGitHub calls = %v, want %v", calls, want)
	}
}

func TestRunnerCheckAllFineLastLine(t *testing.T) {
	runnerFakes(t)
	a := runnerDir(t, "actions-runner", gitFirst, runnerJSON("pal-pc", repoURL))
	b := runnerDir(t, "actions-runner-2", gitFirst, runnerJSON("pal-pc-2", repoURL))
	runnerServices(a, b)
	code, out, _ := do(t, "runner", "check")
	if code != 0 {
		t.Fatalf("got %d %q, want 0", code, out)
	}
	wantAll(t, out,
		"runner pal-pc ("+a+"): Git Bash first, running, online, password never expires\n",
		"runner pal-pc-2 ("+b+"): Git Bash first, running, online, password never expires\n")
	if !strings.HasSuffix(out, "\nrunner check: 2 runners, Git Bash first, running, online, passwords fine\n") {
		t.Errorf("output %q does not end with the all-fine line", out)
	}
}

func TestRunnerCheckDirSkipsServiceChecks(t *testing.T) {
	runnerFakes(t)
	d := runnerDir(t, "actions-runner", gitFirst, runnerJSON("pal-pc", repoURL))
	runnerSC = func(args ...string) (string, error) {
		t.Errorf("runnerSC(%v) called for a runner given with --dir", args)
		return "", errors.New("unexpected")
	}
	runnerPassword = func(user string) (runnerPw, error) {
		t.Errorf("runnerPassword(%q) called for a runner given with --dir", user)
		return runnerPw{}, errors.New("unexpected")
	}
	code, out, _ := do(t, "runner", "check", "--dir", d)
	if code != 0 {
		t.Fatalf("got %d %q, want 0", code, out)
	}
	wantAll(t, out, "runner pal-pc ("+d+"): Git Bash first, online\n")
	if !strings.HasSuffix(out, "\nrunner check: 1 runners, Git Bash first, online\n") {
		t.Errorf("output %q does not end with the --dir line", out)
	}
}

func TestRunnerCheckOrgRunnerEndpoint(t *testing.T) {
	runnerFakes(t)
	d := runnerDir(t, "actions-runner", gitFirst, runnerJSON("pal-pc", "https://github.com/myorg"))
	asked := []string{}
	statuses := map[string]string{"pal-pc": "online"}
	runnerGitHub = func(endpoint string) (map[string]string, error) {
		asked = append(asked, endpoint)
		return statuses, nil
	}
	code, out, _ := do(t, "runner", "check", "--dir", d)
	if code != 0 || !reflect.DeepEqual(asked, []string{"orgs/myorg/actions/runners"}) {
		t.Fatalf("got %d %q asking %v, want 0 asking orgs/myorg/actions/runners", code, out, asked)
	}
	statuses = map[string]string{}
	code, out, _ = do(t, "runner", "check", "--dir", d)
	if code != 1 || !strings.Contains(out, "runner pal-pc ("+d+"): not registered on GitHub (myorg)\n") {
		t.Fatalf("missing: got %d %q, want 1 naming myorg", code, out)
	}
}

func TestRunnerCheckPasswordFourteenDays(t *testing.T) {
	runnerFakes(t)
	d := runnerDir(t, "actions-runner", gitFirst, runnerJSON("pal-pc", repoURL))
	runnerServices(d)
	for _, c := range []struct {
		left time.Duration
		want int
	}{{14*24*time.Hour - time.Minute, 1}, {14*24*time.Hour + time.Hour, 0}} {
		runnerPassword = func(string) (runnerPw, error) { return runnerPw{Expires: runnerTestNow.Add(c.left)}, nil }
		if code, out, _ := do(t, "runner", "check"); code != c.want {
			t.Errorf("expiry in %s: got %d %q, want %d", c.left, code, out, c.want)
		}
	}
}

func TestRunnerCheckNetBIOSName(t *testing.T) {
	runnerFakes(t)
	t.Setenv("COMPUTERNAME", "PALPC-SHORT")
	d := runnerDir(t, "actions-runner", gitFirst, runnerJSON("pal-pc", repoURL))
	runnerServices(d)
	runnerSC = func(args ...string) (string, error) {
		if args[0] == "query" {
			return scQueryOut("4  RUNNING"), nil
		}
		return scQCOut(`palpc-short\runner`), nil
	}
	asked := ""
	runnerPassword = func(user string) (runnerPw, error) { asked = user; return runnerPw{Never: true}, nil }
	code, out, _ := do(t, "runner", "check")
	if code != 0 || asked != "runner" {
		t.Fatalf("got %d %q (asked %q), want 0 with the password read for runner", code, out, asked)
	}
}
