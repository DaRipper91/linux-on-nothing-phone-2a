<p align="center">
  <img src="droidian/docs/assets/banner.svg" alt="linux-on-nothing-phone-2a — boot trace console banner for Nothing Phone 2a Droidian bring-up" width="100%">
</p>

<p align="center">
  <a href="https://github.com/DaRipper91/linux-on-nothing-phone-2a"><img alt="Device: Nothing Phone (2a) pacman" src="https://img.shields.io/badge/device-Nothing_Phone_(2a)__%7C__pacman-141814?style=flat-square&labelColor=0B0D0A&color=FFB020"></a>
  <a href="droidian/kernel/debian/kernel-info.mk"><img alt="Kernel: 5.15 GKI mt6886" src="https://img.shields.io/badge/kernel-5.15__GKI__mt6886-141814?style=flat-square&labelColor=0B0D0A&color=7FE7D6"></a>
  <a href="droidian/config/pacman.env"><img alt="Vendor: NothingOS 2.6 API 33" src="https://img.shields.io/badge/vendor-NothingOS_2.6__API33-141814?style=flat-square&labelColor=0B0D0A&color=7CFF6B"></a>
  <a href="droidian/scripts/lib.sh"><img alt="Safety: DRY_RUN default" src="https://img.shields.io/badge/safety-DRY__RUN%3D1__default-141814?style=flat-square&labelColor=0B0D0A&color=FF5A3D"></a>
  <a href="droidian/SETUP_GUIDE.md"><img alt="Bring-up: 3 gates" src="https://img.shields.io/badge/bring--up-3__gates-141814?style=flat-square&labelColor=0B0D0A&color=FFB020"></a>
</p>

# Linux on Nothing Phone (2a)

**Linux on a real Nothing Phone (2a): codename `pacman`, MediaTek MT6886.**  
Droidian boots to a working touchscreen today. Ubuntu Touch, Sailfish OS and FuriOS boot too, experimentally, each from its own file on the data partition. This is a dry-run-first port kit: scripts, kernel packaging, drivers, guarded fastboot flashing, and the paper trail required when the phone misbehaves mid-bring-up.

| Build | Folder | Interface | State |
|---|---|---|---|
| **Droidian** | [`droidian/`](droidian/) | Phosh, or KDE Plasma Mobile | 🟩 Phosh boots with touch. 🟨 Plasma Mobile runs with patched buttons and keyboard; the window manager has crashed twice ([SOP-15](droidian/docs/HANDBOOK.md#sop-15-kde-plasma-mobile-)) |
| **Ubuntu Touch** | [`ubuntu-touch/`](ubuntu-touch/) | Lomiri | 🟨 Boots to Lomiri with Droidian's boot images. Experimental |
| **Sailfish OS** | [`sailfish/`](sailfish/) | Lipstick (Silica) | 🟨 Boots, touch and Wi-Fi work, survives restarts. No sound; mobile service untested |
| **FuriOS** | [`furios/`](furios/) | Phosh | 🟨 Boots, touch and Wi-Fi work. No sound, no mobile service |
| **Arch Linux ARM** | [`arch/`](arch/) | KDE Plasma | 🟥 Experimental and paused: see its notes |

<p align="center">
  <img src="droidian/docs/assets/screenshot-app-grid.png" alt="Droidian's Phosh app grid running on a Nothing Phone (2a)" width="300"><br>
  <sub>Droidian running on a real Nothing Phone (2a), 2026-12-13.</sub>
</p>

> 📘 **Start here: the [Master Handbook](droidian/docs/HANDBOOK.md)** ([PDF](droidian/docs/HANDBOOK.pdf)). Installation step by step, troubleshooting by symptom (black screen, boot loops, no SSH, flashing and build errors), how the port works, and a command reference. Each procedure is marked proven, assembled or untested. [REPORT.md](REPORT.md) says what is done, planned and next.

It is built for two audiences at once: the human holding the device, and the agent executing kernel/adaptation work through PRs under [`AGENT_BRIEF.md`](droidian/AGENT_BRIEF.md).

<p align="center">
  <img src="droidian/docs/assets/mascot-transform.gif" alt="Animated Nothing Phone (2a) hardware-flash transform: Android 14 bot scanned by a Signal Amber laser beam into Droidian Linux Tux with live boot trace and Gates 1-3" width="100%">
</p>

> Demo note: the mascot hardware-flash GIF is original vector art in the Signal Amber theme; see the [live dry-run terminal capture](#2-preflight-read-only-run-anytime) below for unedited script output (zero device writes).

<p align="center">
  <img src="droidian/docs/assets/divider.svg" alt="section divider" width="100%">
</p>

## What this is NOT

- **Not a one-click ROM.** Every destructive step is manual, dry-run by default, and gated behind an explicit `YES` confirmation. Nothing flashes automatically.
- **Not a generic Droidian device tree.** Values are pinned to Nothing Phone (2a) / `pacman` / MT6886 / Nothing OS 2.6: an Android 14 system on an Android 13 vendor (API 33, VNDK 33). A real device check in [`docs/DEVICE_NOTES.md`](droidian/docs/DEVICE_NOTES.md) must confirm or correct each `[VERIFY]` before trusting it.
- **Not a bootloader gamble.** [`scripts/45-flash-stock.sh`](droidian/scripts/45-flash-stock.sh) hard-refuses `preloader` and `lk`. mtkclient is treated as broken for this device (its download agent is rejected with `DAA_SIG_VERIFY_FAILED`); Nothing's signed download path is the documented escape hatch.
- **Not "flash and pray".** Backups (`scripts/05-backup-partitions.sh`), A/B slot discipline, and Gate 1/2/3 evidence precede every write to the phone.

## Core pillars

- **Real device stack, no fantasy layers.** Stock Nothing OS 2.6 vendor (API 33) stays underneath; the Nothing 5.15 GKI kernel carries Halium/Droidian config; Debian trixie with Phosh or Plasma Mobile runs from `userdata`; Fedora lands in a distrobox container. See [the stack](#stack).
- **Dry-run is the default runtime mode.** [`config/pacman.env`](droidian/config/pacman.env) sets `DRY_RUN="${DRY_RUN:-1}"`; [`scripts/lib.sh`](droidian/scripts/lib.sh) makes every `run()` print before it acts, and `confirm()` requires typing `YES` for real destructive actions. Set `DRY_RUN=0` only when you mean it.
- **Only two scripts flash the phone.** [`scripts/40-flash.sh`](droidian/scripts/40-flash.sh) and [`scripts/45-flash-stock.sh`](droidian/scripts/45-flash-stock.sh) are the sole flash paths. [`scripts/50-fedora-distrobox.sh`](droidian/scripts/50-fedora-distrobox.sh) runs on the phone and installs packages there; [`scripts/55-device-fixes.sh`](droidian/scripts/55-device-fixes.sh) installs modules and config over SSH on a phone already running Droidian; the other scripts are read-only or host-side.
- **A/B slots treated as a safety system.** Droidian targets `FLASH_SLOT`; OrangeFox recovery (inside `vendor_boot`) stays on `RECOVERY_SLOT`. The kernel flash aborts when `FLASH_SLOT == RECOVERY_SLOT`.
- **Agent-ready, evidence-first.** [`AGENT_BRIEF.md`](droidian/AGENT_BRIEF.md) defines K/A/D task lanes, STOP gates, and a no-guessing rule; live device facts accumulate in [`docs/DEVICE_NOTES.md`](droidian/docs/DEVICE_NOTES.md).

## Contents

- [Builds](#linux-on-nothing-phone-2a)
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
- [👑 Thank you, Queen Dee](#-thank-you-queen-dee-)

<p align="center">
  <img src="droidian/docs/assets/divider.svg" alt="section divider" width="100%">
</p>

## Stack

<p align="center">
  <img src="droidian/docs/assets/sec-stack.svg" alt="01 Software Stack" width="100%">
</p>

<p align="center">
  <img src="droidian/docs/assets/stack.svg" alt="Software stack: Fedora distrobox over Droidian trixie/Phosh/libhybris over custom 5.15 kernel over stock Nothing Android 13 vendor on Pacman hardware" width="100%">
</p>

| Layer | What lives here | Where it lands | Source of truth |
|---|---|---|---|
| Fedora (phase 4) | `dnf`, user apps, exported desktop entries | distrobox container on the phone | [`scripts/50-fedora-distrobox.sh`](droidian/scripts/50-fedora-distrobox.sh) |
| Droidian userspace | Debian trixie + Phosh or Plasma Mobile + adaptation package | `userdata` | [`scripts/35-adaptation-rootfs.sh`](droidian/scripts/35-adaptation-rootfs.sh) |
| Halium / libhybris | Android HAL bridge | Droidian side + vendor blobs | [`AGENT_BRIEF.md`](droidian/AGENT_BRIEF.md), [`docs/DEVICE_NOTES.md`](droidian/docs/DEVICE_NOTES.md) |
| Kernel (ours) | Nothing 5.15 GKI + Halium/Droidian config | `boot` / `init_boot` / `vendor_boot` / `vbmeta` | [`kernel/debian/kernel-info.mk`](droidian/kernel/debian/kernel-info.mk), [`kernel/droidian/pacman.config`](droidian/kernel/droidian/pacman.config) |
| Stock vendor (untouched) | Nothing OS 2.6 vendor, VNDK 33, firmware bits | `vendor*`, `dtbo`, firmware partitions | [`config/pacman.env`](droidian/config/pacman.env), [`docs/DOWNLOADS.md`](droidian/docs/DOWNLOADS.md) |
| Hardware | MT6886 / Dimensity 7200 Pro, A/B slots, fastbootd | physical device | [`scripts/00-preflight.sh`](droidian/scripts/00-preflight.sh) |

<p align="center">
  <img src="droidian/docs/assets/fedora-stack.gif" alt="Phase 4 endgame animation: Droidian Phosh running on Nothing Phone (2a) launching a Fedora distrobox container and exporting apps to the Phosh home grid" width="100%">
</p>

<p align="center">
  <img src="droidian/docs/assets/config-merge.svg" alt="Kernel config merge cascade from gki_defconfig through Halium, Droidian, mt6886, pacman, and container fragments verified by check-fragments.py" width="100%">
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

Do not advance past a failed gate. The fix path is: restore, capture logs, record evidence, then execute the matching agent task (`D1` covers boot failures). Gate 2 and Gate 3 are unreachable until the rootfs image has been flashed; Gate 1 is intentionally reachable before rootfs because userdata still holds Android data at that point.

<p align="center">
  <img src="droidian/docs/assets/divider.svg" alt="section divider" width="100%">
</p>

## Quickstart

<p align="center">
  <img src="droidian/docs/assets/sec-quickstart.svg" alt="03 Quickstart and Pipeline" width="100%">
</p>

<p align="center">
  <img src="droidian/docs/assets/pipeline.svg" alt="End-to-end build-to-phone pipeline separating read-only host stages from device flash scripts via a DRY_RUN=0 and YES safety air-gap" width="100%">
</p>

### 0) Requirements

| Need | Why | Notes |
|---|---|---|
| x86_64 Linux build host | Droidian build / rootfs containers are amd64 | ~60 GB free; kit was written around CachyOS |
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

### 2) Preflight (read-only, run anytime)

```bash
./scripts/00-preflight.sh
```

If a required tool is missing, preflight stops at once. Example from a host without Docker:

```text
[info] Host checks
[fail] missing tools: docker
```

With a phone attached over adb, preflight prints Android release, build, vendor manufacturer/model/device, active slot, verified-boot state, and vendor API level — and warns when `vendor API != DROIDIAN_API`.

<p align="center">
  <img src="droidian/docs/assets/demo-dry-run.gif" alt="Live recorded Signal Amber terminal capture running read-only preflight, guarded flash script usage, and check-fragments.py with zero device writes" width="100%">
</p>

### 3) Backup before anything risky

```bash
./scripts/05-backup-partitions.sh            # dry run — prints what it would copy
DRY_RUN=0 ./scripts/05-backup-partitions.sh  # real copy of every partition except userdata
```

Copy the backup folder to a second location. Repeat after the Android 14 downgrade; that second backup is your restore point for every later step.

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
./scripts/40-flash.sh kernel             # review every line; validates slot + fastboot product
DRY_RUN=0 ./scripts/40-flash.sh kernel   # type YES to confirm
fastboot reboot
```

For the complete sequence — stock downgrade, adaptation / rootfs, Gate 2 / Gate 3, Fedora — follow [`SETUP_GUIDE.md`](droidian/SETUP_GUIDE.md). It defines the exact order and every stop condition.

<p align="center">
  <img src="droidian/docs/assets/divider.svg" alt="section divider" width="100%">
</p>

### 6) From a booted Droidian to a working screen

The full step-by-step, with troubleshooting, is in the **[Master Handbook](droidian/docs/HANDBOOK.md)**.

Flashing the kernel is not enough on its own: the phone boots but the screen stays black until the steps below are done.

1. **Install the Droidian root filesystem.** The tested route used the official API 33 `rootfs.img` and devtools from Droidian's nightlies, copied to `userdata` by hand. No script here does that step yet.
2. **Connect over USB.** With devtools installed the phone answers SSH at `droidian@10.15.19.82`. The default password is `1234`: change it.
3. **Build the GPU driver** on the build host:
   ```bash
   DRY_RUN=0 ./scripts/32-build-mali.sh
   ```
   Prebuilt copies for kernel `5.15.104-nothing-pacman` are in [`droidian/drivers/`](droidian/drivers/).
4. **Install the fixes** (modules, composer overlay, `odm` mount, boot-time loader), then reboot the phone:
   ```bash
   DRY_RUN=0 ./scripts/55-device-fixes.sh
   ```

`55-device-fixes.sh` collects fixes that were first applied by hand on the test phone; the script itself has not yet been run against a device. Audio does not work: the sound card driver panics the kernel and is not loaded. See [`docs/DEVICE_NOTES.md`](droidian/docs/DEVICE_NOTES.md) for what each fix does.

### 7) Wi-Fi and Bluetooth

Build the drivers with `DRY_RUN=0 ./scripts/33-build-connsys.sh`. The radio needs **both** drivers, even for Wi-Fi alone. `pacman-wifi.service` loads them at boot (not yet checked through a restart), and [`device/wifi-up.sh`](droidian/device/wifi-up.sh) loads them by hand. See [SOP-14](droidian/docs/HANDBOOK.md#sop-14-wi-fi-and-bluetooth-).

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

**Hard rules, enforced in code:**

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
| [`scripts/35-adaptation-rootfs.sh`](droidian/scripts/35-adaptation-rootfs.sh) | `init` / `package` / `add-kernel` / `index` / `rootfs` adaptation flow | no |
| [`scripts/40-flash.sh`](droidian/scripts/40-flash.sh) | kernel / rootfs / restore / restore-recovery | **YES** |
| [`scripts/45-flash-stock.sh`](droidian/scripts/45-flash-stock.sh) | stock `os` / `firmware` / `undo` | **YES** |
| [`scripts/50-fedora-distrobox.sh`](droidian/scripts/50-fedora-distrobox.sh) | podman + distrobox + Fedora on the phone | no flashing, but installs packages on the phone |

Key knobs in [`config/pacman.env`](droidian/config/pacman.env): `KERNEL_FORK`, `KERNEL_BRANCH`, `DROIDIAN_API`, `FASTBOOT_PRODUCT`, `FLASH_SLOT`, `RECOVERY_SLOT`, `STOCK_FIRMWARE_DIR`, `DRY_RUN`.

## Repo map

```text
.
├── README.md                  # this file
├── REPORT.md                  # done, planned, next
├── droidian/                  # the Droidian build (run its commands from here)
│   ├── SETUP_GUIDE.md         # ordered operator guide (gates + restore)
│   ├── AGENT_BRIEF.md         # agent rules + K/A/D task lanes
│   ├── config/pacman.env      # single config sourced by every script
│   ├── scripts/               # 00-preflight ... 55-device-fixes, tools/
│   ├── device/                # files installed on the phone, wifi-up.sh
│   ├── drivers/               # prebuilt GPU, Wi-Fi and Bluetooth modules
│   ├── kernel/                # Droidian kernel packaging and fragments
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
  <img src="droidian/docs/assets/hardware-blueprint.svg" alt="Nothing Phone (2a) pacman X-ray chassis schematic and 18-subsystem bring-up telemetry console" width="100%">
</p>

This table is for **Droidian**; Ubuntu Touch has [its own list](ubuntu-touch/README.md). Droidian first reached its home screen on a real 2a on 2026-12-13. Everything marked untested has not been tried. Details and known problems are in [`docs/DEVICE_NOTES.md`](droidian/docs/DEVICE_NOTES.md).

| Subsystem | State | Notes |
|---|---|---|
| Display / GPU (hybris) | 🟩 works | Needs `32-build-mali.sh` and `55-device-fixes.sh` |
| Touch | 🟨 partial | Detected and usable; first-boot setup was rough |
| Brightness / backlight | ⬜ untested | |
| Battery / charging | ⬜ untested | |
| Wi-Fi | 🟩 connects | `pacman-wifi.service` loads the drivers at boot; not yet checked through a restart |
| Bluetooth | 🟨 adapter appears | pairing untested; `bluebinder` is masked because it restarted non-stop |
| Audio (speaker / mic / earpiece) | 🟥 broken | Sound card driver panics the kernel, so it is not loaded |
| Modem: data | ⬜ untested | |
| Modem: calls / SMS | ⬜ untested | |
| GPS | ⬜ untested | |
| Sensors (accel, prox, light) | ⬜ untested | Proximity driver loads |
| Vibration | ⬜ untested | |
| Flashlight | ⬜ untested | |
| Camera (back / front) | ⬜ untested | |
| Fingerprint | ⬜ untested | |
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

## Theming & assets

This README uses **Direction A — Boot Trace Console**, the **Signal Amber** palette defined in [`docs/assets/palette.json`](droidian/docs/assets/palette.json) (dark bg `#0B0D0A`, accent `#FFB020`, signal green `#7CFF6B`, cyan `#7FE7D6`, with light-mode overrides). All assets are reproducible from source:

```bash
bash docs/assets/src/build.sh
```

Sources live in `docs/assets/src/` (SVGs, `make_mascot_gif.py`, `make_fedora_gif.py`, `make_section_headers.py`, `demo-dry-run.tape`). The animated GIF generators render antialiased vector frames (`cairosvg` / `rsvg-convert` / `resvg`) and encode via `ffmpeg` (with Pillow fallback); pass `RECORD_VHS=1 bash docs/assets/src/build.sh` to re-record `demo-dry-run.gif` with `vhs`. Animated SVGs respect `prefers-reduced-motion: reduce` and carry inline dark/light CSS so they render correctly on GitHub without external fonts or scripts.

Keep future edits evidence-based: if a value carries `[VERIFY]`, treat it as unproven until a real device check records it.

<p align="center">
  <img src="droidian/docs/assets/divider.svg" alt="section divider" width="100%">
</p>

<p align="center">
  <sub>Signal Amber / Boot Trace Console · assets reproducible from <code>docs/assets/src/</code> · no preloader/lk writes</sub>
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
| [Fedora](https://fedoraproject.org) and [distrobox](https://distrobox.it) | The optional container on top |

**Built by** [DaRipper91](https://github.com/DaRipper91), with AI coding agents doing much of the build work and debugging: Claude Code (Anthropic), Codex (OpenAI) and opencode.

The trademarks belong to their owners. This project is not affiliated with or endorsed by Nothing, Droidian, UBports, KDE, MediaTek or Arm. Flashing can leave a phone unbootable; you do it at your own risk. Licence: [LICENSE](LICENSE).
