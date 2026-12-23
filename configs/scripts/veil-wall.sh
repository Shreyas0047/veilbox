#!/usr/bin/env bash
# Veilbox Dynamic Wallpaper & Material Theme Switcher

WALLPAPER_DIR="${HOME}/Pictures/Wallpapers"
FALLBACK_DIR="/usr/share/veilbox/wallpapers"
STATE_FILE="${HOME}/.config/veilbox/current-wallpaper"

mkdir -p "$(dirname "$STATE_FILE")" "$WALLPAPER_DIR"

if [ "${1:-}" = "--init" ] && [ -f "$STATE_FILE" ] && [ -f "$(cat "$STATE_FILE")" ]; then
    WALLPAPER="$(cat "$STATE_FILE")"
else
    SEARCH_DIR="$WALLPAPER_DIR"
    if [ -z "$(find "$WALLPAPER_DIR" -maxdepth 1 -type f 2>/dev/null)" ] && [ -d "$FALLBACK_DIR" ]; then
        SEARCH_DIR="$FALLBACK_DIR"
    fi
    WALLPAPER=$(find "$SEARCH_DIR" -type f \( -iname '*.jpg' -o -iname '*.jpeg' -o -iname '*.png' -o -iname '*.webp' -o -iname '*.svg' \) | shuf -n 1)
fi

if [ -z "$WALLPAPER" ]; then
    exit 0
fi

echo "$WALLPAPER" > "$STATE_FILE"

if command -v swww &>/dev/null; then
    swww img "$WALLPAPER" --transition-type center --transition-fps 60 &
elif command -v swaybg &>/dev/null; then
    pkill swaybg 2>/dev/null || true
    swaybg -i "$WALLPAPER" -m fill &
fi

if command -v matugen &>/dev/null && [[ "$WALLPAPER" != *.svg ]]; then
    matugen image "$WALLPAPER" --source-color-index 0 -t scheme-tonal-spot 2>/dev/null || true
    dunstctl reload 2>/dev/null || true
    pkill -SIGUSR1 kitty 2>/dev/null || true
    pkill -SIGUSR2 waybar 2>/dev/null || true
fi

if [ "${1:-}" != "--init" ] && command -v dunstify &>/dev/null; then
    dunstify -a "veilbox" "Theme Updated" "$(basename "$WALLPAPER")"
fi
