<div align="center">

  <img alt="Veilbox Linux — Build. Boot. Ship anywhere." src="./readme.svg" width="100%">

  <h1>Veilbox Linux</h1>

  <p><strong>The AI-Native, Vibe-Coder Fedora Distribution — Styled with <code>val-niri</code> Aesthetics & Isolated Project Sandboxes</strong></p>

  <p>
    <a href="https://github.com/Shreyas0047/veilbox/actions/workflows/ci.yml">
      <img alt="CI Status" src="https://img.shields.io/github/actions/workflow/status/Shreyas0047/veilbox/ci.yml?branch=v3&style=for-the-badge&logo=github&label=CI&color=a3c9fe">
    </a>
    <a href="#-getting-started">
      <img alt="Base Fedora" src="https://img.shields.io/badge/Base-Fedora%2041-51A2DA?style=for-the-badge&logo=fedora">
    </a>
    <a href="#-visual-identity-val-niri">
      <img alt="Compositor Niri" src="https://img.shields.io/badge/Compositor-Niri%20Wayland-6A0DAD?style=for-the-badge">
    </a>
    <a href="#-ai-mcp--vibe-coder-stack">
      <img alt="AI Ollama + MCP" src="https://img.shields.io/badge/AI-Ollama%20%2B%20MCP-00ADD8?style=for-the-badge">
    </a>
    <a href="LICENSE">
      <img alt="License GPL 2.0" src="https://img.shields.io/badge/License-GPL%202.0-FF6F00?style=for-the-badge">
    </a>
  </p>

  <br>

</div>

---

## ⚡ Why Veilbox?

**Veilbox** is an opinionated, Fedora-based Linux workstation built for **vibe coders and AI-native builders**.

Most developer distros target senior DevOps engineers who already spend 10 minutes scripting their own `kubectl` setup. Meanwhile, AI-first builders hit constant friction: conflicting Python/Node versions, broken MCP JSON configs, agents running risky commands directly on the host OS, and bloated desktop environments eating RAM before a single local LLM or dev server starts.

Veilbox solves this out of the box:
- **Minimalist [`val-niri`](https://github.com/revaljonathan/val-niri) Aesthetic:** Clean Niri scrollable tiling + Waybar + Kitty + Rofi + Dunst + Yazi/Thunar + dynamic `swww` & `matugen` wallpaper theming.
- **Pre-Wired AI & MCP Stack:** **Ollama**, **Claude Code**, **Codex**, **OpenCode**, **VS Code**, **Zen Browser**, pre-configured MCP servers (`context7`, `playwright`, `filesystem`, `git`), and curated agent skills.
- **Safe Agent Sandboxes (`veil box`):** Rootless Podman project boxes that mount your workspace safely so AI coding agents can build and test without breaking your host OS.
- **Daily-Driver Ready:** PipeWire audio (`pavucontrol`), NetworkManager Wi-Fi, BlueZ/Blueman Bluetooth, Mesa/Vulkan graphics, `grim`/`slurp` screenshots, and `cliphist` clipboard history.

---

## 🎨 Visual Identity (`val-niri`)

Veilbox adapts the minimalist, sharp-edged aesthetic of [`revaljonathan/val-niri`](https://github.com/revaljonathan/val-niri) onto Fedora:

| Component | Tool | Role |
|---|---|---|
| **Compositor** | [Niri](https://github.com/niri-wm/niri) | Infinite horizontal scrollable tiling with `2px` sharp borders & smooth cubic-bezier animations |
| **Status Bar** | Waybar | Slim top bar with active dev ports (`:3000/:5173/:8000`), `veil box` count, Ollama status, Wi-Fi & battery |
| **Terminal** | Kitty | `0.88` opacity, block cursor with trail, JetBrainsMono Nerd Font |
| **Launcher** | Rofi (Wayland) | App launcher, `cliphist` clipboard picker, and power menu |
| **Notifications** | Dunst | Crisp top-right notifications with `0px` corners |
| **Files & Browser** | Yazi + Thunar + **Zen Browser** | TUI + GUI file management with Papirus icons and Zen Browser via Flathub |
| **Dynamic Theme** | `swww` + `matugen` | One-key wallpaper switching (`Mod+Shift+Z`) re-themes Niri, Waybar, Kitty, Rofi, and Dunst |

### ⌨️ Keybindings Quick Reference

| Shortcut | Action |
|---|---|
| `Mod + Return` | Open **Kitty** terminal |
| `Mod + D` | Open **Rofi** app launcher |
| `Mod + C` | Launch **VS Code** |
| `Mod + B` | Launch **Zen Browser** |
| `Mod + Y` / `Mod + E` | **Yazi** (TUI) / **Thunar** (GUI) file manager |
| `Mod + G` / `Mod + T` | Floating **Lazygit** / **htop** |
| `Mod + V` | Clipboard history (**cliphist** + Rofi) |
| `Mod + Shift + Z` | Cycle wallpaper & regenerate **Matugen** theme |
| `Mod + Shift + S` / `Print` | Area / Full screenshot to clipboard (`grim` + `slurp`) |
| `Mod + W` | Toggle Niri workspace overview |

---

## 🤖 AI, MCP & Vibe-Coder Stack

| Category | Included Tooling |
|---|---|
| **Editor & Browser** | **VS Code**, **Neovim**, **Zen Browser** |
| **AI Coding & LLMs** | **Ollama** (`ollama.service`), **Claude Code**, **OpenAI Codex CLI**, **OpenCode** |
| **MCP & Skills** | Pre-wired `~/.config/veilbox/mcp_servers.json` (`filesystem`, `context7`, `playwright`, `git`) + `~/.agents/skills/` |
| **Languages & Runtimes** | **Python 3** + `pip` + `uv` (isolated `/opt/veilbox/ai-venv`), **Node.js** + `npm` + `pnpm`, **Rust** + `cargo`, **Go** |
| **Containers** | **Podman**, `podman-docker`, `podman-compose`, `buildah`, `skopeo`, `lazydocker` |
| **VCS & CLI Glue** | `git`, `gh`, `lazygit`, `git-delta`, `tmux`, `bat`, `eza`, `fd-find`, `ripgrep`, `fzf`, `jq`, `zoxide`, `direnv`, `starship`, `fastfetch`, `htop` |
| **Hardware & Desktop** | PipeWire + `pavucontrol`, NetworkManager + `nm-applet`, BlueZ + `blueman`, Mesa/Vulkan, `polkit-gnome` |

---

## 🛡️ `veil` Control Plane & Sandboxes

```bash
# Preview or apply the Vibe-Coder workstation on Fedora 41/42
./veil onboard --dry-run
sudo ./veil onboard

# Run diagnostics across desktop, runtimes, AI tools, and dotfiles
./veil doctor

# Spin up an isolated rootless Podman sandbox for an AI agent
./veil box create my-app -p 3000:3000
./veil box enter my-app
./veil box list
./veil box rm my-app

# Inspect platform & environment state
./veil status
```

---

## 🚀 Getting Started

### Option 1: Bootable Fedora Live ISO
Build the lean Fedora 41 Live ISO (`kickstart/veilbox.ks`) via Podman/Docker or GitHub Actions:

```bash
./scripts/build-iso.sh
```

Boot the generated ISO in QEMU:

```bash
qemu-system-x86_64 -m 4096 -smp 4 -enable-kvm -cdrom output/*.iso
```

### Option 2: Bootstrap an Existing Fedora 41/42 Machine

```bash
git clone https://github.com/Shreyas0047/veilbox.git
cd veilbox
make build
./veil onboard --dry-run
sudo ./veil onboard
```

---

## 📂 Repository Structure

```
veilbox/
├── cmd/veil/           # `veil` CLI (onboard, install, box, doctor, status, plan)
├── internal/           # Go subsystems (box, catalog, compat, config, dnf, domain, hooks, plan, state)
├── catalog/            # Declarative YAML manifests (profiles, capabilities, environments)
├── configs/            # val-niri dotfiles, Waybar HUD, Matugen templates, MCPs, skills, scripts
├── branding/           # Wallpapers & visual assets
├── kickstart/          # Fedora Live ISO Kickstart (veilbox.ks)
├── scripts/            # ISO build script (build-iso.sh)
├── tests/              # Unit & CLI integration tests
└── archive/            # Historical Veilbox v1 (custom kernel) & v2 (Debian ISO)
```

---

## 🛠️ Development & Testing

```bash
make check    # Runs gofmt, go vet, go test ./..., and builds ./veil
```

---

## 📜 License

Veilbox Linux is open-source software licensed under the **[GNU General Public License v2.0 (GPL-2.0)](LICENSE)**.
