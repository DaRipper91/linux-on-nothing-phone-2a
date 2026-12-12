# Guide: build & inspect the kernel

## Prereqs

- `config/pacman.env` filled (`KERNEL_FORK` before push).
- Docker/engine usable by your user.
- Enough disk (~60 GB free is comfortable).

## 1) Prepare source

```bash
./scripts/10-prepare-kernel.sh               # dry-run
DRY_RUN=0 ./scripts/10-prepare-kernel.sh
```

This clones Nothing's kernel/modules, creates/uses the `droidian` work branch, copies packaging from `kernel/debian/` and device config from `kernel/droidian/`, and pulls common fragments.

## 2) Inspect stock (needs rooted phone on Android 14)

```bash
DRY_RUN=0 ./scripts/20-inspect-stock.sh
```

Read the generated report under `$STOCK_DIR` (`REPORT.md`) and copy confirmed values into `docs/DEVICE_NOTES.md`.

## 3) Build

```bash
DRY_RUN=0 ./scripts/30-build-kernel.sh
```

Outputs (typical):

```text
$PACKAGES_DIR/linux-*.deb
$WORK_ROOT/images/boot.img
$WORK_ROOT/images/init_boot.img
$WORK_ROOT/images/vendor_boot.img
$WORK_ROOT/images/vbmeta.img
$WORK_ROOT/images/kernel.config
```

## 4) Check config

```bash
python3 scripts/tools/check-fragments.py --help
# compare stock vs built config (task K3 / your workflow)
```

## 5) Only then flash

Use the [flash & recovery guide](flash-and-recovery.md). Kernel flash is a Gate 1 action.
