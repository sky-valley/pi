#!/usr/bin/env bash
# Install the bundled fonts and librsvg. Safe to re-run. Linux (cloud) and macOS.
set -euo pipefail
kit="$(cd "$(dirname "$0")" && pwd)"
if [ "$(uname)" = Darwin ]; then dest="$HOME/Library/Fonts"; else dest="${XDG_DATA_HOME:-$HOME/.local/share}/fonts/pi-posters"; fi
mkdir -p "$dest"
if ! command -v rsvg-convert >/dev/null || ! command -v fc-cache >/dev/null; then
  if [ "$(uname)" = Darwin ]; then brew install librsvg fontconfig
  else
    sudo=""; [ "$(id -u)" = 0 ] || sudo=sudo
    $sudo apt-get update -qq || true
    $sudo apt-get install -y -qq librsvg2-bin fontconfig
  fi
fi
cp "$kit"/fonts/*.ttf "$dest"/
fc-cache -f "$dest"
installed="$(fc-list)"  # not piped into grep -q: with pipefail its early exit looks like a failure
for family in "Zen Maru Gothic" "Zen Kaku Gothic New" "DejaVu Sans Mono"; do
  grep -qF "$family" <<<"$installed" || { echo "font missing: $family" >&2; exit 1; }
done
rsvg-convert --version
echo "poster kit ready"
