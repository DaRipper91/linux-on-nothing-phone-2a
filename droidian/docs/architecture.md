# Architecture & invariants

This is the technical shape of the port. If a change breaks one of these invariants, it needs an explicit reason in `DEVICE_NOTES.md` and the relevant PR.

## Layer model

<p align="center">
  <img src="assets/stack.svg" alt="Software stack diagram for Nothing Phone (2a) pacman" width="100%">
</p>

```text
Fedora (distrobox)          — optional future work; untested
Droidian trixie + Phosh / Plasma Mobile — userspace image in userdata
libhybris / Halium          — Android HAL bridge (needs matching vendor)
Linux 5.15 GKI (pacman)     — our boot/init_boot/vendor_boot + vbmeta
Nothing OS 2.6 vendor       — stock vendor/firmware/dtbo kept underneath (API 33)
MT6886 hardware             — Nothing Phone (2a), A/B slots, fastbootd
```

## Hard invariants

- **Vendor stays stock (API 33 / VNDK 33).** Droidian's hybris adaptation target is selected for this vendor. Don't mix random vendor blobs.
- **`preloader` and `lk` are never written by kit scripts.** `scripts/45-flash-stock.sh` hard-refuses them.
- **`FLASH_SLOT != RECOVERY_SLOT`.** Kernel flashing replaces `vendor_boot`, which is where OrangeFox lives.
- **`dtbo` stays stock during kernel experiments.** Touch/display issues can come from dtbo mismatch; don't guess.
- **Droidian host guards have a defined scope.** Numbered host scripts use `scripts/lib.sh` (the Fedora helper has its own dry-run wrapper). Direct phone installers, Ubuntu Touch builders and sibling distro preparation scripts act directly. Setting `DRY_RUN=1` does not make those scripts safe to run against a phone.
- **Evidence before claims.** "Boots" means a log/shell/UI observation recorded in `docs/DEVICE_NOTES.md`.

## Other distro paths

Ubuntu Touch, Sailfish and FuriOS reuse the existing Droidian boot stack and an adapted Android hardware layer. Their rootfs images live on `/userdata`; `rootfs.img` takes priority over `ubuntu.img`. Arch reuses the kernel/modules, but its demonstrated panel output is a direct `modetest` DRM/KMS pattern, not a working desktop or proof of accelerated graphics. See the [Device-Distro Map](../../DEVICE_DISTRO_MAP.md) and each distro's own instructions for image-selection/fallback behavior.

## Build artifacts

These are intended build outputs. They are not all attached to GitHub releases or verified by a complete current rebuild. The Droidian release contains eight modules; Ubuntu Touch's attached rootfs predates overlay fixes; Sailfish/FuriOS/Arch releases contain source only.

| Artifact | Produced by | Used by |
|---|---|---|
| `linux-*.deb` | `scripts/30-build-kernel.sh` | adaptation packaging / local apt repo |
| `boot.img`, `init_boot.img`, `vendor_boot.img`, `vbmeta.img` | kernel build (packaging snippets) | `scripts/40-flash.sh kernel` |
| `kernel.config` | collected from build obj | diff vs stock config (task K3) |
| adaptation `.deb` | `scripts/35-adaptation-rootfs.sh package` | rootfs build |
| Droidian userdata image | `scripts/35-adaptation-rootfs.sh rootfs` | `scripts/40-flash.sh rootfs` |

## Config merge order (conceptual)

<p align="center">
  <img src="assets/config-merge.svg" alt="Declared kernel config merge order; validate the resulting config with check-fragments.py" width="100%">
</p>

Later config fragments win: `gki_defconfig` → common `halium.config` → common `droidian.config` → `mt6886.config` → `pacman.config` → `container.config`. The separate `../common/kernel/droidian/modules.load` selects first-stage modules for `vendor_boot`; it is not a Kconfig fragment.

Use `scripts/tools/check-fragments.py` and the stock-vs-built config diff before flashing.

## Unknowns / verify-on-device

Values marked `[VERIFY]` in `../common/kernel/debian/kernel-info.mk` must be confirmed against stock images (`scripts/20-inspect-stock.sh`, task K1). Do not "clean up" a `[VERIFY]` without evidence.
