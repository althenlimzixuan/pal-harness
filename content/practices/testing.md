# Universal Testing Philosophy

## Principles

- **TDD-first**: Write the failing test before the implementation. Always.
- **Fixtures over inline data**: Test cases live in `tests/{test_type}/{use_case}.json`. Never hardcode inputs or expected values inline.
- **Error-path fixtures are real**: a 422, 409 or 503 body in a fixture is copied from a real response (a handler test's output or the `openapi` example), never written by hand: a made-up body hides the real one's bug.
- **Test behaviour, not implementation**: If refactoring internals breaks tests, the tests are wrong.
- **Coverage gate**: 80% minimum, enforced in CI. Coverage is a floor, not a target.
- Tests are documentation. A test that requires comments to understand is a bad test.
- **CI-scaled waits**: a test that waits for a server's health or startup reads its limit from one
  CI-scaled constant per repo (longer when `CI` is set or on the self-hosted runner), never a
  literal such as 15 seconds. Testing Library's async queries scale the same way: the Jest setup
  file calls `configure({ asyncUtilTimeout: process.env.CI ? 5000 : 1000 })` once, and a `findBy*`,
  `findAllBy*` or `waitFor` never passes its own `{ timeout: N }`. golangci-lint's `--timeout`
  (`LINT_TIMEOUT`, `go_api.md` **golangci-lint**) and `go test -timeout` (`TEST_TIMEOUT`, `go_api.md`
  **The test timeout scales in CI**) scale the same way, so a slow runner needs no timing fix after
  sign-off.
- **Link tests.** Up front: symlink cases skip on the self-hosted Windows runner (its account cannot
  make symlinks without Developer Mode), and that is the rule, so it needs no findings stop (Pal Center
  phase 039, decision 153). A **link fix** (a fix for a major or critical finding where a path can leave
  its root, or a link or junction is followed out of it: `review.md` section 4) adds tests that make real
  links in a temp folder (`os.Symlink`; a junction with `mklink /J` or the Windows API), never mocks,
  one per case: the root itself a junction (still accepted); a junction inside pointing out; a
  symlink inside pointing out; a target that is itself a link; a plain path (still passing).
  Junction cases always run on Windows. **Symlinks on Windows:** a symlink case may skip on Windows,
  locally or on the self-hosted Windows runner, when the OS refuses the link, but only when a junction
  twin proves the same check on Windows and the Linux CI job runs the symlink case. The skip names both
  (`t.Skip("symlink refused (no Developer Mode); junction twin TestX proves it here; Linux CI runs it")`),
  and on Linux or macOS a skipped symlink case fails the run.
- **An external tool's wording.** A test of git's, or any other external tool's, own message (an error,
  a refusal, a status line) asserts its exit status, or one of a list of known wordings across versions,
  never one version's text: git's words change between releases, and CI's Linux git is not the PC's
  (Pal Center phase 039: CI went red on Linux on git's wording).

## Test Fixture Format

```json
{
  "description": "creates a user with valid input",
  "input": { ... },
  "expected": { ... },
  "mocks": { ... }
}
```

Load fixtures via a shared helper:
- Go: `testhelper.LoadFixture(t, "tests/unit_test/create_user.json")`
- Next.js / RN: `loadFixture('tests/unit_test/create_user.json')`

## Test Layers

| Layer | Tag / Config | Scope | Dependencies |
|---|---|---|---|
| Unit | (default, no tag) | Single function or component | All I/O mocked |
| Integration | `//go:build integration` / `jest.config.integration.ts` | Multiple layers together | Real DB + cache via testcontainers or docker-compose |
| E2E | `//go:build e2e` / Playwright | Full user journey | Full stack running |

Run in CI in this order: unit → integration → E2E. Never skip unit if integration passes.

## Go-Specific

- Mocks generated via `mockery --all --output mocks` (`make mock`, same settings in
  `.mockery.yaml`): flat, in a top-level `mocks/` folder, package `mocks`. Interface names are unique
  across the module (`go_api.md`, Make Targets). Never hand-write mocks.
- Integration tests use `testcontainers-go` for MySQL + Redis — no shared test DB.
- Table-driven test pattern is the default: `[]struct{ name, input, expected }`.
- `//go:build integration` tag keeps unit test runs fast.
- **Slow tests run in parallel.** A Go test that runs a real process (git, a CLI, a server) or takes
  over 1 s calls `t.Parallel()` first, unless it uses `t.Setenv`, `os.Chdir` or other process-wide state
  (a package variable it swaps, a fixed port), which is named in a comment. `GOFLAGS=-p=1` limits
  packages, not the tests inside one, so this is where a slow package gets faster (Pal Center's
  `internal/usecase`: 1,588 tests, none parallel, the 100 slowest 70% of its 318 s). A package over 2
  minutes last time is measured with `pal-harness gotest slow --dir <module folder> <package>`, which
  lists its slowest tests as `serial` or `parallel`; its slow serial tests become a task in the phase
  that changes the package, or a backlog card.
- **Local runs use less memory.** Every local Go test run, by a session or a subagent, sets
  `GOFLAGS=-p=1` and `GOMEMLIMIT=2GiB` in the command's environment
  (`GOFLAGS=-p=1 GOMEMLIMIT=2GiB make test`), so `make test` follows them with no Makefile change:
  one package at a time, under a 2 GiB soft limit, so low memory does not kill the run. CI never sets them.
- **A subagent runs only the Go packages its task changed** (and their importers when it changed an
  exported name), never `./...` or `make test`. The session runs the full suite in package groups
  (`.pal-harness/skills/phase/references/subagents.md`, section 2).
- **A new name needs a stub for its RED run.** In a typed stack where a missing name stops the build (Go,
  TypeScript with type checks, Rust), a test that uses a function, method, field or type the code does not have
  yet cannot build, so the run names no test (`undefined: X`, `[build failed]`): a build failure is not RED
  evidence. For the RED run, add the smallest stubs that compile: the declaration with a zero value or a
  "not built" error (`errors.New("not built")`), a new interface method also on each hand-written fake. Commit
  the tests and fixtures alone (the package may not build at that commit); the stubs stay uncommitted and
  become the start of the code commit. The RED lines then name each test (`--- FAIL: TestX`), and the report
  says `Stubs for the RED run: <names>` (Pal Center phase 037, Tasks 5 and 8).
- **A migration task runs its package whole.** A task that adds or changes a migration runs, in its
  **Prove it** and before it reports done, never `-run` filtered tests only: (1) the whole migrations
  package (`go test <migrations package>`, no `-run`); (2) each migration's up and down test, or its
  apply-twice test; (3) every other package with a test that reads the migration list or the schema
  version, found with `git grep -l "<migrations folder or embed name>" -- '*_test.go'`. It is the
  exception to the line above. A migrations package over 6 minutes last time is run whole by the
  controller right after the task, before the next task is dispatched, never only at the end. The log
  says `migration check: <package> whole, green` (Pal Center phase 028: Task 1's new migration broke
  the company migration test in its own package, found only in Task 2).
- **Long runs stay in the foreground.** The Bash tool moves a command that passes 600 s to the
  background, and its result is lost or read late. So:
  - every full local Go run (the full check, a fix round's check, a package group) runs as
    `timeout 580 <command>` (a final check that runs `make coverage` as a job instead: `go_api.md`,
    **Coverage locally.**; that job is its full run) in the foreground, with a Bash timeout of 600000 ms: the `timeout` ends
    it first, with exit 124;
  - **Groups sized by last time.** Every controller Go run (the full check, a fix round's check)
    starts with `pal-harness gotest groups --dir <module folder>` and runs each heavy package, then each
    group it prints, as
    `GOFLAGS=-p=1 GOMEMLIMIT=2GiB timeout 580 pal-harness gotest run --dir <module folder> -- <the repo's go test flags> <its packages>`,
    with `pal-harness mem` before each, in the foreground (Bash timeout 600000 ms). `gotest run` keeps
    each package's wall time with its build and link (Go's `ok <package> <N>s` leaves them out, and
    they are most of a group of many small packages) in a times file shared by every worktree, and
    stops itself at 570 s, ending the test binaries too. `groups` puts a package alone when it is heavy
    and packs the rest into groups of at most 400 s by the slowest of their last three runs. The log
    says `go groups: <K> (heavy <package> <N>s, …; groups <N>s, <N>s)`. With no times yet (exit 1), it
    splits the light packages in two, the heavy ones taken from CI's `ok` lines as `--alone <package>`,
    and the run records them (Pal Center phase 036: "the rest" cut at 580 s, `worktreeset` 196 s heavy
    unseen);
  - **a task's test command is written into the plan the same way**, since an agent copies it word for
    word and the Bash tool can move a command with no timeout of its own to the background after about
    180 s: the plan reads each package's last time (`pal-harness gotest groups`; with no times yet, CI's `ok <package> <N>s` lines); a
    package over 2 minutes is run as `timeout 580 <command>` (Bash timeout 600000 ms); a package over
    6 minutes (Pal Center's `internal/usecase`, about 7) is split in the plan up front: the task runs its
    own tests (`go test -run '<their names>' <package>`), and the whole package is left to the
    controller's group run, where it runs alone;
  - **One heavy package at a time.** A **heavy** package took over 2 minutes last time (`gotest groups` prints it `heavy`; with no times yet, CI's
    `ok <package> <N>s` lines) or was cut by low memory before (passed as `--alone <package>`). Every controller Go
    run (the full check, a fix round's check, a package group) runs each heavy package alone, as
    `timeout 580 <command>` with `pal-harness mem` before it (`--wait 9m` on exit 1), then the light
    packages in the groups `gotest groups` prints, so low memory never kills a run with two heavy packages in it (Pal Center
    phase 028 lost a fix-round run that way). The log says `go heavy: <package> alone (<N>s)`;
  - Exit 124 is not a failure and not a fix round: run `pal-harness gotest groups` again (the times
    file now holds what finished, and the cut package as cut, so it goes alone), then run only the cut
    group's packages that have no result yet, in the groups it prints. A group that exits 124 again is
    split in two.
  - A command that cannot be split and passes 9 minutes (a local native build, `npm ci` with no cache),
    or `make coverage` once the full Go run passes 6 minutes (`go_api.md`, **Coverage locally.**), runs as `pal-harness job start` and is waited on with `job wait` (`devops_cicd.md`, **Long builds.**).

## Windows security tests

Tests of ACLs, accounts, tokens, privileges, window stations, services or named pipes must pass in
the owner's interactive session and as the self-hosted runner's standard user in session 0.

- **Compare SIDs and rights, ACE by ACE:** the ACE type, the trustee's SID (compared as a SID, with
  `EqualSid` or its `S-1-…` string), the access mask and the inheritance flags. Never compare a security descriptor's `String()`
  (x/sys prints the owner and the group too), a whole SDDL string or an account name: the owner,
  the group and the names change with the account, the machine and the language.
- **Every precondition is explicit.** What a test relies on (a folder exists or not, inheritance on
  or off, the caller's groups, a privilege) is set up by the test and asserted before the step under test,
  never left to how the machine happens to be.
- **What session 0 lacks is checked, not assumed.** A test that needs an interactive window station
  or desktop checks for it and skips with the reason
  (`t.Skip("needs an interactive window station; session 0 has none")`). The skip is listed in `summary.md`.
- **Session-0 run:** a phase that touches these tests runs them once as the runner's account before
  its PR (the phase's `references/build.md`, section 6).

## Next.js / React-Specific

- React Testing Library: query by role and label, not by CSS class or test ID.
- MSW (Mock Service Worker) for API mocking — no `jest.mock('fetch')` or axios mock adapters.
- Playwright for E2E: test critical user journeys, not every UI state.
- Snapshot tests are discouraged — they break on styling changes and don't verify behaviour.
- A new npm advisory in test tooling goes through `audit-ci.jsonc` as `devops_cicd.md` (Security in CI) says.
- **Jest shims** for native modules export only what the native module exports. A parity test
  compares the shim's export list with the native module's, so a shim cannot hide a call the
  device does not have.
- **Focus tests.** A jsdom test of where focus lands after a dialog waits until the dialog is gone
  (`waitForElementToBeRemoved`, or `waitFor` on its absence), then asserts `toHaveFocus()` on the exact
  target element, never that focus merely left the dialog or is not on `body` (phase 038's focus test
  passed under its mutation until it did both). A target that depends on the real browser (a Cancel or
  Escape return, a native `<dialog>`, `autofocus`, `inert`) also gets a line in the task's **Prove it**,
  `Browser check (QA): focus on <target> after <action>`, which the QA pass runs in a real browser
  (`references/qa.md` in the phase skill). With no `harness.qa_command`, the task runs it itself in the
  browser tools against the dev server, like a render check: a screenshot
  `specs/NNN-slug/screens/task-K-focus-<action>.png` and the log line
  `browser check: focus on <target> after <action>: pass|fail (<where focus was>)`. Where no browser
  reaches the screen (a mobile app), it becomes a step of the owner's staging test; it is never dropped.

## What Not to Test

- Framework internals (Gin routing, GORM query building, Next.js rendering)
- Generated code (wire_gen.go, swaggo docs, shadcn/ui components)
- One-line utility functions with no branching logic
- Third-party library behaviour

## Test reports

- **One run, on the final commit.** CI runs the tests once on each PR's final commit; that run makes
  the reports, except the staging reports (regression, and the load test when requested), which come
  from the staging deploy of the merged sign-off. A job whose fingerprint already passed (the CI gate, `devops_cicd.md`) skips its tests, so a
  promotion only builds and deploys. Reports live in the SSOT repo, so committing them never changes the code
  under test. In a single-repo project the final commit is the last commit that changes code;
  report, review and state commits after it do not make a report stale. Until CI has report jobs, the session runs the reports once, locally, on the final commit.
- **One report command.** Each project has one (`make reports`, or `npm run reports` in a Node-only
  repo) that writes every report the phase needs on the final commit into the phase's `_test_reports/`
  folder (regression and the load test come from staging once it exists). Until CI has report jobs
  (CI's report jobs run the same command), the session runs it once, after the last review fix, on
  the final commit: not before the fixes, and not per reviewer. A Node-only repo with no `reports`
  script (a static site) gets one in its first phase, as task 1: a copy of
  `.pal-harness/templates/reports.mjs` in `scripts/`, with `"reports": "node scripts/reports.mjs"` in
  `package.json` and its report steps filled in, run as `npm run reports -- --out <dir>`.
- **The report command starts with a preflight** that fails in seconds, with the fix in one line:
  `go version` against `go.mod` (run with `GOTOOLCHAIN=local`, so no toolchain is downloaded
  mid-run), bash on the PATH (on Windows, pass Windows paths into bash through `cygpath -u`), and the
  dependencies installed.
- **The report command carries its own Windows settings.** The session runs only the one command
  (`make reports OUT=<dir>`), with nothing typed in front of it. On Windows the script itself sets
  what the host needs: in a Go project `TESTCONTAINERS_RYUK_DISABLED=true` (Docker Desktop's Ryuk
  container does not start there), `GOTOOLCHAIN=local`, and the `bin` folder of the toolchain
  `go.mod` names (`toolchain go1.26.0`, else its `go` line) first on PATH, failing in the preflight
  with the install line when that toolchain is missing. A script that lacks them: the review stage
  runs it once as
  `TESTCONTAINERS_RYUK_DISABLED=true GOTOOLCHAIN=local PATH="<toolchain bin>:$PATH" make reports OUT=<dir>`,
  logs `report settings: on the command line (script lacks them)`, and the next plan gets a task to
  move them into the script (LFPV's `api/scripts/reports.sh`).
- **One report at a time:** the command runs the components' reports one after another. Two Jest
  processes never run at once (on Windows they collide on the transform cache with EPERM); if EPERM
  still appears, that run uses `--no-cache`. Jest full runs and the report command pass
  `--maxWorkers=2`, after `pal-harness mem` (`devops_cicd.md`, **Free memory before heavy runs**).
  A Jest suite that fails with `0xC0000142` on Windows is re-run alone, as that section's step 5 says.
- **Location:** `_test_reports/<component>/<YYYY-MM-DD-HH>-<NNN-slug>/` in the SSOT repo, committed.
- **Every phase:** `unit_test.html`, `test_coverage.html`, `regression.html`,
  `profiling.html`, and a numbered `summary.md` (pass/fail counts, coverage %, slowest calls, the paired speed check
  against the base commit, verdict against the thresholds below).
- **Regression timing:** once the project has staging, regression (and the opted-in load test) runs on
  staging after the sign-off PR merges, and its report joins the phase folder before the owner's staging
  test. Until the project has staging, regression runs with the other reports on the final commit,
  before the sign-off PR.
- **On request only:** `load_test.html`, a load test against staging. The owner asks by adding
  "include load test" to the spec reply.
- **Blocking problems:** coverage under 80%; a failing test; an API call's p95 more than 20% slower,
  or a web page's Lighthouse performance score 5 points or more lower, than the previous code (the
  first phase sets the baseline). Claude gets 3 fix rounds, then the session asks the owner (a "needs you" notification).
- **The paired speed check:** the previous code (the phase's base on `origin/dev`) and the new code
  run in paired, alternating runs on the same machine in one sitting (old, new, old, new; 10 pairs by default and at least 5
  pairs).
  - **Both sides from twin copies on one drive.** Base and new each run from a detached copy made for the
    check, side by side: `git -C <component> worktree add --detach "$TEMP/speed-<repo>-<short new sha>/base"
    <base sha>` and `.../new <new sha>`. One side never runs from the set and the other from elsewhere: the
    drive each side runs from (or how this PC scans it) moves the p95 (Lim Family Password Vault phase 022:
    base on C: against new on D: flagged 5 calls with identical code). Both copies are removed after
    (`worktree remove --force`, then `worktree prune`). `summary.md`'s speed line names them:
    `sides: base <sha> <path>, new <sha> <path>, one drive <X:>`. A same-code control (the new code against
    itself) runs only to settle a flag on a call whose code did not change.
  - **The median of the pair ratios.** For each call, each pair gives a ratio, the new p95 over the
    old p95. A slowdown counts only when the median of the pair ratios is above 1.20 and the median
    difference is over 2 ms: Windows timers step in about 1 ms, so a 3 ms call can read 33% slower
    with nothing changed.
  - **Outliers are named, not re-run.** A pair whose ratio is above 1.5 times the median, or below the
    median divided by 1.5, is an outlier: `summary.md` names it (`outlier: pair 7, /api/v1/x old
    4.1 ms new 9.8 ms`), and it stays in the median.
  - **A flagged call is re-run alone:** `pal-harness cpu --wait 9m`, then 5 pairs of that call only.
    The re-run's result replaces the call's, and `summary.md` says `re-run alone: 5 pairs`. It is
    never a whole second sitting.
  - `summary.md` records the base commit, the two sides' paths, the number of pairs, and per call the median ratio and the
    median difference. The earlier report's numbers are context only, never the comparison.
  - **A quiet machine first:** run `pal-harness cpu --wait 9m` (Bash timeout 600000 ms) before the
    pairs. Still busy (exit 1, the owner gaming or another build): run anyway and write
    `CPU busy: N%` on `summary.md`'s speed line. A slowdown measured that way counts only after its
    re-run alone on a quiet CPU. Exit 2 (a platform it cannot read) is noted, and the run goes on.
- **Every claim cites its source.** Each numbered line of `summary.md`, and each claim in its notes,
  ends with its source in brackets: a report file (`[unit_test.html]`), a command and its exit code
  (`[make reports, exit 0]`), or a file and line (`[infra/x_test.go:40]`). Before the reviewers are
  dispatched, the session reads each claim against its source and corrects it.
- A missing, empty or stale report is a review finding. Staging reports must match the tree hash of
  the staging deploy; every other report must come from the PR's final commit.
- **A report the project cannot make yet.** One that does not apply to the stack (Lighthouse with no web
  surface) is recorded as "n/a" with the reason. One that applies but has no tooling becomes a task in
  the project's first plan; until it ships, the report is a recorded skip, not a blocker.
- **Suggested tools:** gotestsum and Go's cover tool, `jest-html-reporter` (not `jest-html-reporters`)
  and Istanbul, pytest-html, Playwright's HTML report, pprof, Lighthouse, k6 (load).
- A report that shows results other than this run's (demo data, a template placeholder) is a
  stale-report finding. Its pass and fail counts must match `summary.md`.
- **Screenshots:** a project with a web or desktop UI keeps a copy of
  `.pal-harness/templates/screens.spec.ts` in its e2e folder, with its pages listed. It runs on the
  project's own Playwright set-up and saves every page in light and dark, at the default width and the
  narrowest supported one. The first UI phase without a copy adds a task for it. The review stage runs
  it when screens changed (the phase's `references/review.md`, section 1). A web project without
  Playwright (a static site) uses `pal-harness screens --out <dir> [--widths 1280,360] <url>...`
  instead, its pages listed in the plan: the installed Chrome or Edge, headless, every page full length
  in light and dark at each width, no Node package needed. A React Native app uses
  `pal-harness screens --serial <id> --out <dir>` with its screens in `doc/screens.yaml`
  (`package:`, then `screens:` with each `name` and the `link` that opens it in the app), which the
  first phase that changes a screen adds. Both refuse a blank (one-colour) capture and exit 1 naming it.
- **Measurements:** sideways overflow and element positions on a web page are measured with
  `pal-harness measure [--widths 320,360,768,1280] [--select <css>]... <url>...` against the local preview (or
  `pal-harness serve <built folder>`), never rebuilt by hand in the browser tools. It runs the installed Chrome or
  Edge headless, needs no Playwright, and prints `scrollWidth` against `clientWidth` per page and width, the
  elements that stick out, and each `--select` element's box and right gap; exit 1 on overflow. Its lines go in the
  task's log as the Render check's evidence.
- **Evidence pages** (a rendered summary, a screenshot folder, a `pal-harness render` page) open in
  the browser tools through `pal-harness serve <folder>` (`http://127.0.0.1:<port>/`), never as
  `file:` URLs, which the browser tools refuse (the phase's `references/qa.md`, section 2).
