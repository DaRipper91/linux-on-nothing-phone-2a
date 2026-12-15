# Sailfish OS on the Nothing Phone (2a): experimental bring-up

**2026-12-14.** The community FuriPhone FLX1 (krypton) release, 5.1.0.11 testing-8, boots
from a file on `/userdata` and runs on your existing kernel. The prepared-image workflow does not flash partitions. The results below were observed on the manually prepared phone; this is not a validated daily-driver build.

The [experimental release](https://github.com/DaRipper91/nothing-2a-linux/releases/tag/sailfish-20261214-experimental) contains build/preparation scripts in source archives, not a prepared image. These scripts run as root and act directly; `DRY_RUN` does not guard them.

| Item | State |
|---|---|
| Boot, display, setup wizard, restart | Works |
| Wi-Fi | Works, including after a restart |
| SSH over USB | `root@10.15.19.82`, key only (developer-mode password logins are off) |
| Jolla Store | Needs a Jolla account; downloads not yet confirmed on this build |
| Chum, Storeman, Flathub | Sources added manually; `extras.sh` records those steps but has not been run end to end. No Flathub app has been run yet |
| Sound | **No.** No sound card, and the Android audio modules are switched off |
| Rotation, proximity and light sensors | **No.** The Sailfish sensor service is switched off; not retried since the sensor-hub fix below |
| Camera | **Photos work**, front and rear, after the fixes below; focus is a little slow. **Video:** the hardware H.264 encoder fails. `fixes/pacman-video.service` switches to the software encoder, which recorded 720p and 1080p in a command-line test (about 17 frames a second; 4K fails). Not yet tried in the Camera app |
| Location (GNSS) and Weather | Weather works, including city search. GNSS: **no position fix seen** |
| Bluetooth | **No.** The switch tries to turn on and does not; cause not yet diagnosed |
| Mobile service, suspend | Not tested |
| Android apps | No: Android App Support is not available for community builds |

## Read first

- The release carries `flash-partition`, a tool that writes partitions; `prepare.sh`
  removes it and marks the boot and modem partitions read-only.
- **Keep `halium-android-rootfs` locked** (`zypper ll` shows it). The image holds
  Droidian's Android 33 layer under that package's file name; an install once put the
  Android 32 package back and the display stopped working at the next restart.
- **Do not run a system upgrade** (`zypper dup`, `version --dup`) without checking it: it
  could bring FLX1 flashing files back.

## Build

On the phone, from a system with `/userdata` writable, in one folder holding the release
archive as `sfos.tar.bz2` (check its published SHA-256):

```sh
truncate -s 16G sailfish.img && mkfs.ext4 -L sailfish sailfish.img
mount -o loop sailfish.img /mnt
tar --numeric-owner --xattrs --xattrs-include='*' --strip-components=2 -xjpf sfos.tar.bz2 -C /mnt
umount /mnt
# add key.pub, sparse/ (common/sparse) and overlay/ (the halium-overlay folder of
# ubuntu-touch/port/overlay/system/usr/share), then:
sh prepare.sh "$PWD" && mv sailfish.img /userdata/
```

The parked Droidian image at `/userdata/droidian-rootfs.parked` is required. Then, on the
booted system with Wi-Fi: `sh extras.sh`.

> `prepare.sh` and `extras.sh` record steps applied by hand on the running phone.
> **Neither has been run start to finish in its current form.**

## Boot it, and switch away

Start it once with `mv /userdata/sailfish.img /userdata/rootfs.img && reboot`.

- **It stays the boot system by itself.** Early in each boot the file is renamed back to
  `sailfish.img`; once the home screen has stayed up for a minute, `boot-ok` renames it to
  `rootfs.img` again.
- **A failed boot falls back to Ubuntu Touch.** After 15 minutes without a working home
  screen the phone restarts, and the slot is free.
- So does restarting or powering off in the first minute or two of a boot, and possibly
  charging while off (not tested).
- **To go back to Ubuntu Touch on purpose**, as root:
  `mv /userdata/rootfs.img /userdata/sailfish.img && reboot`

## Installing software

In the terminal app, `devel-su` first, then `pkcon refresh` and `pkcon install NAME`.
`zypper` also works; if it reports that PackageKit holds the lock, let it ask PackageKit
to quit. `ssu lr` lists sources, `ssu ar NAME URL` adds one, `ssu rr NAME` removes one.
`fish` comes from Chum. Flathub apps install as your normal user
(`flatpak install --user flathub APP.ID`) and start from Flatpak Runner.

## Forgot the security code

Over SSH as root. This clears the code without touching your data (the home folder is not
encrypted on this build):

```sh
mkdir -m 700 -p /root/devicelock.bak
mv /usr/share/lipstick/devicelock/.devicelock.enc /root/devicelock.bak/
systemctl restart nemo-devicelock
```

Then set a new one in Settings → Device lock (at least 5 digits).

## Lessons from the bring-up

- `droid-hal-init` runs before `basic.target`; a module loader ordered before it needs
  `DefaultDependencies=no`, or systemd silently drops one of them (black screen).
- connman drops all incoming traffic by default; the USB link needs an explicit rule.
- A file in `connman/main.conf.d` **replaces** `NetworkInterfaceBlacklist`. Keep `p2p` in it,
  or Wi-Fi joins through the Wi-Fi Direct interface and always fails.
- `wlan-setup` fails if it runs before the Wi-Fi drivers are loaded.
- `failed to get hwcomposer service` with `cannot locate symbol` in `logcat` means the
  Android layer's version does not match the phone's vendor (33).
- A screen that stays black after sleeping, with `LimitsExceeded` from `mce` in the journal,
  is the unanswering sensor service (`systemctl mask sensorfwd`, then restart `mce`).
- SSH is socket-activated; a second `sshd` service only fails to bind.
- Sandboxed apps (Camera, Weather) could not create a GPU context: `mali_kbase` looked the
  process up by its global ID inside a PID namespace (`Failed to get pid pointer`). Fixed by
  `common/patches/mali-pid-namespace.patch`, applied by `32-build-mali.sh`. The published
  driver binaries do **not** contain it: build the module and copy it over
  `/lib/modules/$(uname -r)/extra/mali_kbase_mt6886.ko`. CFI is on, so use the kernel's
  compiler (Android clang r450784d).
- A plugin list cached while graphics were broken made the camera show test bars: delete
  `~/.cache/gstreamer-1.0/` once.
- Camera stayed black: `nt_sar_dev` never becomes ready, so the sensor hub reports "not
  ready" and the camera HAL deadlocks (`fixes/pacman-no-sar.conf`).
- Rear camera rebooted the phone: an autofocus driver for another chip loaded first
  (`fixes/pacman-pda.conf`).
- PulseAudio crashed in a loop because it could not open `/dev/ccci_aud`. The video memory
  heaps were also root-only, unlike Android's own settings; fixing that did not make video
  recording work (`fixes/71-pacman-audio.rules`, `fixes/72-pacman-dmaheap.rules`).
- Recording from the Android microphone returns no data without sound drivers
  (`fixes/droid.pa`).
- The first screen of the first boot can take over ten minutes to appear.

[NOTES.md](NOTES.md) holds the research; `check_kernel.py` compares a kernel config with
Sailfish's list (this kernel misses 18 required options).
