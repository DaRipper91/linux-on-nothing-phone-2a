#!/usr/bin/env bash
set -euo pipefail
export PYTHONDONTWRITEBYTECODE=1
REPO_ROOT="$(cd "$(dirname "$0")/../../.." && pwd)"
cd "$REPO_ROOT/docs/assets"
mkdir -p src

# Fail before touching outputs if the evidence renderer dependencies are absent.
python3 -c 'import cairosvg; from PIL import Image'
python3 src/svg_portability.py

# Source SVGs live in src/. Copy distributables into docs/assets/.
for svg in \
  banner.svg \
  divider.svg \
  stack.svg \
  slots.svg \
  gates.svg \
  pipeline.svg \
  recovery-matrix.svg \
  agent-lanes.svg \
  config-merge.svg \
  hardware-blueprint.svg \
  social-preview.svg
do
  cp -f "src/$svg" "$svg"
done

# Branded Signal Amber section header strips (docs/assets/sec-*.svg)
if command -v python3 >/dev/null 2>&1; then
  python3 src/make_section_headers.py
else
  echo "python3 not found; keeping existing sec-*.svg headers" >&2
fi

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

# Dated evidence GIFs and static SVG companions; these do not execute device commands.
if command -v python3 >/dev/null 2>&1; then
  python3 src/make_mascot_gif.py
  python3 src/make_fedora_gif.py
  python3 -c 'from sys import path; path.insert(0, "src"); from make_evidence_gifs import write_animation; write_animation("demo-dry-run")'
else
  echo "python3 not found; keeping existing mascot-transform.gif and fedora-stack.gif" >&2
fi

# Optional separate terminal recording. Kept apart from the evidence-summary GIF.
# Run explicitly with RECORD_VHS=1 bash docs/assets/src/build.sh to re-record.
if [[ "${RECORD_VHS:-0}" == "1" ]] && command -v vhs >/dev/null 2>&1; then
  (cd "$REPO_ROOT" && vhs docs/assets/src/demo-dry-run.tape)
fi

echo "assets built"
