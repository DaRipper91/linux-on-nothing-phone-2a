#!/usr/bin/env bash
# fetch-android-rootfs.sh <dir> — put the Android layer files in <dir>:
#   android-rootfs.img (Android 13, Halium 13), udev/65-android.rules, udev/99-android.rules
#   and droid-vendor-overlay/ (common/sparse adds to the overlay).
# Sailfish and FuriOS use them, so they need no parked Droidian install. All of it comes out of
# the official Droidian release; the zip and the image are checked against android-rootfs.sha256.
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
need_mb=${NEED_MB:-5000}
free_mb=$(df -Pm "$out" | awk 'NR==2 {print $4}')
((free_mb >= need_mb)) || die "$out has ${free_mb} MB free; about ${need_mb} MB is needed (/tmp is often too small)"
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
mkdir "$work/udev"
for rule in 65-android.rules 99-android.rules; do
  debugfs -R "dump /usr/lib/udev/rules.d/$rule $work/udev/$rule" "$work/rootfs.img" >/dev/null 2>&1
  [[ -s "$work/udev/$rule" ]] || die "$rule is not in the root filesystem"
done
# rdump keeps the folder name; its complaints about changing owner are expected without root.
debugfs -R "rdump /usr/lib/droid-vendor-overlay $work" "$work/rootfs.img" >/dev/null 2>&1
[[ -d "$work/droid-vendor-overlay" ]] || die "droid-vendor-overlay is not in the root filesystem"

rm -rf "$out/udev" "$out/droid-vendor-overlay"
mv "$work/udev" "$work/droid-vendor-overlay" "$out/"
mv "$work/android-rootfs.img" "$out/android-rootfs.img"
printf '[ ok ] %s/android-rootfs.img  sha256 %s\n' "$out" "$got"
