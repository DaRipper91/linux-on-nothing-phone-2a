# Installer

A text menu, run on a Linux computer, that will install a distro on the Nothing Phone (2a).

```sh
python3 common/installer/tui.py
```

**It cannot write to the phone yet.** It checks the computer and the phone, verifies
downloaded files, shows what an install will do and builds Droidian's userdata image.

Features being considered, including backups: [FEATURES.md](FEATURES.md).

## Adding a distro

Put an `installer.json` in the distro's folder. The menu picks it up.

| Key | Meaning |
|---|---|
| `order` | Position in the menu |
| `name`, `status`, `about` | Text shown in the menu |
| `files` | Groups to verify: `label`, `dir` (under `workshop/`), and either `pinned` (a checksum list in this repo) or `sums` (a list inside `dir`), plus optional `names` |
| `plan` | Steps, each with `text` and `built` |
| `build` | Optional script, from the repo root, that builds the userdata image on the computer |

## Files

`core.py` holds the checks, `tui.py` the menu, `stock-U2.6.sha256` the pinned checksums of
the stock images, taken from the list published with that firmware.

Test: `python3 common/installer/test_core.py`
