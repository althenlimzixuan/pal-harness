# Stage: staging test (`staging-test`)

The owner runs each bundle feature's test script. A feature is done only when it passes here.

Under `no-owner-test` (SKILL.md, **Flow overrides**) this stage is skipped: sign-off goes straight
to `.pal-harness/skills/phase/references/ship.md`, and nothing here runs. Under `uat-at-end` with Company mode on, a
phase parks here for the final test instead (`references/uat-at-end.md`), which runs this file once for every phase.

## 1. The environment

1. **The project has staging:** staging is built from nothing from the `staging` branches, with
   fresh seed data: the owner's test accounts (the same ones Codex's UI review uses, from
   `doc/review-brief.md`) plus sample data. Never production data.
2. **No staging yet:** start the local stack from `origin/staging` of each repo (in the set: `git -C <set>/<component> fetch origin`, then
   `git -C <set>/<component> switch --detach origin/staging`), with fresh seed data the same way.
   Results are recorded with `env: local`.
3. **Workflow Overrides say "test on production":** run the promotion and deploy of
   `.pal-harness/skills/phase/references/ship.md` sections 1–2 first, then this test on production
   (`env: prod`). On a project that needs UAT (`references/uat.md`), test on staging or the local stack instead.
4. Mobile: the owner uses Expo Go pointed at the staging API (on the local stack, the API's LAN
   address).
5. **The two-role seed.** A project whose tests use two roles (an owner and a second user, a sender
   and a receiver) keeps one two-role seed script: the sign-ups, the shared data, the invite and
   sample entries. The first phase that needs it adds the script as a plan task. Run it after the
   fresh seed data, so the owner never builds the setup by hand; the message names what it made.

## 2. Regression first

Once the project has staging, run regression (and the load test when `load_test: true`) against
staging now; write the reports into `_test_reports/<component>/<YYYY-MM-DD-HH>-<NNN-slug>/` on
`docs/NNN-slug` before the owner starts. A blocking result: fix it as in section 5 (up to 3 rounds),
then "needs you".

## 3. Pre-flight

Run it before "ready for your test", and again when the owner comes back after the session waited
or compacted:

1. The API (staging, or the local stack's API, database and seed data) answers its health check, and each test account
   the message names exists. When the stack uses Docker, `docker info` answers first (Docker not running is fixed or
   asked for first); a local stack starts with `pal-harness stack up` in its compose folder (`devops_cicd.md`, **One
   stack per folder**), which drops a host port another container holds.
2. Metro starts as `env -u CI npx expo start` in Git Bash (a `CI` the session inherits turns file watching off); after
   a checkout switch (section 1) cold (`npx expo start --clear`, `CI` dropped the same way), the app fully reloaded.
3. **Read from the repo, fresh each time, never from session notes**, memory or an earlier message: the app id from the
   app config (`npx expo config --type public --json` in the mobile component with the variant's env, field
   `android.package`), the phones from `doc/devices.yaml`. The message names each with its source (`app id <id> from
   npx expo config`). In a mobile project, `pal-harness adb` (as `adb --package <id>`; `react_native.md`, **Device testing**) reports every
   phone in `doc/devices.yaml` ready, with `adb reverse` up for each port the app uses (Metro's 8081; on the local
   stack the API's port), and its `build:` line. A phone not ready: the message asks for what `pal-harness adb` names (Wireless debugging on, or the pairing code
   and port up front), not mid-test. The adb server is up (`adb devices` answers). Each phone is proved to load the
   code under test (**The build under test**: `loads Metro` or `loads update <id>`), else the session installs or
   publishes it, or tells the owner, before "ready". Each phone starts from a fresh app: `adb -s <serial> shell pm
   clear <package>` (allowed by `pal-harness adb allow`; otherwise the app's debug-only reset); never the bare
   `adb shell pm clear <package>`, which the allowed entries don't cover.
4. Free memory: `pal-harness mem` (`devops_cicd.md`, **Free memory before heavy runs**); under 2 GB free, the message warns
   the owner, and the session stops what it started and no longer needs. The servers the owner tests on are **protected**
   until the test ends, logged `protected: <name> <port or container>` each: never stopped unasked, even on low memory.

**Step wording.** Each step names exactly what to stop or start ("stop the API only; leave Metro running"). Going offline
is written as the phone action ("turn on airplane mode on the phone"), never "go offline", which reads as the owner leaving.

The message reports each check in one line. A check that fails is fixed before the owner starts, or it is the first thing the message asks of the owner.

## 4. Ready for the owner

1. Set the bundle features `not-tested`.
2. `waiting_on_owner` with `kind: staging-test`, the published spec page as the link (its Features hold the test scripts) and `questions: 0`. Commit and push.
3. PushNotification, kept short: "needs you: phase NNN is ready for your test — N steps". The
   in-session message lists each bundle feature's numbered steps inline (do → expect), then the
   link, and says where to test: the URL, the test account for each role (names, never passwords),
   Expo Go. With a `Pal Center version:` line of 0.4.0 or later, it adds: the steps are also there
   in Pal Center's Work tab, each feature's **Test** button under Waiting on you opens its steps.
   After a QA pass (`references/qa.md`), it links the QA summary (`specs/NNN-slug/qa/summary.md`)
   and says every step passed there.
4. Collect the results:
   - With a `Work CLI: "<path>"` line and `Pal Center version:` 0.4.0 or later, arm
     `"<path>" wait-results --phase NNN --timeout 9m` through Monitor and re-arm it on exit 3 (still
     waiting). Exit 0 prints the runs as JSON: record them in step 5. After a resume or compaction
     run `"<path>" results --phase NNN` first. Exit 5 (Pal Center not running) or no line: the
     walk-through below.
   - Otherwise walk the owner through each test script step by step through Remote Control: show
     one step (do, expect), wait for pass or fail (a note only on a failed step), then the next.
   - **Answered in the session.** A reply here to a waiting or parked test ("all passed", "step 3
     failed: …") is the result: each step it names gets its result, a note only on a failed step,
     and "all passed" covers every step. Once every step has one, stop `wait-results`, clear
     `waiting_on_owner` and log `UAT answered in session: N pass, M fail`; then section 5 or 7.
5. Record every step in the feature's `results` in `doc/features.yaml` (`{date, env, step, result, note, issue}`). With
   Pal Center's runs, copy them: one entry per press, in order; a re-run step adds an entry after the first and never
   replaces it. A chat reply is the record only without them. Commit and push after each feature.

**Under `uat-queue`** (SKILL.md, **Flow overrides**; a phase with `held_for` set is untouched by these rules):

1. **Park.** A test still unanswered 20 minutes after the "needs you" is parked as awaiting UAT:
   `waiting_on_owner` stays set, the session reports `--state waiting` (SKILL.md, **Owner stops**
   step 6), and `wait-results` stays armed. `/pm pickup` may then start the next card. Keep the
   local stack, Metro and the installed test build running while `pal-harness mem` shows 2 GB free
   or more (below that, stop them), and always write `Rebuild: <one command>` (the stack, seed, Metro
   and test build, from the SSOT root) in the park's log entry and the queue message.
2. **One test.** When a later phase joins the queue (`references/signoff.md`, section 1), its
   message replaces the earlier ones: it lists every queued phase's steps, oldest phase first, each
   under its phase number, so the owner tests once. Each session records only its own phase's results.
   Its pre-flight (section 3) reuses a stack that answers its health check on the newest
   `origin/staging`; otherwise it runs the recorded `Rebuild:` command there, never from scratch.
3. A failed step is handled by its own phase's session, as section 5 says; the hold on the batch
   is in `references/ship.md`, section 1.

## 5. A failed step: fix now, defer or don't release

Ask, with a recommended answer and its reason. In a final test (`references/uat-at-end.md`) or a UAT (`references/uat.md`) the owner may also answer **don't release** with a one-line reason, never the session's own choice: nothing is promoted or reverted, the step keeps its result (no fix, no issue), and every held phase stays held on `staging` for a later final test or UAT (`uat-at-end.md` section 6, `uat.md` section 3).

- **fix now** — a session fixes it now:
  1. The feature becomes `fixing`. When `waiting_on_owner` is cleared for the fix, the log keeps its original `since` and `link`.
  2. In each repo involved, the fix branches from staging: `fix/NNN-<short>`, a worktree in the
     set from `origin/staging` (run `git -C <set>/<component> fetch origin` first). The next phase's work on `dev` never reaches staging this way.
  3. Test first (run red), then the fix; one review (`pal-review-code` and `pal-review run --kind code`;
     exit codes, the version rule, severity and 3 fix rounds as in `references/review.md`). A fix
     that changes behaviour the owner sees re-reads the affected test scripts and updates any step
     whose expected result changed, in the spec and in `doc/features.yaml`; the message before the
     retest says which steps changed. Each fix round is done only when the repo's full lint,
     typecheck and test commands pass (`npm run typecheck`) in every repo it changed and the spec's test-script commands ran
     (`references/review.md`, section 4; `references/build.md` section 3, **After a fix wave**).
  4. Its PR into `staging` merges on its own after the review and green CI (`devops_cicd.md`, **Waiting on CI and
     merging**), with `gh pr merge <n> -R <owner/repo> --merge` (never squash); staging (or the local stack)
     redeploys. Then PR the same branch into `dev` too, merged with `--merge`.
  5. The step reopens: the feature becomes `retest` only when its `results` hold at least one entry (a fix before any
     result leaves it `not-tested`, so Pal Center's Test button stays), and `waiting_on_owner` goes back to
     `{kind: staging-test, since: <original since>, link: <the test page>, questions: 0}` in the same
     commit (`pal-harness check` flags a lost one: Pal Center's row and test runs need it). Run the
     pre-flight (section 3) again after the redeploy, then the owner runs that step again.
- **defer** — only a backlog issue is filed:
  1. `gh issue create -R <owner/repo>` with label `bug` and a body starting
     `Feature: F-012. Why: step N failed on <env>: <note>`; add it to the backlog board.
  2. Put the issue (`owner/repo#n`) in that result's `issue`. The feature becomes `deferred`: not
     done. `/pm` sets it `retest` when the issue closes.

## 6. Anything else the owner raises

Something that is not a failed step ("make that button bigger") gets the same choice:

- **fix now** when it is small and within this phase's features, handled like a failed step;
- otherwise **defer**: an issue labelled `feedback` (the owner's own feedback) on the backlog, with
  the feature it concerns.

## 7. When every step is answered

1. Each bundle feature is `passed` when every step passed, `deferred` when any step was deferred.
2. `gates.staging_test_done` the date; clear `waiting_on_owner`; `stage: shipping`. Commit and push;
   compact (SKILL.md, **Owner stops** step 6).
3. Go to `.pal-harness/skills/phase/references/ship.md`.
