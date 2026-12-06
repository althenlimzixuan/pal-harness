# UAT on request (`needs UAT`, the UAT session)

Pal Center's **Needs UAT** switch says a release of the project needs the owner's own test of the whole
product. **Prepare UAT** makes the project quiet and opens one UAT session, named
`<KEY>-uat-<YYYYMMDD-HHmm>`. `pal-work mode` prints `<KEY> needs UAT: yes` (or `no`) and, while a UAT is
open, `<KEY> UAT: open since <time> (<session>)`, both before the `owner stops:` line
(`references/company-mode.md`, section 7). A session is the UAT session when that line names it; its
folder or session name alone never decides it.

## 1. Needs UAT: `main` waits for a UAT

1. With `<KEY> needs UAT: yes`, no phase or quick-fix session promotes `staging` → `main`, in any mode
   and under any flow override: `auto-promote`, `no-owner-test`, `installer-ready`, `uat-queue`,
   `uat-at-end` and a run's final test included. Only the UAT session promotes (section 3).
2. Ship reads `pal-work mode` again just before `references/ship.md` section 1. With the line, it skips
   sections 1 and 2 there (no promotion, no deploy, no installer tag) and logs
   `promotion waits for a UAT (needs UAT: yes)`; the rest of ship runs (teardown, statuses, retro,
   close-out), and the phase ends `done` on `staging`. The next UAT lists it. Nothing reached `main`, so
   no feature becomes `shipped` and no issue is closed "Shipped" (under `no-owner-test` features stay
   `passed`, issues stay open); the UAT session does both after its promotion (section 3 step 7).
3. Its done message says `Not on main: <KEY> needs a UAT; press Prepare UAT on its Work card when you want
   a release.`, in place of "shipped".
4. No `needs UAT:` line (a Pal Center before UAT on request): promote as written.
5. **Mode unknown** (`references/company-mode.md`, section 1 step 3): promote, but every promotion PR
   into `main` is titled `[HUMAN GATE] ` and its body starts
   `needs UAT unknown (<why>): merge only if no UAT is due`; wait as an owner stop (`kind: signoff`).
6. A `hotfix/` PR into `main` stays the owner's `[HUMAN GATE]` merge (`workflow.md`); the next UAT
   lists it. A project whose Workflow Overrides say "test on production" tests on staging or the local
   stack instead, since nothing reaches `main` before a UAT.
7. `uat-at-end` on a needs-UAT project (LFPV): its trigger (`references/uat-at-end.md`, section 3) opens
   no final test. The session says `N phases held on staging; <KEY> needs a UAT: press Prepare UAT` and
   stops; the UAT records their results and promotes them (section 3 step 6). A run's final test on a
   needs-UAT project is a UAT that Pal Center opens for the run.

## 2. While a UAT is open

1. The UAT session owns `staging` and `main`. No other session merges into either: no sign-off merge,
   no promotion to `staging`, no fix-now merge, no promotion to `main`. Work on `dev` and its branches
   goes on (Start work, Resume and `/pm` still work in a quiet project).
2. A phase or quick fix that reaches such a merge stops before it: it keeps or sets `waiting_on_owner`
   the way its stage does (sign-off: `{kind: signoff, link: <the PR>}`), logs
   `waiting for the UAT (<session>)`, pushes, tells the owner in one line and reports `waiting`.
   `/phase resume NNN` after the UAT ends reads `mode` again and goes on.
3. `/pm` reconciles and recommends as usual and shows the open UAT in its note; `/pm pickup` claims
   nothing (the project is quiet).

## 3. The UAT session

Pal Center's seed gives the steps; this section fills in what the seed leaves to the harness. The session
has no `phase-state.yaml`: it reports owner stops with `pal-work status --session <name> --state waiting`
and a "needs you" PushNotification, and never runs `wait-decision`.

1. **The list**, by the seed's rules, on `docs/uat-<YYYYMMDD-HHmm>` in
   `_test_reports/uat/<YYYY-MM-DD-HH>-uat/uat.md`: **Could not read** first (a source that failed), then
   numbered steps (do → expect) under the journeys, then each phase newest first, then the ADR checks,
   then `Not expected to work yet`. Render it with `pal-harness render`, publish it (SKILL.md,
   **Owner stops** step 2), push.
2. **One environment** from the newest `origin/staging`: `references/staging-test.md` sections 1 to 3,
   once. Then PushNotification `needs you: the UAT is ready — N steps`.
3. **Walk it** one step at a time: write `pass` or `fail: <note>` beside each step in `uat.md`, commit and
   push after each section. A held phase's steps also go into its own features
   (`references/uat-at-end.md`, section 4 step 4).
4. **A failed step:** fix now or defer, as `references/staging-test.md` section 5 says; a deferral only
   on the owner's own "defer", never the session's choice. A fix branches `fix/uat-<YYYYMMDD-HHmm>-<short>`
   from `origin/staging`: test first, one review, a PR into `staging` merged on green, the same branch into
   `dev`, a redeploy, the pre-flight, and the owner runs the step again. A deferral files a `bug` issue
   `Feature: F-NNN. Why: UAT step N failed on <env>: <note>` (a journey or ADR step: `Feature: none
   (journey N)`), linked beside the step; a feature already `passed` or `shipped` gets the result in its
   `results` and becomes `deferred` with that issue, so `/pm`'s retest loop brings it back.
5. **Don't release.** The owner answers `don't release: <reason>` (`references/staging-test.md`, section
   5). Nothing is promoted or reverted; held phases stay held. Log `release held: <reason>` and go to step
   8 with `--result not-released`.
6. **Release** once every step is passed or deferred. In each repo where
   `git rev-list --count origin/main..origin/staging` is above 0, promote with
   `Promote staging to main (UAT YYYY-MM-DD)` under `references/ship.md` section 1's gates (`[HUMAN GATE] `
   and the owner's merge in production). Then `references/ship.md` section 2, and section 8's handover
   with `Release reason: (c) a final test or UAT released it`; publishing stays the owner's.
7. Held phases (`references/uat-at-end.md`, section 5 steps 1 and 3) then finish their ship, oldest
   first, each writing only its own phase's state. Phases that ended `done` on `staging` (section 1 step 2)
   now get their `shipped` statuses (under `no-owner-test`) and their issues closed `Shipped in the UAT
   of YYYY-MM-DD`.
8. **End.** Merge the list's PR into `dev` on green, then run
   `pal-work uat-end --project <key> --result released` (or `--result not-released`). Exit 4: run it once
   more. Exit 5: keep the window open and run it again at the owner's next message; never press End UAT
   for it, and never tell the owner to. Report `idle`. The project stays quiet.
9. Done message: `released: <KEY> UAT — N phases promoted to main` or `not released: <reason>`.
