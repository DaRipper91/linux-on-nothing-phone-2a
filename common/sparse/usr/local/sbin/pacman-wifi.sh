#!/bin/sh
# Wi-Fi and Bluetooth drivers. The radio only calibrates once both have registered.
FLAG=/var/lib/pacman-wifi.loading
# Crash guard: if the last attempt never finished, leave the radio off so the phone still boots.
if [ -e "$FLAG" ]; then echo "radio drivers crashed last boot; not loading (remove $FLAG to retry)"; exit 0; fi
touch "$FLAG"; sync
for m in conninfra connfem wmt_chrdev_wifi_connac2 wlan_drv_gen4m_6886 bt_drv_6886; do modprobe "$m" || echo "FAILED: $m"; sleep 2; done
sleep 15
[ -c /dev/wmtWifi ] && echo 1 > /dev/wmtWifi
sleep 5
nmcli radio wifi on || true
rm -f "$FLAG"; sync
