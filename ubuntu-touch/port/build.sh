#!/bin/bash
# Build Ubuntu Touch for the Nothing Phone (2a). Runs as root inside an x86-64 ubuntu:24.04
# container with --privileged (it loop-mounts the system image):
#
#   docker run --rm --privileged -v "$PWD":/port:ro -v IN:/in:ro -v OUT:/out ubuntu:24.04 bash /port/build.sh
#
# IN holds: linux-image-5.15*.deb and linux-bootimage-5.15*.deb from the Ubuntu Touch kernel build,
# and ko/ with the Mali and Wi-Fi/Bluetooth modules. OUT receives the images.
set -euo pipefail
export DEBIAN_FRONTEND=noninteractive
apt-get -qq update
apt-get -qq install -y --no-install-recommends ca-certificates curl wget git jq xz-utils zstd lz4 cpio \
    e2fsprogs gnupg android-sdk-libsparse-utils sudo kmod python3 binutils-aarch64-linux-gnu file >/dev/null

W=/tmp/w; rm -rf $W; mkdir -p $W; cp -a /port/. $W/; cd $W
git clone -q --depth 1 https://gitlab.com/ubports/porting/community-ports/halium-generic-adaptation-build-tools tools
# Ubuntu's mkbootimg package is missing its gki module, so take Google's copy
git clone -q --depth 1 https://android.googlesource.com/platform/system/tools/mkbootimg aosp
mkbootimg() { python3 aosp/mkbootimg.py "$@"; }
unpack_bootimg() { python3 aosp/unpack_bootimg.py "$@"; }

mkdir -p deb workdir/tmp/partitions workdir/tmp/system/usr/lib ota out
for p in /in/linux-image-5.15*.deb /in/linux-bootimage-5.15*.deb; do dpkg-deb -x "$p" deb; done

echo "== boot images"
unpack_bootimg --boot_img deb/boot/boot.img-* --out boot >/dev/null
# boot: kernel only. init_boot: the Halium startup image. vendor_boot and vbmeta: unchanged.
mkbootimg --header_version 4 --kernel boot/kernel --cmdline "console=tty0" -o workdir/tmp/partitions/boot.img
curl -fsSL -o initrd.gz https://github.com/halium/initramfs-tools-halium/releases/download/dynparts/initrd.img-touch-arm64
zcat initrd.gz | lz4 -l -9 > initrd.lz4
mkbootimg --header_version 4 --ramdisk initrd.lz4 -o workdir/tmp/partitions/init_boot.img
cp deb/boot/vendor_boot.img-* workdir/tmp/partitions/vendor_boot.img
cp deb/boot/vbmeta.img-* workdir/tmp/partitions/vbmeta.img

echo "== kernel modules"
M=workdir/tmp/system/usr/lib/modules
mkdir -p $M; cp -a deb/lib/modules/. $M/
V=$(ls $M); mkdir -p $M/$V/extra; cp /in/ko/*.ko $M/$V/extra/
find $M -name '*.ko' -exec aarch64-linux-gnu-strip --strip-debug {} +
rm -f $M/$V/build $M/$V/source
depmod -b workdir/tmp/system/usr "$V"
echo "$V: $(find $M -name '*.ko' | wc -l) modules"

echo "== device tarball"
bash tools/build-tarball-mainline.sh pacman out workdir/tmp usrmerge >/dev/null 2>&1

echo "== download Ubuntu Touch and the Halium 13 system"
bash tools/prepare-fake-ota.sh out/device_pacman.tar.xz ota >ota.log 2>&1 || { tail -20 ota.log; exit 1; }
cat ota/ubuntu_command

echo "== system image"
bash tools/system-image-from-ota.sh ota/ubuntu_command out >img.log 2>&1 || { tail -30 img.log; exit 1; }
ls -l out ota

echo "== collect"
mv out/rootfs.img /out/ubuntu.img
e2fsck -fy /out/ubuntu.img >/dev/null || [ $? -le 1 ]
cp workdir/tmp/partitions/*.img out/device_pacman.tar.xz /out/
cd /out; rm -f ubuntu.img.zst; zstd -q -T0 -12 ubuntu.img -o ubuntu.img.zst
for f in boot init_boot vendor_boot vbmeta; do xz -9 -T0 -f -k $f.img; done
sha256sum *.img *.zst *.xz > SHA256SUMS
ls -l
echo BUILD_OK
