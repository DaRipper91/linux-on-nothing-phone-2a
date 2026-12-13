# File guide

"Goes to" is where the file ends up after the scripts run. Files marked "stays here" run from the bundle folder.

| File | Goes to | Purpose | Placeholders / edit before use |
|---|---|---|---|
| `README.md` | stays here | What runs where, the phases, and the facts the kit relies on | none |
| `SETUP_GUIDE.md` | stays here | Step-by-step guide with the three gates and how to get back to Android | none |
| `AGENT_BRIEF.md` | give to opencode / Claude Code | Rules plus tasks K1–K6, D1, A1–A2, with acceptance criteria and STOP gates | none |
| `FILE_GUIDE.md` | stays here | This table | none |
| `config/pacman.env` | stays here (every script sources it) | Paths, repo URLs, branches, container images, API level, Fedora image, DRY_RUN default | `KERNEL_FORK`, `STOCK_FIRMWARE_BUILD`, `STOCK_FIRMWARE_DIR`, `FLASH_SLOT`, `RECOVERY_SLOT`. Optional: `WORK_ROOT`, `FEDORA_IMAGE` |
| `scripts/lib.sh` | stays here | Shared helpers: `run` (dry-run aware), `confirm`, `need`, `placeholder_check` | none |
| `scripts/00-preflight.sh` | stays here | Read-only checks of host tools, disk, docker, and phone state (Android version, vendor API, unlock, root) | none |
| `scripts/05-backup-partitions.sh` | stays here → backups in `$BACKUP_DIR` | Raw `dd` backup of every partition except userdata (super optional), with sha256 verification. Protects IMEI and calibration | `INCLUDE_SUPER=1` to add super |
| `scripts/10-prepare-kernel.sh` | stays here → writes `$KERNEL_DIR` | Clones the Nothing kernel and modules repos, creates the `droidian` branch, installs packaging and fragments, sets `KERNEL_BASE_VERSION`, adds the `fork` remote | needs `KERNEL_FORK` for the remote |
| `scripts/20-inspect-stock.sh` | stays here → writes `$STOCK_DIR` | Pulls `/proc/config.gz`, cmdline and module lists from the phone; unpacks stock boot/init_boot/vendor_boot in the container; writes `REPORT.md` | needs `STOCK_FIRMWARE_DIR` |
| `scripts/30-build-kernel.sh` | stays here → `$PACKAGES_DIR`, `$WORK_ROOT/images` | Runs `releng-build-package` in the Droidian container and collects the boot images and merged `.config` | none |
| `scripts/35-adaptation-rootfs.sh` | stays here → `$WORK_ROOT/adaptation` | `init` / `package` / `add-kernel` / `index` / `rootfs`: Droidian's adaptation and image flow, adjusted for trixie and a CachyOS host | none |
| `scripts/45-flash-stock.sh` | stays here | Downgrades slot a to stock firmware: `os`, `firmware`, `undo <backup>`. Never writes `preloader` or `lk`. **Writes to the phone** | none. You run it, never an agent |
| `scripts/40-flash.sh` | stays here | Flashes Droidian; with `45`, the only scripts that write to the phone. `kernel`, `rootfs <img>`, `restore <backup>`, `restore-recovery <backup>`. Keeps the recovery slot intact. Checks the product is Pacman, asks for YES | none. You run it, never an agent |
| `scripts/50-fedora-distrobox.sh` | copy to the phone (`~`) | Installs podman and distrobox, creates the Fedora box, upgrades it, exports apps | `EXPORT_APPS`, `EXTRA_PACKAGES`, `FEDORA_IMAGE` (env vars) |
| `scripts/tools/check-fragments.py` | stays here | Checks that each requested kernel option survived the merge; diffs against stock config | none |
| `scripts/tools/fit-init-boot.py` | Moves the initramfs from the oversized `init_boot.img` into `vendor_boot.img` and drops the duplicate in `boot.img`; run by `30-build-kernel.sh`. |
| `kernel/debian/kernel-info.mk` | `$KERNEL_DIR/debian/` | Droidian kernel packaging settings: GKI header v4, init_boot, vendor_boot, DTB, toolchain, flash info | values tagged `[VERIFY]` (task K1) |
| `kernel/debian/rules` | `$KERNEL_DIR/debian/` | Standard Droidian rules (includes `kernel-snippet.mk`) | none |
| `kernel/debian/source/format` | `$KERNEL_DIR/debian/source/` | `3.0 (native)` | none |
| `kernel/droidian/pacman.config` | `$KERNEL_DIR/droidian/` | Device fragment: module signing and KMI trimming off, Halium needs, RNDIS and debug, container options | early-boot `=y` drivers (task K4) |
| `kernel/droidian/modules.load` | `$KERNEL_DIR/droidian/` | vendor_boot module list. **Ships empty.** No comments allowed | fill in during task K4 |
| `docs/MODULES.md` | stays here | Why stock modules won't load, where each module set comes from, modules.load rules, Mali version lock | none |
| `docs/DEVICE_NOTES.md` | stays here, or commit it to your port repo | Running record: identity, boot params, gates, hardware checklist, decisions | fill in as you go |

Files created at run time, not shipped: `droidian/mt6886.config` (copied from Nothing's `mgk_64_k515_defconfig`), `droidian/container.config` and `droidian/common_fragments/{halium,droidian}.config` (from Droidian's common_fragments), and everything under `~/droidian-pacman/`.
