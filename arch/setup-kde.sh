#!/bin/sh
# Run as root inside the booted Arch system, with internet. Installs KDE Plasma and
# SDDM. STATUS: the login screen has NOT been seen working yet (see README.md).
# Usage: setup-kde.sh USERNAME
set -eu
USERNAME=${1:?usage: setup-kde.sh USERNAME}

# The 5.15 kernel has no Landlock, which pacman's download sandbox wants.
grep -q '^DisableSandbox' /etc/pacman.conf || sed -i '/^\[options\]/a DisableSandbox' /etc/pacman.conf
pacman-key --init
pacman-key --populate archlinuxarm
pacman -Syu --noconfirm --needed plasma-desktop plasma-workspace sddm sddm-kcm kscreen powerdevil \
    konsole dolphin kate systemsettings breeze xdg-desktop-portal-kde plasma-keyboard \
    plasma-pa qt6-virtualkeyboard sudo
locale-gen

id "$USERNAME" >/dev/null 2>&1 || useradd -m -G wheel -s /bin/bash "$USERNAME"
# Without these, KWin was refused /dev/dri/card0.
usermod -aG video,render,input "$USERNAME"
usermod -aG video,render,input sddm
echo '%wheel ALL=(ALL:ALL) ALL' > /etc/sudoers.d/10-wheel
chmod 440 /etc/sudoers.d/10-wheel

mkdir -p /etc/sddm.conf.d
cat > /etc/sddm.conf.d/10-wayland.conf <<'C'
[General]
DisplayServer=wayland
GreeterEnvironment=QT_WAYLAND_SHELL_INTEGRATION=layer-shell,QT_SCALE_FACTOR=2
InputMethod=

[Wayland]
CompositorCommand=kwin_wayland --drm --no-lockscreen --no-global-shortcuts --locale1 --inputmethod plasma-keyboard

[Theme]
Current=breeze
C
systemctl mask sleep.target suspend.target hibernate.target hybrid-sleep.target
systemctl enable sddm
echo "Now set a password:  passwd $USERNAME"
