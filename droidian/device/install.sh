#!/bin/sh
# Runs ON THE PHONE as root, from the folder 55-device-fixes.sh copied over.
set -e
here=$(cd "$(dirname "$0")" && pwd)
V=$(uname -r)
if [ -d "$here/modules/$V" ]; then mkdir -p /usr/lib/modules && cp -r "$here/modules/$V" /usr/lib/modules/; fi
if [ -d "$here/mali" ]; then mkdir -p "/usr/lib/modules/$V/extra" && cp "$here"/mali/*.ko "/usr/lib/modules/$V/extra/"; fi
# Wi-Fi and Bluetooth are not in the kernel package; pacman-wifi.service loads them.
if [ -d "$here/wifi-bt" ]; then
  mkdir -p "/usr/lib/modules/$V/extra" /etc/modprobe.d
  cp "$here"/wifi-bt/*.ko "/usr/lib/modules/$V/extra/"
  for f in "$here"/wifi-bt/*.ko; do echo "blacklist $(basename "$f" .ko)"; done > /etc/modprobe.d/pacman-wifi.conf
fi
(cd "$here/sparse" && tar -cf - .) | tar -C / --no-same-owner --no-overwrite-dir -xf -
chmod 755 /usr/local/sbin/pacman-modules.sh
sed 's/\.ko$//' /android/vendor_dlkm/lib/modules/modules.load > /etc/pacman-modules.list
depmod "$V"
# The setup wizard's time zone page is wider than the screen and hides its Next button (seen on every
# flash). Skip it; the time zone can be set in Settings. A package update may restore the original file,
# so this runs again whenever the fixes are installed.
vc=/etc/gnome-initial-setup/vendor.conf
if [ -f "$vc" ] && ! grep -q '^skip=.*timezone' "$vc"; then
  if grep -q '^skip=' "$vc"; then
    sed -i '/^skip=/{s/;*$//;s/$/;timezone/}' "$vc"
  elif grep -q '^\[pages\]' "$vc"; then
    sed -i 's/^\[pages\]$/[pages]\nskip=timezone/' "$vc"
  else
    printf '[pages]\nskip=timezone\n' >> "$vc"
  fi
fi
# Services that fail on this kernel and vendor image, so they do not show up as failed:
# - lxc-net needs IPv6 NAT, which this kernel does not have (CONFIG_IP6_NF_NAT is not set).
# - droidian-fpd waits for a HIDL fingerprint service; the vendor image only has the AIDL one.
# - iio-sensor-proxy cannot reach the sensors HAL through sensorfw and crashes.
# - bluebinder restarts in a loop (about 2000 restarts in 10 h seen), Bluetooth is not part of the beta.
# - ofono fails; calls and mobile data are not part of the beta. Masked: no calls, texts or mobile data.
# The file normally has neither setting (lxc-net then defaults both to true), so drop and append.
if [ -f /etc/default/lxc-net ]; then
  sed -i '/^LXC_IPV6_ENABLE=/d; /^LXC_IPV6_NAT=/d' /etc/default/lxc-net
  [ -z "$(tail -c1 /etc/default/lxc-net)" ] || echo >> /etc/default/lxc-net
  printf 'LXC_IPV6_ENABLE="false"\nLXC_IPV6_NAT="false"\n' >> /etc/default/lxc-net
fi
for unit in droidian-fpd.service iio-sensor-proxy.service bluebinder.service ofono.service; do
  ln -sf /dev/null "/etc/systemd/system/$unit"
done
systemctl daemon-reload
chmod 755 /usr/local/sbin/pacman-wifi.sh
systemctl enable android-odm.mount pacman-modules.service pacman-wifi.service
sync
echo "installed for kernel $V; reboot the phone"
