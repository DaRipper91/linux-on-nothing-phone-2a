#!/usr/bin/env bash
# 40-flash.sh — the ONLY script that writes to the phone. Run it yourself, not an agent.
#
# Modes:
#   ./40-flash.sh kernel                  fastboot: boot + init_boot + vendor_boot + vbmeta
#                                         to FLASH_SLOT, then make that slot active
#   ./40-flash.sh rootfs <image>          fastboot: Droidian userdata image (WIPES userdata)
#   ./40-flash.sh restore <dir>           fastboot: put the backed-up images back on FLASH_SLOT
#   ./40-flash.sh restore-recovery <dir>  same, over adb from OrangeFox
# <dir> is a 05-backup-partitions.sh folder. "kernel" refuses to touch RECOVERY_SLOT.
#
# Default dry-run. DRY_RUN=0 to flash. Each real run asks you to type YES.
source "$(dirname "$0")/lib.sh"
banner_dry_run
mode="${1:-}"; arg="${2:-}"
[[ -n "$mode" ]] || die "usage: $0 kernel | rootfs <image> | restore <dir> | restore-recovery <dir>"

placeholder_check FLASH_SLOT RECOVERY_SLOT
[[ "$FLASH_SLOT" =~ ^[ab]$ ]] || die "FLASH_SLOT must be a or b, not '$FLASH_SLOT'"
[[ "$RECOVERY_SLOT" =~ ^(a|b|none)$ ]] || die "RECOVERY_SLOT must be a, b or none, not '$RECOVERY_SLOT'"

PARTS=(boot init_boot vendor_boot vbmeta)
IMAGES_DIR="$WORK_ROOT/images"

fb() { run fastboot "$@"; }

# All four images must exist and fit before the first write, so nothing stops halfway.
need_images() { # <prefix> <suffix>
  local p
  for p in "${PARTS[@]}"; do
    if [[ -s "$1$p$2" ]]; then check_size "$1$p$2" "$p"
    elif [[ "$DRY_RUN" == "0" ]]; then die "missing $1$p$2"
    fi
  done
}

# Make sure the right phone is on the other end.
check_fastboot() {
  need fastboot
  if [[ "$DRY_RUN" != "0" ]]; then
    printf '[dry ] would check the fastboot product\n'
    return 0
  fi
  [[ -n "$(fastboot devices)" ]] || die "no fastboot device"
  local product
  product=$(fastboot getvar product 2>&1 | awk -F': ' '/product:/{print $2}' | tr -d '\r')
  [[ "$product" == "$FASTBOOT_PRODUCT" ]] || die "fastboot product is '$product', expected '$FASTBOOT_PRODUCT' — refusing"
  ok "$product in fastboot"
}

case "$mode" in
  kernel)
    [[ "$FLASH_SLOT" != "$RECOVERY_SLOT" ]] \
      || die "FLASH_SLOT and RECOVERY_SLOT are both '$FLASH_SLOT' — this would erase your recovery"
    need_images "$IMAGES_DIR/" .img
    check_fastboot
    confirm "Flash Droidian kernel images to slot ${FLASH_SLOT} and make it active? That slot's OS and recovery are replaced."
    for p in boot init_boot vendor_boot; do
      fb flash "${p}_${FLASH_SLOT}" "$IMAGES_DIR/$p.img"
    done
    fb --disable-verity --disable-verification flash "vbmeta_${FLASH_SLOT}" "$IMAGES_DIR/vbmeta.img"
    fb set_active "$FLASH_SLOT"
    info "dtbo is left stock on purpose."
    info "Reboot with: fastboot reboot   — then watch 'dmesg -w' on the host for a USB network device."
    ;;
  rootfs)
    [[ -n "$arg" ]] || die "usage: $0 rootfs <droidian-userdata-image>"
    [[ -s "$arg" || "$DRY_RUN" != "0" ]] || die "image not found: $arg"
    check_fastboot
    confirm "ERASE userdata and flash $(basename "$arg")? All Android data is lost."
    fb flash userdata "$arg"
    ;;
  restore)
    [[ -n "$arg" ]] || die "usage: $0 restore <backup-dir from 05-backup-partitions.sh>"
    need_images "$arg/" "_${FLASH_SLOT}.img"
    check_fastboot
    confirm "Restore boot/init_boot/vendor_boot/vbmeta on slot ${FLASH_SLOT} from $arg?"
    for p in "${PARTS[@]}"; do
      fb flash "${p}_${FLASH_SLOT}" "$arg/${p}_${FLASH_SLOT}.img"
    done
    fb set_active "$FLASH_SLOT"
    ;;
  restore-recovery)
    [[ -n "$arg" ]] || die "usage: $0 restore-recovery <backup-dir from 05-backup-partitions.sh>"
    need adb sha256sum
    need_images "$arg/" "_${FLASH_SLOT}.img"
    if [[ "$DRY_RUN" == "0" ]]; then
      [[ "$(adb_state)" == "recovery" ]] || die "phone is not in recovery (adb get-state)"
      device=$(adb shell getprop ro.product.device | tr -d '\r')
      [[ "${device,,}" == *pacman* ]] || die "adb device is '$device', not Pacman — refusing"
    fi
    confirm "Write slot ${FLASH_SLOT} boot/init_boot/vendor_boot/vbmeta from $arg over adb?"
    for p in "${PARTS[@]}"; do
      src="$arg/${p}_${FLASH_SLOT}.img"; dev="/dev/block/by-name/${p}_${FLASH_SLOT}"
      run adb push "$src" "/tmp/$p.img"
      run adb shell "dd if=/tmp/$p.img of=$dev bs=4M && sync && rm /tmp/$p.img"
      if [[ "$DRY_RUN" == "0" ]]; then
        want=$(sha256sum "$src" | cut -d' ' -f1)
        got=$(adb shell "head -c $(stat -c %s "$src") $dev | sha256sum" | tr -d '\r' | cut -d' ' -f1)
        [[ "$want" == "$got" ]] || die "$dev does not match $src after writing. Do NOT reboot."
        ok "$dev verified"
      fi
    done
    info "Make the slot active in OrangeFox (Reboot menu -> Slot ${FLASH_SLOT^^}), then reboot."
    ;;
  *) die "unknown mode '$mode'" ;;
esac

ok "done ($mode)"
