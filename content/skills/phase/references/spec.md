# Stage: spec (`spec`, then `spec-review`)

The spec says what this phase builds and how the owner tests it. You draft it alone; the owner reads it once, in about 10 minutes, and answers in one line.

## 1. Read

Read-only, from the SSOT worktree:

1. `doc/north-star.md`, the lead card, and each bundle feature's `why` and `use_case` in `doc/features.yaml`.
2. Each bundle issue and the lead card's issue with every comment (`gh issue view <n> -R <owner/repo> --comments`),
   and their parent (the GitHub parent issue, or one the card or issue calls its plan or parent: "part of #N") the
   same way. An owner comment promising input not yet in the issue or the repo (boards, a baseline, images,
   wording) stops the drafting: an owner stop (`kind: questions`), "wait for it (recommended)" or "draft without
   it". Calls I made lists the comments read (`#115: 4 comments`). A bundle issue already done is closed with its
   link and left out (`/pm` **Bundle and vehicle** step 1); the summary gives the count closed.
3. `doc/decisions.md`: past owner answers. A question answered there is never asked again; it is a call.
4. When the API may change: `doc/API.md`, `doc/openapi.yaml`, and the component code as needed, read-only.

## 2. Draft

Write `specs/NNN-slug/spec.md` alone, in the sections `spec new` copied from `.pal-harness/templates/spec.md`, asking the
owner nothing, in plain English for the owner (`workflow.md`, **Plain English.**): diagrams, test steps and reports included.

- **Hardware the owner can't reach.** A test step that needs a device, an account or a place the owner cannot reach before
  sign-off is marked `unverified: <reason>`. It still ships; the sign-off PR lists it, so it is never signed off as tested.
- **Store identity.** Before a spec fixes an app package or bundle id, read the existing Play or App Store app's package
  (its listing or the release runbook) into Calls I made. A new id for an app already in a store is a numbered question.

1. **Summary:** the numbered points the template lists.
2. **Questions for the owner:** only questions that change what gets built. Numbered, at the top, each with its options
   and a recommended answer with a one-line reason, so the owner can reply `accept all` or `accept all except 2: B`.
3. **Calls I made:** every smaller choice, one line each with its reason.
4. **Features:** one block per bundle feature with its why, use case and numbered test script (step: what you do →
   what you should see). Write steps the owner can run with the seeded test accounts, each with one visible result,
   needing no code knowledge. A step whose expected result is correct but likely to surprise the owner says why, in
   the step itself: "→ you see X (by design: reason)". Check each step against where the owner will test: staging or
   the local stack (its fake or stubbed services, such as a fake file store, and which accounts exist there) and the
   real phone (airplane mode or Wi-Fi off drops wireless adb, so an offline step says how to stay connected: by USB,
   or on a build that needs no Metro). A step that cannot run there is rewritten, or moved to the automated tests
   with a line in Calls I made. A step whose result the QA copy's fakes cannot produce (a real Claude draft by its
   kind, a real store or service) ends `QA: owner test only (<reason>)`, so QA records it and the owner walks it; a missing seed is never the reason (item 5). A bundle fix the owner can see gets a step in the test script of the feature it
   touches; a fix for a `deferred` feature is tested by that feature's failed step. Approving the spec approves how
   the owner will test. A web step names its address (`/work/etp/`); on a page that exists, check its address and
   expected words on the current `dev` build (`pal-harness measure --text`) before the stop, and log `step check: N of N addresses and words match`; a page the phase builds is built at that address (the plan's task names it). **Destructive or optional steps** (removing the phone's screen lock, deleting an account, a
   reset) go in their own feature with their own test script, so skipping them is an explicit partial run. A test
   that needs two roles names the two-role seed (`references/staging-test.md`, section 1). Under `no-owner-test`
   (SKILL.md, **Flow overrides**) the test section is a **What to expect now** list instead: what behaves
   differently and where to see it, one line each, with nothing to run.
5. **UX outline:** screens or steps in plain words; delete it when nothing on screen changes, except its **QA seeds** line. It ends with **QA
   seeds:** the records each changed screen needs to look filled in QA, or `none`. Under it goes one `drives` entry per test-script step (under `no-owner-test`, per What to expect now line) that QA walks, naming the seed that puts the app in that line's state (`F-039 expect 2: project QC, 2 finished phases, none with a list; project QD, no finished phase`), one seed for each state a line names. A line no seed drives gets a seed added here; only a line whose result no QA data can produce (a real service, hardware, a missing fake) ends `QA: owner test only (<reason>)`, and a missing seed is never the reason. Under `no-owner-test`, where no owner test follows, a line whose result needs Docker or a sandbox the QA copy lacks ends `QA: known gap (<needs Docker | needs a sandbox>: <why>; proof: <test or CI job>)` instead: QA records it apart and the retro rates it by that proof; a line with no proof gets a seed or a test, never this marker (Pal Center phase 039, expect 3 and 6). Seeds have no more-than-half allowance, unlike fakes. Log `seed check: N of N lines driven, M seeds added` before the Codex doc review (Pal Center phase 036: no seed had finished phases without a list, so expect 2 ended owner test only). When the owner gave a visual
   prototype, a **Prototype:** line names it as the build target (path, screens covered, "build target: match the
   look"); a splash, icon or mark step states a size target. **Data sources:** when the spec says, or relies on, a
   screen's data already being served, list each figure, list or badge with the endpoint and field that serves it and
   where you checked it (the `doc/openapi.yaml` line, or the handler's file and line) in the template's **Data
   sources** table, before the Codex review. A figure nothing serves becomes a row in **Contract** (the phase adds it)
   or a numbered question. Delete the table when the phase builds every figure it shows.
6. **Contract:** only when the phase changes the API; the contract comes before any code. An endpoint table (method
   and path, what it does, errors) plus one sequence diagram per call in `specs/NNN-slug/diagrams/<name>.mmd`, linked
   from the table. REST under `/api/v1/`, RFC 7807 errors. A breaking change is a numbered question at the top, with
   its impact. Delete the section otherwise.
7. **Infrastructure:** every spec embeds `doc/infra.mmd`, the project's one diagram of its runtime parts (apps,
   services, databases, queues, outside services, CI and hosting) and how they connect. List the parts this phase adds
   or changes under it, or write "no change". No `doc/infra.mmd` yet → draft it from
   `.pal-harness/templates/infra.mmd` in this phase. A phase that changes the infrastructure updates `doc/infra.mmd`
   on `docs/NNN-slug`. Hygiene: names and kinds only ("API on Cloud Run", "MySQL"); never project ids, hostnames,
   client ids, keys or URLs, since some SSOT repos are public.
8. **Trust boundaries:** needed when code runs as another account or elevated, or reads a file, config, environment,
   pipe or registry value that another account or a less-trusted process can write; delete the section otherwise. One
   table row per input that crosses the boundary: the input, who can write it, who reads or runs it and as which
   account, the session or desktop, what stops misuse, and what it does not stop. Under it, one line per process that
   runs as another account or elevated: who starts it, which binary (and who can write that path), and where its
   environment comes from. Fill it before the Codex review, so a trust problem shows up in the spec, not at the final
   review.
9. **Security claims:** each claim that a security limit holds ("cannot", "never", "guarantees", "ensures",
   "prevents", "only X can") names what enforces it (an OS ACL, a check in code with its test, a token's scope) and
   what it does not cover. A limit kept only by convention or a deny list is written as what it reduces ("blocks the
   listed commands"), never as absolute.
10. **Out of scope** and the collapsed **Appendix**, as the template shows (a rule that follows another
    feature's rule or a decision lists every case of it, ending `cases: N of N`).

## 3. Size

1. About 10 minutes: about 1,500 words plus diagrams. Move detail into the collapsed appendix.
2. **Count the tasks** before the Codex review: per feature, about one per screen, endpoint, store or job it changes,
   plus the fixed ones (the QA copy, reports, a version bump, the session-0 run); the summary says `Size: about N tasks`.
   Still too long, over about 11 tasks, or more than about one working day of building → split the phase now, before
   any plan is written. Keep the part that fits, and make the split question 1: what stays, what becomes a new feature (recommended answer: split). On the owner's yes, add
   the new feature to `doc/features.yaml` as `todo` with its why and use case; `/pm` puts it on the board.

## 4. Codex reviews the spec

Run it before the owner sees the spec. `pal-review` is the absolute path from the session-start line `Codex review CLI:
"<path>\pal-review.exe"`; run each command with a Bash timeout of 600000 ms, and never beside a mutation check (`workflow.md`).

**Gap check first**, before every doc run (the first and each re-run): read the spec once against this list, fill
what is missing, and log `gap check: N filled` (0 is fine). **numbers:** every limit, count, size, time and price
has a value and a unit. **names:** every screen, button, field, message and notice has its exact words.
**states:** each screen's empty, loading, error and offline state; each status's moves (from, to, who moves it).
**empty cases:** none, one and many; a missing optional field; the first run; a second device or member. **seeds:** every QA-walked line has its `drives` entry or a `QA: owner test only (<reason>)` mark (item 5); re-log `seed check:`. **Calls agree.** Each pair of calls in **Contract** (and their diagrams) where one refers to the other (uses its output
or state, handles its error, runs before or after it) says the same names, fields, status codes, order and who calls
whom; fix each mismatch, then log `calls cross-checked: N pairs, M fixed` (Pal Center phase 031: three Codex majors).

1. **Not available:** no CLI path in the session-start context, or Pal Center older than 0.4.0 (the `Pal Center
   version:` line; no `doc` kind, no worktree sets). Add `doc: not available` (or `doc: not available (worktree
   set)`) to `codex.skipped`, write "Codex spec review: not available" in the log and Calls I made, and go on. Never
   run `pal-review` from the owner's checkout for a phase: it would review the owner's code, not the phase's.
2. Otherwise, from the set's root: `pal-review run --kind doc --spec specs/NNN-slug`. Exit 0: save the report as
   `specs/NNN-slug/reviews/codex-doc-YYYY-MM-DD-HHmm.md`; add 1 to `codex.spec`. 3: still running, `pal-review wait
   <id>` (same timeout) until it ends. 4: failed; Codex down (`workflow.md`) → no retry, one skip for the phase; else
   retry once, then `doc: failed (<reason>)` in `codex.skipped`, a note in Calls I made, go on. 5: skipped → `doc: skipped (<reason>)` in `codex.skipped`, go on.
3. Minor findings: fix them in the spec first. A wording-only finding (its fix changes no behaviour, contract, data or
   test script) is minor at most: fix it; Calls I made lists `Codex doc <id>: wording only, rated minor (<one line>)`.
   Other majors and criticals join the owner's questions with reason, impact and a recommended answer (critical first).

Codex never reviews the plan.

## 5. Send it

1. `pal-harness render <set>/specs/NNN-slug/spec.md`, then publish `spec.html` (SKILL.md, **Owner stops**).
2. `stage: spec-review`; bundle features `spec-review`; `waiting_on_owner` with `kind: spec-review`, the page link
   and the number of questions. Commit and push.
3. PushNotification: "needs you: spec NNN — <title>, N questions, about 10 minutes". Add "include load test" to the
   reply for a load test on staging. Wait.

## 6. The owner's reply

1. `accept all` takes every recommended answer. `accept all except 2: B` takes the rest and changes one. A reply
   that answers every question and asks for no change approves the spec.
2. A request for changes: revise the spec, then Codex checks the revision again (section 4) unless the reply says
   `skip Codex`; then add `doc rN: owner said skip Codex` to `codex.skipped`. Render, publish and send again (section 5).
   - **A new feature asked for during spec review** becomes its own card by default: a `todo` entry in
     `doc/features.yaml` with its why and use case, at most one line in this spec's Out of scope. It joins this phase
     only when the owner says so after being told it is a new feature.
   - **Live spec changes.** While the owner rules on the spec in the session, keep one running list of the owner's
     rulings in the spec's **Rulings** section, numbered and dated. Re-run the Codex doc check once per batch of
     changes, when the owner says the batch is done, not once per message.
3. An unclear reply: ask one short follow-up in the session.

## 7. On approval

1. Append each answered question to `doc/decisions.md`: `N. YYYY-MM-DD (phase NNN): <question> → <answer>`. Fold
   the answers into the spec's sections.
2. Set the spec's `Status:` to `Approved (YYYY-MM-DD)`. Re-render `spec.html`. When the reply says "include load
   test", set `load_test: true` in `phase-state.yaml`.
3. Copy each feature's test script into its `test_script` in `doc/features.yaml` (`{step, do, expect}`, numbered as
   in the spec). Under `no-owner-test`, copy the What to expect now lines the same way (`do`: where to look,
   `expect`: what is different).
4. `gates.spec_approved` the date; clear `waiting_on_owner`; `stage: planning`; bundle features `planning`. Commit
   and push; compact (SKILL.md, **Owner stops** step 6).
5. Go to `.pal-harness/skills/phase/references/plan.md`.
