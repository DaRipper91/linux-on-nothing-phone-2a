<p align="center">
  <img src="docs/assets/banner.svg" alt="pacman-droidian-starter — boot trace console banner for Nothing Phone 2a Droidian bring-up" width="100%">
</p>

<p align="center">
  <a href="https://github.com/DaRipper91/pacman-droidian-starter"><img alt="Device: Nothing Phone (2a) pacman" src="https://img.shields.io/badge/device-Nothing_Phone_(2a)__%7C__pacman-141814?style=flat-square&labelColor=0B0D0A&color=FFB020"></a>
  <a href="kernel/debian/kernel-info.mk"><img alt="Kernel: 5.15 GKI" src="https://img.shields.io/badge/kernel-5.15__GKI__mt6886-141814?style=flat-square&labelColor=0B0D0A&color=7FE7D6"></a>
  <a href="config/pacman.env"><img alt="Vendor: Android 14 / API 33" src="https://img.shields.io/badge/vendor-NothingOS_2.6__API33-141814?style=flat-square&labelColor=0B0D0A&color=7CFF6B"></a>
  <a href="scripts/lib.sh"><img alt="Safety: DRY_RUN default" src="https://img.shields.io/badge/safety-DRY__RUN%3D1__default-141814?style=flat-square&labelColor=0B0D0A&color=FF5A3D"></a>
  <a href="SETUP_GUIDE.md"><img alt="Bring-up: 3 gates" src="https://img.shields.io/badge/bring--up-3__gates-141814?style=flat-square&labelColor=0B0D0A&color=FFB020"></a>
</p>

# pacman-droidian-starter

**Boot a real Nothing Phone (2a) into Droidian, then put Fedora on top.**  
This is a dry-run-first port kit: scripts, kernel packaging, adaptation/rootfs wiring, guarded flashing, and the paper trail you need when the phone does something stupid.

It is built for two people at once: the human holding the phone, and the agent doing the kernel/adaptation work through PRs.

<p align="center">
  <img src="docs/assets/mascot-transform.gif" alt="Animated mascot transform: Android-style bot morphs into a Linux penguin on a Nothing Phone 2a frame" width="900">
</p>

> Demo note: the mascot GIF is original generated art (Signal Amber theme). A real-device boot/Phosh capture belongs here later — the `docs/assets/src/demo-dry-run.tape` is ready for a safe terminal recording when you want it.

<p align="center">
  <img src="docs/assets/divider.svg" alt="" width="100%">
</p>

## What this is NOT

- **Not a one-click ROM.** Every destructive step is manual, dry-run by default, and gated.
- **Not a generic Droidian template.** The values are pinned to Nothing Phone (2a) / `pacman` / MT6886 / Android 14 vendor (API 33) until a real device check says otherwise.
- **Not a bootloader gamble.** `scripts/45-flash-stock.sh` refuses to write `preloader` or `lk`. `mtkclient` is treated as broken for this device; the doc points at Nothing's signed download path instead.
- **Not "flash and pray".** Backups, slot discipline, and Gate 1/2/3 evidence come before the next move.

## Core pillars

- **Real device stack, no fantasy layers.** Stock Nothing vendor (API 33) stays underneath; our kernel carries Halium config; Droidian trixie + Phosh runs in userdata; Fedora lands in a distrobox. See [the stack](#stack).
- **Dry-run is the default runtime mode.** `config/pacman.env` sets `DRY_RUN="${DRY_RUN:-1}"`, and `scripts/lib.sh` makes every `run` print before it acts. Real writes need `DRY_RUN=0`.
- **Only two scripts can touch the phone.** [`scripts/40-flash.sh`](scripts/40-flash.sh) and [`scripts/45-flash-stock.sh`](scripts/45-flash-stock.sh) are the flash paths; both require explicit `YES`.
- **A/B slots treated as a safety system.** Droidian goes to `FLASH_SLOT`; OrangeFox recovery (inside `vendor_boot`) stays on `RECOVERY_SLOT`. The kernel flash refuses when both point at the same slot.
- **Agent-ready, evidence-first.** [`AGENT_BRIEF.md`](AGENT_BRIEF.md) defines K/A/D task lanes, STOP gates, and "no guessing" rules; device facts accumulate in [`docs/DEVICE_NOTES.md`](docs/DEVICE_NOTES.md).

## Contents

- [Stack](#stack)
- [Gates](#gates)
- [Quickstart](#quickstart)
- [The flash paths](#the-flash-paths)
- [Scripts & config](#scripts--config)
- [Repo map](#repo-map)
- [Agent / build-debug docs](#agent--build-debug-docs)
- [Hardware status](#hardware-status)
- [Recovery & restore](#recovery--restore)
- [Contributing / local checks](#contributing--local-checks)

<p align="center">
  <img src="docs/assets/divider.svg" alt="" width="100%">
</p>

## Stack

<p align="center">
  <img src="docs/assets/stack.svg" alt="Software stack: Fedora distrobox over Droidian trixie/Phosh/libhybris over custom 5.15 kernel over stock Nothing Android 14 vendor on Pacman hardware" width="100%">
</p>

| Layer | What lives here | Where it lands | Source of truth |
|---|---|---|---|
| Fedora (phase 4) | `dnf`, your apps, exported desktop entries | distrobox container on the phone | [`scripts/50-fedora-distrobox.sh`](scripts/50-fedora-distrobox.sh) |
| Droidian userspace | Debian trixie + Phosh + adaptation package | `userdata` | [`scripts/35-adaptation-rootfs.sh`](scripts/35-adaptation-rootfs.sh) |
| Halium / libhybris | Android HAL bridge | Droidian side + vendor blobs | [`AGENT_BRIEF.md`](AGENT_BRIEF.md), [`docs/DEVICE_NOTES.md`](docs/DEVICE_NOTES.md) |
| Kernel | Nothing 5.15 GKI + Halium/Droidian config | `boot` / `init_boot` / `vendor_boot` / `vbmeta` | [`kernel/debian/kernel-info.mk`](kernel/debian/kernel-info.mk), [`kernel/droidian/pacman.config`](kernel/droidian/pacman.config) |
| Stock vendor (untouched) | Nothing OS 2.6 vendor, VNDK 33, firmware bits | `vendor*`, `dtbo`, firmware partitions | [`config/pacman.env`](config/pacman.env), [`docs/DOWNLOADS.md`](docs/DOWNLOADS.md) |

## Gates

<p align="center">
  <img src="docs/assets/gates.svg" alt="Bring-up gates: Gate 1 kernel boots with telnet, Gate 2 Droidian SSH works, Gate 3 Phosh touch works" width="100%">
</p>

| Gate | Pass means | Evidence to capture |
|---|---|---|
| **Gate 1** | Our kernel boots and USB debug networking comes up | host `dmesg -w` / `ip -br link`, phone telnet shell (`192.168.2.15`), saved `dmesg` in `docs/logs/` |
| **Gate 2** | Droidian boots and SSH works | `ssh droidian@10.15.19.82` (or `ip neigh` result), password changed from default `1234` |
| **Gate 3** | Phosh renders and touch responds | screen/touch confirmation, then move through [`docs/DEVICE_NOTES.md`](docs/DEVICE_NOTES.md) hardware checklist |

Do not move past a failed gate. The fix path is: restore, capture logs, file the evidence, then run the matching agent task (`D1` for boot failures).

<p align="center">
  <img src="docs/assets/divider.svg" alt="" width="100%">
</p>

## Quickstart

### 0) Requirements

| Need | Why | Notes |
|---|---|---|
| x86_64 Linux build host | Droidian build/rootfs containers are amd64 | ~60 GB free; kit was written around CachyOS |
| `git`, `docker`/container engine, `adb`, `fastboot`, `python3`, `sha256sum` | preflight/build/flash checks | `./scripts/00-preflight.sh` verifies tools |
| Unlocked Nothing Phone (2a) | fastboot flashing | unlocking wipes user data |
| Nothing OS 2.6 firmware (`U2.6-241021-2253`) | vendor API 33 matches Droidian target | keep `SHA256SUMS` with images |
| A backup target (second disk/cloud) | IMEI/calibration partitions are irreplaceable | `nvram/nvdata/nvcfg/protect1/protect2` |

### 1) Configure

```bash
git clone https://github.com/DaRipper91/pacman-droidian-starter.git
cd pacman-droidian-starter
$EDITOR config/pacman.env
```

Minimum values to set before the matching step:

```bash
# config/pacman.env
KERNEL_FORK="git@github.com:<you>/android_kernel_5.15_nothing_mt6886.git"
STOCK_FIRMWARE_DIR="$HOME/droidian-pacman/stock/U2.6"
FLASH_SLOT="a"        # Droidian target slot
RECOVERY_SLOT="b"     # OrangeFox slot (must differ)
DRY_RUN=1             # leave this alone until you mean it
```

### 2) Preflight (read-only)

```bash
./scripts/00-preflight.sh
```

Real output from this machine (no phone attached) shows the safety posture immediately:

```text
[info] Host checks
[fail] missing tools: docker
```

On a ready host with a phone attached, preflight prints Android/vendor/slot/verified-boot state and warns when `vendor API != DROIDIAN_API`.

### 3) Backup before anything risky

```bash
./scripts/05-backup-partitions.sh            # dry run
DRY_RUN=0 ./scripts/05-backup-partitions.sh  # real copy (except userdata)
```

Copy the backup folder somewhere else. Then do it again after the Android 14 downgrade — that second backup is the restore point.

### 4) Kernel prep / inspect / build

```bash
./scripts/10-prepare-kernel.sh               # dry run
DRY_RUN=0 ./scripts/10-prepare-kernel.sh     # clone + lay down packaging/fragments

DRY_RUN=0 ./scripts/20-inspect-stock.sh       # pulls /proc/config.gz + unpacks stock images
DRY_RUN=0 ./scripts/30-build-kernel.sh        # builds in quay.io/droidian/build-essential
```

Build outputs land in `$PACKAGES_DIR` and `$WORK_ROOT/images/{boot,init_boot,vendor_boot,vbmeta}.img`.

### 5) Flash (manual, deliberate)

```bash
adb reboot bootloader
./scripts/40-flash.sh kernel             # review every line; confirms slot/product checks
DRY_RUN=0 ./scripts/40-flash.sh kernel   # type YES
fastboot reboot
```

For the full sequence (stock downgrade, adaptation/rootfs, Gate 2/3, Fedora), use [`SETUP_GUIDE.md`](SETUP_GUIDE.md). It has the exact order and the stop conditions.

<p align="center">
  <img src="docs/assets/divider.svg" alt="" width="100%">
</p>

## The flash paths

<p align="center">
  <img src="docs/assets/slots.svg" alt="A/B slot map showing Droidian flashed to slot A and OrangeFox recovery kept on slot B, with protected partitions marked" width="100%">
</p>

```text
$ ./scripts/40-flash.sh
[fail] usage: scripts/40-flash.sh kernel | rootfs <image> | restore <dir> | restore-recovery <dir>

$ ./scripts/45-flash-stock.sh
[fail] usage: scripts/45-flash-stock.sh os | firmware | undo <backup-dir>
```

| Command | What it does | Dangerous? |
|---|---|---|
| `./scripts/40-flash.sh kernel` | Flashes `boot/init_boot/vendor_boot/vbmeta` to `FLASH_SLOT`, sets active | **Yes** (phone write). Refuses if target == recovery slot; refuses wrong fastboot product. |
| `./scripts/40-flash.sh rootfs <image>` | Flashes Droidian userdata image | **Yes — wipes userdata.** |
| `./scripts/40-flash.sh restore <dir>` | Restores backed-up boot set to `FLASH_SLOT` over fastboot | **Yes** (phone write), but this is the escape hatch. |
| `./scripts/40-flash.sh restore-recovery <dir>` | Restores over adb from OrangeFox recovery | **Yes** (phone write). Verifies sha256 after dd. |
| `./scripts/45-flash-stock.sh os` | Downgrades to Nothing OS 2.6 on slot A (boot set + logical images) | **Yes — wipes data.** Never writes `preloader`/`lk`. |
| `./scripts/45-flash-stock.sh firmware` | Optional firmware partitions (modem/tee/wifi/...) | **Riskier/untested mix.** Run only if stage 1 proves insufficient. |
| `./scripts/45-flash-stock.sh undo <backup>` | Replays stock backup images | **Yes** (recovery path). |

**Hard rules (enforced in code):**

- `DRY_RUN` defaults to `1` in [`config/pacman.env`](config/pacman.env).
- `run()` prints `[dry]` commands unless `DRY_RUN=0` ([`scripts/lib.sh`](scripts/lib.sh)).
- `confirm()` requires typing `YES` for real destructive actions.
- `fb()` in `45-flash-stock.sh` refuses `preloader*` / `lk*`.
- `kernel` flash refuses when `FLASH_SLOT == RECOVERY_SLOT`.

## Scripts & config

| Script | Role | Writes to phone? |
|---|---|---:|
| [`scripts/00-preflight.sh`](scripts/00-preflight.sh) | Host tools, disk, docker, adb device identity/API/slot/root | no |
| [`scripts/05-backup-partitions.sh`](scripts/05-backup-partitions.sh) | Raw partition backup over adb root shell; sha256 verify | no (reads) |
| [`scripts/10-prepare-kernel.sh`](scripts/10-prepare-kernel.sh) | Clone Nothing kernel/modules, add Droidian packaging/fragments | no |
| [`scripts/20-inspect-stock.sh`](scripts/20-inspect-stock.sh) | Pull stock config/cmdline/modules; unpack boot images; write report | no |
| [`scripts/30-build-kernel.sh`](scripts/30-build-kernel.sh) | `releng-build-package` in Droidian container; collect images | no |
| [`scripts/35-adaptation-rootfs.sh`](scripts/35-adaptation-rootfs.sh) | init/package/add-kernel/index/rootfs adaptation flow | no |
| [`scripts/40-flash.sh`](scripts/40-flash.sh) | kernel/rootfs/restore/restore-recovery | **YES** |
| [`scripts/45-flash-stock.sh`](scripts/45-flash-stock.sh) | stock os/firmware/undo | **YES** |
| [`scripts/50-fedora-distrobox.sh`](scripts/50-fedora-distrobox.sh) | podman+distrobox+Fedora on the phone | no (runs on phone) |

Key config knobs in [`config/pacman.env`](config/pacman.env): `KERNEL_FORK`, `KERNEL_BRANCH`, `DROIDIAN_API`, `FASTBOOT_PRODUCT`, `FLASH_SLOT`, `RECOVERY_SLOT`, `STOCK_FIRMWARE_DIR`, `DRY_RUN`.

## Repo map

```text
.
├── README.md                      # this file
├── SETUP_GUIDE.md                 # step-by-step operator guide (gates + restore)
├── AGENT_BRIEF.md                 # agent rules + K/A/D task lanes + acceptance
├── FILE_GUIDE.md                  # file-by-file purpose table
├── config/
│   └── pacman.env                 # one config file every script sources
├── scripts/
│   ├── lib.sh                     # dry-run runner, confirm(YES), guards
│   ├── 00-preflight.sh ... 50-fedora-distrobox.sh
│   └── tools/                     # check-fragments.py, team.sh
├── kernel/
│   ├── debian/                    # kernel-info.mk, rules, source format
│   └── droidian/                  # pacman.config, modules.load
├── docs/
│   ├── DEVICE_NOTES.md            # live bring-up record / hardware checklist
│   ├── DOWNLOADS.md               # firmware/ROM inventory (not stored in repo)
│   ├── MODULES.md                 # module/vendor/kernel notes
│   ├── architecture.md            # stack + invariants
│   ├── guides/                    # operator/agent guides
│   └── assets/                    # Signal Amber visuals + build script
└── team/                          # team service/timer/readme
```

## Agent / build-debug docs

The docs suite has real guardrails and placeholders for the humans/agents doing the porting work:

- [Architecture & invariants](docs/architecture.md) — what must stay true while porting.
- [Build & inspect kernel](docs/guides/build-kernel.md) — host build path, artifacts, config diff.
- [Flash, backup & recovery](docs/guides/flash-and-recovery.md) — slot model, dry-run/YES flow, restore routes.
- [Agent task board (template)](docs/guides/agent-task-board.md) — K/A/D task tracking with evidence fields.
- [Debug log template](docs/guides/debug-log-template.md) — capture Gate 1 failures / device reports without guesswork.
- [Docs index](docs/README.md) — the map.

## Hardware status

Track real device state in [`docs/DEVICE_NOTES.md`](docs/DEVICE_NOTES.md). Current repo state is honest: values are mostly unfilled until a real device pass records them.

| Subsystem | State | Notes |
|---|---|---|
| Display / GPU (hybris) | ⬜ untested | |
| Touch | ⬜ untested | Gate 3 |
| Wi-Fi / BT / modem / sensors / camera | ⬜ untested | bring up one subsystem at a time |
| Fedora distrobox | ⬜ untested | phase 4, after a stable Droidian base |

## Recovery & restore

- **Kernel bad, userdata intact:** `DRY_RUN=0 ./scripts/40-flash.sh restore <android14-backup>`.
- **Need the rescue slot:** `fastboot set_active <recovery slot>` then `fastboot reboot recovery`, or use `restore-recovery`.
- **After userdata flash:** restore with the Nothing OS 2.6 fastboot ROM flow (`45-flash-stock.sh os` / official images). Android setup starts over.
- **Never count on:** mtkclient preloader bypass on this device, or blind `preloader`/`lk` downgrades.

## Contributing / local checks

This is a hardware port kit, not a unit-test-heavy app. The useful checks are static/safety checks:

```bash
bash -n scripts/*.sh scripts/lib.sh scripts/tools/team.sh   # shell syntax
./scripts/00-preflight.sh                                   # host/tool sanity (read-only)
./scripts/40-flash.sh                                       # prints guarded usage
python3 scripts/tools/check-fragments.py --help             # fragment checker entry
```

Visual assets are reproducible:

```bash
bash docs/assets/src/build.sh
```

Design choices for this README: **Direction A — Boot Trace Console**, **Signal Amber** palette (`docs/assets/palette.json`), full asset suite, dry-run-safe demo capture planned (real device capture later). Keep future edits evidence-based; if a value is `[VERIFY]`, say so.

<p align="center">
  <img src="docs/assets/divider.svg" alt="" width="100%">
</p>

<p align="center">
  <sub>Signal Amber / Boot Trace Console · generated assets are reproducible from <code>docs/assets/src/</code> · no preloader/lk writes</sub>
</p>
