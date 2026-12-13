#!/usr/bin/env bash
# 33-build-connsys.sh — build the Wi-Fi and Bluetooth drivers against the kernel from
# 30-build-kernel.sh. Both are needed for either radio: the chip is only calibrated
# once the Wi-Fi AND Bluetooth drivers have registered.
# Output: $WORK_ROOT/connsys/*.ko. Default dry-run. DRY_RUN=0 to act.
source "$(dirname "$0")/lib.sh"
banner_dry_run
need git "$CONTAINER_ENGINE"

[[ -s "$KERNEL_DIR/out/KERNEL_OBJ/Module.symvers" || "$DRY_RUN" != "0" ]] \
  || die "no built kernel in $KERNEL_DIR/out — run 30-build-kernel.sh first"
[[ -d "$MODULES_DIR/.git" ]] \
  || run git clone --depth 1 --single-branch -b "$MODULES_BRANCH" "$MODULES_UPSTREAM" "$MODULES_DIR"

work="$WORK_ROOT/connsys-build"
run rm -rf "$work"
run mkdir -p "$work/vendor/mediatek/kernel_modules"
run cp -a "$MODULES_DIR/connectivity" "$work/vendor/mediatek/kernel_modules/"

# Order matters: each step consumes the Module.symvers of the ones before it.
read -r -d '' BUILD <<'EOS' || true
set -e
export DEBIAN_FRONTEND=noninteractive
dpkg --add-architecture arm64
apt-get update -qq
apt-get -o Acquire::Retries=8 install -y -qq clang-android-14.0-r450784d binutils-aarch64-linux-gnu \
  gcc-aarch64-linux-gnu lz4 libelf-dev dwarves bc bison flex >/dev/null
export PATH=/usr/lib/llvm-android-14.0-r450784d/bin:$PATH
T=/connsys; C=$T/vendor/mediatek/kernel_modules/connectivity
K="O=/buildd/sources/out/KERNEL_OBJ ARCH=arm64 LLVM=1 CC=clang CROSS_COMPILE=aarch64-linux-gnu- CLANG_TRIPLE=aarch64-linux-gnu-"
common="KERNEL_OUT=/buildd/sources/out/KERNEL_OBJ TOP=$T srctree_top=$T TARGET_BOARD_PLATFORM=mt6886 MTK_PLATFORM=mt6886 TARGET_BUILD_VARIANT=user CONFIG_MTK_COMBO_CHIP_CONSYS_6886=y"
step() { local dir=$1; shift; make -j"$(nproc)" -C /buildd/sources M=$dir modules $K $common "$@"; }
step $C/conninfra
step $C/connfem KBUILD_EXTRA_SYMBOLS="$C/conninfra/Module.symvers"
step $C/wlan/adaptor/build/connac2x CONNAC_VER=2_0 MODULE_NAME=wmt_chrdev_wifi_connac2 KBUILD_EXTRA_SYMBOLS="$C/conninfra/Module.symvers"
step $C/wlan/core/gen4m CONFIG_MTK_COMBO_WIFI_HIF=axi MODULE_NAME=wlan_drv_gen4m_6886 MTK_COMBO_CHIP=CONNAC2X2_SOC7_0 WLAN_CHIP_ID=6886 MTK_ANDROID_WMT=y WIFI_IP_SET=1 MTK_ANDROID_EMI=y CONNAC_VER=2_0 MTK_WLAN_SERVICE=yes KBUILD_EXTRA_SYMBOLS="$C/conninfra/Module.symvers $C/connfem/Module.symvers $C/wlan/adaptor/build/connac2x/Module.symvers"
step $C/bt/mt66xx/btif BT_PLATFORM=6886 LOG_TAG="[BT]" KBUILD_EXTRA_SYMBOLS="$C/conninfra/Module.symvers $C/connfem/Module.symvers"
find $C -name "*.ko" -exec aarch64-linux-gnu-strip --strip-debug {} +
EOS

KEY_MOUNTS=()
for k in droidian mobian hybris-mobian; do
  KEY_MOUNTS+=(-v "$STARTER_ROOT/config/keys/$k.gpg:/etc/apt/trusted.gpg.d/$k.gpg:ro")
done
run "$CONTAINER_ENGINE" run --rm "${KEY_MOUNTS[@]}" \
  -v "$work:/connsys" -v "$KERNEL_DIR:/buildd/sources" \
  "$BUILD_IMAGE" bash -c "$BUILD"

[[ "$DRY_RUN" == "0" ]] || { ok "dry run done"; exit 0; }
mkdir -p "$WORK_ROOT/connsys"
find "$work" -name '*.ko' -exec cp -v {} "$WORK_ROOT/connsys/" \;
[[ -s "$WORK_ROOT/connsys/wlan_drv_gen4m_6886.ko" ]] || die "the Wi-Fi driver was not built"
ok "Wi-Fi and Bluetooth modules in $WORK_ROOT/connsys"
