#!/bin/sh
# Run on the phone as root: sudo sh fit-screen.sh
# Fit Lomiri's top bar to the Nothing Phone (2a): centred camera ends ~92px down, 132px corners.
set -eu
mount -o remount,rw /
trap 'sync; mount -o remount,ro / || true' EXIT
cd /usr/share/lomiri
for f in Shell.qml Panel/Panel.qml Panel/PanelMenu.qml; do [ -f $f.orig ] || cp -p $f $f.orig; cp -p $f.orig $f; done
# taller top bar: 3 grid units (69px) -> 4.5 (104px), clear of the camera
sed -i 's/minimizedPanelHeight: units\.gu(3)$/minimizedPanelHeight: units.gu(4.5)/' Shell.qml
# keep the title on the left out of the rounded corner
sed -i '/id: panelTitleHolder/,/height: root.minimizedPanelHeight/ s/leftMargin: units\.gu(1)$/leftMargin: units.gu(2.5)/' Panel/Panel.qml
# keep the icons on the right out of the rounded corner (closed bar only)
sed -i '/objectName: "indicatorsBar"/,/right: parent.right/ s/^\( *\)right: parent\.right$/&\n\1rightMargin: (!bar.expanded \&\& root.alignment == Qt.AlignRight) ? units.gu(1.5) : 0/' Panel/PanelMenu.qml
for f in Shell.qml Panel/Panel.qml Panel/PanelMenu.qml; do echo "== $f"; diff $f.orig $f && echo "NOT CHANGED" || true; done
