#!/usr/bin/env bash
# Veilbox Waybar Helper: Local Ollama LLM Service Status

if pgrep -x "ollama" >/dev/null 2>&1 || (command -v ss &>/dev/null && ss -tlnH 2>/dev/null | grep -q ':11434'); then
    echo '{"text": "󰚩 ollama", "tooltip": "Ollama local LLM server is running (:11434)", "class": "online"}'
else
    echo '{"text": "󰚩 offline", "tooltip": "Ollama is not running (run: systemctl start ollama)", "class": "offline"}'
fi
