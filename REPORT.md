# Report, 2026-12-13

## Where things stand

| Build | State |
|---|---|
| Droidian with KDE Plasma Mobile | Boots, touch works, Wi-Fi connects |
| Ubuntu Touch with Lomiri | Boots with Droidian's boot images. Experimental. Its own boot images loop |

## Done

- **Droidian home screen.** The black screen had several causes, each fixed:

| Cause | Fix |
|---|---|
| Modules missing from `vendor_boot` | Added to `droidian/kernel/droidian/modules.load` |
| `odm` partition not mounted | `android-odm.mount` |
| Vendor expects a newer display service | Composer 2.3 overlay |
| No GPU driver | Mali r38p1 built for MT6886 |

- **Wi-Fi and Bluetooth drivers** built. Wi-Fi loads at boot (`pacman-wifi.service`) and connects.
- **KDE Plasma Mobile** in place of Phosh, with patches for the bottom-bar buttons and a keyboard button.
- **Ubuntu Touch first boot.** Lomiri, touch, GPU, Wi-Fi, SSH over USB, OpenStore and `apt` work. Details in [`ubuntu-touch/README.md`](ubuntu-touch/README.md).
  - The black logo was the unmounted `odm` partition. Fixed.
  - Audio services and the MediaTek USB gadget service crash-looped. Switched off.
  - Top bar fitted to the camera cutout and rounded corners.
- **Repository** organised into one directory per build, with a handbook.

## Droidian: broken or untested

- `ofono` (calls and mobile data), `lxc-net`, `droidian-fpd` (fingerprint) and `iio-sensor-proxy` (rotation) failed.
- The window manager crashed twice; cause unknown.
- KDE's own keyboard does not open in the app drawer's search bar.
- Bluetooth pairing, audio, camera and GPS.
- `bluebinder` is masked: it restarted non-stop and used most of a processor core.

## Ubuntu Touch: broken or untested

- No sound. No AppArmor, so apps are not sandboxed.
- Random reboots: the charger driver `aw32280_charger` panics the kernel.
- Display lag: the vsync wait fails many times a second. Cause not proven.
- Its own boot images boot-loop.
- Waydroid needs software rendering and is slow.
- Calls, mobile data, camera, Bluetooth and GPS are untested.

## Not yet verified

- `droidian/device/install.sh`, `scripts/55-device-fixes.sh`, `scripts/33-build-connsys.sh`, and boot-time Wi-Fi through a restart.
- No full Droidian build since the files moved into `droidian/`.
- The Ubuntu Touch image has not been rebuilt with the current overlay.

## Next

1. Fix the charger driver panic.
2. Find the cause of the display lag.
3. Rebuild the Ubuntu Touch image with the fixes and publish it.
4. Find out why Ubuntu Touch's boot images loop.
5. Find out why `ofono` fails.
