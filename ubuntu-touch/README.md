# Ubuntu Touch for the Nothing Phone (2a)

**Experimental, not a daily driver. It uses Droidian's boot images.**

> **Do not flash the boot images in [`images/`](images/).** They boot-looped. The cause isn't known.

## How it runs today

Droidian is installed first ([`../droidian/`](../droidian/)). Its `boot`, `init_boot` and `vendor_boot` stay on the phone, and only the system file on the data partition changes:

1. Move Droidian's `rootfs.img` aside (the Halium startup image picks it before anything else).
2. Put the Ubuntu Touch system image from the [releases page](https://github.com/DaRipper91/nothing-2a-linux/releases) there as `ubuntu.img`.
3. Restart.

Keep a copy of [Droidian's boot images](https://github.com/DaRipper91/nothing-2a-linux/releases/tag/droidian-kernel-20261214) and know how to flash them before you try this. The published system image predates the fixes listed below, so on a first boot expect a black logo until the `odm` fix is in place.

## Status

What works, what is broken and what is left: [Device-Distro Map](../DEVICE_DISTRO_MAP.md#3-ubuntu-touch).

The build scripts act directly; they do not have the Droidian scripts' dry-run guard.

## Fixes now in the build overlay

Each was applied by hand on the phone and worked there. **The image has not been rebuilt from `build.sh` with them yet.**

- Mount Android's `odm` partition before the container starts (without it: black logo).
- Turn off the audio services and the MediaTek USB gadget service, which crash-looped.
- Give the Lomiri shell longer to start.

## What is here

- [`images/`](images/): boot images (see the warning) and checksums.
- [`port/`](port/): this phone's settings and the script that builds the images.
- [`tweaks/`](tweaks/): optional screen fit, writable system, and an update picker.
- `kernel/`: the AppArmor kernel setting and the kernel build script.
