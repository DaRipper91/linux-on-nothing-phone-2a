# Agent brief: Droidian port for Nothing Phone (2a) "pacman"

**Scope updated 2026-12-14:** this is the original Droidian kernel/adaptation task plan, not a claim that K/A tasks remain untouched or that all procedures have been reproduced. Consult [Device-Distro Map](../DEVICE_DISTRO_MAP.md), [device notes](docs/DEVICE_NOTES.md), and the sibling distro READMEs before assigning work. The build-team runner still contains pre-directory-move paths; see [team/README.md](team/README.md).

**Targets:** opencode (free models or Go subscription) and Claude Code in the terminal are the primary targets. Use Claude Code for tasks marked **[full-trust]**, which need deep reasoning across the kernel and boot chain. agy is secondary; see the section at the end.

---

## Context

- **Goal:** Droidian (Debian + Phosh, Halium/libhybris) running on the Nothing Phone (2a) on top of Nothing OS 2.6 (Android 14 system, Android 13/API 33 vendor). Fedora remains untested future work in a distrobox container. The container isn't your concern unless a kernel option blocks it.
- **Device:** MediaTek Dimensity 7200 Pro (MT6886), Mali-G610 GPU, A/B slots, boot header v4 with a separate `init_boot`, GKI 5.15.
- **Kernel:** `NothingOSS/android_kernel_5.15_nothing_mt6886`, branch `mt6886/Pacman/t` (Nothing OS 2.x / Android 14, 5.15.104, android13-5.15 GKI). Out-of-tree modules are in `NothingOSS/android_kernel_modules_nothing_mt6886`, same branch.
- **Droidian base:** API level 33 (`adaptation-hybris-api33`; the stock vendor image is VNDK 33). The build container is `quay.io/droidian/build-essential:trixie-amd64`. Packaging logic lives in `/usr/share/linux-packaging-snippets/kernel-snippet.mk` inside that container. Read it when behavior is unclear. Don't guess.
- **Config merge order** (later wins): `gki_defconfig` → `droidian/common_fragments/halium.config` → `droidian/common_fragments/droidian.config` → `droidian/mt6886.config` (Nothing's `mgk_64_k515_defconfig`) → `droidian/pacman.config` → `droidian/container.config`.
- **Paths:** see `config/pacman.env`. Stock facts are in `../../workshop/stock/` (`REPORT.md`, `device/stock.config`, `unpacked/`).
- **Background reading:** `docs/MODULES.md`. Why stock modules won't load is the core problem of this port.

## Hard rules

1. **Never write to the phone.** Don't run `scripts/40-flash.sh`, `scripts/45-flash-stock.sh`, `fastboot flash`, `fastboot erase`, `dd` against block devices, or `05-backup-partitions.sh` with `DRY_RUN=0`. the owner flashes. You prepare and explain.
2. **PRs only.** Work on a topic branch off `droidian`, push to the `fork` remote, and open a PR (GitHub) or MR (GitLab). Never push to `droidian` or the default branch directly.
3. **Dry-run first where implemented.** Numbered Droidian host scripts support `DRY_RUN`; paste safe output in the PR. Direct device installers and sibling distro scripts do not implement that guard. Never run them against a device merely by setting `DRY_RUN=1`. Use static checks or an isolated image fixture instead.
4. **No secrets in git.** Never commit `adaptation/**/private/` (the apt signing key).
5. **No comments in `droidian/modules.load`.** The snippet turns each line into a `find -name` argument.
6. **Cite evidence.** Every value you change in `kernel-info.mk` names its source in the PR description: a `REPORT.md` line, the snippet source, or a stock file.
7. **Stop at gates.** When a task says STOP, finish the PR, summarize, and wait for the owner.

---

## Tasks

Do them in order. Each task gets its own PR unless it says otherwise.

### K1: Verify boot image parameters
**Input:** `stock/REPORT.md`, `stock/unpacked/*/header.txt` and `mkbootimg_args.txt`.
**Do:** check every `[VERIFY]` value in `debian/kernel-info.mk` against stock: header version, page size, base and offsets, cmdline, OS version, patch level. Fix mismatches. Build the cmdline from the stock `cmdline.txt`, minus anything the bootloader adds at runtime. Keep `console=tty0 droidian.lvm.prefer`, and drop any `systempart=`.
**Done when:** the PR has a table with columns field | stock | ours | source.

### K2: Prove the config merge [full-trust]
**Do:** get a merged `.config`. The config stage runs before compilation, so `DRY_RUN=0 scripts/30-build-kernel.sh` writes `out/KERNEL_OBJ/.config` even if the compile fails later. If the build leaves no `out/` behind, use an interactive container: `docker run --rm -it -v <kernel>:/buildd/sources quay.io/droidian/build-essential:trixie-amd64 bash`. Inside it, install `linux-packaging-snippets`, regenerate `debian/control`, install the Build-Depends (enable the arm64 foreign architecture first), then run `debian/rules out/KERNEL_OBJ/.config`. Record the exact commands that worked in the PR.
Then run this from the kernel repo root, with `BUNDLE` set to the starter bundle folder:
```bash
python3 "$BUNDLE/scripts/tools/check-fragments.py" --config out/KERNEL_OBJ/.config \
  --fragment droidian/common_fragments/halium.config \
  --fragment droidian/common_fragments/droidian.config \
  --fragment droidian/mt6886.config \
  --fragment droidian/pacman.config \
  --fragment droidian/container.config
```
For each option that didn't land, find the unmet dependency (`make menuconfig` search or the `Kconfig` source) and fix it in `pacman.config` with a one-line reason comment. The common fragments target 5.10. Note any 5.10-only options that 5.15 renamed.
**Done when:** the script exits 0, or every remaining miss is explained in the PR.

### K3: Diff against stock
**Do:** run the same script with `--stock ../../workshop/stock/device/stock.config --stock-report stock-missing.txt`. Sort the misses into three groups:
- (a) harmless: debug or tracing options
- (b) drivers the phone needs: display, UFS, PMIC, USB, touch, audio
- (c) GKI or ABI tooling we disabled on purpose

Restore group (b) in `pacman.config`.
**Done when:** the PR has all three lists and group (b) is restored.

### K4: vendor_boot modules
**Do:** follow `docs/MODULES.md`. Build `droidian/modules.load` from `stock/vendor_ramdisk.modules.load.txt`, keeping only names that exist in this build's `kernel-modules/lib/modules/*/`. List the missing names separately. If the UFS chain is missing or uncertain, propose building it in (`=y`) in `pacman.config`, and check in `Kconfig` that each option is tristate.
**Done when:** `modules.load` holds bare file names with no comments, and the PR lists any missing modules.

### K5: First full build. STOP at Gate 1.
**Do:** `DRY_RUN=0 scripts/30-build-kernel.sh`. Fix build errors in the kernel tree. Common ones on self-built GKI trees: `-Werror`, missing generated headers, and module signing (already handled in `pacman.config`). Don't silence errors with `override_dh_*` without a note in the PR.
**Done when:** `boot.img`, `init_boot.img`, `vendor_boot.img` and `vbmeta.img` exist in `../../workshop/images/`. Run `unpack_bootimg` on each in the container and paste the headers in the PR.
**STOP.** The owner flashes and tests Gate 1.

### D1: Debug a failed boot [full-trust]
**Input:** the owner's description of what the phone did, any `dmesg` from the host, telnet output, and `/sys/fs/pstore/*` if Android boots again afterward.
**Do:** form one hypothesis, make the smallest change that tests it, and explain what the owner should observe if it's right. One variable per flash. The usual suspects, in order:
1. bad cmdline or `console=`
2. initramfs can't find userdata (add `datapart=/dev/disk/by-partlabel/userdata`, or build UFS in)
3. DTB mismatch (diff the decompiled built `mt6886.dtb` against `stock/unpacked/vendor_boot/dtb.dts`)
4. a missing early module
5. bootloader rejects the `Image.lz4` format (try `Image.gz`)

### A1: Adaptation package basics
**After:** Gate 1 passes and `35-adaptation-rootfs.sh init` has run.
**Do:** in `adaptation/nothing/pacman/packages/adaptation-nothing-pacman/`:
- Set `debian/control` Depends to the API 33 phone variant. The template does this. Confirm it says `adaptation-hybris-api33-phone`, or `-phone-dual-sim` if the SIM is dual.
- Make the kernel packages a dependency, or confirm `add-kernel` lists them in `community_devices.yml`.
- Add a `sparse/usr/lib/modules-load.d/pacman.conf` listing the vendor_dlkm modules (order from `stock/device/vendor_dlkm.modules.load`) that this build provides.
**Done when:** `35-adaptation-rootfs.sh package` and `index` succeed. **STOP** for Gate 2.

### K6 / A2: Hardware bring-up (phase 3) [full-trust]
Take one subsystem per PR, in this order: display/GPU (Mali version lock, see `docs/MODULES.md`) → touch → Wi-Fi/BT (`connectivity` out-of-tree modules) → audio → modem/calls (ofono-binder) → sensors → camera.

To build out-of-tree modules: add a `debian/rules` override that runs `make M=<module dir>` against `out/KERNEL_OBJ` after `out/modules-stamp`, installing into the linux-image package's `/lib/modules/<ver>/extra/`. Read the snippet first to hook in at the right target.

Record each subsystem's state in `docs/DEVICE_NOTES.md`.

---

## Output format for every task

End each task with:

```
TASK: <id>
BRANCH / PR: <link>
CHANGED: <files>
EVIDENCE: <where each value came from>
RAN: <commands, dry-run output pasted or linked>
RISK: <what could brick or break, or "none: build-only">
NEXT: <the next task, or STOP + what the owner should test>
```

## opencode notes

Free models drift on long kernel tasks. Give them one task ID at a time, and paste only the files the task names. Hand K2, D1 and K6 to Claude Code or a Go-tier model.

## Claude Code notes

Open the kernel repo as the working directory and add this bundle with `--add-dir`. Use plan mode for D1 and K6, so you get the hypothesis and test plan before any edit.

## agy (secondary)

The same tasks and rules apply. Run it read-only for review: point it at a finished PR diff and ask for a second opinion on K2/K3 config choices. Don't give it build or push work on this repo.
