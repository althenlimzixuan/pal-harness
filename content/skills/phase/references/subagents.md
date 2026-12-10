# Subagents in a larger build

A larger phase builds with `superpowers:subagent-driven-development`: one fresh agent per task, a review after each
task (`references/build.md`, section 3). This file is what the session, as the controller, tells and checks the agents. An agent dispatched with the Agent tool outside a workflow uses the tiers of `workflows.md` section 3 **Models.**: `model: "sonnet"` for implementers and fixers unless the plan says `Model: opus (<why>)`, `model: "haiku"` for waiters.

## 1. The brief

Hand each fresh agent its task text, its worktree path, and the paths of `testing.md`, `workflow.md` and the stack
practice. The brief says TDD is required for the task: commit the failing test alone (`Add failing test for <behaviour>`,
tests and fixtures only), run it before any code (a new name: with throwaway stubs, `testing.md`), and report, for each new test, the RED output by name. A test the plan
lists under **Guard tests:** passes on its first run; its RED is a mutation run (break the code, see it fail, restore),
`RED by mutation: <test>`. Local Go test runs set `GOFLAGS=-p=1 GOMEMLIMIT=2GiB` (`testing.md`); the type check is the repo's script, named in the brief (`npm run typecheck`, never a bare `tsc --noEmit`: `workflow.md`). The brief also tells implementers:

1. **One report, once,** by `.pal-harness/templates/implementer-report.md`: its three gates (test
   first, green and lint, full test run), at most 60 lines, ending `End of report.`, with nothing
   sent after it. They never wait on their own background work: every test, lint and build runs in
   the foreground and has ended before the report (`devops_cicd.md`, **Free memory before heavy runs**);
2. to read the full test run's own exit code, report it as `Full test run: <command>, foreground, exit <N>`, and report a timeout as a failure, never a pass (one hid a broken test in phase 015);
3. to check the **Known findings** list below before reporting;
4. **No background work.** Never `run_in_background`, Monitor or a background wait or loop: a command
   that may pass 2 minutes runs as `timeout 580 <command>` (Bash timeout 600000 ms), so the tool never
   moves it to the background; a long wait is `timeout <N> <wait>` in the foreground. Before the report,
   it finishes or stops every background command, Monitor and watcher it started or the tool moved to
   the background (TaskStop), and names each on the report's `Background work:` line;
5. to fix the brief's **Carry-over** list first, when it has one (section 2, step 4);
6. for a fixer (a task's fix rounds, the final fixer, the review's fix rounds): a fix changes behaviour the owner can
   see or reach (text, controls, defaults, what an answer or a click does) only as far as its finding says. When the
   finding cannot be fixed without more, leave that part and report it under **New question**: what it would change
   and why. The report's **Findings fixed** names each finding with the test that proves it; a **layout fix** adds
   screenshots at the narrowest supported width, 1280 px and the finding's width (`references/review.md`, section 4);
7. **Stand down.** Every dispatched agent (implementer, fixer, reviewer, reports) is told: when the controller tells
   you to stand down, stop at once. Send no report, handback or message after it, and stop every background command,
   Monitor and watcher you started;
8. **Own packages only.** A Go task runs only the Go packages its task changed, plus the packages that import them
   when it changed an exported name (`go test <its packages>`, with `GOFLAGS=-p=1 GOMEMLIMIT=2GiB`). It never runs
   `./...` or `make test`: a full run is cut by low memory or the 10-minute tool limit. The controller runs the full
   suite (section 2, step 7). A task that adds or changes a migration also runs the migrations package whole, its up and down tests and every package whose tests read the migration list, never `-run` only (`testing.md`, **A migration task runs its package whole**);
9. **Saves per item.** For a screen with several independent save buttons (switches, forms): each save sends only its
   own item, and a save that answers after a newer one never overwrites another item's value, or a newer value of its
   own item. A test saves two items close together, with the first answer arriving last, and checks both values;
10. **QA checks.** A task that changes the QA sample data (the spec's **QA seeds**, the project's sample-data files)
    or a screen runs the project's QA checks before it reports done: the command on the project `CLAUDE.md` line
    `QA checks: <command>` (Pal Center: `cd desktop && npm run qa`), from the SSOT root, after `pal-harness mem --wait 9m`,
    in the foreground with a Bash timeout of 600000 ms, after its other test runs have ended; a run cut short by low memory re-runs on its own
    (`devops_cicd.md` step 4). A red check is fixed in the task like a failing test. With no such
    line, it runs `screens.spec.ts` when there is a copy (`references/review.md` section 1 item 6), or reports `QA checks: none named`;
11. **Stale diagnostics.** Told to every dispatched agent (implementer, fixer, reviewer): editor and language-server diagnostics shown after an edit (its own or another agent's) are stale; only the repo's build, typecheck, lint and test commands count, and a diagnostic none of them reproduces is never fixed or reported (`workflow.md`, **Editor warnings can be stale.**; phase 038's were stale after every agent edit).

**Known findings.** Each one cost a fix round in more than one phase:

- no lock held across a network call, a process start or a wait on another lock;
- a retry re-reads its rule and its target before acting again, never the values it read before the failure;
- a missing source (a file, a service, a setting) shows as a visible state with its reason, never a silent pause or an empty list;
- `openapi` required fields match what the handler always sends, and what it validates as required.

## 2. The controller

1. **A cut-off agent.** A cut-off is a stand-down, a timeout, an agent out of context, the second
   time an implementer reports "waiting on background work", or a report that repeats a section it
   already sent or runs past `End of report.` (at once). Stop it with TaskStop and ignore anything it
   sends later, unanswered. After one cut-off the session takes the work over itself, inline, from
   the last good report, and never dispatches a fresh agent for it (one of the task's fix rounds).
   A report with no `Background work:` line, or one naming a task still running, goes back. Output
   from an agent's background work that arrives after its report is a stray: stop it with TaskStop,
   ignore it, and log `stray background work stopped: Task K <id>`.
2. **A stale reply.** Accept a reply only when it quotes that message's first line (the latest fix message); send an
   older one back once with the latest message, and never act on it. A fixer's report missing a finding from its
   **Findings fixed** goes back.
3. **The red run, by name.** List every new test by name from the task's diff (Go `func Test…`, Jest and Playwright
   `it(` / `test(`, Rust `#[test] fn …`) and find a RED line for each in the report.
   A name with no RED line goes back to the implementer before the task reviewer is dispatched; now that the code
   exists, its RED can only come from a mutation run, `RED by mutation: <test>` (no fix round, no review round). A
   test that stays green under the mutation is rewritten (a fix round). Gate 1: `git log --name-only <base>..HEAD` shows the test commit, with no code file,
   before the task's code (only a Carry-over commit may come earlier); otherwise a fix round. Gate 3 goes into sdd's
   ledger as `Task K: tests <command>, foreground, exit N`; one with no Gate 3 line, `background` in it, or no exit
   code goes back. The review needs a clean lint run.
4. **Carry-over.** After task K's review, each minor the reviewer marked should-fix that its own
   rounds did not fix goes on a **Carry-over** list in task K+1's brief. Task K+1's implementer fixes
   them first, in their own commit (`Fix Task K review minors`), and task K+1's review checks them; it
   is not a fix round. The last task's carry-overs go to one fixer before the whole-branch review.
   This keeps the fix wave before the PR small.
5. **Tag deferred minors at triage.** Write each minor the task's review leaves open into sdd's ledger, at triage,
   with one tag: `Task K: minor (deferred) [carry]: <one line>`. The tags are `carry`, `final`, `later`, `issue`:
   `carry` for the next task's Carry-over (step 4), `final` for the one fixer before the whole-branch review, `later`
   for a `doc/later.md` line, `issue` for a real bug that becomes a backlog issue. Once fixed, write `[fixed]` over the tag, or append `Task K: minor (deferred) [carry] [fixed] in <commit>`: it closes every `carry` (or `final`) minor of task K above it.
   Build task K+1's Carry-over list with `pal-harness minors <ledger> --task K --tag carry`. sdd's own
   `Task N: parked — … — Ruling: …` lines stay as they are.
6. **A finished task.** A report from a task already marked done is ignored: not acted on and not answered. A second
   one from the same agent gets TaskStop.
7. **The full Go suite** is the controller's: in package groups (the ones `pal-harness gotest groups` prints), each run with `pal-harness gotest run` and `GOFLAGS=-p=1`, each heavy package alone
   (`testing.md`, **Groups sized by last time**, **One heavy package at a time**), `pal-harness mem` before each group and each heavy package, each
   run as `timeout 580 <command>` in the foreground, Bash timeout 600000 ms (the groups of `devops_cicd.md` step 4). It
   runs before the whole-branch review (`build.md` section 6 step 1) and for a fix round's check. A group cut by low
   memory is re-run alone; a group that exits 124 (cut at 580 s) is re-grouped as `testing.md` says.

## 3. The task reviewer's checks

**The task reviewer's checks.** The dispatch to sdd's task reviewer adds:

1. match every new test by name to its RED line before reviewing any code; reject the task when the
   report lacks a RED run for any new test, or the RED came after the code without
   `RED by mutation: <test>` (a fix round);
2. for a screen, **Warning colour only where the user must act:** and **Window edges tested:** (`pal-review-ui` 8, 9);
3. for a restyle, every item in its **Existing behaviour** list (`references/plan.md`, section 1) is
   still on the screen and its test passes;
4. owner-facing wording: every text the owner reads (labels, messages, notices, reasons) has no
   jargon, follows the order the owner sees things in, and uses the reason names the docs use;
5. the **Known findings** list (section 1) over the task's diff. The first task that touches shared
   state also gets `pal-review-code`'s concurrency and lifecycle checks in its own review;
6. the task's **Carry-over** list (section 2, step 4) is fixed;
7. **Every ending tested.** For a task that sorts runs, sessions or jobs into outcomes (a status, a
   result, an end state): list every way one can end (start failed, owner stop, restart mid-run,
   idle, waiting, cancelled, timed out, crashed or killed, plus any ending the feature defines
   itself) and match each to a test that drives it and checks the outcome. An ending with no test is
   a major finding;
8. **Mutation check.** For each new test (at most 5 per task, the tests of the task's main
   behaviours), make one small break in the code it covers (flip a condition, drop a call, return
   early), run that test and confirm it fails. Then restore every file you changed
   (`git restore -- <files>`) and check `git status --porcelain` shows nothing the review did not
   start with. A test that stays green is an Important finding: "`<test>` passes with `<break>`".
   The report names each break and its result;
9. a fixer's change to behaviour the owner sees goes no further than its finding (section 1, item 6); and
   **Shared local state** (`pal-review-code` check 13): a fixed Docker name, host port or outside path is major;
10. **Every documented status code.** For each route the task adds or changes, list every status
    code the contract (`openapi.yaml`, `doc/API.md`) documents for it, and name for each the line that
    returns it and a test that reaches it. A documented code that no path returns, or one with no
    test, is a major finding;
11. **Render check.** For a UI task with a **Render check:** (`templates/plan.md`), open its screenshot. A missing
    screenshot (on a mobile shared-parts task, a missing largest-font or other-language shot), or one where something overlaps, is clipped or is cut off, is a finding. Inline, the session does it;
12. **Saves per item** (section 1, item 9): the test is there, and no save sends or overwrites another item's value;
13. **The QA copy's folders:** for a task whose code writes to a user folder (Downloads, Documents, Desktop, Pictures,
    the home folder, or a folder picker that defaults there), ask where the QA copy writes and name the line that
    redirects it (an env var or the QA config). A write to the owner's real folder is major (`references/qa.md` section 2);
14. **A re-review** (after a task's fix round) is briefed with the paths of the prior review report and the fixer's
    report; a claim that something is missing or wrong quotes the line it disputes (`review.md` section 4).

## 4. Stale editor warnings

Language-server diagnostics after an edit can be stale: brief item 11 (section 1) is the rule, in every brief; the controller treats the diagnostics it is shown after an agent's edit the same way (`workflow.md` **Editor warnings can be stale.**).

## 5. Agent types missing

When a `pal-review-*` or `pal-retro` agent type can't be dispatched (after a session restart, say):

1. Dispatch a general-purpose agent instead. Its brief opens with "You are `<name>`. Follow
   `<set>/.pal-harness/agents/<file>.md` exactly: it is your whole definition, its checks and its
   report format", then gives the inputs and the report path that agent would have had. Pass the
   agent file's `model:` as the model.
2. Log it once per session: `agent fallback: general-purpose for <names> (<why>)`. Its report counts
   as that reviewer's.
