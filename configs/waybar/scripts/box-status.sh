#!/usr/bin/env bash
# Veilbox Waybar Helper: Active `veil box` / Podman Sandbox Detector

RUNNING=0
if command -v podman &>/dev/null; then
    RUNNING=$(podman ps --filter "label=veilbox.box=true" -q 2>/dev/null | wc -l | tr -d ' ')
    if [ "$RUNNING" = "0" ]; then
        RUNNING=$(podman ps -q 2>/dev/null | wc -l | tr -d ' ')
    fi
fi

if [ "$RUNNING" -gt 0 ]; then
    echo "{\"text\": \" box:$RUNNING\", \"tooltip\": \"$RUNNING sandbox container(s) running\\nClick to open lazydocker\", \"class\": \"active\"}"
else
    echo '{"text": " box:0", "tooltip": "No sandbox containers running", "class": "idle"}'
fi
