# Veilbox DevOps Shell Enhancements

# Aliases: Veilbox
alias v='veil'
alias vs='veil status'
alias vi='veil install'
alias ve='veil environment list'

# Aliases: Kubernetes
alias k='kubectl'
alias kgp='kubectl get pods'
alias kgs='kubectl get services'
alias kgd='kubectl get deployments'
alias kga='kubectl get all'
alias kl='kubectl logs'
alias klf='kubectl logs -f'
alias kdp='kubectl describe pod'
alias kctx='kubectx'
alias kns='kubens'

# Aliases: Containers (Podman / Docker)
alias p='podman'
alias d='podman'
alias docker='podman'
alias dps='podman ps'
alias di='podman images'
alias dlogs='podman logs'

# Aliases: Infrastructure as Code
alias tf='tofu'
alias tfp='tofu plan'
alias tfa='tofu apply'
alias tfd='tofu destroy'
alias ansible-dry='ansible-playbook --check'

# Aliases: Utilities
alias top='btop'
alias lg='lazygit'

# Default editor
export EDITOR="nvim"
export VISUAL="nvim"

# Kubernetes KUBECONFIG default search
export KUBECONFIG="$HOME/.kube/config"
