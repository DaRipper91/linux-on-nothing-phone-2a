# Shared hardware layer

Files that belong to the phone, not to any one distro. Everything here targets the
Nothing Phone (2a) with the Nothing OS 2.6 (Android 13) vendor partitions underneath.

| Path | What it is | Used by |
|---|---|---|
| `sparse/` | Module loader, `odm` mount, composer 2.3 overlay, modprobe rules, Wi-Fi services | Droidian, Sailfish, FuriOS |
| `wifi-up.sh` | Loads the Wi-Fi and Bluetooth drivers by hand | Droidian |
| `kernel/` | Kernel packaging, config fragments, module list and patches | every distro (one shared kernel) |
| `drivers/` | Prebuilt modules for `5.15.104-nothing-pacman` | every distro |
| `patches/` | Patches applied to the vendor driver sources | `32-build-mali.sh` |
| `fetch-android-rootfs.sh` | Gets the Android layer files from the official Droidian release, checked by checksum | Sailfish, FuriOS |
| `udev/70-droidian.rules` | Device permissions, copied from the test phone | Sailfish, FuriOS |
| `keys/` | Public signing keys for the build containers | the build scripts |

The build and flash scripts are still in [`../droidian/scripts`](../droidian/scripts).

**Not standalone yet.** `sailfish/prepare.sh` still takes its Android overlay from the Ubuntu
Touch port, and `arch/build-arch.sh` is run inside Ubuntu Touch. Neither rewritten `prepare.sh`
has been run on a phone.
Ubuntu Touch keeps its own, slightly different copies of the loader and Wi-Fi files in
`ubuntu-touch/port/overlay`; they have not been merged.

## Installer

[`installer/`](installer/) is the menu program that will install each distro.

## Requirements for the installer and standalone images

**Inputs**
- `android-rootfs.img` (Android 13, API 33, Halium 13) is too large for git.
  `common/fetch-android-rootfs.sh <dir>` takes it from the official Droidian 101.20261023 release and
  checks it. The result matched the file on the test phone (2026-12-19). The Sailfish and FuriOS
  scripts use it (not yet run); Arch does not.
- `drivers/mali/mali_kbase_mt6886.ko` must include `patches/mali-pid-namespace.patch`, or
  sandboxed apps (Sailfish's Camera and Weather) fail.

**Guards the installer must keep**
- `DRY_RUN=1` by default, and a typed `YES` before any write.
- `fastboot getvar product` must report `k6886v1_64`.
- `FLASH_SLOT` must differ from `RECOVERY_SLOT`.
- Refuse `preloader` and `lk`.
- Verify SHA-256 of everything copied to the phone before rebooting.

**Guards that stay on even with the fallback timers off**
- `01-readonly-partitions.rules`, and removal of the upstream partition flashers from the
  Sailfish and FuriOS images.
- The `halium-android-rootfs` lock on Sailfish.

**Boot safety**
- A standalone image has no other system to fall back to, so a crashing driver must not
  load automatically. One Sailfish boot on 2026-12-14 reset while the audio drivers were
  loading (the saved console log ends in `mt6886_afe`). `snd_soc_mt6886_afe`,
  `mt6886-mt6368`, `adsp_v1` and `adsp_v2` are blacklisted today (see `sparse/etc/modprobe.d/pacman.conf`),
  and `pacman-modules.sh` skips every audio module. By hand on 2026-12-15, `snd-soc-mtk-common` and
  `snd-soc-tfa98xx` loaded without trouble; the AFE and machine driver were not tried.
