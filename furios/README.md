# FuriOS on the Nothing Phone (2a): first boot works

**2026-12-13/14.** FuriOS (FuriLabs' FLX1s image) boots from a file on `/userdata`, shows
Phosh on the panel, completes its first-run setup and joins Wi-Fi. No partition is
flashed by the prepared-image workflow; Ubuntu Touch and Droidian images are retained. These results describe the manually prepared phone.

The [experimental release](https://github.com/DaRipper91/linux-on-nothing-phone-2a/releases/tag/furios-20261214-experimental) contains source/build scripts, not a prepared FuriOS image. Preparation and extras scripts act directly as root; `DRY_RUN` does not guard them.

## Read this first

**The stock FuriLabs system would damage this phone.** It carries programs that overwrite
the modem, vendor and boot partitions, or format `nvdata`. `prepare.sh` removes them
before the first boot. Never boot the downloaded image unprepared, never flash anything
from the download, and do not re-enable FuriLabs' update sources. The `debian.sources`
list stays on so programs install; do not run a full upgrade without checking it first.

## What works

| Item | State |
|---|---|
| Boot, display, touch, on-screen keyboard | Works (Phosh over the Android display service) |
| First-run setup | Completes. Its current password is the factory `1234` |
| Wi-Fi | Connects |
| SSH over USB | `root@10.15.19.82`, key only |
| Mobile calls, texts, data | **No.** oFono finds no `IRadio/slot1`; the phone app is switched off |
| Sound | **No.** No sound card (its driver is skipped: it panicked the kernel under Droidian) |
| Auto-rotate | **No.** `iio-sensor-proxy` fails |
| Camera, Bluetooth, GPS, suspend | Not tested |

Vibration is very strong out of the box. To turn it off:
`gsettings set org.sigxcpu.feedbackd max-haptic-strength 0.0`

## Extras

`extras.sh` (run as root in FuriOS) adds snap support and more Flatpak sources. The snaps
work through `squashfuse` because the kernel lacks xz and lzo, start more slowly, and run
**without confinement** (no AppArmor). Install them from a terminal: the store's snap
plugin would replace FuriOS's app store. The commands in it worked when typed by hand;
the script itself has not been run.

## Build

Needs the Droidian rootfs parked at `/userdata/droidian-rootfs.parked` (its device files
and module list are reused). On the computer, get the FLX1s image from
[FuriLabs' flash guide](https://furilabs.com/flash-guide/). On the phone, in one folder:

```sh
tar -xOzf flx1s-furios-stable.tar.gz merged/userdata.img | python3 -I extract.py unsparse userdata.raw
python3 -I extract.py extract userdata.raw furios-rootfs furios-rootfs.img
# add key.pub and sparse/ (a copy of ../droidian/device/sparse), then:
sudo sh prepare.sh "$PWD"
sudo mv furios-rootfs.img /userdata/furios.img
```

Extract only `userdata.img` from the download. The files beside it are FuriLabs firmware.

> `prepare.sh` includes fixes first applied by hand on the running system.
> **It has not been run start to finish in its current form.**

`test_extract.py` checks the unpacking tool on any computer.

## Boot it

```sh
sudo mv /userdata/furios.img /userdata/rootfs.img && sudo systemctl reboot
```

One boot only: FuriOS renames itself back as it starts. It also restarts after ten
minutes unless you cancel that with `ssh root@10.15.19.82 touch /run/keep`.
