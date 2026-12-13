# Ubuntu Touch images (2026-12-13, experimental)

> **These have never booted on a phone. Flashing them can leave your phone unusable, and switching to Ubuntu Touch erases what is on it.** Use them only if you know how to recover a MediaTek device.

| File | Goes to | What it is |
|---|---|---|
| `boot.img.xz` | `boot` | Kernel 5.15.104-nothing-pacman with AppArmor |
| `init_boot.img.xz` | `init_boot` | Halium startup image |
| `vendor_boot.img.xz` | `vendor_boot` | Early modules and device tree |
| `vbmeta.img.xz` | `vbmeta` | Verification off |
| `ubuntu.img.zst` ([release download](https://github.com/DaRipper91/linux-on-nothing-phone-2a/releases)) | the data partition, as `ubuntu.img` | Ubuntu Touch 24.04-1.x with Lomiri, the Halium 13 Android system and this phone's settings |

- **If Droidian is installed**, its `rootfs.img` on the data partition is picked first. It has to be moved or removed before Ubuntu Touch can start.
- **This is a debugging build:** USB debugging (ADB) accepts any computer without asking. Do not use it as an everyday system.

Built by [`../port/build.sh`](../port/build.sh). Kernel source: Nothing's tree plus [`../../droidian/kernel/patches`](../../droidian/kernel/patches) and [`../kernel/ubuntu-touch.config`](../kernel/ubuntu-touch.config). Check files with `sha256sum -c SHA256SUMS`.
