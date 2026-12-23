#!/usr/bin/env bash
# Veilbox Waybar Helper: Active Local Dev Server Ports Detector

PORTS=""
if command -v ss &>/dev/null; then
    PORTS=$(ss -tlnH 2>/dev/null | awk '{print $4}' | grep -oE ':(3000|3001|4000|4321|5000|5173|8000|8080|8888|11434)$' | sort -u | tr '\n' ' ' | sed 's/ $//')
fi

if [ -n "$PORTS" ]; then
    echo "{\"text\": \"⚡ $PORTS\", \"tooltip\": \"Active dev ports: $PORTS\", \"class\": \"active\"}"
else
    echo '{"text": "⚡ idle", "tooltip": "No dev server ports listening", "class": "idle"}'
fi
