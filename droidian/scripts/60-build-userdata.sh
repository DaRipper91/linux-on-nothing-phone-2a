#!/usr/bin/env bash
# 60-build-userdata.sh — build Droidian's userdata image on the computer.
# Writes only into $WORK_ROOT/build/droidian. It does not touch the phone and needs no root.
# The image has not been booted on a phone yet.
# Optional: PASSWORD_HASH (from "openssl passwd -6"), SSH_KEYS (a file of public keys),
# SSH=off to leave out the developer tools that provide the SSH server,
# SSH_PASSWORD=off to accept SSH keys only.
source "$(dirname "$0")/lib.sh"
need unzip tar ar fuse2fs fusermount3 mountpoint debugfs e2fsck resize2fs mke2fs img2simg sha256sum

DL="$WORK_ROOT/downloads/droidian-101.20261023"
OUT="$WORK_ROOT/build/droidian"
ROOTFS_SIZE="${ROOTFS_SIZE:-8G}"    # space for the system and apps
IMAGE_SIZE="${IMAGE_SIZE:-12G}"     # grows to the whole partition on first start

info "checking downloads"
(cd "$DL" && sha256sum -c "$STARTER_ROOT/downloads.sha256") || die "downloads missing or changed in $DL"
zips=("$DL"/droidian-OFFICIAL-*.zip)
devtools=("$DL"/droidian-devtools-*.zip)

mkdir -p "$OUT"
rm -rf "$OUT/stage" "$OUT/mnt" "$OUT/userdata.img" "$OUT/userdata.sparse.img"
mkdir -p "$OUT/stage" "$OUT/mnt" "$OUT/payload"

info "unpacking the root filesystem"
root="$OUT/stage/rootfs.img"
unzip -p "${zips[0]}" data/rootfs.img > "$root"
# e2fsck exits 1 when it fixed something.
e2fsck -fy "$root" >/dev/null || [[ $? -le 1 ]] || die "root filesystem is damaged"
resize2fs -f "$root" "$ROOTFS_SIZE" >/dev/null

info "adding drivers, fixes and the first-start service"
"$STARTER_ROOT/scripts/stage-fixes.sh" "$OUT/payload"
if [[ "${SSH:-on}" != "off" ]]; then
  unzip -p "${devtools[0]}" payload.tar > "$OUT/payload/payload.tar"
fi
if [[ -n "${PASSWORD_HASH:-}" ]]; then printf '%s\n' "$PASSWORD_HASH" > "$OUT/payload/password.hash"
else warn "no password given: the image keeps the default 1234"
fi
if [[ -n "${SSH_KEYS:-}" ]]; then cp "$SSH_KEYS" "$OUT/payload/authorized_keys"; fi
if [[ "${SSH_PASSWORD:-on}" == "off" ]]; then
  [[ -n "${SSH_KEYS:-}" ]] || die "SSH_PASSWORD=off needs SSH_KEYS, or nothing could log in"
  : > "$OUT/payload/keys-only"
fi
cp "$STARTER_ROOT/firstboot/pacman-firstboot.sh" "$OUT/payload/firstboot.sh"
cp "$STARTER_ROOT/firstboot/grow-userdata.py" "$OUT/payload/"

mnt="$OUT/mnt"
fuse_pid=
# fuse2fs finishes writing after the unmount returns, so wait for it to exit.
unmount() {
  if mountpoint -q "$mnt"; then fusermount3 -u "$mnt"; fi
  if [[ -n "$fuse_pid" ]]; then wait "$fuse_pid"; fuse_pid=; fi
}
trap unmount EXIT
mount_image() {
  fuse2fs -f -o fakeroot "$1" "$mnt" >/dev/null &
  fuse_pid=$!
  until mountpoint -q "$mnt"; do
    kill -0 "$fuse_pid" 2>/dev/null || die "could not mount $1"
    sleep 0.2
  done
}
mount_image "$root"
# A link inside the image would be followed on this computer, not inside the image.
for p in var var/lib etc etc/systemd etc/systemd/system etc/systemd/system/multi-user.target.wants \
  var/lib/pacman-install etc/systemd/system/pacman-firstboot.service .writable_image; do
  [[ ! -L "$mnt/$p" ]] || die "/$p in the image is a link; refusing to write through it"
done
# Without this flag the startup image mounts the system read-only.
touch "$mnt/.writable_image"
chown 0:0 "$mnt/.writable_image"
mkdir -p "$mnt/var/lib/pacman-install" "$mnt/etc/systemd/system/multi-user.target.wants"
tar -C "$OUT/payload" --owner=0 --group=0 -cf - . | tar -C "$mnt/var/lib/pacman-install" --same-owner -xpf -
cp "$STARTER_ROOT/firstboot/pacman-firstboot.service" "$mnt/etc/systemd/system/"
ln -sf ../pacman-firstboot.service "$mnt/etc/systemd/system/multi-user.target.wants/pacman-firstboot.service"
chown 0:0 "$mnt/etc/systemd/system/pacman-firstboot.service"
chown -h 0:0 "$mnt/etc/systemd/system/multi-user.target.wants/pacman-firstboot.service"
unmount
rm -rf "$OUT/payload"
e2fsck -fn "$root" >/dev/null || die "root filesystem check failed after editing"

info "packing userdata"
truncate -s "$IMAGE_SIZE" "$OUT/userdata.img"
# The two features left out are newer than older e2fsck versions.
mke2fs -q -F -t ext4 -O ^orphan_file,^metadata_csum_seed -L userdata -E root_owner=0:0 "$OUT/userdata.img"
# Not "mke2fs -d": it failed on files that reach past 2 GB.
mount_image "$OUT/userdata.img"
cp --sparse=always "$root" "$mnt/rootfs.img"
ln -s /halium-system/var/lib/lxc/android/android-rootfs.img "$mnt/android-rootfs.img"
chown -h 0:0 "$mnt/rootfs.img" "$mnt/android-rootfs.img"
unmount
[[ "$(sha256sum < "$root")" == "$(debugfs -R 'cat /rootfs.img' "$OUT/userdata.img" 2>/dev/null | sha256sum)" ]] \
  || die "the root filesystem did not copy correctly"
e2fsck -fn "$OUT/userdata.img" >/dev/null || die "userdata image check failed"
img2simg "$OUT/userdata.img" "$OUT/userdata.sparse.img"
rm -rf "$OUT/stage" "$OUT/userdata.img" "$mnt"
(cd "$OUT" && sha256sum userdata.sparse.img > SHA256SUMS)
ok "built $OUT/userdata.sparse.img ($(du -h "$OUT/userdata.sparse.img" | cut -f1))"
