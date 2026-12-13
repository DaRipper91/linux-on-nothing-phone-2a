# Report, 2026-12-13

## Where things stand

| Build | State |
|---|---|
| Droidian with KDE Plasma Mobile | Boots, touch works, Wi-Fi connects. The daily system for now. |
| Ubuntu Touch with Lomiri | Images built and published. **Never booted. Do not flash.** |

## Done tonight

- **First home screen.** The black screen had several causes, each fixed:

| Cause | Fix |
|---|---|
| Modules missing from `vendor_boot` | Added to `droidian/kernel/droidian/modules.load` |
| `odm` partition not mounted | `android-odm.mount` |
| Vendor expects a newer display service | Composer 2.3 overlay |
| No GPU driver | Mali r38p1 built for MT6886 |

- **Wi-Fi and Bluetooth drivers** built. Wi-Fi now loads at boot (`pacman-wifi.service`) and connects.
- **KDE Plasma Mobile** replaced Phosh. It needed three fixes:
  - Two packages it does not depend on: `qml6-module-org-kde-kirigamiaddons-formcard` and `qt6-svg-plugins`.
  - The bottom-bar buttons: KDE only sees KWin's windows, so they now talk to Wayfire (`droidian/device/plasma/`).
  - A keyboard button running a build of `wvkbd` that no longer crashes under Wayfire.
- **Ubuntu Touch kernel** (Droidian kernel plus AppArmor) and our changes to Nothing's source published.
- **Ubuntu Touch device folder** written (`ubuntu-touch/port/`).
- **Repository** reorganised into one directory per build, with a handbook.

## After the software update

A system update replaced the graphics bridge libraries (libhybris) and the phone restarted twice to apply it. It came back up with KDE running and the button patch intact. Two problems found and fixed, both there before the update:

- Wi-Fi was gone after any restart: nothing loaded its drivers.
- `bluebinder`, Droidian's Bluetooth bridge, restarted non-stop and used most of a processor core. It is now masked (`systemctl unmask bluebinder` undoes it).

## Still broken or untested

- **Failed services:** `ofono` (calls and mobile data), `lxc-net`, `droidian-fpd` (fingerprint), and `iio-sensor-proxy` (rotation).
- The window manager has crashed twice; cause unknown.
- KDE's own keyboard does not open in the app drawer's search bar. Use the keyboard button.
- Bluetooth pairing, calls, mobile data, audio, camera, GPS.
- `droidian/device/install.sh`, `scripts/55-device-fixes.sh`, `scripts/33-build-connsys.sh` and the new boot-time Wi-Fi unit through a restart.
- No full build has run since the files moved into `droidian/`.

## Next

1. Restart the phone once and check that Wi-Fi comes back.
2. Plan the first Ubuntu Touch boot.
3. Before the first Ubuntu Touch flash: confirm the Droidian reinstall steps, since it erases the phone's data.
4. Find out why `ofono` fails.

## Update: Ubuntu Touch first boot (2026-12-13)

This replaces the "never booted" lines above. Details are in [`ubuntu-touch/README.md`](ubuntu-touch/README.md).

- Ubuntu Touch boots to Lomiri using Droidian's boot images. Its own boot images boot-loop.
- A black logo on first boot was the unmounted `odm` partition. Fixed.
- Top bar fitted to the camera cutout and corners; system image grown to 16 GB.
- Open: sound, random reboots (charger driver panic), lag, no AppArmor.
