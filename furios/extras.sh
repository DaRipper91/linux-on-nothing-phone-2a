#!/bin/sh
# Optional extras, run as root inside the running FuriOS: snaps and more Flatpak sources.
# Needs internet and the Debian package list (prepare.sh leaves it on).
set -eu
export DEBIAN_FRONTEND=noninteractive
apt-get update
apt-get -y install snapd squashfuse

# The kernel reads only zlib-compressed squashfs; snaps use xz or lzo. mount(8) runs
# this helper, which mounts them through squashfuse. Delete it once the kernel has
# CONFIG_SQUASHFS_XZ and CONFIG_SQUASHFS_LZO.
cat > /usr/sbin/mount.squashfs <<'EOF'
#!/bin/sh
src=$1; dir=$2
exec squashfuse -o ro,allow_other,suid,dev "$src" "$dir"
EOF
chmod 755 /usr/sbin/mount.squashfs
systemctl daemon-reload
systemctl enable --now snapd.socket

flatpak remote-add --if-not-exists --system flathub https://flathub.org/repo/flathub.flatpakrepo
flatpak remote-add --if-not-exists --system flathub-beta https://flathub.org/beta-repo/flathub-beta.flatpakrepo
flatpak remote-add --if-not-exists --system gnome-nightly https://nightly.gnome.org/gnome-nightly.flatpakrepo

echo "Done. The kernel has no AppArmor, so snaps run WITHOUT confinement."
