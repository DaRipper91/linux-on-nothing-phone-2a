#!/bin/sh
# Build (if needed) and launch the Go Bubble Tea installer.
# Keeps the terminal open if it stops with an error so the message can be read.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
bin="$here/n2a-installer"

need_build=0
if [ ! -x "$bin" ]; then
  need_build=1
elif [ -n "$(find "$here/cmd" "$here/internal" "$here/go.mod" -type f -newer "$bin" 2>/dev/null)" ]; then
  need_build=1
fi

if [ "$need_build" -eq 1 ]; then
  echo "Building Go installer (n2a-installer)..."
  (cd "$here" && go build -o "$bin" ./cmd/n2a-installer) || {
    echo
    echo "Building n2a-installer failed. Press Enter to close."
    read -r _
    exit 1
  }
fi

"$bin" "$@" || {
  echo
  echo "The Go installer stopped with an error. Press Enter to close."
  read -r _
}
