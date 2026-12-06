package state

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

const held = "held_for: r1\n"

// pal-harness 1.24.0: a phase held on staging for a run's final test (design D, ai-workshop#211, #212).
func TestParsePhaseStateHeldFor(t *testing.T) {
	base := string(read(t, "phase-state.yaml"))
	for _, id := range []string{"01JF8Z3K9QX2M4N6P8R0T2V4W6", "42", "run-7.a:b_c"} {
		ps, findings := ParsePhaseState([]byte(base + "held_for: " + id + "\n"))
		if len(findings) != 0 {
			t.Errorf("held_for %s: findings %v", id, findings)
			continue
		}
		if ps.HeldFor != id {
			t.Errorf("held_for %s: HeldFor = %q", id, ps.HeldFor)
		}
	}
	if ps, f := ParsePhaseState([]byte(base)); len(f) != 0 || ps.HeldFor != "" {
		t.Fatalf("no held_for: findings %v, held_for %q", f, ps.HeldFor)
	}
}

func TestParsePhaseStateHeldForFindings(t *testing.T) {
	base := string(read(t, "phase-state.yaml"))
	const want = "held_for must be a run start id: one word of letters, digits, dot, dash, underscore or colon, up to 64"
	tests := []struct {
		name, in, want string
	}{
		{"two words", "held_for: \"r1 r2\"\n", want},
		{"leading dash", "held_for: \"-r1\"\n", want},
		{"blank spaces", "held_for: \"  \"\n", want},
		{"65 characters", "held_for: " + strings.Repeat("a", 65) + "\n", want},
		{"two lines", "held_for: \"r1\\nr2\"\n", want},
		{"a map", "held_for: {run: r1}\n", "cannot unmarshal"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, f := ParsePhaseState([]byte(base + tc.in))
			if !strings.Contains(strings.Join(f, "\n"), tc.want) {
				t.Errorf("findings %v, want one containing %q", f, tc.want)
			}
		})
	}
	if _, f := ParsePhaseState([]byte(base + "held_for: " + strings.Repeat("a", 64) + "\n")); len(f) != 0 {
		t.Errorf("64 characters: findings %v", f)
	}
}

func TestStagingTestWaitHeldFor(t *testing.T) {
	feats := []Feature{{ID: "F-039", Status: "not-tested"}}
	ps := &PhaseState{Stage: "staging-test", Bundle: Bundle{Features: []string{"F-039"}}}
	if got := StagingTestWait(ps, feats); got == "" {
		t.Fatal("not held: want a finding")
	}
	ps.HeldFor = "r1"
	if got := StagingTestWait(ps, feats); got != "" {
		t.Errorf("held: got %q, want none", got)
	}
}

func TestHeldForFindings(t *testing.T) {
	const noOwner = "held_for cannot be used with the no-owner-test flow override: nothing holds for a final test"
	stage := func(s string) string {
		return fmt.Sprintf("held_for needs stage staging-test, not %s (remove held_for when the hold ends)", s)
	}
	at := func(stage, id string) *PhaseState { return &PhaseState{Stage: stage, HeldFor: id} }
	type heldCase struct {
		name string
		ps   *PhaseState
		flow []string
		want []string
	}
	tests := []heldCase{
		{"nil phase state", nil, []string{"no-owner-test"}, nil},
		{"not held", at("shipping", ""), []string{"no-owner-test"}, nil},
		{"held at staging-test", at("staging-test", "r1"), nil, nil},
		{"held at shipping", at("shipping", "r1"), nil, []string{stage("shipping")}},
		{"held at done", at("done", "r1"), nil, []string{stage("done")}},
		{"held at signoff", at("signoff", "r1"), nil, []string{stage("signoff")}},
		{"no-owner-test", at("staging-test", "r1"), []string{"no-owner-test"}, []string{noOwner}},
		{"both", at("shipping", "r1"), []string{"auto-promote", "no-owner-test"}, []string{stage("shipping"), noOwner}},
	}
	for _, o := range []string{"auto-promote", "uat-queue", "uat-at-end", "installer-ready", "ci-test-summary", "no-ultracode"} {
		tests = append(tests, heldCase{o, at("staging-test", "r1"), []string{o}, nil})
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := HeldForFindings(tc.ps, tc.flow); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("HeldForFindings = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestNewerFieldsHeldFor(t *testing.T) {
	ps := []byte(string(read(t, "phase-state.yaml")) + held)
	for reader, want := range map[string][]Newer{
		"1.22.0": {{"held_for", "1.24.0"}},
		"1.23.0": {{"held_for", "1.24.0"}},
		"1.24.0": nil,
	} {
		v, err := ParseVersion(reader)
		if err != nil {
			t.Fatal(err)
		}
		if got := NewerFields("phase-state", ps, v); !reflect.DeepEqual(got, want) {
			t.Errorf("reader %s: NewerFields = %v, want %v", reader, got, want)
		}
	}
}
