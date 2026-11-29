#!/usr/bin/env bash
# Veilbox Waybar Helper: Active Podman/Docker Container Detector

RUNNING=0

if command -v podman &>/dev/null; then
    RUNNING=$(podman ps -q 2>/dev/null | wc -l || echo "0")
elif command -v docker &>/dev/null; then
    RUNNING=$(docker ps -q 2>/dev/null | wc -l || echo "0")
fi

RUNNING=$(echo "$RUNNING" | tr -d ' ')

if [ "$RUNNING" -gt 0 ]; then
    echo "{\"text\": \"📦 $RUNNING running\", \"tooltip\": \"$RUNNING containers running\nClick to inspect\", \"class\": \"active\"}"
else
    echo '{"text": "📦 0", "tooltip": "0 containers running\nPodman is ready", "class": "idle"}'
fi
