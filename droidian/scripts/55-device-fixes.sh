#!/usr/bin/env bash
# 55-device-fixes.sh — copy the 2a fixes to a phone already running Droidian (over USB SSH).
# Sends common/sparse, droidian/device, the kernel modules from the linux-image .deb and the Mali
# modules from 32-build-mali.sh. sudo on the phone asks for its password.
# Default dry-run. DRY_RUN=0 to act.
source "$(dirname "$0")/lib.sh"
banner_dry_run
need ssh tar ar
PHONE="${PHONE:-droidian@10.15.19.82}"

shopt -s nullglob
image=("$PACKAGES_DIR"/linux-image-[0-9]*.deb)
mali=("$WORK_ROOT"/mali/*.ko)
if [[ "$DRY_RUN" != "0" ]]; then
  printf '[dry ] would send device/, common/sparse, %s and %d Mali modules to %s\n' "${image[-1]:-<no linux-image deb>}" "${#mali[@]}" "$PHONE"
  exit 0
fi
((${#image[@]})) || die "no linux-image deb in $PACKAGES_DIR"
((${#mali[@]})) || die "no Mali modules — run 32-build-mali.sh"

stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT
cp -a "$STARTER_ROOT/device/." "$stage/"
cp -a "$COMMON_ROOT/sparse" "$COMMON_ROOT/wifi-up.sh" "$stage/"
mkdir -p "$stage/mali" "$stage/x" "$stage/modules"
cp "${mali[@]}" "$stage/mali/"
(cd "$stage/x" && ar x "${image[-1]}" && tar -xf data.tar.*)
cp -a "$stage"/x/lib/modules/. "$stage/modules/"
rm -rf "$stage/x"

confirm "Install kernel modules and device fixes on $PHONE?"
tar -C "$stage" -cf - . | ssh "$PHONE" 'rm -rf ~/pacman-fixes && mkdir ~/pacman-fixes && tar -C ~/pacman-fixes -xf -'
ssh -t "$PHONE" 'sudo sh ~/pacman-fixes/install.sh'
