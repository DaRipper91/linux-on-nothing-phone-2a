# Guide: build & inspect the kernel

<p align="center">
  <img src="../assets/pipeline.svg" alt="Build-to-phone pipeline and safety air-gap" width="100%">
</p>

## Prereqs

Run host commands from `droidian/`. The configured containers are amd64 and cross-target arm64: use an x86_64 build host. The ARM64 Asahi MacBook used for USB control is not a demonstrated native host for this container build. No complete rebuild has been verified since the directory move.

- `config/pacman.env` filled (`KERNEL_FORK` before push).
- Docker/engine usable by your user.
- Enough disk (~60 GB free is comfortable).

## 1) Prepare source

```bash
./scripts/10-prepare-kernel.sh               # dry-run
DRY_RUN=0 ./scripts/10-prepare-kernel.sh
```

This clones Nothing's kernel/modules, creates/uses the `droidian` work branch, copies packaging from `../common/kernel/debian/` and device config from `../common/kernel/droidian/`, and pulls common fragments.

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

<p align="center">
  <img src="../assets/config-merge.svg" alt="Kernel config merge order and check-fragments verification" width="100%">
</p>

```bash
python3 scripts/tools/check-fragments.py --help
# compare stock vs built config (task K3 / your workflow)
```

## 5) Only then flash

Use the [flash & recovery guide](flash-and-recovery.md). Kernel flash is a Gate 1 action.
