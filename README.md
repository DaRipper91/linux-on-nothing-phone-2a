# pacman-droidian-starter

A starter kit for porting **Droidian** to the **Nothing Phone (2a)** (codename `pacman`), with **Fedora** in a distrobox container on top.

## What runs where

```
┌──────────────────────────────────────────────┐
│  Fedora (distrobox, dnf, your apps)          │  phase 4
├──────────────────────────────────────────────┤
│  Droidian: Debian trixie + Phosh             │  rootfs in userdata
│  libhybris ↔ Halium container (Android HALs) │
├──────────────────────────────────────────────┤
│  Our kernel: Nothing 5.15 GKI + Halium cfg   │  boot / init_boot / vendor_boot
├──────────────────────────────────────────────┤
│  Stock Android 14 vendor (Nothing OS 2.6)    │  vendor, vendor_dlkm, dtbo (untouched)
└──────────────────────────────────────────────┘
```

## Phases

1. **Kernel:** build Nothing's kernel with Halium options and boot it (Gate 1).
2. **Rootfs:** adaptation package plus a Droidian image, then boot to ssh and Phosh (Gates 2–3).
3. **Hardware:** modules and adaptation files, one subsystem at a time.
4. **Fedora:** distrobox on the phone.

Start with **SETUP_GUIDE.md**. **FILE_GUIDE.md** says what every file is for. **AGENT_BRIEF.md** is what you give opencode or Claude Code.

## Known facts this kit is built on (checked Dec 2026)

- Nothing publishes the 2a kernel at `NothingOSS/android_kernel_5.15_nothing_mt6886`. Branch `mt6886/Pacman/t` is the Android 14 line (5.15.104, android13-5.15, clang r450784e). The out-of-tree modules repo uses the same branch names.
- Droidian's `adaptation-hybris` stops at `api34`. Nothing OS 2.6 (Android 14 system, Android 13 vendor, VNDK 33) sits underneath, so this kit targets `api33`.
- `droidian-devices/common_fragments` has no 5.15 branch. This kit starts from `5.10-android-common` and checks the merge (task K2).
- `linux-packaging-snippets` supports header v4, `init_boot` (`DEVICE_HAS_INIT_BOOT`) and generated `vendor_boot` images with a module list.
- The mkbootimg values come from the LineageOS `Nothing-2A/android_device_nothing_Aerodactyl` tree (lineage-22.2). They're marked `[VERIFY]` until checked against your stock images.
