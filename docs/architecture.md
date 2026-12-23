# Veilbox v3 — Architecture

This document describes the current architecture of the Veilbox v3 rebuild at
**Phase 1 (Foundation + Compatibility Engine)**.

It distinguishes three kinds of content:

1. **Architectural invariants** — hard constraints that must never be violated.
2. **Rebuild decisions** — Phase choices (details in `phase0-decisions.md` and
   `compat.md`).
3. **Future phases** — work explicitly deferred.

---

## 1. Architectural invariants

These hold across the whole rebuild and must never be violated:

1. The generic engine never branches on compositor names.
2. Compatibility validation will occur **before** any mutation in later phases.
3. Failed compatibility must eventually guarantee **zero system changes**.
4. `state.json` is the authority for the active environment.
5. The running compositor is **not** the authority.
6. Shared SDDM remains shared infrastructure.
7. Environment switching must never replace shared SDDM.
8. Active removal must preserve shared graphical infrastructure.
9. Non-active removal must preserve the active state record.
10. `veil update` will remain a thin DNF passthrough with a doctor gate.
11. Identity is environment-specific.
12. Wizard order: `role → environment → capabilities → workspace`.
13. Fedora RPM/DNF is the native packaging model.
14. v2 Debian live-build architecture must not leak into v3.

## 2. Architectural invariants — Phase 0 status

Every invariant above is either (a) satisfied by design of the Foundation or
(b) pending enforcement in a later phase. None are currently violated:

- Invariant 1–3: The generic engine (`internal/compat`) never branches on
  compositor names (invariant 1) and ships a pure, side-effect-free validation
  primitive (invariant 2). Zero-change-on-failure (invariant 3) is guaranteed
  in Phase 1 (no mutation path); later phases must call validation as a gate
  before mutating.
- Invariant 4–5: The state layer is the only authority wired into read-only
  commands; no compositor detection exists.
- Invariant 6–9: No switching/removal logic exists yet (deferred).
- Invariant 10: `update` is a placeholder (deferred).
- Invariant 11: `identity_assets` are stored declaratively per environment.
- Invariant 12: No wizard exists; its future order is encoded only in
  documentation.
- Invariant 13: v3 is a Go module targeting Fedora; no Debian packaging exists.
- Invariant 14: v2 live-build logic is isolated in archive/v2; v3 is the primary repository root platform.

## 3. Phase 0 structure

```
veilbox/
├── go.mod / go.sum        Go module (cobra + yaml.v3 only)
├── Makefile               build/test/vet/fmt/check
├── cmd/veil/              CLI entry point and Cobra commands
├── internal/
│   ├── domain/            domain models + validation
│   ├── catalog/           catalog loader/registry + validation + compat mapping
│   ├── compat/            generic compatibility engine (Phase 1)
│   ├── state/             state location + atomic persistence
│   └── cli/               shared output helpers
├── catalog/               declarative YAML (profiles/capabilities/environments)
├── tests/                 integration + CLI tests
└── docs/                  decisions + architecture + compat design
```

### Command surface (`veil`)

- **Read-only (functional):** `environment list`, `environment info`,
  `environment status`, `status`, `completion bash`.
- **Placeholders (deferred):** `onboard`, `install`, `remove`, `switch`,
  `activate`, `doctor`, `update` — each returns a controlled "not implemented
  in Phase 0" result. No lifecycle behavior is faked.

### Global flags

- `--verbose`, `--json`, `--config` (reserved), `--state-dir`, `--catalog-dir`.
- `--state-dir` and `--catalog-dir` are fully functional.
- `--json` is honored by read-only commands where practical.

## 4. Domain model boundaries

| Type | Package | Notes |
|------|---------|-------|
| Profile | `internal/domain` | YAML catalog object; validates required fields + bash-only shell |
| Capability | `internal/domain` | Tier `implemented`/`planned`; `rpm_payload` stored as data |
| Environment | `internal/domain` | Compositor/shell required; compatibility fields stored as data |
| Component | `internal/domain` | Minimal placeholder for plan/lifecycle construction (not populated) |
| Plan | `internal/domain` | Minimal placeholder for Phase 2+ (not populated) |
| State | `internal/domain` | JSON; authority for active environment; atomic persistence |
| Component (compat) | `internal/compat` | Normalized generic component for the validation engine; separate from the domain Component |

`compat.Component` deliberately differs from `domain.Component`: the latter is a
lifecycle/plan unit; the former is the validation abstraction. Keeping them
separate lets `internal/compat` stay independent of domain/catalog and any
lifecycle concern.

## 5. Catalog

The catalog is a set of declarative YAML files under `catalog/`. Loading and
validation live in `internal/catalog`. Validation includes:

- schema version supported
- kind matches the expected object type and directory
- required metadata present
- names non-empty and unique per kind
- capability tier valid
- profile → capability references resolve
- malformed YAML produces useful errors
- compatibility declarations valid against the central token registry and slot
  rules (`ValidateCompat`, Phase 1)

Full selection compatibility semantics (mutual-provides/conflicts/slots across
a chosen set) are evaluated by `internal/compat`, not during catalog load.

### Locked objects

- **Profiles (5):** cloud-engineer, developer, platform-engineer, sre, vibe-coder
- **Capabilities (5):** terminal, editor, git, container, cloud
  - `cloud` is `planned` and has `rpm_payload: false` (no RPM, no install).
- **Environments (2):** niri-desktop (niri/noctalia), labwc-minimal
  (labwc/labwc)
- **Shell:** bash only (fish/zsh deferred).

## 6. State

`internal/state` provides:

- Location resolution with documented precedence.
- Versioned `state.json` model (schema 1).
- Load, save, and **atomic** write (temp file + fsync + rename).
- Validation: valid JSON, supported schema, active-env ∈ installed, timestamp
  is RFC 3339.
- Empty/uninitialized and corrupt-state handling.

`active_environment` is authoritative only when a full activation has completed
(recorded by a later phase). Read-only commands never infer it from the
running session.

## 7. Testing

- **Unit tests** are co-located in `internal/domain`, `internal/catalog`,
  `internal/state`.
- **Integration/CLI tests** live in `tests/` and build the binary, running it
  against temporary catalog and state directories.
- All tests are isolated with `t.TempDir()`; none touch `/var/lib/veilbox`, DNF,
  SDDM, a graphical session, or real Fedora packages.

## 8. Future phases (deferred from Phase 1)

- Phase 2: planning and installation (PlanInstall, DNF abstraction), the
  execution of compatibility validation as a mandatory preflight gate before any
  mutation, installation and removal, environment activation/switching,
  onboarding wizard, Doctor (including graphical session detection), SDDM
  configuration, RPM packaging (veilbox-core, veilbox-experience-*), `veil
  update` (thin DNF + doctor gate), fish/zsh, cloud install behavior, ARM64,
  ISO/QCOW2 builders, OOBE.
