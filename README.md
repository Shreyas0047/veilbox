<div align="center">

  <img alt="Veilbox Linux — Build. Boot. Ship anywhere." src="./readme-hero.svg" width="100%">

  <h1>Veilbox</h1>

  <p><strong>A Modern, Keyboard-Driven Developer & DevOps Platform</strong></p>

  <p>
    <a href="https://github.com/Shreyas0047/veilbox/actions/workflows/ci.yml">
      <img alt="CI" src="https://img.shields.io/github/actions/workflow/status/Shreyas0047/veilbox/ci.yml?branch=v3&style=flat-square&label=CI">
    </a>
    <a href="#-architectural-generations">
      <img alt="Generations" src="https://img.shields.io/badge/Generations-v1%20%7C%20v2%20%7C%20v3-blueviolet?style=flat-square">
    </a>
    <a href="#-veilbox-v3-active-platform">
      <img alt="Platform" src="https://img.shields.io/badge/Base-Fedora%20RPM-informational?style=flat-square&logo=fedora">
    </a>
    <a href="#-veilbox-v3-active-platform">
      <img alt="Engine" src="https://img.shields.io/badge/Language-Go%201.24%2B-00ADD8?style=flat-square&logo=go">
    </a>
    <a href="LICENSE">
      <img alt="License GPL-2.0" src="https://img.shields.io/badge/License-GPL%202.0-FF6F00?style=flat-square">
    </a>
  </p>

  <br>

</div>

Veilbox is an open-source operations platform and developer operating environment designed for engineers who want a minimal, keyboard-driven Wayland desktop with a native container workflow.

---

## 🏛️ Architectural Generations

Veilbox has evolved across three major engineering iterations:

| Generation | Role | Tech Stack | Status & Location |
|---|---|---|---|
| **v3** | **Operations Platform (Current)** | Go (`veil` CLI), Fedora base, declarative YAML catalog, atomic state engine | **Active Development** (Repository root) |
| **v2** | **Debian Live ISO Distro** | Debian 13 (Trixie), `live-build`, Niri + Noctalia, Calamares installer, DevOps stack | **Archived** in [`archive/v2/`](archive/v2/) |
| **v1** | **From-Scratch Linux OS** | Custom compiled Linux Kernel 7.1, BusyBox userspace, containerd, Dropbear SSH | **Archived** in [`archive/v1/`](archive/v1/) (includes 25-chapter guide) |

---

## 🚀 Veilbox v3 (Active Platform)

Veilbox v3 is a **Fedora-based operations platform** (centered around the `veil` CLI and native RPM/DNF packages) rather than a rigid monolithic ISO. It provides declarative management of developer environments, capabilities, and system profiles.

### Core Architectural Concepts

1. **Declarative Catalog (`catalog/`):**
   - **Profiles:** Pre-defined roles including `developer`, `devops`, `sre`, `platform-engineer`, and `cloud-engineer`.
   - **Environments:** Wayland desktop environments such as `niri-desktop` (Niri + Noctalia) and `labwc-minimal`.
   - **Capabilities:** Toolchain modules including `terminal`, `editor`, `git`, `container`, and `cloud`.
2. **Compatibility Engine (`internal/compat`):**
   - Declarative preflight validation (`provides`, `requires`, `conflicts`, and mutual exclusion slots) that runs **before** any system mutations.
   - Guaranteed zero-change-on-failure.
3. **Deterministic Planning (`internal/plan`):**
   - Computes reproducible `PlanInstall` and `PlanRemove` execution graphs incorporating package dependencies, lifecycle hooks, and configuration actions.
4. **Authoritative State Engine (`internal/state`):**
   - Atomic state persistence (`/var/lib/veilbox/state.json`) as the single source of truth for installed and active environments.

---

## 📂 Repository Structure

```
veilbox/
├── cmd/veil/           # `veil` CLI entry point and subcommands
├── internal/           # Core platform subsystems
│   ├── catalog/        # Catalog loader and schema validator
│   ├── cli/            # CLI printing and formatting utilities
│   ├── compat/         # Generic declarative compatibility validation engine
│   ├── config/         # System configuration actions and file templating
│   ├── dnf/            # DNF / RPM package manager abstraction
│   ├── domain/         # Domain models (Profile, Capability, Environment, State)
│   ├── hooks/          # Lifecycle execution hooks (pre/post install/remove)
│   ├── plan/           # Deterministic plan generation engine
│   └── state/          # Atomic state persistence (/var/lib/veilbox/state.json)
├── catalog/            # Declarative YAML manifests (profiles, environments, caps)
├── docs/               # Architecture invariants & design decision records
│   ├── architecture.md
│   ├── compat.md
│   └── phase0-decisions.md
├── tests/              # End-to-end integration and CLI test suites
├── Makefile            # Build and test orchestration
├── go.mod              # Go module definition
├── archive/            # Historical generations of Veilbox
│   ├── v1/             # Custom kernel + BusyBox scratch OS & book
│   └── v2/             # Debian live-build ISO with Niri + Calamares
└── .github/workflows/  # Continuous integration pipelines
```

---

## 🛠️ Build & Development

### Prerequisites
- **Go:** 1.24 or later
- **Make:** GNU Make

### Commands

```bash
# Format code, run vet, execute all tests, and build binary
make check

# Build the `veil` binary to the project root
make build

# Run unit and integration tests
make test

# Format source files
make fmt
```

### Trying the CLI

```bash
# List available environments in the declarative catalog
./veil environment list

# Inspect a specific environment
./veil environment info niri-desktop

# Check system and environment status
./veil status
```

---

## 📚 Historical Archives

- **[Veilbox v2 (Debian Live ISO)](archive/v2/README.md):** The complete Debian Trixie live distribution featuring Niri scrollable tiling compositor, Noctalia shell, Calamares installer, and container toolchains.
- **[Veilbox v1 (From-Scratch Linux OS)](archive/v1/README.md):** The original scratch container host operating system, complete with a comprehensive [25-Chapter Architecture Guide](archive/v1/veilbox-guide.pdf).

---

## 📄 License

Veilbox is licensed under the [GPL-2.0 License](LICENSE).
