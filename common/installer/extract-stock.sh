#!/usr/bin/env bash
# Unpack the stock 2.6 archives into $WORK_ROOT/stock/U2.6 and check every image against the
# checksums pinned here. Writes only on the computer, so it acts even during a dry run.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
work=${WORK_ROOT:?set WORK_ROOT}
src="$work/downloads/stock-U2.6"
out="$work/stock/U2.6"
sums="$here/stock-U2.6.sha256"

check() { (cd "$out" && sha256sum --status -c "$sums") 2>/dev/null; }
if check; then
  cp "$sums" "$out/SHA256SUMS"
  echo "stock images already unpacked and verified"
  exit 0
fi
command -v 7z >/dev/null || { echo "7z is missing (install p7zip)"; exit 1; }
boot=("$src"/*-image-boot.7z)
logical=("$src"/*-image-logical.7z.001)
[[ -f ${boot[0]} && -f ${logical[0]} ]] || { echo "stock archives not found in $src"; exit 1; }
mkdir -p "$out"
for archive in "${boot[0]}" "${logical[0]}"; do
  echo "unpacking $(basename "$archive")"
  # One thread: several need more memory than a small laptop may have free.
  7z x -y -mmt=1 -bso0 -bsp0 -o"$out" "$archive"
done
check || { echo "the unpacked images do not match the pinned checksums"; exit 1; }
cp "$sums" "$out/SHA256SUMS"
echo "stock images unpacked and verified"
