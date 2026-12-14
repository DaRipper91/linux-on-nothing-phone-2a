<p align="center">
  <img src="droidian/docs/assets/banner.svg" alt="Linux on Nothing Phone (2a): five experimental distro bring-ups, recorded device results" width="100%">
</p>

<p align="center">
  <a href="https://github.com/DaRipper91/linux-on-nothing-phone-2a"><img alt="Device: Nothing Phone (2a) pacman" src="https://img.shields.io/badge/device-Nothing_Phone_(2a)__%7C__pacman-141814?style=flat-square&labelColor=0B0D0A&color=FFB020"></a>
  <a href="common/kernel/debian/kernel-info.mk"><img alt="Kernel: 5.15 GKI mt6886" src="https://img.shields.io/badge/kernel-5.15__GKI__mt6886-141814?style=flat-square&labelColor=0B0D0A&color=7FE7D6"></a>
  <a href="droidian/config/pacman.env"><img alt="Vendor: NothingOS 2.6 API 33" src="https://img.shields.io/badge/vendor-NothingOS_2.6__API33-141814?style=flat-square&labelColor=0B0D0A&color=7CFF6B"></a>
  <a href="droidian/scripts/lib.sh"><img alt="Safety: DRY_RUN default" src="https://img.shields.io/badge/safety-DRY__RUN%3D1__default-141814?style=flat-square&labelColor=0B0D0A&color=FF5A3D"></a>
  <a href="droidian/SETUP_GUIDE.md"><img alt="Bring-up: 3 gates" src="https://img.shields.io/badge/bring--up-3__gates-141814?style=flat-square&labelColor=0B0D0A&color=FFB020"></a>
</p>

# Linux on Nothing Phone (2a)

**Linux on a real Nothing Phone (2a): codename `pacman`, MediaTek MT6886.**  
As of the 2026-12-14 evidence review, Droidian boots to a working touchscreen. Ubuntu Touch, Sailfish OS and FuriOS boot too, experimentally, each from its own file on the data partition. Arch Linux ARM also boots natively and draws a panel test pattern, but has no working desktop yet. The repository contains kernel packaging, device patches, preparation scripts and evidence from the test phone. Droidian’s host flashing scripts default to dry-run; the other distro scripts modify image files directly and must be used according to their own instructions.

| Build | Folder | Interface | State |
|---|---|---|---|
| **Droidian** | [`droidian/`](droidian/) | Phosh, or KDE Plasma Mobile | 🟩 Phosh boots with touch. 🟨 Plasma Mobile runs with patched buttons and keyboard; the window manager has crashed twice ([SOP-15](droidian/docs/HANDBOOK.md#sop-15-kde-plasma-mobile-)) |
| **Ubuntu Touch** | [`ubuntu-touch/`](ubuntu-touch/) | Lomiri | 🟨 Lomiri works after manual fixes with Droidian’s boot images. Published rootfs predates fixes; no sound, random reboots |
| **Sailfish OS** | [`sailfish/`](sailfish/) | Lipstick (Silica) | 🟨 Boots, touch and Wi-Fi work, survives restarts. Photos work; no sound, video recording or Bluetooth; GNSS no fix; mobile service untested |
| **FuriOS** | [`furios/`](furios/) | Phosh | 🟨 Boots, touch and Wi-Fi work. No sound, no mobile service |
| **Arch Linux ARM** | [`arch/`](arch/) | KDE Plasma | 🟨 Native boot and display test pattern work; no desktop or login screen yet. Development paused ([notes](arch/README.md)) |

> 🎯 **The goal:** each distro installs, boots and works by itself. Where that stands and the plan: [project handbook](PROJECT_HANDBOOK.md). Working rules: [AGENTS.md](AGENTS.md).

> 📘 **Start here: the [Master Handbook](droidian/docs/HANDBOOK.md)** ([PDF](droidian/docs/HANDBOOK.pdf)). Installation step by step, troubleshooting by symptom (black screen, boot loops, no SSH, flashing and build errors), how the port works, and a command reference. Each procedure is marked proven, assembled or untested. [REPORT.md](REPORT.md) tracks the dated evidence, known failures and remaining verification across all five distros. The handbook covers the Droidian installation and shared boot stack; follow each distro’s own README for its preparation and switching behavior.

It is built for two audiences at once: the human holding the device, and the agent executing kernel/adaptation work through PRs under [`AGENT_BRIEF.md`](droidian/AGENT_BRIEF.md).

<p align="center">
  <img src="droidian/docs/assets/mascot-transform.gif" alt="Dated evidence summary for Droidian, Ubuntu Touch, Sailfish OS, FuriOS and Arch Linux ARM; limitations remain visible" width="100%">
</p>

[Static version](droidian/docs/assets/mascot-transform.svg)

> Illustrated summary of recorded device results. The [screenshots](#screenshots), distro notes and [release inventory](#release-downloads) provide the supporting evidence; this animation is not a live device session.

<p align="center">
  <img src="droidian/docs/assets/divider.svg" alt="section divider" width="100%">
</p>

## Installation scope and limits

- **Experimental device ports.** A working session on the test phone does not prove a fresh build or installation. Droidian’s guarded flash scripts require `DRY_RUN=0` and confirmation for writes. The other distro preparation and setup scripts do not share those guards.
- **Not a generic Droidian device tree.** Values are pinned to Nothing Phone (2a) / `pacman` / MT6886 / Nothing OS 2.6: an Android 14 system on an Android 13 vendor (API 33, VNDK 33). A real device check in [`docs/DEVICE_NOTES.md`](droidian/docs/DEVICE_NOTES.md) must confirm or correct each `[VERIFY]` before trusting it.
- **Not a bootloader gamble.** [`scripts/45-flash-stock.sh`](droidian/scripts/45-flash-stock.sh) hard-refuses `preloader` and `lk`. mtkclient is treated as broken for this device (its download agent is rejected with `DAA_SIG_VERIFY_FAILED`); Nothing's signed download path is the documented escape hatch.
- **Not "flash and pray".** Back up partitions before flashing, preserve the recovery slot, and record evidence at each bring-up gate before advancing to the next stage.

## Core pillars

- **Real device stack, no fantasy layers.** Stock Nothing OS 2.6 vendor (API 33) stays underneath; the Nothing 5.15 GKI kernel carries Halium/Droidian config; Droidian, Ubuntu Touch, Sailfish OS, FuriOS and Arch use rootfs image files on `userdata`. Fedora in distrobox remains an untested optional plan. See [the stack](#stack).
- **Droidian host scripts default to dry-run.** [`config/pacman.env`](droidian/config/pacman.env) sets `DRY_RUN="${DRY_RUN:-1}"`; [`scripts/lib.sh`](droidian/scripts/lib.sh) makes every `run()` print before it acts, and `confirm()` requires typing `YES` for real destructive actions. Set `DRY_RUN=0` only when you mean it.
- **Droidian’s partition-writing entry points.** [`scripts/40-flash.sh`](droidian/scripts/40-flash.sh) and [`scripts/45-flash-stock.sh`](droidian/scripts/45-flash-stock.sh) provide the guarded kernel/rootfs/restore and stock-flash paths. [`scripts/50-fedora-distrobox.sh`](droidian/scripts/50-fedora-distrobox.sh) runs on the phone and installs packages there; [`scripts/55-device-fixes.sh`](droidian/scripts/55-device-fixes.sh) installs modules and config over SSH on a phone already running Droidian; distro preparation and setup scripts also write image or system files directly; consult their READMEs before running them.
- **A/B slots treated as a safety system.** Droidian targets `FLASH_SLOT`; OrangeFox recovery (inside `vendor_boot`) stays on `RECOVERY_SLOT`. The kernel flash aborts when `FLASH_SLOT == RECOVERY_SLOT`.
- **Agent-ready, evidence-first.** [`AGENT_BRIEF.md`](droidian/AGENT_BRIEF.md) defines K/A/D task lanes, STOP gates, and a no-guessing rule; live device facts accumulate in [`docs/DEVICE_NOTES.md`](droidian/docs/DEVICE_NOTES.md).

## Contents

- [Builds](#linux-on-nothing-phone-2a)
- [Screenshots](#screenshots)
- [Release downloads](#release-downloads)
- [Stack](#stack)
- [Bring-up gates](#bring-up-gates)
- [Quickstart](#quickstart)
- [Ubuntu Touch](#ubuntu-touch)
- [The flash paths](#the-flash-paths)
- [Scripts & config](#scripts--config)
- [Repo map](#repo-map)
- [Agent / build-debug docs](#agent--build-debug-docs)
- [Hardware status](#hardware-status)
- [Recovery & restore](#recovery--restore)
- [Contributing / local checks](#contributing--local-checks)
- [Visual assets and evidence](#visual-assets-and-evidence)
- [👑 Thank you, Queen Dee](#-thank-you-queen-dee-)

<p align="center">
  <img src="droidian/docs/assets/divider.svg" alt="section divider" width="100%">
</p>

## Screenshots

Captured on a real Nothing Phone (2a). Select a screenshot to view it at full size. Build status and known limitations are listed above.

### Droidian

<p align="center">
  <a href="droidian/docs/assets/screenshots/3-droidian-plasma-mobile-lockscreen.png"><img src="droidian/docs/assets/screenshots/3-droidian-plasma-mobile-lockscreen.png" alt="Droidian: Plasma Mobile lock screen" width="220"></a>
</p>

### FuriOS

<p align="center">
  <a href="droidian/docs/assets/screenshots/4-furios-terminal-clean.png"><img src="droidian/docs/assets/screenshots/4-furios-terminal-clean.png" alt="FuriOS: retouched terminal preview (terminal error text cleared for presentation)" width="220"></a>
</p>

Retouched terminal preview: terminal error text was cleared for presentation (the unedited original capture is retained separately). FuriOS boot, touch and Wi-Fi status are supported by separate device observations.

### Sailfish OS

<p align="center">
  <a href="droidian/docs/assets/screenshots/8-sailfish-about-nothing-phone-2a.png"><img src="droidian/docs/assets/screenshots/8-sailfish-about-nothing-phone-2a.png" alt="Sailfish OS: About page on Nothing Phone (2a)" width="220"></a>
</p>

### Ubuntu Touch

<p align="center">
  <a href="droidian/docs/assets/screenshots/11-ubuntu-touch-about-nothing-phone-2a.png"><img src="droidian/docs/assets/screenshots/11-ubuntu-touch-about-nothing-phone-2a.png" alt="Ubuntu Touch: About page on Nothing Phone (2a)" width="220"></a>
</p>

### Arch Linux ARM — display test

<p align="center">
  <a href="droidian/docs/assets/screenshots/5-arch-test-pattern-photo.jpg"><img src="droidian/docs/assets/screenshots/5-arch-test-pattern-photo.jpg" alt="Arch Linux ARM: color test pattern drawn directly on the Nothing Phone (2a) display with modetest" width="220"></a>
</p>

Arch Linux ARM booted natively, confirmed over USB SSH from an Asahi Linux MacBook. The photo shows a `modetest` color pattern drawn directly on the phone's panel through `mediatek-drm` KMS. A desktop or login screen has not appeared on the device yet; development is paused. See the [Arch notes](arch/README.md) and [paused work-in-progress release](https://github.com/DaRipper91/linux-on-nothing-phone-2a/releases/tag/arch-20261214-wip).

## Release downloads

All five releases are experimental prereleases. The attached artifacts differ:

| Distro | Published artifacts | Verification limit |
|---|---|---|
| [Droidian](https://github.com/DaRipper91/linux-on-nothing-phone-2a/releases/tag/droidian-20261214-experimental) | Eight kernel modules plus source archives | Modules target `5.15.104-nothing-pacman`; no complete installation image is attached. Current build/install scripts have not been verified end to end |
| [Ubuntu Touch](https://github.com/DaRipper91/linux-on-nothing-phone-2a/releases/tag/ut-20261213-experimental) | Compressed rootfs, historical boot artifacts and checksums | Rootfs predates the manual display/service fixes. Its boot images boot-looped: retain Droidian’s working boot stack |
| [Sailfish OS](https://github.com/DaRipper91/linux-on-nothing-phone-2a/releases/tag/sailfish-20261214-experimental) | Source/build scripts | Prepare the upstream FLX1 community image before boot; current scripts not tested end to end |
| [FuriOS](https://github.com/DaRipper91/linux-on-nothing-phone-2a/releases/tag/furios-20261214-experimental) | Source/build scripts | Prepare only the upstream FLX1s userdata payload; never flash its firmware. Current scripts not tested end to end |
| [Arch Linux ARM](https://github.com/DaRipper91/linux-on-nothing-phone-2a/releases/tag/arch-20261214-wip) | Source/build scripts | Native boot and panel test observed; no desktop/login screen. Development paused |

<p align="center">
  <img src="droidian/docs/assets/demo-dry-run.gif" alt="Illustrated release artifact inventory: Droidian modules, outdated Ubuntu Touch rootfs, and source scripts for Sailfish OS, FuriOS and Arch" width="100%">
</p>

[Static version](droidian/docs/assets/demo-dry-run.svg)

The gallery shows the manually prepared test phone. It does not establish that the release downloads reproduce those results without the documented fixes.

## Stack

<p align="center">
  <img src="droidian/docs/assets/sec-stack.svg" alt="01 Software Stack" width="100%">
</p>

<p align="center">
  <img src="droidian/docs/assets/stack.svg" alt="Shared Nothing 5.15 boot stack with four Android-HAL mobile interfaces and Arch native KMS; Fedora container untested" width="100%">
</p>

| Layer | What lives here | Where it lands | Source of truth |
|---|---|---|---|
| Fedora (untested plan) | Optional `dnf`, user apps, exported desktop entries | Proposed distrobox container on Droidian | [`scripts/50-fedora-distrobox.sh`](droidian/scripts/50-fedora-distrobox.sh) |
| Droidian userspace | Debian trixie + Phosh or Plasma Mobile + adaptation package | `userdata` | [`scripts/35-adaptation-rootfs.sh`](droidian/scripts/35-adaptation-rootfs.sh) |
| Halium / libhybris | Android HAL bridge | Droidian side + vendor blobs | [`AGENT_BRIEF.md`](droidian/AGENT_BRIEF.md), [`docs/DEVICE_NOTES.md`](droidian/docs/DEVICE_NOTES.md) |
| Kernel (ours) | Nothing 5.15 GKI + Halium/Droidian config | `boot` / `init_boot` / `vendor_boot` / `vbmeta` | [`common/kernel/debian/kernel-info.mk`](common/kernel/debian/kernel-info.mk), [`common/kernel/droidian/pacman.config`](common/kernel/droidian/pacman.config) |
| Stock vendor (untouched) | Nothing OS 2.6 vendor, VNDK 33, firmware bits | `vendor*`, `dtbo`, firmware partitions | [`config/pacman.env`](droidian/config/pacman.env), [`docs/DOWNLOADS.md`](droidian/docs/DOWNLOADS.md) |
| Hardware | MT6886 / Dimensity 7200 Pro, A/B slots, fastbootd | physical device | [`scripts/00-preflight.sh`](droidian/scripts/00-preflight.sh) |

<p align="center">
  <img src="droidian/docs/assets/fedora-stack.gif" alt="Patch and build evidence summary: shared kernel, display fixes, drivers and distro preparation; Fedora distrobox remains untested" width="100%">
</p>

[Static version](droidian/docs/assets/fedora-stack.svg)

<p align="center">
  <img src="droidian/docs/assets/config-merge.svg" alt="Declared kernel config merge order from GKI through Halium, Droidian and device fragments; check-fragments.py checks generated settings" width="100%">
</p>

## Bring-up gates

<p align="center">
  <img src="droidian/docs/assets/sec-gates.svg" alt="02 Bring-Up Gates" width="100%">
</p>

<p align="center">
  <img src="droidian/docs/assets/gates.svg" alt="Bring-up gates: Gate 1 kernel boots with telnet, Gate 2 Droidian SSH works, Gate 3 Phosh touch works" width="100%">
</p>

| Gate | Pass means | Required evidence |
|---|---|---|
| **Gate 1** — kernel boots | Our kernel boots and USB debug networking comes up | host `dmesg -w` / `ip -br link`, telnet shell at `192.168.2.15`, saved `dmesg` under `docs/logs/` |
| **Gate 2** — Droidian boots | Droidian rootfs boots and SSH answers | `ssh droidian@10.15.19.82` (verify address via `ip neigh` if needed); change default password `1234` immediately |
| **Gate 3** — UI usable | Phosh renders on screen and touch responds | screen + touch confirmation; then proceed through [`docs/DEVICE_NOTES.md`](droidian/docs/DEVICE_NOTES.md) hardware checklist |

These are Droidian bring-up checkpoints, not uncompleted milestones: USB SSH and a working Phosh touchscreen have been observed. For a fresh installation, stop at a failed checkpoint and capture logs before proceeding. The tested rootfs route copied the official API 33 image and devtools onto the data partition manually; it did not validate the full rootfs-builder/fastboot workflow. Arch has separate native-boot and panel-test evidence, with no desktop checkpoint passed.

<p align="center">
  <img src="droidian/docs/assets/divider.svg" alt="section divider" width="100%">
</p>

## Quickstart

<p align="center">
  <img src="droidian/docs/assets/sec-quickstart.svg" alt="03 Quickstart and Pipeline" width="100%">
</p>

<p align="center">
  <img src="droidian/docs/assets/pipeline.svg" alt="Build and device evidence pipeline distinguishing observed manual fixes from unverified rebuilds and guarded Droidian flashing" width="100%">
</p>

### 0) Requirements

| Need | Why | Notes |
|---|---|---|
| x86_64 Linux build host for the configured containers | `BUILD_IMAGE` and `ROOTFS_IMAGE` are pinned to amd64 | ~60 GB free. An Asahi ARM64 MacBook was used for USB diagnostics and preparation; that does not validate these container builds natively on ARM64 |
| `git`, `docker` / container engine, `adb`, `fastboot`, `python3`, `sha256sum` | preflight / build / flash checks | [`scripts/00-preflight.sh`](droidian/scripts/00-preflight.sh) verifies tool presence |
| Unlocked Nothing Phone (2a) | fastboot flashing required | unlocking wipes all user data |
| Nothing OS 2.6 firmware (`U2.6-241021-2253`) | vendor API 33 matches `DROIDIAN_API=33` | keep `SHA256SUMS` alongside images |
| Backup target (second disk / cloud) | `nvram`, `nvdata`, `nvcfg`, `protect1`, `protect2` are irreplaceable | IMEI and radio calibration have no restore image |

### 1) Configure

```bash
git clone https://github.com/DaRipper91/linux-on-nothing-phone-2a.git
cd linux-on-nothing-phone-2a/droidian   # the Droidian commands below run from here
$EDITOR config/pacman.env
```

Minimum values to complete before the matching step:

```bash
# config/pacman.env
KERNEL_FORK="git@github.com:<you>/android_kernel_5.15_nothing_mt6886.git"
STOCK_FIRMWARE_DIR="$HOME/droidian-pacman/stock/U2.6"
FLASH_SLOT="a"        # Droidian target slot
RECOVERY_SLOT="b"     # OrangeFox slot — must differ from FLASH_SLOT
# Leave the DRY_RUN line in the file as it is; set DRY_RUN=0 on the command line to act.
```

### 2) Preflight (read-only; expects Android over adb)

```bash
./scripts/00-preflight.sh
```

If a required tool is missing, preflight stops at once. Example from a host without Docker:

```text
[info] Host checks
[fail] missing tools: docker
```

With a phone attached over adb, preflight prints Android release, build, vendor manufacturer/model/device, active slot, verified-boot state, and vendor API level — and warns when `vendor API != DROIDIAN_API`.

### 3) Backup before anything risky

```bash
./scripts/05-backup-partitions.sh            # dry run — prints what it would copy
INCLUDE_SUPER=1 DRY_RUN=0 ./scripts/05-backup-partitions.sh  # include super for stock undo
```

The default backup omits `super`, `userdata` and low-level block aliases/OTP. `INCLUDE_SUPER=1` adds the roughly 9 GB `super.img` required by `45-flash-stock.sh undo`; it still does not back up user data. Copy the backup folder to a second location. Repeat after the Android 14 downgrade; that second backup is your restore point for every later step.

### 4) Kernel prep / inspect / build

```bash
./scripts/10-prepare-kernel.sh               # dry run
DRY_RUN=0 ./scripts/10-prepare-kernel.sh     # clone Nothing kernel/modules, lay down Droidian packaging + fragments

DRY_RUN=0 ./scripts/20-inspect-stock.sh       # pulls /proc/config.gz + cmdline + module lists; unpacks stock images
DRY_RUN=0 ./scripts/30-build-kernel.sh        # releng-build-package inside quay.io/droidian/build-essential
```

Build outputs land in `$PACKAGES_DIR/*.deb` and `$WORK_ROOT/images/{boot,init_boot,vendor_boot,vbmeta}.img`, plus `$WORK_ROOT/images/kernel.config` for diffing against stock.

### 5) Flash (manual, deliberate)

```bash
adb reboot bootloader
./scripts/40-flash.sh kernel             # review planned writes and configured slot checks
DRY_RUN=0 ./scripts/40-flash.sh kernel   # checks actual fastboot product; type YES to confirm
fastboot reboot
```

For the planned sequence — stock downgrade, adaptation / rootfs and Gate 2 / Gate 3, plus the untested optional Fedora container — follow [`SETUP_GUIDE.md`](droidian/SETUP_GUIDE.md). It defines the exact order and every stop condition.

<p align="center">
  <img src="droidian/docs/assets/divider.svg" alt="section divider" width="100%">
</p>

### 6) From a booted Droidian to a working screen

The full step-by-step, with troubleshooting, is in the **[Master Handbook](droidian/docs/HANDBOOK.md)**.

Flashing the kernel is not enough on its own: the phone boots but the screen stays black until the steps below are done.

1. **Install the Droidian root filesystem.** The tested route used the official API 33 `rootfs.img` and devtools from Droidian's nightlies, copied to `userdata` by hand. The current adaptation/rootfs builder and device-fix installer have not been validated as a complete replacement for that manual route.
2. **Connect over USB.** With devtools installed the phone answers SSH at `droidian@10.15.19.82`. The default password is `1234`: change it.
3. **Build the GPU driver** on the build host:
   ```bash
   DRY_RUN=0 ./scripts/32-build-mali.sh
   ```
   Prebuilt copies for kernel `5.15.104-nothing-pacman` are in [`common/drivers/`](common/drivers/).
4. **Install the fixes** (modules, composer overlay, `odm` mount, boot-time loader), then reboot the phone:
   ```bash
   DRY_RUN=0 ./scripts/55-device-fixes.sh
   ```

`55-device-fixes.sh` collects fixes that were first applied by hand on the test phone; the script itself has not yet been run against a device. Audio does not work: the sound card driver panics the kernel and is not loaded. See [`docs/DEVICE_NOTES.md`](droidian/docs/DEVICE_NOTES.md) for what each fix does.

### 7) Wi-Fi and Bluetooth

Build the drivers with `DRY_RUN=0 ./scripts/33-build-connsys.sh`. The radio needs **both** drivers, even for Wi-Fi alone. `pacman-wifi.service` loads them at boot (not yet checked through a restart), and [`common/wifi-up.sh`](common/wifi-up.sh) loads them by hand. See [SOP-14](droidian/docs/HANDBOOK.md#sop-14-wi-fi-and-bluetooth-).

## Ubuntu Touch

Ubuntu Touch boots to Lomiri on the 2a. It borrows Droidian's boot images, so **install Droidian first**:

1. Move Droidian's `rootfs.img` on the data partition aside.
2. Put the Ubuntu Touch system image from the [releases page](https://github.com/DaRipper91/linux-on-nothing-phone-2a/releases) there as `ubuntu.img`.
3. Restart.

> **Do not flash the boot images in `ubuntu-touch/images/`.** They boot-looped, and the cause is not known.

The published image predates the current fixes, so read [`ubuntu-touch/README.md`](ubuntu-touch/README.md) before trying it: what works, what does not, and the fixes it needs. Optional extras (screen fit, writable system, an update picker) are in [`ubuntu-touch/tweaks/`](ubuntu-touch/tweaks/README.md).

## The flash paths

<p align="center">
  <img src="droidian/docs/assets/sec-flash.svg" alt="04 Flash Paths and A/B Slots" width="100%">
</p>

<p align="center">
  <img src="droidian/docs/assets/slots.svg" alt="A/B slot map showing Droidian flashed to slot A and OrangeFox recovery kept on slot B, with protected partitions marked" width="100%">
</p>

```text
$ ./scripts/40-flash.sh
[fail] usage: scripts/40-flash.sh kernel | rootfs <image> | restore <dir> | restore-recovery <dir>

$ ./scripts/45-flash-stock.sh
[fail] usage: scripts/45-flash-stock.sh os | firmware | undo <backup-dir>
```

| Command | What it does | Risk class |
|---|---|---|
| `./scripts/40-flash.sh kernel` | Flashes `boot`/`init_boot`/`vendor_boot`/`vbmeta` to `FLASH_SLOT`, then sets that slot active | **Yes** — phone write. Aborts if `FLASH_SLOT == RECOVERY_SLOT`; aborts on wrong fastboot product. |
| `./scripts/40-flash.sh rootfs <image>` | Flashes the Droidian userdata image | **Yes** — wipes `userdata`. |
| `./scripts/40-flash.sh restore <dir>` | Restores backed-up boot set to `FLASH_SLOT` over fastboot | **Yes** — phone write, but this is the escape hatch. |
| `./scripts/40-flash.sh restore-recovery <dir>` | Restores over adb from OrangeFox recovery | **Yes** — phone write; verifies sha256 after every `dd`. |
| `./scripts/45-flash-stock.sh os` | Downgrades slot A to Nothing OS 2.6 (boot set + logical partitions) | **Yes** — wipes data. Never touches `preloader`/`lk`. |
| `./scripts/45-flash-stock.sh firmware` | Optional firmware partitions (modem, tee, wifi, gz, ...) | **Riskier / untested mix.** Run only after stage 1 proves insufficient. |
| `./scripts/45-flash-stock.sh undo <backup>` | Replays stock backup images | **Yes** — recovery path. |

**Guards in Droidian’s host flashing code:**

- `DRY_RUN` defaults to `1` in [`config/pacman.env`](droidian/config/pacman.env).
- `run()` prints `[dry]` and skips execution unless `DRY_RUN=0` ([`scripts/lib.sh`](droidian/scripts/lib.sh)).
- `confirm()` requires the literal word `YES` for real destructive actions.
- `fb()` in [`scripts/45-flash-stock.sh`](droidian/scripts/45-flash-stock.sh) refuses `preloader*` / `lk*`.
- Kernel flash refuses when `FLASH_SLOT == RECOVERY_SLOT`.

## Scripts & config

| Script | Role | Writes to phone? |
|---|---|---:|
| [`scripts/00-preflight.sh`](droidian/scripts/00-preflight.sh) | Host tools, disk, docker, adb device identity / API / slot / root | no |
| [`scripts/05-backup-partitions.sh`](droidian/scripts/05-backup-partitions.sh) | Raw partition backup over adb root shell; sha256 verification | no (reads only) |
| [`scripts/10-prepare-kernel.sh`](droidian/scripts/10-prepare-kernel.sh) | Clones Nothing kernel + modules; applies Droidian packaging / fragments | no |
| [`scripts/20-inspect-stock.sh`](droidian/scripts/20-inspect-stock.sh) | Pulls stock config / cmdline / modules; unpacks boot images; writes report | no |
| [`scripts/30-build-kernel.sh`](droidian/scripts/30-build-kernel.sh) | Runs `releng-build-package` in the Droidian container; collects images | no |
| [`scripts/32-build-mali.sh`](droidian/scripts/32-build-mali.sh) | Builds matching Mali r38p1 GPU modules against the kernel output | no |
| [`scripts/33-build-connsys.sh`](droidian/scripts/33-build-connsys.sh) | Connectivity driver build recipe; current script unverified end to end | no |
| [`scripts/35-adaptation-rootfs.sh`](droidian/scripts/35-adaptation-rootfs.sh) | `init` / `package` / `add-kernel` / `index` / `rootfs` adaptation flow | no |
| [`scripts/40-flash.sh`](droidian/scripts/40-flash.sh) | kernel / rootfs / restore / restore-recovery | **YES** |
| [`scripts/45-flash-stock.sh`](droidian/scripts/45-flash-stock.sh) | stock `os` / `firmware` / `undo` | **YES** |
| [`scripts/50-fedora-distrobox.sh`](droidian/scripts/50-fedora-distrobox.sh) | Proposed podman + distrobox + Fedora setup; untested on the phone | no flashing, but installs packages on the phone |
| [`scripts/55-device-fixes.sh`](droidian/scripts/55-device-fixes.sh) | Sends modules, overlay and boot services over SSH; current installer unverified on device | **YES**, installs system files |

Key knobs in [`config/pacman.env`](droidian/config/pacman.env): `KERNEL_FORK`, `KERNEL_BRANCH`, `DROIDIAN_API`, `FASTBOOT_PRODUCT`, `FLASH_SLOT`, `RECOVERY_SLOT`, `STOCK_FIRMWARE_DIR`, `DRY_RUN`.

## Repo map

```text
.
├── README.md                  # this file
├── REPORT.md                  # done, planned, next
├── common/                    # hardware layer every distro shares
│   ├── sparse/                # files installed on the phone
│   ├── kernel/                # kernel packaging, config fragments, patches
│   ├── drivers/               # prebuilt GPU, Wi-Fi and Bluetooth modules
│   ├── patches/               # vendor driver patches
│   └── keys/                  # public keys for the build containers
├── droidian/                  # the Droidian build (run its commands from here)
│   ├── SETUP_GUIDE.md         # ordered operator guide (gates + restore)
│   ├── AGENT_BRIEF.md         # agent rules + K/A/D task lanes
│   ├── config/pacman.env      # numbered Droidian host-script configuration
│   ├── scripts/               # 00-preflight ... 55-device-fixes, tools/
│   ├── device/                # Droidian-only installer and Plasma patches
│   ├── docs/                  # HANDBOOK (.md/.pdf), guides, device notes, assets
│   ├── team/                  # team service / timer
│   └── third_party/           # reference material under its own licences
├── sailfish/                  # Sailfish OS build and extras scripts, notes
├── furios/                    # FuriOS build and extras scripts
├── arch/                      # Arch Linux ARM experiment (paused)
└── ubuntu-touch/              # Ubuntu Touch
    ├── images/                # boot images (they loop, do not flash) and checksums
    ├── port/                  # device settings, overlay fixes, build script
    ├── tweaks/                # screen fit, writable system, update picker
    └── kernel/                # AppArmor fragment and build script
```

## Agent / build-debug docs

<p align="center">
  <img src="droidian/docs/assets/sec-agents.svg" alt="05 Agent Lanes and Docs Suite" width="100%">
</p>

<p align="center">
  <img src="droidian/docs/assets/agent-lanes.svg" alt="Agent task lanes K, D, and A from AGENT_BRIEF.md separated from physical hardware flashing by human STOP gates" width="100%">
</p>

The docs suite carries guardrails and templates for the humans and agents doing the porting work:

- [Architecture & invariants](droidian/docs/architecture.md) — what must remain true while porting.
- [Build & inspect kernel](droidian/docs/guides/build-kernel.md) — host build path, artifacts, config diff procedure.
- [Flash, backup & recovery](droidian/docs/guides/flash-and-recovery.md) — slot model, dry-run / YES flow, restore routes.
- [Agent task board (template)](droidian/docs/guides/agent-task-board.md) — K/A/D task tracking with evidence fields.
- [Debug log template](droidian/docs/guides/debug-log-template.md) — Gate 1 / boot failure capture without guesswork.
- [Master Handbook](droidian/docs/HANDBOOK.md) — install, troubleshooting, internals and reference ([PDF](droidian/docs/HANDBOOK.pdf)).
- [Docs index](droidian/docs/README.md) — map of the documentation tree.

## Hardware status

<p align="center">
  <img src="droidian/docs/assets/sec-hardware.svg" alt="06 Hardware Telemetry" width="100%">
</p>

<p align="center">
  <img src="droidian/docs/assets/hardware-blueprint.svg" alt="Dated Droidian hardware observations and limitations on the Nothing Phone (2a), with failed services and untested features distinguished" width="100%">
</p>

This table is for **Droidian**; each of [Ubuntu Touch](ubuntu-touch/README.md), [Sailfish OS](sailfish/README.md), [FuriOS](furios/README.md) and [Arch](arch/README.md) has its own status list. Droidian first reached its home screen on a real 2a on 2026-12-13. Everything marked untested has not been tried. Details and known problems are in [`docs/DEVICE_NOTES.md`](droidian/docs/DEVICE_NOTES.md).

| Subsystem | State | Notes |
|---|---|---|
| Display / GPU (hybris) | 🟩 works | Needs `32-build-mali.sh` and `55-device-fixes.sh` |
| Touch | 🟨 partial | Detected and usable; first-boot setup was rough |
| Brightness / backlight | ⬜ untested | |
| Battery / charging | ⬜ untested | |
| Wi-Fi | 🟩 connects | `pacman-wifi.service` loads the drivers at boot; not yet checked through a restart |
| Bluetooth | 🟨 adapter appears | pairing untested; `bluebinder` is masked because it restarted non-stop |
| Audio (speaker / mic / earpiece) | 🟥 broken | Sound card driver panics the kernel, so it is not loaded |
| Modem: data | 🟥 unavailable | `ofono` failed; working mobile data not established |
| Modem: calls / SMS | 🟨 service failed | `ofono` failed; calls unavailable, SMS functionality untested |
| GPS | ⬜ untested | |
| Sensors (accel, prox, light) | 🟨 service failed | `iio-sensor-proxy` failed; rotation unavailable. Proximity module loads; sensor functions untested |
| Vibration | ⬜ untested | |
| Flashlight | ⬜ untested | |
| Camera (back / front) | ⬜ untested | |
| Fingerprint | 🟥 service failed | `droidian-fpd` failed; fingerprint functionality not established |
| Glyph lights | ⬜ untested | |
| Suspend / resume | 🟨 partial | Screen off and on with Power works; deep sleep untested |
| Fedora distrobox | ⬜ untested | phase 4, after stable Droidian base |

## Recovery & restore

<p align="center">
  <img src="droidian/docs/assets/sec-recovery.svg" alt="07 Recovery and Escape Routes" width="100%">
</p>

<p align="center">
  <img src="droidian/docs/assets/recovery-matrix.svg" alt="Recovery and escape-hatch decision matrix mapping failure states to fastboot restore, OrangeFox slot B, and Nothing OS 2.6 stock restore, with hard-blocked preloader/lk/mtkclient lane" width="100%">
</p>

- **Kernel bad, userdata intact:** `DRY_RUN=0 ./scripts/40-flash.sh restore <android14-backup-dir>`.
- **Rescue slot needed:** `fastboot set_active <recovery slot>` then `fastboot reboot recovery`, or use `restore-recovery` over adb from OrangeFox.
- **After userdata flash:** restore with the Nothing OS 2.6 fastboot ROM flow (`45-flash-stock.sh os` / official images). Android setup starts over.
- **Never rely on:** mtkclient preloader bypass on this device, or blind `preloader` / `lk` downgrades.

## Contributing / local checks

This is a hardware port kit, not a unit-test-heavy application. The useful checks are static and safety-oriented:

```bash
cd droidian
for f in scripts/*.sh scripts/tools/team.sh; do bash -n "$f"; done   # shell syntax
./scripts/00-preflight.sh                                   # host / tool sanity (read-only)
./scripts/40-flash.sh                                       # prints guarded usage
python3 scripts/tools/check-fragments.py --help             # fragment checker entry
bash docs/assets/src/build.sh                               # regenerate visual assets
```

## Visual assets and evidence

The screenshots above document the test phone. Diagrams and animations summarize the recorded boot results, shared boot stack, applied patches and remaining limitations; they are not live telemetry or proof that an untested build script succeeds. Sources are in [`droidian/docs/assets/src/`](droidian/docs/assets/src/). Regenerate the derived visual assets from the `droidian/` directory:

```bash
bash docs/assets/src/build.sh
```

SVG sources and animation generators live in `docs/assets/src/`. Keep generated files synchronized with their sources, and read the [asset build instructions](droidian/docs/assets/README.md) before regenerating. Animated summaries must keep known limitations visible, offer a static SVG alternative, and identify illustrated content clearly. The Droidian, Sailfish OS and Ubuntu Touch gallery images are original device captures; the FuriOS image is a retouched terminal preview with terminal error text cleared for presentation (original retained separately); the Arch image is a photograph of the direct-panel color test.

Keep future edits evidence-based: if a value carries `[VERIFY]`, treat it as unproven until a real device check records it.

<p align="center">
  <img src="droidian/docs/assets/divider.svg" alt="section divider" width="100%">
</p>

<p align="center">
  <sub>Recorded device results · experimental builds · source and verification status in the distro READMEs</sub>
</p>

## 👑 Thank you, Queen Dee 💖

<p align="center">
  <img src="assets/dee/thank-you-dee.svg" alt="Heart monitor banner: thank you, Queen Dee, Deemer_Beamer" width="85%">
</p>

**Dear Dee (Deemer_Beamer),**

You have no idea why there is always another phone on the table, why a cable is stretched across the room, or why a black screen can completely take over my brain. Kernels, bootloaders and flashing might as well be another language, and you still always know the right thing to say.

And still, you stay cheerful. When I hold up a phone and say "**look, it works!**", you do your very best to be excited, even when the thing that "works" is a clock on a purple background. Trust me: it counts. Every bit of it.

That smile is the one part of this project nobody can download, build or flash. It is what makes the fifteenth failed attempt worth a sixteenth. If anything here ever boots for somebody else, a little of your patience is compiled into it.

In nerd terms: you are my one dependency that never breaks, my favorite process to leave running, and the only notification I never want to clear. Thank you, my Queen, for the cheer, the patience and every "ooh, nice!", and for loving the person who just can't leave well enough alone.

```console
$ systemctl status queen-dee
● queen-dee.service - Cheerful, patient, irreplaceable
     Active: active (cheering) since forever
```

*With all my love,*  
**DaRipper91**

## Credits

This project is mostly other people's work, put together for one phone.

| Project | What it gives this port |
|---|---|
| [Droidian](https://droidian.org) ([GitHub](https://github.com/droidian)) | The Debian-based system, root filesystem, devtools, kernel packaging and build containers |
| [Halium](https://halium.org) and [libhybris](https://github.com/libhybris/libhybris) | The layer that lets Linux use Android's hardware drivers |
| [Debian](https://www.debian.org) | The distribution underneath |
| [Phosh](https://phosh.mobi) and phoc | The mobile interface and compositor |
| [KDE Plasma Mobile](https://plasma-mobile.org) and [Wayfire](https://wayfire.org) | The alternative interface and its compositor |
| [UBports](https://ubports.com) | Ubuntu Touch, Lomiri and the porting tools |
| [LineageOS](https://lineageos.org) | The base of Halium 13's Android container |
| [Nothing (NothingOSS)](https://github.com/NothingOSS) | Kernel and out-of-tree module sources for the 2a |
| MediaTek and Arm | The SoC drivers and the Mali GPU driver in those sources |
| [droidian-devices/common_fragments](https://github.com/droidian-devices/common_fragments) | Kernel configuration fragments |
| [mer-hybris/mer-kernel-check](https://github.com/mer-hybris/mer-kernel-check) | Kernel configuration checker |
| `aosp-kernel` notes in [`third_party/aosp-kernel`](droidian/third_party/aosp-kernel) | GKI kernel reference, under its own GPL-3.0 licence |
| [spike0en/nothing_archive](https://github.com/spike0en/nothing_archive) | Archived stock firmware |
| [OrangeFox Recovery](https://orangefox.download) and [Magisk](https://github.com/topjohnwu/Magisk) | Recovery and root used for backups |
| [Fedora](https://fedoraproject.org) and [distrobox](https://distrobox.it) | The proposed optional container; not yet demonstrated on this phone |

**Built by** [DaRipper91](https://github.com/DaRipper91), with assistance from Claude-Code (Anthropic), Antigravity (Google), Codex (OpenAI), GitHub Copilot (GitHub), and opencode (Various models).

The trademarks belong to their owners. This project is not affiliated with or endorsed by Nothing, Droidian, UBports, KDE, MediaTek or Arm. Flashing can leave a phone unbootable; you do it at your own risk. Licence: [LICENSE](LICENSE).
