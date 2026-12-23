# Veilbox Linux — AI-Native & Vibe-Coder Fedora Live ISO Kickstart
# Target: Fedora 41/42 x86_64 with Minimalist Niri Aesthetic, VS Code, Zen, Ollama & veil box

lang en_US.UTF-8
keyboard us
timezone UTC --utc

network --bootproto=dhcp --device=link --activate
firewall --enabled --service=ssh
selinux --enforcing

rootpw --plaintext veiladmin
user --name=veilbox --groups=wheel --plaintext --password=veilbox

zerombr
clearpart --all --initlabel
autopart --type=plain --fstype=ext4

services --enabled=NetworkManager,sshd,systemd-resolved,bluetooth,podman.socket

# Microsoft VS Code RPM repository
repo --name=vscode --baseurl=https://packages.microsoft.com/yumrepos/vscode

%packages --default
@core
@standard
@hardware-support
kernel
kernel-modules
kernel-modules-extra
dracut-config-generic
grub2-efi-x64
grub2-pc
shim-x64
linux-firmware

# Niri Wayland Desktop & Daily-Driver Hardware
niri
waybar
kitty
rofi-wayland
dunst
thunar
papirus-icon-theme
jetbrains-mono-fonts
google-noto-sans-fonts
google-noto-color-emoji-fonts
pipewire
pipewire-pulseaudio
wireplumber
pavucontrol
NetworkManager
NetworkManager-wifi
network-manager-applet
bluez
blueman
lxpolkit
brightnessctl
playerctl
xorg-x11-server-Xwayland
mesa-dri-drivers
mesa-vulkan-drivers
vulkan-loader
wl-clipboard
grim
slurp
swaybg
flatpak

# Editors, Languages, Containers & CLI Glue
code
neovim
git
gh
git-delta
tmux
bat
fd-find
ripgrep
fzf
jq
htop
fastfetch
direnv
zoxide
python3
python3-pip
uv
nodejs
nodejs-npm
rust
cargo
golang
podman
podman-docker
podman-compose
buildah
skopeo
curl
wget2
unzip

%end

%post --erroronfail

# Passwordless sudo for live session
echo "veilbox ALL=(ALL) NOPASSWD: ALL" > /etc/sudoers.d/veilbox
chmod 0440 /etc/sudoers.d/veilbox

# Enable Flathub & install Zen Browser
flatpak remote-add --if-not-exists flathub https://dl.flathub.org/repo/flathub.flatpakrepo
flatpak install -y --noninteractive flathub app.zen_browser.zen || true

# Install Ollama & enable service
curl -fsSL https://ollama.com/install.sh | sh || true
systemctl enable ollama || true

# Install global pnpm & AI Coding CLIs
npm install -g pnpm @anthropic-ai/claude-code @openai/codex opencode-ai || true

# Create isolated Python AI/ML environment (keeps ISO lean & system Python clean)
mkdir -p /opt/veilbox
uv venv /opt/veilbox/ai-venv
uv pip install --python /opt/veilbox/ai-venv/bin/python \
    mcp openai anthropic httpx pydantic fastapi uvicorn numpy pandas || true

# Install static productivity tools (starship, lazygit, lazydocker, cliphist, yazi, swww, matugen)
curl -fsSL https://starship.rs/install.sh | sh -s -- -y -b /usr/local/bin || true
GOBIN=/usr/local/bin go install go.senan.xyz/cliphist@latest || true

YAZI_VER=$(curl -s "https://api.github.com/repos/sxyazi/yazi/releases/latest" | grep -Po '"tag_name": *"v\K[^"]*' || true)
if [ -n "$YAZI_VER" ]; then
    curl -fsSL "https://github.com/sxyazi/yazi/releases/download/v${YAZI_VER}/yazi-x86_64-unknown-linux-gnu.zip" -o /tmp/yazi.zip
    unzip -q /tmp/yazi.zip -d /tmp/yazi && install -m 0755 /tmp/yazi/yazi-*/yazi /usr/local/bin/yazi && rm -rf /tmp/yazi.zip /tmp/yazi
fi

MATUGEN_VER=$(curl -s "https://api.github.com/repos/InioX/matugen/releases/latest" | grep -Po '"tag_name": *"v\K[^"]*' || true)
if [ -n "$MATUGEN_VER" ]; then
    curl -fsSL "https://github.com/InioX/matugen/releases/download/v${MATUGEN_VER}/matugen-${MATUGEN_VER}-x86_64.tar.gz" -o /tmp/matugen.tar.gz
    tar -xzf /tmp/matugen.tar.gz -C /tmp matugen && install -m 0755 /tmp/matugen /usr/local/bin/matugen && rm -f /tmp/matugen.tar.gz /tmp/matugen
fi

LAZYGIT_VER=$(curl -s "https://api.github.com/repos/jesseduffield/lazygit/releases/latest" | grep -Po '"tag_name": *"v\K[^"]*' || true)
if [ -n "$LAZYGIT_VER" ]; then
    curl -fsSL "https://github.com/jesseduffield/lazygit/releases/download/v${LAZYGIT_VER}/lazygit_${LAZYGIT_VER}_Linux_x86_64.tar.gz" -o /tmp/lg.tar.gz
    tar -xzf /tmp/lg.tar.gz -C /tmp lazygit && install -m 0755 /tmp/lazygit /usr/local/bin/lazygit && rm -f /tmp/lg.tar.gz /tmp/lazygit
fi

LAZYDOCKER_VER=$(curl -s "https://api.github.com/repos/jesseduffield/lazydocker/releases/latest" | grep -Po '"tag_name": *"v\K[^"]*' || true)
if [ -n "$LAZYDOCKER_VER" ]; then
    curl -fsSL "https://github.com/jesseduffield/lazydocker/releases/download/v${LAZYDOCKER_VER}/lazydocker_${LAZYDOCKER_VER}_Linux_x86_64.tar.gz" -o /tmp/lzd.tar.gz
    tar -xzf /tmp/lzd.tar.gz -C /tmp lazydocker && install -m 0755 /tmp/lazydocker /usr/local/bin/lazydocker && rm -f /tmp/lzd.tar.gz /tmp/lazydocker
fi

# Deploy Veilbox dotfiles, MCPs, skills & wallpapers into /etc/skel and /home/veilbox
if [ -d /veilbox ]; then
    install -m 0755 /veilbox/veil /usr/local/bin/veil || true
    mkdir -p /usr/share/veilbox/wallpapers
    cp -r /veilbox/branding/wallpapers/* /usr/share/veilbox/wallpapers/ 2>/dev/null || true

    for HOME_ROOT in /etc/skel /home/veilbox; do
        mkdir -p "$HOME_ROOT/.config" "$HOME_ROOT/.local/bin" "$HOME_ROOT/.agents/skills"
        cp -r /veilbox/configs/niri "$HOME_ROOT/.config/"
        cp -r /veilbox/configs/waybar "$HOME_ROOT/.config/"
        cp -r /veilbox/configs/kitty "$HOME_ROOT/.config/"
        cp -r /veilbox/configs/rofi "$HOME_ROOT/.config/"
        cp -r /veilbox/configs/dunst "$HOME_ROOT/.config/"
        cp -r /veilbox/configs/fastfetch "$HOME_ROOT/.config/"
        cp -r /veilbox/configs/matugen "$HOME_ROOT/.config/"
        mkdir -p "$HOME_ROOT/.config/btop/themes"
        cp -r /veilbox/configs/btop/* "$HOME_ROOT/.config/btop/themes/" 2>/dev/null || true
        cp /veilbox/configs/starship/starship.toml "$HOME_ROOT/.config/starship.toml"
        mkdir -p "$HOME_ROOT/.config/veilbox" "$HOME_ROOT/.config/Code/User"
        cp -r /veilbox/configs/mcp/* "$HOME_ROOT/.config/veilbox/"
        cp -r /veilbox/configs/vscode/* "$HOME_ROOT/.config/Code/User/"
        cp -r /veilbox/configs/skills/* "$HOME_ROOT/.agents/skills/"
        cp -r /veilbox/configs/scripts/* "$HOME_ROOT/.local/bin/"
        chmod +x "$HOME_ROOT/.local/bin/"* "$HOME_ROOT/.config/waybar/scripts/"* 2>/dev/null || true
        cat /veilbox/configs/bash/veilbox.bashrc >> "$HOME_ROOT/.bashrc"
    done
    chown -R veilbox:veilbox /home/veilbox

    # Pre-install curated VS Code extensions for veilbox user
    for ext in ms-python.python rust-lang.rust-analyzer golang.go esbenp.prettier-vscode dbaeumer.vscode-eslint Continue.continue; do
        su - veilbox -c "code --install-extension $ext --force" || true
    done
fi

# Auto-login tty1 into Niri
mkdir -p /etc/systemd/system/getty@tty1.service.d
cat << 'EOF' > /etc/systemd/system/getty@tty1.service.d/autologin.conf
[Service]
ExecStart=
ExecStart=-/sbin/agetty --autologin veilbox --noclear %I $TERM
Type=idle
EOF

cat << 'EOF' >> /home/veilbox/.bash_profile
if [ -z "$WAYLAND_DISPLAY" ] && [ "$XDG_VTNR" -eq 1 ]; then
    exec niri
fi
EOF
chown veilbox:veilbox /home/veilbox/.bash_profile

%end
