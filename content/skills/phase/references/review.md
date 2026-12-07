# Stage: review (`code-review`)

One whole-branch review over every `feature/NNN-slug` branch (base `origin/dev`) and the `docs/NNN-slug` branch, then
the test reports from the final commit. **Merge check first:** before the reviewers, `pal-harness merge-check` in every
repo. On a conflict (exit 1) merge `origin/dev` in now, a bookkeeping file (`doc/decisions.md`, `doc/later.md`,
`doc/features.yaml`) keeping both sides' entries, run the full check and push; not a fix round. Exit 2: log it, go on.

## 1. The test reports

Make them once, on the final commit after the last review fix (section 4 step 4), not per reviewer; `pal-review-tests`
then checks them (`testing.md` has the files, the thresholds and the tools).

1. Until CI has report jobs, run `pal-harness mem` (`devops_cicd.md`, **Free memory before heavy runs**), then the one
   report command (`make reports`, or `npm run reports` in a Node-only repo) once, locally, on each branch's head (the
   script sets `TESTCONTAINERS_RYUK_DISABLED` and the toolchain itself; one that lacks them: `testing.md`, **Test
   reports**), into `_test_reports/<component>/<YYYY-MM-DD-HH>-<NNN-slug>/` on `docs/NNN-slug`, with a numbered
   `summary.md` (`.pal-harness/templates/test-summary.md`). Read each claim against its source (`testing.md`, **Every
   claim cites its source**) before reviewers.
2. Every phase: `unit_test.html`, `test_coverage.html`, `profiling.html`, `summary.md`. Regression: here with the
   others until the project has staging; once it has staging, regression (and the load test when `load_test: true`)
   runs on staging after the sign-off PR merges (`.pal-harness/skills/phase/references/staging-test.md`).
3. A report that does not apply is "n/a" with the reason; one with no tooling is a recorded skip.
4. Blocking: coverage under 80%; a failing test; an API call's p95 more than 20% slower, or a web page's Lighthouse
   performance score 5 points or more lower, than the previous code, measured by the paired speed check in `testing.md`
   (the median of the pair ratios, at least 5 pairs, both sides from twin copies on one drive, a flagged call re-run alone; the first phase sets the baseline).
   Fix it, up to 3 rounds, then ask the owner ("needs you"). After each fix, make the reports again on the new final commit.
5. Under `ci-test-summary` (SKILL.md, **Flow overrides**) make no report files. Once CI is green on the final commit,
   take its test summary (tests passed and failed, and coverage, per component; the contract drift check) from the run
   (`gh run view <id> -R <owner/repo>`) and save it as `specs/NNN-slug/reviews/ci-summary-YYYY-MM-DD-HHmm.md`. The
   tests reviewer checks that summary instead of the report files. Coverage under 80% and a failing test still block.
6. **Screenshots.** When the phase changed something on screen, take them on the branch head before the reviewers
   (section 2), and again on the final commit when a fix changed a screen (`testing.md`, **Screenshots**), into
   `<set>/specs/NNN-slug/screens`: its `screens.spec.ts` (`SCREENS_DIR=<set>/specs/NNN-slug/screens npx playwright test <e2e folder>/screens.spec.ts`), else `pal-harness screens --out … <url>...`. Commit the PNGs on `docs/NNN-slug`; a failed run is fixed like a failing
   test. A React Native phase uses the emulator: `pal-harness screens --serial <id>` (it runs
   `adb -s <serial> exec-out screencap -p` per screen of `doc/screens.yaml`, `react_native.md`, **Device testing**);
   a missing emulator is set up, not skipped; a skip needs the owner's OK and is a line in the sign-off PR.

## 2. The reviewers

Run them in parallel.

1. **Codex** (`pal-review` by the path in the session-start context, Bash timeout 600000 ms, from the set's root (or a review set's, `workflow.md` **A clean tree.**),
   `--repo <component path>` per repo, `--spec specs/NNN-slug` for `--kind code` and `uiux`; uiux ignores `--spec` until pal-center#311 ships, then add `--page <screen>` per changed screen): `run --kind code` every
   phase; `run --kind uiux` only when the phase changed something on screen (the spec folder holds `screens/`). **Before each code and uiux run**, fill the spec template's two lists under `## Out of scope`:
   `### Settled by the owner`, the phase's `doc/decisions.md` entries and older ones the spec cites, one line each,
   `Decision N: <question> → <answer>`, under "Decided by the owner (`doc/decisions.md`): not findings unless the code breaks one"; and
   `### Changed in this phase`, each repo's changed files (`git diff --name-only origin/dev...<branch>`), under "Judge these; list problems elsewhere under Outside this phase". Commit and push
   it first. Never beside a mutation check in that repo: a review set of the pushed commits instead, `<KEY>-codex-<NNN>-<kind>` (its name starts with the project key and a dash; `matches no project key` means a wrong name: fix it and run again once, never wait), kept until the run ends (`codex on snapshot <sha>`, `workflow.md` **A clean tree.**). Exit codes:
   - 0: the report is printed. Save it as `specs/NNN-slug/reviews/codex-<kind>-YYYY-MM-DD-HHmm.md`; add 1 to
     `codex.code` or `codex.uiux`. A uiux report whose Coverage names none of the changed screens (the `screens/` names) is a coverage limit, not a pass: `uiux coverage: missed <screens>` under it and in the sign-off review table; `pal-review-ui` covers them; no re-run.
     3: still running; `pal-review wait <id>` (same Bash timeout) until it ends.
   - 4: failed. An access failure is **Codex down** (`workflow.md`): no retry, one skip for the phase. Otherwise
     record it in the log, retry once; failed again → `<kind>: failed (<reason>)` in `codex.skipped`, and go on.
   - 5: skipped. Add `<kind>: skipped (<reason>)` to `codex.skipped`. When the reason says auto review is off, add
     "turn it on in Pal Center at Projects → <project> → Reviews" to that entry; the sign-off PR's review table and
     the next owner message carry the same line.

   With Pal Center older than 0.4.0 (the `Pal Center version:` line) it cannot run from the set: add
   `<kind>: not available (worktree set)` to `codex.skipped`. Never run it from the owner's checkout.
2. **Claude's reviewers**, as one workflow (`references/workflows.md` section 4; under `no-ultracode` each a subagent
   by its agent name, a type that can't be dispatched: `subagents.md` section 5), given the spec, the plan, the branch
   list with base `origin/dev`, and, once the reports exist (section 4 step 4), the report folder (under
   `ci-test-summary`, the CI summary file, saying it replaces `_test_reports/`). Before that, tell `pal-review-tests`
   "reports not made yet: skip the report checks (3–7)":

   | Agent | When |
   |---|---|
   | `pal-review-code` | Every phase |
   | `pal-review-tests` | Every phase |
   | `pal-review-errors` | Every phase |
   | `pal-review-security` | When the phase touches login, user data, payments or credentials, or the spec has a Trust boundaries section |
   | `pal-review-contract` | When the API or the infrastructure changed |
   | `pal-review-ui` | When screens changed; give it the `specs/NNN-slug/screens/` folder |

   In a larger build, `pal-review-code` also gets the path of the ledger sdd keeps, to check that each parked
   finding was carried (`build.md`, section 6, **Deferred minors**).
3. Each reviewer writes its own report at the absolute path you give it,
   `<set>/specs/NNN-slug/reviews/<agent>-YYYY-MM-DD-HHmm.md`, and returns a short verdict (one that returned
   its report unwritten: save the text verbatim there). Then `git status` in every worktree shows no change
   but the report paths you handed out and the Codex reports you saved; revert anything else and log it.

## 3. Severity

The severity table in `workflow.md` applies to every finding, Codex's and Claude's alike. **Outside this phase:** a finding
in a file the phase did not change, and not caused by its change (its code does not reach it; its screen shows it
unchanged), is not fixed here: it goes to section 5 and the sign-off PR's **Outside this phase** line.

- **none:** nothing to do. **minor:** Claude decides: fix it, or dismiss it with a one-line reason.
- **major** and **critical:** one numbered batch to the owner (an owner stop, `kind: findings`,
  `reviews/owner-YYYY-MM-DD-HHmm.md` by `.pal-harness/templates/owner-stop.md`), critical first, each with its reason,
  impact, options with what else each stops or hides, and a recommended one.

Each Codex major or critical carries `precondition:` and `likelihood:`; a sub-second race in a command-only tool is
never critical (`workflow.md`, severity). A downgrade from major or critical is written in the report with the reason,
and the owner still sees it. A Codex finding that only re-raises a settled decision (the code doesn't break it, and it
brings no new fact) is none: `Codex <id>: settled by decision N` in Calls I made, never an owner stop; one with a new
fact keeps its level and cites it.

## 4. Fix rounds

1. A round fixes every open finding, then re-runs only the reviewers that raised them.
   - The round is done only when the repo's full lint, typecheck and test commands (`workflow.md`, **Check before
     every push**) pass in every repo it changed, each read from its own exit code. A single-file or single-package run does not count.
     Local Go runs set `GOFLAGS=-p=1 GOMEMLIMIT=2GiB` and run the groups `pal-harness gotest groups` prints, each heavy package alone, `pal-harness mem` before each (`testing.md`,
     **One heavy package at a time**); TypeScript runs `npm run typecheck`. Then the spec's test-script commands run word for word (`build.md`
     section 3, **After a fix wave**). Stale language-server diagnostics are ignored when those commands pass (`references/subagents.md`, section 1 item 11).
   - A fix for a bug finding starts with a test that reproduces the bug, run red; a fixer's report without that red run goes back to the fixer, and that counts as a fix round (build.md, section 3).
   - A contrast fix is measured again with `pal-harness contrast '<foreground>' '<background>'` (or the rendered colours),
     the new ratio in the fix's log entry. An estimate is not evidence. A **link fix** (a major or critical, any reviewer, where a path can leave its
     root or a link or junction is followed out) adds `testing.md` **Link tests.**' five real-link cases, and is done only
     after a scoped re-review of its diff by the raising reviewer and `pal-review-security`: `scoped re-review: <reviewers>: <verdict>`.
   - A fix changes behaviour the owner sees or reaches only as far as its finding says (`subagents.md` section 1 item 6). A fixer's
     **New question** joins a coming findings stop, or else becomes a backlog issue with a recommended answer and `Why: a fix needs an
     owner-facing change`, listed in the sign-off PR's review table; the finding is partly fixed, with that link. The re-check treats
     owner-facing change beyond the finding as a new finding. A fix that changes what the owner sees
     re-reads the affected features' test scripts (spec, `doc/features.yaml`) and updates a step that no longer holds in both; the sign-off PR lists it in Calls I made.
   - A fixer's report lists **Findings fixed**: each finding with the test that proves it (RED, then GREEN), or
     `no test: <why>`. The re-review is given the list and checks each finding against its test first; a finding
     missing from it goes back to the fixer. **Every re-review** (a fix round, a scoped re-review) is briefed with the
     paths of the prior review report(s) and the fixer's report: a claim that something is missing or wrong (a RED, a
     contract drift) quotes the report line it disputes, or the `file:line` that shows it. The session drops a claim with
     no quote and logs `re-review claim dropped: no quote`; it is not a finding and not a fix round. A **layout fix** (overflow, wrapping, clipping, alignment, a box's size or
     position) attaches screenshots after the fix at the narrowest supported width, at 1280 px and at the width the
     finding names (on web, with `pal-harness measure` lines); without them it goes back to the fixer.
   - After each fix round, the reviewer re-checks the failure path and the retry of what was fixed: the fix fails part-way, then the owner tries again (a failed Stop then Start, a failed restore then a second restore).
2. This whole-branch review gets 3 rounds; the per-task reviews inside a larger build get 5 rounds. A round whose only new findings are outside this phase does not count and ends the review.
3. Still unfixed after the limit → "needs you" with what was tried (`kind: findings`).
4. After the last code change, make the reports (section 1; under `ci-test-summary`, take the CI summary), so every report
   comes from the final commit (single-repo: the last commit that changes code; SKILL.md, **Single-repo projects**).
   Then run `pal-review-tests` on them. A missing, empty or stale report is a finding.

## 5. Leftover findings

Each finding not fixed (outside-this-phase ones too) goes to one place, recorded for the sign-off PR's review table:

1. **Backlog**, only when it is a real bug, or tied to a `need` feature: an issue in the repo that owns it, body starting
   `Feature: F-012. Why: …`, added to the backlog board.
2. Otherwise one line in `doc/later.md` on `docs/NNN-slug`: `- YYYY-MM-DD — <finding> (source: <reviewer>, phase NNN)`.

## 6. Merge the component PRs

1. Each `feature/NNN-slug` PR body carries the Codex report summary: the verdict, every major and critical finding with
   the owner's decision, the minor ones with what Claude did (`workflow.md`).
2. Each PR into `dev` merges on its own once CI is green and the reviews pass: watch CI in the foreground (`devops_cicd.md`,
   **Waiting on CI and merging**), then `gh pr merge <n> -R <owner/repo> --merge` (a merge commit, never squash). Do not
   pass `--delete-branch` from inside a worktree; branches go when the set is removed. A PR whose CI was blocked by the
   spending limit merges on its green local run instead (`devops_cicd.md`, **CI runs and minutes**); its body links `reviews/local-ci-*.md`.
3. Single-repo: the code PR `docs/NNN-slug` → `dev` merges here the same way, with the reviews and reports on it. Keep the branch.
4. `stage: signoff`. Commit and push `docs/NNN-slug`.
5. Go to `.pal-harness/skills/phase/references/signoff.md`.
