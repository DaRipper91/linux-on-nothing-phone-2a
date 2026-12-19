# Changelog

This is an experimental multi-distro port kit, not a validated daily-driver ROM. Historical entries describe changes at the time; current status is in [Device-Distro Map](../DEVICE_DISTRO_MAP.md).

## 2026-12-19

- Camera photos work on the installed system (front and rear) after moving the sensor hub and autofocus fixes into `common/sparse`. Video recording still freezes.
- Wi-Fi came back by itself after restarts.
- `install.sh` also turns off `ofono` and repairs `lxc-net`; no failed services after a restart. No calls, texts or mobile data.
- The installer waits for the bootloader after flashing stock; `fastboot getvar` calls have a time limit.
- Sailfish and FuriOS preparation no longer needs a parked Droidian install (not yet run on a phone).
- Added a testing guide for outside testers.

## 2026-12-14

- Moved the files every distro shares into `common/` (`sparse/`, `wifi-up.sh`, `kernel/`, `drivers/`, `patches/`, `keys/`). No change in behaviour; the sibling distro scripts still read some files from a parked Droidian image.
- Published experimental distro release posts: Droidian driver modules; Ubuntu Touch rootfs and historical boot artifacts; source-only Sailfish, FuriOS and paused Arch builds.
- Sailfish display, touch, USB SSH and Wi-Fi including restart demonstrated; sensor service disabled and Android-rootfs package locked after display regression.
- FuriOS Phosh/display/touch/Wi-Fi demonstrated after stripping upstream flashing programs; telephony, sound and rotation unavailable.
- Sailfish photos (front and rear) and Weather city search working after fixes in `../common/patches/mali-pid-namespace.patch` and `sailfish/fixes/`; video recording and Bluetooth still fail. Published binaries predate the fixes.
- Arch native boot and USB SSH demonstrated; direct panel color test works, desktop/login display unresolved and development paused.
- Reconciled documentation with the current patches, selected screenshot evidence and release-artifact limitations. Current complete rebuilds remain unverified.

## 2026-12-13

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
