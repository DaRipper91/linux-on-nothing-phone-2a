#!/usr/bin/env bash
# 00-preflight.sh — check the build host and the phone before touching anything.
# Read-only. Safe to run any time, phone connected over adb (booted Android).
source "$(dirname "$0")/lib.sh"

info "Host checks"
need git "$CONTAINER_ENGINE" adb fastboot python3 sha256sum
ok "host tools present"

free_gb=$(df -BG --output=avail "$HOME" | tail -1 | tr -dc '0-9')
if (( free_gb < 60 )); then
  warn "only ${free_gb}G free under \$HOME — kernel + rootfs builds want ~60G"
else
  ok "${free_gb}G free under \$HOME"
fi

if "$CONTAINER_ENGINE" info >/dev/null 2>&1; then
  ok "$CONTAINER_ENGINE daemon reachable"
else
  die "$CONTAINER_ENGINE not usable by this user (start the service / add yourself to the docker group)"
fi

info "Phone checks (adb)"
adb get-state >/dev/null 2>&1 || die "no adb device. Boot Android, enable USB debugging, run 'adb devices'"

prop() { adb shell getprop "$1" | tr -d '\r'; }
android=$(prop ro.build.version.release)
display=$(prop ro.build.display.id)
manuf=$(prop ro.product.vendor.manufacturer)
model=$(prop ro.product.vendor.model)
device=$(prop ro.product.vendor.device)
slot=$(prop ro.boot.slot_suffix)
vbstate=$(prop ro.boot.verifiedbootstate)
vndk=$(prop ro.vendor.build.version.sdk)

printf '  %-28s %s\n' \
  "Android release"            "$android" \
  "Build"                      "$display" \
  "Vendor manufacturer/model"  "$manuf / $model" \
  "Vendor device"              "$device" \
  "Vendor API level"           "$vndk" \
  "Active slot"                "$slot" \
  "Verified boot state"        "$vbstate"

[[ "$vbstate" == "orange" ]] && ok "bootloader unlocked (orange state)" \
  || warn "verified boot state is '$vbstate' — expected 'orange' (unlocked)"

if [[ "$vndk" == "$DROIDIAN_API" ]]; then
  ok "vendor API $vndk matches DROIDIAN_API=$DROIDIAN_API"
else
  warn "vendor API is $vndk but Droidian target is $DROIDIAN_API."
  warn "You need the Nothing OS 2.6 firmware underneath. See SETUP_GUIDE.md step 3."
fi

if adb shell 'su -c id' 2>/dev/null | grep -q 'uid=0'; then
  ok "root shell available (needed for partition backups)"
else
  warn "su not available over adb — grant shell root in Magisk before step 1"
fi

info "Record these values in docs/DEVICE_NOTES.md (manufacturer/model feed FLASH_INFO_* in kernel-info.mk)."
