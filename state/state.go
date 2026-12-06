// Package state parses and validates the two files every project keeps for
// the phase flow: doc/features.yaml (the feature list) and
// specs/NNN-slug/phase-state.yaml (a phase's saved state).
//
// Findings are plain sentences with no file prefix; the caller adds it.
package state

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"reflect"
	"regexp"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

var (
	FeatureStatuses = []string{"todo", "recommended", "picked", "brainstorming", "spec-review", "planning",
		"plan-review", "building", "code-review", "not-tested", "passed", "fixing", "deferred", "retest", "shipped"}
	Stages = []string{"spec", "spec-review", "planning", "plan-review", "building", "code-review",
		"signoff", "staging-test", "shipping", "done"}
	WaitingKinds = []string{"spec-review", "plan-review", "questions", "findings", "signoff", "staging-test"}
	// QAStates are the values of phase-state's qa: (a missing qa: reads as none).
	QAStates = []string{"none", "running", "passed", "failed"}
	// ViaValues are how an owner stop ended: answered by the owner, or a wait-decision result.
	ViaValues = []string{"owner", "approved", "defaulted", "changed", "vetoed"}
)

type Feature struct {
	ID         string   `yaml:"id"`
	Name       string   `yaml:"name"`
	Label      string   `yaml:"label"`
	Why        string   `yaml:"why"`
	UseCase    string   `yaml:"use_case"`
	Status     string   `yaml:"status"`
	Phase      string   `yaml:"phase"`
	TestScript []Step   `yaml:"test_script"`
	Results    []Result `yaml:"results"`
}

type Step struct {
	Step   int    `yaml:"step"`
	Do     string `yaml:"do"`
	Expect string `yaml:"expect"`
}

type Result struct {
	Date   string `yaml:"date"`
	Env    string `yaml:"env"`
	Step   int    `yaml:"step"`
	Check  string `yaml:"check"`
	Result string `yaml:"result"`
	Note   string `yaml:"note"`
	Issue  string `yaml:"issue"`
}

type PhaseState struct {
	Phase          string   `yaml:"phase"`
	Slug           string   `yaml:"slug"`
	Title          string   `yaml:"title"`
	Vehicle        string   `yaml:"vehicle"`
	Bundle         Bundle   `yaml:"bundle"`
	Stage          string   `yaml:"stage"`
	WaitingOnOwner *Waiting `yaml:"waiting_on_owner"`
	Parked         *Parked  `yaml:"parked"`
	// HeldFor is the run start a phase is held on staging for, untested, until that run's final
	// test. Empty when not held.
	HeldFor        string      `yaml:"held_for"`
	Approach       string      `yaml:"approach"`
	Session        string      `yaml:"session"`
	Tasks          Tasks       `yaml:"tasks"`
	CI             string      `yaml:"ci"`
	QA             string      `yaml:"qa"`
	LoadTest       bool        `yaml:"load_test"`
	Codex          Codex       `yaml:"codex"`
	Gates          Gates       `yaml:"gates"`
	LastProgressAt time.Time   `yaml:"last_progress_at"`
	Notes          []string    `yaml:"notes"`
	OwnerStops     []OwnerStop `yaml:"owner_stops"`
}

// OwnerStop is one answered owner stop, the trial measure for the veto window.
type OwnerStop struct {
	Kind        string    `yaml:"kind"`
	Since       time.Time `yaml:"since"`
	Answered    time.Time `yaml:"answered"`
	CouldDecide bool      `yaml:"could_decide"`
	Via         string    `yaml:"via"`
}

type Bundle struct {
	Features []string `yaml:"features"`
	Issues   []string `yaml:"issues"`
}

type Waiting struct {
	Kind      string    `yaml:"kind"`
	Since     time.Time `yaml:"since"`
	Link      string    `yaml:"link"`
	Questions int       `yaml:"questions"`
}

// Parked is a phase the owner parked: Pal Center shows it as Parked with its
// reason instead of under Waiting on you, while waiting_on_owner stays as it was.
type Parked struct {
	Since  time.Time `yaml:"since"`
	Reason string    `yaml:"reason"`
	Until  string    `yaml:"until"`
}

type Tasks struct {
	Done  int `yaml:"done"`
	Total int `yaml:"total"`
}

type Codex struct {
	Spec    int      `yaml:"spec"`
	Code    int      `yaml:"code"`
	UIUX    int      `yaml:"uiux"`
	Skipped []string `yaml:"skipped"`
}

type Gates struct {
	SpecApproved    *string `yaml:"spec_approved"`
	PlanApproved    *string `yaml:"plan_approved"`
	SignoffMerged   *string `yaml:"signoff_merged"`
	StagingTestDone *string `yaml:"staging_test_done"`
}

var (
	featureIDRe = regexp.MustCompile(`^F-\d{3,}$`)
	phaseRe     = regexp.MustCompile(`^\d{3}$`)
	issueRe     = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]*/[A-Za-z0-9._-]+#\d+$`)
	dateRe      = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	checkRe     = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	unknownRe   = regexp.MustCompile(`field \S+ not found in type state\.(\w+)`)
	runIDRe     = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:-]{0,63}$`)
)

// allowed maps each decoded type to its YAML field names, for the unknown-field hint.
var allowed = func() map[string]string {
	m := map[string]string{}
	for _, v := range []any{Feature{}, Step{}, Result{}, PhaseState{}, Bundle{}, Waiting{}, Parked{}, Tasks{}, Codex{}, Gates{}, OwnerStop{}, retroFront{}, Expected{}} {
		t := reflect.TypeOf(v)
		var names []string
		for i := 0; i < t.NumField(); i++ {
			name, _, _ := strings.Cut(t.Field(i).Tag.Get("yaml"), ",")
			names = append(names, name)
		}
		m[t.Name()] = strings.Join(names, ", ")
	}
	return m
}()

// hintAllowed appends the allowed field names after each unknown-field error.
func hintAllowed(msg string) string {
	return unknownRe.ReplaceAllStringFunc(msg, func(m string) string {
		typ := unknownRe.FindStringSubmatch(m)[1]
		if names, ok := allowed[typ]; ok {
			return m + " (allowed fields: " + names + ")"
		}
		return m
	})
}

func oneOf(v string, set []string) bool {
	for _, s := range set {
		if v == s {
			return true
		}
	}
	return false
}

func notOneOf(what, v string, set []string) string {
	return fmt.Sprintf("%s %q is not one of %s", what, v, strings.Join(set, ", "))
}

func validDate(s string) bool {
	if !dateRe.MatchString(s) {
		return false
	}
	_, err := time.Parse("2006-01-02", s)
	return err == nil
}

// decode reads exactly one YAML document strictly. A failure becomes one finding.
func decode(b []byte, out any) string {
	dec := yaml.NewDecoder(bytes.NewReader(b))
	dec.KnownFields(true)
	if err := dec.Decode(out); err != nil {
		if errors.Is(err, io.EOF) {
			return "file is empty"
		}
		msg := strings.TrimPrefix(err.Error(), "yaml: unmarshal errors:")
		msg = strings.TrimPrefix(strings.TrimSpace(msg), "yaml: ")
		return "invalid YAML: " + hintAllowed(strings.Join(strings.Fields(strings.ReplaceAll(msg, "\n", "; ")), " "))
	}
	var extra yaml.Node
	switch err := dec.Decode(&extra); {
	case errors.Is(err, io.EOF):
		return ""
	case err != nil:
		return "invalid YAML: " + err.Error()
	}
	return "invalid YAML: more than one YAML document"
}

// ParseFeatures decodes doc/features.yaml strictly and validates every entry.
func ParseFeatures(b []byte) ([]Feature, []string) {
	var fs []Feature
	if msg := decode(b, &fs); msg != "" {
		return nil, []string{msg}
	}
	var out []string
	add := func(id, format string, a ...any) { out = append(out, id+": "+fmt.Sprintf(format, a...)) }
	seen := map[string]bool{}
	for i, f := range fs {
		id := f.ID
		if id == "" {
			id = fmt.Sprintf("entry %d", i+1)
		}
		switch {
		case !featureIDRe.MatchString(f.ID):
			add(id, "id must look like F-012")
		case seen[f.ID]:
			add(id, "duplicate id")
		}
		seen[f.ID] = true
		if strings.TrimSpace(f.Name) == "" {
			add(id, "name is required")
		}
		if f.Label != "need" && f.Label != "might" {
			add(id, "label must be need or might")
		}
		if !oneOf(f.Status, FeatureStatuses) {
			add(id, "%s", notOneOf("status", f.Status, FeatureStatuses))
		}
		// retest re-runs a step that has a result; with none, Pal Center has no run to show.
		if f.Status == "retest" && len(f.Results) == 0 {
			add(id, "retest needs a result (results is empty)")
		}
		if f.Phase != "" && !phaseRe.MatchString(f.Phase) {
			add(id, "phase must be empty or three digits, like 096")
		}
		numbered := true
		steps := map[int]bool{}
		for j, s := range f.TestScript {
			steps[s.Step] = true
			if s.Step != j+1 {
				numbered = false
			}
		}
		if !numbered {
			add(id, "test_script steps must be numbered 1, 2, 3, …")
		}
		for j, s := range f.TestScript {
			if strings.TrimSpace(s.Do) == "" {
				add(id, "test_script step %d has no do", j+1)
			}
			if strings.TrimSpace(s.Expect) == "" {
				add(id, "test_script step %d has no expect", j+1)
			}
		}
		for j, r := range f.Results {
			n := j + 1
			if !validDate(r.Date) {
				add(id, "result %d: date must be YYYY-MM-DD", n)
			}
			if !oneOf(r.Env, []string{"local", "staging", "prod"}) {
				add(id, "result %d: env must be local, staging or prod", n)
			}
			switch {
			case r.Step != 0 && r.Check != "":
				add(id, "result %d: set step or check, not both", n)
			case r.Check != "":
				if !checkRe.MatchString(r.Check) {
					add(id, "result %d: check must be lower-case words joined by dashes, like offline-banner", n)
				}
			case r.Step == 0:
				add(id, "result %d: needs a step or a check", n)
			case !steps[r.Step]:
				add(id, "result %d: step %d is not in the test script", n, r.Step)
			}
			if r.Result != "pass" && r.Result != "fail" {
				add(id, "result %d: result must be pass or fail", n)
			}
		}
	}
	return fs, out
}

// ValidateFeaturesFor is ParseFeatures plus the rule that the shipped status
// needs the no-owner-test flow override.
func ValidateFeaturesFor(b []byte, flowOverrides []string) ([]Feature, []string) {
	fs, out := ParseFeatures(b)
	if oneOf("no-owner-test", flowOverrides) {
		return fs, out
	}
	for i, f := range fs {
		if f.Status != "shipped" {
			continue
		}
		id := f.ID
		if id == "" {
			id = fmt.Sprintf("entry %d", i+1)
		}
		out = append(out, id+": status shipped needs the no-owner-test flow override")
	}
	return fs, out
}

// ParsePhaseState decodes phase-state.yaml strictly and validates it.
func ParsePhaseState(b []byte) (*PhaseState, []string) {
	var ps PhaseState
	if msg := decode(b, &ps); msg != "" {
		return nil, []string{msg}
	}
	var out []string
	add := func(format string, a ...any) { out = append(out, fmt.Sprintf(format, a...)) }
	if !phaseRe.MatchString(ps.Phase) {
		add("phase must be three digits, like 096")
	}
	if strings.TrimSpace(ps.Slug) == "" {
		add("slug is required")
	}
	if strings.TrimSpace(ps.Title) == "" {
		add("title is required")
	}
	if ps.Vehicle != "phase" && ps.Vehicle != "quick-fix" {
		add("vehicle must be phase or quick-fix")
	}
	if !oneOf(ps.Stage, Stages) {
		add("%s", notOneOf("stage", ps.Stage, Stages))
	}
	if ps.Approach != "inline" && ps.Approach != "subagent" {
		add("approach must be inline or subagent")
	}
	if !oneOf(ps.CI, []string{"green", "red", "running", "none"}) {
		add("ci must be green, red, running or none")
	}
	if ps.QA == "" {
		ps.QA = "none"
	}
	if !oneOf(ps.QA, QAStates) {
		add("qa must be none, running, passed or failed")
	}
	if w := ps.WaitingOnOwner; w != nil {
		if !oneOf(w.Kind, WaitingKinds) {
			add("%s", notOneOf("waiting_on_owner.kind", w.Kind, WaitingKinds))
		}
		if w.Since.IsZero() {
			add("waiting_on_owner.since is required")
		}
		if w.Questions < 0 {
			add("waiting_on_owner.questions must not be negative")
		}
	}
	if p := ps.Parked; p != nil {
		if p.Since.IsZero() {
			add("parked.since is required")
		}
		if strings.TrimSpace(p.Reason) == "" {
			add("parked.reason is required")
		} else if strings.ContainsAny(p.Reason, "\r\n") {
			add("parked.reason must be one line")
		}
		if strings.ContainsAny(p.Until, "\r\n") {
			add("parked.until must be one line")
		}
	}
	if ps.HeldFor != "" && !runIDRe.MatchString(ps.HeldFor) {
		add("held_for must be a run start id: one word of letters, digits, dot, dash, underscore or colon, up to 64")
	}
	if ps.Tasks.Done < 0 || ps.Tasks.Total < 0 {
		add("tasks.done and tasks.total must not be negative")
	} else if ps.Tasks.Done > ps.Tasks.Total {
		add("tasks.done is more than tasks.total")
	}
	if ps.LastProgressAt.IsZero() {
		add("last_progress_at is required")
	}
	for _, f := range ps.Bundle.Features {
		if !featureIDRe.MatchString(f) {
			add("bundle.features: %q must look like F-012", f)
		}
	}
	for _, is := range ps.Bundle.Issues {
		if !issueRe.MatchString(is) {
			add("bundle.issues: %q must look like owner/repo#431", is)
		}
	}
	for _, g := range []struct {
		name string
		v    *string
	}{
		{"spec_approved", ps.Gates.SpecApproved},
		{"plan_approved", ps.Gates.PlanApproved},
		{"signoff_merged", ps.Gates.SignoffMerged},
		{"staging_test_done", ps.Gates.StagingTestDone},
	} {
		if g.v != nil && !validDate(*g.v) {
			add("gates.%s must be a date (YYYY-MM-DD) or null", g.name)
		}
	}
	for i, s := range ps.OwnerStops {
		n := i + 1
		if !oneOf(s.Kind, WaitingKinds) {
			add("owner_stops %d: %s", n, notOneOf("kind", s.Kind, WaitingKinds))
		}
		switch {
		case s.Since.IsZero():
			add("owner_stops %d: since is required", n)
		case s.Answered.IsZero():
			add("owner_stops %d: answered is required", n)
		case s.Answered.Before(s.Since):
			add("owner_stops %d: answered is before since", n)
		}
		switch {
		case !oneOf(s.Via, ViaValues):
			add("owner_stops %d: via must be owner, approved, defaulted, changed or vetoed", n)
		case s.Via != "owner" && !s.CouldDecide:
			add("owner_stops %d: via %s needs could_decide: true", n, s.Via)
		}
	}
	return &ps, out
}

// StagingTestWait reports a phase that waits for the owner's staging test without saying so: stage
// staging-test, no staging_test_done date and no waiting_on_owner, while a bundle feature is
// not-tested or retest and none is fixing (a fix now under way clears the wait on purpose). A phase
// with held_for waits for its run's final test instead, so it is never a lost wait. Pal Center
// reads waiting_on_owner for its Waiting on you row and its test runs. Empty when fine.
func StagingTestWait(ps *PhaseState, features []Feature) string {
	if ps == nil || ps.Stage != "staging-test" || ps.Gates.StagingTestDone != nil || ps.WaitingOnOwner != nil || ps.HeldFor != "" {
		return ""
	}
	status := map[string]string{}
	for _, f := range features {
		status[f.ID] = f.Status
	}
	waiting := false
	for _, id := range ps.Bundle.Features {
		switch status[id] {
		case "fixing":
			return ""
		case "not-tested", "retest":
			waiting = true
		}
	}
	if !waiting {
		return ""
	}
	return "stage staging-test with features waiting for the owner's test needs waiting_on_owner (kind staging-test)"
}

// HeldForFindings checks a held phase (held_for set) against its stage and the project's flow
// overrides: a hold needs stage staging-test, and the no-owner-test override has no final test to
// hold for. Nil when ps is nil or not held. ParsePhaseState (Pal Center's read) does not run these,
// so a slip never makes a phase unreadable; check and log do.
func HeldForFindings(ps *PhaseState, flowOverrides []string) []string {
	if ps == nil || ps.HeldFor == "" {
		return nil
	}
	var out []string
	if ps.Stage != "staging-test" {
		out = append(out, fmt.Sprintf("held_for needs stage staging-test, not %s (remove held_for when the hold ends)", ps.Stage))
	}
	if oneOf("no-owner-test", flowOverrides) {
		out = append(out, "held_for cannot be used with the no-owner-test flow override: nothing holds for a final test")
	}
	return out
}
