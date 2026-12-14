#!/usr/bin/env bash
# 20-inspect-stock.sh — pull the facts the kernel packaging needs from stock firmware.
#
# Two sources:
#   A. The running phone (Android 14, rooted): /proc/config.gz, /proc/cmdline,
#      vendor_dlkm / vendor module lists, uname.
#   B. The stock fastboot ROM images in $STOCK_FIRMWARE_DIR: boot, init_boot,
#      vendor_boot, dtbo — unpacked inside the Droidian build container.
#
# Writes everything to $STOCK_DIR and a summary to $STOCK_DIR/REPORT.md.
# Read-only for the phone. Default dry-run; DRY_RUN=0 to actually pull/unpack.
source "$(dirname "$0")/lib.sh"
banner_dry_run
need adb "$CONTAINER_ENGINE"
placeholder_check STOCK_FIRMWARE_DIR

run mkdir -p "$STOCK_DIR/device" "$STOCK_DIR/images"

# A. From the running phone ---------------------------------------------------
if adb get-state >/dev/null 2>&1; then
  info "pulling facts from the running phone"
  if [[ "$DRY_RUN" == "0" ]]; then
    adb exec-out 'su -c "cat /proc/config.gz"' > "$STOCK_DIR/device/config.gz"
    gunzip -f "$STOCK_DIR/device/config.gz" && mv "$STOCK_DIR/device/config" "$STOCK_DIR/device/stock.config"
    adb exec-out 'su -c "cat /proc/cmdline"'                    > "$STOCK_DIR/device/cmdline.txt"
    adb exec-out 'uname -a'                                       > "$STOCK_DIR/device/uname.txt"
    adb exec-out 'su -c "cat /vendor_dlkm/lib/modules/modules.load 2>/dev/null"' > "$STOCK_DIR/device/vendor_dlkm.modules.load"
    adb exec-out 'su -c "ls /vendor_dlkm/lib/modules /vendor/lib/modules 2>/dev/null"' > "$STOCK_DIR/device/vendor_modules.ls"
    adb exec-out 'su -c "cat /proc/modules"'                     > "$STOCK_DIR/device/proc_modules.txt"
    adb exec-out 'getprop'                                         > "$STOCK_DIR/device/getprop.txt"
    ok "device facts saved in $STOCK_DIR/device"
  else
    printf '[dry ] would pull /proc/config.gz, /proc/cmdline, uname, module lists, getprop\n'
  fi
else
  warn "no adb device — skipping part A (boot stock Android 14 and re-run for full results)"
fi

# B. Unpack stock images in the build container -------------------------------
for img in boot init_boot vendor_boot dtbo vbmeta; do
  if [[ -f "$STOCK_FIRMWARE_DIR/$img.img" ]]; then
    run cp -v "$STOCK_FIRMWARE_DIR/$img.img" "$STOCK_DIR/images/$img.img"
  else
    warn "$img.img not found in STOCK_FIRMWARE_DIR"
  fi
done

read -r -d '' UNPACK <<'EOS' || true
set -e
apt-get update -qq
apt-get install -y -qq mkbootimg device-tree-compiler lz4 cpio gzip file >/dev/null
UNPACK_TOOL=$(command -v unpack_bootimg || command -v unpackbootimg || true)
[ -n "$UNPACK_TOOL" ] || { echo "no unpack_bootimg in container"; exit 1; }
cd /stock/images
for img in boot init_boot vendor_boot; do
  [ -f "$img.img" ] || continue
  mkdir -p "/stock/unpacked/$img"
  "$UNPACK_TOOL" --boot_img "$img.img" --out "/stock/unpacked/$img" --format=mkbootimg \
     > "/stock/unpacked/$img/mkbootimg_args.txt" 2>&1 || true
  "$UNPACK_TOOL" --boot_img "$img.img" --out "/stock/unpacked/$img" \
     > "/stock/unpacked/$img/header.txt" 2>&1 || true
done
# vendor ramdisk -> module list
cd /stock/unpacked/vendor_boot
for rd in vendor_ramdisk*; do
  [ -f "$rd" ] || continue
  mkdir -p "rd_$rd" && cd "rd_$rd"
  case "$(file -b "../$rd")" in
    *LZ4*)  lz4 -dc "../$rd" | cpio -idm 2>/dev/null ;;
    *gzip*) gzip -dc "../$rd" | cpio -idm 2>/dev/null ;;
    *)      cpio -idm < "../$rd" 2>/dev/null ;;
  esac
  cd ..
done
find . -name 'modules.load*' -path '*lib/modules*' -exec sh -c 'for f; do echo "== $f"; cat "$f"; done' _ {} + \
  > /stock/vendor_ramdisk.modules.load.txt || true
# DTBs -> source for comparison
for d in /stock/unpacked/vendor_boot/dtb /stock/unpacked/boot/dtb; do
  [ -f "$d" ] && dtc -I dtb -O dts -o "$d.dts" "$d" 2>/dev/null || true
done
EOS

if [[ "$DRY_RUN" == "0" ]]; then
  "$CONTAINER_ENGINE" run --rm -v "$STOCK_DIR:/stock" "$BUILD_IMAGE" bash -c "$UNPACK"
else
  printf '[dry ] would unpack boot/init_boot/vendor_boot in %s\n' "$BUILD_IMAGE"
fi

# Report ----------------------------------------------------------------------
if [[ "$DRY_RUN" == "0" ]]; then
  r="$STOCK_DIR/REPORT.md"
  {
    echo "# Stock inspection report — $(date -Iseconds)"
    echo; echo "## uname"; cat "$STOCK_DIR/device/uname.txt" 2>/dev/null || echo "(not pulled)"
    echo; echo "## /proc/cmdline"; cat "$STOCK_DIR/device/cmdline.txt" 2>/dev/null || echo "(not pulled)"
    for img in boot init_boot vendor_boot; do
      echo; echo "## $img header"
      cat "$STOCK_DIR/unpacked/$img/header.txt" 2>/dev/null || echo "(not unpacked)"
    done
    echo; echo "## vendor_boot ramdisk modules.load (candidate for common/kernel/droidian/modules.load)"
    cat "$STOCK_DIR/vendor_ramdisk.modules.load.txt" 2>/dev/null || echo "(none found)"
  } > "$r"
  ok "report: $r"
  info "Next: compare header values with debian/kernel-info.mk; diff stock.config against the built .config (see AGENT_BRIEF.md task K3)."
fi
