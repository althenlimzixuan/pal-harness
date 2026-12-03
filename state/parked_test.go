package state

import (
	"reflect"
	"strings"
	"testing"
)

const parked = "parked: {since: 2026-12-03T09:00:00+08:00, reason: \"Waits for F-028\", until: \"F-028 done\"}\n"

// pal-harness 1.21.0: a phase the owner parks (design D, ai-workshop#190).
func TestParsePhaseStateParked(t *testing.T) {
	base := string(read(t, "phase-state.yaml"))
	ps, findings := ParsePhaseState([]byte(base + parked))
	if len(findings) != 0 {
		t.Fatalf("valid parked: findings %v", findings)
	}
	if ps.Parked == nil || ps.Parked.Reason != "Waits for F-028" || ps.Parked.Until != "F-028 done" || ps.Parked.Since.IsZero() {
		t.Fatalf("parked = %+v", ps.Parked)
	}
	if ps, f := ParsePhaseState([]byte(base)); len(f) != 0 || ps.Parked != nil {
		t.Fatalf("no parked: findings %v, parked %+v", f, ps.Parked)
	}
	noUntil := "parked: {since: 2026-12-03T09:00:00+08:00, reason: \"Owner parked it\"}\n"
	if _, f := ParsePhaseState([]byte(base + noUntil)); len(f) != 0 {
		t.Fatalf("parked without until: findings %v", f)
	}
}

func TestParsePhaseStateParkedFindings(t *testing.T) {
	base := string(read(t, "phase-state.yaml"))
	tests := []struct {
		name, in, want string
	}{
		{"no since", "parked: {reason: \"Waits\"}\n", "parked.since is required"},
		{"no reason", "parked: {since: 2026-12-03T09:00:00+08:00}\n", "parked.reason is required"},
		{"blank reason", "parked: {since: 2026-12-03T09:00:00+08:00, reason: \"  \"}\n", "parked.reason is required"},
		{"two-line reason", "parked: {since: 2026-12-03T09:00:00+08:00, reason: \"one\\ntwo\"}\n", "parked.reason must be one line"},
		{"two-line until", "parked: {since: 2026-12-03T09:00:00+08:00, reason: \"Waits\", until: \"a\\nb\"}\n", "parked.until must be one line"},
		{"unknown field", "parked: {since: 2026-12-03T09:00:00+08:00, reason: \"Waits\", by: owner}\n", "allowed fields: since, reason, until"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, f := ParsePhaseState([]byte(base + tc.in))
			if !strings.Contains(strings.Join(f, "\n"), tc.want) {
				t.Errorf("findings %v, want one containing %q", f, tc.want)
			}
		})
	}
}

func TestNewerFieldsParked(t *testing.T) {
	ps := []byte(string(read(t, "phase-state.yaml")) + parked)
	for reader, want := range map[string][]Newer{
		"1.20.0": {{"parked", "1.21.0"}},
		"1.21.0": nil,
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
