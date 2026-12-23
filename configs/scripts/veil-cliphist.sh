#!/usr/bin/env bash
# Veilbox Clipboard History Picker via cliphist + rofi

if ! command -v cliphist &>/dev/null || ! command -v rofi &>/dev/null; then
    exit 1
fi

cliphist list | rofi -dmenu -p "Clipboard:" | cliphist decode | wl-copy
