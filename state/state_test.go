package state

import (
	"os"
	"strings"
	"testing"
)

const validFeature = `- id: F-001
  name: Thing
  label: need
  why: w
  use_case: u
  status: todo
  phase: ""
  test_script:
    - {step: 1, do: "d", expect: "e"}
    - {step: 2, do: "d", expect: "e"}
  results: []
`

func read(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestParseFeaturesValid(t *testing.T) {
	fs, findings := ParseFeatures(read(t, "features.yaml"))
	if len(findings) != 0 {
		t.Fatalf("findings: %v", findings)
	}
	if len(fs) != 2 {
		t.Fatalf("want 2 features, got %d", len(fs))
	}
	if got := fs[0].TestScript[0].Expect; got != "The budget shows 500 on the trip page" {
		t.Errorf("expect = %q", got)
	}
	if fs[1].Results[0].Env != "staging" || fs[1].Results[0].Date != "2026-10-20" {
		t.Errorf("result = %+v", fs[1].Results[0])
	}
}

// check compares findings with want; a want ending in "*" matches by prefix.
func check(t *testing.T, got, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("findings = %q, want %q", got, want)
	}
	for i, w := range want {
		if p, ok := strings.CutSuffix(w, "*"); ok {
			if !strings.HasPrefix(got[i], p) {
				t.Errorf("finding %d = %q, want prefix %q", i, got[i], p)
			}
		} else if got[i] != w {
			t.Errorf("finding %d = %q, want %q", i, got[i], w)
		}
	}
}

func TestValidateFeaturesFindings(t *testing.T) {
	rep := func(old, new string) string { return strings.Replace(validFeature, old, new, 1) }
	tests := []struct {
		name string
		in   string
		want []string
	}{
		{"valid", validFeature, nil},
		{"bad id", rep("F-001", "F12"), []string{"F12: id must look like F-012"}},
		{"duplicate", validFeature + validFeature, []string{"F-001: duplicate id"}},
		{"label", rep("label: need", "label: maybe"), []string{"F-001: label must be need or might"}},
		{"status", rep("status: todo", "status: done"), []string{`F-001: status "done" is not one of todo, recommended, *`}},
		{"phase", rep(`phase: ""`, `phase: "96"`), []string{"F-001: phase must be empty or three digits, like 096"}},
		{"steps", rep("step: 2", "step: 3"), []string{"F-001: test_script steps must be numbered 1, 2, 3, …"}},
		{"empty expect", rep(`expect: "e"}`, `expect: ""}`), []string{"F-001: test_script step 1 has no expect"}},
		{"result env", rep("results: []", "results:\n    - {date: 2026-10-20, env: dev, step: 1, result: pass}"),
			[]string{"F-001: result 1: env must be local, staging or prod"}},
		{"result env local", rep("results: []", "results:\n    - {date: 2026-10-20, env: local, step: 1, result: pass}"), nil},
		{"result step", rep("results: []", "results:\n    - {date: 2026-10-20, env: prod, step: 9, result: fail}"),
			[]string{"F-001: result 1: step 9 is not in the test script"}},
		{"result value", rep("results: []", "results:\n    - {date: 2026-10-20, env: prod, step: 1, result: ok}"),
			[]string{"F-001: result 1: result must be pass or fail"}},
		{"unknown key", rep("label: need", "label: need\n  owner: me"), []string{"invalid YAML*"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, got := ParseFeatures([]byte(tc.in))
			check(t, got, tc.want)
		})
	}
	_, got := ParseFeatures([]byte(rep("label: need", "label: need\n  owner: me")))
	if len(got) != 1 || !strings.Contains(got[0], "line 4") || !strings.Contains(got[0], "owner") {
		t.Errorf("unknown key finding should name line and key: %q", got)
	}
}

func TestParsePhaseStateValid(t *testing.T) {
	ps, findings := ParsePhaseState(read(t, "phase-state.yaml"))
	if len(findings) != 0 {
		t.Fatalf("findings: %v", findings)
	}
	if ps.Stage != "building" || ps.Tasks.Done != 4 || ps.Tasks.Total != 9 || ps.WaitingOnOwner != nil {
		t.Errorf("ps = %+v", ps)
	}
	if ps.Session != "etp-096-trip-budget" {
		t.Errorf("session = %q", ps.Session)
	}
	if ps.Gates.SpecApproved == nil || *ps.Gates.SpecApproved != "2026-10-18" || ps.Gates.SignoffMerged != nil {
		t.Errorf("gates = %+v", ps.Gates)
	}
}

func TestValidatePhaseStateFindings(t *testing.T) {
	base := string(read(t, "phase-state.yaml"))
	rep := func(old, new string) string {
		if !strings.Contains(base, old) {
			t.Fatalf("base lacks %q", old)
		}
		return strings.Replace(base, old, new, 1)
	}
	tests := []struct {
		name string
		in   string
		want []string
	}{
		{"phase", rep(`phase: "096"`, `phase: "96"`), []string{"phase must be three digits, like 096"}},
		{"stage", rep("stage: building", "stage: validate"), []string{`stage "validate" is not one of spec, *`}},
		{"vehicle", rep("vehicle: phase", "vehicle: owner-task"), []string{"vehicle must be phase or quick-fix"}},
		{"approach", rep("approach: subagent", "approach: x"), []string{"approach must be inline or subagent"}},
		{"ci", rep("ci: green", "ci: x"), []string{"ci must be green, red, running or none"}},
		{"waiting kind", rep("waiting_on_owner: null", "waiting_on_owner: {kind: lunch, since: 2026-10-20T09:00:00+08:00, link: x, questions: 0}"),
			[]string{`waiting_on_owner.kind "lunch" is not one of *`}},
		{"waiting since", rep("waiting_on_owner: null", "waiting_on_owner: {kind: questions, link: x, questions: 2}"),
			[]string{"waiting_on_owner.since is required"}},
		{"tasks", rep("{done: 4, total: 9}", "{done: 10, total: 9}"), []string{"tasks.done is more than tasks.total"}},
		{"progress", rep("last_progress_at: 2026-10-20T09:12:00+08:00\n", ""), []string{"last_progress_at is required"}},
		{"issues", rep(`"althenlimzixuan/etp#431"`, `"431"`), []string{`bundle.issues: "431" must look like owner/repo#431`}},
		{"features", rep("[F-012]", "[12]"), []string{`bundle.features: "12" must look like F-012`}},
		{"gate", rep("spec_approved: 2026-10-18", "spec_approved: yesterday"), []string{"gates.spec_approved must be a date (YYYY-MM-DD) or null"}},
		{"unknown key", base + "extra: 1\n", []string{"invalid YAML*"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, got := ParsePhaseState([]byte(tc.in))
			check(t, got, tc.want)
		})
	}
}

func TestShippedNeedsNoOwnerTest(t *testing.T) {
	in := []byte(strings.Replace(validFeature, "status: todo", "status: shipped", 1))
	_, got := ValidateFeaturesFor(in, nil)
	check(t, got, []string{"F-001: status shipped needs the no-owner-test flow override"})
	_, got = ValidateFeaturesFor(in, []string{"auto-promote"})
	if len(got) != 1 {
		t.Errorf("other override: %q", got)
	}
	_, got = ValidateFeaturesFor(in, []string{"no-owner-test"})
	check(t, got, nil)
	_, got = ParseFeatures(in)
	check(t, got, nil)
	// Other findings still come through.
	_, got = ValidateFeaturesFor([]byte(strings.Replace(validFeature, "label: need", "label: x", 1)), nil)
	check(t, got, []string{"F-001: label must be need or might"})
}

// pal-harness 1.8.0: the QA pass state (design A3).
func TestPhaseStateQA(t *testing.T) {
	base := string(read(t, "phase-state.yaml"))
	ps, findings := ParsePhaseState([]byte(base))
	if len(findings) != 0 || ps.QA != "none" {
		t.Fatalf("missing qa: got %q, findings %v", ps.QA, findings)
	}
	for _, v := range QAStates {
		ps, findings := ParsePhaseState([]byte(base + "qa: " + v + "\n"))
		if len(findings) != 0 || ps.QA != v {
			t.Errorf("qa %s: got %q, findings %v", v, ps.QA, findings)
		}
	}
	_, findings = ParsePhaseState([]byte(base + "qa: done\n"))
	check(t, findings, []string{"qa must be none, running, passed or failed"})
}

// pal-harness 1.8.0: named extra checks in results and the allowed-fields hint (design C4).
func TestResultChecks(t *testing.T) {
	res := func(r string) string {
		return strings.Replace(validFeature, "results: []", "results:\n    - "+r, 1)
	}
	tests := []struct {
		name string
		in   string
		want []string
	}{
		{"check only", res("{date: 2026-11-19, env: local, check: offline-banner, result: pass}"), nil},
		{"step only", res("{date: 2026-11-19, env: local, step: 2, result: pass}"), nil},
		{"both", res("{date: 2026-11-19, env: local, step: 1, check: offline-banner, result: pass}"),
			[]string{"F-001: result 1: set step or check, not both"}},
		{"neither", res("{date: 2026-11-19, env: local, result: pass}"),
			[]string{"F-001: result 1: needs a step or a check"}},
		{"bad check", res("{date: 2026-11-19, env: local, check: Offline Banner, result: pass}"),
			[]string{"F-001: result 1: check must be lower-case words joined by dashes, like offline-banner"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, got := ParseFeatures([]byte(tc.in))
			check(t, got, tc.want)
		})
	}
}

func TestUnknownFieldHints(t *testing.T) {
	tests := []struct {
		name, in, want string
	}{
		{"result", strings.Replace(validFeature, "results: []",
			"results:\n    - {date: 2026-11-19, env: local, step: 1, result: fail, fix: later}", 1),
			"field fix not found in type state.Result (allowed fields: date, env, step, check, result, note, issue)"},
		{"step", strings.Replace(validFeature, `{step: 2, do: "d", expect: "e"}`, `{step: 2, do: "d", expect: "e", why: "w"}`, 1),
			"field why not found in type state.Step (allowed fields: step, do, expect)"},
		{"feature", strings.Replace(validFeature, "label: need", "label: need\n  owner: me", 1),
			"field owner not found in type state.Feature (allowed fields: id, name, label, why, use_case, status, phase, test_script, results)"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, got := ParseFeatures([]byte(tc.in))
			if len(got) != 1 || !strings.HasPrefix(got[0], "invalid YAML") || !strings.Contains(got[0], tc.want) {
				t.Fatalf("findings = %q, want one containing %q", got, tc.want)
			}
		})
	}
	_, got := ParsePhaseState([]byte(string(read(t, "phase-state.yaml")) + "extra: 1\n"))
	if len(got) != 1 || !strings.Contains(got[0], "field extra not found in type state.PhaseState (allowed fields: phase, slug,") {
		t.Errorf("phase-state finding = %q", got)
	}
}

// pal-harness 1.13.0: a phase at the staging test with features waiting for the owner needs
// waiting_on_owner (design G).
func TestStagingTestWait(t *testing.T) {
	day := "2026-12-01"
	feats := []Feature{{ID: "F-039", Status: "not-tested"}, {ID: "F-031", Status: "passed"}, {ID: "F-050", Status: "fixing"}}
	base := func() *PhaseState {
		return &PhaseState{Stage: "staging-test", Bundle: Bundle{Features: []string{"F-039", "F-031"}}}
	}
	if got := StagingTestWait(base(), feats); !strings.Contains(got, "needs waiting_on_owner (kind staging-test)") {
		t.Errorf("lost wait: got %q", got)
	}
	retest := []Feature{{ID: "F-039", Status: "retest"}}
	if got := StagingTestWait(base(), retest); got == "" {
		t.Error("retest: want a finding")
	}
	for name, ps := range map[string]func() *PhaseState{
		"waiting set": func() *PhaseState { p := base(); p.WaitingOnOwner = &Waiting{Kind: "staging-test"}; return p },
		"fixing":      func() *PhaseState { p := base(); p.Bundle.Features = append(p.Bundle.Features, "F-050"); return p },
		"other stage": func() *PhaseState { p := base(); p.Stage = "shipping"; return p },
		"test done":   func() *PhaseState { p := base(); p.Gates.StagingTestDone = &day; return p },
		"none waiting": func() *PhaseState {
			p := base()
			p.Bundle.Features = []string{"F-031"}
			return p
		},
	} {
		if got := StagingTestWait(ps(), feats); got != "" {
			t.Errorf("%s: got %q, want none", name, got)
		}
	}
}

// pal-harness 1.16.0: retest needs a result (design C).
func TestRetestNeedsAResult(t *testing.T) {
	src := strings.Replace(validFeature, "status: todo", "status: retest", 1)
	_, got := ParseFeatures([]byte(src))
	check(t, got, []string{"F-001: retest needs a result (results is empty)"})
	src = strings.Replace(src, "results: []", "results:\n    - {date: 2026-12-01, env: staging, step: 1, result: fail, note: n, issue: \"\"}", 1)
	_, got = ParseFeatures([]byte(src))
	check(t, got, nil)
}
