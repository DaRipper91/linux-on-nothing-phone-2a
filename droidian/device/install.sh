#!/bin/sh
# Runs ON THE PHONE as root, from the folder 55-device-fixes.sh copied over.
set -e
here=$(cd "$(dirname "$0")" && pwd)
V=$(uname -r)
if [ -d "$here/modules/$V" ]; then mkdir -p /usr/lib/modules && cp -r "$here/modules/$V" /usr/lib/modules/; fi
if [ -d "$here/mali" ]; then mkdir -p "/usr/lib/modules/$V/extra" && cp "$here"/mali/*.ko "/usr/lib/modules/$V/extra/"; fi
(cd "$here/sparse" && tar -cf - .) | tar -C / --no-same-owner --no-overwrite-dir -xf -
chmod 755 /usr/local/sbin/pacman-modules.sh
sed 's/\.ko$//' /android/vendor_dlkm/lib/modules/modules.load > /etc/pacman-modules.list
depmod "$V"
systemctl daemon-reload
chmod 755 /usr/local/sbin/pacman-wifi.sh
systemctl enable android-odm.mount pacman-modules.service pacman-wifi.service
sync
echo "installed for kernel $V; reboot the phone"
