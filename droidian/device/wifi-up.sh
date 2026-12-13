#!/bin/sh
# Bring up Wi-Fi and Bluetooth on a running Droidian phone. Run as root on the phone.
# These commands worked when typed by hand (2026-12-13); this script itself is untested,
# At boot, pacman-wifi.service (in sparse/) loads them.
# Usage: sh wifi-up.sh /path/to/folder-with-the-ko-files
set -e
src=${1:?usage: wifi-up.sh <folder with .ko files>}
V=$(uname -r)
mods="conninfra connfem wmt_chrdev_wifi_connac2 wlan_drv_gen4m_6886 bt_drv_6886"
mkdir -p /usr/lib/modules/$V/extra
for m in $mods; do cp "$src/$m.ko" /usr/lib/modules/$V/extra/; done
for m in $mods; do echo "blacklist $m"; done > /etc/modprobe.d/pacman-wifi.conf
depmod "$V"; sync
for m in $mods; do modprobe "$m"; sleep 2; done
sleep 15   # calibration runs once both radios have registered
echo 1 > /dev/wmtWifi
nmcli radio wifi on
