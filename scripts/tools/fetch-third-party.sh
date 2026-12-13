#!/usr/bin/env bash
# Download the kernel config checkers the build team uses. Their authors declare no
# licence, so they are fetched from upstream at the pinned commits instead of being
# copied into this repository. Commits are in third_party/VERSIONS.
set -euo pipefail
root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
dest="${1:-$root/third_party}"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

fetch() { # name url folder files...
  local name=$1 url=$2 folder=$3; shift 3
  local commit f
  commit=$(awk -v n="$name" '$1 == n {print $2}' "$root/third_party/VERSIONS")
  [[ -n "$commit" ]] || { echo "no pinned commit for $name" >&2; exit 1; }
  git clone -q "$url" "$tmp/$folder"
  git -C "$tmp/$folder" checkout -q "$commit"
  mkdir -p "$dest/$folder"
  for f in "$@"; do cp "$tmp/$folder/$f" "$dest/$folder/"; done
}

fetch common_fragments-6.1 https://github.com/droidian-devices/common_fragments.git frag61 \
  6.1-android14.config container.config debug.config droidian.config halium.config
fetch mer-kernel-check https://github.com/mer-hybris/mer-kernel-check.git mer-kernel-check \
  Makefile mer_verify_kernel_config mer_verify_kernel_spec
echo "downloaded into $dest"
