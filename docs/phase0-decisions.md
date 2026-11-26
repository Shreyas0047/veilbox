# Phase 0 — Foundation: Rebuild Decisions

This document records the technical decisions made while implementing the
**Phase 0 (Foundation)** of the Veilbox v3 rebuild.

> **IMPORTANT:** These are **REBUILD decisions**, NOT recovered historical
> implementation details. The historical v3 implementation is permanently
> unavailable and has not been reconstructed or guessed. Everything here is a
> deliberate, forward-looking choice based on the authoritative architecture
> baseline, made to produce a clean, extensible Foundation layer.

---

## Go module path

- **Module:** `github.com/Shreyas0047/veilbox/v3`
- **Go version directive:** `go 1.26`
  - Matches the installed Fedora toolchain (`golang 1.26.5`).
  - `1.26` is the valid `go` directive form; the patch version is implicit.

## Dependencies

- `github.com/spf13/cobra` — CLI framework (required for the documented command
  structure and `completion`).
- `gopkg.in/yaml.v3` — YAML decoding for the declarative catalog.
- **No Viper.** Configuration is handled with the standard library and explicit
  flags/environment variables.
- **No Testify.** Testing uses only the Go standard library `testing` package.
- These are the only two external dependencies.

## State file location

- **Default state directory:** `/var/lib/veilbox`
- **State file:** `/var/lib/veilbox/state.json`

### Why `/var/lib/veilbox`

- `/var/lib` is the FHS-designated, persistent, architecture-independent data
  location, consistent with how system packages store mutable runtime state.
- It is the natural home for state owned by the eventual Fedora RPM platform.
- It keeps `state.json` (the source of truth for the active environment) out of
  per-user configuration so it is shared appropriately on a single-user machine.

### Override precedence

The state directory is resolved with the following precedence (highest first):

1. `--state-dir` CLI flag
2. `VEILBOX_STATE_DIR` environment variable
3. `/var/lib/veilbox` (default)

### Why `VEILBOX_STATE_DIR` exists

- It lets the state subsystem be tested and exercised without ever touching the
  real `/var/lib/veilbox` on a development or CI machine.
- It provides an escape hatch for alternative deployments (e.g. containers,
  non-root installs) without rewriting the state subsystem.

The location is resolved once through `internal/state/location.go`, so changing
it later only requires changing that one place.

## Catalog location strategy

- **Development catalog root:** `./catalog` (committed to the repository).
- Resolved with the following precedence:
  1. `--catalog-dir` CLI flag
  2. `VEILBOX_CATALOG_DIR` environment variable
  3. `./catalog` (relative to the working directory)

The catalog loader (`internal/catalog`) accepts any catalog root; no development
path is hard-coded in the application. This leaves room for RPM packaging to
install the catalog to a system location (e.g. `/usr/share/veilbox/catalog`)
later, without changing the loader. **RPM packaging is not implemented in
Phase 0.**

## Catalog schema version

- Catalog objects use `schema_version: 1`.
- Envelope shape:

  ```yaml
  schema_version: 1
  kind: <profile|capability|environment>
  metadata: { ... }
  spec:     { ... }
  ```

- Compatibility fields (`provides`, `requires`, `conflicts`, `slots`) are
  stored and loaded as data only. **No compatibility semantics are evaluated in
  Phase 0** (that is Phase 1).

## State schema version

- State records use schema version `1`.
- Phase 0 state fields:

  ```json
  {
    "schema_version": 1,
    "active_environment": "...",
    "environment_activated_at": "...",
    "installed_environments": [...],
    "profile": "...",
    "capabilities": [...],
    "last_update_check": "..."
  }
  ```

- State authority rule (unchanged from baseline): `active_environment` in
  `state.json` is the authority. The running compositor or graphical session is
  never inspected to determine activation (that belongs to the later Doctor
  phase).

## Why the standard library was chosen for configuration

- Keeps dependencies minimal (only `cobra` + `yaml.v3`).
- Avoids a heavyweight configuration stack for what is, at Phase 0, a small,
  well-defined set of inputs (flags + a couple of environment variables).
- Reduces supply-chain surface and keeps the Foundation auditable.
- A richer config layer can be introduced later if a real need emerges.

## Why both a flag and an environment variable for state/catalog

- The CLI flag is ergonomic for interactive/ad-hoc use.
- The environment variable is ideal for CI, scripts, and tests where the flag
  is inconvenient to thread through every invocation.
- Tests rely on pointing both at temporary directories, guaranteeing isolation.

## Domain model scope note

The exact historical domain schemas (Profile, Capability, Environment,
Component, Plan, State) are **UNKNOWN**. Phase 0 defines the minimal fields the
Foundation needs (catalog + state read-only behavior). `Component` and `Plan`
are declared as minimal placeholder types reserved for Phase 1+ lifecycle work;
they carry no invented historical details.

## Test organization note

Domain, catalog, and state unit tests are co-located in their respective
`internal/...` packages (so they can access internals). The `tests/` package
holds integration and CLI-level tests that build the binary and run it against
temporary catalog/state directories, plus thin public-API composition tests.
The full validation matrices live in the co-located tests.
