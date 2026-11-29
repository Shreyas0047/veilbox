# Veilbox Linux — Fedora DevOps Live ISO Kickstart
# Target: Fedora 41/42 amd64 with Niri Wayland Compositor + DevOps Toolchain

lang en_US.UTF-8
keyboard us
timezone UTC --utc

# Network configuration
network --bootproto=dhcp --device=link --activate

# Security & Firewall
firewall --enabled --service=ssh
selinux --enforcing

# Root password and live user
rootpw --plaintext veiladmin
user --name=veilbox --groups=wheel --plaintext --password=veilbox

# Storage & Partitioning
zerombr
clearpart --all --initlabel
autopart --type=plain --fstype=ext4

# Enable systemd services
services --enabled=NetworkManager,sshd,systemd-resolved

# Package Selection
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

# Wayland & Desktop
niri
waybar
foot
fuzzel
mako
pipewire
wireplumber
xorg-x11-server-Xwayland
mesa-dri-drivers
mesa-vulkan-drivers
wl-clipboard
grim
slurp

# DevOps Core Toolchain
podman
podman-docker
buildah
skopeo
kubernetes-client
helm
ansible
opentofu
btop
jq
yq
ripgrep
fzf
git
neovim

# Fonts
google-noto-sans-fonts
google-noto-color-emoji-fonts
jetbrains-mono-fonts

%end

# Post Installation Scripts
%post --erroronfail

# Setup passwordless sudo for live session
echo "veilbox ALL=(ALL) NOPASSWD: ALL" >> /etc/sudoers.d/veilbox
chmod 0440 /etc/sudoers.d/veilbox

# Create config directories
mkdir -p /etc/xdg/niri
mkdir -p /etc/xdg/foot
mkdir -p /etc/xdg/waybar
mkdir -p /etc/skel/.config/nvim
mkdir -p /usr/share/veilbox

# Setup default user config skeletons
mkdir -p /home/veilbox/.config/niri
mkdir -p /home/veilbox/.config/foot
mkdir -p /home/veilbox/.config/waybar
mkdir -p /home/veilbox/.config/nvim

# Set autologin for tty1 to launch Niri directly
mkdir -p /etc/systemd/system/getty@tty1.service.d
cat << 'EOF' > /etc/systemd/system/getty@tty1.service.d/autologin.conf
[Service]
ExecStart=
ExecStart=-/sbin/agetty --autologin veilbox --noclear %I $TERM
Type=idle
EOF

# Setup user autostart into niri from bash_profile if on tty1
cat << 'EOF' >> /home/veilbox/.bash_profile
if [ -z "$WAYLAND_DISPLAY" ] && [ "$XDG_VTNR" -eq 1 ]; then
    exec niri
fi
EOF
chown veilbox:veilbox /home/veilbox/.bash_profile

# Enable podman socket for docker compatibility
systemctl enable podman.socket

%end
