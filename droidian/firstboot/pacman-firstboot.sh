#!/bin/sh
# Runs once, on the phone, on the first start of a freshly built image.
# Installs the drivers and fixes, grows userdata to fill the phone, then restarts.
set -e
d=/var/lib/pacman-install
# The developer tools are packages that the restart below installs; they add the SSH server.
[ ! -f "$d/payload.tar" ] || tar --keep-directory-symlink -C / -xpf "$d/payload.tar"
# install.sh reads the stock module list, so wait for the Android partitions.
i=0
while [ ! -f /android/vendor_dlkm/lib/modules/modules.load ] && [ "$i" -lt 60 ]; do sleep 2; i=$((i + 1)); done
sh "$d/install.sh"
# The image is built small. The startup image cannot grow it on this phone's storage.
python3 "$d/grow-userdata.py" || echo "userdata not grown"
systemctl disable pacman-firstboot.service
rm -rf "$d"
sync
systemctl reboot
