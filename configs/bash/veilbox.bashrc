# Veilbox Vibe-Coder & AI-Native Shell Enhancements

# Veilbox CLI
alias v='veil'
alias vb='veil box'
alias vs='veil status'
alias vd='veil doctor'

# AI Coding Agents
alias cc='claude'
alias cx='codex'
alias oc='opencode'

# Containers (Podman / Docker drop-in)
alias d='podman'
alias docker='podman'
alias dps='podman ps'
alias lzd='lazydocker'

# Modern Unix & Git
alias lg='lazygit'
alias ff='fastfetch'
command -v bat &>/dev/null && alias cat='bat --paging=never'
command -v eza &>/dev/null && alias ls='eza --icons' && alias ll='eza -la --icons'

# Default Editor
export EDITOR="code --wait"
export VISUAL="code --wait"

# Isolated AI/ML Python virtualenv + user local bins
export PATH="$HOME/.local/bin:/opt/veilbox/ai-venv/bin:$PATH"

# Load user AI API keys if present
[ -f "$HOME/.config/veilbox/ai.env" ] && set -a && source "$HOME/.config/veilbox/ai.env" && set +a

# Shell enhancements
command -v starship &>/dev/null && eval "$(starship init bash)"
command -v zoxide &>/dev/null && eval "$(zoxide init bash)"
command -v direnv &>/dev/null && eval "$(direnv hook bash)"
command -v atuin &>/dev/null && eval "$(atuin init bash)"
command -v mise &>/dev/null && eval "$(mise activate bash)"
