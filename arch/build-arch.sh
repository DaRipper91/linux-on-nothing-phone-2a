#!/bin/sh
# Build /userdata/arch.img from the Arch Linux ARM tarball. Runs on the phone
# (inside Ubuntu Touch) as root. Writes nothing outside /userdata/arch.img.
#
# The Halium initramfs boots /userdata/rootfs.img ahead of ubuntu.img, so
# renaming arch.img to rootfs.img selects Arch for one boot.
set -eu

SRC=${1:?usage: build-arch.sh DIR_WITH_TARBALL_AND_KEY}
TARBALL=$SRC/ArchLinuxARM-aarch64-latest.tar.gz
IMG=/userdata/arch.img
MNT=/run/archbuild
KVER=$(uname -r)

[ "$(id -u)" = 0 ] || { echo "run as root"; exit 1; }
[ -f "$TARBALL" ] && [ -f "$SRC/key.pub" ] || { echo "tarball or key missing"; exit 1; }
[ ! -e /userdata/rootfs.img ] || { echo "/userdata/rootfs.img exists, stopping"; exit 1; }
[ ! -e "$IMG" ] || { echo "$IMG exists, remove it first"; exit 1; }

truncate -s 16G "$IMG"
mkfs.ext4 -q -L arch "$IMG"
mkdir -p "$MNT"
mount -o loop "$IMG" "$MNT"
trap 'umount "$MNT" 2>/dev/null || true' EXIT

echo "extracting"
tar --numeric-owner --xattrs --xattrs-include='*' -xpzf "$TARBALL" -C "$MNT"

# --- what the Halium initramfs expects ---
touch "$MNT/.writable_image"                      # else root is mounted read-only
mkdir -p "$MNT/etc/system-image" "$MNT/var/lib/lxc/android/rootfs" "$MNT/userdata" "$MNT/android"
: > "$MNT/etc/system-image/writable-paths"
cp /var/lib/lxc/android/android-rootfs.img "$MNT/var/lib/lxc/android/"

# The initramfs writes "/ ro" into fstab; stop systemd applying it.
ln -sf /dev/null "$MNT/etc/systemd/system/systemd-remount-fs.service"

# --- kernel modules of the running (Nothing) kernel ---
mkdir -p "$MNT/usr/lib/modules"
cp -a "/lib/modules/$KVER" "$MNT/usr/lib/modules/"

# --- one boot only: hand the next boot back to Ubuntu Touch, before udev runs ---
cat > "$MNT/etc/systemd/system/oneshot-boot.service" <<'EOF'
[Unit]
Description=Return the next boot to Ubuntu Touch
DefaultDependencies=no
Before=systemd-udevd.service systemd-udev-trigger.service sysinit.target
ConditionPathExists=/userdata/rootfs.img

[Service]
Type=oneshot
ExecStart=/usr/bin/mv -f /userdata/rootfs.img /userdata/arch.img
ExecStart=/usr/bin/sync

[Install]
WantedBy=sysinit.target
EOF

# --- reboot back by itself unless someone says to stay ---
cat > "$MNT/etc/systemd/system/deadman.service" <<'EOF'
[Unit]
Description=Reboot to Ubuntu Touch unless /run/keep exists
ConditionPathExists=!/run/keep

[Service]
Type=oneshot
ExecStart=/usr/bin/systemctl reboot
EOF
cat > "$MNT/etc/systemd/system/deadman.timer" <<'EOF'
[Unit]
Description=Ten minute fallback

[Timer]
OnBootSec=10min
AccuracySec=10s

[Install]
WantedBy=timers.target
EOF

# --- USB network with the same address Ubuntu Touch uses ---
cat > "$MNT/usr/local/sbin/usb-net" <<'EOF'
#!/bin/sh
set -eu
modprobe libcomposite 2>/dev/null || true
modprobe mtk_usb_f_rndis 2>/dev/null || modprobe usb_f_rndis 2>/dev/null || true
mountpoint -q /sys/kernel/config || mount -t configfs none /sys/kernel/config
G=/sys/kernel/config/usb_gadget/g1
mkdir -p $G/strings/0x409 $G/configs/c.1/strings/0x409 $G/functions/rndis.usb0
echo 0x1209 > $G/idVendor
echo 0x0004 > $G/idProduct
echo archpacman > $G/strings/0x409/serialnumber
echo "Arch Linux ARM" > $G/strings/0x409/manufacturer
echo "Nothing Phone (2a)" > $G/strings/0x409/product
echo rndis > $G/configs/c.1/strings/0x409/configuration
[ -e $G/configs/c.1/rndis.usb0 ] || ln -s $G/functions/rndis.usb0 $G/configs/c.1/
i=0
while [ $i -lt 30 ] && [ -z "$(ls /sys/class/udc)" ]; do sleep 1; i=$((i+1)); done
[ -n "$(cat $G/UDC)" ] || ls /sys/class/udc | head -n1 > $G/UDC
EOF
chmod 755 "$MNT/usr/local/sbin/usb-net"
cat > "$MNT/etc/systemd/system/usb-net.service" <<'EOF'
[Unit]
Description=USB network gadget
After=systemd-modules-load.service

[Service]
Type=oneshot
RemainAfterExit=yes
ExecStart=/usr/local/sbin/usb-net

[Install]
WantedBy=multi-user.target
EOF
cat > "$MNT/etc/systemd/network/05-usb.network" <<'EOF'
[Match]
Name=usb0 rndis0

[Network]
Address=10.15.19.82/24
DHCPServer=yes
ConfigureWithoutCarrier=yes

[DHCPServer]
EmitRouter=no
EmitDNS=no
EOF

# --- login: SSH keys only; root and alarm passwords locked ---
for h in root home/alarm; do
    mkdir -p "$MNT/$h/.ssh"; cp "$SRC/key.pub" "$MNT/$h/.ssh/authorized_keys"
    chmod 700 "$MNT/$h/.ssh"; chmod 600 "$MNT/$h/.ssh/authorized_keys"
done
chown -R 1000:1000 "$MNT/home/alarm/.ssh"
usermod -R "$MNT" -p '!' root
usermod -R "$MNT" -p '!' alarm
mkdir -p "$MNT/etc/ssh/sshd_config.d"
printf 'PasswordAuthentication no\nKbdInteractiveAuthentication no\n' > "$MNT/etc/ssh/sshd_config.d/10-keys-only.conf"

# --- a short press must not power off: a power-off with USB attached comes back
#     in charger mode, where Ubuntu Touch mounts /userdata read-only ---
mkdir -p "$MNT/etc/systemd/logind.conf.d"
printf '[Login]\nHandlePowerKey=ignore\nHandlePowerKeyLongPress=poweroff\n' > "$MNT/etc/systemd/logind.conf.d/10-phone.conf"
echo 'LANG=en_US.UTF-8' > "$MNT/etc/locale.conf"
sed -i 's/^#en_US.UTF-8 UTF-8/en_US.UTF-8 UTF-8/' "$MNT/etc/locale.gen"     # then run locale-gen in Arch

# --- keep logs so a failed boot can be read from Ubuntu Touch afterwards ---
mkdir -p "$MNT/var/log/journal"
echo pacman-arch > "$MNT/etc/hostname"
tr -d - < /proc/sys/kernel/random/uuid > "$MNT/etc/machine-id"
sed -i 's/^#\?IgnorePkg.*/IgnorePkg = linux-aarch64/' "$MNT/etc/pacman.conf"

for u in oneshot-boot.service:sysinit.target deadman.timer:timers.target usb-net.service:multi-user.target; do
    unit=${u%:*}; target=${u#*:}
    mkdir -p "$MNT/etc/systemd/system/$target.wants"
    ln -sf "../$unit" "$MNT/etc/systemd/system/$target.wants/$unit"
done

echo "== checks"
ls "$MNT/etc/systemd/system/multi-user.target.wants/"
ls -l "$MNT/sbin/init"
grep -E '^(root|alarm):' "$MNT/etc/shadow" | cut -c1-12
df -h "$MNT" | tail -1
sync
echo "built $IMG"
