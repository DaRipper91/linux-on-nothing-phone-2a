# Changelog (starter kit)

This is a port-starter repo, not a released ROM. Track meaningful kit changes here.

## Unreleased

- Ubuntu Touch first boot on a real 2a, using Droidian's boot images; boot fixes and optional tweaks added under `ubuntu-touch/`.
- Wi-Fi and Bluetooth drivers built; `pacman-wifi.service` loads them at boot.
- KDE Plasma Mobile option with button and keyboard patches.
- Master handbook; repository split into `droidian/` and `ubuntu-touch/`.
- First working screen and touch on a real 2a.
- Added the missing display modules to `modules.load`.
- Added `device/` (vendor overlay, odm mount, module loader service) and `scripts/55-device-fixes.sh`.
- Added `scripts/32-build-mali.sh` for the Mali GPU driver.
- Fixed `40-flash.sh`: fastboot rejected the vbmeta disable options.
- README redesigned with Signal Amber / Boot Trace Console theme, animated assets, and docs suite placeholders.
- Added docs index, architecture notes, build/flash guides, and agent/debug templates.

## 2026-12-12

- Added ROM/stock firmware download inventory.
- Added kernel checkers / aosp-kernel skill notes used by build team.
- Initial Droidian starter kit for Nothing Phone (2a) (`pacman`).
