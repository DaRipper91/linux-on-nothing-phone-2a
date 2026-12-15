# Installer features under review

A proposal list. Nothing here is built unless its state says so. "First" means it should be in
the first version that writes to a phone.

## What a backup can and cannot do

- **Unlocking the bootloader erases the phone.** A stock phone's apps, photos and messages are
  gone before any installer could read them. Copy them off from Android first.
- **The bootloader cannot read partitions out.** A backup needs a root shell: rooted Android,
  a custom recovery, one of these Linux systems, or a small rescue image the installer starts
  (not built).
- **"Back to my previous OS" is possible for the system, not for the data.** Android's data is
  encrypted with keys tied to the phone; a raw copy is not a dependable restore.
- **Going back to stock Nothing OS needs no backup.** It uses the official firmware.

## Parts of the phone

| Part | Partitions | What it holds | Back up | Restore |
|---|---|---|---|---|
| Identity and radio | `nvram`, `nvdata`, `nvcfg`, `protect1`, `protect2`, `proinfo`, `persist` | IMEI, radio and sensor calibration. No firmware download can replace these | Always | Only onto the same phone |
| Startup | `boot`, `init_boot`, `vendor_boot`, `dtbo`, `vbmeta*`, `logo` | Kernel, startup files, recovery, verification data, boot logo | Yes | Yes |
| Android system | `super` | Android itself (system, vendor, product). About 9 GB | Optional | Yes |
| Chip firmware | `md1img`, `scp`, `sspm`, `tee`, `gz`, `dpm`, `connsys_*`, `audio_dsp` and others | Software for the modem, sensors, security and radio chips | Optional | From official firmware |
| First boot loaders | `preloader`, `lk` | What starts the phone at all. A bad write can leave it unrecoverable | Copy only | **Never** |
| Your data | `userdata`, `metadata` | Apps and files, or the whole Linux system | Linux files only | Linux files only |
| Logs | `expdb`, `nt_log`, `pstore` | Crash records | No | No |

A backup of everything except `userdata` measured about 12 GB on the test phone. Backups hold
the IMEI: keep them off shared or cloud storage unless encrypted.

## Features

| # | Feature | When | State |
|---|---|---|---|
| 1 | Check the computer and the phone | First | Built |
| 2 | Check downloaded files against checksums | First | Built |
| 3 | Download the needed files itself | First | |
| 4 | Guide the bootloader unlock and say what it erases | First | |
| 5 | Refuse to start on low battery or low disk space | First | |
| 6 | Show every command before running it (dry run) | First | |
| 7 | Keep a log of everything it ran | First | |
| 8 | Safe to run again after a pulled cable or a failure | First | |
| 9 | Return to stock Nothing OS | First | Scripts exist, not in the menu |
| 10 | Set the user name and password (images start with `1234`) | First | |
| 11 | Turn SSH on or off, or add a key | First | |
| 12 | After first start, check screen, Wi-Fi and sound and report | First | |
| 13 | Rescue a phone that does not start: get logs, rewrite startup parts | First | |
| 14 | Collect a bug report with serial, IMEI and network names removed | First | |
| 15 | Back up: identity and startup only (small), or everything but data | Later | Script needs root |
| 16 | Restore chosen parts, refusing another phone's backup | Later | |
| 17 | Rescue image so backups work without root | Later | Prototype outside the repo |
| 18 | Save and restore Linux files when switching distro | Later | |
| 19 | Update in place without erasing | Later | |
| 20 | Choose how much space the system gets (now 8 GB) | Later | Build script variable |
| 21 | Choose the desktop (Phosh, Plasma Mobile) | Later | |
| 22 | Preset Wi-Fi, language, keyboard, time zone | Later | |
| 23 | Ready-made images so users need not build them | Later | Kernel files are published, system images are not |
| 24 | Run on Windows or macOS | Later | |
| 25 | Keep two systems installed at once | Unsure | Both slots share `userdata` |

## Never

Relocking the bootloader with these images installed, writing `preloader` or `lk`, editing an
IMEI, restoring another phone's identity partitions, or installing on a model other than `pacman`.
