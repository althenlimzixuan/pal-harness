# Changelog

## 1.27.0 — 2026-12-10

Model tiers. The source is the owner's request in a Pal Center session, after a quota analysis showed that workflow agents inherited Opus and that Opus calls rose from 69% to 91% of the total. Rule text only: no new command and no phase-state change. No project's pin is bumped. The `upgrade` command and automatic re-pin move to 1.28.0.

- **Helper agents default to Sonnet, waiters to Haiku, Opus only where a task needs it.** One home: `workflows.md` section 3, step 5, **Models.**; `subagents.md` section 6 points to it for agents dispatched outside workflows. Reviewers keep their agent type and its `model:` pin; the task reviewer and verifiers stay on `model: 'sonnet'`. Implementers and fixers run on `model: 'sonnet'`; a task whose plan line reads `Model: opus (<why>)` runs its implementer on the session's model (a new design or shared pattern, concurrency or locking, a security or trust boundary, a data migration, a contract change across repos, or a task whose Sonnet implementer failed its review twice, logged `model up: Task N (<why>)`). A fixer goes up in fix round 3 or when a finding is critical. Waiters (agents that only run commands, wait and report: a CI watch, `pal-review`, `job wait`, a QA start or stop, a test run that fixes nothing) run on `model: 'haiku'` and stop and report back if they must judge or change code. Every `agent()` call in a phase workflow names its model or agentType. Ultracode stays on.
- **The log line shows the mix:** `workflow: <name>, <N> agents (opus A, sonnet B, haiku C)`.
- **Plans carry a model.** Each task has a `Model: sonnet` line, or `Model: opus (<why>)` (`plan.md`, `templates/plan.md`); `review-plan` check 27 rates a task with no Model line, or Opus with no listed reason, minor.

## 1.26.0 — 2026-12-09

Ten harness notes: ai-workshop#220 to #229 (raised in Pal Center, phases 039 and 040). The design is `doc/specs/2026-12-09-harness-1.26.0-design.md`. One new command (`gotest slow`), two command changes (`runner check`, `stack up`) and rule text; no phase-state change. No project's pin is bumped. The `upgrade` command and automatic re-pin move to 1.27.0.

- **Slow tests run in parallel** (#220). Pal Center's `internal/usecase` was measured: 1,588 tests, none calling `t.Parallel()`, the 100 slowest (mostly real git repos) 70% of its 318 s. New `pal-harness gotest slow [--dir .] [--top 25] [--min 1s] [--for 570s] <package>` runs one package with `go test -count=1 -json` and lists its slowest top-level tests, slowest first, as `slow <N.N>s serial|parallel <Test>`, then `gotest slow: <package>: <T> tests, <P> parallel, top <N> = <S>s of <TOTAL>s (<PCT>%)`; it records no times. New **Slow tests run in parallel.** in `testing.md`: a Go test that runs a real process or takes over 1 s calls `t.Parallel()` unless it uses `t.Setenv`, `os.Chdir` or other process-wide state, named in a comment; a package over 2 minutes is measured with `gotest slow` and its slow serial tests become a task or a backlog card. `pal-review-tests` check 12 rates a new slow serial test minor. The Pal Center change itself is a Pal Center issue; ai-workshop#214 (split one package by test) stays open.
- **Runner health** (#221). `pal-harness runner check` also checks that each runner service is running (`sc query`, read by the state's number), that its local account's password does not expire within 14 days (`NetUserGetInfo`, `NetUserModalsGet`; never-expire is fine; a domain or built-in account is not checked), and that GitHub shows it online (`gh api repos/<repo>/actions/runners`, the repo from `.runner`'s `gitHubUrl`, one call per repo). Each fault prints the owner's fix (`Start-Service`, `Set-LocalUser -PasswordNeverExpires $true`, a password reset that updates the service); GitHub it cannot read is a note. The last line names what was checked: `runner check: N runners, Git Bash first, running, online, passwords fine`, else `runner check: M of N runners need a fix`. The session runs it at the runner preflight and when a CI run waits queued over 10 minutes for the self-hosted runner (`devops_cicd.md`). The `ghrunner` account already never expires (set 2026-12-08); a Pal Center issue asks for a dashboard warning.
- **Leaner workflows** (#222). Only major and critical findings get a verifier, one per reviewer that raised any, never one per finding; the session checks each minor itself at triage. Reviewers run with their agent type (`agentType: 'pal-review-<name>'`) so their `model:` pin holds; the task reviewer and verifiers run with `model: 'sonnet'`. A docs-only task is one implementer and one task reviewer. Each workflow logs `workflow: <name>, <N> agents` (`workflows.md`; phase 040's first review round spawned 25 agents, 20 of them verifiers of minors).
- **QA known gaps** (#223). Under `no-owner-test`, a What to expect now line whose result needs Docker or a sandbox the QA copy lacks ends `QA: known gap (<needs Docker | needs a sandbox>: <why>; proof: <test or CI job>)`; QA records it `known gap`, counted apart, and the retro rates it by its proof (`met` when it passed), never `partly` for having no QA row (`spec.md`, `templates/spec.md`, `qa.md`, `retro.md`, `templates/plan.md`).
- **Old git in WSL** (#224). A plan that runs Go tests in WSL with a git older than 2.28 lists `Known WSL-only failures (git <version>): <tests>; CI's Linux job proves them` in that task's **Prove it**, from a grep of the tests and the last phase log; a failure on the list is logged and not chased (`linux-check.md`, `plan.md`, `templates/plan.md`).
- **Symlinks on the Windows runner** (#225, #229). **Link tests.** says up front that a symlink case may skip on Windows, locally or on the self-hosted runner, when the OS refuses the link, but only when a junction twin proves the same check there and the Linux CI job runs it; the skip names both and needs no findings stop. On Linux or macOS a skipped symlink case fails the run (`testing.md`, `review-security.md` check 10).
- **An external tool's wording** (#226). A test of git's, or another tool's, own message asserts its exit status or one of a list of known wordings, never one version's text (`testing.md`; `pal-review-tests` check 13).
- **Temp folders in scripts** (#227). `tmp=$(mktemp -d) || exit 1`, `[ -d "$tmp" ] || exit 1`, then `git -C "$tmp" init` and paths under `"$tmp"`; never a `git init` or write in the current folder; Go tests use `t.TempDir()` (`workflow.md`).
- **`.env.example` without `.env`** (#228). `stack up` prints `stack: <folder> has .env.example but no .env: copy it to .env and fill it in` for the stack folder and each service's local build context folder, once each; the exit is unchanged (`devops_cicd.md` **One stack per folder** item 4).

## 1.25.0 — 2026-12-07

Five harness notes: ai-workshop#215 to #219 (raised in Pal Center, from the phase 038 retro). The design is `doc/specs/2026-12-07-harness-1.25.0-design.md`. Rule text only: no new command and no phase-state change. No project's pin is bumped. The `upgrade` command and automatic re-pin move to 1.26.0.

- **Lean plans, sized before writing** (#215). The plan is lean whatever `superpowers:writing-plans` writes by default: each task names its files, test names, fixture, the code in a line or two and its commands; a full code block only for exact owner-facing text, a contract or schema, or a signature several tasks share. **Size first** estimates about 6 KB a task plus 10 KB of whole-phase tables (an estimate over about 80 KB joins the count question); after writing, the session measures the plan files and logs `plan size: N KB in M parts`, trims any task over about 8 KB, and a plan still over about 80 KB is one owner question proposing a phase split (phase 038: 11 tasks, 149 KB, four parts and four plan reviews). Parts are cut by task count only (up to 8 tasks each), no longer at about 30 KB, so an 11-task plan is two parts (`plan.md`, `templates/plan.md`).
- **Stale diagnostics in every brief** (#216). New brief item 11, told to every dispatched agent (implementer, fixer, reviewer): editor and language-server diagnostics after an edit, its own or another agent's, are stale; only the repo's build, typecheck, lint and test commands count, and a diagnostic none of them reproduces is never fixed or reported. The whole-branch reviewers' briefs carry it, and the session treats the diagnostics it is shown after an agent's edit the same way (`subagents.md` section 1 and section 4, `workflows.md` sections 3 and 4, `workflow.md` **Editor warnings can be stale.**, `review.md`).
- **Focus tests** (#217). A jsdom test of where focus lands after a dialog waits until the dialog is gone, then asserts `toHaveFocus()` on the exact target. A target that depends on the real browser (a Cancel or Escape return, a native `<dialog>`, `autofocus`, `inert`) gets `Browser check (QA): focus on <target> after <action>` in the task's **Prove it**, and the QA pass runs it as its own `summary.md` row with a screenshot; with no `harness.qa_command` the task runs it in the browser tools (`browser check: … pass|fail`), and a screen no browser reaches goes to the owner's staging test (`testing.md`, `qa.md`, `templates/plan.md`).
- **The Codex review set's name** (#218). Already in 1.24.0 (#209): phase 038 ran on 1.22.0, whose `$TEMP` snapshot is no Pal Center set. Added: the review set's name starts with the project key and a dash, which is how `pal-review` finds the project, and `matches no project key` means a wrong name, fixed and re-run once, never a wait. pal-center#290 (`--rev`) stays open (`workflow.md` **A clean tree.**, `review.md`).
- **A real base sha** (#219). Before each task workflow the session reads every repo's base with `git -C <repo> rev-parse HEAD` and passes the full 40-character sha in `args`, never a branch name or a placeholder; the script's first statement after `export const meta` throws `base "<value>" is not a commit sha` before any agent starts (phase 038's first launch ran on `HEAD_AT_START`). Gate 1 uses the same sha (`workflows.md` section 3).

## 1.24.0 — 2026-12-07

Six harness notes: ai-workshop#208 to #212 (raised in Pal Center, phase 036 and the runs design) and #213 (UAT on request, from the inbox). The design is `doc/specs/2026-12-07-harness-1.24.0-design.md`. Two new commands (`gotest groups`, `gotest run`), one new optional phase-state key, `held_for:`, and one new reference, `references/uat.md`. No project's pin is bumped. The `upgrade` command and automatic re-pin move to 1.25.0.

- **Go groups sized by last time** (#208). New `pal-harness gotest run --dir <module folder> -- <go test args>` runs `go test`, copies its output, keeps each package's wall time with its build and link (Go's `ok <package> <N>s` leaves them out) in a times file shared by every worktree, and stops itself at 570 s, ending the whole process tree. `pal-harness gotest groups --dir <module folder>` prints each heavy package (over 2 minutes, or cut before) alone and packs the rest into groups of at most 400 s by the slowest of their last three runs, so "the rest" no longer passes 580 s (Pal Center phase 036). **Groups sized by last time.** replaces the split-up-front bullet; exit 124 re-groups and re-runs only the cut group's unfinished packages (`testing.md`, `subagents.md` item 7, `devops_cicd.md`, `go_api.md`, `build.md`, `review.md`, `plan.md`, quick-fix `SKILL.md`, `templates/plan.md`, `review-plan.md`).
- **The Codex review set** (#209). Pal Center copies the tree when a review leaves its queue, not when `pal-review run` starts, and refuses `--repo` outside the project, so the `$TEMP` snapshot never worked. Beside a mutation check, Codex reviews a review set of the pushed commits, `<workspace>/.pal-worktrees/<KEY>-codex-<NNN>-<kind>` (SSOT root plus each reviewed repo at its project path), run from it and kept until the run ends; `codex waited for mutation checks` only when it cannot be made. pal-center#290 (`--rev`) replaces it later (`workflow.md` **A clean tree.**, `review.md`, phase `SKILL.md`).
- **QA seeds for every walked line** (#210). The spec's **QA seeds** line gets a `drives` entry per test-script step (or What to expect now line) QA walks, a seed for each state a line names; a missing seed is never an owner-test-only reason. The gap check re-logs `seed check: N of N lines driven, M seeds added`; the plan's **Before the review** line 1 names each step's seed; `pal-review-plan` check 13 rates an undriven line major; QA records `no seed: <state>` apart and files the gap (`spec.md`, `templates/spec.md`, `plan.md` item 17, `templates/plan.md`, `review-plan.md`, `qa.md`).
- **Quiet, a run, and the run's hold** (#211, #212). New `company-mode.md` section 7 reads `pal-work mode`'s lines by their words: `quiet (nothing starts on its own)`, `on (run "<name>")`, `Run:`, `Card:`, `After this phase: hold for the final test (run <id>)`, `Final test: open now`, `Run: paused`. Under a hold, sign-off has no `[HUMAN GATE] ` prefix and merges on its own, and the phase parks on staging with the new optional `held_for: <run id>` (`check --reader` warns below 1.24.0; `check` flags `held_for` off `staging-test` or under `no-owner-test`). The run's final test opens from `uat-at-end.md` section 6 and takes every held phase; the owner may answer **don't release** (`pal-work uat-end --result not-released --reason`), and nothing is promoted. Ship refuses to carry another phase's untested held code to `main`, and a store release has reason (c), a final test or UAT. `/pm pickup` under a run works only the run's `Card:` (`pal-work skip` on a refusal); a chore a run names runs due or not (`chores.md` section 5). Pal Center F-049 and F-050 print these lines (`signoff.md`, `uat-at-end.md`, `staging-test.md`, `ship.md`, pm `SKILL.md`, `chores.md`, phase and quick-fix `SKILL.md`, templates).
- **UAT on request** (#213). New `references/uat.md`: with `<KEY> needs UAT: yes`, only the UAT session promotes `staging` → `main`, in every flow; a phase ends on `staging` with `Not on main: <KEY> needs a UAT; press Prepare UAT`, and with the mode unknown the promotion is a `[HUMAN GATE]` PR that starts `needs UAT unknown (<why>)`. While `<KEY> UAT: open since <time> (<session>)` is printed, no other session merges into `staging` or `main` (`waiting for the UAT (<session>)`). The UAT session walks one list on one environment, fixes or defers each failed step, releases or holds, and ends with `pal-work uat-end`, never asking the owner to press End UAT (`ship.md`, `staging-test.md`, `workflow.md`, pm `SKILL.md`).
- **Older Pal Center.** A new **Until Pal Center and CI catch up** row: with no `Run:` or `needs UAT:` lines, or `skip` / `uat-end` exiting 2, sign-off, test and ship run as written. Writing `held_for` for a Pal Center that reads an older harness would skip the project's pickup, so a hold holds only when the Reader check reads 1.24.0 or later from Pal Center's `daemon/go.mod`.

## 1.23.0 — 2026-12-07

Ten harness notes: ai-workshop#198 to #203 (raised in Pal Center, phase 037) and #204 to #207 (raised in Lim Family Password Vault, phase 022). The design is `doc/specs/2026-12-06-harness-1.23.0-design.md`. Four command changes (`log`, `minors`, `adb`, `stack up`) and no phase-state change. No project's pin is bumped. The `upgrade` command and automatic re-pin move to 1.24.0.

- **Coverage locally** (#198). New **Coverage locally.** in `go_api.md`: `make coverage` cannot be split, so when the last full local Go run took over 6 minutes it runs as a job (`mem --wait 9m`; delete the old log; `GOFLAGS=-p=1 GOMEMLIMIT=2GiB pal-harness job start ... -- make coverage`; `job wait --for 9m`, again on exit 3), else `timeout 580` in the foreground (exit 124 starts the job). The total comes from `go -C <module folder> tool cover -func=coverage.out | tail -1`, logged `make coverage: <N>% (gate 80%), job, <K> waits`. A final check that runs it needs no separate full `go test`; packages its list leaves out still run (`devops_cicd.md` **Long builds.** step 1, `testing.md`, `build.md` **Full check.**).
- **The spec's review lists** (#199). The spec template's **Out of scope** holds `### Settled by the owner` and `### Changed in this phase`, filled before the Codex code review (`templates/spec.md`, `review.md`). pal-center#232 and #280 got the phase 037 and 022 evidence.
- **Mockery's folder** (#200). `--dir` is the interface's own package folder, never a parent such as `internal`: with `--name` mockery does not search sub-folders. A repo whose mocks still mirror the package tree writes `--keeptree=false --output <mocks folder>/<package>` until it moves to flat `mocks/` (pal-center#312 for the daemon). Harness-list item 21 rates a parent `--dir` major even when it copies `make mock` (`go_api.md`, `templates/plan.md`, `review-plan.md`).
- **Stubs for RED** (#200). **A new name needs a stub for its RED run.**: in a typed stack a build failure is not RED evidence; the task adds throwaway stubs so each test fails by name, keeps them out of the test commit and reports `Stubs for the RED run:` (`testing.md`, `subagents.md`, `plan.md`, `templates/plan.md`, `templates/implementer-report.md`).
- **uiux coverage** (#201). Pal Center drops `--spec` for uiux, so the 1.14.0 Changed list never reached a uiux run. A uiux report whose Coverage names none of the changed screens is logged `uiux coverage: missed <screens>` (also in the sign-off review table), not a pass; once pal-center#311 ships, sessions pass `--page <screen>` (`review.md`, `signoff.md`, `workflow.md`, quick-fix `SKILL.md`).
- **`pal-harness log` checks the state files** (#202). After writing its entry, `log` checks `doc/features.yaml` and the folder's `phase-state.yaml` with `check`'s own code and prints each finding after the stamp (`check: doc/features.yaml: F-048: status "signoff" is not one of ...`), exit 1. The phase skill says a status is never copied from `stage:` and `log`'s exit is read before the commit, never through a pipe.
- **Minors close lines** (#203). `pal-harness minors` treats `Task K: minor (deferred) [carry] [fixed] in <commit>` (or `[final]`) as closing task K's open minors of that tag; a close line that closes nothing, or a garbled minor line, now shows under `untagged` (exit 1) instead of vanishing (`subagents.md` step 5).
- **Largest font and other languages** (#204). On a mobile app, the first task that builds or restyles shared UI parts has a **Largest font:** line: phone shots at the largest font in English and each other language, in that task; the phone test build moves ahead of it when a native change would block it. `react_native.md` gives the recipe; `pal-review-plan` rates a missing or deferred check major (`templates/plan.md`, `plan.md` item 19, `subagents.md` item 11, `review-plan.md` check 22).
- **`pal-harness adb --wait`** (#205). The reconnect command has existed since 1.6.0; the gap was the phone turning Wireless debugging off and the session waiting for the owner. `adb` now tells a phone that no mDNS service advertises ("turn on ... Wireless debugging ...; no code needed") from one that refuses pairing, reports a new address for a phone reconnected under its mDNS name, and takes `--wait <dur>` and `--every <dur>` (15s). A phone that drops mid-phase: send the request once, keep working, `pal-harness adb --wait 9m` at each task boundary, never wait for the owner to say it is back (`react_native.md`, `staging-test.md`).
- **Local database volume** (#206). **One stack per folder** item 5: a local database keeps its data in a named volume, and a mid-phase restart is `docker compose down` without `-v`; item 1 allows a phone test kit's single shared stack to fix its name. `stack up` prints `stack: project <name>` and warns about an image `VOLUME` path no named volume or bind covers (exit unchanged). lfpv-api#55 holds LFPV's own fix (`devops_cicd.md`, `review-code.md` check 13).
- **Speed check sides** (#207). **Both sides from twin copies on one drive.**: base and new run from `$TEMP/speed-<repo>-<short sha>/{base,new}`, named on `summary.md`'s speed line (`sides: base <sha> <path>, new <sha> <path>, one drive <X:>`); a check whose sides ran from different drives is re-run, never a slowdown (`testing.md`, `review.md`, `review-tests.md`, `templates/test-summary.md`).

## 1.22.0 — 2026-12-03

Two harness notes: ai-workshop#196 (raised in Pal Center) and #197 (raised in the workspace). The design is `doc/specs/2026-12-03-harness-1.22.0-design.md`. Rule text only: no new command and no phase-state change. No project's pin is bumped. The `upgrade` command and automatic re-pin move to 1.23.0.

- **A migration task runs its package whole** (#196). A task that adds or changes a migration proves itself with the whole migrations package (no `-run`), each migration's up and down (or apply-twice) test, and every package whose tests read the migration list or schema version (`git grep -l "<migrations folder>" -- '*_test.go'`), never `-run` filtered tests only. It is the exception to **Own packages only**; a migrations package over 6 minutes is run whole by the controller right after the task, before the next one. Log: `migration check: <package> whole, green` (Pal Center phase 028: Task 1 broke the company migration test, found in Task 2). New `pal-review-plan` harness-list item 22 makes a plan without it major (`testing.md`, `subagents.md` item 8, `plan.md` item 5, `templates/plan.md` Prove it and Before the review line 4).
- **New work found** (#197). A new feature outside the bundle that extends the running card is proposed, never built in the phase and never an owner stop: it is added to `doc/features.yaml` (`todo`) and the Roadmap board (`Planned`, with its bundle line), then `pal-work extend --project <key> --phase NNN --feature F-NNN --reason "<your own one line>"`. Exit 0 logs `extension: F-NNN approved (round R of 3)` and the work queue runs it as its own card; exit 6 logs `extension: F-NNN waits for you: <reason>` and the done message lists it; exit 4 "try again" is run once more at the next stage boundary; exit 5 or no CLI leaves the card in `Planned` for `/pm`. A pickup's card follows the same rule; `/pm` itself never proposes one (phase and pm `SKILL.md`).
- **The owner's words** (#197). A product change the owner asks for in a phase, `/pm` or quick-fix session that it will not make now is filed at once with `pal-capture --kind product --project <key> --owner-words "<the owner's words, quoted> — <one context line>"`, so Pal Center files it on its own. The session's own ideas go without the flag; a process or harness ask goes `--kind harness` without it (phase, pm and quick-fix `SKILL.md`).
- **Older Pal Center.** A new **Until Pal Center and CI catch up** row: before 0.30.0, or `extend` exiting 2, no `extend` and no `--owner-words`, said once. pal-center#281 (`extend` and the `EA` key) stays open.

## 1.21.0 — 2026-12-03

Ten harness notes (ai-workshop#186 to #195), all raised in Pal Center, most from its phase 028, which ran on 1.12.1. The design is `doc/specs/2026-12-03-harness-1.21.0-design.md`. One new command, `pal-harness runner check`, and one new optional phase-state key, `parked:`. No project's pin is bumped. The `upgrade` command and automatic re-pin move to 1.22.0.

- **The repo's own typecheck** (#187, #189). TypeScript checks run the repo's `npm run typecheck`, never a bare `tsc --noEmit` or `npx tsc`, which reads only the root `tsconfig.json` and skips the test project (Pal Center found a test type error only in CI). A repo without the script adds `"typecheck": "tsc -b"` when `tsconfig.json` has `references`, else `"typecheck": "tsc --noEmit"`; briefs and plans name it (`workflow.md` **Check before every push**, the `devops_cicd.md` stage table, `nextjs_web.md`, `react_native.md`, `build.md`, `review.md`, `staging-test.md`, `subagents.md`, quick-fix `SKILL.md`, `templates/plan.md`).
- **New `pal-harness runner check [--dir <runner folder>]...`** (#188, #189). Finds each GitHub runner service on this PC (`reg query`, Windows) and checks that its folder's `.env` puts Git Bash first on `PATH`, with no byte-order mark; otherwise it prints the owner's fix (an admin PowerShell block). Exit `0` fine or no runner, `1` a runner needs the fix, `2` usage.
  - **Runner preflight**: before a phase's first push that starts CI, the session runs it and logs `runner check: N runners, Git Bash first`; exit 1 is an owner handover and the push waits (`devops_cicd.md` **One runner, one queue** step 3, `build.md` section 6).
  - The **Two jobs at once** block now writes `C:\actions-runner-2\.env` without a BOM and restarts the `pal-pc-2` service, then the session runs `runner check` (Pal Center PR #254's daemon job ran the WSL launcher without it).
  - `templates/ci.yml`'s Windows job comment starts with a **Git Bash check** step that fails with `bash is not Git Bash` on a runner without it.
- **Parked phases** (#190). Optional `parked: {since: <RFC3339>, reason: "<one line>", until: "<optional>"}` in `phase-state.yaml`: `since` and `reason` required, both lines single; `pal-harness check` and `ParsePhaseState` accept it, and `check --reader` warns for a reader older than 1.21.0. The session writes it when the owner parks a phase, keeping `waiting_on_owner`; Resume and a `/pm` start remove it (`unparked`). A parked phase does not block the next card, and `/pm`'s note lists it as Parked, never under Waiting on you. The UAT-queue and uat-at-end parks do not write it. Pal Center F-045 shows it once it pins 1.21.0 (phase `SKILL.md` **Saved state** and **Resume**, pm `SKILL.md`, `templates/phase-state.yaml`).
- **One heavy Go package at a time** (#191). A package over 2 minutes last time, or one low memory cut before, is heavy: every controller Go run runs each heavy package alone, `pal-harness mem` before it, then the light rest together, logged `go heavy: <package> alone (<N>s)` (`testing.md` **One heavy package at a time**, `subagents.md` item 7, `devops_cicd.md` step 4, `build.md`, `review.md`).
- **Mock and typecheck commands as the practice writes them** (#193). The single-interface mockery line (`--all=false --dir`) has been in `go_api.md` since 1.11.1; the plan template now spells it out, and new `pal-review-plan` harness-list item 21 makes a bare `tsc` or a `mockery --name` without `--all=false --dir` major (`templates/plan.md`, `plan.md` item 5).
- **Re-reviewers get the prior report** (#194). Every re-review is briefed with the prior review report(s) and the fixer's report; a claim that something is missing or wrong quotes the report line or the `file:line`, or the session drops it, logged `re-review claim dropped: no quote` (`review.md` section 4, `subagents.md` section 3 item 14).
- **QA fakes** (#186, #192). A missing fake that would leave more than half of one feature's QA steps `owner test only` is extended in the plan's QA-copy task; a smaller gap is filed once (`qa.md` section 2, `plan.md` item 17). Two Pal Center issues ask for fake trusted session folders or a fake start path, and a fake GitHub with card moves, card creation times and issue creation.
- **Implementers and background runs** (#195): already in 1.17.0 (#149, #155: no background work, `timeout 580`) and 1.19.0 (#170: the Bash tool's ~180 s move to the background; a slow package left to the controller). The value stays `timeout 580`; `timeout 520` is for CI watches only. No change.

## 1.20.0 — 2026-12-03

Ten harness notes (ai-workshop#176 to #185): two raised in Lim Family Password Vault, five in Essential Traveller Planner, three in Pal Center. The design is `doc/specs/2026-12-03-harness-1.20.0-design.md`. One new command, `pal-harness secret check`, and a change to `pal-harness utf8`. No phase-state field changes. No project's pin is bumped. The `upgrade` command and automatic re-pin move to 1.21.0.

- **New `pal-harness secret check --file <path> [--url] [--scheme <s>[,<s>]]... [--port]`** (#176). Checks a secret value saved in a file before it is stored. It refuses an empty file, a byte-order mark, any whitespace (a line break at the end included, since `--data-file` stores every byte), a control or non-ASCII character, and with `--url` a missing scheme, host or port, a scheme not allowed, or stray text. It names the fault and its character position, never the value. Exit `0` ok, `1` refused, `2` usage.
  - An owner step that stores a secret saves the value in Notepad to `%TEMP%\secret.txt`, runs the check, stores the file only on success (`&&`), then deletes it. The session's check after it confirms the newest enabled version is the expected one: `secret <name>: version N is latest, as expected` (`devops_cicd.md` **Owner handovers**, `templates/plan.md`, `plan.md` item 15).
- **Owner steps in Command Prompt** (#177). Every owner-run block names its shell, `Command Prompt` by default (`admin PowerShell` only where needed), never mixed and never with a Git Bash-only command (`tr`, `tail`, `od`, `base64`, `$HOME`). The session's own commands stay in Git Bash. New `pal-review-plan` harness-list item 20: an owner block with no shell, a Git Bash-only command, or a secret stored without `secret check` is major (`devops_cicd.md`, `plan.md`, `templates/plan.md`).
- **Bot PRs start their own CI** (#178). The rule existed (**Bot PRs get CI**); etp-mobile's drift workflow got its dispatch step on 2026-11-25, after #102. `templates/ci.yml` now ends with the step to copy. **Bot PRs first** reads the workflow that opened each bot PR and adds a missing `gh workflow run ci.yml` step (`bot workflow: dispatch step added`); a latest run ending `action_required` is closed and reopened like one with no checks (`build.md` section 2, `devops_cicd.md`).
- **The owner's test servers are protected** (#179). During a staging test, or whenever the owner says they are testing, the servers the owner tests on are named in the log (`protected: <name> <port or container>`) and never stopped to free memory unasked: the session frees its own things first, then asks in one line or runs with the low-memory line (`devops_cicd.md` **Free memory** step 2, `staging-test.md` section 3).
- **Go on a Windows PC** (#180). No cgo: local `go test` drops `-race`, logged `race: CI only (no cgo here)`; CI keeps it. A CRLF checkout lints the committed tip in a temporary LF worktree (`git -c core.autocrlf=input worktree add --detach "$TEMP/lf-<repo>" HEAD`), logged `lint in LF worktree` (`go_api.md` **On a Windows PC**, `workflow.md`).
- **A merge that landed during a GitHub outage** (#181). A PR left open and dirty after a failed or timed-out `gh pr merge`: `git merge-base --is-ancestor <PR head> origin/<base>`; when the merge landed, the PR and its issues are closed with a "Merged as <sha>" comment, never merged again, logged `outage merge: PR <n> closed, merged as <sha>` (`devops_cicd.md` **Waiting on CI and merging**, a row in the phase `SKILL.md`).
- **`pal-harness utf8` tells binary files like git** (#182). A file is binary, and never reported, with a NUL byte anywhere (not only in the first 8000 bytes), a binary extension (`.pdf`, images, fonts, archives, `.apk`, keystores, media, office files, `.sqlite`, `.wasm`, `.exe` and more), or `.gitattributes` marking it `binary` or `-text`. A test PDF needs no forced NUL byte. A text file with a NUL past 8000 bytes is now skipped as binary.
- **Unconfirmed fixes stay open** (#183). A bug fix with no test that reproduced the fault before it is logged `fix: unconfirmed (<why>)`; its PR says `Refs #N`, the issue gets the `unconfirmed` label and a comment, and the owner's test list gets a `First real use:` step. The owner closes the issue once it passes (`workflow.md` **Unconfirmed fixes**, quick-fix `SKILL.md`, `templates/signoff-pr.md`).
- **CI-scaled waits** (#184). **Startup waits** becomes **CI-scaled waits**: Testing Library's `findBy*` and `waitFor` take one `asyncUtilTimeout` from the Jest setup (5 s in CI, 1 s locally), never a per-call literal. `make test` passes `-timeout $(TEST_TIMEOUT)`, `TEST_TIMEOUT ?= $(if $(CI),20m,10m)`, and `templates/ci.yml` says so (`testing.md`, `go_api.md`, `nextjs_web.md`, `react_native.md`).
- **The QA seeder uses the real checks** (#185). It saves each sample through the checks real input passes, so a bad sample fails at seed time; a task that adds a QA seed tests that a bad sample fails the seeder (`qa.md` section 2, `plan.md` item 17). A Pal Center issue asks its seeder to do this.

## 1.19.0 — 2026-12-03

Ten harness notes (ai-workshop#166 to #175): seven raised in Pal Center, three in Lim Family Password Vault. The design is `doc/specs/2026-12-03-harness-1.19.0-design.md`. One new command, `pal-harness stack up`. No phase-state field changes. No project's pin is bumped. The `upgrade` command and automatic re-pin move to 1.20.0.

- **Living diagrams** (#166). An **operation** is anything a person or a job starts that crosses parts: a screen action that calls the daemon or the API, a job, a CLI command. Each has one `doc/diagrams/<operation>.mmd`, named in the owner's words.
  - The spec keeps drawing its proposals in `specs/NNN-slug/diagrams/`, the phase's record.
  - At close-out, before the close-out PR, the phase draws or updates the `doc/diagrams/` file of every operation it added or changed, matching what was built, and logs `diagrams: N drawn, M updated`. A quick fix that changes an operation's flow updates its diagram (`product_docs.md` **Living diagrams**, `workflow.md`, `ship.md` section 6, quick-fix `SKILL.md`, `templates/spec.md`).
- **A monthly Knowledge check** (#166). New **Standard chores** in `chores.md`, approved once by the owner for every active project: the next `/pm` or pickup creates a missing card once and says so. **Knowledge check** (`Every: month`) compares the operations the product runs with `doc/diagrams/` and `doc/infra.mmd`, draws what is missing or outdated in one docs-only quick fix, and files what it cannot work out as backlog issues (`chores.md` section 4, pm `SKILL.md` rung 1).
- **Codex reviews a clean tree** (#167). No Codex run (spec, code, uiux, a re-check) starts while a mutation check may be editing that repo's worktree. When they must overlap, Codex reviews a detached snapshot of the pushed commit in the temp folder (`codex on snapshot <sha>`), or the session waits (`codex waited for mutation checks`). A Pal Center issue asks for `pal-review --rev <sha>` (`workflow.md` **A clean tree.**, `review.md`, `spec.md`).
- **QA waits for other test runs** (#168). The session never starts a QA run while an agent it dispatched is running tests; it waits for that agent's report, then `mem --wait 9m`. An implementer runs its `QA checks:` after its other test runs end. A QA run the 580 s `timeout` ends (exit 124) while memory is under 2 GiB is a run cut short by low memory, re-run, never a failure (`qa.md`, `devops_cicd.md`, `subagents.md`).
- **Spec calls agree** (#169). Before the Codex doc review, each pair of calls in **Contract** that refer to each other is checked for the same names, fields, status codes, order and caller; the log says `calls cross-checked: N pairs, M fixed` (`spec.md` gap check, `templates/spec.md`).
- **Slow Go packages in the plan** (#170). A task's test command is written into the plan as an agent will run it: a package over 2 minutes last time as `timeout 580 <command>`; one over 6 minutes split up front (`-run '<its tests>'`, the whole package left to the controller's group run). Missing is a major plan finding, harness-list item 18 (`testing.md`, `plan.md`, `templates/plan.md`, `pal-review-plan`).
- **The plan's self-check** (#171). **Before the review** has thirteen lines. New: each generator's files read from the generator itself; each **Values from data:** source looked up; each gate row's hits on the current tree explained. `pal-review-plan` check 23 reads all thirteen (`templates/plan.md`, `plan.md` item 20).
- **Fakes for outside tools** (#172). An outside tool a feature drives (adb, docker, gh) has a fake first on the QA copy's PATH; until then its steps are `QA: owner test only (no fake <tool>)` (`qa.md`). A Pal Center issue asks for a fake `adb` shipped with `qa:start`.
- **New `pal-harness stack up [--file <compose>]... [--keep <port>]... [--devices <path>] [dir]`** (#173). Starts a local Compose stack past a host port held outside it (`my-redis` on 6379): the port is dropped from the host for the run in a temp override file (`!reset` or `!override`, port lists only), named in one line, and a port the phone needs (`doc/devices.yaml` `ports:`, `--keep`) stops it with exit 1 first. Metro starts as `env -u CI npx expo start`, so an inherited `CI` never turns file watching off (`devops_cicd.md` **One stack per folder**, `staging-test.md` section 3, `react_native.md`).
- **The app id and the phones come from the repo** (#174). Each pre-flight reads the app id from `npx expo config --type public --json` (`android.package`, with the variant's env) and the phones from `doc/devices.yaml` and `pal-harness adb`, never from session notes or memory, and names each value's source (`staging-test.md` section 3, `react_native.md`).
- **Production secrets are the owner's** (#175). Every production secret change (add, disable, destroy or rotate a version, set a new secret) is an owner-run step with a placeholder for the value and the check the session runs after, never a session task; a session task that changes one is a major plan finding, harness-list item 19 (`devops_cicd.md` **Owner handovers**, `plan.md` item 15, `templates/plan.md`).

## 1.18.0 — 2026-12-02

Ten harness notes (ai-workshop#156 to #165), all raised in Pal Center. The design is `doc/specs/2026-12-02-harness-1.18.0-design.md`. No new command and no phase-state field changes. No project's pin is bumped. The `upgrade` command and automatic re-pin move to 1.19.0.

- **Plans sized before they are written** (#158). The spec stage counts tasks per feature plus the fixed ones (QA copy, reports, version bump, session-0 run). The spec's summary says `Size: about N tasks`, and over about 11 tasks or a day, question 1 proposes a split. The plan stage re-counts before writing in full and asks once (`kind: questions`) only when the count is now over 11. Parts (over 8 tasks) stay (`spec.md` section 3, `plan.md` **Size first**, `templates/spec.md`, `pal-review-plan` check 4).
- **Three more plan-review items** (#157), from Pal Center phase 033's round-1 majors. New `pal-review-plan` check 26 **Writes that others share** and harness-list items 15 to 17, each a major when missing (`plan.md` item 9):
  - **Save order:** a save in several parts names what is written last. A part that can fail outside the app and any done marker come last, with a test that a failing last part keeps the earlier ones.
  - **Other projects:** a per-project feature says what happens for every other project.
  - **Shared files:** a file such as `.env` has every writer listed, and writes go through the one checked writer.
- **A checklist before the plan review** (#165). **Before the review** has ten lines. The new ones: each spec feature's tasks; where the spec fixes each owner-facing name (one it does not fix is an owner question first); the QA copy's changes in their own task. `pal-review-plan` check 23 reads all ten (`templates/plan.md`, `plan.md` item 20).
- **Fixers prove each fix** (#163). The implementer report's new **Findings fixed** section has one line per finding: `<finding N>: <test name>, RED <failing line> → GREEN`, or `no test: <why>` for a wording or style fix. The re-review checks that list first, and a finding missing from it goes back (`templates/implementer-report.md`, `review.md` section 4, `subagents.md` sections 1 and 2).
- **Screenshots for layout fixes** (#159). A **layout fix** (overflow, wrapping, clipping, alignment, a box's size or position) attaches screenshots after the fix at the narrowest supported width, at 1280 px and at the width the finding names, plus `pal-harness measure` lines on web. A fix without them goes back to the fixer (`review.md` section 4, `subagents.md` section 1, the report template).
- **Stage names listed** (#160). The phase skill's **Saved state** lists the allowed `stage:` and `waiting_on_owner.kind` values. It is `signoff`, never `sign-off`, and QA is the `qa:` key, not a stage. A content test keeps the list equal to `pal-harness check`'s.
- **The QA summary is written by the session** (#156). An agent running the QA steps writes no file and returns the `summary.md` table. The session writes `qa/summary.md` from it and logs `QA summary written from the agent's table` (`qa.md` section 2 step 5).
- **Steps the QA fakes cannot walk** (#161). The spec marks them `QA: owner test only (<reason>)`, and QA records them `owner test only`, neither a pass nor a failure (`spec.md`, `templates/spec.md`, `qa.md`). A Pal Center issue asks its QA fake Claude to draft by capture kind.
- **A stale Loading frame** (#162). A QA step is judged only on a screenshot that shows its landmark. A Loading frame alone never passes or fails a step (`qa.md` step 4).
- **Memory before every QA run** (#164). Most of this shipped in 1.17.0 (#147). New here:
  - every QA run, a task's `QA checks:` included, starts with `pal-harness mem --wait 9m`;
  - a run Claude Code itself stops for low memory counts as cut short and re-runs on its own, never an owner stop (`devops_cicd.md`, `qa.md`, `subagents.md` item 10).

## 1.17.0 — 2026-12-02

Ten harness notes (ai-workshop#146 to #155), all raised in Pal Center, six of them from phase 034's retro. The design is `doc/specs/2026-12-02-harness-1.17.0-design.md`. No new command and no phase-state field changes. No project's pin is bumped. The `upgrade` command and automatic re-pin move to 1.18.0. Four of these rules existed in 1.12.1, the version Pal Center ran phase 034 on, and still failed once there; they are now checkable.

- **Link fixes proved on real links** (#146). A **link fix** is a fix for a major or critical finding, from any reviewer, where a path can leave its root or a link or junction is followed out of it.
  - Its round adds real-link tests (`testing.md` **Link tests.**): the root itself a junction, still accepted; a junction inside pointing out; a symlink inside pointing out; a target that is itself a link; a plain path, still passing.
  - Junction cases always run on Windows. A symlink case may skip locally, never in CI.
  - The round is done only after a scoped re-review of the fix diff by the raising reviewer and `pal-review-security`, logged `scoped re-review: <reviewers>: <verdict>` (`review.md` section 4, `build.md` section 3, `review-security.md` check 10).
- **The QA run and low memory** (#147). The QA run (`harness.qa_command`, the `QA checks:` command) is on the **Free memory before heavy runs** list. A QA run cut short re-runs once, without asking, only its unfinished steps with one worker (`--last-failed --workers=1`), logged `low memory: QA re-run N steps` (`devops_cicd.md`, `qa.md`).
- **golangci-lint's timeout scales in CI** (#148). `.golangci.yml` sets no `run.timeout`; `make lint` passes `--timeout $(LINT_TIMEOUT)`, `LINT_TIMEOUT ?= $(if $(CI),15m,5m)`; the lint action passes `args: --timeout=15m`. A red `Timeout exceeded` with no issue is re-run once (`gh run rerun --failed`), logged `lint timeout: re-ran`, not a fix round (`go_api.md`, `devops_cicd.md` **Lint timeout.**, `testing.md`, `templates/ci.yml`).
- **No stray background work** (#149, #155). The brief bans `run_in_background`, Monitor and background waits: a command that may pass 2 minutes runs as `timeout 580 <command>`, a long wait as `timeout <N>` in the foreground.
  - The report's line is `Background work: none moved to the background`, or one line per task with how it ended.
  - The controller sends back a report without it, and stops a stray with TaskStop, logged `stray background work stopped: Task K <id>` (`subagents.md` sections 1 and 2, `templates/implementer-report.md`).
- **Whole-list saves** (#150). New `pal-review-plan` check 25 and harness-list item 13: a feature that changes which rows count lists every save that writes the whole list back (Pal Center: Pickup, Budget, workstation), each with a test that it keeps the row's stored settings; missing is major (`plan.md` item 9).
- **Gates and guard tests that can fail** (#151). Each **Gate dry-runs** row and each **Guard tests:** entry names its RED-by-mutation step: the break in the state the task runs it in (`git grep --untracked` for a new file), the command, the failing output. Missing is a round-1 major (`review-plan.md` check 14 and harness-list item 14, `plan.md` item 10, `templates/plan.md`).
- **Editor warnings can be stale** (#152). A `workflow.md` line every session reads: `go build`, `go vet`, `tsc --noEmit`, `cargo check` and the tests are the truth (`subagents.md` section 4 points to it).
- **The first QA screenshot waits for a landmark** (#153). The QA warm-up and each step's first capture wait for a visible landmark, never a fixed delay or network idle (`qa.md` step 3). `templates/screens.spec.ts` takes a `ready` selector per page (default `main`) in place of `networkidle`.
- **The QA copy and the owner's folders** (#154). The task reviewer's check 13 asks where the QA copy writes for code that writes to Downloads, Documents, Desktop, Pictures or the home folder; a write to the owner's real folder is major. The QA environment redirects those folders (`subagents.md` section 3, `qa.md` section 2).

## 1.16.0 — 2026-12-02

Ten harness notes (ai-workshop#136 to #145): one raised in Ellovia Account, four in Personal Portfolio, five in Lim Family Password Vault. The design is `doc/specs/2026-12-02-harness-1.16.0-design.md`. No phase-state field changes. No project's pin is bumped. The `upgrade` command and automatic re-pin move to 1.17.0.

**Release order.** The new flow override `uat-at-end` is refused by older harness manifests, and Pal Center reads `project.yaml` with harness 1.9.0. Move Pal Center's dependency to 1.16.0 and ship it **before** any project sets `uat-at-end`.

- **One test at the end of a Company-mode run** (#145). New flow override `uat-at-end` and `skills/phase/references/uat-at-end.md`. While Company mode is on:
  - each phase's sign-off merges on its own (no `[HUMAN GATE]`) and the phase parks on `staging` untested (`held for the final test`, no `waiting_on_owner`); its session ends and the next approved card starts;
  - when `Approved to run` is empty and every other live phase is held or done, one session opens one final test of every held phase's steps (one environment, one message, results per phase), then one promotion to `main`, each phase's close-out, and the held store and OTA releases' handover.

  `manifest` refuses it beside `no-owner-test` or `uat-queue`; `pal-harness check` skips its staging-test wait finding under it (phase `SKILL.md`, `signoff.md`, `staging-test.md`, `ship.md`, `qa.md`, `company-mode.md`, pm `SKILL.md`, `ssot_standard.md`).
- **New `pal-harness screens`** (#137, #141). Web: full-page screenshots in the installed Chrome or Edge over the DevTools protocol, at any width and in light and dark, with no Playwright. Android: `--serial <id>` takes each screen in `doc/screens.yaml` (deep links) in light and dark through adb and sets the theme back. Both refuse a one-colour capture with exit 1 (`testing.md` **Screenshots**, `react_native.md`, `review.md` section 1 item 6).
- **The Node report command** (#137). New `templates/reports.mjs` (preflight, report steps one after another, `n/a: <reason>` for a step with no tooling); a Node-only repo without `npm run reports` adds it as its first phase's task 1 (`testing.md`).
- **Shared local state** (#136). `devops_cicd.md` **One stack per folder**: no fixed Compose project name, host ports from env vars with a default, no fixed paths outside the repo. `pal-review-code` check 13 and the task reviewer rate a breach major.
- **`retest` only after a result** (#138). A fix before any result leaves a feature `not-tested`, and `pal-harness check` reports `retest needs a result (results is empty)` (`staging-test.md` section 5).
- **Test-step addresses** (#139). Each web step names its address; the spec stage checks existing pages, `pal-review-plan` check 24 matches the building task's address, and before the sign-off PR `pal-harness measure --text "<words>"` checks each step on the branch's build: `step check: N of N addresses and words match` (`spec.md`, `templates/spec.md`, `signoff.md` section 1). New **`measure --text`** exits 1 when a page does not show the words.
- **Every press kept** (#142). With Pal Center's runs, `doc/features.yaml` results are copied from them, one entry per press; a re-run never replaces the first (`staging-test.md` section 4).
- **New `pal-harness adb allow --package <id>... [--write]`** (#143) writes the phone commands (`pm clear`, `force-stop`, `reverse`, `adb connect`, `adb devices`) into `.claude/settings.json`, keeping the rest of the file (`react_native.md`).
- **The build under test** (#144). New **`pal-harness adb --package <id>`** prints each phone's installed build; the pre-flight proves each phone loads the code under test (`loads Metro` or `loads update <id>`) or installs, publishes or tells the owner first (`react_native.md`, `staging-test.md` section 3).
- #140 (Codex 403 outage) was already in 1.15.0: access failures are not retried and Codex is skipped once for the phase; `pal-review health` is pal-center#282.

## 1.15.0 — 2026-12-02

Ten harness notes (ai-workshop#126 to #135): five raised in Lim Family Password Vault, five in Ellovia Account. The design is `doc/specs/2026-12-02-harness-1.15.0-design.md`. No phase-state field changes, so the installed Pal Center reads 1.15.0 phase state as it reads 1.14.0. No project's pin is bumped. The `upgrade` command and automatic re-pin move to 1.16.0.

- **The paired speed check uses the median of the pair ratios** (#126). Each pair gives a ratio, new p95 over old p95. A slowdown counts when the median ratio is above 1.20 and the median difference is over 2 ms. Outlier pairs (more than 1.5× off the median) are named in `summary.md` and stay in the median. A flagged call is re-run alone, 5 pairs after `cpu --wait`, never a whole second sitting (`testing.md`, `review.md`, `review-tests.md`, the summary and sign-off templates).
- **First-run permissions** (#127). A new `react_native.md` section:
  - the app keeps its own `permission.<name>.asked` flag, since Android 13+ reports a never-asked permission as `denied`;
  - it re-reads the permission when the app comes back to the foreground;
  - every permission feature's test script covers the first run, allowed from Settings and blocked from Settings before sign-off (`templates/spec.md`).
- **Owner handovers for cloud set-ups** (#128):
  - they start with a branch check;
  - they name the shell above each block (Git Bash by default, admin PowerShell only where needed, never mixed);
  - they list **Console prerequisites** (terms, billing, APIs) before the first `apply`.

  See `devops_cicd.md`, `templates/plan.md` and `plan.md` item 15.
- **New `pal-harness job start --log <file> [--dir .] -- <command>` and `job wait [--for 9m] [--tail 20] <file>`** (#129). A native build or `npm ci` that passes 9 minutes runs detached with a log and an exit file, outliving the Bash call. The session waits in the foreground in 9-minute slices: exit 0 done, 1 failed, 3 still running, 4 killed. Such a build needs `mem --min 4GiB`, and an exit 4 is a run cut short by low memory (`devops_cicd.md` **Long builds.**, `testing.md`).
- **Codex down** (#130, #134). A Codex exit 4 naming 401, 403, the models cache, a login or a quota is not retried. `all: failed (<reason>)` goes into `codex.skipped` once, and the rest of the phase skips Codex. Other failures keep "retry once". A Pal Center issue asks for `pal-review health`, which sessions will run at phase Start and Resume once it ships (`workflow.md`, `review.md`, `spec.md`, quick-fix `SKILL.md`).
- **A pinned library's spec version** (#131). A new plan-template task field, **Spec version:**: the spec version a pinned UI or doc library must support (`OpenAPI 3.1`), proved by rendering the project's real file.
- **The teardown names what it leaves** (#132). Before staging is torn down, the message lists the owner-run test volumes and data left in place, each with its remove command. A refusal on one of them is not a stuck alert (`ship.md` section 3).
- **`pal-work extend`** (#133). `pal-work` gets the project key in lower case. pal-center#281 now also asks for any open card state (phase `SKILL.md`).
- **The test script after a fix wave** (#135). After a task's fix round, a review round or a fix now, the session runs the affected test scripts' command steps word for word before the re-review. The log line is `test script: N commands run, M not run (phone/owner)` (`build.md` section 3, `review.md` section 4, `staging-test.md`).

## 1.14.0 — 2026-12-02

Ten harness notes (ai-workshop#116 to #125): four raised in Lim Family Password Vault, six in Personal Portfolio. The design is `doc/specs/2026-12-02-harness-1.14.0-design.md`. No phase-state field changes, so the installed Pal Center reads 1.14.0 phase state as it reads 1.13.0. The `upgrade` command and automatic re-pin move to 1.15.0.

- **A gap check before each Codex doc run** (#116). Before the first run and each re-run, the session reads its spec against four lists and logs `gap check: N filled` (`spec.md` section 4):
  - numbers: every limit, count, size and time has a value and a unit;
  - names: every screen, button, field and message has its exact words;
  - states: empty, loading, error and offline, and each status's moves;
  - empty cases: none, one and many, a missing optional field, the first run.

  A Pal Center issue asks the `doc` prompt for every gap in one round.
- **The phase number is the one decided** (#117). **`pal-harness spec new`** treats a `docs/NNN-*` branch with no `specs/NNN-*/phase-state.yaml` as pre-made. When one alone would raise the number, it writes nothing and exits 1, naming the branches and both numbers. The new **`--number NNN`** uses a number, refused when a spec or a phase in flight holds it. The phase Start passes the number a decision in `doc/decisions.md` names; with none, it asks the owner, the next free number recommended (phase and quick-fix `SKILL.md`).
- **Every comment before drafting** (#118). The spec stage reads every comment on the lead card's issue, the bundle issues and their parent. An owner comment promising input not yet given (boards, a baseline) is a question before drafting: wait for it, or draft without it (`spec.md` section 1).
- **New `pal-harness measure [--widths 320,360,768,1280] [--select <css>]... <url>...`** (#119). It loads each page in the installed Chrome or Edge, headless, in a frame of each width, with no Node or Playwright in the project. It prints `scrollWidth` against `clientWidth`, the elements that stick out, and each `--select` element's box and right gap; exit 1 on overflow. The Render check uses it (`testing.md` **Measurements**, `templates/plan.md`, `plan.md` item 19).
- **The plan's self-check** (#120, #125). A new **Before the review** section in the plan template is filled before the plan review, each line answered with task numbers or `n/a: <why>`:
  - test-script steps and Existing behaviour items, each with its evidence (a test, a named screenshot or a measured value);
  - the repo's gates by name;
  - migrations, with their up and down tests;
  - generated files, made in their source's task before the tests that use them;
  - test first in every task;
  - the earlier majors and the harness list.

  `pal-review-plan` gets the test script, the gate list and the section up front. Its check 23 makes a missing section, or a line marked done that is not, a major finding (`plan.md` item 20 and section 3).
- **The auto-promote offer** (#121). At close-out, a project without `auto-promote` and with no decision on it gets one question in the done message, when the last two phases' sign-off and ship PRs all merged within 15 minutes of opening, unchanged. A no is never asked again (`ship.md` section 6).
- **Outside this phase** (#122). A finding in a file the phase did not change, and not caused by its change, is never fixed in the phase. It goes to the backlog or `doc/later.md` and the sign-off PR's **Outside this phase** line. A round whose only new findings are outside does not count toward the 3-round limit. Before each Codex `code` and `uiux` run the spec lists `### Changed in this phase`. `pal-review-code` and `pal-review-ui` list such problems under `## Outside this phase` (`review.md`, `templates/signoff-pr.md`). A Pal Center issue asks the same of the Codex prompts.
- **A card that cannot stand alone is bundled at the claim** (#123). `/pm pickup` rungs 2 and 3 check a card's needs before claiming. An open card that supplies the missing part joins the Bundle line; with none, the card goes to `Waiting on you` (pm `SKILL.md`). A Pal Center issue asks `pal-work extend` to accept the key in any case, to treat "already the lead" as success and to say what to fix when there is no work view (#124).

## 1.13.0 — 2026-12-02

Ten harness notes (ai-workshop#106 to #115), all raised in Lim Family Password Vault. The design is `doc/specs/2026-12-02-harness-1.13.0-design.md`. No phase-state field changes, so the installed Pal Center reads 1.13.0 phase state as it reads 1.12.1. The `upgrade` command and automatic re-pin move to 1.14.0.

- **Ultracode by default** (#106). New `skills/phase/references/workflows.md`:
  - When it runs: once the plan is approved, in every phase (never a quick fix).
  - Which tasks: each task runs as a workflow (build, review from several angles with each finding checked, a fix loop of up to 3 rounds) unless it drives the phones or emulator, waits for the owner, shares a running stack with another task, or edits the same files.
  - The split is said in one line: `Workflow: Tasks 1–5, 7 · in session: 6 (drives the phones), 8 (waits for you)`.
  - The whole-branch review's Claude reviewers run as one workflow; Codex stays on `pal-review`.
  - The implementer report, the Gate 1 commit-order check and the ledger's Gate 3 line still apply.
  - The new flow override `no-ultracode` turns it off (`SKILL.md`, `ssot_standard.md`, `manifest`).
- **The report command carries its Windows settings** (#107). The script sets `TESTCONTAINERS_RYUK_DISABLED=true`, `GOTOOLCHAIN=local` and the `go.mod` toolchain first on PATH. A script that lacks them runs once with them in front, logged, and the next plan moves them in (`testing.md`, `review.md` section 1).
- **A parked phase keeps its test setup** (#108). Under `uat-queue`:
  - the stack, Metro and the test build stay up while 2 GB are free;
  - the park's log entry and the queue message give `Rebuild: <one command>`;
  - the combined test reuses a healthy stack, or runs that command against the newest `origin/staging` (`staging-test.md`).
- **Emulator screenshots before the reviewers** (#109). A React Native phase that changed a screen captures each one with `adb exec-out screencap -p`, light and dark, into `screens/`, so Codex `uiux` and `pal-review-ui` run. A skip needs the owner's OK (`review.md` section 1 item 6, `react_native.md`).
- **Size targets for visual assets** (#110), with the new **`pal-harness bounds [--bg <#rrggbb>] [--tolerance 8] <file.png>`**. A splash, icon or mark step states a size target. The render check measures the box of non-background pixels against it (`templates/spec.md`, `templates/plan.md`).
- **The owner's prototype is the build target** (#111):
  - the spec's **Prototype:** line names it;
  - the plan has a compare task after each covered screen;
  - `pal-review-plan` check 22 and harness-list item 12 make a missing one major;
  - `pal-review-ui` compares with it.
- **A fix now puts the staging test back to waiting** (#112). The log keeps the original `since` and `link`, and the wrap-up restores `waiting_on_owner`. **`pal-harness check`** flags all of these together:
  - stage `staging-test`;
  - no `staging_test_done`;
  - no `waiting_on_owner`;
  - a bundle feature `not-tested` or `retest`;
  - none `fixing`.
- **A test answered in the session counts** (#113). The reply is recorded per step, with a note only on a failed step. The park is cleared and logged as `UAT answered in session: N pass, M fail`. A Pal Center issue asks its Test page to show the note box only on a failed step.
- **Compare before any branch delete** (#114). The compare is `git log origin/dev..<branch>`, `git diff --stat` and `git cherry origin/dev <branch>`. The delete uses `git branch -d`, never `-D`, and only when nothing is missing from `dev` (`workflow.md`, `ship.md` section 7, the pm skill).
- **Non-ASCII ranges from code points** (#115). The Write and Edit tools turn escape sequences into literal characters, so scripts build such ranges with `String.fromCodePoint(0x1F300)`, `chr(…)` or `rune(…)` (`devops_cicd.md`). **`pal-harness utf8`** (and so the CI gate) reports a script whose `[…]` range has two literal non-ASCII ends. After a re-pin, a repo holding one turns its gate red until fixed.

## 1.12.1 — 2026-11-25

Eight harness notes (ai-workshop#98 to #105), all raised in Pal Center. The design is `doc/specs/2026-11-25-harness-1.12.1-design.md`. Rule text and one new template: no new command and no state field, so the installed Pal Center reads 1.12.1 phase state as it reads 1.12.0. The `upgrade` command and automatic re-pin stay in 1.13.0.

- **One report shape for implementers** (#99, #100, #105). New `templates/implementer-report.md`, which every brief points to:
  - **Gate 1 — test first:** the failing test is its own commit (`Add failing test for <behaviour>`, tests and fixtures only), made before the task's code, with its RED lines by name;
  - **Gate 2 — green and lint**;
  - **Gate 3 — full test run:** `Full test run: <command>, foreground, exit <N>`;
  - at most 60 lines, ending `End of report.`, with nothing sent after it.

  The controller checks Gate 1 with `git log --name-only` (a code file in the test commit, or code before it, is a fix round), copies Gate 3 into sdd's ledger as `Task K: tests <command>, foreground, exit N`, and sends back a report with no Gate 3, a background run or no exit code. A report that repeats a section or runs past `End of report.` is a cut-off at once (`subagents.md` sections 1 and 2).
- **Seed-file evidence for "first message" steps** (#98). When the QA copy cannot open sessions (untrusted folders), a step about what a session receives first passes on the session's seed file, marked `evidence: seed file <path>` with the matching lines. The step stays in the owner's staging test (`qa.md` section 2, the spec template's test script).
- **Values from data** (#101). A task that builds text from data has a **Values from data:** line: each value's source field and type. `pal-review-plan` check 21 and harness-list item 11 make a missing or wrong source a major finding (`templates/plan.md`, `plan.md` item 14).
- **`/pm` opens with the automation summary** (#102). Right after `mode`, `/pm` and `/pm pickup` run `pal-work automation --project <key>` (Pal Center 0.27.0 or later) and open the note with its lines, as they are. Exit 5, no `Work CLI:` line or an older Pal Center skip it; exit 4 is retried once, then one line `Automation: could not read (exit 4: <its message>)` (Pal Center decision 110).
- **Two Windows jobs at once** (#103). An owner-run handover adds a second self-hosted runner, `pal-pc-2`, with the same label, and the queue line reads `CI queue: N runs ahead, R runners (about M min)` (`devops_cicd.md`).
- **Codex severities with precondition and likelihood** (#104). Each Codex major or critical carries `precondition:` and `likelihood:`, and a sub-second race in a command-only tool is never critical (`workflow.md` severity, `review.md` section 3). A Pal Center issue puts the same ask in the Codex prompts.

## 1.12.0 — 2026-11-24

Ten harness notes (ai-workshop#88 to #97), all raised in Pal Center, most from phase 026. The design is `doc/specs/2026-11-24-harness-1.12.0-design.md`. No phase-state field changes, so the installed Pal Center reads 1.12.0 phase state as it reads 1.11.1. The `upgrade` command and automatic re-pin move to 1.13.0.

- **New `pal-harness serve [--port 0] [--for 30m] <dir>`** (#97). It serves a folder read-only on `127.0.0.1` for the browser tools, which refuse `file:` URLs. Dot paths (`.git`, `.env`, `..`) get 404, and it stops by itself after `--for` (at most 2h). QA evidence pages and screenshot folders open through it (`qa.md` section 2, `testing.md`).
- **Expected vs got** (#91). `retro.md` opens with an `expected:` list: each Summary point 3 line, test-script step or What to expect now line (`summary 3`, `F-NNN step N`, `F-NNN expect N`), marked `met`, `partly` or `missed` with its evidence, and a `why` for the last two. The body counts them. `pal-harness check` validates the list in every `specs/*/retro.md` that has front matter (`templates/retro.md`, `pal-retro`).
- **The owner's decisions reach Codex's code review** (#88). Before each code run, spec.md's Out of scope ends with `### Settled by the owner` (the phase's `doc/decisions.md` entries), and the run passes `--spec`. A Codex finding that only re-raises a settled decision is none, listed as `Codex <id>: settled by decision N` (`review.md` sections 2 and 3, quick fix). A Pal Center issue names the decisions in the code prompt.
- **QA checks inside the task** (#89). A task that changes QA sample data or a screen runs the project's `QA checks: <command>` (its `CLAUDE.md` line; the plan adds it when missing) before it is done (`build.md` section 3, `subagents.md` item 10, `plan.md` item 17, the plan template).
- **Pickup takes accepted feedback** (#90). `/pm pickup` gets rung 5: the Feedback board's `Accepted` column, run as a quick fix or moved to `Needs info` with a one-line comment. "Nothing qualifies" is rung 6.
- **Long Go runs stay in the foreground** (#92). Every full local Go run is `timeout 580 <command>`. A run over 6 minutes last time is split up front (the slowest package alone), and exit 124 splits it (`testing.md`, `subagents.md`).
- **`wire.go` edits need `make wire`** (#93): the `wireinject` build tag means the app runs `wire_gen.go`'s copy (`go_api.md`). The one-mock command with `all: true` was already in 1.11.1.
- **A follow-on rule lists every case** (#95): an Appendix rule that follows another feature's rule or a decision lists each case, ending `cases: N of N` (`templates/spec.md`, `spec.md` item 10).
- **One runner, one queue** (#96). On the self-hosted runner the session counts the runs ahead before a push, logs `CI queue: N runs ahead (about 20 min each)` (not stuck), and pushes once per round (`devops_cicd.md`).
- `spec new` already branches from `origin/dev` since 1.10.0 (#94). Pal Center, pinned to 1.9.0, gets it with its re-pin.

## 1.11.1 — 2026-11-24

Ten harness notes (ai-workshop#78 to #87): one from LFPV, nine from Pal Center phases 026 and 027's retros. The design is `doc/specs/2026-11-24-harness-1.11.1-design.md`. Rule text only: no new command and no state field, so the installed Pal Center reads 1.11.1 phase state as it reads 1.11.0. The `upgrade` command and automatic re-pin stay in 1.12.0.

- **An unknown Company mode, said once** (#78). `pal-work mode` exit 4 is retried once, then counts as unknown, like exit 5. The session logs `mode: unknown (exit 4: <its message>); every stop waits for the owner` once at the start and repeats it only in the first owner-stop message (`company-mode.md` section 1). A Pal Center issue asks exit 4 to print its real reason.
- **Findings options show their blast radius** (#86). New `templates/owner-stop.md` for findings and questions pages: each option has `Does:`, `Also stops or hides:` (required when it widens a failure rule; `nothing else`, or `unknown: …`, which is never the recommended one) and `Cost:`. The phase `SKILL.md` and `review.md` section 3 point to it.
- **Codex wording findings are minor at most** (#83). A Codex doc finding whose fix changes no behaviour, contract, data or test script is fixed and listed in Calls I made as `rated minor` (`spec.md` section 4). A Pal Center issue puts the rule in the `doc` prompt.
- **The task reviewer traces every documented status code** (#79): for each route a task adds or changes, the line that returns each documented code and a test that reaches it. A code no path returns, or one with no test, is a major finding (`subagents.md` section 3).
- **RED evidence by name** (#80): the plan template's **Test first:** line and `plan.md` item 2 ask for the failing test names, never a count.
- **Pixel values rendered in the task** (#84): a UI task whose spec gives pixel values has a **Render check:**, a screenshot with sample data at `specs/NNN-slug/screens/task-K-<name>.png`, looked at before the task is done (`templates/plan.md`, `plan.md` item 19, `subagents.md` section 3).
- **Saves per item** (#85): a screen with several independent save buttons says so in its task, the brief says a late save never overwrites another item's value, and the task reviewer checks its test (`subagents.md` sections 1 and 3).
- **Subagents run only their own Go packages** (#82); the controller runs the full suite in package groups with `GOFLAGS=-p=1` after `pal-harness mem` (`subagents.md`, `testing.md`).
- **One mock with `all: true`** (#81): `go_api.md` gives `mockery --name <Interface> --all=false --dir <its package folder> --output mocks`, checked with v2.53.7.
- **Reviewer agent types missing** (#87): a general-purpose agent told to follow `.pal-harness/agents/<file>.md`, with that file's model, logged once as `agent fallback: …` (`subagents.md` section 5, `review.md` section 2).

## 1.11.0 — 2026-11-24

Ten harness notes (ai-workshop#68 to #77): one from Pal Center, one owner rule from the workspace, and eight from LFPV phase 012's retro. The design is `doc/specs/2026-11-24-harness-1.11.0-design.md`. No state field changes, so the installed Pal Center reads 1.11.0 phase state as it reads 1.10.0. The planned `upgrade` command and automatic re-pin move to 1.12.0.

- **Held store releases under Company mode** (#69). When `pal-work mode` says Company mode is on, or the mode is unknown, ship deploys the API and builds the store build from `main` as before, but holds the Play or App Store upload, store build registration or OTA update in `doc/releases/held.md` (new `templates/held-releases.md`). The held changes go out as one release when:
  - (a) all approved work is finished: `Approved to run` is empty and no other phase is `In flight` or `Waiting on you`. This is checked after every close-out and in every `/pm` or pickup run that finds nothing to claim;
  - (b) the owner asks.

  The handover starts `Release reason: (a) …` or `(b) you asked`, publishes the newest held build only, with one merged set of notes, and is never by default (`ship.md` section 8, `company-mode.md`, the pm skill's rung 5, `runbook-android-release.md`).
- **Chores that switch off** (#68): a card with `After run: off` moves from `Chores (Active)` back to `Chores` after its run, and any session moves a chore card back when the owner asks (`chores.md` section 2 step 4). PC's Harness notes card is Pal Center's to move once a batch's PR opens (a Pal Center issue).
- **Device-reset commands allowed once** (#70): each test phone's `adb -s <serial> shell pm clear <package>` and `am force-stop` are listed in the SSOT repo's committed `.claude/settings.json`. The first device test of a session asks once for missing entries.
- **Screen-capture protection** (#73): `react_native.md` covers apps with FLAG_SECURE:
  - reading screens with `uiautomator dump` (`screen text: uiautomator`);
  - a development variant with capture on;
  - a test PIN typed over adb, which the production build refuses, in place of a fingerprint.
- **Handovers** (#71, #72): every owner-run value gives its exact format and an example (`user:<email>`, a project ID). A Terraform handover lists `gcloud auth application-default login`, `terraform init -backend-config=…`, the plan and apply, and the project ID. Every `gcloud` call passes `--project <id>` (`devops_cicd.md` **gcloud and Terraform**, `templates/plan.md`, `plan.md` item 15, ship section 0).
- **Test summaries cite their sources** (#74): each `summary.md` line and claim ends with `[report]`, `[command, exit N]` or `[file:line]`. The session reads each claim against its source before the reviewers, and `pal-review-tests` check 11 makes a claim with no or a wrong source a major finding.
- **Jest exit `0xC0000142` on Windows** (#75) counts as a low-memory cut. After `pal-harness mem --wait 9m`, only the failed suites are re-run (`process-start failure: re-ran N suites`; not a fix round). The second time uses `--maxWorkers=1`, and a third is a real failure.
- **New `pal-harness cpu [--max 25%] [--for 10s] [--wait 0] [--every 30s]`** (#76) measures CPU use before the paired speed check: exit 0 quiet, 1 still busy, 2 unreadable. A speed check run while still busy is marked `CPU busy: N%`, and a slowdown it shows counts only after a re-run on a quiet CPU (`testing.md`, `pal-review-tests` check 5).
- **Stand down** (#77): every dispatched agent's brief says to send nothing after a stand-down. The controller stops a cut-off agent (stand-down, timeout, out of context, or a second repeated report) with TaskStop at once, ignores what it sends later, and takes the work over inline instead of dispatching a fresh agent (`subagents.md`).

## 1.10.0 — 2026-11-24

Ten harness notes raised in Pal Center (ai-workshop#58 to #67), from Pal Center phase 022's and 023's retros. The design is `doc/specs/2026-11-24-harness-1.10.0-design.md`. No state field changes, so the installed Pal Center reads 1.10.0 phase state as it reads 1.9.0. The planned `upgrade` command and automatic re-pin move to 1.11.0.

- **New `pal-harness minors <ledger> [--tag <tag>] [--task <N>]`** (#60). It lists sdd's deferred minors grouped by the tag set at triage (`Task K: minor (deferred) [carry]: …`):
  - `carry`, `final`, `later`, `issue`, then sdd's `parked` lines, then `untagged`, then a count of `fixed`;
  - exit 1 when a minor has no tag or an unknown one.

  The controller tags at triage (`subagents.md` section 2 step 5) and builds each Carry-over list with `--task K --tag carry`. `build.md` **Deferred minors** and `pal-review-code` check 8 read the command's list instead of the ledger.
- **New `pal-harness merge-check [--base origin/dev] [dir]`** (#63). It fetches, then tries the merge of `HEAD` in a throwaway worktree that is always removed; the caller's tree is never touched. It works on git older than 2.38. It runs at the start of the review stage (`review.md` **Merge check first**) and before each PR into `dev` (build section 6 step 3, quick fix). A conflict is merged in before CI, keeping both sides of a bookkeeping file.
- **`spec new` branches from `origin/dev`** (#67). With an `origin` remote it fetches `dev` and creates the branch from `origin/dev` with `--no-track`. It stops when the fetch fails, origin has no `dev`, or local `dev` has commits not on `origin/dev`. With no remote it uses local `dev`, as before.
- **QA seeds** (#58): the spec's UX outline ends with **QA seeds**, the records each changed screen needs to look filled. The plan adds missing seeds to the project's QA sample data, the plan review checks them (check 13), and the QA pass screenshots each changed screen in its seeded state.
- **RED by name and guard tests** (#59):
  - the controller matches each new test by name to its RED line before the task reviewer is dispatched;
  - a RED recovered afterwards by a mutation run is logged `RED by mutation: <test>` and is not a fix round;
  - the plan's optional **Guard tests:** pass on their first run, and their RED is a mutation run.
- **Mutation check** (#66): the task reviewer breaks the covered code once per new test (at most 5 per task), confirms the test fails, restores with `git restore -- <files>`, and checks `git status`. A test that stays green is an Important finding.
- **Plan review** (#61, #64):
  - check 19 **Commands and paths** looks up every path, make target, npm script and generator flag a task names;
  - check 20 **Other operating systems** needs the other OSes' checks in **Prove it**: `GOOS=linux` and `GOOS=darwin go vet`, `cargo clippy --target <triple>`, or the Docker run and `macOS proof: CI's macOS job`.

  `linux-check.md` **Cheap first** gains the `cargo clippy --target` and macOS lines.
- **A fix stays inside its finding** (#62): a fixer changes owner-facing behaviour only as far as its finding says, and reports anything more under **New question**. That question joins a coming findings stop, or becomes a backlog issue (`Why: a fix needs an owner-facing change`) listed in the sign-off PR.
- **Done work drops out** (#65): `/pm` **Bundle and vehicle** step 1 and the spec stage check each backlog issue against `doc/features.yaml`, merged PRs and closed issues, and close the done ones with `Done in <link>`. Pal Center's own Inbox triage gets the same check through F-036.

## 1.9.0 — 2026-11-22

Ten harness notes raised in Pal Center (ai-workshop#48 to #57), mostly from Pal Center phase 020's retro. The design is `doc/specs/2026-11-22-harness-1.9.0-design.md`. The planned `upgrade` command and automatic re-pin move to 1.10.0.

**Release order.** 1.9.0 adds the `owner_stops` field to `phase-state.yaml`, and Pal Center reads phase state with the harness version in its own `daemon/go.mod`. Move Pal Center's dependency to 1.9.0 and ship it **before** any project re-pins to 1.9.0. Until then, the reader check keeps sessions from writing `owner_stops`.

- **Trial measure** (#48): optional `owner_stops:` in `phase-state.yaml`, one entry per answered owner stop: `{kind, since, answered, could_decide, via}`, where `via` is `owner` or the `wait-decision` result. `check` validates it. The phase skill's **Owner stops** step 5 and `company-mode.md` section 4 write it, and the retro's **Owner stops** table reads it, falling back to the log for older phases.
- **Pal Center and the pin agree** (#55, #56):
  - the phase-state template leaves out optional keys whose default applies (`qa`, `owner_stops` are comments), and **Saved state** writes them only with a non-default value;
  - new `pal-harness check --reader <version>` prints a `warning:` line for each field a state file uses that is newer than that reader (`state.FieldSince`: `qa` and `results.check` 1.8.0, `owner_stops` 1.9.0). Warnings don't change the exit code;
  - **Reader check** at phase start, resume and ship: read the harness version in Pal Center's `daemon/go.mod` at tag `v<Pal Center version>` and run `check --reader` with it. On a warning, the session leaves the newer keys out and tells the owner to update Pal Center.
- **Plans** (#49): a plan over 8 tasks or about 30 KB is written in parts (`plan.md`, `plan-2.md` …), each reviewed on its own (`pal-review-plan-partN-…`). Round 1 of the plan review is the whole review; a later round checks only the fixes, and a new finding on unchanged text is raised only when critical.
- **QA warm-up** (#50): the QA pass loads the first page once before the first step, and a first-load timeout is retried once (`cold start: retried`). `templates/screens.spec.ts` warms up in `beforeAll`.
- **Subagents** (#51, #54):
  - implementers finish or stop every background command, Monitor and watcher before the final report;
  - a report from a finished task is ignored, and a second gets TaskStop;
  - should-fix minors from task K's review go on task K+1's **Carry-over** list and are fixed first (`Fix Task K review minors`). The last task's go to one fixer before the whole-branch review.
- **CI outages** (#52): `devops_cicd.md` **Outage re-run**. A job that failed with a mirror or network sign (`Failed to fetch`, `Hash Sum mismatch`, `Could not resolve host`, connection reset or timed out, a registry 5xx) is re-run once with `gh run rerun <run-id> --failed` and logged as `infra re-run`, not a fix round. If it fails the same way again, a green local CI run counts.
- **Linux checks on Windows** (#53): new `skills/phase/references/linux-check.md` covers:
  - `GOOS=linux` lint and vet first;
  - WSL with git 2.28 or later (the git-core PPA as an owner-run command);
  - TMPDIR on `/dev/shm`;
  - Docker `rust:1-bookworm` for Tauri;
  - `pal-harness mem` minimums and `.wslconfig`;
  - `Linux proof: CI's Linux job` when none of these is available.

  It is linked from `build.md` and the quick-fix skill.
- **Every ending tested** (#57): the task reviewer's checks and `pal-review-tests` check 10 list every way an outcome feature's run can end (start failed, owner stop, restart mid-run, idle, waiting, cancelled, timed out, crashed or killed, plus the feature's own). A missing test for any of them is a major finding.

## 1.8.0 — 2026-11-19

The 61 harness notes left in Pal Center's inbox after the 2026-11-19 clean-up (Pal Center phases 005 to 019, LFPV phases 006 to 011), released as one version. The design is `doc/specs/2026-11-19-harness-1.8.0-design.md`, and its notes table maps each note to its change. Note #64 (trial measures) stays open. The planned `upgrade` command moves to 1.9.0.

- **Company mode** (new `skills/phase/references/company-mode.md`):
  - every `/pm`, pickup, phase and quick fix runs `pal-work mode --project <key>` first;
  - at a spec-review or findings stop with Company mode on, the session runs `pal-work wait-decision --phase NNN` and acts on approved, defaulted, changed, vetoed or none;
  - anything about money, a key or anything public is held with `pal-work hold`;
  - an answer that came from the default is recorded `(used by default)`;
  - the sign-off PR and the staging test stay the owner's;
  - `/pm` writes the Bundle line in the same write as the move.
- **Chores and pickup** (new `skills/pm/references/chores.md`):
  - the pickup ladder gains a **Chores** rung for due cards in `Chores (Active)` (`Every:` / `When:` / `Last run:`);
  - `Action: harness notes` cards stay Pal Center's;
  - a chore card is created only after the owner's yes;
  - the pickup report gives the rung and reason for each skipped item, and the `/pm` note lists "Needs Approved to run".
- **QA pass** (new `skills/phase/references/qa.md`):
  - optional `harness.qa_command` in `project.yaml`, and `qa: none|running|passed|failed` in `phase-state.yaml` (missing reads as `none`);
  - it runs after the sign-off merge, before the staging test (or before ship under `no-owner-test`);
  - results go in `specs/NNN-slug/qa/`, and a failure is a fix round.
- **New flow override `uat-queue`:**
  - an unanswered staging test parks after 20 minutes;
  - up to 3 phases wait on `staging` for one combined test;
  - the oldest phase's session promotes them together, and the others skip promotion;
  - a failure that later phases build on holds the batch, and steps that publish are never deferred.
- **CI waits.** `devops_cicd.md` **Waiting on CI and merging**:
  - **Hold pushes while CI runs** (the one exception to **Saved state** step 3);
  - every watch runs as `timeout 520 gh pr checks … --watch --interval 30` (exit 124: run it again).
- **Memory.** **Free memory before heavy runs** covers `make lint` and `make mock`, and every heavy command runs in the foreground with 600000 ms. A run cut short is run again, never pushed over:
  - `make test` is retried per package group with `GOFLAGS=-p=1`;
  - mocks fall back to `mockery --name <Interface>` with one full `make mock` before the PR;
  - Jest uses `--maxWorkers=2`;
  - startup waits read one CI-scaled constant.
- **Subagents** (new `skills/phase/references/subagents.md`; `build.md`'s **Larger phase** steps 1, 3 and 4 move there):
  - TaskStop on a second repeated report;
  - a reply must quote the latest fix message's first line;
  - no waiting on own background work, and a timeout is a failure;
  - a **Known findings** list in every brief;
  - an owner-facing wording check in the task review;
  - stale language-server diagnostics are ignored when build, vet and tests pass.
- **`workflow.md`:**
  - **Plain English** for everything the owner reads;
  - **Session habits**: the branch check before and after a push, retrying a temporary auto-mode check failure, `--body-file` for PRs, `npm ci` when `node_modules` is missing or stale, and restating a split plan before acting on it.
- **Plan review:**
  - a minors-only round ends the review;
  - check 17 **File lists** and check 18 **Mobile release** (an app version bump; the resolved versions of a native dependency's shared libraries);
  - link and junction test cases for delete helpers;
  - an **Owner-run commands** section in the plan.
- **The spec:**
  - a new feature asked for during review becomes its own card;
  - a running **Rulings** list, with one Codex doc check per batch;
  - `unverified: <reason>` steps, which the sign-off PR lists;
  - a store identity check;
  - destructive or optional steps in their own feature;
  - the two-role seed.
- **Reviews:**
  - `review-code`: client timeout against the server's chained budget; concurrency and lifecycle, applied early; kill switch;
  - `review-errors`: programming errors not swallowed; failure paths of multi-step operations;
  - after each fix round the failure path and the retry are re-checked;
  - error-path fixtures are copied from a real response.
- **Tests:**
  - the speed check takes 10 pairs, and a slowdown needs both >20% and >2 ms on the p95;
  - Jest shims export only the native module's exports, with a parity test;
  - `screens.spec.ts` grows inner scroll containers before capturing.
- **New `pal-harness utf8 [dir]`:** every tracked text file must be UTF-8 (`<path>:<line>: not UTF-8`, exit 1). The reusable `ci-gate.yml` runs it before fingerprinting, so every repo on the CI gate gets it.
- **`features.yaml` results** take `check: <name>` in place of `step:` for an extra check (exactly one of the two). An unknown field in any `features.yaml` or `phase-state.yaml` type names the allowed fields.
- **Staging test:**
  - the two-role seed;
  - a pre-flight that checks Docker (`docker info`) and the adb server, and resets the app with `adb shell pm clear <package>` (allowed in the project's `.claude/settings.json`, or a debug-only reset);
  - steps that name exactly what to stop or start;
  - the QA summary link.
- **Release:**
  - new `templates/runbook-android-release.md` (EAS keystore, the upload key lock, the Play Console draft);
  - `ship.md` section 0 does a runbook dry-read and hands over the Owner-run commands;
  - `devops_cicd.md` rules for **Vercel**, **Cloud Run** and **Self-hosted runners** (`WINDOWS_RUNNER`, shown in `templates/ci.yml`);
  - `go_api.md` logs a hashed or shortened client address in production.
- **Retro:** an **Owner stops** section (kind, wait, and whether it could have been a decision under Company mode) with a one-line count.

## 1.7.0 — 2026-11-19

Pal Center's phase 003 and 005 and quick fix 002 notes, and LFPV's mock note (althenlimzixuan/ai-workshop#39–#47, althenlimzixuan/lfpv-docs#20). The design is `doc/specs/2026-11-19-harness-1.7.0-design.md`. The planned `upgrade` command moves to 1.8.0.

- New CI gate: reusable workflows `.github/workflows/ci-gate.yml` (fingerprints each job's paths and skips a job whose fingerprint already passed) and `ci-mark.yml` (records a passed job as `refs/ci-passed/<job>/<fingerprint>`), a new `pal-harness fingerprint [--rev HEAD] [--with <path>]... [--dir .] <spec | ->` command, and `templates/ci.yml`, the caller with a concurrency group that cancels the older run. `devops_cicd.md` gains **The CI gate**; the pipeline's one skip and `testing.md`'s Test reports move from "promotion tree hash" to "job fingerprint". Projects adopt it by one quick fix each.
- `devops_cicd.md`: **Watching CI** becomes **Waiting on CI and merging**: a watch killed for low memory is run again (with `pal-harness mem --wait 9m` from the second kill), never parked for the owner; before every `gh pr merge`, the unpiped `gh pr checks` exit code (`8` still running: do not merge); `ci:` is only `green`, `red`, `running` or `none`. Every merge in the phase, quick-fix and pm skills points there.
- `devops_cicd.md` and `go_api.md`: a **Generated code** stage, `make wire` then `git diff --exit-code`, so a stale `wire_gen.go` fails CI.
- `go_api.md` and `testing.md`: mocks are `go run github.com/vektra/mockery/v2@v2.53.7 --all --output mocks` into a flat top-level `mocks/` (package `mocks`), as LFPV runs it; `--keeptree` is gone; interface names are unique across the module.
- `plan.md`, the plan template and `review-plan`: a **Deletes and locks** section (each delete helper's read-only check that its target is its own; each callback fired under a lock, with the lock); check 16 and two `harness list` items make a missing one a major finding.
- `pal-work wait-ci` and the CI nudge (ai-workshop#41, #42) went to Pal Center as a product capture; the RED-per-test rule (ai-workshop#44) already shipped in 1.6.0.

## 1.6.0 — 2026-11-09

Pal Center's phase 009 notes and LFPV's phase 003 notes (althenlimzixuan/ai-workshop#29–#38). The design is `doc/specs/2026-11-09-harness-1.6.0-design.md`. The planned `upgrade` command moves to 1.7.0.

- New `pal-harness mem [--min 2GiB] [--wait 0] [--every 30s]`: the available physical memory against a minimum, re-checked while short for up to `--wait` (Windows and Linux). `devops_cicd.md` gains **Free memory before heavy runs**: before reports, full test runs, native builds and phone installs, run it; under 2 GiB stop the session's leftovers and wait up to 9 minutes, then run anyway with a `low memory` log line. `build.md`, `review.md`, `staging-test.md` and quick-fix point there.
- New `pal-harness adb [dir]`: reconnects each phone in `doc/devices.yaml` (a `second-user` role for a second test account's phone) at its saved address or the one mDNS finds, sets the reverse ports, and prints the pairing request for a phone still missing; it never disconnects or restarts adb. `react_native.md` describes the file and the command, and says Metro's file watching holds in every fix round; the staging-test pre-flight runs it.
- New template `templates/screens.spec.ts`: a Playwright test that saves every listed page in light and dark at the default and narrowest width. `testing.md` (**Screenshots**), `review.md` (run it before the reviewers and on the final commit when screens changed), `review-ui` (reads the PNGs), `signoff.md` and `signoff-pr.md` (a **Screens** section with the images).
- `spec.md` and the spec template: a **Data sources** table naming the endpoint and field behind each figure a spec says already exists; `review-plan` flags a figure in neither the table nor a task (major).
- `plan.md` and the plan template: a **Gate dry-runs** table (each grep or lint gate run on the current tree and on a planted bad sample before the plan review) and an **Existing behaviour** list with a test per item for restyle tasks; `review-plan` checks both and repeats each grep.
- `build.md`: the implementer reports each new test's RED output before its GREEN; the dispatch to sdd's task reviewer rejects a task without it, and adds the amber (warning colour only where the user must act), window-edge and existing-behaviour checks; **Deferred minors** from sdd's ledger go to `doc/later.md` (or a backlog issue) before the PRs, and `review-code` checks none is missing.
- `review.md`, `signoff.md`, quick-fix: a Codex skip because auto review is off says "turn it on in Pal Center at Projects → <project> → Reviews".

## 1.5.1 — 2026-11-09

Pal Center's phase 010 and 011 notes (althenlimzixuan/ai-workshop#19–#28). Rule text only. The design is `doc/specs/2026-11-09-harness-1.5.1-design.md`.

- `testing.md`: new **Windows security tests**: DACLs compared ACE by ACE (SID, access mask, flags), never by `String()`, SDDL or account name; every precondition set up and asserted in the test; a session-0 gap skips with its reason, listed in `summary.md`. Local Go test runs set `GOFLAGS=-p=1 GOMEMLIMIT=2GiB`; CI never does.
- `devops_cicd.md`: new **Watching CI**: `gh pr checks --watch --interval 30` (or `gh run watch`) in the foreground with a 9-minute timeout, repeated; never a background watcher. A self-hosted runner's Windows jobs may also run on `workflow_dispatch`. Every `--watch` line in the skills points there.
- `build.md`: the full check and the **Session-0 run** before the PR (the project's `Session-0 tests:` command, else `gh workflow run` on a self-hosted runner, else a recorded "not available"); **An owner request during the build** (one task added under **Added during build** with a decision, no plan re-review; bigger becomes a `todo` feature); per-task fix rounds run the repo-wide lint and typecheck.
- `review.md`, `staging-test.md`, quick-fix: a fix round is done only after the repo's full lint, typecheck and test commands; `pal-review-security` also runs when the spec has a Trust boundaries section.
- `spec.md` and the spec template: a **Trust boundaries** section when code runs as another account or elevated, or reads what another account can write; security claims name what enforces them.
- `plan.md`, `review-plan`: round 1 starts from the earlier majors (the last 5 phases' plan reviews and owner batches) and a fixed harness list, reported in an **Earlier majors** table; new checks for Trust boundaries, absolute security wording and the session-0 run.
- `review-security`: checks the code against Trust boundaries and flags absolute wording in guides, UI text and comments.
- `SKILL.md`: a Pal Center CLI blocked by Defender is treated as exit 5, with one message giving the exact-file exclusion command.

## 1.5.0 — 2026-11-02

The 21 open harness captures (Pal Center phase 001, LFPV phases 003 and 004, ETP phase 097). The design is `doc/specs/2026-11-02-harness-1.5.0-design.md`.

- New `pal-harness log <phase folder> <headline> [body file]`: appends a clock-stamped `phase-log.md` entry and sets `last_progress_at`; refuses a folder outside `.pal-worktrees/`. The phase and quick-fix skills write every log entry with it.
- New `pal-harness contrast <foreground> <background>`: the WCAG 2 ratio and AA verdicts for `#rgb`, `#rrggbb`, `rgb()` and `oklch()` (clipped to sRGB with a note; alpha refused). `review-ui` and contrast fixes measure with it.
- `devops_cicd.md`: new **CI runs and minutes** — `push` only on `dev`, `staging`, `main`; Windows and macOS jobs on `pull_request` only; a spending-limit block is run locally as evidence (`reviews/local-ci-*.md`), one notification, no fix round; bot PRs opened with `GITHUB_TOKEN` start CI by `workflow_dispatch`.
- `build.md`: bot PRs into `dev` get CI (close and reopen) and merge before a phase branches; sdd's scripts run in a subshell started in the set (`review-package` in the component worktree); implementer and fixer reports need a red run, or the task goes back; lint runs in each task.
- `SKILL.md`: a writing script's target is an absolute path inside the set, checked before it runs; a script that resolves its target from the current folder runs in a subshell started in the set.
- `review.md`, `signoff.md`, quick-fix, `signoff-pr.md`: a PR whose CI was blocked by the spending limit merges on its green local run, and the sign-off PR says CI did not run.
- `review-plan` and `plan.md`: every contract endpoint and appendix behaviour has a task; a key, secret, token or invitation handoff says who may receive it and how the sender verifies them (major finding otherwise); each test step can run where the owner tests; each task's prove-it includes lint.
- `spec.md`: each test step is checked against the local stack's or staging's limits and the real phone's.
- All seven reviewer agents gain the Write tool for their one report file; the session checks `git status` after each.
- `testing.md`, `review.md`, `review-tests`, `test-summary.md`: the speed check is paired, alternating old and new runs on one machine (at least 5 pairs, medians compared); the report command starts with a Windows-aware preflight and runs Jest reports one at a time.
- `workflow.md`, `react_native.md`: lint and format through the repo's own scripts, never a bare `npx prettier` or `npx eslint`.
- `staging-test.md`: new section 3 **Pre-flight** (health and accounts, a cold Metro start and a full reload, `adb devices` and `adb reverse`, a pairing code up front, free memory), run again after a gap; later sections renumber to 4–7.
- `review.md`, `staging-test.md`: a fix that changes owner-visible behaviour updates the affected test steps in the spec and `doc/features.yaml`.

## 1.4.2 — 2026-11-01

- `render`: the page's `body` no longer sets `max-width` (was `42rem`); pages use the full width, keeping their side padding (owner rule, 2026-11-01).

## 1.4.1 — 2026-10-25

LFPV phase 002 retro fixes.

- `devops_cicd.md`: the Node audit is `npx audit-ci --high --config audit-ci.jsonc`; dev-tooling advisories get an allowlist entry with a reason and an expiry (at most 90 days), shipped code never.
- `testing.md`, `review.md`: one report command (`make reports` or `npm run reports`) runs once, after the last review fix; a report with demo data is stale; quick-fix makes its reports after its fix rounds; `pal-review-tests` skips the report checks until the reports are made.
- `react_native.md`: new **Native builds on Windows** — local Android builds are arm64-only at Gradle `--priority=low`; all-ABI builds are EAS-only.
- `react_native.md`: new **Device testing** — Metro with file watching; never `adb disconnect`, `adb kill-server` or a wireless-debugging toggle; one reconnect, then ask the owner.
- `go_api.md`, `testing.md`: mocks with `mockery --all --keeptree --dir internal --output internal/mocks` (`make mock`, same settings in `.mockery.yaml`).
- `spec.md` reference and template: a surprising but correct step says why, "(by design: reason)".
- `staging-test.md`: the ready-for-test message lists each feature's steps inline; the notification stays short.

## 1.4.0 — 2026-10-24

Single-repo projects, four flow overrides, and no plan stop.

- `project.yaml` gains `harness.flow_overrides` with `auto-promote`, `no-owner-test`, `installer-ready` and `ci-test-summary`; an unknown or repeated name fails `check`, and `auto-promote` prints a warning.
- A project is single-repo when every component's repo is the SSOT repo; the phase, quick-fix and pm skills keep spec, plan, state and code on one `docs/NNN-slug` branch.
- New feature status `shipped` (only with `no-owner-test`).
- No plan stop in any project: the plan is still written, reviewed and linked from the sign-off PR; "include load test" moves to the spec reply.
- Every spec has an Infrastructure section built on `doc/infra.mmd` (new template), with names and kinds only.
- Reviewers check owner guides (`review-code`), the Infrastructure section (`review-contract`) and, under `ci-test-summary`, the CI test summary (`review-tests`).
- New Go API: `(*manifest.Project).HasFlowOverride`, `(*manifest.Project).SingleRepo` and `state.ValidateFeaturesFor`; `check` skips the `shipped` rule when `project.yaml` is invalid.
- `review-contract` also runs when the infrastructure changes, not only the API.
- In a single-repo project the final commit is the last commit that changes code; report, review and state commits after it do not make a report stale.
- Under `installer-ready` the version is bumped in the phase's PR (the plan's last task) or in the quick fix's commit; ship tags it and downloads the installer.

## 1.3.2 — 2026-10-21

A project that adopts the phase flow late can leave its old specs alone.

- Added the optional `harness.legacy_specs_before` field to `project.yaml` (three digits). `check` skips `phase-state.yaml` in `specs/NNN-*` below it; later specs are validated as before.
- `workflow.md`: check before every push and PR — the repo's own lint and tests at CI's pinned versions; never push unchecked. `go_api.md`: pin one golangci-lint version in CI and `make lint`, never `@latest`.

## 1.3.1 — 2026-10-20

The phase flow uses Pal Center 0.4.0.

- Phase, quick-fix and pm skills use the `Work CLI:`, `Capture CLI:` and `Codex review CLI:` session-start lines (`pal-work`, `pal-capture`, `pal-review`), and `wait-results` through Monitor for the staging test.
- Spec review runs `pal-review run --kind doc --spec specs/NNN-slug`; worktree-set reviews run with Pal Center 0.4.0 or later (`Pal Center version:` line).
- Sessions Pal Center starts (`<KEY>-1`, `-2`) count as worktree sets.
- Session PRs merge with `gh pr merge --merge`, never squash.

## 1.3.0 — 2026-10-20

The phase flow.

- Added the `pm`, `phase` and `quick-fix` skills.
- Added reviewer agents (`pal-review-code`, `-tests`, `-errors`, `-security`, `-contract`, `-ui`, `-plan`) and `pal-retro`.
- Added templates: spec, plan, phase state, features, north star, decisions, later, sign-off PR, retro and test summary.
- Rewrote the `workflow`, `testing`, `ssot_standard` and `devops_cicd` practices.
- Added the `state` package. `check` now validates `doc/features.yaml` and `specs/*/phase-state.yaml`.
- `pin` now writes the skill and agent loaders into `.claude/skills/` and `.claude/agents/`, and `check` reports loader drift.
- Added `pal-harness render <file.md>` for phone-readable pages.

## 1.2.0 — 2026-10-19

- Added the **Code patterns** rule to the Develop phase of `workflow.md`: clean layers (business logic only in the use-case layer), SOLID and DRY apply to every component on every stack, and a breach is a review finding.

## 1.1.0 — 2026-10-19

- Added the **Review** rule to the Develop phase of `workflow.md`: sessions run `pal-review` (Codex) before a PR that changes UI or code, handle findings by the severity table, and report the result in the PR.

## 1.0.0 — 2026-10-17

Final-review fixes.

- The `ssot.yml` check is strict.
- The practices agree on the split API rule and the override rule.
- `adr new` and `pin` require the SSOT root, and `pin` keeps overrides.
- Numbering works across in-flight branches.
- Manifest validation is tighter.
- Added a release guard and a Windows CI job.
- One finding per problem.

## 1.0.0-rc.1 — 2026-10-17

- Repo skeleton: Go module, embedded content, plugin manifest, CI.
