#!/usr/bin/env bash
# Veilbox Power Menu via rofi

CHOICE=$(printf "Lock\nLogout\nSuspend\nReboot\nShutdown" | rofi -dmenu -p "Power:")

case "$CHOICE" in
    Lock)     loginctl lock-session ;;
    Logout)   niri msg action quit ;;
    Suspend)  systemctl suspend ;;
    Reboot)   systemctl reboot ;;
    Shutdown) systemctl poweroff ;;
esac
