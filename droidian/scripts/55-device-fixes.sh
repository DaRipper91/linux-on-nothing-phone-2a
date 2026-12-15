#!/usr/bin/env bash
# 55-device-fixes.sh — copy the 2a fixes to a phone already running Droidian (over USB SSH).
# Sends common/sparse, droidian/device, the kernel modules from the linux-image .deb, the Wi-Fi
# drivers and the Mali modules (from 32-build-mali.sh, else the prebuilt ones). sudo on the phone asks for its password.
# Default dry-run. DRY_RUN=0 to act.
source "$(dirname "$0")/lib.sh"
banner_dry_run
need ssh tar ar
PHONE="${PHONE:-droidian@10.15.19.82}"

if [[ "$DRY_RUN" != "0" ]]; then
  printf '[dry ] would send device/, common/sparse, the kernel, GPU and Wi-Fi modules to %s\n' "$PHONE"
  exit 0
fi

stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT
"$STARTER_ROOT/scripts/stage-fixes.sh" "$stage"

confirm "Install kernel modules and device fixes on $PHONE?"
tar -C "$stage" -cf - . | ssh "$PHONE" 'rm -rf ~/pacman-fixes && mkdir ~/pacman-fixes && tar -C ~/pacman-fixes -xf -'
ssh -t "$PHONE" 'sudo sh ~/pacman-fixes/install.sh'
