# Veilbox v3 — Phase 1: Compatibility Engine

This document describes the Phase 1 **compatibility engine** of the Veilbox v3
rebuild. It distinguishes two kinds of content throughout:

1. **HISTORICAL ARCHITECTURAL INVARIANT** — a hard constraint established by
   the authoritative baseline that must never be violated.
2. **PHASE 1 REBUILD DECISION** — a Phase 1 design choice. These are forward
   design decisions, **NOT** recovered historical implementation details. Names
   and numbers that resemble historical ones (e.g. `Validate`, `FormatIssues`,
   `IncompatibleError`) are reused deliberately as rebuild choices and carry no
   claim of recovered source equivalence.

---

## 1. Scope

Phase 1 is **library-only**: a pure, side-effect-free validation engine in
`internal/compat`. It defines how a set of components can coexist, and is
designed to be consumed as a **mandatory preflight before any mutation**.

Out of scope in Phase 1 (deferred): DNF, installation, hooks, configuration,
activation, switching, removal, SDDM management, graphical session detection,
RPM packaging. None of these are implemented here.

---

## 2. Core concepts

### 2.1 Components

The engine operates on a normalized, catalog-kind-agnostic `compat.Component`:

- `Name` — opaque identity (the engine never interprets it).
- `Kind` — `environment` or `capability` (diagnostics/ordering only; behavior
  never branches by kind).
- `Provides` — tokens the component makes available to the set.
- `Requires` — tokens the component must have satisfied by the set.
- `Conflicts` — tokens that, when provided by another component, make the pair
  incompatible.
- `Slots` — exclusive resource keys → the value occupying them.
- `Origin` — optional source string for diagnostics (e.g. a catalog path).

**HISTORICAL ARCHITECTURAL INVARIANT:** the engine must be fully generic. It
must never contain code such as `if env == "niri"` / `if environment ==
"labwc-minimal"`, and must not branch on any compositor name. Component names
and slot values are free-form and never special-cased.

Profiles are **not** compatibility components: they select/recommend
capabilities only. The catalog projection (`catalog.ToComponents`) projects
capabilities and environments; profiles are excluded.

### 2.2 Tokens

**PHASE 1 REBUILD DECISION:** tokens form a centrally defined, code-authoritative
vocabulary in `internal/compat` (see section 3). Referenced tokens are validated
against this registry; unknown tokens produce deterministic declaration errors.
Tokens are **not** free-form. Token names and slot names live in separate
namespaces and never interact.

---

## 3. Rebuild-defined token registry

**PHASE 1 REBUILD DECISION.** The exact historical token set is **UNKNOWN**.
The following is the minimal curated vocabulary needed to give meaning to the
`provides`/`requires`/`conflicts`/`slots` declarations already present in the
committed catalog. It is deliberately limited: no speculative tokens
(no `monitoring`, no `fish`/`zsh`, no languages, no databases).

| Token | Category | Provided by |
|---|---|---|
| `terminal` | capability | capability `terminal` |
| `editor` | capability | capability `editor` |
| `git` | capability | capability `git` |
| `container` | capability | capability `container` |
| `cloud` | capability (planned) | capability `cloud` |
| `desktop-environment` | desktop | environments `niri-desktop`, `labwc-minimal` |
| `compositor-wayland` | compositor | environments `niri-desktop`, `labwc-minimal` |
| `tiling-compositor` | compositor | environment `niri-desktop` |
| `stacking-compositor` | compositor | environment `labwc-minimal` |
| `notification-daemon` | notification | environment `niri-desktop` |
| `launcher` | launcher | environment `niri-desktop` |

---

## 4. Provides / Requires semantics

**HISTORICAL ARCHITECTURAL INVARIANT:** requirements derive their meaning
generically from tokens and the effective set (`selected ∪ installed`). No name
knowledge is used.

Rules:

1. A requirement `T` is satisfied when at least one component in the effective
   set `provides` `T`.
2. **Self-provision is allowed:** a component's own `provides` may satisfy its
   own `requires` (designed in by the catalog author).
3. Selected components satisfy other selected components' requirements.
4. Installed components satisfy selected components' requirements (the
   "installed vs selected context").
5. **Planned capabilities satisfy tokens they provide** (see §5).
6. **RPM payload existence has no effect** on token satisfaction. Satisfaction
   is about the abstract target configuration; delivery (a missing RPM payload)
   is a separate, later-phase concern.

A missing requirement generates a structured `unsatisfied-requirement` issue.

---

## 5. Cloud planned-capability rule

**PHASE 1 REBUILD DECISION.**

```
cloud:
  tier: planned
  provides: [cloud]
  rpm_payload: false
```

`cloud` **DOES satisfy** `requires: [cloud]`. Compatibility satisfaction and RPM
delivery are separate concerns: compatibility reasons about the requested target
configuration, while delivery ability (missing payload) is surfaced by the Phase
2 planning layer, never by the compat engine. No RPM payload is added for
`cloud`, and no install behavior is implemented.

---

## 6. Conflict handling

**PHASE 1 REBUILD DECISION** (single-sided declaration):
`conflicts: [T]` on a component means "reject any *other* component that
provides `T`". The manifest declares the conflict on one side only; the engine
**derives the symmetric incompatible pair** and does **not** require a reverse
declaration.

Rules:

- Detected across the whole effective set (selected-vs-selected and
  selected-vs-installed).
- Each incompatible pair yields exactly **one** issue (no duplicate reports).
- A component's own provided tokens never conflict with its own `conflicts`
  declaration (no runtime self-conflict). A same-object provides+conflicts
  overlap is still flagged separately as a `self-conflict` declaration issue.
- Output is deterministic.

The catalog YAML is **not** modified to add reverse declarations; the
relationship is derived.

---

## 7. Slot handling

**PHASE 1 REBUILD DECISION** (name-exclusive slots):

- A slot name is a named exclusive resource key. Slot values are diagnostic
  metadata only.
- Two distinct components occupying the **same slot name** are incompatible,
  **regardless of their slot values** (different values do not allow
  coexistence, and equal values still collide).
- Distinct slot names coexist freely, even with equal values.
- Slots are name-exclusive by default; there is no per-slot opt-out in Phase 1.
- Detected across the effective set (selected-vs-selected and
  selected-vs-installed).
- No special cases exist for `compositor`, `wallpaper`, `shell`, or any other
  slot — all are handled uniformly.

This is what makes `niri-desktop` and `labwc-minimal` mutually exclusive (they
both occupy the `compositor` and `shell` slots) **without** any `conflicts`
declaration and without any name-specific logic.

---

## 8. Validation algorithm

**PHASE 1 REBUILD DECISION** (deterministic, collect-all):

The engine runs all stages and reports every issue found in one pass (no
fail-fast). Issue ordering is normalized and sorted so identical inputs always
produce identical output, independent of component order or map iteration.

Stages, in order:

1. **Normalize** — sort/deduplicate tokens and slot maps per component.
2. **Duplicates** — reject a component selected more than once.
3. **Sanity** — non-empty names; reject unknown declared tokens (registry).
4. **Self-meta** — reject same-object provides+conflicts overlap.
5. **Requirements** — each required token satisfied by the effective set.
6. **Conflicts** — derive incompatible pairs (single-sided, symmetric).
7. **Slots** — name-exclusive collision detection.

---

## 9. Validation input (installed vs selected context)

**PHASE 1 REBUILD DECISION.** Validation is DNF-free and system-free:

```
compat.Input{ Selected: []Component, Installed: []Component }
```

`Selected` are requested components; `Installed` are already-present components
supplied as data/context (e.g. derived from state by a later phase). Validation
**never queries the live system** and never inspects the running
compositor/session.

### Preflight / zero-change contract

**HISTORICAL ARCHITECTURAL INVARIANT:** compatibility validation must be usable
as a mandatory preflight before any mutation, and a compatibility failure must
be detectable **before** DNF, hooks, configuration, activation, or state
mutation.

**PHASE 1 REBUILD DECISION:** Phase 1 ships the pure validation primitive and
guarantees it is side-effect-free: it writes no state, executes no external
commands, and mutates neither its input (catalog or state) nor the live system.
Later phases call it as a gate before performing any mutation.

---

## 10. Error model

**PHASE 1 REBUILD DECISION** (exact API is a rebuild choice; historical
equivalence is not claimed).

- `CompatibilityIssue` — carries `Code` (stable machine-readable), `Severity`,
  component identity, pairing/other component, token, slot, and a human message.
- `CompatibilityReport` — `Valid` plus the ordered issue list.
- `Validate(Input) (*CompatibilityReport, *IncompatibleError)` — the caller can
  distinguish a **compatibility failure** (`*IncompatibleError`, matching
  `ErrIncompatible` via `errors.Is` / extractable via `errors.As`) from a
  **generic internal error** (any other error).
- `FormatIssues(report) string` — deterministic human-readable rendering.

Stable issue codes: `duplicate-selection`, `unknown-token`, `self-conflict`,
`conflict`, `unsatisfied-requirement`, `slot-collision`.

---

## 11. Catalog integration

**HISTORICAL ARCHITECTURAL INVARIANT:** catalog manifests remain the source of
compatibility declarations, and compatibility stays declarative.

**PHASE 1 REBUILD DECISION:** `internal/catalog` now imports `internal/compat`
and provides:

- `Catalog.ToComponents() []compat.Component` — deterministic projection of
  capabilities and environments into `compat.Component`.
- `Catalog.ValidateCompat() error` — declaration check: every
  provides/requires/conflicts token must be registered; no empty tokens or
  empty slot names. This runs during `catalog.Load` in Phase 1.

**PHASE 1 REBUILD DECISION:** zero mandatory catalog YAML schema changes were
introduced; the existing `provides`/`requires`/`conflicts`/`slots` fields already
carry the needed declarations.

---

## 12. Package layout

```
internal/compat/
├── types.go          Component, Input, CompatibilityIssue, CompatibilityReport, codes
├── registry.go       token registry (rebuild-defined vocabulary + validation)
├── normalize.go      deterministic normalization of components
├── validate.go       ordered, collect-all validation stages
├── errors.go         ErrIncompatible, IncompatibleError, FormatIssues
└── *_test.go         co-located unit tests
```

Dependency direction: `internal/catalog → internal/compat` (acyclic; compat
imports neither domain nor catalog).

---

## 13. Testing

The test matrix covers: token-registry known/unknown/determinism; provides/
requires (self-provision, selected↔selected, installed→selected, missing and
multiple requirements, multiple providers); the cloud planned-capability rule
(provides, satisfies, payload independence); conflicts (selected/installed,
single-sided, derived-symmetric, deterministic, duplicate prevention,
self-conflict prevention); slots (name-exclusive, value-independence,
selected/installed, coexistence, determinism); aggregate collect-all and stable
output; error-model detectability; a generic-engine regression (fabricated
names, no compositor knowledge); and a zero-change boundary test proving
validation mutates nothing.

All tests use isolated temporary directories and never touch `/var/lib/veilbox`,
DNF, SDDM, real graphical sessions, or real Fedora packages.

---

## 14. Verification

Phase 1 is verified with `gofmt`, `go test ./...`, `go vet ./...`,
`go build ./cmd/veil`, and `make check`.
