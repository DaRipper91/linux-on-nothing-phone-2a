#!/usr/bin/env bash
# Shared helpers. Sourced by every script; not run directly.
set -euo pipefail

STARTER_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
# shellcheck source=../config/pacman.env
source "$STARTER_ROOT/config/pacman.env"
# Hardware layer every distro shares: kernel inputs, drivers, device files, build keys.
COMMON_ROOT="$(cd "$STARTER_ROOT/../common" && pwd)"

c_red=$'\e[31m'; c_grn=$'\e[32m'; c_ylw=$'\e[33m'; c_cyn=$'\e[36m'; c_off=$'\e[0m'
info()  { printf '%s[info]%s %s\n'  "$c_cyn" "$c_off" "$*"; }
ok()    { printf '%s[ ok ]%s %s\n'  "$c_grn" "$c_off" "$*"; }
warn()  { printf '%s[warn]%s %s\n'  "$c_ylw" "$c_off" "$*" >&2; }
die()   { printf '%s[fail]%s %s\n'  "$c_red" "$c_off" "$*" >&2; exit 1; }

# run: print the command; execute it only when DRY_RUN=0.
run() {
  if [[ "$DRY_RUN" == "0" ]]; then
    printf '%s[run ]%s %s\n' "$c_grn" "$c_off" "$*"
    "$@"
  else
    printf '%s[dry ]%s %s\n' "$c_ylw" "$c_off" "$*"
  fi
}

banner_dry_run() {
  if [[ "$DRY_RUN" != "0" ]]; then
    warn "DRY RUN — nothing will change. Re-run with DRY_RUN=0 to act."
  fi
}

need() {
  local missing=()
  for tool in "$@"; do command -v "$tool" >/dev/null 2>&1 || missing+=("$tool"); done
  ((${#missing[@]} == 0)) || die "missing tools: ${missing[*]}"
}

placeholder_check() {
  # Fail if any listed variable still holds a <PLACEHOLDER ...> value.
  local bad=()
  for var in "$@"; do [[ "${!var}" == *"<PLACEHOLDER"* ]] && bad+=("$var"); done
  ((${#bad[@]} == 0)) || die "fill these in config/pacman.env first: ${bad[*]}"
}

# check_size <image> <partition> — refuse an image its partition cannot hold.
check_size() {
  local var="PART_SIZE_$2" size
  size=$(stat -c %s "$1")
  ((size <= ${!var})) || die "$1 is $size bytes; the $2 partition holds ${!var}"
}

confirm() {
  # confirm "question" — require typing the word YES. Skipped in dry-run.
  [[ "$DRY_RUN" != "0" ]] && return 0
  local answer
  read -r -p "$1 Type YES to continue: " answer
  [[ "$answer" == "YES" ]] || die "aborted"
}

# Root shell on the phone. Recovery's adb is already root; booted Android needs su.
# Pass one command string with no single quotes in it.
adb_state() { adb get-state 2>/dev/null || true; }
root_sh()   { if [[ "$(adb_state)" == "recovery" ]]; then adb shell "$1"; else adb shell "su -c '$1'"; fi; }
root_out()  { if [[ "$(adb_state)" == "recovery" ]]; then adb exec-out "$1"; else adb exec-out "su -c '$1'"; fi; }

# fb_getvar <name> — print a fastboot variable, empty if unreported. Gives up after
# GETVAR_TIMEOUT (10s), because getvar blocks when no device is there.
fb_getvar() {
  timeout "${GETVAR_TIMEOUT:-10}" fastboot getvar "$1" 2>&1 \
    | awk -F': ' -v k="$1" '$1 ~ k"$" {print $2; exit}' | tr -d '\r' || true
}

# wait_for_bootloader [attempts] [interval] — after a reboot, wait until fastboot shows a
# device that is in the bootloader (is-userspace is not "yes"). Default limit 60 * 2s.
# getvar blocks if the phone vanishes, so it is cut off after GETVAR_TIMEOUT (10s).
# Does nothing in dry-run.
wait_for_bootloader() {
  local tries="${1:-60}" interval="${2:-2}" i userspace reply rc start=$SECONDS last="no fastboot device seen"
  if [[ "${DRY_RUN:-1}" != "0" ]]; then
    info "dry run: not waiting for the phone to come back in the bootloader"
    return 0
  fi
  need fastboot
  for ((i = 0; i < tries; i++)); do
    if [[ -n "$(fastboot devices 2>/dev/null || true)" ]]; then
      rc=0
      reply="$(timeout "${GETVAR_TIMEOUT:-10}" fastboot getvar is-userspace 2>&1)" || rc=$?
      userspace="$(awk -F': ' '$1 ~ /is-userspace$/ {print $2; exit}' <<<"$reply" | tr -d '\r')"
      # An empty answer can also mean the phone dropped off, so check it is still there.
      if ((rc == 124)); then
        last="fastboot getvar did not answer"
      elif [[ "$userspace" == "yes" ]]; then
        last="phone is still in fastbootd (is-userspace: yes)"
      elif [[ -n "$userspace" || -n "$(fastboot devices 2>/dev/null || true)" ]]; then
        ok "fastboot: phone is in the bootloader"
        return 0
      else
        last="phone disconnected while being checked"
      fi
    else
      last="no fastboot device seen"
    fi
    if ((i + 1 < tries)); then sleep "$interval"; fi
  done
  die "timed out after $((SECONDS - start))s waiting for the bootloader: $last. Hold Volume Down + Power, then retry."
}
