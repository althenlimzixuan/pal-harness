package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/althenlimzixuan/pal-harness/adb"
)

// lookPath finds a binary; adbRunner gives the adb runner; adbSleep is the
// sleeper between --wait passes. Tests replace them.
var (
	lookPath  = exec.LookPath
	adbRunner = execAdb
	adbSleep  = time.Sleep
)

// execAdb runs the adb on PATH.
func execAdb() (adb.Runner, error) {
	bin, err := lookPath("adb")
	if err != nil {
		return nil, errors.New("adb is not on PATH: install Android platform-tools or add it to PATH")
	}
	return func(args ...string) (string, error) {
		out, err := exec.Command(bin, args...).CombinedOutput()
		return string(out), err
	}, nil
}

// readDevices reads and validates <dir>/doc/devices.yaml.
func readDevices(dir string) (*adb.Config, error) {
	path := filepath.Join(dir, "doc", "devices.yaml")
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("cannot read %s: %v", path, err)
	}
	return adb.ParseDevices(b)
}

// runAdbCmd parses `adb [--package <id>] [--wait 0] [--every 15s] [dir]`.
func runAdbCmd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("adb", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	pkg := fs.String("package", "", "")
	wait := fs.Duration("wait", 0, "")
	every := fs.Duration("every", 15*time.Second, "")
	if err := fs.Parse(args); err != nil {
		return usageErr(stderr, "adb: "+err.Error())
	}
	if fs.NArg() > 1 {
		return usageErr(stderr, "adb takes at most one directory")
	}
	if *wait < 0 || *every <= 0 {
		return usageErr(stderr, "adb: --wait must be 0 or more and --every above 0")
	}
	return runAdb(dirArg(fs.Args()), *pkg, *wait, *every, stdout, stderr)
}

// runAdbAllow prints (or with --write adds to .claude/settings.json) the
// permission entries for every phone in doc/devices.yaml: 0 done, 2 usage or a
// file it cannot read or write.
func runAdbAllow(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("adb allow", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var pkgs stringList
	fs.Var(&pkgs, "package", "")
	write := fs.Bool("write", false, "")
	if err := fs.Parse(args); err != nil {
		return usageErr(stderr, "adb allow: "+err.Error())
	}
	if len(pkgs) == 0 {
		return usageErr(stderr, "adb allow needs at least one --package <id>")
	}
	if fs.NArg() > 1 {
		return usageErr(stderr, "adb allow takes at most one directory")
	}
	dir := dirArg(fs.Args())
	cfg, err := readDevices(dir)
	if err != nil {
		return fail(stderr, "%v", err)
	}
	lines, skipped := adb.AllowLines(cfg, pkgs)
	for _, name := range skipped {
		fmt.Fprintf(stdout, "skipped %s: no serial in doc/devices.yaml\n", name)
	}
	if !*write {
		for _, l := range lines {
			fmt.Fprintln(stdout, l)
		}
		return 0
	}
	path := filepath.Join(dir, ".claude", "settings.json")
	src, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fail(stderr, "cannot read %s: %v", path, err)
	}
	out, added, err := adb.MergeAllow(src, lines)
	if err != nil {
		return fail(stderr, "%s: %v", path, err)
	}
	if added == 0 {
		fmt.Fprintln(stdout, "nothing to add: .claude/settings.json allows every line")
		return 0
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fail(stderr, "%v", err)
	}
	if err := os.WriteFile(path, out, 0o644); err != nil {
		return fail(stderr, "cannot write %s: %v", path, err)
	}
	fmt.Fprintf(stdout, "added %d lines to .claude/settings.json\n", added)
	return 0
}

// runAdb reconnects every device in <dir>/doc/devices.yaml and sets its
// reverse ports, again every `every` until all are ready or `wait` ends; it
// prints the last pass and, with a package, each ready device's installed build:
// 0 every device ready (and the package installed), 1 one not ready or not
// installed, 2 usage, file or adb missing.
func runAdb(dir, pkg string, wait, every time.Duration, stdout, stderr io.Writer) int {
	cfg, err := readDevices(dir)
	if err != nil {
		return fail(stderr, "%v", err)
	}
	run, err := adbRunner()
	if err != nil {
		return fail(stderr, "%v", err)
	}
	ports := make([]string, len(cfg.Ports))
	for i, p := range cfg.Ports {
		ports[i] = strconv.Itoa(p)
	}
	results, waited := upUntilReady(cfg, run, wait, every)
	code := 0
	var ask []string
	for _, r := range results {
		label := fmt.Sprintf("%s (%s)", r.Device.Name, r.Device.Role)
		if !r.Ready {
			fmt.Fprintf(stdout, "%s: not ready: %s\n", label, r.Problem)
			if a := askFor(r); a != "" {
				ask = append(ask, a)
			}
			code = 1
			continue
		}
		line := label + ": ready as " + r.ID
		if len(ports) > 0 {
			line += ", reverse " + strings.Join(ports, " ")
		}
		fmt.Fprintln(stdout, line)
		if pkg != "" {
			out, _ := run("-s", r.ID, "shell", "dumpsys", "package", pkg)
			if b, ok := adb.ParseBuild(out); ok {
				fmt.Fprintf(stdout, "build: %s %s\n", r.Device.Name, b)
			} else {
				fmt.Fprintf(stdout, "build: %s not installed (%s)\n", r.Device.Name, pkg)
				code = 1
			}
		}
		if r.NewAddress != "" {
			fmt.Fprintf(stdout, "%s: new address %s; save it in doc/devices.yaml\n", r.Device.Name, r.NewAddress)
		}
	}
	if waited > 0 {
		fmt.Fprintf(stdout, "waited %ds\n", int(waited.Round(time.Second)/time.Second))
	}
	for _, a := range ask {
		fmt.Fprintln(stdout, "ask the owner: "+a)
	}
	return code
}

// upUntilReady runs adb.Up, then again every `every` while a device is not
// ready and `wait` has time left; it returns the last pass and the time it
// waited (0 when it did not sleep).
func upUntilReady(cfg *adb.Config, run adb.Runner, wait, every time.Duration) ([]adb.Result, time.Duration) {
	start := now()
	deadline := start.Add(wait)
	slept := false
	for {
		results := adb.Up(cfg, run)
		left := deadline.Sub(now())
		if allReady(results) || left <= 0 {
			if !slept {
				return results, 0
			}
			return results, now().Sub(start)
		}
		adbSleep(min(every, left))
		slept = true
	}
}

func allReady(results []adb.Result) bool {
	for _, r := range results {
		if !r.Ready {
			return false
		}
	}
	return true
}

// askFor is the request to the owner for a device that is not ready: Wireless
// debugging on for one that is off, else pairing for a wireless one.
func askFor(r adb.Result) string {
	switch {
	case r.Off:
		return adb.WirelessOnMessage(r.Device.Name)
	case r.Device.Wireless != "":
		return adb.PairingMessage(r.Device.Name)
	}
	return ""
}
