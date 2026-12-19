#!/bin/sh
# Turn the FuriLabs (FLX1s) system into one that can boot on the Nothing Phone (2a).
# Runs on the phone inside Ubuntu Touch as root. Needs internet (Wi-Fi) for SSH.
# Usage: prepare.sh WORKDIR
# WORKDIR holds furios-rootfs.img, key.pub, sparse/ (a copy of common/sparse), android/
# (made by common/fetch-android-rootfs.sh) and 70-droidian.rules (from common/udev/).
#
# It edits only WORKDIR/furios-rootfs.img and writes no partition.
set -eu

if [ "${INNER:-}" != 1 ]; then
    INNER=1 exec unshare -m --propagation private sh "$0" "$@"
fi

W=${1:?usage: prepare.sh WORKDIR}
IMG=$W/furios-rootfs.img
M=/run/furios-build
KVER=$(uname -r)
BAD="flash-bootimage radon-modem-image radon-vendor-32 furios-app-bootman
     linux-image-4.19.325-furiphone-radon linux-image-furiphone-radon
     adaptation-furiphone-radon adaptation-radon-configs"

[ -f "$IMG" ] && [ -f "$W/key.pub" ] && [ -d "$W/sparse/etc" ] &&
    [ -f "$W/android/android-rootfs.img" ] && [ -f "$W/70-droidian.rules" ] ||
    { echo "image, key.pub, sparse/, android/ or 70-droidian.rules missing"; exit 1; }
# The module list comes from this phone's vendor partition, not from another system.
MODLOAD=$(ls /android/vendor_dlkm/lib/modules/modules.load /vendor_dlkm/lib/modules/modules.load 2>/dev/null | head -n1)
[ -n "$MODLOAD" ] || { echo "vendor modules.load not found"; exit 1; }

echo "== grow the image"
e2fsck -fy "$IMG" >/dev/null || [ $? -le 1 ]
truncate -s 16G "$IMG"
resize2fs "$IMG" >/dev/null

mkdir -p $M
mount -o loop "$IMG" $M

echo "== disarm everything that writes partitions"
rm -f $M/usr/libexec/flash-modemimage $M/usr/libexec/flash-vendorimage \
      $M/usr/libexec/radon-bootslot $M/usr/libexec/radon-furios-persist \
      $M/usr/libexec/radon-furios-nvdata $M/usr/sbin/flash-bootimage \
      $M/usr/share/modem-image/modem.img $M/usr/share/vendor-image/vendor.img \
      $M/etc/kernel/bootimage_postinst.d/zz-flash-bootimage \
      $M/usr/lib/systemd/system-generators/flash-bootimage-generator \
      $M/usr/lib/systemd/system/flash-bootimage-switch-slot.service \
      $M/usr/lib/systemd/system/switch-slot-cleanup.service \
      $M/usr/lib/systemd/system/switch-slot.target \
      $M/usr/lib/systemd/system/android-mount.service.d/40-slot-b.conf \
      $M/usr/lib/systemd/system/android-mount.service.d/70-furios-persist.conf \
      $M/usr/lib/systemd/system/android-mount.service.d/75-furios-nvdata.conf \
      $M/usr/lib/furios/device/furios-persist-partition
rm -rf $M/usr/share/flash-bootimage $M/usr/lib/flash-bootimage \
       $M/usr/lib/systemd/system/switch-slot.target.wants
# the partition manager's programs and launcher
grep -E '^/(usr/)?(bin|sbin|libexec|share/applications|lib/systemd)/' \
    $M/var/lib/dpkg/info/furios-app-bootman.list | while read -r f; do
    [ -d "$M$f" ] || rm -f "$M$f"
done
# neutralise the package hooks, so reconfiguring cannot flash anything
for p in $BAD; do
    for h in preinst postinst prerm postrm; do
        f=$M/var/lib/dpkg/info/$p.$h
        if [ -f "$f" ]; then printf '#!/bin/sh\nexit 0\n' > "$f"; fi
    done
done
# and a reinstall neither gets chosen by apt nor unpacks the programs
for p in $BAD; do printf 'Package: %s\nPin: version *\nPin-Priority: -1\n\n' "$p"; done \
    > $M/etc/apt/preferences.d/00-no-flashing
mkdir -p $M/etc/dpkg/dpkg.cfg.d
cat > $M/etc/dpkg/dpkg.cfg.d/no-flashing <<'EOF'
path-exclude=/usr/libexec/flash-*
path-exclude=/usr/libexec/radon-*
path-exclude=/usr/sbin/flash-bootimage
path-exclude=/usr/share/modem-image/*
path-exclude=/usr/share/vendor-image/*
path-exclude=/usr/share/flash-bootimage/*
path-exclude=/etc/kernel/bootimage_postinst.d/*
EOF
# last line of defence: the kernel refuses writes to boot-chain and modem partitions
cat > $M/etc/udev/rules.d/01-readonly-partitions.rules <<'EOF'
ACTION=="add", SUBSYSTEM=="block", ENV{PARTNAME}=="boot_[ab]|init_boot_[ab]|vendor_boot_[ab]|dtbo_[ab]|vbmeta*|md1img_[ab]|lk_[ab]|preloader*", RUN+="/usr/sbin/blockdev --setro /dev/%k"
EOF

echo "== swap FuriLabs' device settings for the Droidian ones"
mv $M/etc/udev/rules.d/70-radon.rules $M/root/70-radon.rules.off
cp --no-preserve=ownership "$W/android/udev/65-android.rules" "$W/android/udev/99-android.rules" $M/usr/lib/udev/rules.d/
cp --no-preserve=ownership "$W/70-droidian.rules" $M/etc/udev/rules.d/
mv $M/usr/lib/droid-vendor-overlay $M/root/droid-vendor-overlay.radon
cp -r --no-preserve=ownership "$W/android/droid-vendor-overlay" $M/usr/lib/
cp -r --no-preserve=ownership "$W/sparse/usr/lib/droid-vendor-overlay/." $M/usr/lib/droid-vendor-overlay/
mkdir -p $M/var/lib/lxc/android/rootfs
cp --remove-destination "$W/android/android-rootfs.img" $M/var/lib/lxc/android/

echo "== add an SSH server"
mount -t proc proc $M/proc
mount -t tmpfs -o mode=755 tmpfs $M/dev          # deliberately no block devices
for n in "null 1 3" "zero 1 5" "full 1 7" "random 1 8" "urandom 1 9" "tty 5 0"; do
    set -- $n; mknod -m 666 "$M/dev/$1" c "$2" "$3"
done
mkdir -p $M/dev/pts
mount -t tmpfs tmpfs $M/tmp
if [ -e $M/etc/resolv.conf ] || [ -L $M/etc/resolv.conf ]; then mv $M/etc/resolv.conf $M/etc/resolv.conf.off; fi
cp /etc/resolv.conf $M/etc/resolv.conf
printf '#!/bin/sh\nexit 101\n' > $M/usr/sbin/policy-rc.d; chmod 755 $M/usr/sbin/policy-rc.d
chroot $M /usr/bin/env DEBIAN_FRONTEND=noninteractive sh -c '
    apt-get -q update &&
    apt-get -q -y --no-install-recommends install openssh-server' 2>&1 | tail -15
rm -f $M/usr/sbin/policy-rc.d $M/etc/resolv.conf
if [ -e $M/etc/resolv.conf.off ] || [ -L $M/etc/resolv.conf.off ]; then mv $M/etc/resolv.conf.off $M/etc/resolv.conf; fi
[ -x $M/usr/sbin/sshd ] || { echo "SSH server did not install"; exit 1; }
chroot $M /usr/bin/apt-get clean
umount $M/tmp $M/dev $M/proc

echo "== stop updates putting anything back"
# debian.sources stays on so ordinary programs can be installed (the flashers are pinned
# out above); FuriLabs' own sources carry them, so those go off. Do not "apt upgrade" blindly.
for f in $M/etc/apt/sources.list.d/*.sources; do
    case $f in */debian.sources) ;; *) mv "$f" "$f.disabled" ;; esac
done
for u in apt-daily.timer apt-daily-upgrade.timer apt-daily.service apt-daily-upgrade.service \
         packagekit.service packagekit-offline-update.service systemd-remount-fs.service; do
    ln -sf /dev/null "$M/etc/systemd/system/$u"
done

echo "== what our boot process needs"
touch $M/.writable_image
mkdir -p $M/etc/system-image $M/userdata
: > $M/etc/system-image/writable-paths
rm -rf "$M/usr/lib/modules/$KVER"
mkdir -p $M/usr/lib/modules
cp -a "/lib/modules/$KVER" $M/usr/lib/modules/

cat > $M/etc/systemd/system/oneshot-boot.service <<'EOF'
[Unit]
Description=Return the next boot to Ubuntu Touch
DefaultDependencies=no
Before=systemd-udevd.service systemd-udev-trigger.service sysinit.target
ConditionPathExists=/userdata/rootfs.img

[Service]
Type=oneshot
ExecStart=/usr/bin/mv -f /userdata/rootfs.img /userdata/furios.img
ExecStart=/usr/bin/sync
EOF
cat > $M/etc/systemd/system/deadman.service <<'EOF'
[Unit]
Description=Reboot to Ubuntu Touch unless /run/keep exists
ConditionPathExists=!/run/keep

[Service]
Type=oneshot
ExecStart=/usr/bin/systemctl reboot
EOF
cat > $M/etc/systemd/system/deadman.timer <<'EOF'
[Unit]
Description=Ten minute fallback

[Timer]
OnBootSec=10min
AccuracySec=10s
EOF
cat > $M/usr/local/sbin/usb-net <<'EOF'
#!/bin/sh
set -eu
modprobe libcomposite 2>/dev/null || true
modprobe mtk_usb_f_rndis 2>/dev/null || modprobe usb_f_rndis 2>/dev/null || true
mountpoint -q /sys/kernel/config || mount -t configfs none /sys/kernel/config
G=/sys/kernel/config/usb_gadget/g1
mkdir -p $G/strings/0x409 $G/configs/c.1/strings/0x409 $G/functions/rndis.usb0
echo 0x1209 > $G/idVendor
echo 0x0004 > $G/idProduct
echo furiospacman > $G/strings/0x409/serialnumber
echo "FuriOS" > $G/strings/0x409/manufacturer
echo "Nothing Phone (2a)" > $G/strings/0x409/product
echo rndis > $G/configs/c.1/strings/0x409/configuration
[ -e $G/configs/c.1/rndis.usb0 ] || ln -s $G/functions/rndis.usb0 $G/configs/c.1/
i=0
while [ $i -lt 30 ] && [ -z "$(ls /sys/class/udc)" ]; do sleep 1; i=$((i+1)); done
[ -n "$(cat $G/UDC)" ] || ls /sys/class/udc | head -n1 > $G/UDC
EOF
chmod 755 $M/usr/local/sbin/usb-net
cat > $M/etc/systemd/system/usb-net.service <<'EOF'
[Unit]
Description=USB network gadget
After=systemd-modules-load.service

[Service]
Type=oneshot
RemainAfterExit=yes
ExecStart=/usr/local/sbin/usb-net
EOF
mkdir -p $M/etc/systemd/network $M/etc/NetworkManager/conf.d
cat > $M/etc/systemd/network/05-usb.network <<'EOF'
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
printf '[keyfile]\nunmanaged-devices=interface-name:usb0;interface-name:rndis0\n' \
    > $M/etc/NetworkManager/conf.d/90-usb-unmanaged.conf
for u in oneshot-boot.service:sysinit.target deadman.timer:timers.target usb-net.service:multi-user.target; do
    unit=${u%:*}; target=${u#*:}
    mkdir -p $M/etc/systemd/system/$target.wants
    ln -sf "../$unit" "$M/etc/systemd/system/$target.wants/$unit"
done
ln -sf /usr/lib/systemd/system/systemd-networkd.service \
    $M/etc/systemd/system/multi-user.target.wants/systemd-networkd.service

mkdir -p $M/root/.ssh $M/etc/ssh/sshd_config.d $M/var/log/journal
cp "$W/key.pub" $M/root/.ssh/authorized_keys
chmod 700 $M/root/.ssh; chmod 600 $M/root/.ssh/authorized_keys
printf 'PasswordAuthentication no\nKbdInteractiveAuthentication no\n' > $M/etc/ssh/sshd_config.d/10-keys-only.conf
chroot $M /usr/sbin/usermod -p '!' root
# furios keeps the factory password (1234): the first-run setup needs it to set a new one

echo "== first-boot fixes"
# usb-config takes the USB port over once Android starts, cutting off SSH
ln -sf /dev/null "$M/etc/systemd/system/usb-config.service"
# the image ships with Phosh installed but not enabled: black screen
mkdir -p $M/etc/systemd/system/graphical.target.wants
ln -sf /usr/lib/systemd/system/phosh.service $M/etc/systemd/system/graphical.target.wants/phosh.service
# keep the journal on disk (the image sets it to memory only)
mkdir -p $M/etc/systemd/journald.conf.d
printf '[Journal]\nStorage=persistent\nSystemMaxUse=200M\n' > $M/etc/systemd/journald.conf.d/zz-persistent.conf

echo "== this phone's fixes, as in the Droidian port"
cp -r --no-preserve=ownership "$W/sparse/etc/." $M/etc/
cp -r --no-preserve=ownership "$W/sparse/usr/local/." $M/usr/local/
chmod 755 $M/usr/local/sbin/pacman-modules.sh $M/usr/local/sbin/pacman-wifi.sh
sed 's/\.ko$//' "$MODLOAD" > $M/etc/pacman-modules.list
mkdir -p $M/etc/systemd/system/local-fs.target.wants $M/etc/systemd/system/phosh.service.d \
    $M/etc/systemd/logind.conf.d $M/etc/systemd/user
ln -sf ../pacman-modules.service $M/etc/systemd/system/multi-user.target.wants/pacman-modules.service
ln -sf ../pacman-wifi.service $M/etc/systemd/system/multi-user.target.wants/pacman-wifi.service
ln -sf ../android-odm.mount $M/etc/systemd/system/local-fs.target.wants/android-odm.mount
# Phosh waits for a signal only FuriLabs hardware sends; this file replaces that wait
cat > $M/etc/systemd/system/phosh.service.d/10-wait.conf <<'EOF'
[Unit]
After=lxc@android.service pacman-modules.service

[Service]
ExecStartPre=bash -c "for i in $(seq 90); do [ \"$(getprop init.svc.vendor.hwcomposer-2-3)\" = running ] && break; sleep 1; done; sleep 3"
EOF
printf '[Login]\nHandlePowerKey=ignore\nHandlePowerKeyLongPress=poweroff\n' > $M/etc/systemd/logind.conf.d/10-phone.conf
# mobile service does not work, and the phone app covers the screen with a modem warning
ln -sf /dev/null $M/etc/systemd/user/telephony.service
ln -sf /dev/null $M/etc/systemd/user/telephony-failed.service

echo "== checks"
fail=0
for f in usr/libexec/flash-modemimage usr/libexec/flash-vendorimage usr/sbin/flash-bootimage \
         usr/libexec/radon-furios-persist usr/libexec/radon-furios-nvdata; do
    if [ -e "$M/$f" ]; then echo "STILL PRESENT: $f"; fail=1; fi
done
left=$(grep -rIlE 'flash-modemimage|flash-vendorimage|flash-bootimage|radon-(furios|bootslot)' \
    $M/usr/lib/systemd $M/etc/systemd $M/etc/kernel $M/usr/libexec $M/usr/sbin $M/usr/bin 2>/dev/null || true)
[ -z "$left" ] || echo "still mentions a flasher: $left"
ls $M/sbin/init $M/usr/sbin/sshd
ls $M/etc/systemd/system/multi-user.target.wants | tr '\n' ' '; echo
df -h $M | tail -1
sync
[ $fail = 0 ] && echo "PREPARED" || { echo "NOT SAFE TO BOOT"; exit 1; }
