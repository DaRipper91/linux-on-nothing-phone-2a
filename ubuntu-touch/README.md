# Ubuntu Touch for the Nothing Phone (2a)

**State: it boots to Lomiri (first on 2026-12-13), using Droidian's boot images. It is experimental and not a daily driver.**

> **Do not flash the boot images in [`images/`](images/).** They boot-looped. The cause isn't known.

## How it runs today

Droidian is installed first ([`../droidian/`](../droidian/)). Its `boot`, `init_boot` and `vendor_boot` stay on the phone, and only the system file on the data partition changes:

1. Move Droidian's `rootfs.img` aside (the Halium startup image picks it before anything else).
2. Put the Ubuntu Touch system image from the [releases page](https://github.com/DaRipper91/linux-on-nothing-phone-2a/releases) there as `ubuntu.img`.
3. Restart.

Keep a copy of Droidian's boot images and know how to flash them before you try this. The published system image predates the fixes listed below, so on a first boot expect a black logo until the `odm` fix is in place.

## Works after manual fixes

These results describe the repaired phone, not the attached release image in its unmodified state. The build scripts act directly and do not inherit Droidian host-script dry-run guards.

- Lomiri, touch, GPU (Mali), Wi-Fi, SSH over USB
- OpenStore and installing click apps (the clock must be right, or downloads fail)
- `apt`, after making the system image writable

## Does not work, or not tested

- **Sound** is switched off: the sound drivers aren't loaded.
- **Random reboots:** the charger driver (`aw32280_charger`) can panic the kernel shortly after boot.
- **Lag:** the display's vsync wait fails many times a second. Cause not proven.
- **No app confinement:** Droidian's kernel has no AppArmor, so apps are not sandboxed.
- **Waydroid** was tested with slow software rendering; its images, data and launchers were subsequently removed at the owner's request (the package is retained idle to preserve the `ubuntu-touch-android9plus` metapackage).
- Calls, mobile data, camera, Bluetooth and GPS are untested.
- On the first boot, some system files copied to the data partition came out filled with zeros (likely the reboot above, unproven).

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
