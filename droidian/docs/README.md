# Docs index

**Start with the [Master Handbook](HANDBOOK.md)** ([PDF](HANDBOOK.pdf)): installation, troubleshooting, internals and reference.

This folder holds the operator notes, device record, and agent-facing templates for the Pacman Droidian port.

The [Device-Distro Map](../../DEVICE_DISTRO_MAP.md) covers release artifacts and reproduction gaps across all builds. Sibling build notes: [Ubuntu Touch](../../ubuntu-touch/README.md), [Sailfish OS](../../sailfish/README.md), [FuriOS](../../furios/README.md), [Arch Linux ARM](../../arch/README.md). The handbook covers Droidian; it is not a complete installer for the other distros.

## Read first

- [`../SETUP_GUIDE.md`](../SETUP_GUIDE.md) — the ordered bring-up sequence with the three gates.
- [`../AGENT_BRIEF.md`](../AGENT_BRIEF.md) — rules and task lanes for kernel/adaptation/debug work.
- [`DEVICE_NOTES.md`](DEVICE_NOTES.md) — live device facts and the hardware checklist (fill with evidence).

## Guides

- [`architecture.md`](architecture.md) — stack, invariants, and what is allowed to change.
- [`guides/build-kernel.md`](guides/build-kernel.md) — prepare/inspect/build the kernel and collect artifacts.
- [`guides/flash-and-recovery.md`](guides/flash-and-recovery.md) — slot model, backups, dry-run flash commands, restore routes.
- [`guides/agent-task-board.md`](guides/agent-task-board.md) — task template for K/A/D work (copy per PR/issue).
- [`guides/debug-log-template.md`](guides/debug-log-template.md) — evidence template for Gate 1/boot failures.

## Reference

- [`MODULES.md`](MODULES.md) — module loading / vendor-kernel notes.
- [`DOWNLOADS.md`](DOWNLOADS.md) — stock firmware / ROM inventory (not stored here).
- [`../FILE_GUIDE.md`](../FILE_GUIDE.md) — what each file in the repo is for.

## Visual assets

- [`assets/`](assets/) — diagrams, animations and selected real-device captures used by the README. Captions distinguish observed results from planned or untested work.
- [`assets/src/build.sh`](assets/src/build.sh) — regenerates distributable assets.
