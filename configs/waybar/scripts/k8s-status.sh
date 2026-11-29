#!/usr/bin/env bash
# Veilbox Waybar Helper: Kubernetes Context & Namespace Detector

KUBECONFIG="${KUBECONFIG:-$HOME/.kube/config}"

if [ ! -f "$KUBECONFIG" ]; then
    echo '{"text": "☸ No K8s", "tooltip": "No kubeconfig found at ~/.kube/config", "class": "disconnected"}'
    exit 0
fi

# Extract current context
CURRENT_CTX=$(grep -E "^current-context:" "$KUBECONFIG" 2>/dev/null | awk '{print $2}' | tr -d '"' | tr -d "'")

if [ -z "$CURRENT_CTX" ]; then
    echo '{"text": "☸ No Context", "tooltip": "No current-context set in kubeconfig", "class": "disconnected"}'
    exit 0
fi

# Attempt to extract namespace for this context (defaults to default)
NS=$(grep -A 5 "name: $CURRENT_CTX" "$KUBECONFIG" 2>/dev/null | grep "namespace:" | head -1 | awk '{print $2}' | tr -d '"')
NS="${NS:-default}"

# Shorten context name if too long for the status bar
SHORT_CTX="$CURRENT_CTX"
if [ ${#SHORT_CTX} -gt 18 ]; then
    SHORT_CTX="${SHORT_CTX:0:15}..."
fi

echo "{\"text\": \"☸ $SHORT_CTX ($NS)\", \"tooltip\": \"Active Cluster: $CURRENT_CTX\nNamespace: $NS\nClick to switch context\", \"class\": \"connected\"}"
