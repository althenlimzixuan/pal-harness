# Ultracode: tasks and reviews as workflows

The owner made multi-agent orchestration (ultracode) the default (ai-workshop#106, LFPV phase 021):
once a phase's plan is approved, each task that can runs as a workflow (the Workflow tool), and so
does the whole-branch review. This file is the session's standing instruction to call the Workflow
tool; the owner does not opt in again per session. Under `no-ultracode` (SKILL.md, **Flow
overrides**) nothing here runs and the build is as `build.md` and `subagents.md` say.

## 1. When

1. After `gates.plan_approved` is set (the spec approved, `pal-review-plan` passed: `plan.md`
   section 4), before the first task. Every phase, inline or subagent approach; `approach:` in
   `phase-state.yaml` stays `inline` or `subagent`.
2. Phases only, never a quick fix: a quick fix stays one session (`.pal-harness/skills/quick-fix/SKILL.md`).
3. Load the `workflow-authoring` skill before the first script of the session.

## 2. The check per task

A task runs as a workflow unless it:

1. drives the phones, the emulator or another device (`pal-harness adb`, a device check, a render
   check on the emulator);
2. waits for the owner (a question, a handover, a pairing code, an owner-run command);
3. needs a running local stack or Docker service that another task in the same round also uses;
4. edits a file another workflow task edits in the same round.

Tasks that depend on each other run in order, in separate rounds; independent ones may share a
round. A task that fails the check is built in the session, as `build.md` section 3 says.

**One line.** Before the build, say the split in the session message and the phase log, with each
in-session task's reason:
`Workflow: Tasks 1–5, 7 · in session: 6 (drives the phones), 8 (waits for you)`.
The plan's **Approach** line names the same split. A task moved later (a fix round needs the phones)
gets a log line with its reason.

## 3. A task's workflow

1. **Build.** One implementer agent per task, with the brief of `subagents.md` section 1 (its task
   text, worktree, the practices, Known findings, Carry-over, brief item 11) and the report of
   `.pal-harness/templates/implementer-report.md`.
   **A real base.** Just before the launch, read each repo's base with `git -C <repo> rev-parse HEAD` and
   pass the full 40-character sha in `args` (`bases: {<repo>: <sha>}`): never a branch name, which moves,
   and never a placeholder (phase 038's first launch ran on the literal `HEAD_AT_START`). The script's
   first statement after `export const meta` checks every base and throws before any agent starts:
   ```js
   for (const [repo, sha] of Object.entries(args.bases))
     if (!/^[0-9a-f]{40}$/.test(sha)) throw new Error(`base "${sha}" is not a commit sha (${repo})`)
   ```
2. **Gates, as before.** The script returns the report; the controller (the session) checks Gate 1
   with `git log --name-only <base>..HEAD`, `<base>` the sha passed in `args` (the failing test is its own commit, before the code) and
   copies Gate 3 into sdd's ledger as `Task K: tests <command>, foreground, exit N`. A report with no
   Gate 3, or a test commit after the code, goes back as a fix round.
3. **Review from several angles,** in parallel: the task reviewer's checks (`subagents.md`
   section 3), plus security when the task touches auth, keys or secrets, plus UI when it changes a
   screen. **Verify only what stops the work:** major and critical findings are checked against the
   code by one verifier per reviewer that raised any (its whole batch in one agent), never one agent
   per finding; the session checks each minor itself against the lines it cites, at triage. A finding
   that is not confirmed is dropped with a line in the ledger (phase 040: 20 minors spawned 20
   verifiers, 4.24M tokens for one review round).
   **A docs-only task** (it changes only Markdown, docs, specs or plain text that no build, test, CI job or
   `pal-harness check` reads; a state file or a harness rule a test reads is not docs-only) is one implementer and one task reviewer: no extra angles, no verifier.
4. **Fix loop.** Confirmed findings go to a fixer (the brief's item 6 applies), then the same review
   again: at most 3 rounds. Findings left after round 3 are a "needs you" (SKILL.md, **Owner stops**).
5. **Size.** Each workflow keeps under the session's workflow size guideline (the default is under
   10 agents); a larger plan runs in more rounds, never in one oversized script. After each workflow
   the log says `workflow: <name>, <N> agents (opus A, sonnet B, haiku C)`, so the cost shows.
   **Models.** Helper agents default to Sonnet, waiters to Haiku, and Opus is used only where a task
   needs it. An agent with no model named inherits the model the session runs on, so every `agent()`
   call in a phase workflow names its model or agentType; none relies on the default.
   - Reviewers run with their agent type (`agentType: 'pal-review-<name>'`), so the file's `model:`
     pin holds. The task reviewer and the verifiers run with `model: 'sonnet'`.
   - Implementers and fixers run with `model: 'sonnet'` by default. A task whose plan line reads
     "Model: opus (<why>)" runs its implementer with `model: 'opus'`. Opus is for: a new design or
     shared pattern several tasks build on, concurrency or locking, a security or trust boundary, a
     data migration, a contract change across repos, or a task whose Sonnet implementer failed its
     review twice (the third attempt goes up, logged `model up: Task N (<why>)`). A fixer runs with
     `model: 'opus'` in fix round 3, or when its findings include a critical one.
   - Waiters run with `model: 'haiku'`. A waiter is an agent whose only job is to run commands, wait
     on them and report what they printed, with no code change and no judgment of findings: a CI watch,
     `pal-review run` or `wait`, `pal-harness job wait`, a QA environment start or stop, a test or
     report run that fixes nothing. If a waiter finds it must judge or change code, it stops and reports
     back instead.
   - A type that cannot be dispatched falls back as `subagents.md` section 5 says.
6. The session still merges each task's branch state, runs the full suite between rounds
   (`subagents.md` section 2), and updates `tasks.done` in `phase-state.yaml`.

## 4. The whole-branch review

1. The Claude reviewers of `review.md` section 2 (the table) run as one workflow: one agent per
   reviewer, dispatched by its agent type (`agentType: 'pal-review-<name>'`, section 3 **Models**), told
   to write its report where that section says, its brief carrying `subagents.md` brief item 11 (stale
   diagnostics). Its major and critical findings go to one verifier per reviewer (`model: 'sonnet'`);
   the session checks each minor itself, as section 3 step 3 says.
2. Codex still runs through `pal-review` (`review.md` section 2 item 1), alongside the workflow, with
   its exit codes as they are.
3. Fix rounds follow `review.md` section 4 (at most 3, then "needs you"); a round's fixes may run as
   a workflow when they touch separate files; its fixers follow the **Models.** rule (section 3, step 5).
4. The sign-off PR's review table lists each reviewer as before; the log notes `review: workflow`.

## 5. When a workflow cannot run

The Workflow tool missing, refused, or failing to start twice: log `ultracode: unavailable
(<reason>)` once, build as `build.md` says, and say so in the sign-off PR's Calls I made.
