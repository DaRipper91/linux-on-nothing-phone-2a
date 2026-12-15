#!/bin/sh
# Build release binaries for the Go Bubble Tea TUI (arm64 + amd64) and native Wails GUI
# into WORK_ROOT/build/go-release/ with SHA256SUMS.
# Remember: scan any release binaries on VirusTotal before linking on Nothing Community.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
repo=$(cd "$here/../.." && pwd)
work_root=${WORK_ROOT:-$(cd "$repo/.." && pwd)/workshop}
out="$work_root/build/go-release"
mkdir -p "$out"

cd "$here"

echo "Building TUI: linux/arm64..."
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" \
  -o "$out/n2a-installer-linux-arm64" ./cmd/n2a-installer

echo "Building TUI: linux/amd64..."
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" \
  -o "$out/n2a-installer-linux-amd64" ./cmd/n2a-installer

built_files="n2a-installer-linux-arm64 n2a-installer-linux-amd64"
arch=$(go env GOARCH)
tags="desktop,production"
if command -v pkg-config >/dev/null 2>&1 && pkg-config --exists webkit2gtk-4.1; then
  tags="$tags,webkit2_41"
fi
if command -v pkg-config >/dev/null 2>&1 && pkg-config --exists gtk+-3.0; then
  echo "Building native Wails GUI: linux/$arch ($tags)..."
  go build -trimpath -ldflags="-s -w" -tags "$tags" \
    -o "$out/n2a-installer-gui-linux-$arch" ./cmd/n2a-installer-gui
  built_files="$built_files n2a-installer-gui-linux-$arch"
else
  echo "Skipping Wails GUI (gtk+-3.0 dev headers not installed on this host)."
fi

# shellcheck disable=SC2086
(cd "$out" && sha256sum $built_files > SHA256SUMS)
echo
echo "Built release artifacts in $out:"
cat "$out/SHA256SUMS"
