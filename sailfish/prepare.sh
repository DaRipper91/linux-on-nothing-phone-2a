#!/bin/sh
# Turn the FLX1 (krypton) Sailfish OS release into one that can boot on the Nothing
# Phone (2a). Runs as root on the phone. It edits only the image file.
#
# Usage: prepare.sh WORKDIR
# WORKDIR holds sailfish.img (the release unpacked into ext4), key.pub,
# sparse/ (common/sparse) and overlay/ (the halium-overlay folder of the
# Ubuntu Touch port), android/ (made by common/fetch-android-rootfs.sh),
# 70-droidian.rules (from common/udev/) and fixes/ next to this script.
set -eu

if [ "${INNER:-}" != 1 ]; then
    INNER=1 exec unshare -m --propagation private sh "$0" "$@"
fi

W=${1:?usage: prepare.sh WORKDIR}
M=/run/sfos-build
KVER=$(uname -r)
[ -f "$W/sailfish.img" ] && [ -f "$W/key.pub" ] && [ -d "$W/sparse/etc" ] && [ -d "$W/overlay/vendor" ] &&
    [ -f "$W/android/android-rootfs.img" ] && [ -f "$W/70-droidian.rules" ] ||
    { echo "sailfish.img, key.pub, sparse/, overlay/, android/ or 70-droidian.rules missing"; exit 1; }
# The module list comes from this phone's vendor partition, not from another system.
MODLOAD=$(ls /android/vendor_dlkm/lib/modules/modules.load /vendor_dlkm/lib/modules/modules.load 2>/dev/null | head -n1)
[ -n "$MODLOAD" ] || { echo "vendor modules.load not found"; exit 1; }

mkdir -p $M
mount -o loop "$W/sailfish.img" $M
U=$M/usr/lib/systemd/system
E=$M/etc/systemd/system

echo "== remove what writes partitions"
rm -f $M/usr/sbin/flash-partition $M/usr/lib/furios/device/flash-bootimage.conf $M/flash.sh
mkdir -p $M/etc/udev/rules.d
cat > $M/etc/udev/rules.d/01-readonly-partitions.rules <<'EOF'
ACTION=="add", SUBSYSTEM=="block", ENV{PARTNAME}=="boot_[ab]|init_boot_[ab]|vendor_boot_[ab]|dtbo_[ab]|vbmeta*|md1img_[ab]|lk_[ab]|preloader*", RUN+="/usr/sbin/blockdev --setro /dev/%k"
EOF

echo "== device settings: ours instead of the FLX1's"
mkdir -p $M/root/flx1
mv $M/usr/share/halium-overlay $M/root/flx1/
mkdir -p $M/usr/share/halium-overlay
cp -r --no-preserve=ownership "$W/overlay/." $M/usr/share/halium-overlay/
if [ -f $M/root/flx1/halium-overlay/vendor/etc/init/vndservicemanager.rc ]; then
    cp $M/root/flx1/halium-overlay/vendor/etc/init/vndservicemanager.rc $M/usr/share/halium-overlay/vendor/etc/init/
fi
mv $M/etc/udev/rules.d/70-krypton.rules $M/root/flx1/
cp --no-preserve=ownership "$W/70-droidian.rules" $M/etc/udev/rules.d/
mv $M/var/lib/lxc/android/android-rootfs.img $M/root/flx1/
cp --remove-destination "$W/android/android-rootfs.img" $M/var/lib/lxc/android/

echo "== show this phone's name instead of the FLX1's"
if [ -f $M/usr/lib/hw-release ]; then
    sed -i 's/^NAME=.*/NAME="Nothing Phone (2a)"/; s/^PRETTY_NAME=.*/PRETTY_NAME="Nothing Phone (2a)"/' $M/usr/lib/hw-release
fi
for f in $M/usr/share/ssu/board-mappings.d/*krypton*.ini; do
    [ -f "$f" ] && sed -i 's/^prettyModel=.*/prettyModel=Nothing Phone (2a)/; s/^deviceManufacturer=.*/deviceManufacturer=Nothing/' "$f"
done

echo "== kernel modules and this phone's loader"
mkdir -p $M/lib/modules $M/etc/modprobe.d $M/usr/local/sbin $E/multi-user.target.wants \
    $E/local-fs.target.wants $E/sysinit.target.wants $E/timers.target.wants
cp -a "/lib/modules/$KVER" $M/lib/modules/
sed 's/\.ko$//' "$MODLOAD" > $M/etc/pacman-modules.list
cp --no-preserve=ownership "$W/sparse/etc/modprobe.d/pacman.conf" $M/etc/modprobe.d/
cp --no-preserve=ownership "$W"/sparse/usr/local/sbin/pacman-*.sh $M/usr/local/sbin/
chmod 755 $M/usr/local/sbin/pacman-*.sh
cp --no-preserve=ownership "$W/sparse/etc/systemd/system/android-odm.mount" $E/
sed 's/^Before=.*/Before=droid-hal-init.service/' "$W/sparse/etc/systemd/system/pacman-modules.service" > $E/pacman-modules.service
ln -sf ../pacman-modules.service $E/multi-user.target.wants/pacman-modules.service
ln -sf ../android-odm.mount $E/local-fs.target.wants/android-odm.mount

echo "== boot process"
touch $M/.writable_image
mkdir -p $M/etc/system-image $M/userdata
: > $M/etc/system-image/writable-paths
ln -sf /dev/null $E/systemd-remount-fs.service
ln -sf /dev/null $E/usb-moded.service          # it takes the USB port over
printf '[Journal]\nStorage=persistent\nSystemMaxUse=200M\n' > $M/etc/systemd/journald.conf.d-zz.tmp
mkdir -p $M/etc/systemd/journald.conf.d $M/var/log/journal
mv $M/etc/systemd/journald.conf.d-zz.tmp $M/etc/systemd/journald.conf.d/zz-persistent.conf

cat > $E/oneshot-boot.service <<'EOF'
[Unit]
Description=Return the next boot to Ubuntu Touch
DefaultDependencies=no
Before=systemd-udevd.service systemd-udev-trigger.service sysinit.target
ConditionPathExists=/userdata/rootfs.img

[Service]
Type=oneshot
ExecStart=/bin/mv -f /userdata/rootfs.img /userdata/sailfish.img
ExecStart=/bin/sync
EOF
cat > $E/deadman.service <<'EOF'
[Unit]
Description=Reboot to Ubuntu Touch unless /run/keep exists
ConditionPathExists=!/run/keep

[Service]
Type=oneshot
ExecStart=/usr/bin/systemctl reboot
EOF
cat > $E/deadman.timer <<'EOF'
[Unit]
Description=Fifteen minute fallback

[Timer]
OnBootSec=15min
AccuracySec=10s
EOF
ln -sf ../oneshot-boot.service $E/sysinit.target.wants/oneshot-boot.service
ln -sf ../deadman.timer $E/timers.target.wants/deadman.timer

echo "== USB network and SSH"
cat > $M/usr/local/sbin/usb-net <<'EOF'
#!/bin/sh
modprobe libcomposite 2>/dev/null
modprobe mtk_usb_f_rndis 2>/dev/null || modprobe usb_f_rndis 2>/dev/null
grep -q " /sys/kernel/config " /proc/mounts || mount -t configfs none /sys/kernel/config
G=/sys/kernel/config/usb_gadget/g1
mkdir -p $G/strings/0x409 $G/configs/c.1/strings/0x409 $G/functions/rndis.usb0
echo 0x1209 > $G/idVendor
echo 0x0004 > $G/idProduct
echo sfospacman > $G/strings/0x409/serialnumber
echo "Sailfish OS" > $G/strings/0x409/manufacturer
echo "Nothing Phone (2a)" > $G/strings/0x409/product
echo rndis > $G/configs/c.1/strings/0x409/configuration
[ -e $G/configs/c.1/rndis.usb0 ] || ln -s $G/functions/rndis.usb0 $G/configs/c.1/
i=0
while [ $i -lt 30 ] && [ -z "$(ls /sys/class/udc)" ]; do sleep 1; i=$((i+1)); done
[ -n "$(cat $G/UDC)" ] || ls /sys/class/udc | head -n1 > $G/UDC
i=0
while [ $i -lt 15 ] && [ ! -e /sys/class/net/rndis0 ] && [ ! -e /sys/class/net/usb0 ]; do sleep 1; i=$((i+1)); done
IF=rndis0; [ -e /sys/class/net/$IF ] || IF=usb0
ip addr replace 10.15.19.82/24 dev $IF
ip link set $IF up
printf 'start 10.15.19.100\nend 10.15.19.110\ninterface %s\nmax_leases 5\nlease_file /run/udhcpd.leases\noption subnet 255.255.255.0\n' "$IF" > /run/usb-udhcpd.conf
: > /run/udhcpd.leases
exec /usr/sbin/udhcpd -f /run/usb-udhcpd.conf
EOF
chmod 755 $M/usr/local/sbin/usb-net
cat > $E/usb-net.service <<'EOF'
[Unit]
Description=USB network for debugging
After=systemd-modules-load.service

[Service]
ExecStart=/usr/local/sbin/usb-net
Restart=always
RestartSec=5
EOF
ln -sf ../usb-net.service $E/multi-user.target.wants/usb-net.service
# connman must leave the USB link alone. This list REPLACES mtk.conf's, so keep its entries (p2p!)
mkdir -p $M/etc/connman/main.conf.d
printf '[General]\nNetworkInterfaceBlacklist=p2p,rmnet,rev_rmnet,ccmni,ifb,wlan1,usb,rndis\n' > $M/etc/connman/main.conf.d/zz-usb.conf
mkdir -p $M/root/.ssh
cp "$W/key.pub" $M/root/.ssh/authorized_keys
chmod 700 $M/root/.ssh; chmod 600 $M/root/.ssh/authorized_keys
sed -i '1i PasswordAuthentication no\nPermitRootLogin prohibit-password' $M/etc/ssh/sshd_config

echo "== boot-order and firewall fixes"
# droid-hal-init runs before basic.target, so the loader must too, or systemd drops one
cat > $E/pacman-modules.service <<'EOF'
[Unit]
Description=Nothing Phone (2a) kernel modules (GPU, touch and more)
DefaultDependencies=no
After=local-fs.target systemd-modules-load.service
Before=droid-hal-init.service shutdown.target
Conflicts=shutdown.target

[Service]
Type=oneshot
RemainAfterExit=yes
ExecStart=/usr/local/sbin/pacman-modules.sh
TimeoutStartSec=180
EOF
rm -f $E/multi-user.target.wants/pacman-modules.service
mkdir -p $E/graphical.target.wants
ln -sf ../pacman-modules.service $E/graphical.target.wants/pacman-modules.service
# connman drops all incoming traffic; let the debugging link through, and keep it so
cat > $M/usr/local/sbin/usb-allow <<'EOF'
#!/bin/sh
while :; do
    for i in rndis0 usb0; do
        /sbin/iptables -C INPUT -i $i -j ACCEPT 2>/dev/null || /sbin/iptables -I INPUT -i $i -j ACCEPT 2>/dev/null
    done
    sleep 3
done
EOF
chmod 755 $M/usr/local/sbin/usb-allow
cat > $E/usb-allow.service <<'EOF'
[Unit]
Description=Allow the USB debugging link through the firewall

[Service]
ExecStart=/usr/local/sbin/usb-allow
Restart=always
EOF
# SSH through the stock socket (the first boot failed on the firewall, not on sshd)
rm -f $E/multi-user.target.wants/sshd.service $E/multi-user.target.wants/usb-sshd.service $E/usb-sshd.service
mkdir -p $E/sockets.target.wants
ln -sf /usr/lib/systemd/system/sshd.socket $E/sockets.target.wants/sshd.socket
ln -sf ../usb-allow.service $E/multi-user.target.wants/usb-allow.service

echo "== keep booting Sailfish, once a boot has proved itself"
cat > $M/usr/local/sbin/boot-ok <<'EOF'
#!/bin/sh
# oneshot-boot.service gave up the boot slot early on. Take it back only after the
# home screen (or setup wizard) has kept the same process for a minute.
ui() { pgrep -f '^/usr/bin/(lipstick|jolla-startupwizard)' | head -n1; }
while :; do
    a=$(ui); sleep 60
    [ -n "$a" ] && [ "$a" = "$(ui)" ] && break
done
if [ -f /userdata/sailfish.img ] && [ ! -e /userdata/rootfs.img ]; then
    mv /userdata/sailfish.img /userdata/rootfs.img
    sync
fi
touch /run/keep
EOF
chmod 755 $M/usr/local/sbin/boot-ok
cat > $E/boot-ok.service <<'EOF'
[Unit]
Description=Keep booting Sailfish after a good start
After=oneshot-boot.service

[Service]
ExecStart=/usr/local/sbin/boot-ok
EOF
ln -sf ../boot-ok.service $E/multi-user.target.wants/boot-ok.service

# Wi-Fi and Bluetooth drivers, loaded after the Android layer is up
cp --no-preserve=ownership "$W/sparse/etc/systemd/system/pacman-wifi.service" $E/
ln -sf ../pacman-wifi.service $E/multi-user.target.wants/pacman-wifi.service

# wlan-setup (station mode) fails if it runs before the drivers are loaded
mkdir -p $E/wlan-setup.service.d
printf '[Unit]\nWants=pacman-wifi.service\nAfter=pacman-wifi.service mtk-wifi-manager.service\n' > $E/wlan-setup.service.d/after-drivers.conf

# The image carries Droidian's Android 33 layer under a packaged name. An install once
# pulled the Android 32 package back over it and broke the display, so lock the package.
chroot $M zypper -n al halium-android-rootfs || { echo "LOCK FAILED: run 'zypper al halium-android-rootfs' on the booted system"; }

# The sensor service never answers on this phone. The power manager keeps retrying it until it
# can no longer ask the home screen to turn the display back on (stuck black screen).
ln -sf /dev/null $E/sensorfwd.service

echo "== hardware fixes (see README)"
F=$(dirname "$0")/fixes
cp --no-preserve=ownership "$W"/sparse/etc/modprobe.d/pacman-no-sar.conf "$W"/sparse/etc/modprobe.d/pacman-pda.conf $M/etc/modprobe.d/
cp --no-preserve=ownership "$F/71-pacman-audio.rules" "$F/72-pacman-dmaheap.rules" $M/etc/udev/rules.d/
cp --no-preserve=ownership "$F/pacman-video.service" $E/
ln -sf ../pacman-video.service $E/multi-user.target.wants/pacman-video.service
mkdir -p $M/etc/pulse/default_sailfish.pa.d
cp --no-preserve=ownership "$F/droid.pa" $M/etc/pulse/default_sailfish.pa.d/droid.pa

echo "== checks"
[ ! -e $M/usr/sbin/flash-partition ] || { echo "flasher still present"; exit 1; }
ls $M/sbin/init $M/usr/sbin/sshd $M/usr/bin/systemctl $M/bin/mv $M/bin/sync | tr '\n' ' '; echo
ls $M/usr/share/halium-overlay/vendor/etc/init | tr '\n' ' '; echo
df -h $M | tail -1
sync
echo PREPARED
