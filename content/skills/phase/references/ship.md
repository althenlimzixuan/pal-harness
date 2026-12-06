# Stage: ship (`shipping`, then `done`)

After the owner's staging test is passed or deferred (under `no-owner-test`, straight after sign-off): promote to `main`,
deploy, tear staging down, write the retro, close out. SKILL.md's **Flow overrides** change sections 1, 2 and 4 as marked. On a needs-UAT project only the UAT session promotes (`references/uat.md`).

## 0. Before ship

1. **The runbook dry-read.** Read every command and file name in the phase's runbooks (`doc/runbooks/`, and the plan's
   **Owner-run commands**) against the owner's real files: the `.tfvars` names, the workflow names, the package, the
   profile names. Fix any mismatch in the runbook first, on `docs/NNN-slug`.
2. **Hand over the Owner-run commands** as one numbered list in one message, with the exact text and
   where to run each, and the exact format of every value it asks for (`plan.md`, item 15), before
   the promotion; never find them mid-run. Wait for the owner's "done" on
   the ones ship needs before going on; the rest go in the final message.
3. **Reader check**: run it again (SKILL.md, **Until Pal Center and CI catch up**). A warning goes in
   the done message as one line, `Pal Center X reads harness Y; update Pal Center to see <field>`, so
   the owner updates Pal Center before the next phase writes that field.

## 1. Promote to `main`

1. First run step 3's checks (`pal-work mode` again, then **Held phases on staging**); then, in each component repo the phase touched, and in the SSOT repo (single-repo: the SSOT repo
   only):
   `gh pr create -R <owner/repo> --base main --head staging --title "Promote staging to main (phase NNN)"`,
   wait on CI and merge with a merge commit (`devops_cicd.md`, **Waiting on CI and merging**; `gh pr merge <n> -R <owner/repo> --merge`). It merges on its
   own until the product is in production.
2. A project in production has the owner's gate on `main` (its Workflow Overrides): title these PRs
   `[HUMAN GATE] …` and wait for the owner as an owner stop (`kind: signoff`); never merge them
   yourself. Under `auto-promote`, `staging` → `main` merges on its own once CI passes, with no
   `[HUMAN GATE]` prefix.
3. Already promoted (a "test on production" project): skip this section. Under `uat-at-end`, one session promotes every held phase (`references/uat-at-end.md`, section 5); under a run, the final-test opener (section 6 there). Read `pal-work mode` again first: with `<KEY> needs UAT: yes`, no promotion here and no section 2 (`references/uat.md`, section 1), except in the UAT session itself (section 3 there); with the mode unknown, the `[HUMAN GATE] ` title and `needs UAT unknown` line of that section. **Held phases on staging.** Read every other live phase's `phase-state.yaml` (`origin/docs/[0-9]*`): one with `held_for` set, or parked for a `uat-at-end` final test (`stage: staging-test`, no `waiting_on_owner`), has untested code on `staging` that this promotion would carry to `main`. Unless this session runs that final test or the UAT, do not promote: an owner stop (`kind: questions`), `Phases NNN, MMM are held on staging untested; promoting phase PPP ships them too. Open the final test for them now? (recommended: yes: one test, then one promotion)`.
4. **Under `uat-queue`**, every queued phase (all merged on `staging`) is promoted together:
   1. Wait until every queued phase's test is passed or deferred. A failed step in a phase that a
      later queued phase builds on holds the whole batch until it is fixed now or deferred. Steps that
      publish anything (a store release, a public post, a payment) stay must-wait: never deferred to
      unblock the batch.
   2. The session of the oldest queued phase promotes `staging` → `main` as step 1 says, once for all.
   3. Every other session checks that `main` already holds its sign-off merge commit
      (`git -C <path> merge-base --is-ancestor <commit> origin/main` after a fetch), skips this
      section and does the rest of ship (deploy check, statuses, retro, close-out). Each session
      writes only its own phase's state.

## 2. Deploy and smoke check

1. Production deploys only from `main`, by the project's own pipeline. Watch it to the end.
2. Run the smoke check: the project's runbook check if `doc/runbooks/` has one, otherwise the health
   endpoint and the main journey's first screen. Write the result in the log.
3. A failed deploy or smoke check: "needs you" with what failed (`kind: questions`). Do not start
   another phase on top of it.
4. No production environment yet: write "no production deploy yet" in the log and go on.
5. **Under `installer-ready`** steps 1–4 do not apply (there is no deploy); instead:
   1. Once `main`'s CI is green, tag `vX.Y.Z` (the version the phase set) on the merge commit and
      push the tag (tagging is pre-authorized). Wait for the release workflow to publish the
      release (`gh run watch <id> -R <owner/repo>`, then `gh release view vX.Y.Z -R <owner/repo>`).
   2. Download its installer, through Bash:
      `gh release download --pattern '*-setup.exe' --dir "$USERPROFILE/Downloads" --clobber vX.Y.Z -R <owner/repo>`
      (in PowerShell the folder is `"$env:USERPROFILE\Downloads"`; never a bare `/Downloads`).
      Check the file exists at that path before giving it to the owner.
   3. A failed release workflow or download: "needs you" with what failed (`kind: questions`),
      as section 2 step 3 does for a deploy.
   4. Never stop or start Pal Center, and never run the installer: the owner installs when it
      suits them.
   5. The release notes and the session's final message carry the What to expect now list, the
      release link and the installer's full path (`%USERPROFILE%\Downloads\<file name>`). Add the
      list to the notes with `gh release edit vX.Y.Z -R <owner/repo> --notes-file <file>`, the file
      holding the release's notes plus the list.
6. **An app store release or OTA update** is held under Company mode, in a run, while quiet or on a needs-UAT project (section 8).

## 3. Tear staging down

1. Staging is always torn down after the test (the project's teardown; on the local stack, stop it and remove its
   containers and seed data). Before it starts, the teardown message lists what it removes and what is **left in
   place**: volumes, containers or data the owner's own test run made (`docker volume ls`, the project's compose
   name), each with the command the owner runs to remove it. A refusal on an item already listed is not stuck.
2. A failed teardown is a "stuck" alert: send "needs you" with the error (Pal Center alerts on it too, once it
   exists). Staging also tears itself down after 48 hours idle; never rely on that.
3. Under `no-owner-test`, skip this section when nothing was started for a test.

## 4. Statuses and cards

1. The bundle features keep their final status (`passed` or `deferred`); move each card to its column (pm skill
   mapping). Under `no-owner-test` they become `shipped`, never `passed`.
2. Close each bundle issue the phase fixed and the owner passed (or shipped, under `no-owner-test`), if a PR did not
   close it: `gh issue close <n> -R <owner/repo> --comment "Shipped in phase NNN"`.

## 5. Retro

1. Dispatch the `pal-retro` agent with the phase folder; the session files nothing itself and reports what the agent
   filed. The agent writes `specs/NNN-slug/retro.md` from `.pal-harness/templates/retro.md`: what went well (keep),
   what went badly (fix), and the ideas. Keep it short.
2. File each idea as a harness capture in Pal Center's inbox with the session-start line `Capture CLI: "<path>"`:
   `"<path>" --kind harness --project <key> "<idea>"` (exit 4 rejected, 5 Pal Center not running). With no line or
   exit 5, write the ideas to `_feedbacks/YYYY-MM-DD-HHmm.md` in the SSOT repo, one line each, marked `harness`.
3. The good points stay in `retro.md`.

## 6. Close out

1. `stage: done`; clear `waiting_on_owner`; update `last_progress_at`. **Diagrams:** on `docs/NNN-slug`, draw or update
   `doc/diagrams/<operation>.mmd` for each operation the phase added or changed, matching what was built; log
   `diagrams: N drawn, M updated` or `diagrams: no operation changed` (`product_docs.md`, **Living diagrams**).
2. Open the close-out PR (`gh pr create -R <owner/repo> --base dev --head docs/NNN-slug`) from `docs/NNN-slug` into
   `dev` (the branch's second PR): the retro, the results and statuses in `doc/features.yaml`, the final
   `phase-state.yaml`, the `doc/diagrams/` files, any `_feedbacks/` note. It merges on its own once CI is green (`devops_cicd.md`, **Waiting on
   CI and merging**; `gh pr merge <n> -R <owner/repo> --merge`). Pal Center reads the phase from `dev` from now on.
3. Once deployed (or, with no production yet, once staging → main merges; under `installer-ready`, once the installer
   is downloaded; under needs UAT with no promotion, at once) and the close-out PR merged, write **recommended next**: run the pm skill's **Recommended next**
   (`.pal-harness/skills/pm/SKILL.md`), which writes through its own worktree. Then, when `doc/releases/held.md` has
   rows, the held-release check (section 8 step 3).
4. PushNotification: "done: phase NNN shipped — <one line>. Retest: N. Deferred: N." Under `installer-ready`, add the
   installer's full path. Under needs UAT with no promotion: `done: phase NNN closed out` and the `Not on main` line of `references/uat.md` section 1 step 3.
5. **Offer `auto-promote`.** When `harness.flow_overrides` lacks it and `doc/decisions.md` has no answer on it, read
   this phase's and the previous phase's sign-off and ship PRs (`gh pr view <n> -R <owner/repo> --json
   createdAt,mergedAt,commits`). All four merged within 15 minutes of opening, with no commit after opening → the done
   message ends with one question: "Turn on auto-promote? Your last two phases' gate PRs merged within 15 minutes,
   unchanged. (recommended: yes)". Record the answer in `doc/decisions.md`; a yes adds the override in a `chore/` PR;
   a no is never asked again. Skip the offer when either phase had no ship PR (needs UAT, or a final test promoted it).

## 7. Clean up

1. In every worktree of the set: `git status` clean and `git log '@{u}..'` empty (run git through Bash; on a detached
   HEAD use `git -C <path> log origin/<branch>..<branch>`). Anything unpushed → push it or say what it is; never
   remove a worktree that holds unpushed work.
2. `git -C <project root>/<component> worktree remove <set>/<component>` for each component, then
   `git -C <project root> worktree remove <set>`.
3. Delete the phase's local branches only after the read-only compare (`workflow.md`, **Compare before any branch
   delete**): per branch `git log --oneline origin/dev..<branch>`, `git diff --stat origin/dev...<branch>` and `git
   cherry origin/dev <branch>`. Delete with `git branch -d` only when every commit is on `dev`; otherwise keep it and
   list its unique commits and files in the done message.

## 8. Held store releases

Under Company mode, a store release goes out only (a) when all the project's approved work is
finished, (b) when the owner asks, or (c) when a run's final test or a UAT promoted to `main`. It covers every app on any platform: a Play or App Store
upload, a store build registration, an OTA update. A project runbook that says each phase releases
is overridden by this section under Company mode.

1. **When.** `pal-work mode` says Company mode is on, the project is in a run (any `Run:` line, `Run: paused` included) or quiet, `<KEY> needs UAT: yes`, or the mode is unknown (`company-mode.md`,
   section 1 step 3). With Company mode plainly off and none of these, release as the runbook says.
2. **Hold.** Promote, deploy the API, run its gates and build the store build from `main` as usual, then stop before
   the upload, registration or publish. Add a row to `doc/releases/held.md` (from
   `.pal-harness/templates/held-releases.md`) in the close-out PR. The done message says `store release held (N held);
   it goes out when Approved to run is empty, or when you ask`. Under needs UAT with no promotion, `main` has nothing new: build nothing, add no row; the UAT session builds after its promotion.
3. **(a) Check.** After every close-out, and in every `/pm` or pickup run that finds nothing to claim: `held.md` has
   rows, the Roadmap's `Approved to run` is empty, and no other phase is in `In flight` or `Waiting on you`. **(b)**
   The owner asks, in any session of the project. **(c)** A run's final test or a UAT promoted (`references/uat-at-end.md` section 6, `references/uat.md` section 3).
4. **One batched publish.** The handover starts `Release reason: (a) all approved work is finished` or `Release
   reason: (b) you asked` or `Release reason: (c) a final test or UAT released it`. It publishes the newest held build only (`main` holds every earlier change; unpublished
   versions are skipped), as a store release when any row says `store`, else one OTA update, with one set of notes
   merged from every row. The runbook's owner-run steps go as one numbered list (section 0 step 2). It is public:
   never by default (`company-mode.md`, section 3).
5. On the owner's "done", clear the rows, and log the version, track, date and the reason.
