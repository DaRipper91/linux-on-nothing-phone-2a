# Ubuntu Touch for the Nothing Phone (2a)

**State: in progress. Nothing here has booted on the phone. Do not flash it.**

Ubuntu Touch is where Lomiri runs. Droidian's packages have no plugin that lets Lomiri draw on Android graphics.

## What is here

- [`images/`](images/): the boot images. The system image is on the [releases page](https://github.com/DaRipper91/linux-on-nothing-phone-2a/releases).
- [`port/`](port/): this phone's settings and the script that builds the images.
- `kernel/`: the AppArmor kernel setting and the kernel build script.

## Still to do

1. First boot, with Droidian ready to reinstall.
2. Check whether 5.15 needs extra AppArmor patches.
3. Display, touch, Wi-Fi and modem on a real boot.
