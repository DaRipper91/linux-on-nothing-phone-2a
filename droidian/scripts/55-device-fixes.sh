#!/usr/bin/env bash
# 55-device-fixes.sh — copy the 2a fixes to a phone already running Droidian (over USB SSH).
# Sends common/sparse, droidian/device, the kernel modules from the linux-image .deb, the Wi-Fi
# drivers and the Mali modules (from 32-build-mali.sh, else the prebuilt ones). sudo on the phone asks for its password.
# SSH uses PHONE_KEY, or the installer's key in the workshop if there is one.
# Default dry-run. DRY_RUN=0 to act.
source "$(dirname "$0")/lib.sh"
banner_dry_run
need ssh tar ar
PHONE="${PHONE:-droidian@10.15.19.82}"
key="${PHONE_KEY:-$WORK_ROOT/installer_key}"
ssh_opts=()
if [[ -f "$key" ]]; then ssh_opts=(-i "$key")
elif [[ -n "${PHONE_KEY:-}" ]]; then die "PHONE_KEY not found: $PHONE_KEY"
fi

if [[ "$DRY_RUN" != "0" ]]; then
  printf '[dry ] would send device/, common/sparse, the kernel, GPU and Wi-Fi modules to %s\n' "$PHONE"
  exit 0
fi

stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT
"$STARTER_ROOT/scripts/stage-fixes.sh" "$stage"

confirm "Install kernel modules and device fixes on $PHONE?"
tar -C "$stage" -cf - . | ssh ${ssh_opts[@]+"${ssh_opts[@]}"} "$PHONE" 'rm -rf ~/pacman-fixes && mkdir ~/pacman-fixes && tar -C ~/pacman-fixes -xf -'
ssh ${ssh_opts[@]+"${ssh_opts[@]}"} -t "$PHONE" 'sudo sh ~/pacman-fixes/install.sh'
