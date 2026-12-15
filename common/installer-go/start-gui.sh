#!/bin/sh
# Build (if needed) and launch the Go Wails native desktop GUI.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
bin="$here/n2a-installer-gui"

need_build=0
if [ ! -x "$bin" ]; then
  need_build=1
elif [ -n "$(find "$here/cmd/n2a-installer-gui" "$here/internal" "$here/go.mod" -type f -newer "$bin" 2>/dev/null)" ]; then
  need_build=1
fi

if [ "$need_build" -eq 1 ]; then
  tags="desktop,production"
  if command -v pkg-config >/dev/null 2>&1 && pkg-config --exists webkit2gtk-4.1; then
    tags="$tags,webkit2_41"
  fi
  (cd "$here" && go build -tags "$tags" -o "$bin" ./cmd/n2a-installer-gui)
fi

exec "$bin" "$@"
