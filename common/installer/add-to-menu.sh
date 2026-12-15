#!/bin/sh
# Add the installer to this user's app menu. It runs from this folder, so keep the folder.
# Remove with:  sh add-to-menu.sh remove
set -eu
here=$(cd "$(dirname "$0")" && pwd)
data=${XDG_DATA_HOME:-$HOME/.local/share}
entry=$data/applications/n2a-installer.desktop
icon_dir=$data/icons/hicolor
icon=$icon_dir/scalable/apps/n2a-installer.svg
png_sizes="32 48 64 128 256"

refresh() {
  if command -v gtk-update-icon-cache >/dev/null 2>&1; then
    gtk-update-icon-cache -f -t "$icon_dir" >/dev/null 2>&1 || :
  fi
  if command -v update-desktop-database >/dev/null 2>&1; then
    update-desktop-database "$data/applications" >/dev/null 2>&1 || :
  fi
  if command -v kbuildsycoca6 >/dev/null 2>&1; then
    kbuildsycoca6 --noincremental >/dev/null 2>&1 || :
  fi
  if command -v dbus-send >/dev/null 2>&1; then
    dbus-send --type=signal /KIconLoader org.kde.KIconLoader.iconChanged int32:0 >/dev/null 2>&1 || :
  fi
}

if [ "${1:-}" = remove ]; then
  rm -f "$entry" "$icon"
  for s in $png_sizes; do
    rm -f "$icon_dir/${s}x${s}/apps/n2a-installer.png"
  done
  refresh
  echo "removed from the app menu"
  exit 0
fi

mkdir -p "$(dirname "$entry")" "$(dirname "$icon")"
cp "$here/icon.svg" "$icon"
if command -v rsvg-convert >/dev/null 2>&1; then
  for s in $png_sizes; do
    mkdir -p "$icon_dir/${s}x${s}/apps"
    rsvg-convert -w "$s" -h "$s" "$here/icon.svg" -o "$icon_dir/${s}x${s}/apps/n2a-installer.png"
  done
fi
# Keep the window open if the installer stops with an error, so it can be read.
cat > "$entry" <<DESKTOP
[Desktop Entry]
Type=Application
Name=Phone (2a) Linux Installer
Comment=Install Linux on the Nothing Phone (2a)
Exec=sh "$here/start.sh"
Icon=n2a-installer
Terminal=true
Categories=System;
Keywords=phone;flash;linux;droidian;
DESKTOP
refresh
echo "added to the app menu: Phone (2a) Linux Installer"
