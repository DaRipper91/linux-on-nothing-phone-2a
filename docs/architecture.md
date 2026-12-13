# Architecture & invariants

This is the technical shape of the port. If a change breaks one of these invariants, it needs an explicit reason in `DEVICE_NOTES.md` and the relevant PR.

## Layer model

<p align="center">
  <img src="assets/stack.svg" alt="Software stack diagram for Nothing Phone (2a) pacman" width="100%">
</p>

```text
Fedora (distrobox)          — user apps, phase 4, optional
Droidian trixie + Phosh     — GNU/Linux userspace in userdata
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
- **Dry-run is default.** A script that can mutate state must go through `run()` / `confirm()` in `scripts/lib.sh`.
- **Evidence before claims.** "Boots" means a log/shell/UI observation recorded in `docs/DEVICE_NOTES.md`.

## Build artifacts

| Artifact | Produced by | Used by |
|---|---|---|
| `linux-*.deb` | `scripts/30-build-kernel.sh` | adaptation packaging / local apt repo |
| `boot.img`, `init_boot.img`, `vendor_boot.img`, `vbmeta.img` | kernel build (packaging snippets) | `scripts/40-flash.sh kernel` |
| `kernel.config` | collected from build obj | diff vs stock config (task K3) |
| adaptation `.deb` | `scripts/35-adaptation-rootfs.sh package` | rootfs build |
| Droidian userdata image | `scripts/35-adaptation-rootfs.sh rootfs` | `scripts/40-flash.sh rootfs` |

## Config merge order (conceptual)

<p align="center">
  <img src="assets/config-merge.svg" alt="Kernel config merge cascade verified by check-fragments.py" width="100%">
</p>

Nothing GKI/MTK defconfig base + Droidian common fragments (`halium`, `droidian`) + device fragment (`kernel/droidian/pacman.config`) + module list (`kernel/droidian/modules.load`).

Use `scripts/tools/check-fragments.py` and the stock-vs-built config diff before flashing.

## Unknowns / verify-on-device

Values marked `[VERIFY]` in `kernel/debian/kernel-info.mk` must be confirmed against stock images (`scripts/20-inspect-stock.sh`, task K1). Do not "clean up" a `[VERIFY]` without evidence.
