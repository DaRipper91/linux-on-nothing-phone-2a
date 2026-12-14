# Device notes: Nothing Phone (2a), pacman

The port's running record, reconciled with the code and distro notes on 2026-12-14. Historical observations below are not new device tests. Empty fields remain unrecorded; do not infer values. See the [multi-distro report](../../REPORT.md) and each distro's README for scope and release artifacts.

## Identity (from 00-preflight.sh)

| Field | Value |
|---|---|
| Stock build underneath | Nothing OS 2.6, `U2.6-241021-2253` (tested setup; see handbook §4.9) |
| Android release / vendor API | 14 / 33 (VNDK 33) |
| ro.product.vendor.manufacturer | |
| ro.product.vendor.model | |
| ro.product.vendor.device | |
| fastboot `product` | `k6886v1_64` (recorded in `config/pacman.env`) |
| Single or dual SIM | |
| Stock Mali driver version (`dmesg \| grep -i mali` on stock) | |

## Boot parameters (from 20-inspect-stock.sh, task K1)

| Field | Stock | kernel-info.mk |
|---|---|---|
| boot header version | | 4 |
| page size | | 4096 |
| base | | 0x3fff8000 |
| kernel offset | | 0x00008000 |
| ramdisk offset | | 0x26f08000 |
| tags / dtb offset | | 0x07c88000 |
| cmdline | | |
| OS version / patch level | | |

## Gates

| Gate | Date | Result | Notes / log file |
|---|---|---|---|
| 1: kernel boots, telnet over USB | | | |
| 2: Droidian boots, ssh works | | | |
| 3: Phosh on screen, touch works | | | |

## First working screen (2026-12-13)

Droidian trixie rootfs (101.20261023) plus devtools on slot A, kernel 5.15.104 built from this kit. Four faults each kept the screen black:

| Fault | Symptom | Fix |
|---|---|---|
| `mtk-mbox`, `mtk_rpmsg_mbox`, `mtk_tinysys_ipi`, `mediatek-drm-gateic` not in the vendor_boot ramdisk | no `/dev/dri` | listed in `../common/kernel/droidian/modules.load` |
| `odm` partition not mounted | `NULL VINTF MANIFEST`, every AIDL HAL rejected | `../common/sparse/etc/systemd/system/android-odm.mount` |
| Vendor default composer is AIDL composer3; Halium 13's compat layer speaks HIDL 2.x only | `failed to get hwcomposer service` | vendor overlay that selects `composer@2.3` |
| No Mali kernel driver | black screen, no `/dev/mali0` | `scripts/32-build-mali.sh` (r38p1, matches the vendor userspace) |

Also: `mtk_gpufreq_mt6835` auto-loads ahead of the mt6886 one and is blacklisted. Stock `vendor_dlkm` modules are refused (`module_layout` mismatch), so every module comes from this build.

### Known problems

- Never restart `lxc@android` on a running system: it leaves the shared filesystem unwritable until reboot.
- Audio is not loaded (kernel panic).
- `ofono`, `lxc-net`, `droidian-fpd` and `iio-sensor-proxy` failed in the recorded Droidian session. A loaded kernel driver alone does not prove the corresponding userspace feature.
- Plasma Mobile runs on Wayfire with the navigation/keyboard patches, but the window manager crashed twice. `bluebinder` is masked after repeated restarts.
- Current installation scripts collect manually applied fixes; a clean installation using them has not been verified end to end.
- The display once stayed black after the idle blank and a reboot; a home screen restart brought it back. Not reproduced since.
- The default password is `1234`. Change it.
- `vendor_boot` built with the new module list has not been flashed yet. The tested image had the four modules appended by hand.

## Hardware checklist

| Subsystem | State | Notes |
|---|---|---|
| Display / GPU (hybris) | 🟩 | lock screen and home screen |
| Touch | 🟨 | works; setup was rough |
| Brightness / backlight | ⬜ | |
| Battery / charging | ⬜ | |
| Wi-Fi | 🟩 | connects; boot-time loading not yet checked through a restart |
| Bluetooth | 🟨 | adapter appears; pairing untested |
| Audio (speaker / mic / earpiece) | 🟥 | `mt6886-mt6368` load panicked the kernel |
| Modem: data | 🟥 | `ofono` failed; no working mobile data demonstrated |
| Modem: calls / SMS | 🟥 / ⬜ | Calls unavailable with failed `ofono`; SMS untested |
| GPS | ⬜ | |
| Sensors (accel, prox, light) | 🟥 / ⬜ | `iio-sensor-proxy` failed; auto-rotation unavailable, individual sensors untested |
| Vibration | ⬜ | |
| Flashlight | ⬜ | |
| Camera (back / front) | ⬜ | |
| Fingerprint | 🟥 | `droidian-fpd` failed; authentication not working |
| Glyph lights | ⬜ | |
| Suspend / resume | 🟨 | screen off/on by Power |
| Fedora distrobox | ⬜ | |

States: ⬜ untested · 🟥 broken · 🟨 partial · 🟩 works

## Ubuntu Touch observations (2026-12-13)

Ubuntu Touch 24.04 on Droidian's boot images and kernel.

| Observation | Note |
|---|---|
| `odm` not mounted gives a `/odm/etc` symlink loop and a NULL VINTF manifest | black logo until mounted |
| `aw32280_is_chg_enabled` NULL pointer dereference in `aw32280_charger` | random panic about 17 to 47 seconds after boot |
| `hwcomposer` logs `failed to waitNextVsync: -1` many times a second | suspected cause of lag, unproven |
| Stock overlay values | rounded corner radius 132 px; centred camera cutout ending about 92 px down |
| Some files copied to the data partition on first boot were all zeros | likely the panic above, unproven |

## Missing modules (task K4)

## Decisions log

| Date | Decision | Why |
|---|---|---|
