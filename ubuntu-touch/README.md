# Ubuntu Touch for the Nothing Phone (2a)

**State: in progress. Nothing here has booted on the phone. Do not flash it.**

Ubuntu Touch is where Lomiri runs. Droidian's packages have no plugin that lets Lomiri draw on Android graphics.

## What is here

- [`images/`](images/): the built kernel, not yet bootable as Ubuntu Touch.
- `kernel/ubuntu-touch.config`: the one change on top of the Droidian kernel, AppArmor.
- `kernel/build.sh`: builds that kernel in its own copy of the source on the build host.

## Still to do

1. Ubuntu Touch startup image (`initramfs-tools-halium`) in place of Droidian's.
2. Device overlay (display, modules, USB), based on the UBports Halium 13 MediaTek reference port.
3. System files (UBports 24.04 root filesystem and Android system image).
4. Check whether 5.15 needs extra AppArmor patches.
5. First boot, with Droidian ready to reinstall.
