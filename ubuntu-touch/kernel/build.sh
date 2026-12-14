#!/bin/bash
# Build an Ubuntu Touch variant of the pacman kernel in its own tree (run on the build host).
set -e
HERE=$(cd "$(dirname "$0")" && pwd)
W=${WORK_ROOT:-$(cd "$(dirname "$0")/../../.." && pwd)/workshop}; U=$W/ut
K=$(cd "$(dirname "$0")/../../common/keys" && pwd)
mkdir -p $U/packages/kernel
rsync -a --delete --exclude /out --exclude /debian/linux-* $W/kernel/nothing/pacman/ $U/packages/sources/
cd $U/packages/sources
cp "$HERE/ubuntu-touch.config" droidian/ubuntu-touch.config
sed -i 's/^KERNEL_CONFIG_EXTRA_FRAGMENTS = .*/KERNEL_CONFIG_EXTRA_FRAGMENTS = container.config ubuntu-touch.config/' debian/kernel-info.mk
grep EXTRA_FRAGMENTS debian/kernel-info.mk
docker rm -f pacman-ut-kernel >/dev/null 2>&1 || true
docker run --rm --name pacman-ut-kernel -v $K/droidian.gpg:/etc/apt/trusted.gpg.d/droidian.gpg:ro -v $K/mobian.gpg:/etc/apt/trusted.gpg.d/mobian.gpg:ro -v $K/hybris-mobian.gpg:/etc/apt/trusted.gpg.d/hybris-mobian.gpg:ro -v $U/packages:/buildd -v $U/packages/sources:/buildd/sources quay.io/droidian/build-essential:trixie-amd64 bash -c '
set -e; export DEBIAN_FRONTEND=noninteractive
for i in 1 2 3; do apt-get -o Acquire::Retries=8 update -qq && apt-get -o Acquire::Retries=8 install -y -qq linux-packaging-snippets >/dev/null && break; sleep 20; done
cd /buildd/sources; rm -f debian/control; debian/rules debian/control; RELENG_HOST_ARCH=arm64 releng-build-package' > $U/kernel-build.log 2>&1
echo "build rc=$?"
