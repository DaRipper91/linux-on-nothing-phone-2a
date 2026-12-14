#!/usr/bin/env bash
# 32-build-mali.sh — build the Mali GPU driver against the kernel from 30-build-kernel.sh.
# Without it the phone has no /dev/mali0 and the screen stays black.
# Output: $WORK_ROOT/mali/*.ko. Default dry-run. DRY_RUN=0 to act.
source "$(dirname "$0")/lib.sh"
banner_dry_run
need git "$CONTAINER_ENGINE"

[[ -s "$KERNEL_DIR/out/KERNEL_OBJ/Module.symvers" || "$DRY_RUN" != "0" ]] \
  || die "no built kernel in $KERNEL_DIR/out — run 30-build-kernel.sh first"
[[ -d "$MODULES_DIR/.git" ]] \
  || run git clone --depth 1 --single-branch -b "$MODULES_BRANCH" "$MODULES_UPSTREAM" "$MODULES_DIR"

work="$WORK_ROOT/mali-build"
run rm -rf "$work"
run cp -a "$MODULES_DIR/gpu" "$work"
# Without this, sandboxed apps (Sailjail, Flatpak) cannot create a GPU context.
run patch -d "$work" -p1 -i "$STARTER_ROOT/patches/mali-pid-namespace.patch"

# Only mt6886: the makefile's mt6835 and mt6985 targets are symlinks to the same
# folder, so building all three in parallel fails.
read -r -d '' BUILD <<'EOS' || true
set -e
export DEBIAN_FRONTEND=noninteractive
CL=/usr/lib/llvm-android-14.0-r450784d/bin
dpkg --add-architecture arm64
apt-get update -qq
apt-get -o Acquire::Retries=8 install -y -qq clang-android-14.0-r450784d binutils-aarch64-linux-gnu \
  gcc-aarch64-linux-gnu lz4 libelf-dev dwarves bc bison flex >/dev/null
export PATH=$CL:$PATH
cd /mali
make -j"$(nproc)" PARAMS=mali,mt6886,mali_valhall,mali-r38p1,mali_valhall_r38p1_mt6886 M=/mali \
  KERNEL_SRC=/buildd/sources \
  KBUILD_OPTIONS="O=/buildd/sources/out/KERNEL_OBJ ARCH=arm64 LLVM=1 CC=clang CROSS_COMPILE=aarch64-linux-gnu- CLANG_TRIPLE=aarch64-linux-gnu-"
for f in $(find /mali -name "*.ko"); do aarch64-linux-gnu-strip --strip-debug "$f"; done
EOS

KEY_MOUNTS=()
for k in droidian mobian hybris-mobian; do
  KEY_MOUNTS+=(-v "$STARTER_ROOT/config/keys/$k.gpg:/etc/apt/trusted.gpg.d/$k.gpg:ro")
done
run "$CONTAINER_ENGINE" run --rm "${KEY_MOUNTS[@]}" \
  -v "$work:/mali" -v "$KERNEL_DIR:/buildd/sources" \
  "$BUILD_IMAGE" bash -c "$BUILD"

[[ "$DRY_RUN" == "0" ]] || { ok "dry run done"; exit 0; }
mkdir -p "$WORK_ROOT/mali"
find "$work" -name '*.ko' -exec cp -v {} "$WORK_ROOT/mali/" \;
[[ -s "$WORK_ROOT/mali/mali_kbase_mt6886.ko" ]] || die "mali_kbase_mt6886.ko was not built"
ok "GPU modules in $WORK_ROOT/mali"
