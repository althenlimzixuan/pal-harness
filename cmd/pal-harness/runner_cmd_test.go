package main

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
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
				"runner check: 1 of 1 runners need Git Bash first",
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
	if code != 1 || !strings.Contains(out, "runner check: 1 of 2 runners need Git Bash first") {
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
