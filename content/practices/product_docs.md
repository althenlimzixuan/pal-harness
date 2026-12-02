# Product Documentation Practices

Covers the project's SSOT repo — the **management layer** above all code components. It is the
source of truth for **what** is being built and **why**. Where each kind of document lives is fixed
by the layout in `ssot_standard.md` (spec §4.1); this file does not redefine it. Code practices
(`go_api.md`, `nextjs_web.md`, …) cover *how*; this file covers *what/why* and how docs stay in sync.

## doc/ Structure (the documents this file covers)

The full layout is the table in `ssot_standard.md` §2 (spec §4.1). The documents this file covers
are `doc/PRD.md`, `doc/API.md`, `doc/openapi.yaml` (a copy of the provider's generated file) and
`doc/ADR/`.

`doc/` lives in the project's SSOT repo, never in a component. Designed work lives in
`specs/NNN-slug/` and raw feedback notes in `_feedbacks/`, both at the SSOT root, not under `doc/`.

## PRD.md — required sections

1. **Problem** — the pain, who feels it, why now
2. **Target users / personas**
3. **Value proposition** — one paragraph
4. **Goals & non-goals**
5. **User journeys** — the critical end-to-end paths
6. **Functional requirements** — numbered (`FR-1`), each testable
7. **Business rules** — non-obvious constraints Claude must not violate
8. **Success metrics / KPIs**
9. **Out of scope / future**
10. **Open questions**

The product `CLAUDE.md` is the **condensed** brief (tagline, users, domain, journeys, key rules).
`PRD.md` is the full detail. Business rules in the PRD **must** also appear in the product
`CLAUDE.md` so every surface inherits them through the `@../CLAUDE.md` import.

## ADR — one decision per file

Numbered, immutable once **Accepted** (supersede with a new ADR rather than editing).

Create ADRs with `pal-harness adr new <slug>` (or `pal-harness adr new <slug> --conflict` for a
conflict resolution). Fill in the template headings: Status/Date, Context, Decision, Consequences
(or Finding, Decision point, Decision, Reason, Changes for a conflict).

Statuses: `Proposed` → `Accepted` → `Superseded by ADR <NNNN>`.
Write an ADR for any choice that is expensive to reverse (datastore, auth model, cloud target,
admin stack, API versioning strategy).

## API contract — dual source of truth

A RESTful API has **two** synchronized artifacts:

| Artifact | Role | Produced |
|---|---|---|
| `doc/API.md` | Human-readable contract — endpoints, auth, error model, examples | Hand-written, surface-agnostic |
| `doc/openapi.yaml` | Machine spec for codegen, Swagger UI, contract tests | **Generated from the provider's code**; the SSOT file is a copy of it |
| Swagger UI | Live, browsable docs for consumers (web/mobile/B2B) | Served by the API from the spec |

**Universal rule — any RESTful API change:**
1. The provider's PR regenerates `openapi.yaml` at the origin (`make docs`) and commits it
2. The provider keeps Swagger UI served (e.g. `/swagger/index.html` in non-prod)
3. In the same piece of work, the SSOT repo's PR updates its `doc/openapi.yaml` copy and
   `doc/API.md` to match

**Generated artifacts flow down the ladder (§4.5):** provider → SSOT copy → consumers. The provider
generates `openapi.yaml` and is its only origin; the SSOT keeps a copy; consumers (`api-client`, web,
mobile) read the SSOT copy or the published client, never the provider's working tree. Each hop gets a
drift check that fails when the copy no longer matches its origin.
The §4.5 copy drift check is manual until a later harness release: before merging, compare each copy
with its origin.

The Postman collection in the SSOT's `postman/` is the truth for the collection (§4.7). Regenerate it
from the SSOT copy of `openapi.yaml` whenever the contract changes; a cloud Postman workspace is only a
mirror. Regenerating it is manual until a later harness release.

CI fails if the committed spec differs from a fresh generation (spec must never drift from code).
`doc/API.md` and `openapi.yaml` must describe the same endpoints — the human doc is the contract
consumers read, the spec is what tools consume.

## Living diagrams

`doc/diagrams/` shows how the product works today, not how a phase once planned it.

- **Operation:** anything a person or a job starts that crosses parts: a screen action that calls the
  daemon or the API, a background job, a CLI command. Each has one sequence diagram,
  `doc/diagrams/<operation>.mmd`, named in the owner's words (`release.mmd`), its labels the owner's
  words (`workflow.md`, **Plain English**).
- A spec draws its proposals in `specs/NNN-slug/diagrams/`: the phase's record, frozen with it.
- **At close-out**, before the close-out PR, on `docs/NNN-slug`, the phase draws or updates the
  `doc/diagrams/` file of every operation it added or changed, matching what was built (the code wins
  where it differs from the spec's proposal), and logs `diagrams: N drawn, M updated` or
  `diagrams: no operation changed` (`.pal-harness/skills/phase/references/ship.md` section 6).
- A quick fix that changes an operation's flow updates its diagram in its own PR.
- A monthly **Knowledge check** chore draws what slipped through
  (`.pal-harness/skills/pm/references/chores.md` section 4).

## Lifecycle (how the docs connect to delivery)

```
discovery → PRD.md → ADRs for expensive choices → API.md + openapi.yaml (contract)
  → build per stack practice → test (80% gate, testing.md) → deliver (devops_cicd.md)
```

Every functional requirement in the PRD should trace to a test; every API endpoint to a spec entry.
