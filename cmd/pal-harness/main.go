// Command pal-harness checks and maintains a project's SSOT: generated
// blocks, the pinned harness copy, and spec/ADR numbering.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	harness "github.com/althenlimzixuan/pal-harness"
	"github.com/althenlimzixuan/pal-harness/blocks"
	"github.com/althenlimzixuan/pal-harness/contrast"
	"github.com/althenlimzixuan/pal-harness/internal/seq"
	"github.com/althenlimzixuan/pal-harness/manifest"
	"github.com/althenlimzixuan/pal-harness/number"
	"github.com/althenlimzixuan/pal-harness/phaselog"
	"github.com/althenlimzixuan/pal-harness/pin"
	"github.com/althenlimzixuan/pal-harness/render"
	"github.com/althenlimzixuan/pal-harness/state"
	"gopkg.in/yaml.v3"
)

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

// now is the clock; tests replace it.
var now = time.Now

const usage = `usage:
  pal-harness check [--reader <version>] [dir]
  pal-harness generate [dir]
  pal-harness pin [dir]
  pal-harness spec new [--number NNN] <slug> [dir]
  pal-harness adr new <slug> [--conflict] [dir]
  pal-harness render <file.md>
  pal-harness log <phase folder> <headline> [body file]
  pal-harness contrast <foreground> <background>
  pal-harness bounds [--bg <#rrggbb>] [--tolerance 8] <file.png>
  pal-harness mem [--min 2GiB] [--wait 0] [--every 30s]
  pal-harness cpu [--max 25%] [--for 10s] [--wait 0] [--every 30s]
  pal-harness minors [--tag <tag>] [--task <N>] <ledger>
  pal-harness merge-check [--base origin/dev] [dir]
  pal-harness adb [--package <id>] [--wait 0] [--every 15s] [dir]
  pal-harness adb allow --package <id>... [--write] [dir]
  pal-harness fingerprint [--rev HEAD] [--with <path>]... [--dir .] <spec file | ->
  pal-harness utf8 [dir]
  pal-harness serve [--port 0] [--for 30m] <dir>
  pal-harness measure [--widths 320,360,768,1280] [--height 800] [--select <css>]... [--text <words>]... [--browser <path>] [--timeout 30s] <url>...
  pal-harness screens --out <dir> [--widths 1280,360] [--themes light,dark] [--browser <path>] [--timeout 60s] <url>...
  pal-harness screens --serial <id> --out <dir> [--list doc/screens.yaml] [--themes light,dark] [--settle 2s]
  pal-harness job start --log <file> [--dir .] -- <command> [args...]
  pal-harness job wait [--for 9m] [--tail 20] <file>
  pal-harness gotest groups [--times <file>] [--budget 400s] [--heavy 2m] [--unknown 20s] [--alone <pkg>]... [--dir .] [pattern]
  pal-harness gotest run [--times <file>] [--for 570s] [--dir .] -- <go test flags and packages>
  pal-harness gotest slow [--dir .] [--top 25] [--min 1s] [--for 570s] <package>
  pal-harness stack up [--file <compose>]... [--keep <port>]... [--devices <path>] [dir]
  pal-harness secret check --file <path> [--url] [--scheme <s>[,<s>]]... [--port]
  pal-harness runner check [--dir <runner folder>]...
  pal-harness version
`

func usageErr(stderr io.Writer, msg string) int {
	if msg != "" {
		fmt.Fprintln(stderr, msg)
	}
	fmt.Fprint(stderr, usage)
	return 2
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		return usageErr(stderr, "")
	}
	rest := args[1:]
	switch args[0] {
	case "version":
		if len(rest) != 0 {
			return usageErr(stderr, "version takes no arguments")
		}
		fmt.Fprintln(stdout, harness.Version)
		return 0
	case "check":
		flags := flag.NewFlagSet("check", flag.ContinueOnError)
		flags.SetOutput(io.Discard)
		readerArg := flags.String("reader", "", "")
		if err := flags.Parse(rest); err != nil {
			return usageErr(stderr, "check: "+err.Error())
		}
		if flags.NArg() > 1 {
			return usageErr(stderr, "check takes at most one directory")
		}
		var reader *state.Version
		if *readerArg != "" {
			v, err := state.ParseVersion(*readerArg)
			if err != nil {
				return usageErr(stderr, "check: --reader: "+err.Error())
			}
			reader = &v
		}
		return runCheck(dirArg(flags.Args()), reader, stdout, stderr)
	case "generate", "pin":
		if len(rest) > 1 {
			return usageErr(stderr, args[0]+" takes at most one directory")
		}
		dir := dirArg(rest)
		if args[0] == "generate" {
			return runGenerate(dir, stderr)
		}
		return runPin(dir, stderr)
	case "render":
		if len(rest) != 1 {
			return usageErr(stderr, "render takes one Markdown file")
		}
		return runRender(rest[0], stderr)
	case "log":
		if len(rest) < 2 || len(rest) > 3 {
			return usageErr(stderr, "log takes a phase folder, a headline and an optional body file")
		}
		return runLog(rest, stdout, stderr)
	case "contrast":
		if len(rest) != 2 {
			return usageErr(stderr, "contrast takes a foreground and a background colour")
		}
		return runContrast(rest[0], rest[1], stdout, stderr)
	case "bounds":
		return runBounds(rest, stdout, stderr)
	case "adb":
		if len(rest) > 0 && rest[0] == "allow" {
			return runAdbAllow(rest[1:], stdout, stderr)
		}
		return runAdbCmd(rest, stdout, stderr)
	case "mem":
		return runMem(rest, stdout, stderr)
	case "cpu":
		return runCPU(rest, stdout, stderr)
	case "minors":
		return runMinors(rest, stdout, stderr)
	case "merge-check":
		return runMergeCheck(rest, stdout, stderr)
	case "fingerprint":
		return runFingerprint(rest, stdout, stderr)
	case "serve":
		return runServe(rest, stdout, stderr)
	case "screens":
		return runScreens(rest, stdout, stderr)
	case "measure":
		return runMeasure(rest, stdout, stderr)
	case "stack":
		return runStack(rest, stdout, stderr)
	case "secret":
		return runSecret(rest, stdout, stderr)
	case "runner":
		return runRunner(rest, stdout, stderr)
	case "job":
		return runJob(rest, stdout, stderr)
	case "gotest":
		return runGotest(rest, stdout, stderr)
	case "utf8":
		if len(rest) > 1 {
			return usageErr(stderr, "utf8 takes at most one directory")
		}
		return runUTF8(dirArg(rest), stdout, stderr)
	case "spec", "adr":
		if len(rest) == 0 || rest[0] != "new" {
			return usageErr(stderr, "expected: "+args[0]+" new <slug>")
		}
		return runNew(args[0], rest[1:], stdout, stderr)
	}
	return usageErr(stderr, "unknown command: "+args[0])
}

// runLog appends a clock-stamped phase-log.md entry and stamps last_progress_at,
// then, in an SSOT root, prints each doc/features.yaml and phase-state.yaml
// finding after the stamp and exits 1; the entry stays written.
func runLog(args []string, stdout, stderr io.Writer) int {
	body := ""
	if len(args) == 3 {
		b, err := os.ReadFile(args[2])
		if err != nil {
			return fail(stderr, "cannot read the body file: %v", err)
		}
		body = string(b)
	}
	stamp, err := phaselog.Append(args[0], args[1], body, now())
	if err != nil {
		return fail(stderr, "%v", err)
	}
	fmt.Fprintln(stdout, stamp)
	findings, err := logFindings(args[0])
	if err != nil {
		return fail(stderr, "check: %v", err)
	}
	for _, f := range findings {
		fmt.Fprintln(stdout, "check: "+f)
	}
	if len(findings) > 0 {
		return 1
	}
	return 0
}

// runContrast prints the WCAG contrast ratio of two colours and the AA verdicts.
func runContrast(fgArg, bgArg string, stdout, stderr io.Writer) int {
	fg, err := contrast.Parse(fgArg)
	if err != nil {
		return fail(stderr, "foreground: %v", err)
	}
	bg, err := contrast.Parse(bgArg)
	if err != nil {
		return fail(stderr, "background: %v", err)
	}
	fmt.Fprintln(stdout, contrast.Format(contrast.Ratio(fg, bg)))
	for _, c := range []struct {
		name string
		col  contrast.Color
	}{{"foreground", fg}, {"background", bg}} {
		if c.col.Clipped {
			fmt.Fprintf(stdout, "note: the %s clipped to sRGB; measure the rendered colour to be sure\n", c.name)
		}
	}
	return 0
}

func dirArg(a []string) string {
	if len(a) > 0 {
		return a[0]
	}
	return "."
}

func exists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

// msgNotRoot is the hint for a command run outside the SSOT root.
const msgNotRoot = "run from the SSOT root (the folder with project.yaml)"

func isRoot(dir string) bool { return exists(filepath.Join(dir, "project.yaml")) }

// runPin writes the pinned copy, leaving the project's overridden items alone.
func runPin(dir string, stderr io.Writer) int {
	if !isRoot(dir) {
		return fail(stderr, msgNotRoot)
	}
	p, err := parseProject(dir)
	if err != nil {
		for _, f := range manifestFindings("project.yaml", err) {
			fmt.Fprintln(stderr, f)
		}
		return 2
	}
	if err := pin.WriteExcept(dir, p.Harness.Overrides); err != nil {
		return fail(stderr, "%v", err)
	}
	return 0
}

// docBlock names a document and the generated block it must carry.
type docBlock struct{ file, name, source, block string }

// ioError marks a file that could not be read, as opposed to one that is
// invalid; it makes the commands exit 2 rather than report a finding.
type ioError struct{ error }

func parseProject(dir string) (*manifest.Project, error) {
	b, err := os.ReadFile(filepath.Join(dir, "project.yaml"))
	if err != nil {
		return nil, ioError{err}
	}
	return manifest.ParseProject(b)
}

// targets returns the blocks to maintain in dir, whichever mode it is in.
// Project mode wins when both manifests exist. mode is "" when neither manifest exists; a manifest parse error is returned
// with the manifest's file name.
func targets(dir string) (mode string, p *manifest.Project, docs []docBlock, file string, err error) {
	switch {
	case exists(filepath.Join(dir, "project.yaml")):
		p, err = parseProject(dir)
		if err != nil {
			return "project", nil, nil, "project.yaml", err
		}
		t := blocks.ComponentsTable(p)
		return "project", p, []docBlock{
			{"README.md", blocks.Components, "project.yaml", t},
			{"CLAUDE.md", blocks.Components, "project.yaml", t},
		}, "", nil
	case exists(filepath.Join(dir, "workspace.yaml")):
		b, rerr := os.ReadFile(filepath.Join(dir, "workspace.yaml"))
		var w *manifest.Workspace
		if rerr != nil {
			rerr = ioError{rerr}
		} else {
			w, rerr = manifest.ParseWorkspace(b)
		}
		if rerr != nil {
			return "workspace", nil, nil, "workspace.yaml", rerr
		}
		return "workspace", nil, []docBlock{{"CLAUDE.md", blocks.Registry, "workspace.yaml", blocks.RegistryTable(w)}}, "", nil
	}
	return "", nil, nil, "", nil
}

// runCheck checks dir. With a reader (the harness version an installed Pal
// Center reads phase state with), it also warns about each newer field the
// state files use; warnings do not change the exit code.
func runCheck(dir string, reader *state.Version, stdout, stderr io.Writer) int {
	mode, p, docs, mfile, err := targets(dir)
	if mode == "" {
		fmt.Fprintln(stderr, "no project.yaml or workspace.yaml in "+dir)
		return 2
	}
	var ioe ioError
	if errors.As(err, &ioe) {
		fmt.Fprintf(stderr, "%s: %v\n", mfile, err)
		return 2
	}
	if p != nil && p.Harness.Version != harness.Version {
		// The rest is judged by the pinned release, not by this one.
		fmt.Fprintf(stdout, "project.yaml: harness.version is %s but this checker is %s\n", p.Harness.Version, harness.Version)
		fmt.Fprintf(stdout, "run: go run github.com/althenlimzixuan/pal-harness/cmd/pal-harness@v%s check .\n", p.Harness.Version)
		return 1
	}
	var findings []string
	add := func(f string, a ...any) { findings = append(findings, fmt.Sprintf(f, a...)) }
	findings = append(findings, manifestFindings(mfile, err)...)
	for _, d := range docs {
		doc, rerr := os.ReadFile(filepath.Join(dir, d.file))
		if rerr != nil {
			add("%s: %s block: %v", d.file, d.name, rerr)
			continue
		}
		ok, merr := blocks.Matches(string(doc), d.name, d.block)
		switch {
		case merr != nil:
			add("%s: %s block: %v", d.file, d.name, merr)
		case !ok:
			add("%s: %s block does not match %s", d.file, d.name, d.source)
		}
	}
	if p != nil {
		diff, derr := pin.Diff(dir, p.Harness.Overrides)
		if derr != nil {
			fmt.Fprintf(stderr, "%s: %v\n", pin.Dir, derr)
			return 2
		}
		for _, f := range diff {
			add("%s: %s", pin.Dir, f)
		}
		ldiff, lerr := pin.LoaderDiff(dir, p.Harness.Overrides)
		if lerr != nil {
			fmt.Fprintf(stderr, ".claude: %v\n", lerr)
			return 2
		}
		findings = append(findings, ldiff...)
	}
	var warnings []string
	if mode == "project" {
		sf, sw, serr := stateFindings(dir, p, reader)
		if serr != nil {
			fmt.Fprintln(stderr, serr)
			return 2
		}
		findings = append(findings, sf...)
		warnings = sw
	}
	if mode == "project" && !callsCheck(dir) {
		add(".github/workflows/ssot.yml: must call %s with version %s", checkUses, harness.Version)
	}
	for _, f := range findings {
		fmt.Fprintln(stdout, f)
	}
	for _, w := range warnings {
		fmt.Fprintln(stdout, "warning: "+w)
	}
	if p.HasFlowOverride("auto-promote") {
		fmt.Fprintln(stdout, "warning: auto-promote is on: sign-off and ship PRs merge without the owner")
	}
	if len(findings) > 0 {
		return 1
	}
	return 0
}

// stateFindings validates the optional doc/features.yaml, every
// specs/*/phase-state.yaml and the expected list of every specs/*/retro.md, prefixing each finding with its slash path from
// dir. Specs numbered below p's legacy_specs_before (when set) are skipped. With
// no valid manifest (p == nil) the flow overrides are unknown, so the shipped
// rule is skipped. A file that exists but cannot be read is an error (exit 2).
// With a reader, it also returns one warning per field a file uses that is
// newer than the reader (state.NewerFields).
func stateFindings(dir string, p *manifest.Project, reader *state.Version) ([]string, []string, error) {
	legacyBefore := ""
	if p != nil {
		legacyBefore = p.Harness.LegacySpecsBefore
	}
	features := featuresCheck(p)
	var out, warnings []string
	check := func(rel, kind string, parse func([]byte) []string) error {
		f, b, err := fileFindings(dir, rel, parse)
		if err != nil || b == nil {
			return err
		}
		out = append(out, f...)
		if reader != nil && kind != "retro" { // Pal Center does not read retro.md
			for _, n := range state.NewerFields(kind, b, *reader) {
				warnings = append(warnings, fmt.Sprintf("%s: %s needs harness %s; a reader on %s calls this file unreadable",
					rel, n.Field, n.Since, reader))
			}
		}
		return nil
	}
	if err := check("doc/features.yaml", "features", features); err != nil {
		return nil, nil, err
	}
	phaseState := phaseStateCheck(p, featureList(dir))
	matches, err := filepath.Glob(filepath.Join(dir, "specs", "*", "phase-state.yaml"))
	if err != nil {
		return nil, nil, err
	}
	for _, m := range matches {
		rel, err := filepath.Rel(dir, m)
		if err != nil {
			return nil, nil, err
		}
		if isLegacySpec(filepath.Base(filepath.Dir(m)), legacyBefore) {
			continue
		}
		if err := check(filepath.ToSlash(rel), "phase-state", phaseState); err != nil {
			return nil, nil, err
		}
	}
	retros, err := filepath.Glob(filepath.Join(dir, "specs", "*", "retro.md"))
	if err != nil {
		return nil, nil, err
	}
	for _, m := range retros {
		rel, err := filepath.Rel(dir, m)
		if err != nil {
			return nil, nil, err
		}
		if isLegacySpec(filepath.Base(filepath.Dir(m)), legacyBefore) {
			continue
		}
		if err := check(filepath.ToSlash(rel), "retro", func(b []byte) []string { _, f := state.ParseRetro(b); return f }); err != nil {
			return nil, nil, err
		}
	}
	return out, warnings, nil
}

// featuresCheck returns the doc/features.yaml validator: with p's flow
// overrides, or, with no valid manifest (p == nil), without the shipped rule.
func featuresCheck(p *manifest.Project) func([]byte) []string {
	if p == nil {
		return func(b []byte) []string { _, f := state.ParseFeatures(b); return f }
	}
	return func(b []byte) []string { _, f := state.ValidateFeaturesFor(b, p.Harness.FlowOverrides); return f }
}

// featureList returns the features in dir/doc/features.yaml, for the
// staging-test wait check. A missing or broken file gives none; its findings
// come from the features check.
func featureList(dir string) []state.Feature {
	b, err := os.ReadFile(filepath.Join(dir, "doc", "features.yaml"))
	if err != nil {
		return nil
	}
	feats, _ := state.ParseFeatures(b)
	return feats
}

// phaseStateCheck returns the phase-state.yaml validator, which check and log
// share: the parse findings, plus a staging test that lost its wait
// (state.StagingTestWait) unless p has the uat-at-end override, under which a
// phase held for the final test waits with no waiting_on_owner, plus a held_for
// on the wrong stage or under no-owner-test (state.HeldForFindings). With no
// valid manifest (p == nil) there are no flow overrides.
func phaseStateCheck(p *manifest.Project, feats []state.Feature) func([]byte) []string {
	var flow []string
	if p != nil {
		flow = p.Harness.FlowOverrides
	}
	return func(b []byte) []string {
		ps, f := state.ParsePhaseState(b)
		if w := state.StagingTestWait(ps, feats); w != "" && !p.HasFlowOverride("uat-at-end") {
			f = append(f, w)
		}
		return append(f, state.HeldForFindings(ps, flow)...)
	}
}

// fileFindings reads dir/rel (a slash path) and returns parse's findings, each
// prefixed "rel: ", and the bytes read. A missing file has no findings and nil
// bytes; a file that exists but cannot be read is an error.
func fileFindings(dir, rel string, parse func([]byte) []string) ([]string, []byte, error) {
	b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel)))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", rel, err)
	}
	if b == nil {
		b = []byte{}
	}
	var out []string
	for _, f := range parse(b) {
		out = append(out, rel+": "+f)
	}
	return out, b, nil
}

// logFindings validates doc/features.yaml (with the project's flow overrides)
// and folder's phase-state.yaml when folder (specs/NNN-slug) sits in an SSOT
// root, the folder two levels up that holds project.yaml. Each finding starts
// with its slash path from the root. No project.yaml there means no check.
func logFindings(folder string) ([]string, error) {
	abs, err := filepath.Abs(folder)
	if err != nil {
		return nil, err
	}
	root := filepath.Dir(filepath.Dir(abs))
	if !isRoot(root) {
		return nil, nil
	}
	p, perr := parseProject(root)
	if perr != nil {
		p = nil // the flow overrides are unknown, so the shipped rule is skipped, as in check
	}
	out, _, err := fileFindings(root, "doc/features.yaml", featuresCheck(p))
	if err != nil {
		return nil, err
	}
	if p != nil && isLegacySpec(filepath.Base(abs), p.Harness.LegacySpecsBefore) {
		return out, nil
	}
	rel, err := filepath.Rel(root, filepath.Join(abs, "phase-state.yaml"))
	if err != nil {
		return nil, err
	}
	ps, _, err := fileFindings(root, filepath.ToSlash(rel), phaseStateCheck(p, featureList(root)))
	if err != nil {
		return nil, err
	}
	return append(out, ps...), nil
}

// isLegacySpec reports whether a spec folder "NNN-slug" is numbered below the
// project's legacy_specs_before marker. Both numbers are three digits.
func isLegacySpec(folder, before string) bool {
	if before == "" || len(folder) < 3 || folder[:3] >= before {
		return false
	}
	for _, c := range folder[:3] {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

// manifestFindings turns a manifest error into findings: one per validation
// problem ("<file>: <path>: <message>"), or one for a decode error.
func manifestFindings(file string, err error) []string {
	if err == nil {
		return nil
	}
	var ve *manifest.ValidationError
	if !errors.As(err, &ve) {
		return []string{file + ": " + err.Error()}
	}
	out := make([]string, len(ve.Problems))
	for i, pr := range ve.Problems {
		out[i] = file + ": " + pr
	}
	return out
}

// checkUses is the reusable workflow a project's ssot.yml must call.
const checkUses = "althenlimzixuan/pal-harness/.github/workflows/check.yml@v" + harness.Version

// callsCheck reports whether dir/.github/workflows/ssot.yml parses as YAML and
// has a job that uses exactly checkUses with `with.version` exactly Version.
// A missing or unparsable file does not.
func callsCheck(dir string) bool {
	b, err := os.ReadFile(filepath.Join(dir, ".github", "workflows", "ssot.yml"))
	if err != nil {
		return false
	}
	var wf struct {
		Jobs map[string]struct {
			Uses string         `yaml:"uses"`
			With map[string]any `yaml:"with"`
		} `yaml:"jobs"`
	}
	if err := yaml.Unmarshal(b, &wf); err != nil {
		return false
	}
	for _, j := range wf.Jobs {
		if v, ok := j.With["version"].(string); ok && j.Uses == checkUses && v == harness.Version {
			return true
		}
	}
	return false
}

func runGenerate(dir string, stderr io.Writer) int {
	mode, _, docs, mfile, err := targets(dir)
	if mode == "" {
		fmt.Fprintln(stderr, "no project.yaml or workspace.yaml in "+dir)
		return 2
	}
	if err != nil {
		var ioe ioError
		if errors.As(err, &ioe) {
			fmt.Fprintf(stderr, "%s: %v\n", mfile, err)
			return 2
		}
		for _, f := range manifestFindings(mfile, err) {
			fmt.Fprintln(stderr, f)
		}
		return 1
	}
	// Compute every result before writing any file.
	type out struct{ path, text string }
	var outs []out
	failed := false
	for _, d := range docs {
		path := filepath.Join(dir, d.file)
		doc, rerr := os.ReadFile(path)
		if rerr != nil {
			fmt.Fprintf(stderr, "%s: %v\n", d.file, rerr)
			return 2
		}
		text, rerr := blocks.Replace(string(doc), d.name, d.block)
		if rerr != nil {
			fmt.Fprintf(stderr, "%s: %s block: %v\n", d.file, d.name, rerr)
			failed = true
			continue
		}
		outs = append(outs, out{path, text})
	}
	if failed {
		return 1
	}
	for _, o := range outs {
		if err := os.WriteFile(o.path, []byte(o.text), 0o644); err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
	}
	return 0
}

// title turns a slug into a title: dashes become spaces, first letter upper-cased.
func title(slug string) string {
	s := strings.ReplaceAll(slug, "-", " ")
	return strings.ToUpper(s[:1]) + s[1:]
}

func readTemplate(dir, name string) (string, error) {
	b, err := os.ReadFile(filepath.Join(dir, pin.Dir, "templates", name))
	if errors.Is(err, fs.ErrNotExist) {
		return "", fmt.Errorf("template %s/templates/%s not found; %s", pin.Dir, name, msgNotRoot)
	}
	return string(b), err
}

func runNew(kind string, args []string, stdout, stderr io.Writer) int {
	var pos []string
	conflict := false
	want := 0
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--conflict" && kind == "adr":
			conflict = true
		case kind == "spec" && (a == "--number" || strings.HasPrefix(a, "--number=")):
			v, ok := strings.CutPrefix(a, "--number=")
			if !ok {
				if i+1 >= len(args) {
					return usageErr(stderr, "--number needs a three-digit number, such as 017")
				}
				i++
				v = args[i]
			}
			n, err := parseSpecNumber(v)
			if err != nil {
				return usageErr(stderr, err.Error())
			}
			want = n
		case strings.HasPrefix(a, "--"):
			return usageErr(stderr, "unknown flag: "+a)
		default:
			pos = append(pos, a)
		}
	}
	if len(pos) == 0 || len(pos) > 2 {
		return usageErr(stderr, "expected: "+kind+" new <slug> [dir]")
	}
	slug := pos[0]
	if !number.ValidSlug(slug) {
		return usageErr(stderr, "invalid slug (lowercase letters, digits and single dashes, at most 50 characters): "+slug)
	}
	dir := dirArg(pos[1:])
	if !isRoot(dir) {
		return fail(stderr, msgNotRoot)
	}
	if kind == "adr" {
		return newADR(dir, slug, conflict, stdout, stderr)
	}
	return newSpec(dir, slug, want, stdout, stderr)
}

// parseSpecNumber reads --number: exactly three digits, 001 to 999.
func parseSpecNumber(v string) (int, error) {
	n, ok := seq.Spec(v + "-")
	if !ok || len(v) != 3 || n == 0 {
		return 0, fmt.Errorf("--number needs a three-digit number from 001 to 999, such as 017; got %q", v)
	}
	return n, nil
}

func fail(stderr io.Writer, f string, a ...any) int {
	fmt.Fprintf(stderr, f+"\n", a...)
	return 2
}

func newADR(dir, slug string, conflict bool, stdout, stderr io.Writer) int {
	tpl := "adr.md"
	if conflict {
		tpl = "adr-conflict.md"
	}
	text, err := readTemplate(dir, tpl)
	if err != nil {
		return fail(stderr, "%v", err)
	}
	n, err := number.NextADR(dir)
	if err != nil {
		return fail(stderr, "%v", err)
	}
	// ADRs merged to dev or origin/dev but not in this checkout count too.
	names, err := devEntries(dir, "doc/ADR/", "blob")
	if err != nil {
		return fail(stderr, "%v", err)
	}
	if m := seq.MaxADR(names) + 1; m > n {
		n = m
	}
	num := fmt.Sprintf("%04d", n)
	text = strings.NewReplacer("<NNNN>", num, "<Title>", title(slug), "<Date>", now().Format("2006-01-02")).Replace(text)
	path := filepath.Join(dir, "doc", "ADR", num+"-"+slug+".md")
	if err := writeNew(path, text); err != nil {
		return fail(stderr, "%v", err)
	}
	fmt.Fprintln(stdout, path)
	return 0
}

// writeNew creates path (and parents) and refuses to overwrite.
func writeNew(path, text string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	if _, err := f.WriteString(text); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// git runs git with exec args (never a shell) in dir.
func git(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

// devRefs are the branches whose trees count when numbering.
var devRefs = []string{"refs/heads/dev", "refs/remotes/origin/dev"}

// devEntries lists the entries of kind ("tree" or "blob") under path on each
// of devRefs that exists. Outside a git repo no ref exists, so it is empty.
func devEntries(dir, path, kind string) ([]string, error) {
	var names []string
	for _, ref := range devRefs {
		if _, err := git(dir, "rev-parse", "--verify", "-q", ref); err != nil {
			continue
		}
		out, err := git(dir, "ls-tree", "-z", ref, path)
		if err != nil {
			return nil, fmt.Errorf("git ls-tree %s %s failed: %v: %s", ref, path, err, out)
		}
		for _, entry := range strings.Split(out, "\x00") {
			meta, name, _ := strings.Cut(entry, "\t")
			if f := strings.Fields(meta); len(f) == 3 && f[1] == kind {
				names = append(names, name)
			}
		}
	}
	return names, nil
}

// specStart is where a new spec branch starts. With an origin remote it is a
// freshly fetched origin/dev, refused when local dev holds commits origin/dev
// lacks (they would be left out silently); with no origin, local dev.
func specStart(dir string) (string, error) {
	remotes, err := git(dir, "remote")
	if err != nil {
		return "", fmt.Errorf("git remote failed: %v: %s", err, remotes)
	}
	if !slices.Contains(strings.Fields(remotes), "origin") {
		return "dev", nil
	}
	if out, err := git(dir, "fetch", "-q", "origin", "dev"); err != nil {
		// ls-remote --exit-code exits 2 when origin answers but has no dev.
		if _, lerr := git(dir, "ls-remote", "--exit-code", "origin", "refs/heads/dev"); exitCode(lerr) == 2 {
			return "", errors.New("origin has no dev branch; push dev first")
		}
		return "", fmt.Errorf("git fetch origin dev failed: %v: %s", err, out)
	}
	ahead, err := git(dir, "rev-list", "--count", "refs/remotes/origin/dev..refs/heads/dev")
	if err != nil {
		return "", fmt.Errorf("git rev-list failed: %v: %s", err, ahead)
	}
	if ahead != "0" {
		s := "s"
		if ahead == "1" {
			s = ""
		}
		return "", fmt.Errorf("local dev has %s commit%s not on origin/dev; push them or drop them first", ahead, s)
	}
	return "origin/dev", nil
}

func exitCode(err error) int {
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return ee.ExitCode()
	}
	return -1
}

// writeFile creates the spec file; tests replace it to force a failure.
var writeFile = writeNew

func newSpec(dir, slug string, want int, stdout, stderr io.Writer) int {
	st, err := git(dir, "status", "--porcelain")
	if err != nil {
		return fail(stderr, "git status failed: %v: %s", err, st)
	}
	if st != "" {
		return fail(stderr, "working tree is not clean; commit or stash first")
	}
	if _, err := git(dir, "rev-parse", "--verify", "-q", "refs/heads/dev"); err != nil {
		return fail(stderr, "local branch dev does not exist")
	}
	start, err := specStart(dir)
	if err != nil {
		return fail(stderr, "%v", err)
	}
	// Numbers already taken: the tree's specs/, dev's and origin/dev's specs/
	// (the new branch starts from one of them).
	taken, err := takenSpecs(dir)
	if err != nil {
		return fail(stderr, "%v", err)
	}
	// And every docs/NNN-* branch, local or remote, so two specs in flight never
	// share a number. A branch with no specs/NNN-*/phase-state.yaml of its own
	// number is pre-made (made by hand ahead of its phase): it does not take
	// its number, and it never shifts the next one silently.
	inFlight, preMade, err := specBranches(dir)
	if err != nil {
		return fail(stderr, "%v", err)
	}
	n := 1
	for num := range taken {
		n = max(n, num+1)
	}
	for num := range inFlight {
		n = max(n, num+1)
	}
	if want > 0 {
		if _, ok := taken[want]; ok {
			return fail(stderr, "spec number %03d is taken: specs/%03d-* exists in the tree, on dev or on origin/dev", want, want)
		}
		if b, ok := inFlight[want]; ok {
			return fail(stderr, "spec number %03d is taken: %s has a phase-state.yaml (a phase in flight)", want, b)
		}
		n = want
	} else {
		var shift []string
		top := 0
		for num, branches := range preMade {
			if num >= n {
				shift = append(shift, branches...)
				top = max(top, num)
			}
		}
		if len(shift) > 0 {
			slices.Sort(shift)
			word := "branch"
			if len(shift) > 1 {
				word = "branches"
			}
			fmt.Fprintf(stderr, "spec new: pre-made %s %s (no phase-state.yaml) would make this phase %03d, not %03d (the next free number); rerun with --number %03d or --number %03d\n",
				word, strings.Join(shift, ", "), top+1, n, n, top+1)
			return 1
		}
	}
	name := fmt.Sprintf("%03d-%s", n, slug)
	branch := "docs/" + name
	folder := filepath.Join(dir, "specs", name)
	if exists(folder) {
		return fail(stderr, "%s already exists", folder)
	}
	text, err := readTemplate(dir, "spec.md")
	if err != nil {
		return fail(stderr, "%v", err)
	}
	orig, _ := git(dir, "branch", "--show-current")
	back := []string{"switch", orig}
	if orig == "" {
		sha, _ := git(dir, "rev-parse", "HEAD")
		back = []string{"switch", "--detach", sha}
	}
	// --no-track: a branch made from origin/dev must never push to dev.
	if out, err := git(dir, "switch", "--no-track", "-c", branch, start); err != nil {
		return fail(stderr, "git switch failed: %v: %s", err, out)
	}
	text = strings.NewReplacer("<NNN>", fmt.Sprintf("%03d", n), "<Title>", title(slug)).Replace(text)
	path := filepath.Join(folder, "spec.md")
	if err := writeFile(path, text); err != nil {
		os.RemoveAll(folder)
		git(dir, back...)
		git(dir, "branch", "-D", branch)
		return fail(stderr, "%v (rolled back to %s)", err, orig)
	}
	fmt.Fprintln(stdout, path)
	return 0
}

// takenSpecs is the set of spec numbers in the tree's specs/ and on dev's and
// origin/dev's specs/.
func takenSpecs(dir string) (map[int]bool, error) {
	taken := map[int]bool{}
	entries, err := os.ReadDir(filepath.Join(dir, "specs"))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			names = append(names, e.Name())
		}
	}
	dev, err := devEntries(dir, "specs/", "tree")
	if err != nil {
		return nil, err
	}
	for _, name := range append(names, dev...) {
		if num, ok := seq.Spec(path.Base(name)); ok {
			taken[num] = true
		}
	}
	return taken, nil
}

// specBranches sorts the docs/NNN-* branches, local and remote, by number: in
// flight when the branch holds specs/NNN-*/phase-state.yaml with its own NNN
// (the first such branch is kept), pre-made otherwise.
func specBranches(dir string) (inFlight map[int]string, preMade map[int][]string, err error) {
	// refs/remotes/*/docs (no trailing /*) matches no remote branch in git's
	// for-each-ref, so the remote pattern names the branches explicitly.
	refs, err := git(dir, "for-each-ref", "--format=%(refname)", "refs/heads/docs", "refs/remotes/*/docs/*")
	if err != nil {
		return nil, nil, fmt.Errorf("git for-each-ref failed: %v: %s", err, refs)
	}
	inFlight, preMade = map[int]string{}, map[int][]string{}
	for _, ref := range strings.Fields(refs) {
		num, ok := seq.Spec(path.Base(ref))
		if !ok {
			continue
		}
		short := strings.TrimPrefix(strings.TrimPrefix(ref, "refs/heads/"), "refs/remotes/")
		files, err := git(dir, "ls-tree", "-r", "--name-only", ref, "--", "specs/")
		if err != nil {
			return nil, nil, fmt.Errorf("git ls-tree %s failed: %v: %s", short, err, files)
		}
		live := false
		for _, f := range strings.Split(files, "\n") {
			parts := strings.Split(f, "/")
			if len(parts) == 3 && parts[2] == "phase-state.yaml" {
				if v, ok := seq.Spec(parts[1]); ok && v == num {
					live = true
					break
				}
			}
		}
		if live {
			if _, seen := inFlight[num]; !seen {
				inFlight[num] = short
			}
		} else {
			preMade[num] = append(preMade[num], short)
		}
	}
	return inFlight, preMade, nil
}

// runRender writes <file>.html beside the Markdown file. Diagram links are
// read relative to the Markdown file's folder; nothing is written on error.
func runRender(file string, stderr io.Writer) int {
	md, err := os.ReadFile(file)
	if err != nil {
		return fail(stderr, "render: %v", err)
	}
	base := filepath.Dir(file)
	page, err := render.Page(md, func(rel string) ([]byte, error) {
		return os.ReadFile(filepath.Join(base, filepath.FromSlash(rel)))
	})
	if err != nil {
		fmt.Fprintln(stderr, "render: "+err.Error())
		return 1
	}
	out := strings.TrimSuffix(file, filepath.Ext(file)) + ".html"
	if err := os.WriteFile(out, page, 0o644); err != nil {
		return fail(stderr, "render: %v", err)
	}
	return 0
}
