# Contributing (port notes)

This repo is a hardware bring-up kit. Changes should be small, evidence-backed, and safe by default.

## Ground rules

- **No blind device writes.** The numbered Droidian partition flash paths are `scripts/40-flash.sh` and `scripts/45-flash-stock.sh`; preserve their dry-run defaults and confirmations. `55-device-fixes.sh` writes installed files and `50-fedora-distrobox.sh` installs packages. Direct installers and sibling distro scripts do not provide a global `DRY_RUN` guarantee.
- **No preloader/lk experiments.** Treat them as out of bounds unless you have signed, device-proven recovery material.
- **Evidence over claims.** Logs, command output, photos, or serial/telnet captures go with the claim. Update `docs/DEVICE_NOTES.md`.
- **Keep placeholders honest.** `[VERIFY]`, `TODO`, and `<PLACEHOLDER>` mean "not proven on device".

## Useful checks

Run these from `droidian/`. A static check or generated image is not a device boot test. Update the [Device-Distro Map](../DEVICE_DISTRO_MAP.md) and the relevant distro status notes without marking untested features as working.

```bash
for f in scripts/*.sh scripts/tools/team.sh; do bash -n "$f"; done
./scripts/00-preflight.sh
./scripts/40-flash.sh
python3 scripts/tools/check-fragments.py --help
bash docs/assets/src/build.sh
```

## Agent workflow

Use [`AGENT_BRIEF.md`](AGENT_BRIEF.md) for task lanes (K/A/D), STOP gates, and acceptance criteria. Record bring-up evidence with the templates in [`docs/guides/`](docs/guides/).
