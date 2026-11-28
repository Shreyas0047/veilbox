<div align="center">

  <img alt="Veilbox Linux — Build. Boot. Ship anywhere." src="./readme.svg" width="100%">

  <h1>Veilbox Linux</h1>

  <p><strong>The Container-Native, Keyboard-Driven Linux Distribution for DevOps & Infrastructure Engineers</strong></p>

  <p>
    <a href="https://github.com/Shreyas0047/veilbox/actions/workflows/ci.yml">
      <img alt="CI Status" src="https://img.shields.io/github/actions/workflow/status/Shreyas0047/veilbox/ci.yml?branch=v3&style=for-the-badge&logo=github&label=CI&color=00d4aa">
    </a>
    <a href="https://github.com/Shreyas0047/veilbox/releases">
      <img alt="Version" src="https://img.shields.io/badge/Release-v3.0--devops-blueviolet?style=for-the-badge&logo=git">
    </a>
    <a href="#-specifications">
      <img alt="Base Fedora" src="https://img.shields.io/badge/Base-Fedora%2041-51A2DA?style=for-the-badge&logo=fedora">
    </a>
    <a href="#-desktop-experience">
      <img alt="Compositor Niri" src="https://img.shields.io/badge/Compositor-Niri%20Wayland-6A0DAD?style=for-the-badge">
    </a>
    <a href="#-the-devops-stack">
      <img alt="Container Podman" src="https://img.shields.io/badge/Container-Podman%20%2B%20Docker-892CA0?style=for-the-badge&logo=podman">
    </a>
    <a href="LICENSE">
      <img alt="License GPL 2.0" src="https://img.shields.io/badge/License-GPL%202.0-FF6F00?style=for-the-badge">
    </a>
  </p>

  <br>

</div>

---

## ⚡ What is Veilbox?

**Veilbox** is an open-source Linux distribution and cloud operations platform designed from the ground up for **DevOps Engineers, SREs, and Platform Engineers**. 

Standard desktop distributions waste 1.5GB to 2.5GB of RAM running monolithic desktop environments (GNOME/KDE) before you launch your first container. Setting up container engines, bridge networking, Kubernetes CLIs, OpenTofu, and cloud credentials often takes hours on every new machine.

Veilbox eliminates this friction entirely:
- **Boots directly into [Niri](https://github.com/niri-wm/niri)** — an ultra-fluid, infinite-scrolling Wayland tiling compositor running at **<450 MB idle RAM**, leaving all your system resources for local Kubernetes clusters, containers, and VMs.
- **Pre-configured DevOps toolchain** — Docker/Podman (rootless, sockets pre-wired), `kubectl`, `helm`, `k9s`, `opentofu`, `ansible`, and `btop` ready out of the box.
- **Engineered with the `veil` engine** — an authoritative Go platform that manages your engineering profiles, environments, and toolchains declaratively with preflight compatibility validation.

---

## 🖥️ Desktop Experience

Veilbox adopts an uncompromising, keyboard-driven Wayland workflow powered by **Niri**, **Foot**, **Fuzzel**, and **Starship**.

<div align="center">
  <table>
    <tr>
      <td align="center"><strong>Component</strong></td>
      <td align="center"><strong>Tool</strong></td>
      <td align="center"><strong>Highlight</strong></td>
    </tr>
    <tr>
      <td><strong>Compositor</strong></td>
      <td><a href="https://github.com/niri-wm/niri">Niri</a></td>
      <td>Infinite horizontal scrollable-tiling, multi-monitor, Wayland-native</td>
    </tr>
    <tr>
      <td><strong>Terminal</strong></td>
      <td><a href="https://codeberg.org/dnkl/foot">Foot</a></td>
      <td>Blazing fast, GPU-accelerated, lightweight, UTF-8/emoji native</td>
    </tr>
    <tr>
      <td><strong>Launcher</strong></td>
      <td><a href="https://codeberg.org/dnkl/fuzzel">Fuzzel</a></td>
      <td>Instant application launcher & dmenu replacement</td>
    </tr>
    <tr>
      <td><strong>Prompt</strong></td>
      <td><a href="https://starship.rs">Starship</a></td>
      <td>Context-aware prompt showing active K8s cluster/namespace & AWS profile</td>
    </tr>
    <tr>
      <td><strong>Notifications</strong></td>
      <td><a href="https://github.com/emersion/mako">Mako</a></td>
      <td>Low-latency Wayland notification daemon</td>
    </tr>
  </table>
</div>

### ⌨️ Keybindings Quick Reference

| Shortcut | Action | DevOps Utility |
|---|---|---|
| `Mod + Return` | Open Foot Terminal | Instant terminal access |
| `Mod + K` | Launch Floating **K9s** | Instant Kubernetes cluster management |
| `Mod + B` | Launch **Btop** | Real-time CPU, RAM, disk, and process monitor |
| `Mod + D` | Open Fuzzel App Launcher | Fuzzy-find any installed tool or utility |
| `Mod + H / L` | Focus Column Left / Right | Navigate through infinite horizontal workspace |
| `Mod + Shift + S` | Interactive Screenshot | Area selection copied straight to Wayland clipboard |
| `Mod + Q` | Close Window | Clean process termination |
| `Mod + Shift + Q` | Exit Niri | Clean logout |

> *`Mod` is bound to the `Super` (Windows) key by default.*

---

## ☸️ The Pre-Baked DevOps Stack

No more curl-piping random installation scripts. Veilbox packages a complete cloud-native infrastructure toolchain:

| Domain | Included Tooling | Details |
|---|---|---|
| **Containers** | `podman`, `podman-docker`, `buildah`, `skopeo` | Full rootless container runtime with standard `docker` CLI drop-in compatibility and cgroups v2 |
| **Kubernetes** | `kubectl`, `helm`, `k9s`, `kubectx`, `kubens` | Cluster administration, chart management, multi-cluster context switching, and interactive TUI |
| **Infrastructure as Code** | `opentofu`, `ansible`, `packer` | Open-source declarative infrastructure provisioning and automated configuration management |
| **Observability & Inspection** | `btop`, `jq`, `yq`, `ripgrep`, `fzf` | High-performance JSON/YAML processors, regex search, fuzzy finding, and system telemetry |
| **Git & Version Control** | `git`, `lazygit`, `gh` | Rapid Git commit manipulation, terminal Git visualization, and GitHub API interactions |

### ⚡ Pre-Configured Shell Aliases

Sourced automatically via `/etc/profile.d/veilbox.sh` or `configs/bash/veilbox.bashrc`:

```bash
# Kubernetes
k='kubectl'              kgp='kubectl get pods'         kga='kubectl get all'
kl='kubectl logs -f'     kdp='kubectl describe pod'     kctx='kubectx'

# Containers
d='podman'               docker='podman'                dps='podman ps'
di='podman images'       dlogs='podman logs -f'

# Infrastructure as Code
tf='tofu'                tfp='tofu plan'                tfa='tofu apply'
```

---

## 🎯 Role-Based Engineering Profiles

Veilbox organizes capabilities into declarative YAML profiles (`catalog/profiles/`). Run `veil onboard` to select your role:

- **🛠️ DevOps (`devops`):** The flagship profile. Full container runtime, Kubernetes toolchain, OpenTofu, Ansible, observability, Git, and Foot terminal.
- **🛡️ Site Reliability Engineer (`sre`):** Emphasizes incident triage, observability (`btop`, `jq`, `yq`, `ripgrep`), Kubernetes cluster health, and container inspection.
- **🏗️ Platform Engineer (`platform-engineer`):** Optimized for building internal developer platforms, Helm charts, OpenTofu modules, and local Kind/Minikube clusters.
- **☁️ Cloud Engineer (`cloud-engineer`):** Streamlined for container image packaging, cloud CLI workflows, and infrastructure provisioning.
- **💻 Developer (`developer`):** Fast, distraction-free environment with Neovim, Foot, Git, and container isolation.

---

## 🚀 Getting Started

Veilbox offers **two installation workflows** to match how you work:

### Method 1: Bootable Live ISO (Bare Metal or VM)

Download or build the bootable Veilbox Live ISO and flash it to a USB drive:

1. **Flash with Etcher, Ventoy, or dd:**
   ```bash
   sudo dd if=veilbox-3.0-devops-x86_64.iso of=/dev/sdX bs=4M status=progress oflag=sync
   ```
2. **Boot the system:** Boots straight into the live Niri Wayland session on `tty1` (User: `veilbox`, Password: `veilbox`, with passwordless sudo).
3. **Launch K9s or Podman:** Press `Mod+K` or `Mod+Return` to begin working immediately.

### Method 2: In-Place Platform Setup (Existing Fedora Machine)

If you already have a Fedora 41+ installation or VM, transform it into Veilbox in seconds using the `veil` engine:

```bash
# 1. Clone repository
git clone https://github.com/Shreyas0047/veilbox.git
cd veilbox

# 2. Build the veil CLI binary
make build

# 3. Preview onboarding in dry-run mode
./veil onboard --profile devops --dry-run

# 4. Apply the DevOps profile to your system
sudo ./veil onboard --profile devops
```

---

## 🔧 CLI Command Reference

The `veil` CLI is your control plane for managing environments, toolchains, and profiles:

```bash
# Onboard your workstation to a specific profile
veil onboard --profile devops

# Inspect catalog environments
veil environment list
veil environment info niri-desktop

# Preflight plan generator (verifies compatibility before touching packages)
veil plan install niri-desktop kubernetes container terminal

# Check active platform and environment health
veil status

# Generate bash auto-completion
source <(veil completion bash)
```

---

## 🏛️ Project Architecture & Lineage

Veilbox has evolved across three distinct architectural milestones:

```
veilbox/
├── cmd/veil/           # `veil` CLI source code (Go 1.24+)
├── internal/           # Subsystems: compat solver, catalog, plan, state, dnf, hooks
├── catalog/            # Declarative YAML manifests (profiles, capabilities, environments)
├── configs/            # Pre-configured dotfiles (Niri, Foot, Starship, Bash)
├── kickstart/          # Fedora Kickstart definition (veilbox-devops.ks)
├── scripts/            # Automated ISO builder (scripts/build-iso.sh)
├── docs/               # Architecture Decision Records (ADRs) & specs
├── tests/              # End-to-end integration and unit test suites
└── archive/            # Preserved historical milestones
    ├── v1/             # From-Scratch Linux Kernel 7.1 + Busybox OS & 25-chapter book
    └── v2/             # Debian Trixie Live-Build ISO & Calamares installer
```

- **[Veilbox v3 (Current Platform)](.)**: Fedora-based, declarative operations platform with Go engine.
- **[Veilbox v2 (Debian Live ISO)](archive/v2/README.md)**: Debian Trixie live-build distribution with Calamares.
- **[Veilbox v1 (From-Scratch OS)](archive/v1/README.md)**: Scratch Linux kernel + initramfs OS documented with a [25-Chapter LaTeX Architecture Book](archive/v1/veilbox-guide.pdf).

---

## 🔨 Building the ISO from Source

You can build the bootable ISO locally using Podman/Docker or natively on Fedora:

```bash
# Build the ISO using containerized livemedia-creator
./scripts/build-iso.sh
```

The resulting ISO will be generated in `output/veilbox-3.0-devops-x86_64.iso`. You can boot it immediately in QEMU:

```bash
qemu-system-x86_64 -m 4096 -smp 4 -enable-kvm -cdrom output/*.iso
```

---

## 🤝 Contributing

Veilbox is built with love by developers, for developers. Contributions are warmly welcomed:

1. Fork the repository: `https://github.com/Shreyas0047/veilbox`
2. Create a feature branch: `git checkout -b feat/my-new-capability`
3. Run formatting and test checks: `make check`
4. Commit your changes: `git commit -m "feat: add terraform-validator capability"`
5. Push to the branch and open a Pull Request.

---

## 📜 License

Veilbox Linux is open-source software licensed under the **[GNU General Public License v2.0 (GPL-2.0)](LICENSE)**.
