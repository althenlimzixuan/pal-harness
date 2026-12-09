# The QA pass

Before the owner is asked to test, the session checks the build itself in the project's QA
environment, so the owner only tests a build that already passed. It runs only when `project.yaml`
sets `harness.qa_command`; with it unset, nothing here runs and `qa:` stays `none`.

## 1. When it runs

- After the sign-off merge and the promotion to `staging` (`references/signoff.md`, section 5),
  before the staging test.
- Under `no-owner-test`: after the sign-off merge, before ship.
- Under `uat-queue`: once per phase, before that phase joins the queue.
- Under `uat-at-end` with Company mode on: once per phase, before it parks for the final test; the final test does not run it again.
- A quick fix runs it too, for its one test step.

## 2. Run it

1. Set `qa: running` in `phase-state.yaml`, write the log entry, commit and push.
2. Free memory first. Never start a QA run while an agent it dispatched is running tests (an implementer,
   a reviewer's mutation check, the reports): wait for its report. Then `pal-harness mem --wait 9m` in the
   foreground before every QA run (it returns at once when memory is fine; `devops_cicd.md`, **Free memory
   before heavy runs**). A run the 580 s `timeout` ends (exit 124) while `pal-harness mem` reports under
   2 GiB is a run cut short by low memory, never a failure. Start the environment
   with `harness.qa_command` from the SSOT worktree, from `origin/staging` of each repo (as
   `references/staging-test.md` section 1 step 2 checks it out). It runs with fakes, so it never
   needs the owner's accounts or real data. Its seeder saves each sample through the checks real input passes
   (the app's own validate or save function: absolute paths, trusted folders, required fields), never straight
   to storage, so a bad sample stops the seeder with the check named and fails at seed time, not in a QA step.
   An outside tool a feature drives (adb, docker, gh, a git
   remote) has a fake, first on the QA copy's PATH; until it has one, the steps that need it are marked
   `QA: owner test only (no fake <tool>)`. A missing fake (a tool, an endpoint, a trust check) that would
   leave more than half of one feature's QA steps `owner test only` is extended in the plan's QA-copy task
   instead (`references/plan.md` item 17); a smaller gap is filed once as an issue in the repo that owns
   the QA copy (Pal Center phase 028 walked 3 of 8 QA lines). It never writes to the owner's folders: every user folder
   the app writes to (Downloads, Documents, Desktop, Pictures, the home folder) is sent to the QA
   environment's own temp folder (an env var or the QA config), and the task review checks it
   (`references/subagents.md` section 3). A run cut short by low memory re-runs its unfinished steps
   once, at once (`devops_cicd.md`, **Free memory before heavy runs** step 4), logged
   `low memory: QA re-run N steps`; a run Claude Code stops for low memory is such a run, never an
   owner stop.
3. **The warm-up.** Before the first step, load the app's first page once and wait for its landmark to
   be visible (its main heading, or a named element from the spec's UX outline), with no screenshot:
   never a fixed delay or network idle. A dev server (Vite, Next.js, Metro) compiles on its first
   load, and that cold start can outlast a step's timeout. Each step's first screenshot waits for its
   own landmark the same way. A step whose first page load still times out is retried once, and
   `summary.md` notes `cold start: retried` on that row; a second timeout fails the step.
4. Follow each bundle feature's test script in the spec (under `no-owner-test`, each What to expect
   now line). For each step: do it, compare with its expected result, and save a screenshot. Each
   changed screen is screenshotted in its seeded state (the spec's **QA seeds**), and its
   `summary.md` row names the seed it showed. A screen that comes up empty when its seed exists is a
   failed step. A step the spec does not mark `QA: owner test only` (or, under `no-owner-test`, `QA: known gap`) that no seed drives is recorded
   `no seed: <the state it needed>`: not a pass, not a failure, and never `owner test only`. It stays in
   the owner's staging test (under `no-owner-test`, the retro counts it `partly`); log
   `seed gap: F-NNN expect N` (or `F-NNN step N`), file the gap once as an issue in the repo that owns the
   QA copy, and count it apart on the summary's result line (`5 passed, 1 no seed, 0 failed`).
   **Browser checks.** Each `Browser check (QA): focus on <target> after <action>` in the plan's tasks
   (`testing.md`, **Focus tests.**) runs in the real browser in its feature's QA pass, as its own `summary.md` row
   (feature, `focus <action>`, pass or fail, where focus was, the screenshot showing the focus).
   **A stale frame.** The browser tool's first screenshot after a page load can show a stale frame
   (a Loading state). A step is judged only on a screenshot that shows its landmark: take another
   after the landmark wait or the next action. A Loading frame alone never passes or fails a step.
   **Owner test only.** A step the spec marks `QA: owner test only (<reason>)` (the QA copy's fakes
   cannot produce its result) is recorded `owner test only` with the reason: not a pass, not a
   failure. It stays in the owner's staging test.
   **Known gap.** Under `no-owner-test`, a What to expect now line the spec marks
   `QA: known gap (<needs Docker | needs a sandbox>: <why>; proof: <test or CI job>)` is not walked: its row
   is recorded `known gap` with the reason and the proof, not a pass and not a failure, and counted apart on
   the result line (`5 passed, 1 known gap, 0 failed`). The retro rates it by its proof, so it is no surprise.
   **First message steps.** A step whose expected result is what a started session receives first
   (its first message, the notes it is handed) passes on the session's seed file when the QA copy
   cannot open the session (its folders are untrusted, or Claude Code is not signed in there). Read
   the seed file the QA copy wrote (Pal Center: `%APPDATA%\PalCenter\sessions\<session>.txt`, or the
   QA copy's own data folder) and compare its text with the expected result. The row says
   `evidence: seed file <path>` and quotes the matching lines; it is a pass, never a skip. The step
   stays in the owner's staging test, where sessions open for real.
5. Record the run in `specs/NNN-slug/qa/`:
   - `summary.md`: one row per step (feature, step, pass or fail, a one-line note, the screenshot);
     the date, the commit of each repo and the command used at the top;
   - `screens/`: one PNG per step, named `F-012-step-3.png`.

   **An agent running the steps writes no file** (the screenshots its tools save are kept): its brief
   says so, and it returns the `summary.md` table in its answer, header lines and one row per step.
   The session writes `qa/summary.md` from that table and logs `QA summary written from the agent's
   table`, since a subagent's Write is refused.
6. **Evidence pages.** To look at a page in the browser tools (`summary.md` rendered by
   `pal-harness render`, the `screens/` folder), serve its folder with `pal-harness serve <folder>`
   and open the URL it prints: the browser tools refuse `file:` URLs. It is the one command started
   with `run_in_background`, since it stops by itself (`--for`, 30 minutes by default); read the URL
   from its output.
7. Stop the environment and everything it started, `pal-harness serve` included.

## 3. The result

- **Every step passed:** `qa: passed`. Commit and push the `qa/` folder on `docs/NNN-slug`, then go
  on to the staging test (or ship). The staging-test message links the QA summary.
- **A step failed:** `qa: failed`. It is a fix round, handled like a failed staging step under fix
  now (`references/staging-test.md`, section 5): a `fix/NNN-<short>` branch from `origin/staging`,
  test first, one review, the PR into `staging`, then into `dev`. Then run the QA pass again from
  section 2.
- **3 fix rounds and still failing:** an owner stop with `kind: findings`: the note
  (`reviews/owner-YYYY-MM-DD-HHmm.md`) gives the failing steps, their screenshots, what was tried,
  and options with a recommended one.

A QA failure never reaches the owner's test: the owner is asked to test only after `qa: passed`, or
after the findings stop's answer.
