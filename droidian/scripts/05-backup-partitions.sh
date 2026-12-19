#!/usr/bin/env bash
# 05-backup-partitions.sh — raw backups of every partition except userdata.
#
# Why: MediaTek keeps IMEI and radio calibration in nvram/nvdata/nvcfg/protect1/
# protect2. Losing them means no cellular, and no image from Nothing restores them.
# Do this BEFORE flashing anything, and again after you downgrade to Android 14.
#
# Needs: adb, and either recovery (OrangeFox) or booted Android with root (Magisk)
# granted to the shell. Recovery is better: nvdata/protect* are not mounted there.
# Default is dry-run (lists what it would copy). DRY_RUN=0 to copy.
# INCLUDE_SUPER=1 also copies 'super' (~9 GB).
# IDENTITY_ONLY=1 copies only the IMEI and calibration partitions (small and quick).
source "$(dirname "$0")/lib.sh"
banner_dry_run
need adb sha256sum

INCLUDE_SUPER="${INCLUDE_SUPER:-0}"
IDENTITY_ONLY="${IDENTITY_ONLY:-0}"
[[ -n "$(adb_state)" ]] || die "no adb device"
root_sh id 2>/dev/null | grep -q 'uid=0' || die "no root over adb"

stamp=$(date +%Y%m%d-%H%M%S)
build=$(adb shell getprop ro.build.display.id | tr -d '\r' | tr -c 'A-Za-z0-9._-' '_')
dest="$BACKUP_DIR/${stamp}_${build}"
run mkdir -p "$dest"

mapfile -t parts < <(root_sh "ls /dev/block/by-name" | tr -d '\r' | sort)
((${#parts[@]})) || die "could not list /dev/block/by-name"

skip_re='^(userdata|otp|sda|sdb|sdc|mmcblk0)$'
[[ "$INCLUDE_SUPER" == "1" ]] || skip_re='^(userdata|super|otp|sda|sdb|sdc|mmcblk0)$'

if [[ "$IDENTITY_ONLY" == "1" ]]; then
  mapfile -t parts < <(printf '%s\n' "${parts[@]}" | grep -xE 'nvram|nvdata|nvcfg|protect1|protect2|proinfo|persist')
  ((${#parts[@]} == 7)) || die "expected 7 identity partitions, found ${#parts[@]}"
fi

umask 077   # the images hold the IMEI
[[ "$DRY_RUN" != "0" ]] || chmod 700 "$dest"

# Which phone this is, as a hash: the installer checks it without the serial being kept.
if [[ "$DRY_RUN" == "0" ]]; then
  printf '%s' "$(adb get-serialno | tr -d '\r')" | sha256sum | cut -d' ' -f1 > "$dest/PHONE"
fi

for p in "${parts[@]}"; do
  if [[ "$p" =~ $skip_re ]]; then
    info "skip $p"
    continue
  fi
  out="$dest/$p.img"
  if [[ "$DRY_RUN" == "0" ]]; then
    printf '[copy] %s\n' "$p"
    root_out "dd if=/dev/block/by-name/$p bs=4M 2>/dev/null" > "$out"
    host_sum=$(sha256sum "$out" | cut -d' ' -f1)
    dev_sum=$(root_sh "sha256sum /dev/block/by-name/$p" | tr -d '\r' | cut -d' ' -f1)
    if [[ "$host_sum" == "$dev_sum" ]]; then
      echo "$host_sum  $p.img" >> "$dest/SHA256SUMS"
    else
      warn "checksum mismatch on $p — re-run before trusting this backup"
      echo "MISMATCH $p host=$host_sum dev=$dev_sum" >> "$dest/MISMATCHES"
    fi
  else
    printf '[dry ] would copy %s -> %s\n' "$p" "$out"
  fi
done

if [[ "$DRY_RUN" == "0" ]]; then
  [[ ! -f "$dest/MISMATCHES" ]] || die "backup NOT trustworthy, see $dest/MISMATCHES (re-run from recovery)"
  ok "backup written to $dest"
  info "Copy this folder off the mini PC too (second drive or cloud). The nv* and protect* images are irreplaceable."
fi
