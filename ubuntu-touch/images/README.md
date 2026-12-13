# Ubuntu Touch kernel images (2026-12-13)

**Do not flash these as they are. This is only the kernel part of Ubuntu Touch, and it has never booted.**

| File | What it is |
|---|---|
| `boot.img.xz` | Kernel 5.15.104-nothing-pacman with AppArmor |
| `vendor_boot.img.xz` | Early modules and device tree from the same build |
| `vbmeta.img.xz` | Verification off |
| `kernel.config` | The full configuration used |

`init_boot` is left out on purpose: this build's copy holds Droidian's startup image, and Ubuntu Touch needs its own.

The `module_layout` fingerprint matches the Droidian kernel, so the drivers in `../../droidian/drivers/` are expected to load. Not tested.

Source: Nothing's kernel tree plus [`../../droidian/kernel/patches`](../../droidian/kernel/patches) and [`../kernel/ubuntu-touch.config`](../kernel/ubuntu-touch.config). Check the files with `sha256sum -c SHA256SUMS`.
