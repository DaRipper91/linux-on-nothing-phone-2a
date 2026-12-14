# Guide: flash, backup, recovery

This guide describes the numbered Droidian flash scripts, run from `droidian/`. Their dry-run/confirmation guards do not apply to direct phone commands or other distro preparation scripts. Read the [handbook](../HANDBOOK.md) for the manually tested rootfs-copy path; the adaptation-generated image path below remains unverified end to end.

## Golden rules

1. Backup before every risky step (`05-backup-partitions.sh`). Keep a second copy.
2. Keep `FLASH_SLOT` and `RECOVERY_SLOT` different.
3. Dry-run first. Read the printed commands.
4. Real flash = `DRY_RUN=0` + type `YES`.
5. Never write `preloader` or `lk`.

## Slot model

<p align="center">
  <img src="../assets/slots.svg" alt="A/B slot map showing Slot A for Droidian and Slot B preserving OrangeFox recovery" width="100%">
</p>

```text
SLOT A (example FLASH_SLOT)     -> Droidian boot/init_boot/vendor_boot/vbmeta
SLOT B (example RECOVERY_SLOT)  -> OrangeFox lives in vendor_boot_b; keep it
dtbo                            -> keep stock
super                           -> shared/stock unless you know why
userdata                         -> Droidian rootfs (flashing it wipes data)
```

## Backup

`45-flash-stock.sh undo` requires a verified `super.img`, but the default backup omits `super`. Add `INCLUDE_SUPER=1` for a full stock-undo backup (roughly 9 GB extra); confirm the file and checksums before relying on that route. Boot-set restore alone does not restore the stock system.

```bash
./scripts/05-backup-partitions.sh
INCLUDE_SUPER=1 DRY_RUN=0 ./scripts/05-backup-partitions.sh
```

## Stock downgrade (Nothing OS 2.6)

```bash
./scripts/45-flash-stock.sh os
DRY_RUN=0 ./scripts/45-flash-stock.sh os
# optional, only if needed:
DRY_RUN=0 ./scripts/45-flash-stock.sh firmware
# undo:
DRY_RUN=0 ./scripts/45-flash-stock.sh undo <backup-dir>
```

## Flash Droidian kernel

```bash
adb reboot bootloader
./scripts/40-flash.sh kernel
DRY_RUN=0 ./scripts/40-flash.sh kernel
fastboot reboot
```

## Flash Droidian rootfs (WIPES userdata)

```bash
DRY_RUN=0 ./scripts/40-flash.sh rootfs ~/droidian-pacman/adaptation/.../images/<image>
```

## Restore

<p align="center">
  <img src="../assets/recovery-matrix.svg" alt="Recovery and escape-hatch decision matrix" width="100%">
</p>

```bash
DRY_RUN=0 ./scripts/40-flash.sh restore <android14-backup-dir>
# from OrangeFox/adb recovery:
DRY_RUN=0 ./scripts/40-flash.sh restore-recovery <android14-backup-dir>
```

## Capture evidence

- Gate 1: host `dmesg -w`, `ip -br link`, `telnet 192.168.2.15`, save `dmesg`.
- Gate 2: `ssh droidian@10.15.19.82`.
- Gate 3: Phosh visible, touch works, note in `docs/DEVICE_NOTES.md`.
