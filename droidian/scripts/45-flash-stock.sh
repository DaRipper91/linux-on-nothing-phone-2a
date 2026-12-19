#!/usr/bin/env bash
# 45-flash-stock.sh — put stock firmware under Droidian, leaving preloader and lk alone.
# WRITES TO THE PHONE. Run it yourself, not an agent. Start in bootloader fastboot.
#
#   ./45-flash-stock.sh os              stage 1: boot set, vbmeta, logical partitions (WIPES userdata)
#   ./45-flash-stock.sh firmware        stage 2, optional: modem, tee, gz, ... (riskier, see below)
#   ./45-flash-stock.sh undo <backup>   put slot a and super back from a 05-backup-partitions.sh folder
#
# Only slot a is written. Slot b keeps the rescue recovery. The exception is super,
# which both slots share: os and undo replace it.
#
# preloader and lk are never written, so fastboot stays reachable. Stage 2 puts older
# firmware under that newer preloader. Nobody has tested that mix on the 2a: run stage 1,
# boot, and do stage 2 only if something (modem, Wi-Fi, camera) needs it.
#
# Images come from STOCK_FIRMWARE_DIR, which must hold a SHA256SUMS file.
# Default dry-run. DRY_RUN=0 to flash. Each real run asks you to type YES.
source "$(dirname "$0")/lib.sh"
banner_dry_run
mode="${1:-}"; arg="${2:-}"
usage="usage: $0 os | firmware | undo <backup-dir>"

SLOT=a
BOOT_PARTS=(boot dtbo init_boot vendor_boot)
VBMETA_PARTS=(vbmeta vbmeta_system vbmeta_vendor)
LOGICAL=(odm_dlkm odm vendor_dlkm product vendor system_dlkm system_ext system)
# The stock flasher also writes lk and preloader here. Deliberately absent.
FIRMWARE=(apusys audio_dsp ccu connsys_bt connsys_gnss connsys_wifi dpm gpueb gz logo
          mcf_ota mcupm md1img mvpu_algo pi_img scp spmfw sspm tee vcp)

[[ "${RECOVERY_SLOT:-}" != "$SLOT" ]] || die "RECOVERY_SLOT is '$SLOT', the slot this script writes — refusing"

# Every write goes through here, so a bad list can never reach the bootloader.
fb() {
  local a
  for a in "$@"; do
    case "$a" in preloader*|lk|lk_[ab]) die "refusing to touch '$a'" ;; esac
  done
  run fastboot "$@"
}

getvar() { fastboot getvar "$1" 2>&1 | awk -F': ' -v k="$1" '$1 ~ k"$" {print $2; exit}' | tr -d '\r'; }

check_fastboot() {
  need fastboot
  if [[ "$DRY_RUN" != "0" ]]; then
    printf '[dry ] would check: product, unlocked, bootloader (not fastbootd)\n'
    return 0
  fi
  [[ -n "$(fastboot devices)" ]] || die "no fastboot device (power off, then hold Volume Down + Power)"
  local product; product=$(getvar product)
  [[ "$product" == "$FASTBOOT_PRODUCT" ]] || die "fastboot product is '$product', expected '$FASTBOOT_PRODUCT' — refusing"
  [[ "$(getvar is-userspace)" != "yes" ]] || die "phone is in fastbootd; run: fastboot reboot bootloader"
  [[ "$(getvar unlocked)" == "yes" ]] || die "bootloader is not unlocked"
  ok "$product, unlocked, in bootloader"
}

verify() { # <dir> <file>...
  local dir="$1" f; shift
  [[ -f "$dir/SHA256SUMS" ]] || die "no SHA256SUMS in $dir"
  info "checking $# images in $dir"
  for f in "$@"; do
    [[ -s "$dir/$f" ]] || die "missing $dir/$f"
    # Exact name match; sha256sum writes "<hash>  name" or "<hash> *name".
    awk -v f="$f" '{n=$2; sub(/^\*/,"",n); sub(/^\.\//,"",n)} n==f' "$dir/SHA256SUMS" \
      | (cd "$dir" && sha256sum -c --status -) || die "checksum failed or not listed: $f"
  done
  ok "checksums match"
}

wipe_data() { fb erase userdata; fb erase metadata; }

case "$mode" in
  os)
    placeholder_check STOCK_FIRMWARE_DIR
    dir="$STOCK_FIRMWARE_DIR"
    files=()
    for p in "${BOOT_PARTS[@]}" "${VBMETA_PARTS[@]}" "${LOGICAL[@]}"; do files+=("$p.img"); done
    verify "$dir" "${files[@]}"
    check_fastboot
    confirm "ERASE all data on the phone and flash $(basename "$dir") to slot $SLOT?"
    fb set_active "$SLOT"
    wipe_data
    for p in "${BOOT_PARTS[@]}" "${VBMETA_PARTS[@]}"; do fb flash "${p}_$SLOT" "$dir/$p.img"; done
    fb reboot fastboot
    if [[ "$DRY_RUN" == "0" ]]; then
      info "waiting for fastbootd"
      for ((i = 0; i < 60; i++)); do
        [[ -n "$(fastboot devices)" && "$(getvar is-userspace)" == "yes" ]] && break
        sleep 2
      done
      [[ "$(getvar is-userspace)" == "yes" ]] \
        || die "fastbootd did not start. Hold Volume Down + Power for the bootloader, then: $0 undo <backup-dir>"
    fi
    # Same sequence as the stock flasher: empty both slots' logical partitions, then fill slot a.
    for p in "${LOGICAL[@]}"; do
      for s in a b; do
        fb delete-logical-partition "${p}_${s}-cow" || true   # usually absent
        fb delete-logical-partition "${p}_${s}" || true
      done
    done
    for p in "${LOGICAL[@]}"; do
      for s in a b; do fb create-logical-partition "${p}_${s}" 1; done
    done
    for p in "${LOGICAL[@]}"; do fb flash "${p}_$SLOT" "$dir/$p.img"; done
    fb reboot bootloader
    wait_for_bootloader
    info "Next: 'fastboot reboot' and let Android set up. Check calls, Wi-Fi, camera."
    ;;
  firmware)
    placeholder_check STOCK_FIRMWARE_DIR
    dir="$STOCK_FIRMWARE_DIR"
    files=(); for p in "${FIRMWARE[@]}"; do files+=("$p.img"); done
    verify "$dir" "${files[@]}"
    check_fastboot
    confirm "Flash OLDER firmware to slot $SLOT under the newer preloader/lk? Untested: it may not boot."
    for p in "${FIRMWARE[@]}"; do fb flash "${p}_$SLOT" "$dir/$p.img"; done
    info "If it won't boot: Volume Down + Power, then: $0 undo <backup-dir>"
    ;;
  undo)
    [[ -n "$arg" ]] || die "$usage"
    files=(super.img)
    for p in "${BOOT_PARTS[@]}" "${VBMETA_PARTS[@]}" "${FIRMWARE[@]}"; do files+=("${p}_$SLOT.img"); done
    verify "$arg" "${files[@]}"
    check_fastboot
    confirm "ERASE data and restore slot $SLOT plus super from $arg?"
    fb set_active "$SLOT"
    for p in "${BOOT_PARTS[@]}" "${VBMETA_PARTS[@]}" "${FIRMWARE[@]}"; do
      fb flash "${p}_$SLOT" "$arg/${p}_$SLOT.img"
    done
    fb flash super "$arg/super.img"
    wipe_data
    info "Reboot with: fastboot reboot"
    ;;
  *) die "$usage" ;;
esac

ok "done ($mode)"
