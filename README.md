# pal-harness

The shared AI harness for AI Workshop projects. It holds the project manifests,
generated tables, the pinned-copy writer/checker, numbering commands, and the
practices and templates content.

Projects consume it as a pinned `.pal-harness/` copy committed in their own repo
(see ADR-0004 in the pal-center repo), not as a live dependency.

## Commands

Run as `go run github.com/althenlimzixuan/pal-harness/cmd/pal-harness@v<version> <command>`,
where `<version>` is the project's `harness.version`. `dir` defaults to `.`.

| Command | What it does |
|---|---|
| `check [--reader <version>] [dir]` | In an SSOT root (`project.yaml`): validates the manifest, checks that the generated blocks in `README.md` and `CLAUDE.md` match it, that `.pal-harness/` matches this release (overridden items skipped), and that `.github/workflows/ssot.yml` calls `check.yml@v<version>` with that version. It also validates `doc/features.yaml`, `specs/*/phase-state.yaml` and the `expected:` list in the front matter of `specs/*/retro.md` (a retro without front matter is skipped), and reports drift in the loaders under `.claude/`. In the workspace root (`workspace.yaml`): checks the registry block in `CLAUDE.md`. On a `harness.version` mismatch it reports only that and the command to run instead. With `--reader <version>` (the harness version the installed Pal Center reads phase state with), it also prints a `warning:` line for each field a state file uses that is newer than that version; warnings do not change the exit code. |
| `generate [dir]` | Rewrites the generated blocks from the manifest. Writes nothing if any block is missing or broken. |
| `pin [dir]` | Writes this release's `.pal-harness/` copy, leaving overridden items untouched, and the skill and agent loaders into `.claude/skills/` and `.claude/agents/`. SSOT root only. |
| `spec new [--number NNN] <slug> [dir]` | On a clean tree, creates branch `docs/NNN-slug` with `specs/NNN-slug/spec.md`. With an `origin` remote it runs `git fetch origin dev` and branches from `origin/dev` with no upstream; it stops when the fetch fails, origin has no `dev`, or local `dev` has commits not on `origin/dev`. With no `origin`, it branches from local `dev`. `NNN` is one past the highest number in `specs/`, on `dev` and `origin/dev`, and in any `docs/NNN-*` branch, local or remote, that holds its own `specs/NNN-*/phase-state.yaml` (a phase in flight). A `docs/NNN-*` branch without one is pre-made: when it alone would raise the number, nothing is written and it exits `1`, naming the branches and both numbers (`rerun with --number 017 or --number 018`). `--number NNN` (three digits) uses that number, refused when `specs/NNN-*` exists in the tree, on `dev` or `origin/dev`, or a branch with phase state holds it. SSOT root only. |
| `adr new <slug> [--conflict] [dir]` | Creates `doc/ADR/NNNN-slug.md` from the ADR (or conflict ADR) template. `NNNN` is one past the highest number in `doc/ADR/`, on `dev` and on `origin/dev`. SSOT root only. |
| `render <file.md>` | Renders a Markdown file as a phone-readable page. |
| `log <phase folder> <headline> [body file]` | Appends `## YYYY-MM-DD HH:MM — <headline>` (and the body file's text) to `phase-log.md` and sets `last_progress_at` in `phase-state.yaml`, both from the system clock. The folder must hold `phase-state.yaml` and sit inside a worktree set (`.pal-worktrees/`); otherwise it writes nothing. |
| `contrast <foreground> <background>` | Prints the WCAG 2 contrast ratio of two colours (`#rgb`, `#rrggbb`, `rgb()`, `oklch()`) and whether it passes AA for text (4.5:1) and for large text and UI parts (3:1). An `oklch()` colour outside sRGB is clipped, with a note; alpha is refused. |
| `mem [--min 2GiB] [--wait 0] [--every 30s]` | Prints the available physical memory against the minimum. With `--wait`, re-checks every `--every` until it is enough or the wait ends. Windows and Linux. Exit `0` enough, `1` still short, `2` usage or a platform it cannot read. |
| `cpu [--max 25%] [--for 10s] [--wait 0] [--every 30s]` | Measures the whole machine's CPU use over `--for` and prints it against the maximum (`cpu busy: 7% over 10s (maximum 25%): ok`). With `--wait`, re-measures every `--every` until it is quiet or the wait ends. Run before the paired speed check. Windows (`GetSystemTimes`) and Linux (`/proc/stat`). Exit `0` quiet, `1` still busy, `2` usage or a platform it cannot read. |
| `minors [--tag <tag>] [--task <N>] <ledger>` | Lists the deferred minors in sdd's ledger (`Task N: minor (deferred) [tag]: …`) grouped by tag: `carry`, `final`, `later`, `issue`, then sdd's `parked` lines, then `untagged` (no tag or an unknown one), then a count of `fixed`. `--tag` and `--task` filter the list. Exit 0 when every minor is tagged, 1 when one is not, 2 on usage or an unreadable file. |
| `merge-check [--base origin/dev] [dir]` | Fetches the base branch, then tries the merge of `HEAD` with it in a throwaway worktree in the temp folder, which is always removed; the caller's tree, index and branch are never touched. Prints `merge-check: clean against <base>` (exit 0), or `merge-check: conflicts with <base>:` and one conflicted path per line (exit 1). Exit 2 when the folder is not a git repo, the fetch fails or the merge cannot run. Works with git older than 2.38. |
| `adb [dir]` | Reads `doc/devices.yaml` (ports, and devices with a name, a role, a USB serial and a last wireless address), reconnects each device at its saved address or the one `adb mdns services` finds, and sets `adb reverse` for each port. Prints one line per device, a new address to save, and the pairing request for a device still missing. Never disconnects a device or restarts the adb server. Exit `0` every device ready, `1` one not ready, `2` usage, no `doc/devices.yaml` or no `adb`. |
| `fingerprint [--rev HEAD] [--with <path>]... [--dir .] <spec \| ->` | Reads a spec of one `<job>: <path> <path> ...` line per CI job and prints `<job>=<fingerprint>` for each: the SHA-1 of the job name and the git object id at `--rev` of each path it lists and each `--with` path (`missing` when absent). The CI gate skips a job whose fingerprint already passed. Exit `0` printed, `2` usage, a bad spec or not a git repository. |
| `utf8 [dir]` | Checks every file git tracks under `dir` (default `.`) and prints `<path>:<line>: not UTF-8` for each text file that is not valid UTF-8, with its first bad line, and `<path>:<line>: non-ASCII range: build it from code points` for each script (`.js .ts .tsx .mjs .cjs .py .sh .ps1 .go`) with a `[…]` range whose two ends are literal non-ASCII characters. Binary files (a NUL in the first 8000 bytes) are skipped. Exit `0` clean, `1` a bad file, `2` usage or not a git repository. |
| `bounds [--bg <#rrggbb>] [--tolerance 8] <file.png>` | Measures the box around everything in a PNG that is not the background (`--bg`, default the top-left pixel; a pixel within `--tolerance` of it in every channel counts as background) and prints `box: x= y= w= h=` and `width W% height H% of <w>x<h>; centre offset x X% y Y%`, so a render check can test a mark's size target. Exit `0` printed, `1` only background, `2` usage or not a PNG. |
| `serve [--port 0] [--for 30m] <dir>` | Serves `<dir>` read-only on `127.0.0.1` for the browser tools, which refuse `file:` URLs (QA summaries, screenshot folders, `render` pages), and prints `serving <dir> at http://127.0.0.1:<port>/ until <HH:MM>`. Paths that start with a dot (`.git`, `.env`, `..`) get 404. It stops by itself after `--for` (at most 2h) or on an interrupt, so it is the one command a session runs with `run_in_background`. Exit `0` stopped, `2` usage, a missing folder or a port it cannot open. |
| `measure [--widths 320,360,768,1280] [--height 800] [--select <css>]... [--browser <path>] [--timeout 30s] <url>...` | Loads each URL (one `http` or `https` origin, such as a local preview or `serve`) in the installed Chrome or Edge, headless, inside a frame of each width (headless Chrome will not make a window narrower than 500 px; media queries follow the frame), and prints per URL and width `<path> at <w>: scrollWidth S, clientWidth C: ok` or `: overflow D px` with up to 5 `sticks out: <element> (right R)` lines, then each `--select` element's `x y w h, right gap G` (first match, `(1 of N)`), and `measure: no sideways overflow` or `measure: overflow at N of M`. The browser is `--browser`, else `PAL_BROWSER`, else Chrome, then Edge, at their usual paths, with a throwaway profile; scrollbars are hidden, as on a phone. A small local proxy makes the frames same-origin and drops their `X-Frame-Options` and `Content-Security-Policy` headers. Set `PAL_BROWSER_NO_SANDBOX=1` where the browser's sandbox cannot start (a container or CI runner). Exit `0` no overflow, `1` overflow or a `--select` not found, `2` usage, no browser, a URL that does not answer 2xx, or no result within `--timeout`. |
| `version` | Prints the harness version. |

Exit codes: `0` clean or done, `1` findings (or a block `generate` cannot write), `2` usage,
I/O or precondition error.

## Reusable workflows

Called from a project's `.github/workflows/` at `@v<version>`:

| Workflow | What it does |
|---|---|
| `check.yml` | Runs `pal-harness check` (the SSOT repo's `ssot.yml`). |
| `ci-gate.yml` | Runs `utf8` (a non-UTF-8 text file, or a script with a literal non-ASCII range, makes the gate red), then fingerprints each job's paths (`fingerprint`) and outputs `decisions` (`run` or `skip`) and `fingerprints` as JSON; a job whose fingerprint already passed is skipped. |
| `ci-mark.yml` | Records each job that passed as `refs/ci-passed/<job>/<fingerprint>`. |

A project's `ci.yml` starts from `.pal-harness/templates/ci.yml` (`devops_cicd.md`, **The CI gate**).
