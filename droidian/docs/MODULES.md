# Kernel modules on the 2a

This is the hard part of the port. Read it before task K4.

## Why stock modules won't load

The 2a runs a GKI kernel. Most drivers are `.ko` files that load from three places:

| Where | What | When |
|---|---|---|
| `vendor_boot` ramdisk | storage (UFS), clocks, PMIC, pinctrl | first stage, before userdata mounts |
| `vendor_dlkm` | display, touch, audio, sensors, camera | Android init (inside the Halium container) |
| `vendor_dlkm` (out-of-tree) | Wi-Fi/BT/GPS (`connectivity`), Mali GPU | Android init |

Halium needs kernel options that GKI turns off (VT, SYSVIPC, user and IPC namespaces, and more). Change the config and the exported symbol CRCs change. After that, the stock `.ko` files refuse to load. So this port builds **every module from source** and ships them itself.

## Where each set comes from

- **In-tree MTK drivers** live in Nothing's kernel repo under `drivers/misc/mediatek` and similar paths. The `gki_defconfig` + `mt6886.config` merge builds them with the kernel. The snippet installs them to `out/KERNEL_OBJ/kernel-modules/lib/modules/<ver>/`.
- **Out-of-tree modules** come from `android_kernel_modules_nothing_mt6886`: `connectivity` (Wi-Fi, BT, GPS, FM), `gpu` (Mali), `fpsgo_cus`, `met_drv_*`, `udc`, `hbt_driver_cus`, `msync2_frd_cus`. The Droidian snippet does not build these. The kit now includes `scripts/32-build-mali.sh` and `scripts/33-build-connsys.sh`. Mali modules and connectivity modules have run on the test phone, while the present connectivity build script remains unverified end to end. See [driver notes](../../common/drivers/README.md).

## modules.load (vendor_boot)

`../common/kernel/droidian/modules.load` lists bare file names, one per line, in load order:

```
clk-mt6886.ko
ufs-mediatek-mod.ko
```

(The names above only show the format. The current file is populated, including the four display-chain modules missing from the first build. Its rebuilt `vendor_boot` has not yet been flashed; the working test image was amended manually.)

Rules the Droidian snippet imposes:
- **No comments, no blank-line tricks.** The snippet turns each line into a `find -name` argument, so a `#` line breaks the build.
- An empty file is fine. It builds a vendor_boot with no modules.
- Every name must exist in this build's module output, or it is silently skipped.

How to fill it in:
1. Run `scripts/20-inspect-stock.sh`. It writes `$STOCK_DIR/vendor_ramdisk.modules.load.txt` from the stock vendor_boot.
2. Build once (`scripts/30-build-kernel.sh`).
3. Keep each stock name that exists in `out/KERNEL_OBJ/kernel-modules/lib/modules/*/`. Record the missing ones in `docs/DEVICE_NOTES.md`.

## The faster first boot: build storage in

If the initramfs can't find userdata, building the storage chain in (`=y`) in `pacman.config` is often quicker than fixing module order. Start with UFS and the clock, PHY and regulator drivers it depends on. Each option has to be tristate to accept `=y`. Check `Kconfig` before you count on it.

## vendor_dlkm modules (phase 3)

Android services inside the Halium container expect their modules to be loaded already. Droidian ports usually load them from the Linux side: install them to `/lib/modules/<ver>/` (the linux-image package already does this for in-tree modules) and list them in a `modules-load.d` file in the adaptation package. Use `$STOCK_DIR/device/vendor_dlkm.modules.load` for the order.

## Mali GPU: version lock

libhybris draws through the stock Mali userspace driver (`/vendor/lib64/egl/libGLES_mali.so`). The kernel driver from the modules repo must report the same driver release as that blob. Build both from the same `mt6886/Pacman/t` tag as your stock firmware. Read the version in `dmesg | grep -i mali` on stock first.
