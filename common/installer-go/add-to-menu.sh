#!/bin/sh
# Add the Go installers (Desktop GUI + Bubble Tea TUI) to this user's app menu
# alongside the Python installer without colliding with n2a-installer.desktop.
# Remove with:  sh add-to-menu.sh remove
set -eu
here=$(cd "$(dirname "$0")" && pwd)
data=${XDG_DATA_HOME:-$HOME/.local/share}
gui_entry=$data/applications/n2a-installer-go.desktop
tui_entry=$data/applications/n2a-installer-go-tui.desktop
icon_dir=$data/icons/hicolor
icon=$icon_dir/scalable/apps/n2a-installer-go.svg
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
  rm -f "$gui_entry" "$tui_entry" "$icon"
  for s in $png_sizes; do
    rm -f "$icon_dir/${s}x${s}/apps/n2a-installer-go.png"
  done
  refresh
  echo "removed from the app menu: Phone (2a) Linux Installer (Go)"
  exit 0
fi

mkdir -p "$(dirname "$gui_entry")" "$(dirname "$icon")"
cp "$here/icon.svg" "$icon"
if command -v rsvg-convert >/dev/null 2>&1; then
  for s in $png_sizes; do
    mkdir -p "$icon_dir/${s}x${s}/apps"
    rsvg-convert -w "$s" -h "$s" "$here/icon.svg" -o "$icon_dir/${s}x${s}/apps/n2a-installer-go.png"
  done
fi

cat > "$gui_entry" <<DESKTOP
[Desktop Entry]
Type=Application
Name=Phone (2a) Linux Installer (Go)
Comment=Install Linux on the Nothing Phone (2a) — Go Wails Desktop GUI
Exec=sh "$here/start-gui.sh"
Icon=n2a-installer-go
Terminal=false
Categories=System;
Keywords=phone;flash;linux;droidian;go;wails;gui;
DESKTOP

cat > "$tui_entry" <<DESKTOP
[Desktop Entry]
Type=Application
Name=Phone (2a) Linux Installer (Go TUI)
Comment=Install Linux on the Nothing Phone (2a) — Go Bubble Tea TUI
Exec=sh "$here/start.sh"
Icon=n2a-installer-go
Terminal=true
Categories=System;
Keywords=phone;flash;linux;droidian;go;bubbletea;tui;
DESKTOP

refresh
echo "added to the app menu: Phone (2a) Linux Installer (Go) & (Go TUI)"
