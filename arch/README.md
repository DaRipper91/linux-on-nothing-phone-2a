# Arch Linux ARM on the Nothing Phone (2a): work in progress

**Paused on 2026-12-13.** Arch Linux ARM boots natively and is reachable over USB, and
Linux can draw on the panel directly. The native boot was confirmed by USB SSH from an Asahi Linux MacBook; the color-test photo shows the direct display test. No desktop or login screen has been seen on screen yet.

The [paused work-in-progress release](https://github.com/DaRipper91/linux-on-nothing-phone-2a/releases/tag/arch-20261214-wip) provides build/setup scripts in source archives, not a prepared Arch image. The scripts act directly as root; `DRY_RUN` does not guard them.

Ubuntu Touch and Droidian are untouched: Arch is one extra image file on `/userdata`,
and no partition is flashed.

## What was seen

| Item | Result |
|---|---|
| Boot | Came up first try, SSH over USB about 44 s after the restart |
| Kernel | The Nothing 5.15.104 kernel and boot images already used for Droidian and Ubuntu Touch |
| Display | `mediatek-drm` KMS; `modetest -M mediatek -s 32@60:1084x2412` showed a clean 1084x2412 test pattern, confirmed by eye. No libhybris needed for that |
| Internet | Through the laptop with `ssh -R 1080` (SOCKS). Wi-Fi not set up |
| Packages | Full update, Phosh (installed, then removed), KDE Plasma 6.8.4 and SDDM installed |
| Login screen | **Not seen.** KWin was refused `/dev/dri/card0` and quit. Group membership was added afterwards but never tested on screen |
| Stability | One **kernel panic** seconds after the second boot. Cause unknown |
| Battery | Level reads `-1` (the Android fuel-gauge service is not running). It reports charging |
| Touch, Wi-Fi, audio, Bluetooth, modem | Not tested |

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

## Next steps

1. Find the panic: get a persistent kernel log (nothing was left in `/sys/fs/pstore`).
   The `aw32280_charger` crash noted on Ubuntu Touch is a suspect, not a finding.
2. Boot once more and check that SDDM shows, then touch and the on-screen keyboard.
3. GPU acceleration (drawing is done by the processor so far).
4. GNOME Mobile, which needs its patched shell and window manager built.
