# Installer

A text menu, run on a Linux computer, that will install a distro on the Nothing Phone (2a).

```sh
python3 common/installer/tui.py
```

It scans which system is on the phone and marks the install modes that fit it, checks the computer and the phone, finds which mode the phone is in and restarts it into
the bootloader after asking, verifies downloads, sets the password and SSH choices,
builds Droidian's image, installs by running the distro's own flash scripts, then watches the
first start and saves a report. Every write can be run dry first, and each script asks for
`YES`. **Only the system-only install has been used on a phone** (see the [Device-Distro Map](../../DEVICE_DISTRO_MAP.md)).

To put it in the app menu:

    sh common/installer/add-to-menu.sh

The menu entry runs the installer from this folder, so it follows whatever is checked out.

After the first start, "make the system storage bigger" grows Droidian's system image from
8 GB to as much as safely fits.

Every menu has a help panel for the highlighted entry, a badge saying whether it writes to the
phone, number keys, and `?` for button combinations. `NO_COLOR=1` turns colour off.

A window version, `gui.py`, needs PySide6. It shows the same hints and badges and runs each action
through `headless.py` in a pseudo-terminal, so the scripts' questions (YES, sudo, ssh) work as in the
text menu. Run `python3 common/installer/gui.py`, or `sh common/installer/add-to-menu.sh` for a menu entry.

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
| `image` | Where the built image lands, under `workshop/` |
| `modes` | What "Install" offers: `name`, `about`, `steps` (script and arguments, `{image}` is replaced), optional `needs_slot` |

## Files

`scan.py` works out which system is installed, `phone.py` finds the phone's mode, `hints.py` holds the menu text and badges, `core.py` holds the checks, `flash.py` runs the scripts, `firstboot.py` and `phone_checks.sh`
watch and check the phone, `tui.py` is the menu, `stock-U2.6.sha256` the pinned checksums of
the stock images, taken from the list published with that firmware.

Test: `python3 common/installer/test_core.py`
