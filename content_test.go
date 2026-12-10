package harness_test

import (
	"io/fs"
	"path"
	"sort"
	"strings"
	"testing"

	harness "github.com/althenlimzixuan/pal-harness"
	"github.com/althenlimzixuan/pal-harness/manifest"
	"github.com/althenlimzixuan/pal-harness/state"
	"gopkg.in/yaml.v3"
)

func TestContentComplete(t *testing.T) {
	want := []string{
		"content/agents/retro.md",
		"content/agents/review-code.md",
		"content/agents/review-contract.md",
		"content/agents/review-errors.md",
		"content/agents/review-plan.md",
		"content/agents/review-security.md",
		"content/agents/review-tests.md",
		"content/agents/review-ui.md",
		"content/practices/conflict_protocol.md",
		"content/practices/devops_cicd.md",
		"content/practices/django_admin.md",
		"content/practices/go_api.md",
		"content/practices/nextjs_web.md",
		"content/practices/product_docs.md",
		"content/practices/react_native.md",
		"content/practices/ssot_standard.md",
		"content/practices/testing.md",
		"content/practices/workflow.md",
		"content/skills/phase/SKILL.md",
		"content/skills/phase/references/build.md",
		"content/skills/phase/references/company-mode.md",
		"content/skills/phase/references/linux-check.md",
		"content/skills/phase/references/plan.md",
		"content/skills/phase/references/qa.md",
		"content/skills/phase/references/review.md",
		"content/skills/phase/references/ship.md",
		"content/skills/phase/references/signoff.md",
		"content/skills/phase/references/spec.md",
		"content/skills/phase/references/staging-test.md",
		"content/skills/phase/references/subagents.md",
		"content/skills/phase/references/uat-at-end.md",
		"content/skills/phase/references/uat.md",
		"content/skills/phase/references/workflows.md",
		"content/skills/pm/SKILL.md",
		"content/skills/pm/references/chores.md",
		"content/skills/quick-fix/SKILL.md",
		"content/templates/adr-conflict.md",
		"content/templates/adr.md",
		"content/templates/ci.yml",
		"content/templates/decisions.md",
		"content/templates/features.yaml",
		"content/templates/held-releases.md",
		"content/templates/implementer-report.md",
		"content/templates/infra.mmd",
		"content/templates/later.md",
		"content/templates/north-star.md",
		"content/templates/owner-stop.md",
		"content/templates/phase-state.yaml",
		"content/templates/plan.md",
		"content/templates/reports.mjs",
		"content/templates/retro.md",
		"content/templates/runbook-android-release.md",
		"content/templates/screens.spec.ts",
		"content/templates/signoff-pr.md",
		"content/templates/spec.md",
		"content/templates/test-summary.md",
	}
	var got []string
	err := fs.WalkDir(harness.Content, "content", func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			got = append(got, p)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(got)
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("content files:\n got %v\nwant %v", got, want)
	}

	for _, p := range got {
		b, _ := harness.Content.ReadFile(p)
		text := string(b)
		if strings.Contains(text, `C:\Users`) {
			t.Errorf("%s contains an absolute C:\\Users path", p)
		}
		if strings.HasPrefix(p, "content/practices/") {
			for _, bad := range []string{"Shape B", "single Service", "squash merge to `main`"} {
				if strings.Contains(text, bad) {
					t.Errorf("%s contains %q", p, bad)
				}
			}
		}
		for _, line := range strings.Split(text, "\n") {
			if strings.HasPrefix(line, "<!-- pal:begin") || strings.HasPrefix(line, "<!-- pal:end") {
				t.Errorf("%s has a line-leading block marker: %q", p, line)
			}
		}
	}

	lines := func(p string) int {
		b, _ := harness.Content.ReadFile(p)
		return strings.Count(strings.TrimRight(string(b), "\n"), "\n") + 1
	}
	if n := lines("content/practices/ssot_standard.md"); n > 150 {
		t.Errorf("ssot_standard.md has %d lines, max 150", n)
	}
	if n := lines("content/practices/conflict_protocol.md"); n > 60 {
		t.Errorf("conflict_protocol.md has %d lines, max 60", n)
	}

	text := func(p string) string {
		b, err := harness.Content.ReadFile("content/" + p)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	has := func(p string, subs ...string) {
		t.Helper()
		for _, s := range subs {
			if !strings.Contains(text(p), s) {
				t.Errorf("%s lacks %q", p, s)
			}
		}
	}
	lacks := func(p string, subs ...string) {
		t.Helper()
		for _, s := range subs {
			if strings.Contains(text(p), s) {
				t.Errorf("%s still contains %q", p, s)
			}
		}
	}

	// Lint before every push, at CI's pinned version (an @latest linter failed a PR overnight).
	has("practices/workflow.md", "Check before every push and PR", "CI never installs a linter `@latest`")
	has("practices/go_api.md", "Pin one version in CI and in `make lint`", "Never `@latest`")

	// R26: the contract-sync lines point to product_docs' split rule; no
	// practice tells a component to carry doc/API.md.
	for _, p := range []string{"practices/workflow.md", "practices/go_api.md"} {
		has(p, "split rule in `product_docs.md`", "the SSOT repo's PR updates its `doc/openapi.yaml` copy and `doc/API.md`")
		lacks(p, "regenerate `openapi.yaml`, update `doc/API.md`")
	}
	has("practices/ssot_standard.md",
		"**Deliberately absent from the SSOT repo:**",
		"never edit `.pal-harness/` by hand",
		"`harness.overrides` entry (item, source, reason, since)",
		"only by a PR to `pal-harness`",
		"The §4.5 copy drift check is manual until a later harness release",
		"Regenerating it is manual until a later harness release")
	has("practices/product_docs.md",
		"The §4.5 copy drift check is manual until a later harness release",
		"Regenerating it is manual until a later harness release")

	// §2.1: feature PRs into dev may be squash-merged; it is not a rule.
	for _, p := range []string{"practices/workflow.md", "practices/devops_cicd.md"} {
		has(p, "may be squash-merged")
		lacks(p, "squash-merge feature PRs", "squash-merge into")
	}

	// The phase flow practices (design §3-§11, §12.8).
	has("practices/workflow.md", ".pal-harness/skills/phase/SKILL.md", "before production", "[HUMAN GATE]",
		"spec", "plan", "sign-off", "staging test", "retro", "10 minutes", "Code patterns", "pal-review", "accept all")
	lacks("practices/workflow.md", "Four phases, each with a gate")
	has("practices/testing.md", "_test_reports/<component>/", "summary.md", "tree hash", "80%", "20%",
		"5 points", "include load test", "n/a")
	has("practices/ssot_standard.md", "doc/features.yaml", "doc/north-star.md", "doc/decisions.md",
		"doc/later.md", "_test_reports/", "phase-state.yaml")
	lacks("practices/ssot_standard.md", "superpowers writes its design and plan into that folder")
	has("practices/devops_cicd.md", "before production", "staging → main")

	has("templates/adr-conflict.md", "- **Status:** Accepted\n")

	// The phase flow templates (design §5, §6, §10.1, §11.3, §12.8.6).
	has("templates/spec.md", "## Summary", "## Questions for the owner", "## Calls I made", "## Features",
		"## UX outline", "## Contract", "## Out of scope", "## Appendix",
		"Delete this section when the phase does not change the API.",
		"**Why:**", "**Use case:**", "**Test script:**")
	if sp := text("templates/spec.md"); strings.Index(sp, "Delete this section when the phase does not change the API.") < strings.Index(sp, "## Contract") {
		t.Errorf("spec.md: the delete line must sit under ## Contract")
	}
	has("templates/plan.md", "## Summary", "## Build approach", "## Reports", "## Tasks", "include load test")
	has("templates/signoff-pr.md", "[HUMAN GATE]", "## Summary", "## Calls I made", "## Review results",
		"## Test reports", "## When you merge", "## Your test scripts")
	has("templates/retro.md", "## Went well", "## Went badly", "## Ideas")
	has("templates/test-summary.md", "1.", "coverage", "p95")

	if _, f := state.ParsePhaseState([]byte(text("templates/phase-state.yaml"))); len(f) != 0 {
		t.Errorf("templates/phase-state.yaml findings: %v", f)
	}
	if _, f := state.ParseFeatures([]byte(text("templates/features.yaml"))); len(f) != 0 {
		t.Errorf("templates/features.yaml findings: %v", f)
	}

	// The pm skill: choosing the work (design §3, §4, §12.8.1/5/9).
	has("skills/pm/SKILL.md", "name: pm", "up to 6", "at least one roadmap feature", "bundle",
		"about one working day", "quick-fix", "owner-task", "doc/later.md", "every 5 phases",
		"doc/north-star.md", "doc/features.yaml", "Approved to run", "Recommended next", "Todo",
		"/pm pickup", "retest", "deferred", "seed")

	// The phase and quick-fix skills: running the work (design §5-§11, §12.3, §12.5, §12.8.2-4/7/8).
	has("skills/phase/SKILL.md", "name: phase",
		"references/spec.md", "references/plan.md", "references/build.md", "references/review.md",
		"references/signoff.md", "references/staging-test.md", "references/ship.md", "retro",
		"`spec`", "`spec-review`", "`planning`", "`plan-review`", "`building`", "`code-review`",
		"`signoff`", "`staging-test`", "`shipping`", "`done`",
		"phase-state.yaml", "last_progress_at", "waiting_on_owner", "10 minutes", "pal-harness render",
		"Remote Control", "PushNotification", "superpowers:writing-plans",
		"superpowers:subagent-driven-development", "not available", "_feedbacks/", "local stack",
		".pal-worktrees/<KEY>-<NNN>/", "session:", "docs/NNN-slug", "needs you", "pal-work")
	has("skills/phase/references/spec.md", "Calls I made", "recommended answer", "accept all", "skip Codex",
		"--kind doc", "doc/decisions.md", "test script", "contract", "split the phase")
	has("skills/phase/references/plan.md", "test file", "fixture", "pal-review-plan", "include load test")
	has("skills/phase/references/build.md", "quick fix", "up to ~4 tasks", "5 or more tasks", "feature/NNN-slug",
		"needs you", "stuck", "1 hour")
	has("skills/phase/references/review.md", "pal-review-code", "pal-review-tests", "pal-review-errors",
		"pal-review-security", "pal-review-contract", "pal-review-ui", "--kind code", "--kind uiux",
		"minor", "major", "critical", "3 rounds", "5 rounds", "doc/later.md")
	has("skills/phase/references/signoff.md", "[HUMAN GATE]", "templates/signoff-pr.md", "docs/NNN-slug",
		"dev → staging")
	has("skills/phase/references/staging-test.md", "fresh seed data", "fix now", "defer", "branches from staging",
		"feedback", "retest", "Expo Go")
	has("skills/phase/references/ship.md", "torn down", "48 hours", "smoke check", "retro", "recommended next",
		"harness capture")
	has("skills/quick-fix/SKILL.md", "name: quick-fix", "one review", "test step")

	// The agents (design §6.3, §8, §9.5, §11.3).
	for _, a := range []string{"review-code", "review-tests", "review-errors", "review-security",
		"review-contract", "review-ui", "review-plan"} {
		has("agents/"+a+".md", "none", "minor", "major", "critical", "specs/NNN-slug/reviews/")
	}
	has("agents/review-code.md", "TDD", "clean layers", "SOLID", "DRY")
	has("agents/review-tests.md", "80%", "fixture", "stale", "_test_reports/")
	has("agents/review-errors.md", "silent")
	has("agents/review-security.md", "secrets")
	has("agents/review-contract.md", "openapi.yaml", "API.md")
	has("agents/review-ui.md", "contrast", "screen-reader")
	has("agents/review-plan.md", "every spec feature", "code patterns", "contract", "one working day", "test file")
	has("agents/retro.md", "Went well", "Went badly", "harness capture", "_feedbacks/")

	// Pal Center 0.4.0 CLIs (pal-work, pal-capture, doc kind, worktree-set reviews).
	has("skills/phase/references/staging-test.md", "wait-results --phase NNN", "Monitor", "results --phase NNN",
		"Pal Center version:", "gh pr merge", "--merge")
	has("skills/phase/SKILL.md", "wait-results --phase NNN", "Monitor", "results --phase NNN",
		"Pal Center version:", "status --session", "older than 0.4.0", "exits 5", "gh pr merge --merge")
	has("skills/phase/references/spec.md", "--spec specs/NNN-slug")
	has("agents/retro.md", "Capture CLI:")
	has("skills/phase/references/ship.md", "Capture CLI:")
	has("skills/pm/SKILL.md", "Work CLI:")
	has("skills/quick-fix/SKILL.md", "gh pr merge --merge", "Pal Center version:")
	has("skills/phase/references/review.md", "gh pr merge", "--merge", "Pal Center version:")
	for _, p := range []string{"skills/phase/SKILL.md", "skills/phase/references/review.md",
		"skills/phase/references/spec.md", "skills/quick-fix/SKILL.md"} {
		s := text(p)
		const phrase = "not available (worktree set)"
		for i := 0; ; {
			j := strings.Index(s[i:], phrase)
			if j < 0 {
				break
			}
			j += i
			lo, hi := max(0, j-300), min(len(s), j+300)
			if !strings.Contains(s[lo:hi], "older than 0.4.0") {
				t.Errorf("%s: %q is not beside \"older than 0.4.0\"", p, phrase)
			}
			i = j + len(phrase)
		}
	}
	for _, p := range []string{"skills/phase/references/review.md", "skills/quick-fix/SKILL.md",
		"skills/phase/references/staging-test.md", "skills/pm/SKILL.md"} {
		if strings.Contains(text(p), "--squash") {
			t.Errorf("%s: session PRs merge with --merge, never --squash", p)
		}
	}

	// Size caps (anti-goal: rule growth) and front matter for skills and agents.
	front := func(p string) map[string]string {
		m := map[string]string{}
		ls := strings.Split(text(p), "\n")
		if ls[0] != "---" {
			t.Errorf("%s has no front matter", p)
			return m
		}
		for _, l := range ls[1:] {
			if l == "---" {
				return m
			}
			if k, v, ok := strings.Cut(l, ":"); ok {
				m[strings.TrimSpace(k)] = strings.TrimSpace(v)
			}
		}
		t.Errorf("%s front matter is not closed", p)
		return m
	}
	for _, g := range []struct {
		pattern string
		max     int
	}{
		{"content/skills/*/SKILL.md", 250},
		{"content/skills/*/references/*.md", 150},
		{"content/agents/*.md", 120},
	} {
		matches, err := fs.Glob(harness.Content, g.pattern)
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range matches {
			if n := lines(p); n > g.max {
				t.Errorf("%s has %d lines, max %d", p, n, g.max)
			}
		}
	}
	skills, _ := fs.Glob(harness.Content, "content/skills/*/SKILL.md")
	for _, p := range skills {
		fm := front(strings.TrimPrefix(p, "content/"))
		if want := path.Base(path.Dir(p)); fm["name"] != want {
			t.Errorf("%s name = %q, want %q", p, fm["name"], want)
		}
		if fm["description"] == "" {
			t.Errorf("%s has no description", p)
		}
	}
	agents, _ := fs.Glob(harness.Content, "content/agents/*.md")
	for _, p := range agents {
		fm := front(strings.TrimPrefix(p, "content/"))
		if want := "pal-" + strings.TrimSuffix(path.Base(p), ".md"); fm["name"] != want {
			t.Errorf("%s name = %q, want %q", p, fm["name"], want)
		}
		if fm["description"] == "" || fm["model"] == "" {
			t.Errorf("%s needs a description and a model", p)
		}
		if !strings.Contains(fm["tools"], "Read") {
			t.Errorf("%s tools = %q, must include Read", p, fm["tools"])
		}
	}
}

// pal-harness 1.4.0: single-repo projects, the flow overrides and the
// infrastructure section (phase flow move design §4-§6, Start work design §6).
func TestFlowOverridesDocumented(t *testing.T) {
	text := func(p string) string {
		t.Helper()
		b, err := harness.Content.ReadFile("content/" + p)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	has := func(p string, subs ...string) {
		t.Helper()
		s := text(p)
		for _, sub := range subs {
			if !strings.Contains(s, sub) {
				t.Errorf("%s lacks %q", p, sub)
			}
		}
	}
	lacks := func(p string, subs ...string) {
		t.Helper()
		s := text(p)
		for _, sub := range subs {
			if strings.Contains(s, sub) {
				t.Errorf("%s still contains %q", p, sub)
			}
		}
	}

	for _, name := range manifest.FlowOverrideNames {
		has("skills/phase/SKILL.md", "`"+name+"`")
	}
	has("skills/phase/SKILL.md", "harness.flow_overrides")
	for _, p := range []string{"skills/phase/SKILL.md", "skills/quick-fix/SKILL.md", "skills/pm/SKILL.md"} {
		has(p, "Single-repo projects")
	}
	has("templates/spec.md", "## Infrastructure", "doc/infra.mmd", "no change")
	has("templates/infra.mmd", "flowchart", "never project ids, hostnames, client ids, keys or URLs")
	has("skills/phase/references/spec.md", "Infrastructure", "doc/infra.mmd", "templates/infra.mmd",
		"names and kinds only", "What to expect now")

	// No plan stop (Start work design §6.1).
	has("skills/phase/references/plan.md", "Auto-approved (YYYY-MM-DD) — no plan stop", "gates.plan_approved",
		"`stage: building`")
	lacks("skills/phase/references/plan.md", "needs you: plan", "Building starts only after the owner approves the plan")
	lacks("skills/phase/SKILL.md", "Owner stop: the owner approves the plan")
	lacks("templates/plan.md", "Building starts only after you approve this plan", `Reply "approved" to start`)
	has("templates/plan.md", "There is no plan stop", `when you said "include load test" in the spec reply`)
	lacks("practices/workflow.md", "build starts only after the owner approves", "in the approval")
	has("practices/workflow.md", "There is no plan stop", "in the spec reply")
	lacks("practices/testing.md", "to the plan approval")
	has("practices/testing.md", `"include load test" to the spec reply`)

	// "include load test" is recorded at spec approval, before the compaction.
	has("skills/phase/references/spec.md", "set `load_test: true` in `phase-state.yaml`")
	lacks("skills/phase/references/plan.md", "spec reply said")
	has("skills/phase/references/plan.md", "`load_test` stays as the spec stage set it")

	// installer-ready: the phase sets the version that ship tags.
	has("skills/phase/references/plan.md", "Under `installer-ready`", "the last task bumps the version")

	// Single-repo: report, review and state commits do not make a report stale.
	const finalCommit = "the last commit that changes code"
	for _, p := range []string{"skills/phase/SKILL.md", "agents/review-tests.md", "practices/testing.md"} {
		has(p, finalCommit, "do not make a report stale")
	}
	has("agents/review-tests.md", "git rev-parse <final commit>^{tree}")
	lacks("agents/review-tests.md", "git rev-parse <branch>^{tree}")

	has("skills/phase/references/signoff.md", "`auto-promote`", "`ci-test-summary`", "plan.md", "What to expect now")
	has("skills/phase/references/review.md", "`ci-test-summary`")
	has("skills/phase/references/staging-test.md", "`no-owner-test`")
	has("skills/phase/references/ship.md", "`auto-promote`", "`no-owner-test`", "`shipped`", "`installer-ready`",
		"gh release download --pattern '*-setup.exe' --dir \"$USERPROFILE/Downloads\"",
		"Never stop or start Pal Center")
	has("skills/quick-fix/SKILL.md", "docs/NNN-slug")
	has("skills/pm/SKILL.md", "`shipped`", "component worktrees")
	has("practices/ssot_standard.md", "single-repo", "harness.flow_overrides")
	has("templates/features.yaml", "shipped", "no-owner-test")
	has("agents/review-code.md", "owner guide")
	has("agents/review-contract.md", "Infrastructure", "doc/infra.mmd")
	has("templates/signoff-pr.md", "plan")

	// Pre-release fix wave.
	lacks("practices/workflow.md", "the **plan**, the")
	has("practices/workflow.md", "The three planned owner stops", "owner guide in the same PR")
	has("skills/phase/references/ship.md", "through Bash", `"$env:USERPROFILE\Downloads"`, "--clobber",
		"Check the file exists", "A failed release workflow or download", "gh release edit vX.Y.Z")
	has("skills/quick-fix/SKILL.md", "Under `installer-ready`", "bumps the version (patch)")
	has("skills/phase/references/signoff.md", "Under `auto-promote`, drop the `[HUMAN GATE] ` prefix",
		"merges on its own once CI passes")
	has("templates/signoff-pr.md", "drop the `[HUMAN GATE] ` prefix", "With `auto-promote`", "With `no-owner-test`")
	has("agents/review-code.md", "when the project has an owner guide")
	lacks("agents/review-code.md", "owner checklist or README")
	has("practices/ssot_standard.md", "| Infrastructure diagram (runtime parts) | `doc/infra.mmd` |")
	has("skills/phase/references/build.md", "owner guide in the same PR")
}

// pal-harness 1.4.1: LFPV phase 002 retro fixes (1.4.1 design, changes 1-7).
func TestRetro002Rules(t *testing.T) {
	text := func(p string) string {
		t.Helper()
		b, err := harness.Content.ReadFile("content/" + p)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	has := func(p string, subs ...string) {
		t.Helper()
		s := text(p)
		for _, sub := range subs {
			if !strings.Contains(s, sub) {
				t.Errorf("%s lacks %q", p, sub)
			}
		}
	}
	lacks := func(p string, subs ...string) {
		t.Helper()
		s := text(p)
		for _, sub := range subs {
			if strings.Contains(s, sub) {
				t.Errorf("%s still contains %q", p, sub)
			}
		}
	}

	// 1. Dev-tooling npm advisories: audit-ci with an allowlist that expires.
	has("practices/devops_cicd.md", "`npx audit-ci --high --config audit-ci.jsonc`", "`allowlist`", "GHSA",
		"90 days", "an expired entry stops suppressing, so CI fails while the advisory is still present",
		"`npm audit fix` without `--force`", "dev tooling", "Allowlisting shipped code is never allowed",
		`"allowlist": [{ "GHSA-xxxx-xxxx-xxxx": { "active": true, "notes": "Expo CLI only; not shipped", "expiry": "YYYY-MM-DD" } }]`,
		"`\"active\": true`")
	lacks("practices/devops_cicd.md", "npm audit --audit-level=high", "An expired entry fails CI")
	has("practices/testing.md", "audit-ci.jsonc", "devops_cicd.md")

	// 2. Test reports: one command, once, after the last review fix.
	for _, p := range []string{"practices/testing.md", "skills/phase/references/review.md"} {
		has(p, "`make reports`", "`npm run reports`", "after the last review fix", "not per reviewer")
	}
	has("practices/testing.md", "`jest-html-reporter`", "demo data", "stale-report finding",
		"must match `summary.md`", "CI's report jobs run the same command",
		"every report the phase needs on the final commit")
	lacks("skills/phase/references/review.md", "Make them before the reviewers run")
	has("skills/phase/references/review.md", "make the reports again on the new final commit",
		"reports not made yet: skip the report checks (3–7)")
	has("agents/review-tests.md", "only when the session says the reports are made")
	lacks("skills/quick-fix/SKILL.md", "1. Make the reports as the phase's `references/review.md` section 1 says.")

	// 3 and 4. React Native on Windows: arm64-only local builds; Metro watches; adb is never dropped.
	has("practices/react_native.md", "## Native builds on Windows",
		"`cd android && ./gradlew assembleDebug -PreactNativeArchitectures=arm64-v8a --priority=low`",
		"`ORG_GRADLE_PROJECT_reactNativeArchitectures=arm64-v8a`", "`npx expo run:android`", "`--all-arch`",
		"`org.gradle.priority=low`", "EAS only", "31 minutes",
		"## Device testing", "`npx expo start`", "`CI=1`", "`--non-interactive`",
		"Never run `adb disconnect` or `adb kill-server`", "wireless debugging", "reconnect once",
		"the device details saved in the project's docs (if none are saved, ask the owner)", "ask the owner")
	has("practices/react_native.md", "`%USERPROFILE%\\.gradle\\gradle.properties`", "`GRADLE_USER_HOME`")
	lacks("practices/react_native.md", "start /low", "device notes", "`android/gradle.properties`")
	rn := text("practices/react_native.md")
	b, d := strings.Index(rn, "## Build & Deploy"), strings.Index(rn, "## Native builds on Windows")
	ts, dv := strings.Index(rn, "## Testing"), strings.Index(rn, "## Device testing")
	if b < 0 || d < 0 || ts < 0 || dv < 0 || !(b < d && ts < dv) {
		t.Errorf("react_native.md: Native builds on Windows must follow Build & Deploy, Device testing must follow Testing")
	}

	// 5. Go mocks: superseded in 1.7.0 by the flat top-level mocks/ (TestHarness170Rules).
	has("practices/go_api.md", ".mockery.yaml", "mocks/                # generated by `make mock`")
	has("practices/testing.md", ".mockery.yaml")

	// 6. Surprising steps say why, in the step.
	has("skills/phase/references/spec.md", "(by design:", "likely to surprise")
	has("templates/spec.md", "(by design:", "only when a result may surprise you")
	lacks("templates/spec.md", "(by design: (")

	// 7. "Ready for your test" lists the steps inline.
	has("skills/phase/references/staging-test.md", "lists each bundle feature's numbered steps inline",
		"needs you: phase NNN is ready for your test — N steps",
		"in Pal Center's Work tab, each feature's **Test** button under Waiting on you opens its steps")
}

// pal-harness 1.5.0: the open harness captures (1.5.0 design, changes 1-15).
func TestHarness150Rules(t *testing.T) {
	text := func(p string) string {
		t.Helper()
		b, err := harness.Content.ReadFile("content/" + p)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	has := func(p string, subs ...string) {
		t.Helper()
		s := text(p)
		for _, sub := range subs {
			if !strings.Contains(s, sub) {
				t.Errorf("%s lacks %q", p, sub)
			}
		}
	}
	lacks := func(p string, subs ...string) {
		t.Helper()
		s := text(p)
		for _, sub := range subs {
			if strings.Contains(s, sub) {
				t.Errorf("%s still contains %q", p, sub)
			}
		}
	}

	// 1. CI minutes and spending-limit blocks.
	for _, p := range []string{"skills/phase/references/review.md", "skills/phase/references/signoff.md", "skills/quick-fix/SKILL.md"} {
		has(p, "spending")
	}
	has("templates/signoff-pr.md", "CI did not run on", "paired medians against the base commit")
	lacks("templates/signoff-pr.md", "change since the last report")
	has("practices/devops_cicd.md", "## CI runs and minutes", "plus `push` only on `dev`, `staging` and `main`",
		"run on `pull_request`\n  only", "spending limit", "local-ci-YYYY-MM-DD-HHmm.md",
		"ci blocked: Actions spending limit; local CI green", "it is not an owner stop")
	has("skills/phase/references/build.md", "read why first", "is not a fix round")

	// 2. Bot dependency PRs get CI and land before a phase branches.
	has("practices/devops_cicd.md", "`GITHUB_TOKEN`", "`workflow_dispatch:`", "`gh workflow run ci.yml --ref <branch>`")
	has("skills/phase/references/build.md", "**Bot PRs first.**", "--author app/github-actions",
		"`gh pr reopen <n> -R <owner/repo>`", "reopen by the session fires `pull_request`", "that is not a fix round")

	// 3. Scripts write only inside the worktree set.
	has("skills/phase/SKILL.md", "A script that writes files gets its target as an absolute path inside the set",
		"run it in a subshell started in the set", "`pal-harness log` refuses a folder outside `.pal-worktrees/`")
	has("skills/phase/references/build.md", "never run them from the session's own folder",
		"`(cd <set> && bash <sdd>/scripts/sdd-workspace <set>/specs/NNN-slug/plan.md)`",
		"`(cd <set> && bash <sdd>/scripts/task-brief <set>/specs/NNN-slug/plan.md N)`",
		"`(cd <set>/<component> && bash <sdd>/scripts/review-package")

	// 4. pal-harness log stamps the log and last_progress_at.
	has("skills/phase/SKILL.md", "`pal-harness log <set>/specs/NNN-slug '<headline>' [body file]`",
		"Never type either by hand", "by `pal-harness log`", "then `pal-harness log`, then commit")
	lacks("skills/phase/SKILL.md", "`last_progress_at` now")
	lacks("skills/quick-fix/SKILL.md", "`last_progress_at` now")
	has("skills/quick-fix/SKILL.md", "`pal-harness log`")
	has("practices/ssot_standard.md", "`log <phase folder> <headline> [body file]`", "`contrast <foreground> <background>`")

	// 5. Contrast is measured.
	has("agents/review-ui.md", "Measure, never estimate", "`pal-harness contrast 'oklch(0.62 0.19 260)' '#ffffff'`",
		"an unquoted `#` starts a comment", "the measured ratio and the threshold")
	has("skills/phase/references/review.md", "`pal-harness contrast '<foreground>' '<background>'`", "An estimate is not evidence")

	// 6-8. The plan review: contract and appendix, trust handoffs, runnable steps.
	for _, p := range []string{"agents/review-plan.md", "skills/phase/references/plan.md"} {
		has(p, "## Contract", "Appendix", "who may receive it", "verifies the recipient")
	}
	has("agents/review-plan.md", "**Trust handoffs:**", "a major finding", "**Runnable test steps:**",
		"airplane mode or Wi-Fi off drops wireless adb")
	has("skills/phase/references/spec.md", "Check each step against where the owner will test",
		"fake file store", "airplane mode or Wi-Fi off drops wireless adb", "moved to the automated tests")

	// 9. The red run comes first and is checked. 1.10.0 checks it by name before the
	// review, and a RED recovered by a mutation run is no longer a fix round.
	has("skills/phase/references/subagents.md", "TDD is required for the task", "**The red run, by name.**",
		"A name with no RED line goes back to the implementer")
	has("skills/phase/references/review.md", "starts with a test that reproduces the bug, run red")
	has("skills/quick-fix/SKILL.md", "run it red")

	// 10. Lint in every task, through the repo's own scripts.
	has("practices/workflow.md", "never a bare `npx prettier` or `npx eslint`", "Lint also runs in each task")
	has("practices/react_native.md", "never a bare\n  `npx prettier`")
	has("skills/phase/references/build.md", "the repo's lint among them", "until lint is clean")
	has("templates/plan.md", "the repo's lint script among them")

	// 11. Reviewers write their own reports.
	for _, a := range []string{"code", "contract", "errors", "plan", "security", "tests", "ui"} {
		p := "agents/review-" + a + ".md"
		has(p, ", Write\n", "it is the only file you ever write or change", "the report's path")
		lacks(p, "You have no write tool")
	}
	has("skills/phase/references/review.md", "Each reviewer writes its own report", "the report paths you handed out")
	lacks("skills/phase/references/review.md", "The reviewers are read-only: save each returned report verbatim")

	// 12. The paired speed check.
	has("practices/testing.md", "**The paired speed check:**", "at least 5\n  pairs", "context only")
	has("skills/phase/references/review.md", "paired speed check")
	has("agents/review-tests.md", "the paired speed check", "fewer than 5 pairs")
	has("templates/test-summary.md", "base commit", "pairs, old and new alternating")
	lacks("practices/testing.md", "than the previous phase's report", "since the last report")

	// 13. Reports on Windows.
	has("practices/testing.md", "**The report command starts with a preflight**", "`GOTOOLCHAIN=local`",
		"`cygpath -u`", "Two Jest\n  processes never run at once", "`--no-cache`")

	// 14. The pre-flight before the owner's test.
	has("skills/phase/references/staging-test.md", "## 3. Pre-flight", "`npx expo start --clear`",
		"`adb reverse`", "pairing code\n   and port up front", "under 2 GB free", "## 7. When every step is answered")
	has("skills/phase/SKILL.md", "(`references/staging-test.md` section 4)")

	// 15. A behaviour-changing fix updates the test steps.
	has("skills/phase/references/review.md", "re-reads the affected features' test scripts")
	has("skills/phase/references/staging-test.md", "re-reads the affected test scripts")
}

// pal-harness 1.5.1: Pal Center's phase 010 and 011 notes (1.5.1 design, changes 1-10).
// Phrases are matched with runs of whitespace collapsed, so a line wrap does not break them.
func TestHarness151Rules(t *testing.T) {
	flat := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	text := func(p string) string {
		t.Helper()
		b, err := harness.Content.ReadFile("content/" + p)
		if err != nil {
			t.Fatal(err)
		}
		return flat(string(b))
	}
	has := func(p string, subs ...string) {
		t.Helper()
		s := text(p)
		for _, sub := range subs {
			if !strings.Contains(s, flat(sub)) {
				t.Errorf("%s lacks %q", p, sub)
			}
		}
	}
	lacks := func(p string, subs ...string) {
		t.Helper()
		s := text(p)
		for _, sub := range subs {
			if strings.Contains(s, flat(sub)) {
				t.Errorf("%s still contains %q", p, sub)
			}
		}
	}

	// 1. Windows security tests compare SIDs and rights, with explicit preconditions.
	has("practices/testing.md", "## Windows security tests", "the trustee's SID", "the access mask",
		"Never compare a security descriptor's `String()`", "asserted before the step under test",
		"`t.Skip(", "The skip is listed in `summary.md`")

	// 2. CI is watched in the foreground.
	// The bullet is **Waiting on CI and merging** since 1.7.0.
	has("practices/devops_cicd.md", "**Waiting on CI and merging:**", "`gh pr checks <n> -R <owner/repo> --watch --interval 30`",
		"540000 ms", "Never watch CI with `run_in_background`, Monitor or a background loop",
		"`gh run watch <id> -R <owner/repo> --interval 30`")
	for _, p := range []string{"skills/phase/references/build.md", "skills/phase/references/review.md",
		"skills/phase/references/signoff.md", "skills/pm/SKILL.md"} {
		has(p, "**Waiting on CI and merging**")
		lacks(p, "--watch`")
	}

	// 3. The plan reviewer starts from earlier majors.
	has("agents/review-plan.md", "**Earlier majors first:**", "`specs/*/reviews/pal-review-plan-*.md`",
		"`specs/*/reviews/owner-*.md`", "the last 5 phases", "`harness list`", "## Earlier majors",
		"a child process's environment copied from the owner's", "at its original severity")
	has("skills/phase/references/plan.md", "earlier majors")

	// 4. Windows-security tests run as the runner's account before the PR.
	has("skills/phase/references/plan.md", "**touches Windows security**", "session-0 run")
	has("skills/phase/references/build.md", "**Session-0 run.**", "`Session-0 tests: <command>`",
		"`specs/NNN-slug/reviews/session0-YYYY-MM-DD-HHmm.md`", "`gh workflow run ci.yml -R <owner/repo> --ref <branch>`",
		"session-0 run: not available (<reason>)")
	has("skills/quick-fix/SKILL.md", "session-0 run")
	has("agents/review-plan.md", "**Session-0 run:**")
	has("practices/devops_cicd.md", "A self-hosted runner costs no minutes", "`workflow_dispatch`")
	has("practices/testing.md", "Session-0 run")

	// 5. Specs that cross accounts get a Trust boundaries section.
	has("templates/spec.md", "## Trust boundaries", "What it does not stop", "Delete this section when")
	has("skills/phase/references/spec.md", "**Trust boundaries:**", "runs as another account or elevated",
		"what it does not stop")
	has("agents/review-plan.md", "**Trust boundaries:**")
	has("agents/review-security.md", "Trust boundaries")

	// 6. A short path for a mid-build owner request.
	has("skills/phase/references/build.md", "**An owner request during the build.**", "mid-build request:",
		"**Added during build**", "There is no `pal-review-plan` re-run", "as `todo`")

	// 7. A Defender block on a Pal Center CLI.
	has("skills/phase/SKILL.md", "the file contains a virus or potentially unwanted software",
		"`Add-MpPreference -ExclusionPath \"<the exact .exe path>\"`", "never a folder or a process")

	// 8. Local Go tests with less memory.
	has("practices/testing.md", "`GOFLAGS=-p=1 GOMEMLIMIT=2GiB make test`", "CI never sets them")
	has("skills/phase/references/subagents.md", "`GOFLAGS=-p=1 GOMEMLIMIT=2GiB`")

	// 9. Full checks after every fix round.
	for _, p := range []string{"skills/phase/references/review.md", "skills/phase/references/staging-test.md",
		"skills/quick-fix/SKILL.md"} {
		has(p, "full lint, typecheck and test commands")
	}
	has("skills/phase/references/review.md", "A single-file or single-package run does not count")
	has("skills/phase/references/build.md", "repo-wide lint and typecheck")

	// 10. No absolute security wording without its enforcement.
	has("skills/phase/references/spec.md", "names what enforces it")
	has("agents/review-plan.md", "**Absolute security wording:**", "major when nothing enforces it")
	has("agents/review-security.md", "what enforces it")
}

func TestHarness160Rules(t *testing.T) {
	flat := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	text := func(p string) string {
		t.Helper()
		b, err := harness.Content.ReadFile("content/" + p)
		if err != nil {
			t.Fatal(err)
		}
		return flat(string(b))
	}
	has := func(p string, subs ...string) {
		t.Helper()
		s := text(p)
		for _, sub := range subs {
			if !strings.Contains(s, flat(sub)) {
				t.Errorf("%s lacks %q", p, sub)
			}
		}
	}

	// 1. A screenshot file for UI phases.
	has("templates/screens.spec.ts", "SCREENS_DIR", "const pages", "prefers-color-scheme", "setTheme",
		"fullPage: true", "'light', 'dark'")
	has("practices/testing.md", "**Screenshots:**", "`.pal-harness/templates/screens.spec.ts`")
	has("skills/phase/references/review.md", "**Screenshots.**",
		"`SCREENS_DIR=<set>/specs/NNN-slug/screens npx playwright test <e2e folder>/screens.spec.ts`")
	has("templates/signoff-pr.md", "## Screens", "?raw=true")
	has("skills/phase/references/signoff.md", "**Screens:**")
	has("agents/review-ui.md", "`specs/NNN-slug/screens/`")

	// 2. "Already exists" names its source.
	has("skills/phase/references/spec.md", "**Data sources:**", "the endpoint and field that serves it")
	has("templates/spec.md", "## Data sources", "| Figure | Endpoint and field | Checked in |")
	has("agents/review-plan.md", "**Data sources:**")

	// 3. Gate dry-runs before the plan review.
	has("skills/phase/references/plan.md", "**Gate dry-runs**", "planted bad sample", "a false hit")
	has("templates/plan.md", "## Gate dry-runs")
	has("agents/review-plan.md", "**Gate dry-runs:**", "repeat each grep")

	// 4. RED before GREEN, enforced by the task reviewer.
	has("skills/phase/references/subagents.md", "**The task reviewer's checks.**",
		"reject the task when the report lacks a RED run for any new test, or the RED came after the code",
		"for each new test, the RED output")
	has("skills/quick-fix/SKILL.md", "RED then GREEN")

	// 5. Two checks for UI tasks.
	for _, p := range []string{"skills/phase/references/subagents.md", "agents/review-ui.md"} {
		has(p, "**Warning colour only where the user must act:**", "**Window edges tested:**")
	}

	// 6. A restyle keeps what the screen did.
	has("skills/phase/references/plan.md", "**Existing behaviour**", "passing on the old code")
	has("templates/plan.md", "**Existing behaviour:**")
	has("skills/phase/references/subagents.md", "every item in its **Existing behaviour** list")
	has("agents/review-plan.md", "**Existing behaviour:**")

	// 7. Deferred minors to doc/later.md.
	has("skills/phase/references/build.md", "**Deferred minors.**", "`<set>/.superpowers/sdd/<plan>/progress.md`",
		"(source: task review, Task K, phase NNN)")
	has("skills/phase/references/review.md", "the ledger")
	has("agents/review-code.md", "parked finding")

	// 8. Where to turn auto review on.
	for _, p := range []string{"skills/phase/references/review.md", "skills/phase/references/signoff.md",
		"skills/quick-fix/SKILL.md"} {
		has(p, "turn it on in Pal Center at Projects → <project> → Reviews")
	}

	// 9. Metro in fix rounds, and the adb helper.
	has("practices/react_native.md", "every fix round", "`doc/devices.yaml`", "`pal-harness adb`",
		"role: second-user", "no pairing codes")
	has("skills/phase/references/staging-test.md", "`pal-harness adb`")

	// 10. Free memory before heavy runs.
	has("practices/devops_cicd.md", "**Free memory before heavy runs:**", "`pal-harness mem`",
		"`pal-harness mem --wait 9m`", "low memory: <free> free before <run>")
	for _, p := range []string{"skills/phase/references/build.md", "skills/phase/references/review.md",
		"skills/phase/references/staging-test.md", "skills/quick-fix/SKILL.md"} {
		has(p, "**Free memory before heavy runs**")
	}
}

func TestHarness170Rules(t *testing.T) {
	flat := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	text := func(p string) string {
		t.Helper()
		b, err := harness.Content.ReadFile("content/" + p)
		if err != nil {
			t.Fatal(err)
		}
		return flat(string(b))
	}
	has := func(p string, subs ...string) {
		t.Helper()
		s := text(p)
		for _, sub := range subs {
			if !strings.Contains(s, flat(sub)) {
				t.Errorf("%s lacks %q", p, sub)
			}
		}
	}
	lacks := func(p string, subs ...string) {
		t.Helper()
		s := text(p)
		for _, sub := range subs {
			if strings.Contains(s, flat(sub)) {
				t.Errorf("%s still has %q", p, sub)
			}
		}
	}

	// 1. The CI gate.
	has("practices/devops_cicd.md", "**The CI gate:**", "`pal-harness fingerprint`", "`ci-gate.yml`",
		"`ci-mark.yml`", "`refs/ci-passed/<job>/<fingerprint>`", "`.pal-harness/templates/ci.yml`",
		"`cancel-in-progress: true`", "a job whose fingerprint already passed (the CI gate)",
		"`specs/**`")
	lacks("practices/devops_cicd.md", "promotion whose tree hash already passed")
	has("practices/testing.md", "fingerprint already passed (the CI gate")

	// 2. Waiting on CI and merging.
	has("practices/devops_cicd.md", "**Waiting on CI and merging:**",
		"`gh pr checks <n> -R <owner/repo> --watch --interval 30`", "without its own exit code",
		"`pal-harness mem --wait 9m`", "never an owner stop", "no `pal-work hold`", "with no pipe",
		"`8` still running", "`green`, `red`, `running` or `none`", "never `pending`")
	for _, p := range []string{"skills/phase/references/build.md", "skills/phase/references/review.md",
		"skills/phase/references/signoff.md", "skills/phase/references/ship.md",
		"skills/phase/references/staging-test.md", "skills/quick-fix/SKILL.md", "skills/pm/SKILL.md"} {
		has(p, "**Waiting on CI and merging**")
	}
	for _, p := range []string{"skills/phase/references/build.md", "skills/quick-fix/SKILL.md"} {
		has(p, "`green`, `red`, `running` or `none`")
	}
	err := fs.WalkDir(harness.Content, "content", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, _ := harness.Content.ReadFile(p)
		if strings.Contains(string(b), "Watching CI") {
			t.Errorf("%s still points to **Watching CI**", p)
		}
		if strings.Contains(strings.ReplaceAll(string(b), "--keeptree=false", ""), "keeptree") {
			t.Errorf("%s still uses mockery --keeptree", p)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	// 4. Go mocks: the setup that works.
	has("practices/go_api.md", "`go run github.com/vektra/mockery/v2@v2.53.7 --all --output mocks`",
		"interface names are unique across the module", "`<module>/mocks`")
	lacks("practices/go_api.md", "internal/mocks")
	has("practices/testing.md", "`mockery --all --output mocks`")
	lacks("practices/testing.md", "internal/mocks")

	// 5. Generated code drift.
	has("practices/devops_cicd.md", "| Generated code |", "`make wire` then `git diff --exit-code`")
	has("practices/go_api.md", "CI runs `make wire` and fails on a diff")

	// 6. Deletes and locks in the plan.
	has("templates/plan.md", "## Deletes and locks", "read-only check")
	has("skills/phase/references/plan.md", "**Deletes and locks**", "read-only check")
	has("agents/review-plan.md", "**Deletes and locks:**",
		"a delete or cleanup helper with no read-only check that the target is its own",
		"a callback fired while a lock is held")
}

// pal-harness 1.8.0: the 61 open harness notes (1.8.0 design, Parts A-D).
func TestHarness180Rules(t *testing.T) {
	flat := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	text := func(p string) string {
		t.Helper()
		b, err := harness.Content.ReadFile("content/" + p)
		if err != nil {
			t.Fatal(err)
		}
		return flat(string(b))
	}
	has := func(p string, subs ...string) {
		t.Helper()
		s := text(p)
		for _, sub := range subs {
			if !strings.Contains(s, flat(sub)) {
				t.Errorf("%s lacks %q", p, sub)
			}
		}
	}

	// A1. Company mode and the veto window.
	has("skills/phase/references/company-mode.md", "`pal-work mode --project <key>`",
		"`pal-work wait-decision --phase NNN`", "Bash timeout of 600000 ms", "exit 3",
		"`approved` or `defaulted`", "`changed: <text>`", "`vetoed` or `none`",
		"`pal-work hold --phase NNN --reason", "money, a password or key, or anything public",
		"(used by default)", "The sign-off PR and the staging test are always the owner's",
		"runs `wait-decision` first")
	has("skills/phase/SKILL.md", "`references/company-mode.md`")
	has("skills/quick-fix/SKILL.md", "`pal-work mode --project <key>`")
	has("skills/pm/SKILL.md", "`.pal-harness/skills/phase/references/company-mode.md`",
		"in the same write as the move")

	// A2. Chores and pickup.
	has("skills/pm/references/chores.md", "`Chores (Active)`", "`Every: day`", "`When: before phase`",
		"`When: after phase`", "`Last run: YYYY-MM-DD`", "`Action: harness notes`",
		"only after the owner's yes", "never edits the board's columns")
	has("skills/pm/SKILL.md", "`.pal-harness/skills/pm/references/chores.md`", "**Chores.**",
		"the rung and the reason", "Needs Approved to run")

	// A3. The QA pass.
	has("skills/phase/references/qa.md", "`harness.qa_command`", "`specs/NNN-slug/qa/`", "`summary.md`",
		"`screens/`", "`qa: running`", "`qa: passed`", "`qa: failed`", "`kind: findings`",
		"Under `no-owner-test`")
	has("skills/phase/references/signoff.md", "`harness.qa_command`", "`references/qa.md`")
	has("skills/phase/references/staging-test.md", "QA summary")
	has("practices/ssot_standard.md", "`harness.qa_command`", "`qa:`")
	has("templates/phase-state.yaml", "qa: none")

	// A4. The UAT queue.
	has("skills/phase/SKILL.md", "| `uat-queue` |")
	has("skills/phase/references/staging-test.md", "Under `uat-queue`", "20 minutes", "parked",
		"`--state waiting`", "every queued phase")
	has("skills/phase/references/signoff.md", "Under `uat-queue`", "up to 3")
	has("skills/phase/references/ship.md", "Under `uat-queue`", "the oldest", "already holds",
		"Steps that publish")
	has("skills/pm/SKILL.md", "Under `uat-queue`")
	has("practices/ssot_standard.md", "`uat-queue`")

	// B1. No push while CI runs; the watch under timeout.
	has("practices/devops_cicd.md", "**Hold pushes while CI runs.**", "in one push",
		"`timeout 520 gh pr checks <n> -R <owner/repo> --watch --interval 30`", "Exit 124",
		"`timeout 520 gh run watch <id> -R <owner/repo> --interval 30`")
	has("skills/phase/SKILL.md", "while a PR's CI runs")

	// B2. Memory before lint, mocks and tests; smaller retries.
	has("practices/devops_cicd.md", "`make lint`, `make mock`", "never `run_in_background`",
		"run again, never pushed over", "one package group at a time", "`GOFLAGS=-p=1`")
	has("practices/go_api.md", "`mockery --name <Interface>`", "the full `make mock` once before the PR")
	has("practices/testing.md", "`--maxWorkers=2`", "one CI-scaled constant")

	// B3. Subagents.
	has("skills/phase/references/subagents.md", "TaskStop", "the second time",
		"quotes that message's first line", "never wait on their own background work",
		"a timeout as a failure", "**Known findings**", "no lock held across a network call",
		"a retry re-reads its rule and its target", "a visible state", "`openapi` required fields",
		"owner-facing wording", "Language-server diagnostics")
	has("skills/phase/references/build.md", "`references/subagents.md`")
	has("skills/phase/references/review.md", "language-server diagnostics")

	// B4. Session habits.
	has("practices/workflow.md", "## Session habits", "`git -C <path> symbolic-ref -q HEAD`",
		"`origin/<branch>`", "auto-mode check", "`--body-file`", "`npm ci`")

	// C1. Plan review.
	has("agents/review-plan.md", "A round with only minor findings ends the review",
		"minors applied, no re-review", "**File lists:**", "link and junction", "app version",
		"resolved versions")
	has("skills/phase/references/plan.md", "minors applied, no re-review", "link and junction test cases",
		"bumps the app version", "resolved versions")
	has("templates/plan.md", "link and junction", "app version", "resolved versions")
	has("practices/react_native.md", "bumps the app version", "`./gradlew :app:dependencies`")

	// C2. The spec.
	has("skills/phase/references/spec.md", "becomes its own card", "running list of the owner's rulings",
		"once per batch", "`unverified: <reason>`", "**Store identity.**", "plain English")
	has("templates/spec.md", "## Rulings", "`unverified: <reason>`", "plain English")
	has("templates/plan.md", "plain English")
	has("templates/signoff-pr.md", "`unverified")
	has("practices/workflow.md", "**Plain English.**")

	// C3. Review checklists.
	has("agents/review-code.md", "chained call budget", "kill switch", "identity read before an await")
	has("agents/review-errors.md", "programming errors", "TypeError", "a later step fails")
	has("skills/phase/references/review.md", "re-checks the failure path and the retry")
	has("practices/testing.md", "copied from a real response")
	has("agents/review-tests.md", "copied from a real response")

	// C4. Tests and checks.
	has("practices/testing.md", "10 pairs", "over 2 ms", "export only what the native module exports",
		"parity test")
	has("agents/review-tests.md", "over 2 ms")
	has("practices/react_native.md", "export only what the native module exports")
	has("templates/screens.spec.ts", "inner scroll")
	has("practices/ssot_standard.md", "`check: <name>`")
	has("templates/features.yaml", "check:")
	has("practices/devops_cicd.md", "`pal-harness utf8`")

	// D1. Owner tests.
	has("skills/phase/references/staging-test.md", "two-role seed", "`docker info`", "adb server",
		"`adb shell pm clear <package>`", "stop the API only", "airplane mode")
	has("skills/phase/references/spec.md", "**Destructive or optional steps**", "their own feature",
		"two-role seed")
	has("templates/spec.md", "their own feature")
	has("practices/workflow.md", "**A split plan**", "waits for a yes")
	has("practices/react_native.md", "`adb shell pm clear <package>`", "`.claude/settings.json`",
		"debug-only reset")

	// D2. Release and devops.
	has("templates/runbook-android-release.md", "keystore", "upload key", "Play Console",
		"Add from library", "advertising ID")
	has("skills/phase/references/plan.md", "**Owner-run commands**")
	has("templates/plan.md", "## Owner-run commands")
	has("skills/phase/references/ship.md", "Owner-run commands", "dry-read")
	has("practices/devops_cicd.md", "**Vercel:**", "root folder and production branch", "a preview first",
		"**Cloud Run:**", "old revision", "**Self-hosted runners:**", "`WINDOWS_RUNNER`")
	has("templates/ci.yml", "WINDOWS_RUNNER")
	has("practices/go_api.md", "hashed or shortened client address")

	// D3. Trial measures in the retro.
	has("agents/retro.md", "**Owner stops:**", "could have been a decision under Company mode")
	has("templates/retro.md", "## Owner stops")
}

// pal-harness 1.9.0: the phase-state template leaves out optional keys whose
// default applies, so a reader on an older harness can still read a new phase
// (design B1).
func TestPhaseStateTemplateOptionalKeys(t *testing.T) {
	b, err := harness.Content.ReadFile("content/templates/phase-state.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var keys map[string]any
	if err := yaml.Unmarshal(b, &keys); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"qa", "owner_stops", "parked", "held_for"} {
		if _, ok := keys[k]; ok {
			t.Errorf("templates/phase-state.yaml writes the optional key %s", k)
		}
		if !strings.Contains(string(b), "# "+k+":") {
			t.Errorf("templates/phase-state.yaml does not name the optional key %s in a comment", k)
		}
	}
	if ns := state.NewerFields("phase-state", b, state.Version{1, 3, 0}); len(ns) != 0 {
		t.Errorf("the template uses fields a 1.3.0 reader cannot read: %v", ns)
	}
}

// pal-harness 1.9.0: the ten Pal Center notes (design 2026-11-22, changes A to I).
func TestHarness190Rules(t *testing.T) {
	flat := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	has := func(p string, subs ...string) {
		t.Helper()
		b, err := harness.Content.ReadFile("content/" + p)
		if err != nil {
			t.Fatal(err)
		}
		s := flat(string(b))
		for _, sub := range subs {
			if !strings.Contains(s, flat(sub)) {
				t.Errorf("%s lacks %q", p, sub)
			}
		}
	}

	// A. The trial measure in the phase state.
	has("skills/phase/SKILL.md", "add an `owner_stops` entry")
	has("skills/phase/references/company-mode.md", "`via:` is the `wait-decision` result")
	has("agents/retro.md", "from `owner_stops` in `phase-state.yaml`", "falls back to the log")

	// B. Pal Center and the pin agree on the phase state.
	has("skills/phase/SKILL.md", "Write an optional key (`qa`, `owner_stops`) only when it holds a non-default value",
		"**Reader check**", "`pal-harness check --reader <version>`", "`reader check: not available (<why>)`",
		"`daemon/go.mod` at tag `vX`")
	has("skills/phase/references/ship.md", "**Reader check**")

	// C. Plan size and one-round plan reviews.
	has("skills/phase/references/plan.md", "over 8 tasks", "`plan-2.md`", "`pal-review-plan-partN-YYYY-MM-DD-HHmm.md`",
		"Round 1 is the whole review")
	has("agents/review-plan.md", "Round 1 is the whole review", "raised only when it is critical", "`plan-2.md`")
	has("templates/plan.md", "`plan-2.md`")

	// D. QA warm-up.
	has("skills/phase/references/qa.md", "warm-up", "`cold start: retried`")
	has("templates/screens.spec.ts", "warm-up")

	// E. Background work and finished tasks.
	has("skills/phase/references/subagents.md", "finishes or stops every background command, Monitor and watcher",
		"A report from a task already marked done is ignored")

	// F. CI outages are re-run, not fixed.
	has("practices/devops_cicd.md", "**Outage re-run.**", "`gh run rerun <run-id> -R <owner/repo> --failed`",
		"`infra re-run: <job> (<sign>)`", "`Hash Sum mismatch`", "`Could not resolve host`", "not a fix round")
	has("skills/phase/references/build.md", "`infra re-run`")

	// G. The Linux-check recipe.
	has("skills/phase/references/linux-check.md", "`GOOS=linux golangci-lint run ./...`", "git-core PPA",
		"`mktemp -d -p /dev/shm`", "rust:1-bookworm", "`pal-harness mem --min 4GiB`", "`Linux proof: CI's Linux job`",
		".wslconfig")
	has("skills/phase/references/build.md", "`references/linux-check.md`")
	has("skills/quick-fix/SKILL.md", "`references/linux-check.md`")

	// H. Should-fix minors go into the next task.
	has("skills/phase/references/subagents.md", "**Carry-over**", "`Fix Task K review minors`")
	has("skills/phase/references/build.md", "**Carry-over**")

	// I. Every ending tested.
	endings := "start failed, owner stop, restart mid-run, idle, waiting, cancelled, timed out, crashed or killed"
	has("skills/phase/references/subagents.md", "**Every ending tested.**", endings)
	has("agents/review-tests.md", "**Every ending tested.**", endings)
}

func TestHarness1100Rules(t *testing.T) {
	flat := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	has := func(p string, subs ...string) {
		t.Helper()
		b, err := harness.Content.ReadFile("content/" + p)
		if err != nil {
			t.Fatal(err)
		}
		s := flat(string(b))
		for _, sub := range subs {
			if !strings.Contains(s, flat(sub)) {
				t.Errorf("%s lacks %q", p, sub)
			}
		}
	}

	// A. QA seeds.
	has("templates/spec.md", "**QA seeds:**")
	has("skills/phase/references/spec.md", "**QA seeds:**")
	has("skills/phase/references/plan.md", "QA seed")
	has("skills/phase/references/qa.md", "seeded state", "names the seed")
	has("agents/review-plan.md", "QA seed")

	// B. RED by test name, and guard tests.
	has("skills/phase/references/subagents.md", "by name", "before the task reviewer is dispatched",
		"**Guard tests:**", "`RED by mutation: <test>`")
	has("templates/plan.md", "**Guard tests:**")
	has("skills/phase/references/build.md", "RED by name")

	// C. Mutation check in the task review.
	has("skills/phase/references/subagents.md", "**Mutation check.**", "`git restore -- <files>`",
		"passes with `<break>`")

	// D. Deferred minors tagged at triage.
	has("skills/phase/references/subagents.md", "`Task K: minor (deferred) [carry]:", "`carry`, `final`, `later`, `issue`",
		"`pal-harness minors <ledger> --task K --tag carry`")
	has("skills/phase/references/build.md", "`pal-harness minors <ledger>`")
	has("agents/review-code.md", "`pal-harness minors`")

	// E. Plan review looks up every command and path.
	has("agents/review-plan.md", "**Commands and paths:**")
	has("skills/phase/references/plan.md", "Look up every command and path")

	// F. A fix stays inside its finding.
	has("skills/phase/references/review.md", "only as far as its finding says", "**New question**",
		"`Why: a fix needs an owner-facing change`")
	has("skills/phase/references/subagents.md", "only as far as its finding says")

	// G. Merge check before CI.
	has("skills/phase/references/review.md", "`pal-harness merge-check`")
	has("skills/phase/references/build.md", "`pal-harness merge-check`")
	has("skills/quick-fix/SKILL.md", "`pal-harness merge-check`")

	// H. Checks for other operating systems.
	has("templates/plan.md", "`GOOS=darwin go vet ./...`")
	has("skills/phase/references/plan.md", "`GOOS=linux go vet ./...`", "`cargo clippy --target")
	has("skills/phase/references/linux-check.md", "`cargo clippy --target x86_64-unknown-linux-gnu",
		"`macOS proof: CI's macOS job`")
	has("agents/review-plan.md", "**Other operating systems:**")

	// I. Done work drops out before a fix pack.
	has("skills/pm/SKILL.md", "--state merged --search", "--state closed --search", "Done in <link>")
	has("skills/phase/references/spec.md", "already done")
}

// TestHarness1110Rules pins the 1.11.0 rules (doc/specs/2026-11-24-harness-1.11.0-design.md).
func TestHarness1110Rules(t *testing.T) {
	flat := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	has := func(p string, subs ...string) {
		t.Helper()
		b, err := harness.Content.ReadFile("content/" + p)
		if err != nil {
			t.Fatal(err)
		}
		s := flat(string(b))
		for _, sub := range subs {
			if !strings.Contains(s, flat(sub)) {
				t.Errorf("%s lacks %q", p, sub)
			}
		}
	}

	// A. Held store releases under Company mode.
	has("skills/phase/references/ship.md", "## 8. Held store releases", "`doc/releases/held.md`",
		"`Release reason: (a) all approved work is finished`", "`Release reason: (b) you asked`",
		"newest held build", "store release held (N held)")
	has("skills/phase/references/company-mode.md", "`doc/releases/held.md`", "held store release")
	has("skills/pm/SKILL.md", "`doc/releases/held.md`", "Release reason")
	has("templates/runbook-android-release.md", "held")
	has("templates/held-releases.md", "| Phase | Version | Build | Needs | Notes |")

	// B. A chore card that switches itself off.
	has("skills/pm/references/chores.md", "`After run: off`", "When the owner asks")
	has("skills/pm/SKILL.md", "`After run: off`")

	// C. Device-reset commands allowed once.
	has("practices/react_native.md", "`adb -s <serial> shell pm clear <package>`",
		"`adb -s <serial> shell am force-stop <package>`", "asks once")
	has("skills/phase/references/staging-test.md", "`adb -s <serial> shell pm clear <package>`")

	// D. Apps that block screen capture.
	has("practices/react_native.md", "**Screen-capture protection.**", "uiautomator dump", "test PIN",
		"`screen text: uiautomator`")

	// E. Handovers give each value's format; Terraform's handover is complete.
	has("templates/plan.md", "`user:<email>`", "`gcloud auth application-default login`", "`terraform init")
	has("skills/phase/references/plan.md", "exact format")
	has("skills/phase/references/ship.md", "exact format")
	has("practices/devops_cicd.md", "`--project <id>`", "`gcloud auth application-default login`")

	// F. Test summaries cite their sources.
	has("templates/test-summary.md", "[unit_test.html]")
	has("skills/phase/references/review.md", "against its source")
	has("agents/review-tests.md", "no source")

	// G. Jest exit 0xC0000142 on Windows.
	has("practices/devops_cicd.md", "`0xC0000142`", "only the failed suites",
		"`process-start failure: re-ran N suites`")
	has("practices/testing.md", "`0xC0000142`")

	// H. pal-harness cpu before the paired speed check.
	has("practices/testing.md", "`pal-harness cpu --wait 9m`", "`CPU busy: N%`")
	has("templates/test-summary.md", "CPU busy")
	has("agents/review-tests.md", "`CPU busy: N%`")

	// I. A subagent told to stand down.
	has("skills/phase/references/subagents.md", "**Stand down.**", "Send no report, handback or message",
		"takes the work over", "never dispatches a fresh agent")
}

// TestHarness1111Rules pins the 1.11.1 rules (doc/specs/2026-11-24-harness-1.11.1-design.md).
func TestHarness1111Rules(t *testing.T) {
	flat := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	has := func(p string, subs ...string) {
		t.Helper()
		b, err := harness.Content.ReadFile("content/" + p)
		if err != nil {
			t.Fatal(err)
		}
		s := flat(string(b))
		for _, sub := range subs {
			if !strings.Contains(s, flat(sub)) {
				t.Errorf("%s lacks %q", p, sub)
			}
		}
	}

	// A. An unknown mode, said once.
	has("skills/phase/references/company-mode.md", "Exit 4", "once more",
		"`mode: unknown (exit 4: <its message>); every stop waits for the owner`",
		"first owner-stop message", "Later stops do not repeat it")

	// B. The findings page: each option's blast radius.
	has("templates/owner-stop.md", "## Options", "Does:", "Also stops or hides:", "nothing else",
		"Cost:", "unknown: <what was not checked>")
	has("skills/phase/SKILL.md", "templates/owner-stop.md`")
	has("skills/phase/references/review.md", "templates/owner-stop.md`")

	// C. Codex: wording is minor at most.
	has("skills/phase/references/spec.md", "wording-only", "rated minor")

	// D. The task reviewer traces each documented status code.
	has("skills/phase/references/subagents.md", "**Every documented status code.**",
		"the line that returns it and a test that reaches it")

	// E. Red evidence by name, in the plan.
	has("templates/plan.md", "RED evidence: the failing test names", "never a count")
	has("skills/phase/references/plan.md", "never a count")

	// F. Pixel values rendered in the task.
	has("templates/plan.md", "**Render check:**", "`specs/NNN-slug/screens/task-K-<name>.png`")
	has("skills/phase/references/plan.md", "**Render check:**")
	has("skills/phase/references/subagents.md", "**Render check:**")

	// G. Saves are per item.
	has("templates/plan.md", "saves per item")
	has("skills/phase/references/subagents.md", "**Saves per item.**",
		"never overwrites another item's value")

	// H. Subagents run only their own Go packages.
	has("skills/phase/references/subagents.md", "only the Go packages its task changed",
		"never runs `./...` or `make test`", "in package groups")
	has("practices/testing.md", "only the Go packages its task changed")

	// I. One mock with all: true.
	has("practices/go_api.md", "--name <Interface> --all=false --dir <its package folder> --output mocks",
		"`Specify --name or --all, but not both`")
	has("practices/devops_cicd.md", "`--all=false`")

	// J. Reviewer agent types missing.
	has("skills/phase/references/subagents.md", "## 5. Agent types missing",
		"Follow `<set>/.pal-harness/agents/<file>.md` exactly",
		"`agent fallback: general-purpose for <names> (<why>)`")
	has("skills/phase/references/review.md", "`subagents.md` section 5")
}

// TestHarness1120Rules pins the 1.12.0 rules (design doc/specs/2026-11-24-harness-1.12.0-design.md).
func TestHarness1120Rules(t *testing.T) {
	flat := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	has := func(p string, subs ...string) {
		t.Helper()
		b, err := harness.Content.ReadFile("content/" + p)
		if err != nil {
			t.Fatal(err)
		}
		s := flat(string(b))
		for _, sub := range subs {
			if !strings.Contains(s, flat(sub)) {
				t.Errorf("%s lacks %q", p, sub)
			}
		}
	}

	// A. The owner's decisions reach Codex's code review.
	has("skills/phase/references/review.md", "### Settled by the owner", "`Decision N: <question> → <answer>`",
		"`Codex <id>: settled by decision N`", "--kind code` and `uiux`")
	has("skills/quick-fix/SKILL.md", "### Settled by the owner")

	// B. QA checks run inside the task.
	has("skills/phase/references/build.md", "`QA checks: <command>`")
	has("skills/phase/references/subagents.md", "**QA checks.**", "`QA checks: <command>`")
	has("skills/phase/references/plan.md", "`QA checks: <command>`", "Calls I made")
	has("templates/plan.md", "QA checks")

	// C. Pickup takes accepted feedback.
	has("skills/pm/SKILL.md", "**Accepted feedback.**", "`Accepted` column", "`Needs info`",
		"one comment saying why, in one line", "6. Nothing qualifies")

	// D. Expected vs got.
	has("templates/retro.md", "expected:", "## Expected vs got", "partly met")
	has("agents/retro.md", "**Expected vs got:**", "`summary 3`", "`F-NNN step N`", "`F-NNN expect N`",
		"`met`, `partly` or `missed`", "why: no evidence")

	// E. Long Go runs stay in the foreground.
	has("practices/testing.md", "`timeout 580 <command>`", "Exit 124", "**Groups sized by last time.**",
		"over 6 minutes")
	has("skills/phase/references/subagents.md", "timeout 580")

	// F. wire.go edits need make wire.
	has("practices/go_api.md", "`wireinject`", "the old graph")

	// G. A rule that follows another lists every case.
	has("templates/spec.md", "`cases: N of N`", "`not covered: <why>`")
	has("skills/phase/references/spec.md", "`cases: N of N`")

	// H. The single-runner CI queue.
	has("practices/devops_cicd.md", "**One runner, one queue.**", "`CI queue: N runs ahead (about 20 min each)`",
		"one push per round", "not stuck")

	// I. pal-harness serve for evidence pages.
	has("skills/phase/references/qa.md", "pal-harness serve <folder>", "`file:`", "run_in_background")
	has("practices/testing.md", "pal-harness serve")
}

// TestHarness1121Rules pins the 1.12.1 rules (design doc/specs/2026-11-25-harness-1.12.1-design.md).
func TestHarness1121Rules(t *testing.T) {
	flat := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	has := func(p string, subs ...string) {
		t.Helper()
		b, err := harness.Content.ReadFile("content/" + p)
		if err != nil {
			t.Fatal(err)
		}
		s := flat(string(b))
		for _, sub := range subs {
			if !strings.Contains(s, flat(sub)) {
				t.Errorf("%s lacks %q", p, sub)
			}
		}
	}

	// A. Seed-file evidence for "first message" steps.
	has("skills/phase/references/qa.md", "**First message steps.**", "`evidence: seed file <path>`",
		"untrusted", "stays in the owner's staging test")
	has("templates/spec.md", "seed file")

	// B. One report shape for implementers.
	has("templates/implementer-report.md", "**Gate 1 — test first**", "**Gate 2 — green and lint**",
		"**Gate 3 — full test run**", "`Full test run: <command>, foreground, exit <N>`",
		"`Add failing test for <behaviour>`", "`End of report.`", "At most 60 lines")
	has("skills/phase/references/subagents.md", "templates/implementer-report.md`", "`git log --name-only",
		"`Task K: tests <command>, foreground, exit N`", "repeats a section")

	// C. Values from data.
	has("agents/review-plan.md", "21. **Values from data:**", "11. text a task builds from data")
	has("templates/plan.md", "**Values from data:**")
	has("skills/phase/references/plan.md", "**Values from data:**")

	// D. The automation summary in /pm.
	has("skills/pm/SKILL.md", "`pal-work automation --project <key>`", "0.27.0", "as they are",
		"`Automation: could not read (exit 4: <its message>)`")

	// E. Two runners for Windows jobs.
	has("practices/devops_cicd.md", "`pal-pc-2`", "registration-token",
		"`CI queue: N runs ahead, R runners (about M min)`")

	// F. Codex severities with precondition and likelihood.
	has("practices/workflow.md", "`precondition:`", "`likelihood:`", "sub-second", "command-only tool")
	has("skills/phase/references/review.md", "`precondition:`", "`likelihood:`")
}

// TestHarness1130Rules pins the 1.13.0 rules (design doc/specs/2026-12-02-harness-1.13.0-design.md).
func TestHarness1130Rules(t *testing.T) {
	flat := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	has := func(p string, subs ...string) {
		t.Helper()
		b, err := harness.Content.ReadFile("content/" + p)
		if err != nil {
			t.Fatal(err)
		}
		s := flat(string(b))
		for _, sub := range subs {
			if !strings.Contains(s, flat(sub)) {
				t.Errorf("%s lacks %q", p, sub)
			}
		}
	}

	// A. Ultracode by default.
	has("skills/phase/references/workflows.md", "# Ultracode", "`no-ultracode`", "`gates.plan_approved`",
		"never a quick fix", "drives the phones", "waits for the owner", "`Workflow: Tasks",
		"in session:", "3 rounds", "Gate 1", "`Task K: tests", "`pal-review`", "size guideline")
	has("skills/phase/SKILL.md", "| `no-ultracode` |", "references/workflows.md")
	has("skills/phase/references/build.md", "references/workflows.md")
	has("skills/phase/references/review.md", "references/workflows.md")
	has("practices/ssot_standard.md", "`no-ultracode`")

	// B. Windows settings inside the report command.
	has("practices/testing.md", "TESTCONTAINERS_RYUK_DISABLED=true", "GOTOOLCHAIN=local", "toolchain",
		"`report settings: on the command line (script lacks them)`")
	has("skills/phase/references/review.md", "TESTCONTAINERS_RYUK_DISABLED")

	// C. A parked phase keeps its test setup.
	has("skills/phase/references/staging-test.md", "`Rebuild: <one command>`", "2 GB",
		"newest `origin/staging`")

	// D. Emulator screenshots before sign-off.
	has("skills/phase/references/review.md", "exec-out screencap -p")
	has("practices/react_native.md", "exec-out screencap -p", "light and dark")

	// E. Size targets for visual assets.
	has("templates/spec.md", "size target")
	has("templates/plan.md", "pal-harness bounds")

	// F. The owner's prototype as the build target.
	has("templates/spec.md", "**Prototype:**", "build target: match the look")
	has("templates/plan.md", "compare task")
	has("skills/phase/references/spec.md", "**Prototype:**")
	has("skills/phase/references/plan.md", "compare task")
	has("agents/review-plan.md", "22. **Prototype")
	has("agents/review-ui.md", "prototype")

	// G. A fix now restores waiting_on_owner.
	has("skills/phase/references/staging-test.md", "original `since`",
		"`{kind: staging-test, since: <original since>")

	// H. A parked test answered in the session.
	has("skills/phase/references/staging-test.md", "`UAT answered in session: N pass, M fail`",
		"a note only on a failed step")

	// I. Compare before any branch delete.
	has("skills/phase/references/ship.md", "git cherry origin/dev", "`git branch -d`")
	has("skills/pm/SKILL.md", "git cherry")
	has("practices/workflow.md", "`git cherry origin/dev <branch>`", "never `-D`")

	// J. Non-ASCII ranges from code points.
	has("practices/devops_cicd.md", "code points", "String.fromCodePoint", "non-ASCII range")
}

// pal-harness 1.14.0: ai-workshop#116 to #125 (2026-12-02-harness-1.14.0-design.md).
func TestHarness1140Rules(t *testing.T) {
	flat := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	has := func(p string, subs ...string) {
		t.Helper()
		b, err := harness.Content.ReadFile("content/" + p)
		if err != nil {
			t.Fatal(err)
		}
		s := flat(string(b))
		for _, sub := range subs {
			if !strings.Contains(s, flat(sub)) {
				t.Errorf("%s lacks %q", p, sub)
			}
		}
	}

	// A. A gap check before each Codex doc run.
	has("skills/phase/references/spec.md", "`gap check: N filled`", "**numbers:**", "**names:**",
		"**states:**", "**empty cases:**")

	// B. The phase number.
	has("skills/phase/SKILL.md", "`--number NNN`", "pre-made", "`doc/decisions.md`")
	has("skills/quick-fix/SKILL.md", "`--number`")

	// C. Every comment before drafting.
	has("skills/phase/references/spec.md", "--comments", "parent", "draft without it")

	// D. The measure command.
	has("templates/plan.md", "pal-harness measure")
	has("skills/phase/references/plan.md", "pal-harness measure")
	has("practices/testing.md", "pal-harness measure")

	// E. The plan's self-check.
	has("templates/plan.md", "## Before the review", "migration", "generated file", "test first")
	has("skills/phase/references/plan.md", "**Before the review**")
	has("agents/review-plan.md", "23. **Before the review")

	// F. The auto-promote offer.
	has("skills/phase/references/ship.md", "`auto-promote`", "15 minutes", "Turn on auto-promote?")

	// G. Outside this phase.
	has("skills/phase/references/review.md", "### Changed in this phase", "outside this phase")
	has("agents/review-code.md", "## Outside this phase")
	has("agents/review-ui.md", "## Outside this phase")
	has("templates/signoff-pr.md", "Outside this phase")

	// H. A card that needs another.
	has("skills/pm/SKILL.md", "stand alone", "Bundle line")
}

// pal-harness 1.15.0: ai-workshop#126 to #135 (2026-12-02-harness-1.15.0-design.md).
func TestHarness1150Rules(t *testing.T) {
	flat := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	has := func(p string, subs ...string) {
		t.Helper()
		b, err := harness.Content.ReadFile("content/" + p)
		if err != nil {
			t.Fatal(err)
		}
		s := flat(string(b))
		for _, sub := range subs {
			if !strings.Contains(s, flat(sub)) {
				t.Errorf("%s lacks %q", p, sub)
			}
		}
	}

	// A. The paired speed check: the median of the pair ratios, outliers named, a flagged call re-run alone.
	has("practices/testing.md", "median of the pair ratios", "outlier", "re-run alone", "never a whole second sitting")
	has("skills/phase/references/review.md", "median of the pair ratios")
	has("agents/review-tests.md", "median of the pair ratios")
	has("templates/signoff-pr.md", "median pair ratio")

	// B. First-run permissions.
	has("practices/react_native.md", "## First-run permissions", "asked flag", "`canAskAgain`",
		"allowed from Settings", "blocked from Settings")
	has("templates/spec.md", "allowed from Settings", "blocked from Settings")

	// C. Owner handovers for cloud set-ups.
	has("templates/plan.md", "**Console prerequisites**", "branch --show-current", "Git Bash")
	has("skills/phase/references/plan.md", "Console prerequisites", "Git Bash")
	has("practices/devops_cicd.md", "Console prerequisites", "Git Bash", "branch --show-current")

	// D. Long builds as detached jobs.
	has("practices/devops_cicd.md", "**Long builds.**", "pal-harness job start", "job wait --for 9m",
		"--min 4GiB")
	has("practices/testing.md", "pal-harness job start")

	// E. Codex down: one skip for the phase.
	has("practices/workflow.md", "**Codex down.**", "`all: failed (<reason>)`", "models cache", "pal-review health")
	has("skills/phase/references/review.md", "Codex down")
	has("skills/phase/references/spec.md", "Codex down")
	has("skills/quick-fix/SKILL.md", "Codex down")

	// F. A pinned library's spec version.
	has("templates/plan.md", "**Spec version:**", "OpenAPI 3.1")

	// G. The teardown names what it leaves.
	has("skills/phase/references/ship.md", "left in place")

	// H. pal-work extend.
	has("skills/phase/SKILL.md", "pal-center#281", "lower case")

	// I. The test script after a fix wave.
	has("skills/phase/references/build.md", "`test script: N commands run, M not run (phone/owner)`", "word for word")
	has("skills/phase/references/review.md", "test-script commands")
	has("skills/phase/references/staging-test.md", "test-script commands")
}

// The retro template's expected list passes the check a filled retro must pass (design D4).
func TestRetroTemplateExpected(t *testing.T) {
	b, err := harness.Content.ReadFile("content/templates/retro.md")
	if err != nil {
		t.Fatal(err)
	}
	es, findings := state.ParseRetro(b)
	if len(findings) != 0 || len(es) != 3 {
		t.Fatalf("template: %d entries, findings %v", len(es), findings)
	}
}

// pal-harness 1.16.0: ai-workshop#136 to #145 (2026-12-02-harness-1.16.0-design.md).
func TestHarness1160Rules(t *testing.T) {
	flat := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	body := func(p string) string {
		t.Helper()
		b, err := harness.Content.ReadFile("content/" + p)
		if err != nil {
			t.Fatal(err)
		}
		return flat(string(b))
	}
	has := func(p string, subs ...string) {
		t.Helper()
		s := body(p)
		for _, sub := range subs {
			if !strings.Contains(s, flat(sub)) {
				t.Errorf("%s lacks %q", p, sub)
			}
		}
	}
	lacks := func(p string, subs ...string) {
		t.Helper()
		s := body(p)
		for _, sub := range subs {
			if strings.Contains(s, flat(sub)) {
				t.Errorf("%s still has %q", p, sub)
			}
		}
	}

	// A. Shared local state.
	has("practices/devops_cicd.md", "**One stack per folder.**", "COMPOSE_PROJECT_NAME", "`${API_PORT:-8080}`",
		"never stops the owner's stack")
	has("agents/review-code.md", "13. **Shared local state:**", "major")
	has("skills/phase/references/subagents.md", "**Shared local state**")

	// B. Screenshots without Playwright; the Node report command.
	has("practices/testing.md", "`pal-harness screens", "`doc/screens.yaml`", "`.pal-harness/templates/reports.mjs`")
	lacks("practices/testing.md", "React Native apps have no screenshot file yet")
	has("practices/react_native.md", "screens --serial")
	has("skills/phase/references/review.md", "screens --serial")
	has("templates/reports.mjs", "--out", "n/a: ")

	// C. retest only after a result.
	has("skills/phase/references/staging-test.md", "only when its `results` hold at least one entry")

	// D. Test-script steps checked against the pages.
	has("skills/phase/references/spec.md", "its address")
	has("templates/spec.md", "address")
	has("skills/phase/references/signoff.md", "`step check: N of N addresses and words match`", "measure --text")
	has("agents/review-plan.md", "address")

	// F. Every Pass/Fail press kept.
	has("skills/phase/references/staging-test.md", "one entry per press", "never replaces it")

	// G and H. Phone commands allowed; the build on the phone.
	has("practices/react_native.md", "`pal-harness adb allow --package <id>... --write`", "`loads Metro`", "`loads update <id>`")
	has("skills/phase/references/staging-test.md", "adb --package", "`build:`")

	// I. One test at the end of a Company-mode run.
	has("skills/phase/references/uat-at-end.md", "`held for the final test`", "`Approved to run` is empty",
		"one promotion", "Company mode is on", "no `[HUMAN GATE]` prefix")
	has("skills/phase/SKILL.md", "| `uat-at-end` |")
	for _, p := range []string{"skills/phase/references/signoff.md", "skills/phase/references/ship.md",
		"skills/phase/references/qa.md", "skills/phase/references/company-mode.md", "skills/pm/SKILL.md",
		"practices/ssot_standard.md", "skills/phase/references/staging-test.md"} {
		has(p, "uat-at-end")
	}
}

// pal-harness 1.17.0: ai-workshop#146 to #155 (2026-12-02-harness-1.17.0-design.md).
func TestHarness1170Rules(t *testing.T) {
	flat := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	body := func(p string) string {
		t.Helper()
		b, err := harness.Content.ReadFile("content/" + p)
		if err != nil {
			t.Fatal(err)
		}
		return flat(string(b))
	}
	has := func(p string, subs ...string) {
		t.Helper()
		s := body(p)
		for _, sub := range subs {
			if !strings.Contains(s, flat(sub)) {
				t.Errorf("%s lacks %q", p, sub)
			}
		}
	}
	lacks := func(p string, subs ...string) {
		t.Helper()
		s := body(p)
		for _, sub := range subs {
			if strings.Contains(s, flat(sub)) {
				t.Errorf("%s still has %q", p, sub)
			}
		}
	}

	// A. Link fixes proved on real links.
	has("practices/testing.md", "**Link tests.**", "the root itself a junction", "a junction inside pointing out",
		"a symlink inside pointing out", "a target that is itself a link", "a plain path", "a skipped symlink case fails the run")
	has("skills/phase/references/review.md", "**link fix**", "`scoped re-review: <reviewers>: <verdict>`")
	has("skills/phase/references/build.md", "**link fix**")
	has("agents/review-security.md", "**Link tests.**")

	// B. The QA run and low memory.
	has("practices/devops_cicd.md", "`harness.qa_command`", "`low memory: QA re-run N steps`", "`--last-failed --workers=1`")
	has("skills/phase/references/qa.md", "`low memory: QA re-run N steps`")

	// C. golangci-lint's timeout scales in CI.
	has("practices/go_api.md", "`LINT_TIMEOUT ?= $(if $(CI),15m,5m)`", "`args: --timeout=15m`", "no `run.timeout`")
	has("practices/devops_cicd.md", "`Timeout exceeded`", "`lint timeout: re-ran`")
	has("practices/testing.md", "`LINT_TIMEOUT`")

	// D. No stray background work.
	has("skills/phase/references/subagents.md", "`timeout 580 <command>`", "`stray background work stopped: Task K <id>`",
		"moved to the background")
	has("templates/implementer-report.md", "`Background work: none moved to the background`")
	lacks("templates/implementer-report.md", "Background work: nothing I started is still running.")

	// E. Whole-list saves.
	has("agents/review-plan.md", "25. **Whole-list saves:**", "keeps the row's stored settings")
	has("skills/phase/references/plan.md", "whole list")

	// F. Gates and guard tests that can fail.
	has("agents/review-plan.md", "RED-by-mutation step", "`--untracked`")
	has("skills/phase/references/plan.md", "RED-by-mutation step")
	has("templates/plan.md", "RED-by-mutation step")

	// G. Stale editor warnings.
	has("practices/workflow.md", "**Editor warnings can be stale.**", "`go vet ./...`", "`tsc --noEmit`")

	// H. The first QA screenshot waits for a landmark.
	has("skills/phase/references/qa.md", "landmark", "never a fixed delay or network idle")
	has("templates/screens.spec.ts", "ready", "toBeVisible")
	lacks("templates/screens.spec.ts", "networkidle")

	// I. The QA copy and the owner's folders.
	has("skills/phase/references/subagents.md", "**The QA copy's folders:**", "Downloads, Documents")
	has("skills/phase/references/qa.md", "Downloads, Documents")
}

// pal-harness 1.18.0: ai-workshop#156 to #165 (2026-12-02-harness-1.18.0-design.md).
func TestHarness1180Rules(t *testing.T) {
	flat := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	body := func(p string) string {
		t.Helper()
		b, err := harness.Content.ReadFile("content/" + p)
		if err != nil {
			t.Fatal(err)
		}
		return flat(string(b))
	}
	has := func(p string, subs ...string) {
		t.Helper()
		s := body(p)
		for _, sub := range subs {
			if !strings.Contains(s, flat(sub)) {
				t.Errorf("%s lacks %q", p, sub)
			}
		}
	}
	ticked := func(vals []string) string {
		out := make([]string, len(vals))
		for i, v := range vals {
			out[i] = "`" + v + "`"
		}
		return strings.Join(out, ", ")
	}

	// A. The QA summary is written by the session.
	has("skills/phase/references/qa.md", "writes no file", "`QA summary written from the agent's table`")

	// B. Three plan-review items.
	has("agents/review-plan.md", "26. **Writes that others share:**", "**Save order:**", "**Other projects:**",
		"**Shared files:**", "15. a save in several parts", "16. a feature that reads or applies data per project",
		"17. a task that writes a file other code also writes", "what is written last", "`.env`")
	has("skills/phase/references/plan.md", "what is written last", "every writer")

	// C. Size before the plan.
	has("skills/phase/references/spec.md", "`Size: about N tasks`", "over about 11 tasks")
	has("skills/phase/references/plan.md", "re-count", "over 11")
	has("agents/review-plan.md", "`Size: about N tasks`")

	// D. Screenshots for layout fixes.
	has("skills/phase/references/review.md", "**layout fix**", "narrowest supported width", "1280 px",
		"the width the finding names")
	has("skills/phase/references/subagents.md", "**layout fix**")
	has("templates/implementer-report.md", "1280 px")

	// E. Stage names listed where sessions write them, equal to pal-harness check's lists.
	has("skills/phase/SKILL.md", ticked(state.Stages), ticked(state.WaitingKinds), "not a stage",
		"never `sign-off`")

	// F. Steps the QA copy's fakes cannot produce.
	has("skills/phase/references/spec.md", "`QA: owner test only (<reason>)`")
	has("templates/spec.md", "`QA: owner test only (<reason>)`")
	has("skills/phase/references/qa.md", "`owner test only`")

	// G. A stale Loading frame.
	has("skills/phase/references/qa.md", "stale frame", "A Loading frame alone never passes or fails a step")

	// H. Fixers prove each fix.
	has("templates/implementer-report.md", "**Findings fixed**", "`no test: <why>`", "→ GREEN")
	has("skills/phase/references/review.md", "**Findings fixed**")
	has("skills/phase/references/subagents.md", "**Findings fixed**")

	// I. Memory before every QA run.
	has("practices/devops_cicd.md", "Every QA run", "Claude Code itself stops for low memory")
	has("skills/phase/references/qa.md", "`pal-harness mem --wait 9m`")
	has("skills/phase/references/subagents.md", "`pal-harness mem --wait 9m`")

	// J. The checklist before the plan review.
	has("templates/plan.md", "8. Each spec feature: its tasks.", "owner-facing name", "The QA copy's changes")
	has("skills/phase/references/plan.md", "thirteen lines") // ten in 1.18.0, thirteen since 1.19.0
	has("agents/review-plan.md", "all thirteen lines")
}

// pal-harness 1.19.0: ai-workshop#166 to #175 (2026-12-03-harness-1.19.0-design.md).
func TestHarness1190Rules(t *testing.T) {
	flat := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	has := func(p string, subs ...string) {
		t.Helper()
		b, err := harness.Content.ReadFile("content/" + p)
		if err != nil {
			t.Fatal(err)
		}
		s := flat(string(b))
		for _, sub := range subs {
			if !strings.Contains(s, flat(sub)) {
				t.Errorf("%s lacks %q", p, sub)
			}
		}
	}

	// A. Living diagrams, drawn or updated at close-out.
	has("skills/phase/references/ship.md", "`doc/diagrams/<operation>.mmd`", "`diagrams: N drawn, M updated`")
	has("practices/workflow.md", "`doc/diagrams/<operation>.mmd`")
	has("practices/product_docs.md", "## Living diagrams", "**Operation:**", "Knowledge check")
	has("skills/quick-fix/SKILL.md", "`doc/diagrams/`")
	has("templates/spec.md", "`doc/diagrams/`")

	// B. The Knowledge check chore.
	has("skills/pm/references/chores.md", "## 4. Standard chores", "**Knowledge check**", "never creates it twice",
		"except a standard chore")

	// C. Codex reviews a clean tree.
	has("practices/workflow.md", "mutation check", "`codex on snapshot <sha>`", "`codex waited for mutation checks`")
	has("skills/phase/references/review.md", "`codex on snapshot <sha>`")

	// D. QA beside other test runs.
	has("skills/phase/references/qa.md", "while an agent it dispatched is running tests", "exit 124")
	has("practices/devops_cicd.md", "while an agent it dispatched is running tests", "exit 124")
	has("skills/phase/references/subagents.md", "after its other test runs have ended")

	// E. Spec calls that refer to each other agree.
	has("skills/phase/references/spec.md", "**Calls agree.**", "`calls cross-checked: N pairs, M fixed`")
	has("templates/spec.md", "Calls agree")

	// F. Long Go packages in the plan.
	has("skills/phase/references/plan.md", "`timeout 580 <command>`", "over 6 minutes")
	has("practices/testing.md", "written into the plan")
	has("templates/plan.md", "`timeout 580`")
	has("agents/review-plan.md", "18. a task's test command for a package over 2 minutes")

	// G. The plan's self-check.
	has("templates/plan.md", "11. Each generator", "12. Each **Values from data:** source",
		"13. Each **Gate dry-runs** row")

	// H. Fakes for outside tools in the QA copy.
	has("skills/phase/references/qa.md", "`QA: owner test only (no fake <tool>)`")

	// I. pal-harness stack up, and Metro with CI unset.
	has("practices/devops_cicd.md", "`pal-harness stack up`")
	has("skills/phase/references/staging-test.md", "`pal-harness stack up`", "`env -u CI npx expo start`")
	has("practices/react_native.md", "`env -u CI npx expo start`")

	// J. The app id and the phones come from the repo.
	has("skills/phase/references/staging-test.md", "`npx expo config --type public --json`", "never from session notes")
	has("practices/react_native.md", "`npx expo config --type public --json`", "never from session notes")

	// K. Production secret changes are owner-run.
	has("skills/phase/references/plan.md", "production secret")
	has("practices/devops_cicd.md", "**Production secrets**")
	has("templates/plan.md", "production secret")
	has("agents/review-plan.md", "19. a session task that changes a production secret")
}

// TestHarness1200Rules pins the rule text of pal-harness 1.20.0
// (doc/specs/2026-12-03-harness-1.20.0-design.md, ai-workshop#176 to #185).
func TestHarness1200Rules(t *testing.T) {
	flat := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	has := func(p string, subs ...string) {
		t.Helper()
		b, err := harness.Content.ReadFile("content/" + p)
		if err != nil {
			t.Fatal(err)
		}
		s := flat(string(b))
		for _, sub := range subs {
			if !strings.Contains(s, flat(sub)) {
				t.Errorf("%s lacks %q", p, sub)
			}
		}
	}

	// A. A secret is checked before it is stored.
	has("practices/devops_cicd.md", "`pal-harness secret check`", "`secret <name>: version N is latest, as expected`")
	has("skills/phase/references/plan.md", "`pal-harness secret check`")
	has("templates/plan.md", "`pal-harness secret check`", `--data-file=%TEMP%\secret.txt`)

	// B. Owner steps name their shell, Command Prompt by default.
	has("practices/devops_cicd.md", "The default is `Command Prompt`", "never uses a Git Bash-only command")
	has("skills/phase/references/plan.md", "Command Prompt by default")
	has("templates/plan.md", "`Command Prompt` by default")
	has("agents/review-plan.md", "20. an owner-run block with no shell named")

	// C. Bot PRs start their own CI.
	has("templates/ci.yml", "gh workflow run ci.yml --ref", "actions: write")
	has("skills/phase/references/build.md", "`action_required`", "`bot workflow: dispatch step added`")
	has("practices/devops_cicd.md", "`action_required`")

	// D. The owner's test servers are protected.
	has("practices/devops_cicd.md", "**protected**", "never a protected one")
	has("skills/phase/references/staging-test.md", "`protected: <name> <port or container>`")

	// E. Windows without cgo; gofumpt on a CRLF checkout.
	has("practices/go_api.md", "`race: CI only (no cgo here)`", "`lint in LF worktree`", "core.autocrlf=input")
	has("practices/workflow.md", "`lint in LF worktree`")

	// F. A merge that landed during a GitHub outage.
	has("practices/devops_cicd.md", "merge-base --is-ancestor", "`outage merge: PR <n> closed, merged as <sha>`")
	has("skills/phase/SKILL.md", "GitHub outage")

	// G. utf8 detects binary files like git.
	has("practices/devops_cicd.md", "a NUL byte anywhere", "`binary` or `-text`")

	// H. A fix whose cause was not found stays open.
	has("practices/workflow.md", "`fix: unconfirmed (<why>)`", "`Refs #N`", "`unconfirmed`", "First real use:")
	has("skills/quick-fix/SKILL.md", "`fix: unconfirmed (<why>)`")
	has("templates/signoff-pr.md", "First real use:")

	// I. CI-scaled waits for Testing Library and go test.
	has("practices/testing.md", "**CI-scaled waits**", "asyncUtilTimeout")
	has("practices/go_api.md", "TEST_TIMEOUT ?= $(if $(CI),20m,10m)")
	has("templates/ci.yml", "TEST_TIMEOUT")
	has("practices/nextjs_web.md", "asyncUtilTimeout")
	has("practices/react_native.md", "asyncUtilTimeout")

	// J. The QA seeder saves samples through the real checks.
	has("skills/phase/references/plan.md", "a bad sample fails the seeder")
	has("skills/phase/references/qa.md", "the checks real input passes")
}

// TestHarness1210Rules pins the rule text of pal-harness 1.21.0
// (doc/specs/2026-12-03-harness-1.21.0-design.md, ai-workshop#186 to #195).
func TestHarness1210Rules(t *testing.T) {
	flat := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	read := func(p string) string {
		t.Helper()
		b, err := harness.Content.ReadFile("content/" + p)
		if err != nil {
			t.Fatal(err)
		}
		return flat(string(b))
	}
	has := func(p string, subs ...string) {
		t.Helper()
		s := read(p)
		for _, sub := range subs {
			if !strings.Contains(s, flat(sub)) {
				t.Errorf("%s lacks %q", p, sub)
			}
		}
	}

	// A. A missing fake that would leave most QA steps to the owner is extended.
	has("skills/phase/references/qa.md", "more than half of one feature's QA steps")
	has("skills/phase/references/plan.md", "extends the fake")

	// B. The repo's own typecheck, never a bare tsc.
	has("practices/devops_cicd.md", "| Type check | `go build ./...` | `npm run typecheck` | `npm run typecheck` |")
	has("practices/workflow.md", "`npm run typecheck`", "never a bare `tsc --noEmit` or `npx tsc`", `"typecheck": "tsc -b"`)
	has("practices/nextjs_web.md", `"typecheck": "tsc -b"`)
	has("practices/react_native.md", `"typecheck": "tsc -b"`)
	has("skills/phase/references/subagents.md", "`npm run typecheck`")
	has("templates/plan.md", "`npm run typecheck`")
	for _, p := range []string{"practices/devops_cicd.md", "practices/workflow.md", "skills/phase/references/build.md",
		"skills/phase/references/review.md", "skills/quick-fix/SKILL.md"} {
		s := read(p)
		if i := strings.Index(s, "tsc --noEmit"); i >= 0 && !strings.Contains(s, "never a bare `tsc --noEmit`") {
			t.Errorf("%s names a bare tsc --noEmit as a check", p)
		}
	}

	// C. Runners put Git Bash first, checked by pal-harness runner check.
	has("practices/devops_cicd.md", "`pal-harness runner check`", `C:\actions-runner-2\.env`, "Restart-Service",
		"`runner check: N runners, Git Bash first, running, online, passwords fine`") // the 1.26.0 last line
	has("templates/ci.yml", "Git Bash check", "bash is not Git Bash")
	has("skills/phase/references/build.md", "`pal-harness runner check`")

	// D. A phase the owner parks.
	has("templates/phase-state.yaml", "# parked:")
	has("skills/phase/SKILL.md", "`parked:`", "`unparked`")
	has("skills/pm/SKILL.md", "`parked:`")

	// E. One heavy Go package at a time.
	has("practices/testing.md", "`go heavy: <package> alone (<N>s)`", "**heavy**")
	has("skills/phase/references/subagents.md", "heavy package")
	has("practices/devops_cicd.md", "heavy package")

	// F. Mock and typecheck commands copied as the practice writes them.
	has("templates/plan.md", "--all=false --dir")
	has("skills/phase/references/plan.md", "as the practice writes")
	has("agents/review-plan.md", "21. a task's typecheck or mock command")

	// G. Re-reviewers are given the prior report and quote what they dispute.
	has("skills/phase/references/review.md", "prior review report", "`re-review claim dropped: no quote`")
	has("skills/phase/references/subagents.md", "prior review report")
}

// TestHarness1220Rules pins the rule text of pal-harness 1.22.0
// (doc/specs/2026-12-03-harness-1.22.0-design.md, ai-workshop#196 and #197).
func TestHarness1220Rules(t *testing.T) {
	flat := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	read := func(p string) string {
		t.Helper()
		b, err := harness.Content.ReadFile("content/" + p)
		if err != nil {
			t.Fatal(err)
		}
		return flat(string(b))
	}
	has := func(p string, subs ...string) {
		t.Helper()
		s := read(p)
		for _, sub := range subs {
			if !strings.Contains(s, flat(sub)) {
				t.Errorf("%s lacks %q", p, sub)
			}
		}
	}

	// A. A task that adds or changes a migration runs its package whole and the migration tests.
	has("practices/testing.md", "**A migration task runs its package whole.**", "never `-run` filtered tests only",
		"`migration check: <package> whole, green`", "reads the migration list or the schema version")
	has("skills/phase/references/subagents.md", "adds or changes a migration", "the migrations package whole")
	has("skills/phase/references/plan.md", "adds or changes a migration", "harness-list item 22")
	has("templates/plan.md", "A task that adds or changes a migration", "never `-run` filtered tests only",
		"4. Each migration: its up and down test (or an apply-twice test), and the task that runs its package whole")
	has("agents/review-plan.md", "22. a task that adds or changes a migration")

	// B. A new feature that extends the running card is proposed with pal-work extend.
	has("skills/phase/SKILL.md", "**New work found.**",
		`pal-work extend --project <key> --phase NNN --feature F-NNN --reason "<your own one line>"`,
		"`extension: F-NNN approved (round R of 3)`", "`extension: F-NNN waits for you: <reason>`",
		"never an owner stop")
	has("skills/pm/SKILL.md", "`pal-work extend`", "**New work found**")

	// C. The owner's own words are filed with --owner-words; the session's own ideas go without it.
	for _, p := range []string{"skills/phase/SKILL.md", "skills/pm/SKILL.md", "skills/quick-fix/SKILL.md"} {
		has(p, "--owner-words")
	}
	has("skills/phase/SKILL.md", "pal-capture --kind product --project <key> --owner-words",
		"your own ideas go without it")

	// D. Pal Center older than 0.30.0: no extend, no --owner-words.
	has("skills/phase/SKILL.md", "older than 0.30.0")
}

func TestHarness1230Rules(t *testing.T) {
	flat := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	read := func(p string) string {
		t.Helper()
		b, err := harness.Content.ReadFile("content/" + p)
		if err != nil {
			t.Fatal(err)
		}
		return flat(string(b))
	}
	has := func(p string, subs ...string) {
		t.Helper()
		s := read(p)
		for _, sub := range subs {
			if !strings.Contains(s, flat(sub)) {
				t.Errorf("%s lacks %q", p, sub)
			}
		}
	}

	// A. make coverage runs as a job past 6 minutes, and is then the full Go run.
	has("practices/go_api.md", "**Coverage locally.**",
		`GOFLAGS=-p=1 GOMEMLIMIT=2GiB pal-harness job start --log "$TEMP/<NNN>-coverage.log" --dir <module folder> -- make coverage`,
		`pal-harness job wait --for 9m "$TEMP/<NNN>-coverage.log"`, "Exit 3 (still running)", "tool cover -func=coverage.out",
		"`make coverage: <N>% (gate 80%), job, <K> waits`", "no separate full `go test` before it")
	has("practices/devops_cicd.md", "`make coverage` whose full run passes 6 minutes")
	has("practices/testing.md", "or `make coverage` once the full Go run passes 6 minutes", "that job is its full run")
	has("skills/phase/references/build.md", "**Coverage locally.**, which is then the full Go run")

	// B. The spec template holds the two lists Codex reads.
	has("templates/spec.md", "### Settled by the owner", "### Changed in this phase",
		"Decided by the owner (`doc/decisions.md`): not findings unless the code breaks one",
		"Judge these; list problems elsewhere under Outside this phase")
	has("skills/phase/references/review.md", "fill the spec template's two lists")

	// C. Mockery names the package's own folder; a new name gets throwaway stubs for its RED run.
	has("practices/go_api.md", "never a parent such as `internal`", "Unable to find '<Interface>' in any go files",
		"`--keeptree=false --output <mocks folder>/<package>`", "go -C <module folder> tool cover -func=coverage.out")
	has("templates/plan.md", "never a parent such as `internal`", "throwaway stubs")
	has("agents/review-plan.md", "naming a parent folder such as `internal`")
	has("practices/testing.md", "**A new name needs a stub for its RED run.**", "a build failure is not RED evidence",
		"TypeScript with type checks")
	has("skills/phase/references/subagents.md", "with throwaway stubs")
	has("skills/phase/references/plan.md", "with throwaway stubs")
	has("templates/implementer-report.md", "Stubs for the RED run")

	// D. A uiux run that missed the changed screens is a coverage limit.
	has("skills/phase/references/review.md", "`uiux coverage: missed <screens>`", "pal-center#311")
	has("skills/phase/references/signoff.md", "`uiux coverage: missed <screens>`")
	has("skills/quick-fix/SKILL.md", "`uiux coverage: missed <screens>`")
	has("practices/workflow.md", "`--page <screen>`", "pal-center#311")

	// E. A feature status is never a stage name, and log's exit is read before the commit.
	has("skills/phase/SKILL.md", "never copied from `stage:` (`signoff` is not a status: it stays `code-review`)",
		"Read `log`'s exit before the commit, never through a pipe")

	// F. A close line closes a task's carry minors.
	has("skills/phase/references/subagents.md", "`Task K: minor (deferred) [carry] [fixed] in <commit>`")

	// G. The first shared-parts task checks the largest font and every language on a phone.
	has("templates/plan.md", "**Largest font:**", "`task-K-<name>-<lang>-large.png`", "the check never moves behind it")
	has("skills/phase/references/plan.md", "**Largest font:**")
	has("skills/phase/references/subagents.md", "a missing largest-font or other-language shot")
	has("practices/react_native.md", "**Largest font and other languages.**", "settings put system font_scale",
		"cmd locale set-app-locales")
	has("agents/review-plan.md", "largest-font and other-language shots")

	// H. A dropped phone: the right request once, and adb --wait at each task boundary.
	has("practices/react_native.md", "**A phone that drops mid-phase.**", "`pal-harness adb --wait 9m`",
		"no code needed", "Never wait for the owner to say the phone is back", "Stay awake")
	has("skills/phase/references/staging-test.md", "Wireless debugging on")

	// I. A local database keeps its data in a named volume.
	has("practices/devops_cicd.md", "**A local database keeps its data in a named volume**", "never `-v`",
		"`stack: project <name>`", "a phone test kit's single shared stack")

	// J. Both sides of the speed check run from twin copies on one drive.
	has("practices/testing.md", "**Both sides from twin copies on one drive.**",
		"`sides: base <sha> <path>, new <sha> <path>, one drive <X:>`")
	has("skills/phase/references/review.md", "twin copies on one drive")
	has("agents/review-tests.md", "different drives")
	has("templates/test-summary.md", "twin copies")
}

func TestHarness1240Rules(t *testing.T) {
	flat := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	read := func(p string) string {
		t.Helper()
		b, err := harness.Content.ReadFile("content/" + p)
		if err != nil {
			t.Fatal(err)
		}
		return flat(string(b))
	}
	has := func(p string, subs ...string) {
		t.Helper()
		s := read(p)
		for _, sub := range subs {
			if !strings.Contains(s, flat(sub)) {
				t.Errorf("%s lacks %q", p, sub)
			}
		}
	}
	lacks := func(p string, subs ...string) {
		t.Helper()
		s := read(p)
		for _, sub := range subs {
			if strings.Contains(s, flat(sub)) {
				t.Errorf("%s still has %q", p, sub)
			}
		}
	}

	// A. Go groups sized by last time (#208).
	has("practices/testing.md", "**Groups sized by last time.**", "`pal-harness gotest groups --dir <module folder>`",
		"pal-harness gotest run --dir <module folder> --", "400 s", "`go groups: <K> (heavy <package> <N>s",
		"build and link", "`gotest groups` prints it `heavy`")
	lacks("practices/testing.md", "`go split:")
	has("skills/phase/references/subagents.md", "pal-harness gotest groups", "(cut at 580 s)")
	lacks("skills/phase/references/subagents.md", "(the 10-minute limit)")
	for _, p := range []string{"practices/devops_cicd.md", "practices/go_api.md", "skills/phase/references/build.md",
		"skills/phase/references/review.md", "skills/phase/references/plan.md", "skills/quick-fix/SKILL.md",
		"templates/plan.md", "agents/review-plan.md"} {
		has(p, "gotest groups")
	}

	// B. Codex on a review set (#209).
	has("practices/workflow.md", "`<KEY>-codex-<NNN>-<kind>`", "when the review leaves its queue",
		"Keep it until the run ends", "never an absolute folder", "pal-center#290", "`codex on snapshot <sha>`",
		"`codex waited for mutation checks`")
	lacks("practices/workflow.md", "$TEMP/codex-")
	has("skills/phase/references/review.md", "`<KEY>-codex-<NNN>-<kind>`")
	has("skills/phase/SKILL.md", "`<KEY>-codex-<NNN>-<kind>`")

	// C. A seed for every QA line (#210).
	has("skills/phase/references/spec.md", "`drives` entry", "`seed check: N of N lines driven, M seeds added`",
		"a missing seed is never the reason")
	has("templates/spec.md", "`drives`", "A missing seed is never the reason")
	has("skills/phase/references/plan.md", "no `drives` entry")
	has("templates/plan.md", "the QA seed that drives it")
	has("agents/review-plan.md", "A line no seed drives and no mark covers is a major finding")
	has("skills/phase/references/qa.md", "`no seed: <the state it needed>`", "`seed gap: F-NNN expect N`")

	// D. Runs (#211, #212).
	has("skills/phase/references/company-mode.md", "## 7. Quiet, a run, and a UAT", "Find it by its words",
		"`Run: \"<name>\" (run <id>), step <N> of <M>: <step>`", "`Card: <ref>`",
		"`After this phase: hold for the final test (run <id>)`", "`Final test: open now`", "`Run: paused`",
		"`pal-work skip --card \"<ref>\" --reason", "pickup claims nothing", "`<KEY> Company mode: on (run \"<name>\")`",
		"`<KEY> Company mode: quiet (nothing starts on its own)`")
	lacks("skills/phase/references/company-mode.md", "follow the last line of the `mode` output")
	has("skills/phase/references/signoff.md", "under a run's hold", "`held_for`")
	has("skills/phase/references/uat-at-end.md", "## 6. Under a run", "`Final test: open now`", "`release held: <reason>`",
		"`held_for`")
	has("skills/phase/references/staging-test.md", "**don't release**", "never the session's own choice")
	has("skills/phase/references/ship.md", "**Held phases on staging.**",
		"`Release reason: (c) a final test or UAT released it`", "`references/uat.md`", "in a run")
	has("skills/pm/references/chores.md", "## 5. A chore a run names", "due or not", "never ride in a card's session")
	lacks("skills/pm/references/chores.md", "(not Active) never run.")
	has("skills/pm/SKILL.md", "never under a run or with a UAT open", "section 7")
	has("templates/phase-state.yaml", "# held_for:")
	has("templates/signoff-pr.md", "under a run's hold")
	has("templates/held-releases.md", "in a run")
	has("templates/runbook-android-release.md", "in a run")
	has("skills/quick-fix/SKILL.md", "run's hold")
	has("skills/phase/SKILL.md", "`held_for:", "`Run:`")

	// E. UAT on request (#213).
	has("skills/phase/references/uat.md", "# UAT on request", "`<KEY> needs UAT: yes`",
		"`<KEY> UAT: open since <time> (<session>)`", "Not on main: <KEY> needs a UAT; press Prepare UAT",
		"needs UAT unknown (<why>): merge only if no UAT is due", "`waiting for the UAT (<session>)`",
		"`pal-work uat-end --project <key> --result released`", "never press End UAT", "`deferred`")
	has("skills/phase/references/ship.md", "`<KEY> needs UAT: yes`")
	has("skills/phase/references/staging-test.md", "needs UAT")
	has("practices/workflow.md", "needs UAT: yes")
	has("skills/pm/SKILL.md", "Prepare UAT")
}

func TestHarness1250Rules(t *testing.T) {
	flat := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	read := func(p string) string {
		t.Helper()
		b, err := harness.Content.ReadFile("content/" + p)
		if err != nil {
			t.Fatal(err)
		}
		return flat(string(b))
	}
	has := func(p string, subs ...string) {
		t.Helper()
		s := read(p)
		for _, sub := range subs {
			if !strings.Contains(s, flat(sub)) {
				t.Errorf("%s lacks %q", p, sub)
			}
		}
	}
	lacks := func(p string, subs ...string) {
		t.Helper()
		s := read(p)
		for _, sub := range subs {
			if strings.Contains(s, flat(sub)) {
				t.Errorf("%s still has %q", p, sub)
			}
		}
	}

	// A. Lean plans, sized before writing (#215).
	has("skills/phase/references/plan.md", "about 6 KB a task", "`plan size: N KB in M parts`", "about 8 KB",
		"about 80 KB", "about 76 KB", "**Lean.**", "whatever the skill writes by default")
	has("templates/plan.md", "Lean:", "cut by task count, never by size", "`Browser check (QA): focus on <target> after <action>`")
	lacks("skills/phase/references/plan.md", "or over about 30 KB")
	lacks("templates/plan.md", "(or about 30 KB)")

	// B. The stale-diagnostics line in every brief (#216).
	has("skills/phase/references/subagents.md", "11. **Stale diagnostics.**", "its own or another agent's",
		"never fixed or reported", "## 4. Stale editor warnings", "## 5. Agent types missing")
	has("skills/phase/references/workflows.md", "Carry-over, brief item 11", "its brief carrying `subagents.md` brief item 11")
	has("skills/phase/references/subagents.md", "the controller treats the diagnostics it is shown after an agent's edit the same way")
	has("practices/workflow.md", "after an agent's edit")
	has("skills/phase/references/review.md", "`references/subagents.md`, section 1 item 11")
	lacks("skills/phase/references/review.md", "(`references/subagents.md`, section 4)")

	// C. Focus tests (#217).
	has("practices/testing.md", "**Focus tests.**", "`toHaveFocus()`", "`waitForElementToBeRemoved`",
		"`Browser check (QA): focus on <target> after <action>`", "a Cancel or Escape return", "`browser check: focus on <target> after <action>: pass|fail (<where focus was>)`", "it is never dropped")
	has("skills/phase/references/qa.md", "`Browser check (QA): focus on <target> after <action>`", "its own `summary.md` row")

	// D. The Codex review set's name (#218).
	for _, p := range []string{"practices/workflow.md", "skills/phase/references/review.md"} {
		has(p, "starts with the project key and a dash", "matches no project key")
	}

	// E. A real base sha (#219).
	has("skills/phase/references/workflows.md", "`git -C <repo> rev-parse HEAD`", "/^[0-9a-f]{40}$/",
		"is not a commit sha", "never a branch name", "`<base>` the sha passed in `args`", "first statement after `export const meta`")
	has("practices/workflow.md", "or still refuses it after one rename")
}

func TestHarness1260Rules(t *testing.T) {
	flat := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	read := func(p string) string {
		t.Helper()
		b, err := harness.Content.ReadFile("content/" + p)
		if err != nil {
			t.Fatal(err)
		}
		return flat(string(b))
	}
	has := func(p string, subs ...string) {
		t.Helper()
		s := read(p)
		for _, sub := range subs {
			if !strings.Contains(s, flat(sub)) {
				t.Errorf("%s lacks %q", p, sub)
			}
		}
	}
	lacks := func(p string, subs ...string) {
		t.Helper()
		s := read(p)
		for _, sub := range subs {
			if strings.Contains(s, flat(sub)) {
				t.Errorf("%s still has %q", p, sub)
			}
		}
	}

	// A. Slow Go tests run in parallel (#220).
	has("practices/testing.md", "**Slow tests run in parallel.**", "`t.Parallel()`", "`pal-harness gotest slow",
		"`t.Setenv`", "`os.Chdir`", "over 1 s")
	has("agents/review-tests.md", "without `t.Parallel()`", "`t.Setenv`")

	// B. Runner health (#221).
	has("practices/devops_cicd.md", "`runner check: N runners, Git Bash first, running, online, passwords fine`",
		"queued over 10 minutes", "does not expire within 14 days")

	// C. Leaner workflows (#222).
	has("skills/phase/references/workflows.md", "one verifier per reviewer", "major and critical",
		"`agentType: 'pal-review-<name>'`", "`model: 'sonnet'`", "**A docs-only task**",
		"`workflow: <name>, <N> agents (opus A, sonnet B, haiku C)`", "checks each minor itself")
	lacks("skills/phase/references/workflows.md", "Each finding is checked against the code by a separate agent before it counts")

	// D. QA known gaps under no-owner-test (#223).
	for _, p := range []string{"skills/phase/references/spec.md", "templates/spec.md", "skills/phase/references/qa.md"} {
		has(p, "`QA: known gap (<needs Docker | needs a sandbox>: <why>; proof: <test or CI job>)`")
	}
	has("skills/phase/references/qa.md", "`known gap`")
	has("agents/retro.md", "known gap", "its named proof")

	// E. Old git in WSL (#224).
	for _, p := range []string{"skills/phase/references/linux-check.md", "templates/plan.md"} {
		has(p, "`Known WSL-only failures (git <version>): <tests>; CI's Linux job proves them`")
	}
	has("skills/phase/references/plan.md", "Known WSL-only failures")

	// F. Symlink cases on the Windows runner (#225, #229).
	has("practices/testing.md", "junction twin", "no findings stop", "the self-hosted Windows runner",
		"on Linux or macOS a skipped symlink case fails the run")
	has("agents/review-security.md", "junction twin")

	// G. Git's own wording (#226).
	has("practices/testing.md", "known wordings", "exit status")
	has("agents/review-tests.md", "known wordings")

	// H. Temp folders in scripts (#227).
	has("practices/workflow.md", "**Temp folders in scripts.**", "`tmp=$(mktemp -d) || exit 1`", "`git -C \"$tmp\" init`",
		"`t.TempDir()`")

	// I. .env.example without .env (#228).
	has("practices/devops_cicd.md", "`stack: <folder> has .env.example but no .env: copy it to .env and fill it in`")
}

func TestHarness1270Rules(t *testing.T) {
	flat := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	read := func(p string) string {
		t.Helper()
		b, err := harness.Content.ReadFile("content/" + p)
		if err != nil {
			t.Fatal(err)
		}
		return flat(string(b))
	}
	has := func(p string, subs ...string) {
		t.Helper()
		s := read(p)
		for _, sub := range subs {
			if !strings.Contains(s, flat(sub)) {
				t.Errorf("%s lacks %q", p, sub)
			}
		}
	}
	lacks := func(p string, subs ...string) {
		t.Helper()
		s := read(p)
		for _, sub := range subs {
			if strings.Contains(s, flat(sub)) {
				t.Errorf("%s still has %q", p, sub)
			}
		}
	}

	// Model tiers: one home in workflows.md section 3, step 5 (Models.).
	has("skills/phase/references/workflows.md", "Implementers and fixers run with `model: 'sonnet'`",
		"Model: opus (", "`model: 'haiku'`", "(opus A, sonnet B, haiku C)",
		"model up: Task N (<why>)", "names its model or agentType")
	lacks("skills/phase/references/workflows.md", "implementers and fixers keep the session's model")
	has("skills/phase/references/subagents.md", "`model: \"sonnet\"`", "`model: \"haiku\"`", "workflows.md` section 3 **Models.**")
	has("skills/phase/references/plan.md", "**Model:**", "Model: opus (<why>)")
	has("templates/plan.md", "- **Model:** sonnet", "Model: opus (<why>)")
	has("agents/review-plan.md", "**Model line:**", "no `Model` line", "chosen at run time")
	has("templates/plan.md", "never in the plan")
	has("skills/phase/references/workflows.md", "runs its implementer with `model: 'opus'`",
		"it stops and reports back instead", "in fix round 3", "include a critical one")
	lacks("skills/phase/references/workflows.md", "runs its implementer on the session's model")
}
