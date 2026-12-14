# 🌌 Droidian on the Nothing Phone (2a): Master Handbook

![Device](https://img.shields.io/badge/device-Nothing_Phone_(2a)_%7C_pacman-141814?style=flat-square)
![SoC](https://img.shields.io/badge/SoC-MT6886-141814?style=flat-square)
![Kernel](https://img.shields.io/badge/kernel-5.15.104-141814?style=flat-square)
![Userspace](https://img.shields.io/badge/Droidian-trixie_%2B_Phosh-141814?style=flat-square)
![Status](https://img.shields.io/badge/screen_%2B_touch-working-7CFF6B?style=flat-square)

Installation, operation, troubleshooting and internals of Droidian (Debian with the Phosh mobile interface) on the Nothing Phone (2a). The project reached a working home screen on real hardware on 2026-12-13. Ubuntu Touch also boots on the phone: see [SOP-16](#sop-16-ubuntu-touch-).

**Documentation reconciled 2026-12-14.** This handbook covers Droidian and its shared boot stack. The [development report](../../REPORT.md) records all five distros and release contents. [Sailfish](../../sailfish/README.md) and [FuriOS](../../furios/README.md) reached working mobile interfaces; [Arch](../../arch/README.md) boots and draws a panel test pattern, but no desktop/login screen has appeared and development is paused. No new hardware test or complete rebuild was performed for this documentation update. The PDF is generated from this Markdown; see [PDF generation](#pdf-generation).

> ⚠️ **Watch Out:** this procedure erases the phone and replaces its operating system. A mistake can cost you the phone, or its IMEI and radio calibration. Read Part 2 to the end before you type anything.

## Contents

| Part | Title | Read it when |
|---|---|---|
| [1](#-part-1-user-manual) | 🌌 User Manual | You want to know what works and how to use the phone |
| [2](#-part-2-installation-standard-operating-procedures) | 🧊 Installation (SOPs) | You are installing |
| [3](#-part-3-troubleshooting) | 🦄 Troubleshooting | Something broke |
| [4](#-part-4-technical-manual) | 👾 Technical Manual | You want to know how it fits together |
| [5](#-part-5-developer-guide) | 🌌 Developer Guide | You are changing the project |
| [6](#-part-6-glossary) | 🧊 Glossary | A term is unfamiliar |
| [7](#-part-7-reference-guide) | 🦄 Reference Guide | You need a command or a value |

## How far to trust each step

Every procedure carries one of these marks.

| Mark | Meaning |
|---|---|
| ✅ **Proven** | Ran on the test phone and worked |
| 🟨 **Assembled** | The parts ran on the test phone by hand; the script that now wraps them has not |
| ⬜ **Untested** | Written from the code or vendor documentation; never run on a device |

---

# 🌌 Part 1: User Manual

## 1.1 What you get

A Linux phone. Droidian runs Debian userspace and the Phosh interface from the `userdata` partition, on top of the stock Android 13 vendor drivers from Nothing OS 2.6. A small Android container runs in the background to drive the hardware.

It is not Android. Play Store apps do not run.

## 1.2 What works today

| Subsystem | State | Notes |
|---|---|---|
| Display and GPU | 🟩 works | Lock screen and home screen |
| Touch | 🟨 partial | Detected and usable; first-run setup was rough |
| Screen off and on (Power) | 🟨 partial | Works; deep sleep untested |
| USB networking and SSH | 🟩 works | `droidian@10.15.19.82` |
| Sensors | 🟥 / ⬜ | `iio-sensor-proxy` failed; auto-rotation unavailable, individual sensor behavior untested |
| Audio | 🟥 broken | The sound card driver crashes the kernel, so it stays unloaded |
| Brightness, battery, charging | ⬜ untested | |
| Wi-Fi | 🟩 connects | Loads at boot, not yet checked through a restart. See SOP-14 |
| Bluetooth | 🟨 adapter appears | Pairing untested |
| GPS | ⬜ untested | |
| Mobile data, calls | 🟥 unavailable | `ofono` failed; no working telephony demonstrated |
| SMS | ⬜ untested | Failed telephony service is not a successful SMS test |
| Fingerprint | 🟥 unavailable | `droidian-fpd` failed |
| Camera, flashlight, vibration, Glyph | ⬜ untested | |
| Fedora container | ⬜ untested | |

> ⚠️ **Watch Out:** do not rely on this phone for calls or emergencies. The telephony service failed and audio is off.

## 1.3 First five minutes

1. Press **Power** once to wake the screen.
2. Swipe up on the lock screen.
3. Enter the default password, `1234`.
4. Open a terminal and change it:
   ```bash
   passwd
   ```

> 💡 **Pro Tip / Expert Opinion:** change the password before the phone ever joins a network. `1234` is public knowledge for every Droidian install.

## 1.4 Everyday operations

| Task | How |
|---|---|
| Wake or blank the screen | Press **Power** briefly |
| Shell over USB | `ssh droidian@10.15.19.82` |
| Restart the interface | `sudo systemctl restart phosh` |
| Restart the phone | `sudo systemctl reboot` |
| Enter the bootloader | Power off, then hold **Volume Down + Power** |

> ⚠️ **Watch Out:** `reboot bootloader` from inside Droidian does not reach the bootloader on this phone. The bootloader ignores the argument and boots Droidian again.

---

# 🧊 Part 2: Installation (Standard Operating Procedures)

## 2.0 Before you start

### What you need

| Item | Detail |
|---|---|
| Phone | Nothing Phone (2a), codename `pacman`. **Not** the 2a Plus (`PacmanPro`) |
| Bootloader | Unlocked. Unlocking erases all user data |
| Build computer | x86_64 Linux with Docker and about 60 GB free |
| Tools | `git`, `docker`, `adb`, `fastboot`, `python3`, `sha256sum`, `ar`, `lz4`, `ssh` |
| Stock firmware | Nothing OS 2.6, `Pacman_U2.6-241021-2253`, with a `SHA256SUMS` file |
| Droidian images | API 33 `rootfs` and `devtools` zips from Droidian's nightlies |
| USB cable | A data cable, plugged straight into the computer |

### Rules that protect the phone

1. **Never write `preloader` or `lk`.** They keep fastboot reachable. The project's stock flasher refuses them.
2. **Back up first.** `nvram`, `nvdata`, `nvcfg`, `protect1` and `protect2` hold your IMEI and radio calibration. No downloadable image restores them.
3. **Dry-run within its scope.** The numbered Droidian host scripts have dry-run guards; direct device installers and sibling distro preparation/build scripts act directly. Setting `DRY_RUN=1` does not guard arbitrary phone commands.
4. **Keep the backup private.** It contains your IMEI and app tokens. Never put it on shared storage unencrypted.
5. **Do not count on mtkclient.** Its download agent is rejected on this phone (`DAA_SIG_VERIFY_FAILED`).

### The order of work

```text
configure → back up → stock 2.6 → back up again → build kernel → flash kernel
  → prove the kernel boots (telnet) → copy rootfs → boot Droidian (ssh)
  → build GPU driver → install device fixes → screen
```

## SOP-1: Configure ✅

1. Clone the project:
   ```bash
   git clone https://github.com/DaRipper91/linux-on-nothing-phone-2a.git
   cd linux-on-nothing-phone-2a/droidian
   ```
2. Edit `config/pacman.env`. Set at least:
   ```bash
   STOCK_FIRMWARE_DIR="$HOME/droidian-pacman/stock/U2.6"
   FLASH_SLOT="a"
   RECOVERY_SLOT="b"     # "none" if you keep no custom recovery
   KERNEL_FORK="<your kernel fork>"
   ```
3. Boot Android with USB debugging on and run the read-only check:
   ```bash
   ./scripts/00-preflight.sh
   ```
4. Record the printed values in [`DEVICE_NOTES.md`](DEVICE_NOTES.md).

`FLASH_SLOT` and `RECOVERY_SLOT` must differ. The flash script refuses to run otherwise.

## SOP-2: Back up 🟨

Needs root over `adb` (Magisk, or a custom recovery such as OrangeFox).

```bash
./scripts/05-backup-partitions.sh              # lists what it would copy
INCLUDE_SUPER=1 DRY_RUN=0 ./scripts/05-backup-partitions.sh    # copies and checksums
```

The script copies named partitions while skipping `userdata`, `otp`, and whole-device block aliases (`sda`, `sdb`, `sdc`, `mmcblk0`). Its default also skips `super`; the full stock-undo example above explicitly includes it with `INCLUDE_SUPER=1`. It verifies each copy by SHA-256 and writes `MISMATCHES` if any differs. Copy the finished folder to a second drive.

**Full stock-undo prerequisite:** `45-flash-stock.sh undo` requires `super.img`; the default backup omits it. Before relying on that recovery route, use `INCLUDE_SUPER=1 DRY_RUN=0 ./scripts/05-backup-partitions.sh` and confirm a verified `super.img` exists. Allow roughly 9 GB extra storage for that partition. A boot-set-only restore is a different operation and cannot restore a replaced system partition.

## SOP-3: Put Nothing OS 2.6 underneath 🟨

Droidian needs an Android 13 vendor image (API 33). Nothing OS 2.6 ships one. Newer releases ship API 36, which Droidian does not support.

1. Unpack the firmware into `STOCK_FIRMWARE_DIR` with its `SHA256SUMS`.
2. **Do not run Nothing's `flash_all.sh`.** It writes `preloader` and `lk`.
3. Power off, then hold **Volume Down + Power** for the bootloader.
4. Dry-run, read the output, then flash. **This erases the phone:**
   ```bash
   ./scripts/45-flash-stock.sh os
   DRY_RUN=0 ./scripts/45-flash-stock.sh os
   fastboot reboot
   ```

> ⚠️ **Watch Out:** `45-flash-stock.sh os` executed on the test phone with zero fastboot failures (127 `OKAY`s), but Android 2.6 did not finish booting after the downgrade. It booted into recovery with a "data corrupt" screen offering *Try again* or *Factory reset*, and a factory reset did not clear it. Droidian installed and booted anyway, because it uses the vendor partitions and not Android's system. Expect this, and do not treat a working Android 2.6 as a requirement. `45-flash-stock.sh firmware` and `undo` remain untested on device.

> ⚠️ **Data Not Provided in Source Document.** The cause of the "data corrupt" screen was never found.

## SOP-4: Build the kernel 🟨

```bash
DRY_RUN=0 ./scripts/10-prepare-kernel.sh    # clone Nothing's kernel, add Droidian packaging
DRY_RUN=0 ./scripts/20-inspect-stock.sh     # optional: needs rooted Android
DRY_RUN=0 ./scripts/30-build-kernel.sh      # build in Droidian's container
```

Results:

| Path | Content |
|---|---|
| `~/droidian-pacman/packages/*.deb` | Kernel, modules, headers |
| `~/droidian-pacman/images/boot.img` | Kernel |
| `~/droidian-pacman/images/init_boot.img` | Near-empty stub (see Part 4) |
| `~/droidian-pacman/images/vendor_boot.img` | First-stage modules and the Halium initramfs |
| `~/droidian-pacman/images/vbmeta.img` | Verification disabled |

> 🟨 The original kernel build worked, but no complete build has been verified since the directory move. The module list now includes the four display modules the first build omitted. No image built from the new list has been flashed. The tested image had those four appended by hand.

## SOP-5: Flash the kernel 🟨

1. Enter the bootloader: power off, then hold **Volume Down + Power**.
2. Check the phone is visible:
   ```bash
   fastboot devices
   fastboot getvar product      # must say k6886v1_64
   ```
3. Dry-run, check the slot on every line, then flash:
   ```bash
   ./scripts/40-flash.sh kernel
   DRY_RUN=0 ./scripts/40-flash.sh kernel    # type YES
   ```
4. Erase user data, then start the phone. The test phone's `userdata` already held an f2fs filesystem from an Android factory reset:
   ```bash
   fastboot -w
   fastboot reboot
   ```

> 🟨 **Wrapper provenance:** the first run of `40-flash.sh kernel` wrote `boot`, `init_boot` and `vendor_boot` before failing on `vbmeta` (`AVB_MAGIC`) because of extra `--disable` flags. The test phone was finished manually with plain `fastboot flash vbmeta_a vbmeta.img`, `fastboot set_active a`, `fastboot reboot bootloader` and slot verification (see [section 3.2](#32-logo-loop-or-the-wrong-slot-boots)). The current wrapper removes those flags, but a fresh end-to-end rerun has not been recorded yet.

## SOP-6: Gate 1, prove the kernel boots ✅

With no Droidian root filesystem yet, the Halium initramfs offers a debug shell over USB.

1. Watch the computer:
   ```bash
   sudo dmesg -w          # look for a USB network device
   ip -br link
   ```
2. Connect:
   ```bash
   telnet 192.168.2.15
   dmesg | tail -100
   ```

**Pass:** you get a shell, and `dmesg` shows no kernel panic. **Fail:** see Part 3, sections 3.1 and 3.2.

## SOP-7: Install the Droidian root filesystem 🟨

No script covers this step. These are the operations that worked on the test phone, typed by hand. The test transfer used a small Python sender on the computer where netcat appears below.

1. On the computer, extract the root filesystem from the rootfs zip and note its checksum:
   ```bash
   unzip -p droidian-OFFICIAL-*.zip data/rootfs.img > rootfs.img
   sha256sum rootfs.img
   ```
2. In the telnet shell, start a receiver that writes into user data:
   ```bash
   nc -l -p 5000 > /root/userdata/rootfs.img
   ```
3. From a second terminal on the computer, send the file:
   ```bash
   nc -N 192.168.2.15 5000 < rootfs.img
   ```
   The `-N` flag is OpenBSD netcat's "close when done". Other netcat versions use a different flag.
4. In the telnet shell, compare the checksum, check the filesystem and grow it:
   ```bash
   sha256sum /root/userdata/rootfs.img
   e2fsck -fy /root/userdata/rootfs.img
   resize2fs -f /root/userdata/rootfs.img 8G
   ```
5. Link the Android container image:
   ```bash
   ln -s /halium-system/var/lib/lxc/android/android-rootfs.img /root/userdata/android-rootfs.img
   sync
   ```
6. **Add the devtools payload.** The official rootfs has no SSH server. Mount the image, then unpack `payload.tar` from the devtools zip onto it. In the telnet shell:
   ```bash
   mkdir -p /tmp/r && mount -o loop /root/userdata/rootfs.img /tmp/r
   nc -l -p 5000 | tar -x -C /tmp/r -f -
   ```
   and on the computer:
   ```bash
   unzip -p droidian-devtools-*.zip payload.tar | nc -N 192.168.2.15 5000
   ```
   Then `sync && umount /tmp/r`. On the test phone this ran from a later debug boot, with the image already mounted at `/halium-system`, and required restoring normal `vendor_boot` before restarting into Droidian.
7. Restart the phone.

> 🧠 **Architectural Note:** Droidian's official zips are meant to be flashed from a custom recovery, which performs the same copy and unpack. The manual route exists because flashing our kernel to a slot replaces the recovery stored in that slot's `vendor_boot`.

> 💡 **Pro Tip / Expert Opinion:** never skip the checksum. A transfer that dies halfway still leaves a file behind, and it fails in confusing ways later.

## SOP-8: Gate 2, reach Droidian ✅

1. Wait about two minutes after the restart.
2. Connect:
   ```bash
   ssh droidian@10.15.19.82      # password 1234
   passwd
   ```

At this point the screen is still black. That is expected.

## SOP-9: Build the GPU driver ✅

Run on the build computer, after SOP-4:

```bash
DRY_RUN=0 ./scripts/32-build-mali.sh
```

It builds `mali_kbase_mt6886.ko`, `mali_mgm_mt6886.ko` and `mali_prot_alloc_mt6886.ko` into `~/droidian-pacman/mali/`. The first run downloads the Android compiler, which takes several minutes and prints nothing while it downloads.

## SOP-10: Install the device fixes 🟨

The underlying fixes worked when applied manually. `55-device-fixes.sh` and `device/install.sh` have not been run against a clean phone in their present form. A copied module or active unit alone is not proof of a working feature.

```bash
./scripts/55-device-fixes.sh               # shows what it would send
DRY_RUN=0 ./scripts/55-device-fixes.sh     # type YES, then the phone's sudo password
ssh droidian@10.15.19.82 'sudo systemctl reboot'
```

It installs:

| File on the phone | Purpose |
|---|---|
| `/usr/lib/modules/<version>/` | Every kernel module from this build, plus Mali |
| `/usr/lib/droid-vendor-overlay/etc/…` | Selects the HIDL 2.3 display composer |
| `/etc/systemd/system/android-odm.mount` | Mounts the stock `odm` partition |
| `/etc/systemd/system/pacman-modules.service` | Loads modules at boot |
| `/usr/local/sbin/pacman-modules.sh` | The loader, with a crash guard |
| `/etc/modprobe.d/pacman.conf` | Blocks three drivers from auto-loading |

To send to a different address, set `PHONE=user@host`.

## SOP-11: Gate 3, the screen ✅

After the restart you should see the lock screen. Swipe up and enter your password.

If the screen stays black, press **Power** once. If it is still black, go to Part 3, section 3.3.

## SOP-12: Fedora on top ⬜

```bash
scp scripts/50-fedora-distrobox.sh droidian@10.15.19.82:~
ssh -t droidian@10.15.19.82 'bash ~/50-fedora-distrobox.sh'              # dry run
ssh -t droidian@10.15.19.82 'DRY_RUN=0 bash ~/50-fedora-distrobox.sh'
```

Then `distrobox enter fedora`. The phone needs internet access (see SOP-14 for Wi-Fi). This is an untested recipe: Fedora container startup and exported GUI applications have not been demonstrated on the phone.

## SOP-13: Return to Android ⬜

| Situation | Command |
|---|---|
| Kernel bad, user data intact | `DRY_RUN=0 ./scripts/40-flash.sh restore <backup-dir>` |
| You kept a recovery on the other slot | `fastboot set_active b && fastboot reboot recovery` |
| Droidian already installed | `DRY_RUN=0 ./scripts/45-flash-stock.sh os` or Nothing's full firmware |
| Restore the backup of stage 1 | `DRY_RUN=0 ./scripts/45-flash-stock.sh undo <backup-dir>` |

---

# 🦄 Part 3: Troubleshooting

## SOP-14: Wi-Fi and Bluetooth 🟨

The phone's stock radio drivers refuse to load on this kernel (`disagrees about version of symbol module_layout`), so they are rebuilt.

1. Build them: `DRY_RUN=0 scripts/33-build-connsys.sh`, or use the prebuilt files in `../common/drivers/wifi-bt/` if your kernel is `5.15.104-nothing-pacman`.
2. Copy the `.ko` files and `../common/wifi-up.sh` to the phone, then run `sudo sh wifi-up.sh <folder>`.
3. Connect from **Settings → Wi-Fi** on the phone.

After `scripts/55-device-fixes.sh`, `pacman-wifi.service` is meant to do step 2 at every boot.

The radio chip is calibrated only after **both** the Wi-Fi and Bluetooth drivers have registered. With only the Wi-Fi driver, switching the radio on times out with `wlan_func_on_by_chrdev ... Timeout, pre_cal_flow: 0` and nothing mentions Bluetooth.

> ⚠️ The commands in `wifi-up.sh` worked when typed by hand; the script and the build script have not been run as written. The boot service has not been checked through a restart: if Wi-Fi is gone, repeat step 2.

## SOP-15: KDE Plasma Mobile 🟨

Replaces Phosh with Plasma Mobile on Wayfire. It removes the five Phosh packages, so download those first if you want to switch back offline.

```bash
sudo apt-get install plasma-mobile-wf plasma-mobile-wf-config-hwcomposer \
  qml6-module-org-kde-kirigamiaddons-formcard qt6-svg-plugins
sudo systemctl daemon-reload
sudo systemctl restart plasma-mobile-wf
```

Both extra packages are needed. Without `formcard` the home screen does not load and the first-run screen is blank; without `qt6-svg-plugins` most icons are missing.

> ⚠️ **Buttons need a patch:** stock, the bottom bar's buttons do nothing, because KDE cannot see Wayfire's windows. Apply [`device/plasma`](../device/plasma/README.md). The stock keyboard opens by itself in ordinary apps but not in the app drawer's search bar; the same folder adds a keyboard button for that. The window manager crashed twice in the recorded session, so this is not a stability claim.

> ⚠️ Run `daemon-reload` before judging it: until then the service runs as the wrong user and fails in a loop.

## SOP-16: Ubuntu Touch 🟨

Ubuntu Touch runs on the phone with Droidian's boot images and its own system file. **Finish the Droidian install first** and keep a copy of Droidian's `boot`, `init_boot` and `vendor_boot`.

1. Move Droidian's `rootfs.img` on the data partition aside. The startup image picks it before anything else.
2. Download `ubuntu.img.zst` from the [releases page](https://github.com/DaRipper91/linux-on-nothing-phone-2a/releases), decompress it, and put it on the data partition as `ubuntu.img`.
3. Restart. The first start is slow.
4. The published image predates the fixes in `ubuntu-touch/port/overlay`, so expect a black logo until `odm` is mounted (see below).

> ⚠️ **Watch Out:** do not flash the boot images in `ubuntu-touch/images/`. They boot-looped, and the cause is not known.

| Symptom | Cause | Fix |
|---|---|---|
| Stuck on a black logo | Android's `odm` partition is not mounted, so every hardware service is rejected | [`mount-odm.conf`](../../ubuntu-touch/port/overlay/system/usr/lib/systemd/system/lxc-android-config.service.d/mount-odm.conf) in `/usr/lib/systemd/system/lxc-android-config.service.d/` |
| OpenStore will not load | The clock is wrong, so certificates are refused | Set the time, then `sudo timedatectl set-ntp true` |
| Restarts shortly after boot | The charger driver `aw32280_charger` panics the kernel | None yet |
| No sound | The sound drivers are not loaded | None yet |

> 🧠 **Architectural Note:** units placed in `/etc/systemd/system` do not run at boot on Ubuntu Touch, because that folder is mounted from the data partition after systemd has read its units. Put boot units in `/usr/lib/systemd/system`.

The system file is read-only by default. Tweaks for that and for the screen fit are in [`ubuntu-touch/tweaks`](../../ubuntu-touch/tweaks/README.md). The current list of what works is in [`ubuntu-touch/README.md`](../../ubuntu-touch/README.md). Waydroid was tested historically with slow software rendering, and its images, data and launchers were subsequently removed (package kept idle to preserve the `ubuntu-touch-android9plus` metapackage).

## 3.0 Find your symptom

| You see | Section |
|---|---|
| Nothing on USB, phone seems dead | 3.1 |
| Logo loops, or boot slot keeps changing | 3.2 |
| Screen black | 3.3 |
| Touch does nothing | 3.4 |
| SSH refused or unreachable | 3.5 |
| Files suddenly read-only | 3.6 |
| Phone restarts on its own | 3.7 |
| Flashing errors | 3.8 |
| Build errors | 3.9 |

### First, ask the computer what it sees

```bash
lsusb
fastboot devices
adb devices
```

| USB ID or output | State of the phone |
|---|---|
| `0e8d:2000` "MT65xx Preloader" (appears for a few seconds) | Starting up |
| `0e8d:0003` | MediaTek download mode (BROM), volume keys held |
| `fastboot devices` lists it | Bootloader |
| USB network "Halium initrd" | Debug shell at `192.168.2.15` |
| `0fce:7169` | Droidian is running |

## 3.1 The phone seems dead

1. Charge it for 30 minutes.
2. Hold **Power** until the phone vibrates or restarts, release, then hold **Volume Down + Power**.
3. Try a different cable and a port on the computer itself.
4. If `lsusb` shows `0e8d:2000` flashing past, the phone is alive and the preloader runs. Keep holding **Volume Down** as it restarts.
5. Last resort: Nothing's official flash tool in MediaTek download mode. mtkclient does not work on this phone.

## 3.2 Logo loop, or the wrong slot boots

**Why it happens:** each slot has a retry counter (6). Every start that is not marked successful uses one. At zero, the bootloader marks the slot unbootable and tries the other one.

```bash
fastboot getvar current-slot
fastboot getvar slot-retry-count:a
fastboot getvar slot-unbootable:a
fastboot set_active a            # resets the counter
fastboot reboot bootloader       # without this, current-slot still shows the old value
fastboot getvar current-slot
fastboot reboot
```

Once the Android container has booted, check that the slot is marked good:

```bash
sudo lxc-attach -n android -- /system/bin/bootctl get-current-slot
sudo lxc-attach -n android -- /system/bin/bootctl is-slot-marked-successful 0; echo $?
sudo lxc-attach -n android -- /system/bin/bootctl mark-boot-successful
```

Exit code `0` from the second command means yes. Slot `0` is A.

**If it loops with a correct slot:** restore your backup (SOP-13) or collect evidence with the debug shell (section 3.10).

## 3.3 The screen is black

A black screen on this phone has had **five different causes**. Work down this list over SSH. Each step rules one out.

### Step 1: Is the phone running?

```bash
ssh droidian@10.15.19.82 'uptime; systemctl is-active phosh'
```

No answer: see section 3.5.

### Step 2: Is it merely blanked?

```bash
cat /sys/class/drm/card0-DSI-1/dpms
export DBUS_SESSION_BUS_ADDRESS=unix:path=/run/user/$(id -u)/bus
gdbus call -e -d org.gnome.ScreenSaver -o /org/gnome/ScreenSaver -m org.gnome.ScreenSaver.GetActive
gdbus call -e -d org.gnome.ScreenSaver -o /org/gnome/ScreenSaver -m org.gnome.ScreenSaver.SetActive false
```

`(true,)` means the interface blanked itself. To stop it while debugging (the default is 300 seconds):

```bash
gsettings set org.gnome.desktop.session idle-delay 0
```

Still black with `dpms` reading `On`: try restarting the interface as a troubleshooting step:

```bash
sudo systemctl restart phosh
```

On the test phone, a direct composer/Phosh restart alone did not immediately restore the image; the lock screen returned after a Wayland disconnect and compositor restart during troubleshooting, after which physical Power sleep/wake worked. Treat `systemctl restart phosh` as a diagnostic step rather than a guaranteed wake fix.

### Step 3: Is there a display device?

```bash
ls /dev/dri
```

**No `card0`:** the display drivers did not load. The first build left `mtk-mbox`, `mtk_rpmsg_mbox`, `mtk_tinysys_ipi` and `mediatek-drm-gateic` out of `vendor_boot`, which broke the chain `tinysys_ipi → mmdvfs → mmqos → mediatek-drm → panel`. Confirm all four appear in `../common/kernel/droidian/modules.load`, rebuild and reflash.

### Step 4: Do Android's hardware services register?

```bash
sudo logcat -d | grep -c "NULL VINTF MANIFEST"
mount | grep /android/odm
```

**A count above zero, and no `odm` mount:** `/vendor/odm` and `/odm` point at each other, so Android reads no hardware manifest and rejects every service.

```bash
sudo systemctl enable --now android-odm.mount
sudo systemctl reboot
```

### Step 5: Does the composer match?

```bash
getprop init.svc.vendor.hwcomposer-2-3      # want: running
getprop init.svc.vendor.hwcomposer-3-1      # want: empty
journalctl -b -u phosh | grep -i "hwcomposer"
```

**`failed to get hwcomposer service`:** the phone's vendor defaults to the AIDL composer 3, and Droidian's Halium 13 library only speaks HIDL 2.x. The overlay in `/usr/lib/droid-vendor-overlay` selects `composer@2.3`. Reinstall it (SOP-10) and reboot. It takes effect only after a reboot.

### Step 6: Is there a GPU driver?

```bash
ls -l /dev/mali0
lsmod | grep -E "^mali|gpufreq"
ls /var/lib/pacman-modules.loading
```

| Finding | Meaning | Fix |
|---|---|---|
| No `/dev/mali0` | Driver not installed or not loaded | SOP-9 and SOP-10 |
| `pacman-modules.loading` exists | The crash guard disabled graphics after a crash | Fix the cause, delete the file, reboot |
| `mtk_gpufreq_mt6835` loaded | Wrong chip's clock driver won the race | `sudo rmmod mtk_gpufreq_mt6835 && sudo modprobe mtk_gpufreq_mt6886` |

> 🧠 **Architectural Note:** these failures stack. Each fix exposed the next, and `systemctl is-active phosh` reported `active` through several of them. Trust the device nodes, not the service state.

## 3.4 Touch does nothing

```bash
cat /sys/class/input/input*/name          # want: fts_ts
dmesg | grep -i FTS_TS | tail
```

| Finding | Fix |
|---|---|
| No `fts_ts` | `sudo modprobe focaltech_touch` |
| `not focal IC`, probe failed with error -5 | The driver probed with the screen off. Wake the screen, then `sudo rmmod focaltech_touch && sudo modprobe focaltech_touch` |
| `Unknown symbol` | You used `insmod`. Use `modprobe`, which loads dependencies, after `sudo depmod` |
| Warning about `focaltech_ts_fw_vnx.bin` | Harmless: the chip's own firmware is valid |

## 3.5 SSH refused or unreachable

```bash
ip -br addr          # the computer should hold 10.15.19.100 on a USB interface
ping 10.15.19.82
```

| Cause | Fix |
|---|---|
| Phone still starting | Wait two minutes |
| No SSH server | The official rootfs has none. Install the devtools payload (SOP-7, step 6) |
| No USB interface on the computer | Replug the cable; check `sudo dmesg -w` |
| Interface present but no address | Set `10.15.19.100/24` on it by hand |
| `Connection refused` once, after a reboot | Restart the phone again |

## 3.6 Files are suddenly read-only

**Cause:** restarting the Android container on a running system (`systemctl restart lxc@android`). Android's shutdown leaves the shared filesystem unwritable, and the root filesystem remounts read-only.

**Fix:** reboot.

> ⚠️ **Watch Out:** never restart `lxc@android` live. To restart one Android service, use `sudo setprop ctl.restart <service-name>`.

## 3.7 The phone restarts on its own

A restart may be a kernel panic, a distro fallback timer, a power-key action, or a normal reboot: inspect logs before assigning a cause. The known Droidian panic trigger is loading the sound card driver (`mt6886-mt6368`); the loader skips audio modules for this reason. Ubuntu Touch separately recorded an `aw32280_charger` panic. Arch had a panic with no confirmed cause; do not assume it is the same fault.

```bash
sudo ls /sys/fs/pstore
journalctl --list-boots
journalctl -b -1 -k | tail -50
```

To find which module panics, load them one at a time and record each name, with `sync`, before loading it.

## 3.8 Flashing errors

| Message | Cause | Fix |
|---|---|---|
| `Failed to find AVB_MAGIC` | `--disable-verity` flags on an image that already has them set | `fastboot flash vbmeta_a vbmeta.img`, with no flags |
| Image larger than partition | `init_boot` holds 8 MiB; Droidian's initramfs is far bigger | `30-build-kernel.sh` runs `fit-init-boot.py`, which moves it into `vendor_boot` |
| `fastboot product is … refusing` | Wrong phone, or fastbootd | Expect `k6886v1_64` in the bootloader |
| `phone is in fastbootd` | Userspace fastboot | `fastboot reboot bootloader` |
| `FLASH_SLOT and RECOVERY_SLOT are both …` | Configuration | Make them differ in `config/pacman.env` |

## 3.9 Build errors

| Message | Cause | Fix |
|---|---|---|
| `fixdep: error opening file: … .o.d` in the Mali build | Three chip targets built in parallel into one folder | Build `mt6886` only; `32-build-mali.sh` already does |
| `disagrees about version of symbol module_layout` | A module from stock or another build | Use modules from this build only |
| `EXPKEYSIG … Mobian Project` | An expired signing key on an extra repository | A warning; the build continues |
| `E: Failed to fetch … clang-android` | Download dropped | Run again |
| Signature errors in the container | The container lags Droidian's keys | The scripts mount the keys from `../common/keys/` |
| `aee_hangdet` modpost failure | `CONFIG_SCHED_AUTOGROUP` on | `10-prepare-kernel.sh` turns it off |

## 3.9a "Out of storage" when installing apps

The system is an 8 GB file (`/userdata/rootfs.img`) even though the data partition is much larger. Check free space with `df -h / /userdata` and confirm the active root loop device and its backing file before resizing (do not assume `/dev/loop1` is invariant across boots or distros):

```sh
ROOT_DEV=$(findmnt -no SOURCE /)
losetup -l "$ROOT_DEV"                # confirm BACK-FILE is /userdata/rootfs.img
sudo apt install e2fsprogs            # resize2fs is not installed by default
sudo truncate -s 64G /userdata/rootfs.img
sudo losetup -c "$ROOT_DEV"
sudo resize2fs "$ROOT_DEV"
```

> ⚠️ **Watch Out:** verify `$ROOT_DEV` is backed by `/userdata/rootfs.img`, pick a target larger than the current image and smaller than free space on `/userdata`, and never shrink the image with `truncate`.

## 3.10 Collect evidence for a bug report

```bash
uname -r
cat /proc/cmdline
sudo dmesg > dmesg.txt
journalctl -b > journal.txt
sudo logcat -d > logcat.txt
lsmod > modules.txt
sudo cat /sys/kernel/debug/devices_deferred
```

> ⚠️ **Watch Out:** read these files before you share them. Logs can contain serial numbers, IMEI and network names.

---

# 👾 Part 4: Technical Manual

## 4.1 The stack

```text
Fedora (distrobox, optional and untested)
Phosh on phoc, or patched Plasma Mobile on Wayfire
Droidian trixie                                    ← userdata
libhybris / Halium 13  ⇄  Android container (lxc)
Linux 5.15.104 GKI + MediaTek modules              ← boot, vendor_boot, vbmeta
Nothing OS 2.6 vendor, odm, firmware, dtbo         ← stock, kept
MT6886 hardware
```

## 4.2 Hardware

| Item | Value |
|---|---|
| SoC | MediaTek Dimensity 7200 Pro (MT6886) |
| GPU | Mali-G610, arch 10.8.6, driver r38p1 |
| Panel | DSI, 1084 × 2412 |
| Touch | FocalTech (`fts_ts`), on SPI |
| Slots | A/B |
| Boot header | Version 4, separate `init_boot` |
| fastboot product | `k6886v1_64` |

## 4.3 Partitions that matter

| Partition | Size | Written by the project |
|---|---|---|
| `boot_a` | 64 MiB | Yes |
| `init_boot_a` | 8 MiB | Yes |
| `vendor_boot_a` | 64 MiB | Yes; recovery also lives here |
| `vbmeta_a` | 8 MiB | Yes |
| `super` | shared by both slots | Only by the stock flasher |
| `userdata` | about 108 GB | Holds Droidian |
| `preloader`, `lk` | | **Never** |

## 4.4 The boot chain

1. The preloader starts the bootloader (`lk`).
2. The bootloader picks a slot and loads the kernel from `boot`.
3. It joins two ramdisks: `vendor_boot`'s first, then `init_boot`'s.
4. The first-stage modules load: storage, clocks, power, display.
5. The Halium initramfs finds `rootfs.img` in user data and switches into it. With none, it offers a telnet shell.
6. systemd starts, mounts the vendor partitions and starts the Android container.
7. `pacman-modules.service` loads the second-stage modules and the GPU driver.
8. Phosh starts.

> 🧠 **Architectural Note:** `init_boot` is only 8 MiB, too small for the Halium initramfs. Because the bootloader concatenates both ramdisks, `fit-init-boot.py` appends the initramfs to `vendor_boot` and leaves `init_boot` an empty archive. The kernel receives the same bytes.

## 4.5 Why every module is built from source

Droidian needs kernel options that the stock configuration turns off (user and IPC namespaces, VT, SysV IPC and more). Changing them changes the checksums of exported kernel symbols, and the kernel then refuses stock `.ko` files. So this build ships all of its own.

## 4.6 Graphics

```text
Phosh → phoc → libhybris → Halium hwc2 layer → composer@2.3 (HIDL) → vendor hwcomposer → mediatek-drm → panel
                        └→ vendor libGLES_mali.so → mali_kbase (r38p1) → GPU
```

Two halves must match the vendor partition: the composer interface version, and the Mali driver release.

**PID-namespace note:** inside PID namespaces (Sailfish Sailjail), stock `mali_kbase` context setup calls `find_get_pid(kctx->tgid)` and fails with `Failed to get pid pointer`. [`../common/patches/mali-pid-namespace.patch`](../../common/patches/mali-pid-namespace.patch), applied by `32-build-mali.sh`, uses `get_pid(task_tgid(current))` instead. A locally built module with this change fixed the sandboxed apps on the test phone. The published driver binaries predate it, and the changed build script has not been run end to end.

## 4.7 The vendor overlay

Droidian layers `/usr/lib/droid-vendor-overlay` over the read-only vendor partition before the container starts. The project puts three files there:

| File | Effect |
|---|---|
| `etc/init/android.hardware.graphics.composer@2.3-service.rc` | Defines the 2.3 service |
| `etc/init/android.hardware.graphics.composer@3.1-service.rc` | Empty, so 3.1 never starts |
| `etc/vintf/manifest/manifest_hwcomposer.xml` | Declares HIDL composer 2.3 |

The stock partitions stay untouched.

## 4.8 The module loader

`pacman-modules.sh` reads `/etc/pacman-modules.list`, which the installer derives from the stock `vendor_dlkm` load order. It skips audio, Mali and the `mt6835` clock driver. Then it loads the three Mali modules under a **crash guard**: it writes a flag file, loads, and removes the flag. A panic leaves the flag behind, and the next boot leaves graphics off so you can still log in.

Three drivers are blocked from auto-loading in `/etc/modprobe.d/pacman.conf`: `mtk_gpufreq_mt6835`, `mali_kbase_mt6886` and `mt6886-mt6368`.

## 4.9 Software versions of the tested setup

| Component | Version |
|---|---|
| Kernel | 5.15.104-nothing-pacman |
| Compiler | Android clang 14.0.6 (r450784d) |
| Droidian rootfs and devtools | 101.20261023, API 33 |
| Vendor | Nothing OS 2.6, `U2.6-241021-2253` |
| Mali | r38p1-01eac0 |

---

# 🌌 Part 5: Developer Guide

## 5.1 Repository layout

| Path | Content |
|---|---|
| `config/pacman.env` | Shared configuration for numbered Droidian host scripts; the standalone Fedora helper has its own defaults |
| `../common/keys/` | Public signing keys for the build containers |
| `scripts/` | Numbered steps; `lib.sh` holds the shared safety helpers |
| `scripts/tools/` | Config checker, `init_boot` fitter, build team, third-party fetcher |
| `../common/kernel/debian/` | Droidian kernel packaging |
| `../common/kernel/droidian/` | Device config fragment and `modules.load` |
| `device/` | Files that live on the phone, and `install.sh` |
| `docs/` | Notes, guides and this handbook |
| `team/` | Optional multi-agent build loop |
| `third_party/` | Borrowed tools and their pinned versions |

Ubuntu Touch, Sailfish, FuriOS and Arch live beside `droidian/`. Their READMEs describe different preparation requirements and boot-selection behavior. The kernel/boot stack is shared; a working Droidian screen does not validate the sibling distro builders.

## 5.2 Script conventions

These conventions describe numbered Droidian host scripts. They are not implemented by every script in the repository: direct device helpers, Ubuntu Touch build scripts and sibling distro preparations act directly.

- Source `lib.sh`. It sets strict mode and loads the configuration.
- Wrap every change in `run`, so the default dry run only prints.
- Put `confirm` before anything destructive. It requires the word `YES`.
- Check image sizes with `check_size` before writing.

## 5.3 Kernel configuration order

Later entries win: `gki_defconfig` → `halium.config` → `droidian.config` → `mt6886.config` → `pacman.config` → `container.config`.

## 5.4 `modules.load`

One file name per line, in load order. **No comments**: the packaging turns each line into a `find -name` argument. A name with no matching module is skipped without any error, which is how four display modules went missing. Check the built ramdisk, not the list.

## 5.5 Checks before you commit

```bash
for f in scripts/*.sh scripts/tools/*.sh device/install.sh; do bash -n "$f"; done
./scripts/00-preflight.sh
./scripts/40-flash.sh                        # prints usage
python3 scripts/tools/check-fragments.py --help
```

## 5.6 Contribution rules

- Never commit firmware images, partition dumps, signing keys or passwords.
- Attach evidence: a log, a command's output or a photo.
- Mark unproven values `[VERIFY]` and leave them marked until a device confirms them.
- The numbered Droidian partition flash paths are `40-flash.sh` and `45-flash-stock.sh`. Direct commands and upstream FuriOS/Sailfish payloads can also write partitions; their preparation protections and explicit instructions must be reviewed separately.
- Record results in [`DEVICE_NOTES.md`](DEVICE_NOTES.md).

## 5.7 Open work

1. Flash and test an image built from the new module list.
2. Run `55-device-fixes.sh` against a clean install.
3. Script the root filesystem install (SOP-7).
4. Audio: find why the sound card driver panics.
5. Check Wi-Fi comes back after a restart, and test Bluetooth pairing (SOP-14).
6. Test modem, sensors, camera and power management.
7. Ubuntu Touch: find why its own boot images loop, fix the charger driver panic and the display lag, add AppArmor, and rebuild the image with the current fixes (SOP-16).

---

# 🧊 Part 6: Glossary

| Term | Definition |
|---|---|
| **A/B slots** | Two copies of the boot partitions. The bootloader runs one and keeps the other as a fallback |
| **adb** | Android Debug Bridge, a shell to a running Android or recovery |
| **AIDL / HIDL** | Two generations of Android's interface language for hardware services |
| **AVB / vbmeta** | Android Verified Boot and its metadata partition |
| **BROM** | The chip's built-in download mode |
| **Composer** | The service that puts finished frames on the display |
| **Droidian** | Debian for Android phones |
| **fastboot** | The bootloader's flashing protocol |
| **fastbootd** | A second fastboot, run from userspace, that can resize logical partitions |
| **GKI** | Generic Kernel Image, Google's common kernel with drivers as modules |
| **Halium** | The layer that lets GNU/Linux use Android's hardware drivers |
| **libhybris** | A library that lets glibc programs load Android libraries |
| **Module (`.ko`)** | A driver loaded into the kernel at runtime |
| **odm** | A partition with the manufacturer's board-specific files |
| **Phosh / phoc** | The mobile shell and its compositor |
| **Preloader / lk** | The first two boot stages |
| **super** | The partition that holds the logical partitions |
| **VINTF** | The manifest that lists which hardware services a device provides |

---

# 🦄 Part 7: Reference Guide

## 7.1 Scripts

| Script | Runs on | Writes to the phone |
|---|---|---|
| `00-preflight.sh` | computer | no |
| `05-backup-partitions.sh` | computer | no, reads only |
| `10-prepare-kernel.sh` | computer | no |
| `20-inspect-stock.sh` | computer | no |
| `30-build-kernel.sh` | computer | no |
| `32-build-mali.sh` | computer | no |
| `33-build-connsys.sh` 🟨 | computer | no |
| `35-adaptation-rootfs.sh` ⬜ | computer | no |
| `40-flash.sh kernel \| rootfs <img> \| restore <dir> \| restore-recovery <dir>` | computer | **yes** |
| `45-flash-stock.sh os \| firmware \| undo <dir>` | computer | **yes** |
| `50-fedora-distrobox.sh` ⬜ | phone | installs packages |
| `55-device-fixes.sh` 🟨 | computer | installs files over SSH |

## 7.2 Configuration variables

| Variable | Meaning |
|---|---|
| `WORK_ROOT` | Working folder, `~/droidian-pacman` |
| `KERNEL_UPSTREAM`, `KERNEL_BRANCH` | Nothing's kernel source, `mt6886/Pacman/t` |
| `MODULES_UPSTREAM`, `MODULES_DIR` | Nothing's out-of-tree modules |
| `KERNEL_FORK` | Your fork |
| `FASTBOOT_PRODUCT` | Expected product name |
| `STOCK_FIRMWARE_DIR` | Unpacked stock firmware |
| `FLASH_SLOT`, `RECOVERY_SLOT` | Where Droidian goes, and what to protect |
| `DROIDIAN_API` | `33` |
| `DRY_RUN` | `1` prints, `0` acts |

## 7.3 Addresses and credentials

| Item | Value |
|---|---|
| Halium debug shell | `telnet 192.168.2.15` |
| Droidian over USB | `ssh droidian@10.15.19.82` |
| Computer side of that link | `10.15.19.100` |
| Default password | `1234` |

## 7.4 Key combinations

| Keys (from power off) | Result |
|---|---|
| Power | Normal start |
| Volume Down + Power | Bootloader |
| Power, held long (while on) | Forced restart |

## 7.5 Quick commands

```bash
# bootloader
fastboot getvar all
fastboot set_active a
fastboot reboot bootloader

# phone
systemctl status phosh pacman-modules android-odm.mount
lsmod; ls /dev/dri /dev/mali0
getprop | grep init.svc
sudo lxc-attach -n android -- /system/bin/service list
sudo lxc-attach -n android -- /system/bin/lshal
```

## 7.6 Related documents

- [`../../README.md`](../../README.md): project overview and credits
- [`../SETUP_GUIDE.md`](../SETUP_GUIDE.md): the original gated setup plan
- [`DEVICE_NOTES.md`](DEVICE_NOTES.md): the running hardware record
- [`MODULES.md`](MODULES.md): kernel module background
- [`DOWNLOADS.md`](DOWNLOADS.md): firmware sources

## PDF generation

The Markdown is the editable source of truth. From the repository root, run:

```bash
python3 droidian/docs/build_handbook_pdf.py
```

The generator requires Python `markdown-it-py` (`markdown_it`), `reportlab`, and fontconfig with Noto or DejaVu Sans/Mono fonts. It renders the full text, tables, nested fenced code blocks, bookmarks/outlines, internal section links, and external links into `HANDBOOK.pdf`; unsupported decorative emoji are replaced with plain labels in the PDF. Regenerating documentation does not validate the commands against a phone.
