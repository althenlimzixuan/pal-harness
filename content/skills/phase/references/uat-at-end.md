# One test at the end of a Company-mode run (`uat-at-end`)

The owner's flow override `uat-at-end` (SKILL.md, **Flow overrides**) lets Company mode run straight
through the approved roadmap: no phase waits for its own staging test. Every phase still writes its
test script; when the approved work is done, the owner runs one final test that holds every phase's
un-run steps, and one promotion to `main` follows. `manifest` refuses it beside `no-owner-test` or
`uat-queue`.

## 1. When it applies

1. Only while `pal-work mode` (`references/company-mode.md`, section 1) says Company mode is on. With
   the mode off or unknown, every stage runs as written; a phase already held stays held, and the next
   `/pm` or close-out asks the owner whether to open its final test now.
2. Spec, plan, build, review and the QA pass (`references/qa.md`) run as written. Each bundle feature
   keeps its test script in the spec and in `doc/features.yaml`.
3. **Sign-off** (`references/signoff.md`) has no `[HUMAN GATE]` prefix and merges on its own once CI
   and the reviews pass, as under `auto-promote`; the promotion to `staging` follows. Phases held for
   the final test never hold staging: a sign-off pauses only while a final test is open or its
   promotion runs.

## 2. Park the phase

After the promotion to `staging` and the QA pass:

1. Set the bundle features `not-tested`; `stage: staging-test`; leave `waiting_on_owner` unset (no one
   is asked yet). `pal-harness check` skips its staging-test wait finding under `uat-at-end`.
2. Write the log entry `held for the final test`, with the test page's link and
   `Rebuild: <one command>` (the stack, seed, Metro and test build, from the SSOT root). Commit and push.
3. Check the trigger (section 3). When it is not met, stop what the phase started (the stack, Metro, an
   emulator), report `--state idle` and end the session: the next approved card starts at once through
   `/pm pickup`. Nothing waits for the owner.

## 3. The trigger

The final test opens when `Approved to run` is empty and every other live phase of the project
(`origin/docs/[0-9]*` branches' `phase-state.yaml`) is held for the final test or `done`. It is checked
by each phase as it parks (section 2 step 3) and by every `/pm` or `/pm pickup` run that finds nothing
to claim (pm `SKILL.md`, rung 6). The session that finds it met runs section 4, in its own worktree set
(`<KEY>-uat-<YYYYMMDD-HHmm>`), and says so in one line: `final test: phases 021, 022, 023 (N steps)`.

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
5. **A failed step:** fix now or defer, as `references/staging-test.md` section 5 says; the fix branches
   from `origin/staging`, and the step's phase goes back to waiting for that step.
6. While the final test is open, a new phase's sign-off waits (section 1 step 3).

## 5. The release

When every held phase's steps are passed or deferred:

1. Each held phase: features `passed` or `deferred`, `gates.staging_test_done` the date, `waiting_on_owner`
   cleared, `stage: shipping`; commit and push each.
2. **One promotion.** Promote `staging` → `main` once for all of them, as `references/ship.md` section 1
   says (a project in production keeps the owner's gate on `main`), then the deploy and smoke check
   (section 2 there).
3. Then, oldest phase first, the rest of ship for each held phase: statuses, the teardown, the retro and
   the close-out, each writing only its own phase's state.
4. The held store and OTA releases now meet `references/ship.md` section 8's condition (a): its
   handover runs, and publishing stays the owner's (never by default).
5. Log `final test done: N phases promoted`, report `--state idle`.
