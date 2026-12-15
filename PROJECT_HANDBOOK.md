# Project handbook: Linux on the Nothing Phone (2a)

What all of this is for, where it stands, and what happens next. Status as of 2026-12-14.

For installing and troubleshooting Droidian, use the
[Droidian handbook](droidian/docs/HANDBOOK.md). For working rules, [AGENTS.md](AGENTS.md).

## 1. The goal

> Each distro works, installs and boots by itself, with little or no help from another
> Linux system.

**And it is released for other people.** Once a distro is built (on the Asahi laptop or
`da-nvme`) and tested, it is posted as a **beta** pre-release, no longer "experimental",
that can be flashed onto a phone running **stock Nothing OS** and used as a beta daily
driver. A friendlier flashing tool for the public may follow, after the distros are built,
tested and proven.

Someone who wants only Sailfish should be able to put Sailfish on a phone and use it,
without first installing Droidian or Ubuntu Touch. The same for every distro here.

**Sharing is not the problem.** All distros run one kernel on the same hardware, and that
work should be done once. The problem is a distro that needs *another distro installed*.

## 2. What "by itself" means

This is a working definition. A distro is **standalone** when all of these are true:

1. It installs onto a phone with an empty data partition, using one installer run from a
   computer.
2. It stays selected across restarts.
3. You can reach it over USB.
4. Display, touch and Wi-Fi work.
5. It reads nothing from another distro's install.
6. The steps in the repository reproduce it, with no hand fixes.

Sound, camera, mobile network, Bluetooth, GPS and sensors are **hardware support**. They
are tracked separately and do not decide whether a distro is standalone.

A computer with `fastboot` is still needed to install. That is expected.

## 3. How the pieces fit

| Layer | What it is | Where it comes from |
|---|---|---|
| Vendor | Android 13 vendor partitions | Stock Nothing OS 2.6 |
| Kernel and drivers | `5.15.104-nothing-pacman`, GPU, Wi-Fi, Bluetooth | `common/` |
| Android layer | `android-rootfs.img`, used by the four libhybris distros | Upstream download (no fetch step yet) |
| Distro | One system image on the data partition | That distro's folder |

Arch is different: it does not use the Android layer for its display.

## 4. Where each distro stands

| | Droidian | Ubuntu Touch | Sailfish | FuriOS | Arch |
|---|---|---|---|---|---|
| Installs by itself | 🟨 hand copy | 🟥 | 🟥 | 🟥 | 🟥 |
| Stays selected | 🟩 | 🟨 only if Droidian's image is moved away | 🟩 | 🟥 one boot | 🟥 one boot |
| USB access | 🟩 | 🟩 | 🟩 | 🟩 | 🟩 |
| Display, touch, Wi-Fi | 🟩 | 🟨 after hand fixes | 🟩 | 🟩 | 🟥 test pattern only |
| Needs no other distro | 🟩 | 🟥 | 🟥 | 🟥 | 🟥 |
| Reproducible from the repo | 🟥 | 🟥 | 🟥 | 🟥 | 🟥 |

**What each one borrows**

- **Ubuntu Touch:** Droidian's boot partitions. Its own boot images loop.
- **Sailfish:** Droidian's boot partitions and parked image; Ubuntu Touch's Android overlay
  and fallback; modules from the running system.
- **FuriOS:** Droidian's boot partitions and parked image; Ubuntu Touch to run the script
  and to fall back to; modules from the running system.
- **Arch:** Droidian's boot partitions; Ubuntu Touch to build in; modules from the running
  system.

Hardware support per distro is in each README and in [REPORT.md](REPORT.md).

Per-distro detail, desktops, bugs, remaining steps and time estimates are in
[DEVICE_DISTRO_MAP.md](DEVICE_DISTRO_MAP.md).

## 5. The plan

| Step | Work | State |
|---|---|---|
| 1 | Move the shared files into `common/` | Done |
| 2 | One installer, run from a computer. Standalone boot by default; the fallback timers become an opt-in test mode. A fetch step for the Android layer | Next |
| 3 | Sailfish standalone | |
| 4 | FuriOS standalone | |
| 5 | Ubuntu Touch standalone on the shared kernel. Its own boot loop and AppArmor come after | |
| 6 | Arch standalone, with a plain Linux initramfs | Paused |
| 7 | Beta pre-releases, one distro at a time, as each passes section 7 | |

The installer's requirements are in [`common/README.md`](common/README.md).

A step is finished when the distro was installed by the steps in the repository onto a phone
holding nothing from the others, and meets section 2.

## 6. Decisions

Confirmed by the owner on 2026-12-14:

- Section 2 is what standalone means.
- Installing may require a Linux computer.
- One distro on the phone at a time. Keeping several is for testing only.

## 7. Releasing a beta

A distro is released as beta when it is standalone (section 2) and also:

1. Installs on a phone coming from stock Nothing OS, with an unlocked bootloader. Unlocking
   erases the phone.
2. Was built from the repository and then tested from a clean start.
3. Has a documented way back to stock.
4. States plainly what does not work.
5. Has working **Wi-Fi and sound**. Calls and mobile data are not required; the test phone
   has no SIM card, so they cannot be tested.

The installer is a text-menu program on the computer that lists each distro it can install.

**Still to settle**

- **Stock versions.** Phones in the wild run newer Nothing OS than the 2.6 base used here.
  The installer has to bring them to that base. On the test phone, Android 2.6 itself did
  not finish booting after the downgrade, and the firmware partitions were left on the
  newer version.

## 8. How we got here

Droidian came first. Each later distro was built on the phone as it was at the time, so it
took what it needed from the systems already there. That got five systems booting quickly
and left four of them unable to stand alone. A review on 2026-12-14 named the drift, and the
plan above is the way back.
