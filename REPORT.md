# Development report — 2026-12-14

This snapshot distinguishes results seen on the manually prepared test phone from what the published artifacts and current scripts reproduce. The [project README](README.md) contains the selected device photos; each distro has its own build and operation notes. Sailfish camera and Weather results were added after further phone testing the same day; no complete rebuild was performed.

## Builds and releases

| Build | Observed result | Known limits | Published artifacts |
|---|---|---|---|
| [Droidian](droidian/README.md) | Phosh screen, touch, GPU, USB SSH, Wi-Fi; patched Plasma Mobile also runs | No sound; `ofono`, fingerprint and rotation services failed; Plasma window manager crashed twice | [Experimental release](https://github.com/DaRipper91/linux-on-nothing-phone-2a/releases/tag/droidian-20261214-experimental): eight kernel modules and source archives, no complete installation image |
| [Ubuntu Touch](ubuntu-touch/README.md) | Lomiri, touch, GPU, Wi-Fi, USB SSH, OpenStore and writable-root `apt` after manual fixes | Own boot images boot-loop; charger-driver panic; display lag; no sound or AppArmor confinement; Waydroid images/data removed after slow software-rendering test | [Experimental release](https://github.com/DaRipper91/linux-on-nothing-phone-2a/releases/tag/ut-20261213-experimental): rootfs predating the fixes, historical boot images and checksums. Do not flash its boot-image set |
| [Sailfish OS](sailfish/README.md) | Boot, Lipstick display, touch, setup, USB SSH and Wi-Fi including after restart; after later manual fixes, front and rear photos and Weather city search | No sound or Android App Support; sensor service disabled; video recording fails in the hardware encoder; GNSS no fix; Bluetooth does not turn on; mobile service untested | [Experimental release](https://github.com/DaRipper91/linux-on-nothing-phone-2a/releases/tag/sailfish-20261214-experimental): build/preparation scripts in source archives; no prepared image |
| [FuriOS](furios/README.md) | Phosh display, touch, keyboard, setup, Wi-Fi and USB SSH | No calls/texts/data, sound or auto-rotation | [Experimental release](https://github.com/DaRipper91/linux-on-nothing-phone-2a/releases/tag/furios-20261214-experimental): build/preparation scripts in source archives; no prepared image |
| [Arch Linux ARM](arch/README.md) | Native boot and USB SSH from an Asahi MacBook; direct 1084×2412 `modetest -M mediatek` color pattern on the panel | No desktop/login screen; one kernel panic, cause unknown; hardware largely untested. Development paused | [Paused work-in-progress release](https://github.com/DaRipper91/linux-on-nothing-phone-2a/releases/tag/arch-20261214-wip): build/setup scripts in source archives; no prepared image |

## Patches behind the observed results

- **Droidian display:** four omitted display-chain modules were appended to the tested `vendor_boot`; their names are now in [`modules.load`](droidian/kernel/droidian/modules.load). The `odm` mount, HIDL composer 2.3 overlay and matching Mali r38p1 modules resolved successive black-screen failures. See [device notes](droidian/docs/DEVICE_NOTES.md).
- **Droidian connectivity and Plasma:** Wi-Fi requires the Wi-Fi and Bluetooth drivers together. [`pacman-wifi.service`](droidian/device/sparse/etc/systemd/system/pacman-wifi.service) records boot loading; restart persistence remains unverified for Droidian. [Plasma patches](droidian/device/plasma/README.md) route navigation through Wayfire IPC and add a patched `wvkbd` keyboard.
- **Ubuntu Touch:** the overlay mounts `odm`, disables crash-looping audio/USB services and extends shell startup time. Those changes worked by hand; the published rootfs predates them. Waydroid was tested with slow software rendering; its images, data and launchers were subsequently removed while keeping the package idle to preserve `ubuntu-touch-android9plus`.
- **FuriOS and Sailfish:** preparation strips upstream partition-flashing tools, adapts the Android hardware layer and reuses the working kernel/modules. FuriOS selects one boot; Sailfish keeps itself selected after a successful home-screen startup. Their distro READMEs describe the different fallback timers. Later on 2026-12-14, Sailfish gained a Mali `r38p1` PID-namespace patch ([`droidian/patches`](droidian/patches), applied by `32-build-mali.sh`) and [config fixes](sailfish/fixes) for a stalled sensor hub, wrong-chip autofocus drivers, device permissions and audio. The published binaries predate them.
- **Arch:** uses direct DRM/KMS for the color test rather than a proven desktop graphics path. KWin was denied `/dev/dri/card0`; later group-membership changes have not been checked on screen.

## Reproduction gaps

- **Droidian:** no complete rebuild verified since the directory move. The updated module-list image has not been flashed; the tested image was edited manually. `device/install.sh`, `55-device-fixes.sh`, `33-build-connsys.sh` and boot-time Wi-Fi through restart are not validated end to end.
- **Ubuntu Touch:** no rebuilt image containing the current overlay has been verified. The boot-looping boot-image set remains historical; the working phone uses Droidian's boot images.
- **Sailfish/FuriOS/Arch:** scripts record operations applied manually. Their present build/preparation/setup flows have not been run end to end. Source archives are not installation images.
- **Fedora distrobox:** optional future work; neither container startup nor exported applications have been demonstrated on the phone.
- **Hardware:** screenshots prove the shown UI or test pattern, not calls, audio, camera, suspend, or general stability. Consult each distro's status table before treating a feature as working.

## Next work

1. Capture persistent logs for the charger-driver panic and any Arch panic; do not assume they share a cause.
2. Rebuild and validate Droidian's current module list and installer on a clean setup.
3. Rebuild Ubuntu Touch with its overlay fixes and diagnose its own boot-image loop and display lag.
4. Investigate Droidian/FuriOS telephony and audio separately from service startup status.
5. Validate prepared Sailfish/FuriOS images end to end before publishing them; retain the partition-write protections and Sailfish Android-rootfs lock.
6. Get Sailfish video recording working: the H.264 encoder rejects the 3840x2160 stream.
7. Resume Arch only with a focused desktop/login display test and a recorded recovery route.
