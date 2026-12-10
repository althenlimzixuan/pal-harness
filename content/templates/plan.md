# <NNN> — <Title>: plan

- **Status:** Draft
- **Spec:** `spec.md` (approved on YYYY-MM-DD)

> Reads in about 10 minutes. There is no plan stop: building starts once Claude's plan review passes.
> Over 8 tasks (cut by task count, never by size): this file holds the summary and Part 1's tasks (up to 8), and each
> later part goes in `plan-2.md`, `plan-3.md` …, reviewed one part at a time.
> Lean: each task names its files, tests and commands, with the code in a line or two; a full code block
> only for exact text you will read, a contract or schema, or a signature several tasks share (about 6 KB a task).
> Written in plain English for you: no jargon, and a diagram's labels are words you would use.

## Summary

1. (The tasks, one line each: "Task 1 — …".)
2. (Repos touched.)
3. (Risks and choices flagged for you.)
4. (What you can test at the end.)
5. (Build approach and its reason: see below.)
6. (Reports this phase will produce: see below.)

## Build approach

**inline** or **subagent** — (the reason in one line: size, number of repos, API change.)

## Reports

- Every phase: unit tests, coverage, regression, profiling, and a numbered summary.
- Load test: only when you said "include load test" in the spec reply. Included: yes / no.
- Not applicable here: (report and reason, or "none".)

## Gate dry-runs

Each gate (a grep, lint rule or script that decides a task is done), run before the plan review.
"none" when no task has one. Each row names its RED-by-mutation step: the break, made in the file and
the state the task runs the gate in (a file the task creates is untracked then: `git grep --untracked`),
and the failing output expected.

| Gate (task) | On the current tree | RED-by-mutation step (the break, in the task's state) | On a planted bad sample |
|---|---|---|---|
| (command) (Task N) | (N matches, all real hits; or the false hit's file:line) | (the line planted in which file, tracked or not) | fails, as it should |

## Deletes and locks

"none" when no task deletes anything or fires a callback under a lock. A helper that deletes files
or folders lists its link and junction test cases.

| Delete helper (task) | What it deletes | The read-only check first (proves the target is its own) | Link and junction test cases |
|---|---|---|---|
| (helper) (Task N) | (files, folders, rows or keys) | (a marker it wrote, a path under its own root, a row it owns) | (a link inside pointing out; the target itself a link) |

| Callback under a lock (task) | Lock held | What the callback may take (never the same lock) |
|---|---|---|
| (callback, event or hook) (Task N) | (lock) | (locks or calls it makes) |

## Owner-run commands

Commands only you can run, with their exact text, in the order ship needs them. "none" when there
are none. Every value you are asked for gives its exact format and an example: an IAM member is
`user:<email>` (`user:owner@example.com`), a project is its ID, not its name (`lfpv-prod-123`), a
region is its code (`asia-southeast1`).

1. (where to run it) `(the exact command)` (what it does, in one line)

A Terraform step lists, in its folder and in order: `gcloud auth application-default login` (once
per PC, or when it has expired); `terraform init -backend-config=backend.hcl` (or the project's
backend file) when the folder has no `.terraform/` yet; the `plan` and the `apply` with the exact
`-var-file`; and the GCP project ID they act on. Every `gcloud` command passes `--project <id>`.

Every production secret change (add, disable, destroy or rotate a version, set a new secret) is a step
here, never a session task: the shell, the command with a placeholder for the value (never the value),
and the check the session runs after your "done" (`gcloud secrets versions list <name> --project <id>`).
A step that stores a value checks it first with `pal-harness secret check`, in Command Prompt:

```bat
notepad %TEMP%\secret.txt
go run github.com/althenlimzixuan/pal-harness/cmd/pal-harness@v<VERSION> secret check --file %TEMP%\secret.txt --url --scheme rediss --port && gcloud secrets versions add <name> --data-file=%TEMP%\secret.txt --project <id>
del %TEMP%\secret.txt
```

(paste the value in Notepad, save, close it; the check's flags fit the value's shape, none for a token)

A cloud set-up handover (Terraform, Firebase, gcloud, a console) starts with a branch check
(`git -C <folder> switch <branch>`, `git -C <folder> pull`, `git -C <folder> branch --show-current`
printing it), names the shell above each block (`Command Prompt` by default, `admin PowerShell` only
where needed, never mixed, never a Git Bash-only command such as `tr`, `tail` or `$HOME`), and lists
before the first `apply`:

**Console prerequisites** (each with its console link and how to tell it is done: terms to accept,
billing linked, APIs to enable; "none" when there are none)

1. (the console step) (link) (done when: …)

## Before the review

Filled in by the plan's writer before `pal-review-plan` runs; the reviewer gets it with the spec's test
script and the gate list. Each line is answered with task numbers, or `n/a: <why>`. A line marked done
that is not is a major finding.

1. Each test-script step (under `no-owner-test`, each What to expect now line): its task, its evidence (a test name, a
   named screenshot or a measured value) and, for a step QA walks, the QA seed that drives it or the spec's
   `QA: owner test only` reason (under `no-owner-test`, a `QA: known gap` line's proof and the task that makes it). (F-NNN step 1: Task 2, `TestX`, seed `project QC`; step 2: Task 3, `screens/task-3-home.png` …)
2. Each **Existing behaviour** item: its test, named screenshot or measured value.
3. The repo's gates, by name (its `CLAUDE.md` check line and each CI job): the task whose **Prove it** runs
   each. (`npm run check`: Tasks 1–4; CI `quality`: Task 4 …)
4. Each migration: its up and down test (or an apply-twice test), and the task that runs its package whole
   and every package whose tests read the migration list.
5. Each generated file (mocks, `wire_gen.go`, `openapi.yaml`, sqlc, generated clients): made again in the
   task that changes its source, before the tests that use it.
6. Every task writes its test first: the failing-test commit comes before the code.
7. The earlier majors and the harness list (`pal-review-plan` check 0): each one, answered.
8. Each spec feature: its tasks. (F-012: Tasks 1, 3; F-013: Task 4 …)
9. Each owner-facing name (a label, button, field, setting or key the owner sees or types): where the
   spec fixes it. A name the spec does not fix is an owner question before the review, never made up here.
10. The QA copy's changes (fakes, seeds, folder redirects, QA config): their own task, or `n/a: <why>`.
11. Each generator a task runs (mocks, `openapi.yaml`, sqlc, bindings): every file it writes, read from
    its config or a dry run, not from memory, each in that task's file list.
12. Each **Values from data:** source: looked up (the Grep or command, and what it found), its type
    matching.
13. Each **Gate dry-runs** row: run on the current tree, its hit count, each hit a real hit or fixed
    (no false hit left).

## Tasks

One block per task.

### Task 1 — (name)

- **Repo and files:** (repo; files to create or change)
- **Model:** sonnet (or `Model: opus (<why>)`: a new design or shared pattern several tasks build on, concurrency or locking, a security or trust boundary, a data migration, or a contract change across repos; a Sonnet implementer that failed its review twice goes up at run time, never in the plan)
- **Test first:** (test file) with fixture `tests/(test_type)/(use_case).json`. RED evidence: the failing
  test names, from the run's own output (the command and the lines that name each test), never a count.
  A test that uses a name the code lacks lists the throwaway stubs its RED run needs (`testing.md`, **A new
  name needs a stub for its RED run.**): each name and what it returns; they stay out of the test commit
- **Guard tests:** (optional: tests that pin behaviour already there and pass on their first run, each
  with its reason; each one's RED is a mutation run: break the code it guards, see it fail, restore.
  Each names its RED-by-mutation step: the break, the command and the failing output expected)
- **Code:** (what makes the test pass, in a line or two. A screen with several independent save
  buttons, such as switches or forms, says "saves per item": each save sends only its own item, and a
  late answer never overwrites another item's value or a newer value of its own)
- **Values from data:** (a task that builds text from data, such as a message, a label, a path or a
  line naming a repo: each value it puts in, with its source field and type, for example
  "repo: `project.yaml components[].repo`, string `owner/name`"; delete this line otherwise)
- **Prove it:** (the exact commands, the repo's lint script among them and its typecheck script
  (`npm run typecheck`, never a bare `tsc --noEmit` or `npx tsc`), and the result to expect. A mock is
  `make mock`, or one interface as `go_api.md` **Mocks.** writes it: `go run
  github.com/vektra/mockery/v2@v2.53.7 --name <Interface> --all=false --dir <its package folder> --output mocks`;
  `--dir` is that package's folder, never a parent such as `internal`, even when the repo's `make mock`
  uses one. A repo whose mocks still mirror the package tree writes the package's path into `--output`
  (`--keeptree=false --output internal/mocks/<package>`).
  Code for one OS adds the other OSes' checks, such as `GOOS=linux go vet ./...`,
  `GOOS=darwin go vet ./...` or `cargo clippy --target x86_64-unknown-linux-gnu`. A task that runs Go
  tests in WSL, where WSL's git is older than 2.28, lists
  `Known WSL-only failures (git <version>): <tests>; CI's Linux job proves them` (`linux-check.md` section 2). A task that
  changes QA sample data or a screen adds the project's QA checks command, from its `CLAUDE.md`
  line `QA checks: <command>`, expected green. A dialog whose focus target depends on the real browser (a Cancel or
  Escape return, a native `<dialog>`, `autofocus`, `inert`) adds `Browser check (QA): focus on <target> after <action>`
  (`testing.md`, **Focus tests.**). A Go package that took over 2 minutes last time (`pal-harness gotest groups`; with no times yet, CI's `ok` lines) runs
  as `timeout 580` (`timeout 580 go test ./internal/usecase/...`); one over 6 minutes runs only the
  task's own tests, `-run '<their names>'`. A task that adds or changes a migration runs the whole migrations
  package, each migration's up and down test and every package whose tests read the migration list
  (`git grep -l "<migrations folder>" -- '*_test.go'`), never `-run` filtered tests only (`testing.md`, **A
  migration task runs its package whole**))
- **Render check:** (UI tasks whose spec gives pixel values, such as a grid size, a row height or a
  width: the values; the sample data that fills them (the longest real label, the most rows); and
  the screenshot `specs/NNN-slug/screens/task-K-<name>.png`, taken once with that data and looked at
  before the task is done: nothing overlaps, is clipped or is cut off. A visual asset with a size
  target in the spec is measured with `pal-harness bounds <png> --bg <hex>`, and the log line gives
  the result against the target: `mark width 46% (target ≥ 40%)`. On a web page, widths and
  positions are measured with `pal-harness measure --widths <list> [--select <css>]... <url>`, and its
  lines are the evidence: `/ at 320: scrollWidth 320, clientWidth 320: ok`)
- **Largest font:** (mobile apps: the first task that builds or restyles shared UI parts, the parts
  other screens reuse or the type scale, with or without pixel values. On a phone, in that task, at
  the phone's largest font in English and in each other language the app ships:
  `specs/NNN-slug/screens/task-K-<name>-large.png` and `task-K-<name>-<lang>-large.png`
  (`react_native.md`, **Largest font and other languages**). A word split inside itself, text past
  its box or a button under the navigation bar is a finding. When a native change keeps the phone's
  test build from loading the task's code, the test build moves ahead of that task; the check never
  moves behind it)
- **Compare task:** (when the spec has a **Prototype:** line: one compare task after each covered
  screen's build task. It puts that screen's screenshot beside the prototype's, lists every
  difference in layout, colour, type, spacing and wording, and fixes them in the task until none is
  left; a difference it cannot settle becomes an owner question, never a silent pass)
- **Existing behaviour:** (restyle tasks only: each badge, figure, link, control and state the
  screen shows today, and what covers it: a test, a named screenshot or a measured value)
- **Spec version:** (a task that adds or pins a UI or doc library, such as Swagger UI, Redoc or a
  Markdown or chart renderer: the spec or format version it must support, such as `OpenAPI 3.1`, and a
  prove-it step that renders the project's real file in it, the served page in the browser tools or
  `pal-harness measure`, not a sample)
- **Native versions:** (a task that adds or upgrades a native dependency: the resolved versions of
  the shared libraries it pulls in, against the existing native modules)

A phase that changes the mobile app has a task that bumps the app version (the runbook's release
step).
- **Commit:** (the commit message)
