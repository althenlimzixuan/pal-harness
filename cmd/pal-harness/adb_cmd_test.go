package main

import (
	"errors"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/althenlimzixuan/pal-harness/adb"
)

// fakeAdb replaces the adb finder with a runner answering from the given `adb devices` list.
func fakeAdb(t *testing.T, devices string) *[]string {
	t.Helper()
	old := adbRunner
	var calls []string
	adbRunner = func() (adb.Runner, error) {
		return func(args ...string) (string, error) {
			calls = append(calls, strings.Join(args, " "))
			switch args[0] {
			case "devices":
				return "List of devices attached\n" + devices, nil
			case "connect":
				return "failed to connect to " + args[1], nil
			}
			return "", nil
		}, nil
	}
	t.Cleanup(func() { adbRunner = old })
	return &calls
}

const devicesYAML = `ports: [8081]
devices:
  - name: Samsung A26
    serial: R5CX123
    wireless: 192.168.1.23:41234
  - name: Pixel 6
    role: second-user
    wireless: 192.168.1.40:39000
`

func TestAdbCommandReady(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "doc/devices.yaml", devicesYAML)
	calls := fakeAdb(t, "R5CX123\tdevice\n192.168.1.40:40000\tdevice\n")
	code, out, errs := do(t, "adb", dir)
	if code != 0 {
		t.Fatalf("%d %q %q", code, out, errs)
	}
	for _, want := range []string{
		"Samsung A26 (primary): ready as R5CX123, reverse 8081",
		"Pixel 6 (second-user): ready as 192.168.1.40:40000, reverse 8081",
		"Pixel 6: new address 192.168.1.40:40000; save it in doc/devices.yaml",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
	if len(*calls) == 0 {
		t.Error("adb not run")
	}
}

func TestAdbCommandNotReady(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "doc/devices.yaml", devicesYAML)
	fakeAdb(t, "R5CX123\tdevice\n")
	code, out, _ := do(t, "adb", dir)
	if code != 1 || !strings.Contains(out, "Pixel 6 (second-user): not ready: not connected") ||
		!strings.Contains(out, adb.PairingMessage("Pixel 6")) {
		t.Fatalf("%d %q", code, out)
	}
}

func TestAdbCommandErrors(t *testing.T) {
	dir := t.TempDir()
	fakeAdb(t, "")
	if code, _, errs := do(t, "adb", dir); code != 2 || !strings.Contains(errs, filepath.Join("doc", "devices.yaml")) {
		t.Errorf("missing file: %d %q", code, errs)
	}
	write(t, dir, "doc/devices.yaml", "devices: []\n")
	if code, _, errs := do(t, "adb", dir); code != 2 || !strings.Contains(errs, "no devices") {
		t.Errorf("empty file: %d %q", code, errs)
	}
	if code, _, errs := do(t, "adb", "a", "b"); code != 2 || !strings.Contains(errs, "usage") {
		t.Errorf("two dirs: %d %q", code, errs)
	}
	write(t, dir, "doc/devices.yaml", devicesYAML)
	adbRunner = func() (adb.Runner, error) { return nil, errors.New("adb is not on PATH") }
	if code, _, errs := do(t, "adb", dir); code != 2 || !strings.Contains(errs, "adb is not on PATH") {
		t.Errorf("no adb: %d %q", code, errs)
	}
}

func TestExecAdbRunner(t *testing.T) {
	old := lookPath
	t.Cleanup(func() { lookPath = old })
	lookPath = func(string) (string, error) { return "", errors.New("not found") }
	if _, err := execAdb(); err == nil || !strings.Contains(err.Error(), "adb is not on PATH") {
		t.Fatalf("err = %v", err)
	}
	// The real runner runs the binary it found: the go tool stands in for adb.
	lookPath = func(string) (string, error) { return goBinary(t), nil }
	run, err := execAdb()
	if err != nil {
		t.Fatal(err)
	}
	if out, err := run("version"); err != nil || !strings.Contains(out, "go version") {
		t.Fatalf("%q %v", out, err)
	}
}

func goBinary(t *testing.T) string {
	t.Helper()
	p, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go is not on PATH")
	}
	return p
}

// pal-harness 1.16.0: adb allow (design G).
func TestAdbAllow(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "doc/devices.yaml", devicesYAML)
	code, out, errs := do(t, "adb", "allow", "--package", "com.x.app", dir)
	if code != 0 || !strings.Contains(out, "Bash(adb -s R5CX123 shell pm clear com.x.app)\n") ||
		!strings.Contains(out, "Bash(adb -s R5CX123 reverse tcp:8081 tcp:8081)\n") ||
		!strings.Contains(out, "skipped Pixel 6: no serial in doc/devices.yaml") {
		t.Fatalf("%d %q %q", code, out, errs)
	}
	if code, _, errs := do(t, "adb", "allow", dir); code != 2 || !strings.Contains(errs, "--package") {
		t.Fatalf("no package: %d %q", code, errs)
	}

	write(t, dir, ".claude/settings.json", `{
  "model": "opus",
  "permissions": {
    "deny": [],
    "allow": [
      "Bash(adb devices)",
      "Bash(go test:*)"
    ]
  },
  "env": {"A": "1"}
}
`)
	code, out, errs = do(t, "adb", "allow", "--package", "com.x.app", "--write", dir)
	if code != 0 || !strings.Contains(out, "added 5 lines to .claude/settings.json") {
		t.Fatalf("write: %d %q %q", code, out, errs)
	}
	got := read(t, dir, ".claude/settings.json")
	if i, j, k := strings.Index(got, `"model"`), strings.Index(got, `"permissions"`), strings.Index(got, `"env"`); !(i >= 0 && i < j && j < k) {
		t.Fatalf("key order lost:\n%s", got)
	}
	if strings.Count(got, `"Bash(adb devices)"`) != 1 || !strings.Contains(got, `"Bash(go test:*)"`) ||
		!strings.Contains(got, `"Bash(adb -s R5CX123 shell am force-stop com.x.app)"`) || !strings.Contains(got, `"deny": []`) {
		t.Fatalf("settings:\n%s", got)
	}
	if code, out, _ := do(t, "adb", "allow", "--package", "com.x.app", "--write", dir); code != 0 || !strings.Contains(out, "nothing to add") {
		t.Fatalf("second write: %d %q", code, out)
	}

	fresh := t.TempDir()
	write(t, fresh, "doc/devices.yaml", devicesYAML)
	if code, _, errs := do(t, "adb", "allow", "--package", "com.x.app", "--write", fresh); code != 0 {
		t.Fatalf("no settings file: %d %q", code, errs)
	}
	if got := read(t, fresh, ".claude/settings.json"); !strings.Contains(got, `"allow": [`) {
		t.Fatalf("new settings:\n%s", got)
	}
}

// pal-harness 1.16.0: adb --package prints each phone's build (design H).
func TestAdbPackage(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "doc/devices.yaml", devicesYAML)
	old := adbRunner
	t.Cleanup(func() { adbRunner = old })
	adbRunner = func() (adb.Runner, error) {
		return func(args ...string) (string, error) {
			switch {
			case args[0] == "devices":
				return "List of devices attached\nR5CX123\tdevice\n192.168.1.40:39000\tdevice\n", nil
			case len(args) > 3 && args[3] == "dumpsys" && args[1] == "R5CX123":
				return "    versionCode=42 minSdk=24\n    versionName=1.4.0\n    lastUpdateTime=2026-11-28 10:31:02\n    pkgFlags=[ HAS_CODE ]\n", nil
			case len(args) > 3 && args[3] == "dumpsys":
				return "Unable to find package: com.x.app\n", nil
			}
			return "", nil
		}, nil
	}
	code, out, errs := do(t, "adb", "--package", "com.x.app", dir)
	if code != 1 || !strings.Contains(out, "build: Samsung A26 release 1.4.0 (42), installed 2026-11-28 10:31:02\n") ||
		!strings.Contains(out, "build: Pixel 6 not installed (com.x.app)\n") {
		t.Fatalf("%d %q %q", code, out, errs)
	}
}
