#!/bin/sh
set -eu

# Select the display before Electron initializes Ozone, including after updates.
# Flatpak and Wayland-only sessions keep their existing defaults.
if [ -n "${APPIMAGE:-}" ] && [ -z "${FLATPAK_ID:-}" ] && [ -n "${DISPLAY:-}" ] &&
   { [ "${XDG_SESSION_TYPE:-}" = wayland ] || [ -n "${WAYLAND_DISPLAY:-}" ]; }; then
  bazaar_explicit_display=0
  for bazaar_argument in "$@"; do
    case "$bazaar_argument" in
      --) break ;;
      --ozone-platform|--ozone-platform=*) bazaar_explicit_display=1; break ;;
    esac
  done
  if [ "$bazaar_explicit_display" = 0 ]; then
    set -- --ozone-platform=x11 "$@"
  fi
fi

bazaar_directory=$(dirname -- "$(readlink -f -- "$0")")
exec "$bazaar_directory/private-store.bin" "$@"
