# Device notes: Nothing Phone (2a), pacman

The port's running record. Agents update this file in their PRs.

## Identity (from 00-preflight.sh)

| Field | Value |
|---|---|
| Stock build underneath | |
| Android release / vendor API | 14 / 34 |
| ro.product.vendor.manufacturer | |
| ro.product.vendor.model | |
| ro.product.vendor.device | |
| fastboot `product` | |
| Single or dual SIM | |
| Stock Mali driver version (`dmesg \| grep -i mali` on stock) | |

## Boot parameters (from 20-inspect-stock.sh, task K1)

| Field | Stock | kernel-info.mk |
|---|---|---|
| boot header version | | 4 |
| page size | | 4096 |
| base | | 0x3fff8000 |
| kernel offset | | 0x00008000 |
| ramdisk offset | | 0x26f08000 |
| tags / dtb offset | | 0x07c88000 |
| cmdline | | |
| OS version / patch level | | |

## Gates

| Gate | Date | Result | Notes / log file |
|---|---|---|---|
| 1: kernel boots, telnet over USB | | | |
| 2: Droidian boots, ssh works | | | |
| 3: Phosh on screen, touch works | | | |

## Hardware checklist

| Subsystem | State | Notes |
|---|---|---|
| Display / GPU (hybris) | ⬜ | |
| Touch | ⬜ | |
| Brightness / backlight | ⬜ | |
| Battery / charging | ⬜ | |
| Wi-Fi | ⬜ | |
| Bluetooth | ⬜ | |
| Audio (speaker / mic / earpiece) | ⬜ | |
| Modem: data | ⬜ | |
| Modem: calls / SMS | ⬜ | |
| GPS | ⬜ | |
| Sensors (accel, prox, light) | ⬜ | |
| Vibration | ⬜ | |
| Flashlight | ⬜ | |
| Camera (back / front) | ⬜ | |
| Fingerprint | ⬜ | |
| Glyph lights | ⬜ | |
| Suspend / resume | ⬜ | |
| Fedora distrobox | ⬜ | |

States: ⬜ untested · 🟥 broken · 🟨 partial · 🟩 works

## Missing modules (task K4)

## Decisions log

| Date | Decision | Why |
|---|---|---|
