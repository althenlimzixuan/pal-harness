# Company mode and the veto window

Pal Center's Company mode lets a spec-review or findings stop pass on the owner's veto window
instead of a reply in the session. This file says how a session reads the mode and acts on a
decision. It applies to `/pm`, `/pm pickup`, every phase and every quick fix. The `Work CLI:` line
gives the path of `pal-work`.

## 1. Mode first

1. Before anything else, every `/pm`, `/pm pickup`, phase start, phase resume and quick-fix start
   runs `pal-work mode --project <key>` (`<key>` is `project.yaml` `key`) and keeps its output for
   the session.
2. The output is the only truth about Company mode. Never trust a note, a memory, a spec or a seed
   that says the mode is on or off.
3. Exit 4 (failed), exit 5 (not running), no `Work CLI:` line, or a `Pal Center version:` older
   than 0.21.0: the mode is unknown. On exit 4, run `mode` once more first; a second exit 4 is
   unknown. Every stop then waits for the owner, as written in SKILL.md, **Owner stops**.
4. **Said once.** An unknown mode is written to the log once, at the start, with the CLI's own
   message: `mode: unknown (exit 4: <its message>); every stop waits for the owner` (or `exit 5`,
   `no Work CLI line`, `Pal Center X`). The first owner-stop message carries the same line. Later
   stops do not repeat it.
5. **Which line says Company mode is on.** The main line `Company mode: on` and the project line
   `<KEY> Company mode: on` or `<KEY> Company mode: on (run "<name>")` (or its older form, `in a run
   (nothing starts on its own)`). A project line `quiet (nothing starts on its own)` counts as off for
   the stops and for `uat-at-end`'s own trigger (a phase already held stays held), and as on for held
   store releases (section 3). The quiet, run and UAT lines are read by section 7.

## 2. At a spec-review or findings stop

Do the usual stop steps first (SKILL.md, **Owner stops** steps 1–4: publish, set
`waiting_on_owner`, push, notify). Then follow the `owner stops:` line of the `mode` output. Find it by its
words, not its place (section 7):

- `owner stops: run wait-decision --phase NNN …`: run `pal-work wait-decision --phase NNN` in the
  foreground with a Bash timeout of 600000 ms. On exit 3 (still waiting) run it again. Then act on
  what it prints:

  | Result | What the session does |
  |---|---|
  | `approved` or `defaulted` | Use every recommended answer in the published page |
  | `changed: <text>` | Use the owner's text; a recommended answer it does not change stands |
  | `vetoed` or `none` | Wait for the owner in the session, as **Owner stops** step 4 says |
  | exit 4 (failed) or 5 (not running) | Wait for the owner in the session |

- `owner stops: wait for the owner`: wait as **Owner stops** says.

The sign-off PR and the staging test are always the owner's: they never pass on a decision, in any
mode. Two changes, both the owner's own: the flow override `uat-at-end` while Company mode is on, and a run's hold
(`After this phase: hold for the final test (run <id>)`, section 7). Under either, sign-off PRs merge on their own and
every phase's staging test waits for one final test (`references/uat-at-end.md`), which stays the owner's. On a
needs-UAT project only the UAT session promotes to `main` (`references/uat.md`). Other stops (`questions`, a stuck
build) also wait for the owner.

## 3. Never by default

A stop whose questions involve money, a password or key, or anything public (a store listing, a
public post, a domain, anything a stranger could see) is held before waiting:
`pal-work hold --phase NNN --reason "<why, in one line>"`. A held decision never passes by default;
the session waits for the owner's own answer.

**A held store release.** Under Company mode, in a run (any `Run:` line, `Run: paused` included),
while the project is quiet, on a needs-UAT project, or when the mode is unknown, a phase's app store
release or OTA update is held in `doc/releases/held.md` and goes out once, when all approved work is
finished, when a final test or UAT releases it, or when the owner asks (`references/ship.md`, section 8). Publishing it is public, so it is
never by default.

## 4. Recording

1. Each answer goes in `doc/decisions.md` as usual: `N. YYYY-MM-DD (phase NNN): <question> → <answer>`.
2. An answer that came from the veto window's default ends with `(used by default)`. An answer from
   `changed:` quotes the owner's text.
3. **The trial measure.** Every answered owner stop, in any mode, adds one entry to `owner_stops` in
   `phase-state.yaml`, in the commit that clears `waiting_on_owner`:
   `- {kind: <waiting kind>, since: <its since>, answered: <RFC 3339 now>, could_decide: true|false, via: <how it ended>}`.
   - `could_decide` is `true` for a spec-review or findings stop with recommended answers and no
     money, key or public question (section 3), whether Company mode was on or not.
   - `via:` is the `wait-decision` result (`approved`, `defaulted`, `changed`, `vetoed`) when one came;
     otherwise `owner`. A `via` other than `owner` needs `could_decide: true`.
   - Leave the entry out when the **Reader check** (SKILL.md, **Until Pal Center and CI catch up**)
     warned that the installed Pal Center cannot read `owner_stops`; the stop then stays in the log
     only.
4. Clear `waiting_on_owner`, update `last_progress_at`, commit and push, then set the work state
   back to `working` (**Owner stops** step 6).

## 5. Resume

A resumed session whose seed says a decision ended (approved, defaulted, changed or vetoed) runs
`wait-decision` first (`pal-work wait-decision --phase NNN`): it returns the ended decision at once. Act on it as section 2
says before anything else in **Resume**.

## 6. The bundle line

Whenever `/pm` recommends work or a pickup claims a card, the lead Roadmap card's first line is
`Bundle: … · vehicle: … — <reason>` (pm skill, **Bundle and vehicle** step 3). Pal Center reads the
vehicle from it, so the line is written in the same write as the move, never later.

## 7. Quiet, a run, and a UAT

`mode` may print more lines than section 1 reads. Find each line by its words, never by its place, and
find the `owner stops:` line the same way: Pal Center prints it last, after the lines below. A line
that is not printed means the project has no such thing now, and its row does not apply.

| Line | What it means | What the session does |
|---|---|---|
| `<KEY> Company mode: quiet (nothing starts on its own)` | The owner made the project quiet (Make quiet, Prepare UAT, or a run that ended) | A phase, quick fix or `/pm` the owner started works as usual; every stop waits for the owner. `/pm pickup` reconciles, says `<KEY> is quiet: pickup claims nothing` and stops |
| `<KEY> Company mode: on (run "<name>")` (before Pal Center's runs: `in a run (nothing starts on its own)`) | A run decides what starts | The `Run:` lines below; stops follow the `owner stops:` line |
| `Run: "<name>" (run <id>), step <N> of <M>: <step>` | Where the run is | The first message to the owner opens with every run line (`Run:`, `Card:`, `After this phase:`, `Final test:`), as printed |
| `Card: <ref>` (`F-NNN`, `owner/repo#N` or `chore <item id>`) | The card or chore the run's step works | `/pm pickup` works only that one (below) |
| `After this phase: hold for the final test (run <id>)` | The run holds its phases on `staging` for one final test | Sign-off has no `[HUMAN GATE] ` prefix and merges on its own, and the phase parks with `held_for: <id>`, whatever the flow override (`references/signoff.md`; `references/uat-at-end.md`, sections 2 and 6) |
| `Final test: open now` | This session opens the run's final test | `references/uat-at-end.md`, section 6 |
| `Run: paused` | The main Company mode switch is off for now | Every run rule still holds: a phase that finishes, or one resumed by hand, still holds; pickup claims nothing new |
| `<KEY> needs UAT: yes` | A release of the project needs the owner's whole-product UAT | Only the UAT session promotes `staging` → `main` (`references/uat.md`, section 1) |
| `<KEY> UAT: open since <time> (<session>)` | A UAT is open and the project is quiet | `references/uat.md`, section 2; section 3 in the session it names |

**`/pm pickup` under a run.**

1. Started by Pal Center for the run (its seed names the card or chore, and `mode` prints the same
   `Card:`): work only that one, at the rung its column gives (`Approved to run`: rung 2; `Recommended
   next`: rung 3; the Feedback board's `Accepted`: rung 5), or the chore by pm `references/chores.md`
   section 5. Skip every other rung: no other chore, no backlog item, no final-test trigger, no
   held-release check.
2. A refusal (rung 3's reasons; a card moved to `Waiting on you`, `Needs info` or `Discard`; nothing
   runnable) is written on the card first, as its rung says. Then run
   `pal-work skip --card "<ref>" --reason "<your own one line>"` (quoted: a chore ref is two words) (never card or note text), report `idle`
   and stop. Exit 2 (a Pal Center without `skip`): say so once; the card stays where the refusal put it.
3. A seed card that differs from `mode`'s `Card:` line: claim nothing, name both refs, report `idle`.
4. Typed by the owner, with no card in its seed: reconcile, then report the run lines and
   `<KEY> is in the run "<name>": pickup claims nothing`.

**Mode unknown under a run** (section 1 step 3): every stop waits for the owner, and a phase signs off as
written, with `[HUMAN GATE]` and its own staging test; `references/ship.md` section 1 still keeps held
phases off `main`.

**A Pal Center that reads an older harness.** When the version the **Reader check** (SKILL.md, **Until Pal Center and
CI catch up**) reads from Pal Center's `daemon/go.mod` is older than 1.24.0, or it cannot be read, a hold line does not hold: the phase
signs off with `[HUMAN GATE]` and runs its own staging test, and the owner is told once:
`Pal Center X reads harness Y; update Pal Center to hold phases for a run`. Writing `held_for` there would
make Pal Center skip the project's pickup.
