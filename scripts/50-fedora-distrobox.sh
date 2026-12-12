#!/usr/bin/env bash
# 50-fedora-distrobox.sh — Fedora on top of Droidian. Runs ON THE PHONE as the
# droidian user (ssh droidian@<phone-ip>, default password 1234 — change it).
#
# Self-contained on purpose: copy just this file to the phone.
#   scp scripts/50-fedora-distrobox.sh droidian@<phone-ip>:~
#   ssh droidian@<phone-ip> 'bash ~/50-fedora-distrobox.sh'            # dry run
#   ssh -t droidian@<phone-ip> 'DRY_RUN=0 bash ~/50-fedora-distrobox.sh'
#
# What you get: a Fedora userspace with dnf, sharing your home folder and the
# Phosh Wayland session. Fedora GUI apps render in software (no hybris GL inside
# the container) — fine for tools and light apps, slow for heavy graphics.
set -euo pipefail

DRY_RUN="${DRY_RUN:-1}"
FEDORA_IMAGE="${FEDORA_IMAGE:-quay.io/fedora/fedora:latest}"
FEDORA_BOX_NAME="${FEDORA_BOX_NAME:-fedora}"
# Apps to install and pin to the Phosh app grid. Edit freely.
EXPORT_APPS="${EXPORT_APPS:-}"           # e.g. "gnome-text-editor"
EXTRA_PACKAGES="${EXTRA_PACKAGES:-fish git htop}"

run() { if [[ "$DRY_RUN" == "0" ]]; then echo "[run ] $*"; "$@"; else echo "[dry ] $*"; fi; }
[[ "$DRY_RUN" == "0" ]] || echo "[warn] DRY RUN — re-run with DRY_RUN=0 to act."

[[ "$(id -u)" != "0" ]] || { echo "[fail] run as the droidian user, not root"; exit 1; }

# 1. Kernel features the container needs (from container.config + pacman.config)
missing=()
[[ -e /proc/self/ns/user ]] || missing+=("user namespaces")
grep -qw overlay /proc/filesystems || missing+=("overlayfs")
if ((${#missing[@]})); then
  echo "[fail] kernel lacks: ${missing[*]} — fix the kernel fragments (task K2) first"; exit 1
fi
echo "[ ok ] user namespaces and overlayfs present"
if [[ -e /sys/fs/cgroup/cgroup.controllers ]]; then
  echo "[ ok ] cgroup v2"
else
  echo "[warn] no cgroup v2 hierarchy — podman falls back to cgroupfs/v1; resource limits may not work"
fi

# 2. Packages from Droidian's (Debian) repos
run sudo apt-get update
run sudo apt-get install -y podman distrobox uidmap slirp4netns fuse-overlayfs

# 3. Subordinate IDs for rootless podman
if ! grep -q "^$USER:" /etc/subuid 2>/dev/null; then
  run sudo usermod --add-subuids 100000-165535 --add-subgids 100000-165535 "$USER"
fi

# 4. Create and update the Fedora box
if [[ "$DRY_RUN" == "0" ]] && distrobox list 2>/dev/null | grep -qw "$FEDORA_BOX_NAME"; then
  echo "[ ok ] box '$FEDORA_BOX_NAME' already exists"
else
  run distrobox create --yes --name "$FEDORA_BOX_NAME" --image "$FEDORA_IMAGE"
fi
run distrobox enter "$FEDORA_BOX_NAME" -- sudo dnf -y upgrade --refresh
# shellcheck disable=SC2086
[[ -z "$EXTRA_PACKAGES" ]] || run distrobox enter "$FEDORA_BOX_NAME" -- sudo dnf -y install $EXTRA_PACKAGES

# 5. Export chosen apps so they show up in Phosh
for app in $EXPORT_APPS; do
  run distrobox enter "$FEDORA_BOX_NAME" -- sudo dnf -y install "$app"
  run distrobox enter "$FEDORA_BOX_NAME" -- distrobox-export --app "$app"
done

echo "[ ok ] done. Enter Fedora with:  distrobox enter $FEDORA_BOX_NAME"
