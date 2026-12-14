# Sailfish OS on the Nothing Phone (2a): it boots

**2026-12-14.** The community FuriPhone FLX1 (krypton) release, 5.1.0.11 testing-8, boots
from a file on `/userdata` and runs on your existing kernel. No partition is flashed.

| Item | State |
|---|---|
| Boot, display, setup wizard | Works |
| Wi-Fi | Connects |
| SSH over USB | `root@10.15.19.82`, key only |
| Sound, mobile service, Bluetooth, camera, sensors, suspend | Not tested |

## Read first

The release carries `flash-partition`, a tool that writes partitions; `prepare.sh` removes
it and marks the boot and modem partitions read-only. I found nothing calling it and no
package script writing partitions. Do not run a system update without checking it: it
could bring FLX1 flashing files back.

## Build

On the phone, from a system with `/userdata` writable, in one folder holding the release
archive as `sfos.tar.bz2` (check its published SHA-256):

```sh
truncate -s 16G sailfish.img && mkfs.ext4 -L sailfish sailfish.img
mount -o loop sailfish.img /mnt
tar --numeric-owner --xattrs --xattrs-include='*' --strip-components=2 -xjpf sfos.tar.bz2 -C /mnt
umount /mnt
# add key.pub, sparse/ (droidian/device/sparse) and overlay/ (the halium-overlay folder of
# ubuntu-touch/port/overlay/system/usr/share), then:
sh prepare.sh "$PWD" && mv sailfish.img /userdata/
```

The parked Droidian image at `/userdata/droidian-rootfs.parked` is required.

> `prepare.sh` includes fixes first applied by hand. **It has not been run start to finish
> in its current form.**

## Boot it

`mv /userdata/sailfish.img /userdata/rootfs.img && reboot`. One boot only; it restarts
after ten minutes unless you run `ssh root@10.15.19.82 touch /run/keep`.

## Lessons from the bring-up

- `droid-hal-init` runs before `basic.target`; a module loader ordered before it needs
  `DefaultDependencies=no`, or systemd silently drops one of them (black screen).
- connman drops all incoming traffic by default; the USB link needs an explicit rule.
- A file in `connman/main.conf.d` **replaces** `NetworkInterfaceBlacklist`. Keep `p2p` in it,
  or Wi-Fi joins through the Wi-Fi Direct interface and always fails.
- The first screen can take over ten minutes to appear.

[NOTES.md](NOTES.md) holds the research; `check_kernel.py` compares a kernel config with
Sailfish's list (this kernel misses 18 required options).
