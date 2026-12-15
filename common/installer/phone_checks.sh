# Read-only checks, run on the phone as the normal user.
section() { printf '\n== %s\n' "$1"; }
section kernel;            uname -r
section "first start";     cat /var/log/pacman-firstboot.log 2>/dev/null || echo "no log"
section "developer tools"; tail -n 15 /var/log/package-sideload-last.log 2>/dev/null || echo "no log"
section "failed services"; systemctl --failed --no-legend --plain
section services;          for s in pacman-modules pacman-wifi phosh android-mount; do printf '%s: %s\n' "$s" "$(systemctl is-active "$s")"; done
section storage;           df -h / /userdata
section graphics;          ls -l /dev/mali0 /dev/dri 2>&1
section "network devices"; ls /sys/class/net
section wifi;              nmcli -t -f DEVICE,TYPE,STATE device 2>&1 | grep -i wifi || echo "no Wi-Fi device"
section sound;             cat /proc/asound/cards 2>&1
section "modules loaded";  wc -l < /proc/modules
section "recent errors";   journalctl -b -p err --no-pager 2>/dev/null | tail -n 40
