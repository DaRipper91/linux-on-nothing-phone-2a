#!/bin/sh
# Extra software sources for Sailfish OS on the Nothing Phone (2a). Run as root on the
# phone, with Wi-Fi connected. These commands worked when typed by hand; the script
# itself has not been run.
set -eu
U=defaultuser

# Lock first: a package install once replaced the Android 33 layer with Android 32,
# which broke the display at the next restart.
zypper -n al halium-android-rootfs
zypper -n ll | grep -q halium-android-rootfs

echo "== Chum (community apps and tools)"
ssu ar sailfishos-chum "https://repo.sailfishos.org/obs/sailfishos:/chum/%(releaseMajorMinor)_%(arch)/"
ssu ur
pkcon refresh force
pkcon -y -p install sailfishos-chum-gui fish

echo "== Storeman (OpenRepos apps)"
F=/root/storeman-installer.rpm
curl -fsSL -o $F https://github.com/storeman-developers/harbour-storeman-installer/releases/download/release10%2F2.3.0/harbour-storeman-installer-2.3.0-release10.noarch.rpm
echo "2cd4c70d7ccbb67d818f6abefc0fa8b6533187cf7c839b30f69ff2a82dcc3d2d  $F" | sha256sum -c -
pkcon -y -p install-local $F
rm $F

echo "== Flatpak and Flathub (community package by rinigus)"
ssu ar rinigus-flatpak "https://repo.sailfishos.org/obs/home:/rinigus:/flatpak/sailfish_latest_%(arch)/"
ssu ur
pkcon refresh force
pkcon -y -p install flatpak flatpak-runner
su - $U -c "flatpak remote-add --user --if-not-exists flathub https://dl.flathub.org/repo/flathub.flatpakrepo"

zypper -n ll | grep halium-android-rootfs
echo "Done. Storeman finishes installing by itself a minute or two later."
