#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
mkdir -p src

# Source SVGs live in src/. Copy distributables into docs/assets/.
cp -f src/banner.svg banner.svg
cp -f src/divider.svg divider.svg
cp -f src/stack.svg stack.svg
cp -f src/slots.svg slots.svg
cp -f src/gates.svg gates.svg
cp -f src/social-preview.svg social-preview.svg

# Social preview PNG (1280x640). social-preview.svg uses concrete hex colors so
# every SVG rasterizer produces identical output.
if command -v resvg >/dev/null 2>&1; then
  resvg -w 1280 -h 640 social-preview.svg social-preview.png
elif command -v rsvg-convert >/dev/null 2>&1; then
  rsvg-convert -w 1280 -h 640 social-preview.svg -o social-preview.png
elif command -v magick >/dev/null 2>&1; then
  magick -background none social-preview.svg -resize 1280x640 social-preview.png
else
  echo "no svg renderer found (need resvg, rsvg-convert, or magick)" >&2
  exit 1
fi

# Mascot transform GIF (antialiased vector SVG frames -> ffmpeg/Pillow)
if command -v python3 >/dev/null 2>&1; then
  python3 src/make_mascot_gif.py
else
  echo "python3 not found; keeping existing mascot-transform.gif" >&2
fi

# Optional terminal demo (safe dry-run capture). Requires vhs + the repo scripts.
# Produces docs/assets/demo-dry-run.gif when you record it later:
#   cd docs/assets && vhs src/demo-dry-run.tape
echo "assets built"
