# Testing the Droidian build on a Nothing Phone (2a)

For an outside tester. Build of 2026-12-19. **Experimental: it can leave a phone unbootable, and
the full route below has never been run start to finish.** You do it at your own risk.

Questions and results: [theripper81791@gmail.com](mailto:theripper81791@gmail.com)

## Stop here if any of these is true

- The phone is not a **Nothing Phone (2a)** (`pacman`). Not the 2a Plus, not the 2.
- The bootloader is locked, or you are not prepared to **lose everything on the phone**.
- You cannot get the phone back to stock by a route you trust **other than our scripts**
  (for example Nothing's signed flash tool). On the test phone, the 2.6 stock system did not
  finish booting after a downgrade, so do not count on "Return to stock" in our menu.
- You have no copy of your IMEI partitions and cannot accept losing calls for good:
  `nvram`, `nvdata`, `nvcfg`, `protect1`, `protect2`, `proinfo`, `persist`. Copying them needs root.
  Our scripts do not write them, but that is no substitute for a backup. Keep it private.
- It is your only phone.

## What to expect

| Works on the test phone | Does not work | Not tried |
|---|---|---|
| Boot, screen, touch, Wi-Fi, SSH over USB, photos (front and rear) | Sound, video recording, calls, texts, mobile data, Bluetooth, fingerprint, auto-rotate | GPS, suspend over long periods, brightness, flashlight |

Calls, texts, mobile data, Bluetooth, fingerprint and rotation are switched off on purpose for now.
Full status: [Device-Distro Map](../DEVICE_DISTRO_MAP.md).

The image you were sent was built from this repository and **has not been booted**. The camera
fix in it was tried on an installed phone, not on a fresh image.

## You need

- A Linux computer with about 20 GB free, a data USB cable, `python3`, `adb`, `fastboot`,
  `img2simg`, `mke2fs`, `7z`.
- A charged phone.
- The stock 2.6 archives `Pacman_U2.6-241021-2253-image-boot.7z` and `...-image-logical.7z.001`
  to `.004` from [nothing_archive](https://github.com/spike0en/nothing_archive).
- From the sender: `userdata.sparse.img`, `boot.img`, `init_boot.img`, `vendor_boot.img`,
  `vbmeta.img`, `SHA256SUMS`.

## Set up the folders

**First**, in the folder holding the files you were sent, check they arrived intact:

```sh
sha256sum -c SHA256SUMS
```

Then set up:

```sh
git clone https://github.com/DaRipper91/nothing-2a-linux.git
mkdir -p workshop/images workshop/build/droidian workshop/downloads/stock-U2.6
```

`workshop/` sits beside the clone, not inside it. Put the four boot images in `workshop/images/`,
`userdata.sparse.img` and `SHA256SUMS` in `workshop/build/droidian/`, and the stock archives in
`workshop/downloads/stock-U2.6/`.

## Install

```sh
cd nothing-2a-linux
python3 common/installer/tui.py
```

1. Choose **Check the computer and the phone**.
   If it offers a file check, "Droidian downloads" will show as missing. That is expected: those
   are only needed to build the image, and you were sent a built one.
2. Choose install, then **Full install, starting from stock Nothing OS**.
3. Run the **Dry run** first and read what it would do.
4. Then **Do it**. **The installer will not install without a verified copy of your IMEI
   partitions.** Stock Nothing OS gives no root, so after unlocking, patch your build's `init_boot`
   with Magisk (your build's file is in nothing_archive), grant the adb shell root, and run
   `IDENTITY_ONLY=1 DRY_RUN=0 bash droidian/scripts/05-backup-partitions.sh`. This backup route has
   not been tried from this guide. Each script asks you to type `YES`. **This erases the phone.** It writes slot A,
   `userdata` and the logical partitions, never `preloader` or `lk`.
5. The first start installs the fixes and restarts once. Allow 25 minutes. Do not pull the cable.

If anything stops with an error, **do not improvise a flash**. Keep the log the installer names
(under `workshop/logs/`) and ask.

## First login

```sh
ssh droidian@10.15.19.82
```

The password is `1234`. **Change it at once** with `passwd`: SSH also answers over Wi-Fi.

## What to test

1. Screen and touch. Lock and unlock.
2. Wi-Fi: connect, restart, check it comes back (it takes about a minute after boot).
3. Camera: photo with the rear and front camera. Video is expected to freeze.
4. `systemctl --failed` should list nothing.
5. Restart three times. Note any logo that stays or loops, and how long it lasted.
6. Charging and battery percentage.

Do **not** load sound drivers (`snd_soc_mt6886_afe`, `mt6886-mt6368`, `adsp_v1`, `adsp_v2`):
they have crashed the kernel.

## Report

For each item: what you did, what you saw, and whether it happened again. Add your Nothing OS
version before installing, and whether the install finished. **Never send your IMEI, serial number,
Wi-Fi names or passwords.** Logs can contain them, so read them first.
