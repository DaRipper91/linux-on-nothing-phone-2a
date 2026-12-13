#!/usr/bin/env python3
"""Move the Halium initramfs out of an oversized init_boot.img into vendor_boot.img.

The 2a's init_boot partition is 8 MiB and Droidian's initramfs is far larger.
The bootloader concatenates the vendor ramdisk (vendor_boot) and the generic
ramdisk (init_boot) in that order, so appending the initramfs to the vendor
ramdisk here gives the kernel the same bytes. init_boot keeps an empty archive.
The build also puts a copy of the initramfs in boot.img; the stock boot.img has
no ramdisk, so that copy is removed.

Usage: fit-init-boot.py IMAGES_DIR INIT_BOOT_LIMIT VENDOR_BOOT_LIMIT
"""
import os
import struct
import sys

PAGE = 4096


def pad(data, page=PAGE):
    return data + b"\0" * (-len(data) % page)


def u32(data, offset):
    return struct.unpack_from("<I", data, offset)[0]


def empty_ramdisk():
    """An lz4 legacy stream holding a cpio archive with no files."""
    name = b"TRAILER!!!\0"
    fields = [0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, len(name), 0]
    cpio = b"070701" + b"".join(b"%08X" % f for f in fields) + name
    cpio = pad(cpio, 512)
    # One LZ4 block, literals only: token 0xF0, then the length above 15.
    extra = len(cpio) - 15
    block = b"\xf0" + b"\xff" * (extra // 255) + bytes([extra % 255]) + cpio
    return b"\x02\x21\x4c\x18" + struct.pack("<I", len(block)) + block


def strip_boot_ramdisk(path, initramfs):
    """Drop boot.img's ramdisk, but only if it is the copy of the initramfs."""
    boot = open(path, "rb").read()
    if boot[:8] != b"ANDROID!" or u32(boot, 40) != 4:
        sys.exit("boot.img is not a header v4 image")
    kernel_size, ramdisk_size = u32(boot, 8), u32(boot, 12)
    if not ramdisk_size:
        return
    start = PAGE + len(pad(b"\0" * kernel_size))
    if boot[start:start + ramdisk_size] != initramfs:
        sys.exit("boot.img has a ramdisk that differs from init_boot's; not touching it")
    header = bytearray(boot[:PAGE])
    struct.pack_into("<I", header, 12, 0)
    struct.pack_into("<I", header, 1580, 0)
    with open(path + ".tmp", "wb") as out:
        out.write(bytes(header) + boot[PAGE:start])
    os.replace(path + ".tmp", path)
    print(f"removed the duplicate initramfs from boot.img ({start} bytes now)")


def main(images, init_limit, vendor_limit):
    init_path = os.path.join(images, "init_boot.img")
    vendor_path = os.path.join(images, "vendor_boot.img")
    init = open(init_path, "rb").read()
    if len(init) <= init_limit:
        print(f"init_boot.img is {len(init)} bytes, fits in {init_limit}; nothing to do")
        return
    vendor = open(vendor_path, "rb").read()

    if init[:8] != b"ANDROID!" or u32(init, 40) != 4 or u32(init, 8) != 0:
        sys.exit("init_boot.img is not a header v4 image with only a ramdisk")
    if vendor[:8] != b"VNDRBOOT" or u32(vendor, 8) != 4:
        sys.exit("vendor_boot.img is not a header v4 image")
    page, rd_size = u32(vendor, 12), u32(vendor, 24)
    header_size, dtb_size = u32(vendor, 2096), u32(vendor, 2100)
    table_size, entries = u32(vendor, 2112), u32(vendor, 2116)
    entry_size, bootconfig_size = u32(vendor, 2120), u32(vendor, 2124)
    if entries != 1 or table_size != entry_size:
        sys.exit(f"expected one vendor ramdisk, found {entries}")

    def take(offset, size):
        return vendor[offset:offset + size], offset + len(pad(b"\0" * size, page))

    header_end = len(pad(b"\0" * header_size, page))
    vendor_rd, offset = take(header_end, rd_size)
    dtb, offset = take(offset, dtb_size)
    table, offset = take(offset, table_size)
    bootconfig, _ = take(offset, bootconfig_size)

    generic_rd = init[PAGE:PAGE + u32(init, 12)]
    magic = b"\x02\x21\x4c\x18"
    if vendor_rd[:4] != magic or generic_rd[:4] != magic:
        sys.exit("both ramdisks must be lz4 legacy to be joined")
    joined = vendor_rd + generic_rd

    header = bytearray(vendor[:header_end])
    struct.pack_into("<I", header, 24, len(joined))
    table = bytearray(table)
    struct.pack_into("<I", table, 0, len(joined))
    new_vendor = b"".join(
        [bytes(header), pad(joined, page), pad(dtb, page), pad(bytes(table), page), pad(bootconfig, page)])

    stub = empty_ramdisk()
    init_header = bytearray(init[:PAGE])
    struct.pack_into("<I", init_header, 12, len(stub))
    struct.pack_into("<I", init_header, 1580, 0)  # no GKI boot signature
    new_init = bytes(init_header) + pad(stub)

    if len(new_vendor) > vendor_limit:
        sys.exit(f"vendor_boot.img would be {len(new_vendor)} bytes, over {vendor_limit}")
    for path, data in ((vendor_path, new_vendor), (init_path, new_init)):
        with open(path + ".tmp", "wb") as out:
            out.write(data)
    for path in (vendor_path, init_path):
        os.replace(path + ".tmp", path)
    boot_path = os.path.join(images, "boot.img")
    if os.path.exists(boot_path):
        strip_boot_ramdisk(boot_path, generic_rd)
    print(f"initramfs moved to vendor_boot.img ({len(new_vendor)} bytes); "
          f"init_boot.img is now a {len(new_init)} byte stub")


if __name__ == "__main__":
    if len(sys.argv) != 4:
        sys.exit(__doc__)
    main(sys.argv[1], int(sys.argv[2]), int(sys.argv[3]))
