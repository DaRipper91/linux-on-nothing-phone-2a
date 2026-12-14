# Setup guide: Droidian on the Nothing Phone (2a)

This is the original gated build plan. The [handbook](docs/HANDBOOK.md) records the manually proven rootfs-copy route and subsequent fixes; [REPORT.md](../REPORT.md) distinguishes observed phone results from unverified current builds. No complete rebuild has been validated since the directory move.

Run the commands below from `droidian/`. The numbered host scripts use dry-run guards; read their output before setting `DRY_RUN=0`. `40-flash.sh` and `45-flash-stock.sh` write partitions. `55-device-fixes.sh` installs files over SSH and `50-fedora-distrobox.sh` installs packages on the phone. Direct device installers and the sibling distro scripts do not inherit these guards.

There are three gates. Stop at each one, and don't move on until it passes.

| Gate | Pass means |
|---|---|
| 1 | Our kernel boots and you can get a shell over USB |
| 2 | Droidian boots and `ssh` works |
| 3 | Phosh shows on screen and responds to touch |

---

## Before you start

- **This removes Android user data from the phone.** Droidian lives in `userdata`. The Android vendor partitions stay, because Droidian needs them.
- **You need the Nothing OS 2.6 firmware underneath.** Its system is Android 14 but its vendor image is Android 13 (VNDK 33), so the matching hardware layer is `adaptation-hybris-api33`. Droidian has nothing above API 34, and the Android 16 vendor is API 36. `scripts/45-flash-stock.sh` does the downgrade without touching `preloader` or `lk`: `os` first, `firmware` only if needed, `undo <backup>` to go back.
- **Back up before every risky step.** MediaTek stores IMEI and radio calibration in `nvram`, `nvdata`, `nvcfg`, `protect1` and `protect2`. If you lose them, cellular stops working, and no Nothing image restores them.
- **Have a way back.** Keep the Nothing fastboot ROM for your Android 14 build and a tool with a Nothing-signed Download Agent (the official Nothing Flash Tool) ready before you flash anything. **mtkclient does not work on the 2a:** its download agent is rejected (`DAA_SIG_VERIFY_FAILED`).
- **The bootloader must be unlocked.** `fastboot flashing unlock` (after enabling OEM unlocking in developer options). Unlocking erases all user data.

## Step 0: Build host and tools

The configured Droidian build containers are **amd64** images, cross-targeting arm64. Use an x86_64 Linux build host with a working Docker daemon and about 60 GB free. Install `git`, Git LFS, Docker, `adb`, `fastboot`, Python 3, checksum/archive tools and a telnet client with that host's package manager. The original configuration targeted a CachyOS mini PC; its package commands are not Fedora host commands.

The Asahi MacBook is an ARM64 control/USB SSH host used during bring-up. It is not proof that the configured amd64 kernel/rootfs build containers run natively there. The patched keyboard has a separate arm64 build recipe in [device/plasma](device/plasma/README.md).

## Step 1: Configure and run preflight

1. Unzip this bundle somewhere permanent, for example `~/projects/linux-on-nothing-phone-2a`.
2. Edit `config/pacman.env`. You can't fill `STOCK_FIRMWARE_BUILD` and `STOCK_FIRMWARE_DIR` until step 3. Fill `KERNEL_FORK` once your fork exists (step 4).
3. Boot Android, enable USB debugging, and grant shell root in Magisk. No Magisk yet: unlock the bootloader, patch your current `init_boot.img` in the Magisk app, and `fastboot flash init_boot` the patched file.
4. Run:
   ```bash
   ./scripts/00-preflight.sh
   ```
   Copy the printed values into `docs/DEVICE_NOTES.md`.

## Recovery slot

OrangeFox on the 2a lives inside `vendor_boot`, and there is no `recovery` partition. Flashing our kernel to a slot erases the recovery there. Keep OrangeFox on one slot and put Droidian on the other, then set `RECOVERY_SLOT` and `FLASH_SLOT` in `config/pacman.env`.

To find which slot holds it, boot recovery from each slot, or unpack each `vendor_boot` and look for a `twres/` folder in the recovery ramdisk. The ramdisk is LZ4-compressed, so searching the raw partition finds nothing.

**Before any flash, prove the rescue route works:** `fastboot set_active <recovery slot>`, then `fastboot reboot recovery`, and confirm OrangeFox starts and `adb devices` shows `recovery`. A slot with no OS still needs a matching `boot` and `vendor_boot` for this. If it fails, return with `fastboot set_active <other slot>`.

A full Android 14 ROM flash (step 3) will probably overwrite OrangeFox, and a recovery built for Android 16 modules has to be rebuilt for Android 14.

## Step 2: Back up the phone as it is now

`45-flash-stock.sh undo` requires a verified `super.img`, but the default backup omits `super`. Add `INCLUDE_SUPER=1` for a full stock-undo backup (roughly 9 GB extra); confirm the file and checksums before relying on that route. Boot-set restore alone does not restore the stock system.

```bash
./scripts/05-backup-partitions.sh            # shows what it will copy
INCLUDE_SUPER=1 DRY_RUN=0 ./scripts/05-backup-partitions.sh  # includes super; skips userdata, otp and block aliases
```

Copy the backup folder to a second place, either another drive or cloud storage.

## Step 3: Get onto Android 14 stock

1. Unpack the Nothing OS 2.6 fastboot ROM (`Pacman_U2.6-241021-2253`) into `STOCK_FIRMWARE_DIR` with a `SHA256SUMS` file. Leave out `preloader_raw.img` and `lk.img`.
2. **Do not run Nothing's `flash_all.sh`.** It writes `preloader` and `lk`. Whether the phone's anti-rollback accepts the older ones is unknown, and a refused preloader can hard-brick it.
3. Power off, hold Volume Down + Power, then dry-run and flash stage 1. It erases the phone's data:
   ```bash
   ./scripts/45-flash-stock.sh os
   DRY_RUN=0 ./scripts/45-flash-stock.sh os
   fastboot reboot
   ```
   Run `firmware` only if calls, Wi-Fi or camera need it. `undo <backup>` puts Android 16 back (without your data). Neither the mix of old OS and new firmware nor `undo` has been run on a real 2a.
4. Set up Android minimally, patch `init_boot` with Magisk, and grant shell root again.
5. Run the preflight again. `Vendor API level` must now read `33`.
6. Back up again (`INCLUDE_SUPER=1 DRY_RUN=0 ./scripts/05-backup-partitions.sh`). **This backup is your restore point** for every later step.

## Step 4: Prepare the kernel tree

1. Create your fork first. A shallow clone can only push to a remote that already has the history:
   - **GitHub:** fork `NothingOSS/android_kernel_5.15_nothing_mt6886`.
   - **GitLab:** New project → Import → Repository by URL.
   Then put the fork URL in `KERNEL_FORK`.
2. Run:
   ```bash
   ./scripts/10-prepare-kernel.sh
   DRY_RUN=0 ./scripts/10-prepare-kernel.sh
   ```
3. Push the `droidian` branch and open a PR or MR against your fork's default branch. All agent work goes through PRs from here on.

## Step 5: Inspect the stock firmware

With Android 14 booted, rooted and connected:

```bash
DRY_RUN=0 ./scripts/20-inspect-stock.sh
```

Open `~/droidian-pacman/stock/REPORT.md`. The agent uses it for tasks K1–K4.

## Step 6: Hand the kernel work to the agent

Give your agent `AGENT_BRIEF.md` with the kernel repo open. Tasks K1–K5 cover verifying offsets and the cmdline, checking the config merge, diffing against stock, writing `modules.load`, and the first build. Review each PR yourself.

To build it yourself instead:
```bash
DRY_RUN=0 ./scripts/30-build-kernel.sh
```

Images land in `~/droidian-pacman/images/`.

## Step 7, Gate 1: First kernel boot

```bash
adb reboot bootloader
./scripts/40-flash.sh kernel             # review it: check the slot in each line
DRY_RUN=0 ./scripts/40-flash.sh kernel   # type YES
fastboot reboot
```

On the host, watch `dmesg -w` and `ip -br link`. Userdata still holds Android's data at this point, so the Halium initramfs won't find a Droidian rootfs. It should bring up USB networking and offer a debug telnet shell, usually at `192.168.2.15`:

```bash
telnet 192.168.2.15
dmesg | tail -100        # on the phone, inside telnet
```

- **Pass:** you get the telnet shell. Save `dmesg` to `docs/logs/`.
- **Fail:** the phone loops, shows only the bootloader, or no USB network appears. Restore stock (or use `restore-recovery` from OrangeFox) and give the agent the symptoms (task D1):
  ```bash
  DRY_RUN=0 ./scripts/40-flash.sh restore ~/droidian-pacman/backup/<android14-backup-folder>
  ```

## Step 8, Gates 2 and 3: Adaptation, rootfs, Droidian

**Untested full-image route:** these commands describe the adaptation builder. They are not the rootfs installation path proven on the test phone. Use the handbook SOP-7 for the recorded manual API 33 rootfs/devtools copy and SOP-9/10 for display fixes. Do not equate a generated image with a validated boot.

```bash
DRY_RUN=0 ./scripts/35-adaptation-rootfs.sh init
#   agent task A1: add device files under packages/adaptation-nothing-pacman/sparse/
DRY_RUN=0 ./scripts/35-adaptation-rootfs.sh package
DRY_RUN=0 ./scripts/35-adaptation-rootfs.sh add-kernel
DRY_RUN=0 ./scripts/35-adaptation-rootfs.sh index
DRY_RUN=0 ./scripts/35-adaptation-rootfs.sh rootfs
```

Then flash. **This wipes userdata.**

```bash
adb reboot bootloader     # or: Vol- + Power
DRY_RUN=0 ./scripts/40-flash.sh rootfs ~/droidian-pacman/adaptation/nothing/pacman/droidian/images/<image>
fastboot reboot
```

- **Gate 2:** `ssh droidian@10.15.19.82` works. The default password is `1234`. Change it right away with `passwd`. If that address doesn't answer, check `ip neigh` on the host.
- **Gate 3:** Phosh appears and touch works.

## Step 9: Bring up the hardware

Work through the checklist in `docs/DEVICE_NOTES.md` one item at a time: display, touch, Wi-Fi, audio, modem and calls, Bluetooth, sensors, camera. Most fixes are modules (`docs/MODULES.md`) or adaptation files. These are agent tasks K6 and A2.

## Step 10: Fedora on top (untested)

Fedora distrobox remains optional future work. Container startup and exported GUI apps have not been demonstrated. From the host, while logged in as the ordinary user:

```bash
scp scripts/50-fedora-distrobox.sh droidian@10.15.19.82:~
ssh -t droidian@10.15.19.82 'bash ~/50-fedora-distrobox.sh'            # dry run
ssh -t droidian@10.15.19.82 'DRY_RUN=0 bash ~/50-fedora-distrobox.sh'
```

Then run `distrobox enter fedora` to get Fedora with `dnf`. To pin Fedora apps to the Phosh app grid, set `EXPORT_APPS="app1 app2"`.

---

## Getting back to Android

- **Kernel only:** run `40-flash.sh restore <android14-backup>`. Android boots again if userdata wasn't wiped.
- **From OrangeFox:** `fastboot set_active <recovery slot>`, `fastboot reboot recovery`, then `40-flash.sh restore-recovery <android14-backup>`.
- **After the rootfs flash:** flash the Nothing OS 2.6 fastboot ROM. It restores everything, though Android setup starts from scratch.
- **Worst case (no fastboot, no recovery):** the official Nothing Flash Tool in MediaTek download mode, then restore your own `nv*` and `protect*` images. Do not count on mtkclient.
