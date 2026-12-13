# Contributing (port notes)

This repo is a hardware bring-up kit. Changes should be small, evidence-backed, and safe by default.

## Ground rules

- **No blind device writes.** Only `scripts/40-flash.sh` and `scripts/45-flash-stock.sh` may flash the phone. Keep dry-run defaults and `YES` confirmations.
- **No preloader/lk experiments.** Treat them as out of bounds unless you have signed, device-proven recovery material.
- **Evidence over claims.** Logs, command output, photos, or serial/telnet captures go with the claim. Update `docs/DEVICE_NOTES.md`.
- **Keep placeholders honest.** `[VERIFY]`, `TODO`, and `<PLACEHOLDER>` mean "not proven on device".

## Useful checks

```bash
for f in scripts/*.sh scripts/tools/team.sh; do bash -n "$f"; done
./scripts/00-preflight.sh
./scripts/40-flash.sh
python3 scripts/tools/check-fragments.py --help
bash docs/assets/src/build.sh
```

## Agent workflow

Use [`AGENT_BRIEF.md`](AGENT_BRIEF.md) for task lanes (K/A/D), STOP gates, and acceptance criteria. Record bring-up evidence with the templates in [`docs/guides/`](docs/guides/).
