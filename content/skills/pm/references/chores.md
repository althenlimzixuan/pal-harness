# Chores

A chore is repeatable work with no spec: a dependency bump, a check every retro asks for, a weekly
clean-up. Chores live on the Roadmap board as cards; Pal Center's own pickup runs them first, and a
hand-run `/pm pickup` does the same.

## 1. When a chore is due

A chore runs from the Roadmap board's `Chores (Active)` column. Its card's body holds a timing line
and, after each run, a `Last run: YYYY-MM-DD` line.

| Timing line | Due when |
|---|---|
| `Every: day`, `Every: week` or `Every: month` | That long has passed since the card's `Last run: YYYY-MM-DD` line (no line: due now) |
| `When: before phase` | First thing in a session that starts a phase card |
| `When: after phase` | After a phase reaches `done` |
| No timing line | Once; after the run the card moves back to `Chores` |

A card may also hold `After run: off`: whatever its timing line, it moves back to `Chores` after its
run (section 2 step 4).

- A chore may run beside a phase, in the other session folder (`<KEY>-1` or `<KEY>-2`). It never
  touches the phase's branches.
- A card with `Action: harness notes` is Pal Center's alone (its harness-notes batch): the skill
  leaves it, due or not.
- Cards in the `Chores` column (not Active) never run on their own: only a run that names one runs it
  (section 5).

## 2. Running a chore

The session follows the card's description, then ends with a final review:

1. **Code changes** run as a quick fix (`.pal-harness/skills/quick-fix/SKILL.md`): the one review,
   the PR into `dev`, and the merge on green. A chore needs no owner test step unless it changes
   something the owner sees.
2. **A check-only chore** files what it finds as backlog issues (`pm` skill, **Reviewer findings**
   step 1) and writes a short report as a comment on its card: what it checked, what it found, the
   issue links.
3. Then the session writes `Last run: YYYY-MM-DD` on the card (replacing the old line), with
   `gh project item-edit --id <draft-id> --body "<text>"`.
4. **Back to `Chores`.** A once-only card, or one with `After run: off`, moves from
   `Chores (Active)` to `Chores` after its run:
   `gh project item-edit --id <item-id> --project-id <project-id> --field-id <Status field id> --single-select-option-id <Chores option id>`
   (the item id from `gh project item-list`, the project id from `gh project view`, the field and
   option ids from `gh project field-list`, each with `<n> --owner <o> --format json`). **When the
   owner asks** in any session ("turn the weekly audit chore off"), the session moves the named card
   the same way and says so in one line. It moves cards only: it never edits the board's columns or
   their options. PC's Harness notes card is Pal Center's to move once a batch's PR opens; until Pal
   Center does, the owner or the batch session moves it.

## 3. Registering a chore

1. When the owner asks for repeatable work, or a session sees work that repeats (the same fix three
   phases running, or a check every retro asks for), the session proposes a card in one message:
   - the title;
   - the `Every:` or `When:` line;
   - a description to start from (what to run, what counts as done).
2. It creates the card only after the owner's yes in the session, in the column the owner names
   (`Chores (Active)` by default):
   `gh project item-create <n> --owner <o> --title "<title>" --body "<timing line>\n\n<description>"`,
   then moves it to that column.
3. A pickup or `/pm` run never creates a chore on its own, except a standard chore (section 4), and
   never registers a card with `Action: harness notes`.

## 4. Standard chores

Chores every active project has. The owner approved them once for all projects (harness 1.19.0), so no
yes is asked again: the next `/pm` or pickup that finds one missing from the Roadmap board (no card
with its title in any column) creates its card in `Chores (Active)` with section 3 step 2's commands,
and says so in one line (`created the Knowledge check chore (Every: month)`). It never creates it twice;
a card the owner moved to `Chores` stays there.

- **Knowledge check**, `Every: month`. List the operations the product runs today (each screen action
  that calls the daemon or the API, each endpoint, job and CLI command; from the code and
  `doc/features.yaml`), and compare them with `doc/diagrams/` and `doc/infra.mmd` (`product_docs.md`,
  **Living diagrams**). Draw each missing diagram and fix each outdated one in one docs-only quick fix
  (its PR merges on green). An operation whose flow it cannot work out from the code is filed as a
  backlog issue. The card comment names what it drew, updated and filed.

## 5. A chore a run names

A Pal Center run's **Run chores** step names a chore card in the seed of the session it starts, and
`pal-work mode` prints it as `Card: chore <item id>` (phase `references/company-mode.md`, section 7).

1. Run it when the step reaches it, from `Chores` or `Chores (Active)`, due or not: the run's step is the
   owner's approval, and its timing line does not matter.
2. Run it by section 2 steps 1 to 3, `Last run:` included, so a timed card is not due again the next
   morning.
3. Leave its column alone: a card from `Chores` stays there; one in `Chores (Active)` moves only for
   section 2 step 4's reasons.
4. A card with `Action: harness notes` stays Pal Center's: leave it and run
   `pal-work skip --card "chore <item id>" --reason "Pal Center's harness-notes chore"`.
5. Run no other chore in that session. Under a run, `When: before phase` and `When: after phase` chores
   never ride in a card's session; a run draws them as its own Run chores step.
