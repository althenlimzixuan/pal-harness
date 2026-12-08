# Development Workflow Practices

Every project runs one phase flow. Detail lives in the skills: `.pal-harness/skills/phase/SKILL.md`
(spec to ship) and `.pal-harness/skills/pm/SKILL.md` (choosing the work). A project's CLAUDE.md may
override specifics under a **Workflow Overrides** heading (a client UAT gate, a production gate on
`main`, where the owner tests). State the scope at kickoff.

## The flow

North star, then Pal picks a bundle, then spec, plan, build, review, sign-off, the owner's staging
test, ship, retro. The three planned owner stops are the **spec**, the **sign-off** PR and the
**staging test** (fewer under a project's flow overrides); the plan has none. Besides those, a session asks the owner only for a major or critical
finding, an exhausted fix-round limit, or a stuck build, always with a "needs you" notification.
Everything sent to the owner opens with numbered points, reads in about 10 minutes and works on a phone.

1. **Choose.** `/pm` proposes a bundle (one roadmap feature plus nearby fixes, about a working day) and
   a vehicle: `phase`, `quick-fix` (no spec or plan, still reviewed, adds a test step) or `owner-task`.
   Reviewer findings enter the backlog only as a real bug or tied to a "need" feature with the reason;
   everything else goes to `doc/later.md`.
2. **Spec.** Draft it alone from the north star, the card and `doc/decisions.md`. Small choices go in
   "Calls I made". Ask only what changes the build: numbered, at the top, each with a recommended
   answer, so one reply works: `accept all` takes every recommended answer; `accept all except 2: B`
   changes one. Each feature carries a numbered test script (step: what you do, what you should see).
   Codex reviews the spec first; after the owner asks for changes, Codex re-checks unless the reply
   says `skip Codex` (recorded). Codex never reviews the plan.
3. **Plan.** After the spec is approved. Every task names its repo, files, the failing test and JSON
   fixture to write first, the code, the commands that prove it, and the commit. Claude's plan reviewer
   checks it. There is no plan stop: the build starts once the review passes, and only a major or
   critical finding that changes what gets built goes to the owner, as one question. "include load
   test" in the spec reply adds the staging load test.
4. **Build.** Quick fix: in the session, one review. Small (up to ~4 tasks, one repo): in the session,
   one whole-branch review. Larger (5+ tasks, several repos or an API change): one fresh agent per
   task, a review after each, a whole-branch review at the end. Once the plan is approved, each task
   that can, and the whole-branch review, run as workflows (ultracode; the phase skill's
   `references/workflows.md`, off under `no-ultracode`). The owner does not watch the build;
   notify only for needs you, done and stuck. A change to owner-facing behaviour updates the
   project's owner guide in the same PR.
5. **Review.** Codex reviews code every phase and the UI when screens changed. Claude's six reviewers
   (code, tests, errors, security, contract, UI) run when their trigger applies. Fix rounds: 3, or 5
   for per-task reviews in a larger build; then ask the owner ("needs you").
6. **Sign-off.** Tests and reports (`testing.md`) pass (regression too, until the project has staging), then one `[HUMAN GATE]` sign-off PR per phase in
   the SSOT repo, readable in 10 minutes. Merging it approves the whole phase.
7. **Staging test.** Staging is built fresh with seed data; regression (and an opted-in load test) runs
   there and its report joins the phase folder before the owner starts. The owner runs each feature's test script:
   pass or fail per step. A failure is **fix now** or **defer** (a backlog issue; the feature is
   `deferred`, not done). Anything else the owner raises: fix now when small and within the phase,
   otherwise defer as `feedback`. A feature is done when it passes on staging.
8. **Ship and retro.** After the owner passes or defers, promote to `main`, deploy, smoke-check and tear
   staging down. Write `retro.md` (went well, went badly); file each improvement idea as a harness
   capture, or in `_feedbacks/` until the capture command exists. Before the close-out PR, draw or
   update `doc/diagrams/<operation>.mmd` for each operation the phase added or changed, matching what
   was built (`product_docs.md`, **Living diagrams**).

Saved state lives in `specs/NNN-slug/phase-state.yaml`; `ssot_standard.md` says where each file goes.
Every 5 phases Pal walks the north star, the feature list and the later list with the owner.

## Branches and merges (before production)

- Work branches (`feature/ fix/ chore/ docs/`) branch from `dev` and return to `dev` by PR (a feature
  PR the owner merges by hand may be squash-merged; a PR a session merges itself uses `gh pr merge --merge`). It merges on its own once CI and the reviews pass.
- The owner merges the `[HUMAN GATE]` sign-off PR `dev → staging`. `staging → main` merges on its own
  after the owner's staging test is passed or deferred. Promotions use merge commits. On a project whose
  `pal-work mode` prints `<KEY> needs UAT: yes`, only the UAT session promotes `staging → main` (phase
  skill, `references/uat.md`); a `hotfix/` PR into `main` stays the owner's merge.
- A project in production adds the owner's gate on `main` as a Workflow Override.
- A "fix now" during a staging test branches from `staging`, PRs into `staging`, and is merged back
  into `dev`.
- `hotfix/` branches from `main`, PRs to `main`, then merges back into `staging` and `dev`. No direct
  commits to `main`.
- **Compare before any branch delete** (ship clean-up, `/pm`, by hand; local or remote). Per branch,
  read-only: `git log --oneline origin/dev..<branch>`, `git diff --stat origin/dev...<branch>` and
  `git cherry origin/dev <branch>`. Delete with `git branch -d`, never `-D`, only when every commit
  is on `dev` or marked `-` by `git cherry` (its change is already there). Otherwise keep the branch
  and list its unique commits and files for the owner: LFPV's `docs/017` held a baseline copy phase
  018 still used.
- **Check before every push and PR**: run the repo's own lint and tests at the tool versions CI pins
  (CI never installs a linter `@latest`). Lint and format run through the repo's own scripts
  (`npm run lint`, `make lint`), never a bare `npx prettier` or `npx eslint`, which can pick another
  version or config than CI. The type check is the repo's own script too: `npm run typecheck`
  (`make typecheck` in Django; `go build ./...` and `go vet ./...` in Go), never a bare `tsc --noEmit` or `npx tsc`,
  which reads only the root `tsconfig.json` and skips the test project (Pal Center found a test type
  error only in CI). A TypeScript repo without the script adds it in the phase's first task:
  `"typecheck": "tsc -b"` when `tsconfig.json` has `references`, else `"typecheck": "tsc --noEmit"`.
  Every brief and plan names the script. Lint also runs in each task, not only before the push. If they cannot run, wait and run them again; never push
  unchecked and leave it to CI. On Windows, a formatter that flags every file means CRLF endings:
  lint in a temporary LF worktree (`go_api.md`, **On a Windows PC**), logged `lint in LF worktree`.
- **Editor warnings can be stale.** Editor and language-server diagnostics after an edit can lag the
  files. `go build ./...`, `go vet ./...`, `npm run typecheck`, `cargo check` and the tests are the truth:
  a warning is acted on only when one of them reproduces it, and no time goes into chasing the rest.
  This holds for the session and every subagent, and for the diagnostics the session is shown after an agent's edit
  (every brief carries it: `subagents.md` brief item 11).
- **Unconfirmed fixes.** A bug fix is confirmed when a test reproduced the reported fault (red)
  before the fix and passes after it. Without one (the cause was not found, the fault would not
  reproduce), the fix is unconfirmed: the log says `fix: unconfirmed (<why>)`; its PR says `Refs #N`,
  never `Closes #N`; the issue gets the label `unconfirmed` (made once with
  `gh label create unconfirmed -R <owner/repo>` when missing) and a comment naming what changed, what
  was ruled out and what to watch. The owner's test list (the feature's `test_script`, or the
  sign-off PR's "Your test scripts") gets a step `First real use: the next time you <do X> for real,
  check <Y>`. The owner closes the issue once it passes; a failure is a new card.

## Plain English

- **Plain English.** Everything the owner reads is written for the owner, in plain words: specs,
  plans, diagrams, UAT steps, test reports, PR bodies and notices. No jargon or internal names
  without a one-line meaning; a diagram's labels are words the owner would use.

## Session habits

- **Branch check.** Before every push, `git -C <path> symbolic-ref -q HEAD` must name the branch
  being pushed; on a detached HEAD the session (or the fixer) stops and reattaches the branch first.
  After the push, the local tip must equal `origin/<branch>` (`git -C <path> rev-parse HEAD
  origin/<branch>` after a fetch).
- **A temporary auto-mode check failure** (the permission check could not run) is retried after a
  short wait, with other work going on meanwhile. It is never an owner stop.
- **A split plan** from the owner ("this session reviews, the next pickup builds") is restated in
  one line, and the session waits for a yes before acting on it.
- **PR bodies** are written to a file and passed with `--body-file`, never inline: a heredoc breaks
  on backticks.
- **Temp folders in scripts.** A script (a repro, a check, a one-off) that makes a temp folder stops when
  `mktemp` fails and works only inside it: `tmp=$(mktemp -d) || exit 1`, then `[ -d "$tmp" ] || exit 1`,
  then `git -C "$tmp" init` and every path under `"$tmp"`. Never `cd "$tmp"` without `|| exit 1`, and never
  `git init` or a file write in the current folder, which is a repo (Pal Center phase 039: a repro script
  whose `mktemp` failed overwrote `daemon/.gitignore`). A Go test uses `t.TempDir()`.
- **Dependencies.** At session start, each component with a `package.json` and no `node_modules`
  (or one older than the lockfile) runs `npm ci` before the first test run.

## Build rules

- **TDD**: write the failing test from a JSON fixture first (`testing.md`), then implement.
- **Code patterns** (every component, every stack):
  - **Clean layers**: business logic lives only in the use-case layer (Go: `usecase/`; other stacks: a use-case module per domain, kept out of components, screens, stores and views). Entities and models are plain data: no operations, no I/O, no framework calls. Handlers, screens and admin views stay thin: parse input, call a use case, render the result.
  - **SOLID**: one responsibility per type and file; small interfaces; depend on interfaces, not concrete implementations.
  - **DRY**: one home for each rule, value and query. Search for an existing helper before writing one; a second copy of the same logic is a defect.
  - A breach of these patterns is a review finding like any other.
- Follow the stack practice (`go_api` / `nextjs_web` / `react_native` / `django_admin`).
- **Contract-first** for any REST API: the spec's contract section comes before code. Keep it in sync by the split rule in `product_docs.md`: the provider's PR regenerates `openapi.yaml` and serves Swagger UI; in the same piece of work, the SSOT repo's PR updates its `doc/openapi.yaml` copy and `doc/API.md`.
- Record expensive, hard-to-reverse choices as ADRs (`doc/ADR/`); owner answers to phase questions go in `doc/decisions.md`.
- CI/CD per surface: `devops_cicd.md`.

## Codex review

Before opening a PR that changes UI or code, run `pal-review`. Kinds: `uiux` for UI changes, `code` always, `doc` for specs (needs Pal Center 0.4.0 or later, run as `pal-review run --kind doc --spec specs/NNN-slug`; with an older version record "Codex spec review: not available" and go on). Handle findings by the severity table and put the report in the PR body: the verdict, every major and critical finding with the owner's decision, and the minor ones with what Claude did. Also save the full report as `specs/NNN-slug/reviews/codex-<kind>-YYYY-MM-DD-HHmm.md` in the SSOT repo.

- `pal-review.exe` is not on PATH: call it by the absolute path in the session-start line `Codex review CLI: "<path>\pal-review.exe"` (written `pal-review` here). Run each command with a Bash timeout of 600000 ms (the 120 s default would cut it off). `run` prints `Review <id> queued` first.
- Run from the SSOT root (a phase runs it from its worktree set; see the phase skill): `pal-review run --kind uiux`, `pal-review run --kind code` (`--repo <path>` takes a project-root-relative repo path such as `api`, never an absolute folder). uiux reads no spec today: once Pal Center ships uiux `--page` (pal-center#311), pass one `--page <screen>` per changed screen (the names in `specs/NNN-slug/screens/`).
- **Codex down.** An exit 4 whose reason names 401, 403, `forbidden`, `unauthorized`, the models cache, a login or a quota is not retried: add `all: failed (<reason>)` to `codex.skipped` once, log `Codex down: skipped for this phase`, and skip every later Codex run of the phase (spec, code, uiux, fix now) without calling `pal-review`; the sign-off PR's review table carries the one line. Any other exit 4 is retried once. The next phase tries Codex again. Once Pal Center ships `pal-review health` (a cheap check of the Codex login and its MCP servers: exit 0 ready, 4 down with the reason), the session runs it at phase Start and Resume, and a 4 records the same skip before any review.
- **A clean tree.** Pal Center copies each repo for Codex (a detached worktree at HEAD plus its uncommitted changes and untracked files) when the review leaves its queue, which can be minutes after `pal-review run` while another review runs. A mutation check (the task reviewer's mutation check, a guard test's mutation run) editing that repo then puts its broken file in Codex's copy. So while a mutation check is running in that repo, or may start before the report prints, Codex (spec, code, uiux, a fix round's re-check) reviews a review set of the pushed commits, never the session's tree: `<KEY>-codex-<NNN>-<kind>` under `<workspace>/.pal-worktrees/`. Its name starts with the project key and a dash (`PC-codex-038-code`): that is how `pal-review` finds the project, and `worktree set "<name>" matches no project key` means the name is wrong (a folder elsewhere, such as `$TEMP`, is never a set): fix the name and run again, never wait. Build it with the SSOT repo at its root (`git -C <set> worktree add --detach <review set> <pushed docs/NNN-slug sha>`) and each repo under review at its project path (`git -C <set>/<path> worktree add --detach <review set>/<path> <pushed sha>`); a single-repo project has the root only. Run `pal-review` from it in a subshell, `(cd <review set> && "<pal-review>" run --kind <kind> --repo <path> --spec specs/NNN-slug)`, with the flags it would take from the set. Keep it until the run ends (exit 0, 4 or 5; after exit 3, until `pal-review wait` ends): Pal Center reads it when the review leaves the queue, and a review whose set is gone fails. Then remove it, components first (`git -C <set>/<path> worktree remove --force <review set>/<path>`), then the root (`git -C <set> worktree remove --force <review set>`), and `git worktree prune` in each; log `codex on snapshot <sha>`. Before making one, a folder of the same name (this phase and kind) that an earlier session left is removed the same way; a `<KEY>-codex-*` set of another phase may be another session's live review and is left alone. `--repo` names a repo inside the project (`.`, `api`): a folder elsewhere is refused (`project <key> has no repo "<path>"`, exit 4). Only when the review set cannot be made, or `pal-review` refuses it for another reason (or still refuses it after one rename), wait for the mutation checks to end and log `codex waited for mutation checks`. Once Pal Center ships `pal-review --rev <sha>` (pal-center#290), use it instead.
- Exit codes: 0 report printed; 3 still running (run `pal-review wait <id>` with the id from `Review <id> queued`, same Bash timeout, until it ends); 4 failed (**Codex down** above, or retry once); 5 skipped (put the printed reason in the PR body as the recorded skip: "Codex review: skipped (<reason>)").
- Severity:

  | Level | Meaning | What the session does |
  |---|---|---|
  | none | Nothing worth changing | Review passes |
  | minor | Polish or a local fix; no change to a journey, a contract or data | Claude fixes it, or dismisses it with a one-line reason in the report |
  | major | Changes a journey, a shared pattern, the design system, or more than one screen or module | Claude stops and asks the owner: the finding, why it matters, and the impact |
  | critical | Broken or unsafe: data loss, security, a journey that cannot be completed, an accessibility blocker | As major, listed first |

- Claude may argue a finding up or down a level, but a downgrade from major or critical is never silent: it is written in the report with the reason, and the owner still sees it.
- **Precondition and likelihood.** Every Codex major or critical the session rates is written with `precondition:` (what must be true for it to happen) and `likelihood:` (how often, under what timing), in the report and on the owner-stop page. A race that needs a sub-second window in a command-only tool (a CLI one person runs, with no service and no other user) is never critical: it is minor, or major when it can lose data or cross a trust boundary, and the downgrade is written with its reason.

## Workflow Overrides

Per-project deviations live in that project's CLAUDE.md. If none, the flow above applies as-is.
