# Report, 2026-12-13

## Done

**Droidian boots on the phone to a working screen with touch.** The black screen had several causes, each fixed:

| Cause | Fix |
|---|---|
| Modules missing from `vendor_boot` | Added to `kernel/droidian/modules.load` |
| `odm` partition not mounted | `android-odm.mount` |
| Vendor expects a newer display service | Composer 2.3 overlay |
| No GPU driver | Mali r38p1 built for MT6886 |
| Screen blanked by the screensaver | Unblank; not a driver fault |

**Also done**
- Master Handbook (Markdown and PDF), screenshot and credits.
- Repository recreated from a cleaned history, kept private.
- Wi-Fi and Bluetooth drivers built. Wi-Fi sees networks and the Bluetooth adapter appears. Both are needed for the radio to calibrate.
- Repository split into one directory per build.

## In progress when written

- **KDE Plasma Mobile** installed (349 packages, replacing the five Phosh packages). Home and lock screens draw after adding two packages the KDE package does not require: `qml6-module-org-kde-kirigamiaddons-formcard` and `qt6-svg-plugins`. Touch not yet confirmed.
  - The installer was frozen partway by a cgroup freeze of unknown cause; unfreezing it let it finish.
  - A `systemctl daemon-reload` was needed before the service picked up its hardware settings.
  - `bluebinder.service`, Droidian's Bluetooth bridge, restarts in a loop: it cannot read the Bluetooth address.
- **Ubuntu Touch kernel** built (Droidian kernel plus AppArmor) and uploaded to `ubuntu-touch/images/`. Never booted.
- Plasma Mobile, open: it crashed once right after a Power button press and restarted itself; the on-screen keyboard did not open in text fields.
- Plasma Mobile is not usable as shipped: KDE's task library needs `org_kde_plasma_window_management`, Wayfire 0.9 only offers `zwlr_foreign_toplevel_manager_v1`, so the panel buttons have no windows to act on. Patched by sending the buttons through Wayfire's IPC (`droidian/device/plasma/`).
- Keyboard: the stock one works in ordinary apps, not in the app drawer search. Added a button for a fixed build of `wvkbd`.
- Still open: the window manager has segfaulted twice; cause unknown.

## Not tested

- `droidian/device/install.sh` and `scripts/55-device-fixes.sh` against a phone.
- A `vendor_boot` built from the updated module list, flashed.
- `scripts/33-build-connsys.sh` and `device/wifi-up.sh` as written (their commands worked by hand).
- A real Wi-Fi connection, Bluetooth pairing, calls, mobile data, audio, camera, GPS.
- The rearranged paths: no full build has been run since the move into `droidian/`.

## Plan

1. **Ubuntu Touch with Lomiri** is the goal. See [ubuntu-touch/README.md](ubuntu-touch/README.md).
2. **Droidian with KDE Plasma Mobile** is the fallback and the daily system while Ubuntu Touch is built.

## Next

1. Start Plasma Mobile and check screen and touch. Restore Phosh if it fails.
2. Make Wi-Fi and Bluetooth load at boot.
3. Publish the Ubuntu Touch kernel images to `ubuntu-touch/`.
4. Assemble the Ubuntu Touch startup image, overlay and system files.
5. Before the first Ubuntu Touch flash: confirm the Droidian reinstall steps, since it erases the phone's data.
