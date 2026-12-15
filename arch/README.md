# Arch Linux ARM on the Nothing Phone (2a): work in progress

**Paused.** What works, what is broken and what is left: [Device-Distro Map](../DEVICE_DISTRO_MAP.md#9-arch-linux-arm).

The [paused work-in-progress release](https://github.com/DaRipper91/nothing-2a-linux/releases/tag/arch-20261214-wip) provides build/setup scripts in source archives, not a prepared Arch image. The scripts act directly as root; `DRY_RUN` does not guard them.

Ubuntu Touch and Droidian are untouched: Arch is one extra image file on `/userdata`,
and no partition is flashed.

## How it boots

The Halium initramfs looks for `/userdata/rootfs.img` **before** `/userdata/ubuntu.img`.

- `build-arch.sh` creates `/userdata/arch.img` (16 GB). Nothing boots it under that name.
- Renaming it to `rootfs.img` and restarting boots Arch.
- A unit in Arch renames it back to `arch.img` as soon as it starts, so **every switch is
  one boot only**. A crash or restart returns to Ubuntu Touch. This worked after a kernel panic.
- A ten-minute timer restarts the phone unless `/run/keep` exists.

The initramfs expects these in the image: `/.writable_image` (otherwise root is mounted
read-only), `/etc/system-image/writable-paths`, `/var/lib/lxc/android/android-rootfs.img`
and `/var/lib/lxc/android/rootfs/`. `systemd-remount-fs` is masked because the initramfs
writes a read-only `/` line into `fstab`.

## Build and switch

On the phone, from Ubuntu Touch, as root. Put the Arch Linux ARM aarch64 tarball (check its
`.sig`) and your SSH public key as `key.pub` in one folder:

```sh
sh build-arch.sh /path/to/folder
mv /userdata/arch.img /userdata/rootfs.img && systemctl reboot
```

Then from the computer (the phone is `10.15.19.82`, SSH with your key):

```sh
ssh root@10.15.19.82 'touch /run/keep'       # cancel the ten-minute restart
ssh -N -R 1080 root@10.15.19.82              # share internet as socks5h://127.0.0.1:1080
```

In Arch, with `ALL_PROXY=socks5h://127.0.0.1:1080` set: `sh setup-kde.sh yourname`.

> The two scripts include fixes that were applied by hand during the work.
> **Neither has been run start to finish in its current form.**

## Traps

- **A short power-button press shut Arch down** (systemd's default). With the cable in,
  the phone then came back in **charger mode**, where Ubuntu Touch keeps `/userdata`
  read-only. It looks like disk damage and is not. Check `systemctl get-default`
  (`charger.target`). Fix: unplug, hold power to start normally, then plug back in. A
  software restart stayed in charger mode. The build script now ignores short presses.
- **After a crash the image is not cleanly closed.** To read its logs from Ubuntu Touch,
  mount it with `-o ro,noload`. Run `e2fsck` on it before mounting it writable.
- `tar` drops file capabilities from the tarball (`security.capability` warnings).
- Arch's udev logs a harmless `mtk-gauge` error during package installs.

