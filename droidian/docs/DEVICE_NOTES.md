# Device notes: Nothing Phone (2a), pacman

The port's running record, reconciled with the code and distro notes on 2026-12-14. Historical observations below are not new device tests. Empty fields remain unrecorded; do not infer values. See the [Device-Distro Map](../../DEVICE_DISTRO_MAP.md) and each distro's README for scope and release artifacts.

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
- No sound card. The audio drivers are kept from loading because they crashed the kernel before: `snd_soc_mt6886_afe` and `mt6886-mt6368` (the machine driver, which pulls the AFE in) are blacklisted, and `adsp_v1`/`adsp_v2` crash the phone. Loaded by hand without trouble on 2026-12-15: `snd-soc-mtk-common` and `snd-soc-tfa98xx` (both speaker amplifiers probed). The AFE and machine driver are untested.
- `ofono`, `ModemManager`, `lxc-net` (no IPv6 NAT in the kernel), `droidian-fpd` (waits for a HIDL fingerprint service, the vendor image has only AIDL) and `iio-sensor-proxy` (sensorfw cannot reach the sensors service) failed in the recorded Droidian session. `device/install.sh` masks or reconfigures the last three and masks `ofono` (so no calls, texts or mobile data), which was run on an installed system on 2026-12-19: after a restart no unit had failed (`ModemManager` is inactive, not failed). Not yet checked from a clean install. A loaded kernel driver alone does not prove the corresponding userspace feature.
- Plasma Mobile runs on Wayfire with the navigation/keyboard patches, but the window manager crashed twice.
- `bluebinder` (Bluetooth over the Android binder) restarts in a loop on Droidian with Phosh (about 2000 times in 10 h on 2026-12-15); `device/install.sh` now masks it, so Bluetooth does not work.
- Current installation scripts collect manually applied fixes; a clean installation using them has not been verified end to end.
- The display once stayed black after the idle blank and a reboot; a home screen restart brought it back. Not reproduced since.
- The default password is `1234`. Change it.
- `vendor_boot` built with the new module list has not been flashed yet. The tested image had the four modules appended by hand.

## Hardware checklist

What works, what is broken and what is left: [Device-Distro Map](../../DEVICE_DISTRO_MAP.md#feature-test-matrix).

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
