#!/usr/bin/env bash
# fetch-android-rootfs.sh <dir> — put android-rootfs.img (Android 13, Halium 13) in <dir>.
# Sailfish, FuriOS and Arch need it and must not take it from a parked Droidian install.
# It comes out of the official Droidian release, checked against android-rootfs.sha256.
# Downloads about 1-2 GB unless ZIP points at a copy; needs about 5 GB free while working.
# Does not touch the phone and needs no root.
set -euo pipefail
here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
URL="${URL:-https://github.com/droidian-images/droidian/releases/download/droidian/101.20261023}"
die() { printf '[fail] %s\n' "$*" >&2; exit 1; }

out=${1:?usage: fetch-android-rootfs.sh <dir>}
sums="${SUMS:-$here/android-rootfs.sha256}"
zip_sum=$(awk '$2 ~ /\.zip$/ {print $1}' "$sums")
zip_name=$(awk '$2 ~ /\.zip$/ {print $2}' "$sums")
img_sum=$(awk '$2 == "android-rootfs.img" {print $1}' "$sums")
[[ -n "$zip_name" && -n "$zip_sum" ]] || die "no zip checksum in $sums"
for tool in unzip debugfs sha256sum; do command -v "$tool" >/dev/null || die "missing tool: $tool"; done

mkdir -p "$out"
work=$(mktemp -d "$out/.fetch.XXXXXX")
trap 'rm -rf "$work"' EXIT
zip="${ZIP:-$out/$zip_name}"
if [[ ! -f "$zip" ]]; then
  command -v curl >/dev/null || die "missing tool: curl"
  curl -fL --retry 3 -o "$work/download" "$URL/$zip_name"
  mv "$work/download" "$zip"
fi
echo "$zip_sum  $zip" | sha256sum -c --status - || die "checksum failed: $zip"

unzip -p "$zip" data/rootfs.img > "$work/rootfs.img"
debugfs -R "dump /var/lib/lxc/android/android-rootfs.img $work/android-rootfs.img" "$work/rootfs.img" >/dev/null 2>&1
[[ -s "$work/android-rootfs.img" ]] || die "android-rootfs.img is not in the root filesystem"
got=$(sha256sum < "$work/android-rootfs.img"); got=${got%% *}
if [[ -n "$img_sum" ]]; then
  [[ "$got" == "$img_sum" ]] || die "android-rootfs.img checksum is $got, expected $img_sum"
fi
mv "$work/android-rootfs.img" "$out/android-rootfs.img"
printf '[ ok ] %s/android-rootfs.img  sha256 %s\n' "$out" "$got"
