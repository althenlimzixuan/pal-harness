# One test at the end of a Company-mode run (`uat-at-end`)

The owner's flow override `uat-at-end` (SKILL.md, **Flow overrides**) lets Company mode run straight
through the approved roadmap: no phase waits for its own staging test. Every phase still writes its
test script; when the approved work is done, the owner runs one final test that holds every phase's
un-run steps, and one promotion to `main` follows. `manifest` refuses it beside `no-owner-test` or
`uat-queue`.

## 1. When it applies

1. Only while `pal-work mode` (`references/company-mode.md`, section 1) says Company mode is on. With
   the mode off or unknown, every stage runs as written; a phase already held stays held, and the next
   `/pm` or close-out asks the owner whether to open its final test now. Under a run (any `Run:` line,
   `references/company-mode.md` section 7), section 6 replaces section 1 step 3 and section 3: the run
   decides when the final test opens, whatever the flow override.
2. Spec, plan, build, review and the QA pass (`references/qa.md`) run as written. Each bundle feature
   keeps its test script in the spec and in `doc/features.yaml`.
3. **Sign-off** (`references/signoff.md`) has no `[HUMAN GATE]` prefix and merges on its own once CI
   and the reviews pass, as under `auto-promote`; the promotion to `staging` follows. Phases held for
   the final test never hold staging: a sign-off pauses only while a final test is open or its
   promotion runs.

## 2. Park the phase

After the promotion to `staging` and the QA pass:

1. Set the bundle features `not-tested`; `stage: staging-test`; leave `waiting_on_owner` unset (no one
   is asked yet). Under a run's hold, also write `held_for: <run id>` (from `After this phase: hold for
   the final test (run <id>)`) in the same commit. `pal-harness check` skips its staging-test wait
   finding under `uat-at-end`, and for a phase with `held_for` under any flow override.
2. Write the log entry `held for the final test`, with the test page's link and
   `Rebuild: <one command>` (the stack, seed, Metro and test build, from the SSOT root). Commit and push.
3. Check the trigger (section 3); under a run, skip it (the run moves to its next step). When it is not
   met, or under a run, stop what the phase started (the stack, Metro, an
   emulator), report `--state idle` and end the session: the next approved card starts at once through
   `/pm pickup`. Nothing waits for the owner.

## 3. The trigger

The final test opens when `Approved to run` is empty and every other live phase of the project
(`origin/docs/[0-9]*` branches' `phase-state.yaml`) is held for the final test or `done`. It is checked
by each phase as it parks (section 2 step 3) and by every `/pm` or `/pm pickup` run that finds nothing
to claim (pm `SKILL.md`, rung 6). After a final test the owner answered don't release (log `release held:`), it stays off until a new phase parks or the owner asks. The session that finds it met runs section 4, in its own worktree set
(`<KEY>-uat-<YYYYMMDD-HHmm>`), and says so in one line: `final test: phases 021, 022, 023 (N steps)`.
On a project whose `mode` prints `<KEY> needs UAT: yes`, the trigger opens no final test: say
`N phases held on staging; <KEY> needs a UAT: press Prepare UAT` and stop (`references/uat.md`, section 1).

## 4. The final test

1. **One environment.** From the newest `origin/staging` (`references/staging-test.md`, section 1),
   with the recorded `Rebuild:` command: regression (section 2 there) and the pre-flight (section 3
   there) once, for every held phase.
2. **One wait per phase.** On every held phase's `docs/NNN-slug` branch, set
   `waiting_on_owner: {kind: staging-test, since: <now>, link: <its test page>, questions: 0}` and push,
   so Pal Center shows each feature's **Test** button.
3. **One message.** PushNotification `needs you: the final test is ready — N phases, M steps`. The
   message lists every held phase's steps, oldest phase first, each under its phase number, with where
   to test and the test accounts, as `references/staging-test.md` section 4 step 3 says.
4. **Results per phase.** Arm `wait-results --phase NNN` for each held phase and record each phase's
   results into its own features (`references/staging-test.md`, section 4 step 5: every press kept).
5. **A failed step:** fix now, defer or don't release, as `references/staging-test.md` section 5 says; the fix branches
   from `origin/staging`, and the step's phase goes back to waiting for that step.
6. While the final test is open, a new phase's sign-off waits (section 1 step 3).

## 5. The release

When every held phase's steps are passed or deferred:

1. Each held phase: features `passed` or `deferred`, `gates.staging_test_done` the date, `waiting_on_owner`
   and `held_for` cleared, `stage: shipping`; commit and push each.
2. **One promotion.** Promote `staging` → `main` once for all of them, as `references/ship.md` section 1
   says (a project in production keeps the owner's gate on `main`), then the deploy and smoke check
   (section 2 there).
3. Then, oldest phase first, the rest of ship for each held phase: statuses, the teardown, the retro and
   the close-out, each writing only its own phase's state.
4. The held store and OTA releases now meet `references/ship.md` section 8's condition (a): its
   handover runs, and publishing stays the owner's (never by default).
5. Log `final test done: N phases promoted`, report `--state idle`.

## 6. Under a run

1. **Held, not triggered.** A phase that parks under a run's hold (section 2, with `held_for`) checks no
   trigger: it stops what it started, reports `--state idle` and ends. It never blocks the next start,
   one staging at a time ignores it (`references/signoff.md`, section 1), and `uat-queue`'s park and cap
   of 3 do not apply to it.
2. **The opener.** A session whose `mode` prints `Final test: open now` opens the run's final test, in its
   own worktree set (`<KEY>-uat-<YYYYMMDD-HHmm>`). It takes every live phase with `held_for` set (whatever
   its id: a phase a stopped or release-held run left joins this one), rewriting `held_for` to this run's
   id and logging `held_for: NNN moved to run <id>`, and every phase parked for a `uat-at-end` final test.
   It ignores `Approved to run` and the flow override, says
   `final test (run <id>): phases 021, 022 (N steps)`, and runs sections 4 and 5.
3. **In production,** section 5 step 2's PRs into `main` are the owner's `[HUMAN GATE]`, an owner stop
   (`kind: signoff`): the run shows `waiting: your [HUMAN GATE] on main`.
4. **Don't release** (`references/staging-test.md`, section 5): nothing is promoted or reverted. Each held
   phase keeps `stage: staging-test`, `held_for` and its recorded results, and has `waiting_on_owner`
   cleared. Log `release held: <reason>`, then run
   `pal-work uat-end --project <key> --result not-released --reason "<reason>"` (exit 2, a Pal Center
   without `--reason`: once more without it, the reason in the done message; exit 5: tell the owner).
   Report `--state idle`. Outside a run, a don't release in a `uat-at-end` final test does the same with
   no `pal-work` call.
5. **Needs UAT.** On a needs-UAT project the run's final test is a UAT: Pal Center opens it, and
   `references/uat.md` section 3 runs instead of sections 4 and 5.
