# Prebuilt drivers (Droidian, kernel 5.15.104-nothing-pacman)

Built from Nothing's published out-of-tree module sources (see `MODULES_UPSTREAM` and
`MODULES_BRANCH` in [`../config/pacman.env`](../../droidian/config/pacman.env)), debug symbols stripped.
They only load into the kernel built by this kit. Check with `uname -r`.

| Folder | Modules | Rebuild with | State |
|---|---|---|---|
| `mali/` | GPU (`/dev/mali0`) | `scripts/32-build-mali.sh` | Proven: the home screen needs it |
| `wifi-bt/` | Wi-Fi and Bluetooth | `scripts/33-build-connsys.sh` | Wi-Fi connects; Bluetooth adapter appears. Bluetooth pairing/connection and Droidian Wi-Fi after restart untested |

The `mali_kbase` binary here includes [`../patches/mali-pid-namespace.patch`](../patches/mali-pid-namespace.patch),
which sandboxed apps need. It was rebuilt on 2026-12-14 with local paths rewritten and has the
same source version and kernel symbol checksums as the module it replaces; this exact file has
not been loaded on a phone.

Wi-Fi only works with the Bluetooth driver also loaded. Load them with
[`../device/wifi-up.sh`](../wifi-up.sh); `pacman-wifi.service` loads them at boot.
