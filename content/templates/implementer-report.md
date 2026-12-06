# Task K — <name>: report

<!-- The one report an implementer or fixer sends (`references/subagents.md` section 1). Write it
once, in this order, and send it once. At most 60 lines: save long output (a full test log) to a file
in the task's worktree and name it here. It ends with the line `End of report.`, and nothing follows it. -->

**Gate 1 — test first**

- Test commit: `<hash>` `Add failing test for <behaviour>`. It holds only tests and fixtures, and it
  was made before any code commit of this task (only a Carry-over commit may come earlier).
- RED: `<command>`, exit <N>. The lines that name each failing test:
  - `<test name>`: `<the failing line>`
- Stubs for the RED run: `<names>` (uncommitted, kept in the code commit), or `none`.
- Guard tests: `RED by mutation: <test>` (the break, the failing line, restored), or `none`.

**Gate 2 — green and lint**

- GREEN: `<command>`, exit 0.
- Lint: `<the repo's lint script>`, exit 0.

**Gate 3 — full test run**

- `Full test run: <command>, foreground, exit <N>`. A timeout is a failure, never a pass.

**Checks**

- Known findings: checked (`references/subagents.md` section 1).
- Carry-over: fixed in `<hash>` `Fix Task K review minors`, or `none`.
- QA checks: `<command>`, exit <N>, or `QA checks: none named`.
- `Background work: none moved to the background`, or one line per task the tool moved there or I
  started: `Background work: <task id> <command>: finished exit N | stopped (TaskStop)`. Nothing is
  still running (`references/subagents.md` section 1 item 4).

**Changes**

- `<hash>` `<message>`: `<files>`

**Findings fixed** (a fixer only: one line per finding it was given; the re-review checks each first)

- `<finding N>: <test name>, RED <the failing line> → GREEN`, or, for a wording or style fix,
  `<finding N>:` `no test: <why>`.
- A **layout fix** (overflow, wrapping, clipping, alignment, a box's size or position) adds its
  screenshots after the fix: the narrowest supported width, 1280 px and the width the finding names
  (and `pal-harness measure` lines on web).

**New question** (only a fixer whose finding cannot be fixed without more: what it would change and why)

End of report.
