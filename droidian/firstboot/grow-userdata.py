#!/usr/bin/env python3
"""Grow the mounted ext4 userdata to fill its partition. Droidian has no resize2fs."""
import fcntl
import os
import struct

EXT4_IOC_RESIZE_FS = 0x40086610
MOUNT = "/userdata"


def blocks_on(device_sectors, block_size):
    # /sys reports sizes in 512-byte sectors whatever the disk uses.
    return device_sectors * 512 // block_size


if __name__ == "__main__":
    dev = os.stat(MOUNT).st_dev
    with open(f"/sys/dev/block/{os.major(dev)}:{os.minor(dev)}/size") as f:
        blocks = blocks_on(int(f.read()), os.statvfs(MOUNT).f_bsize)
    fd = os.open(MOUNT, os.O_RDONLY)
    fcntl.ioctl(fd, EXT4_IOC_RESIZE_FS, struct.pack("Q", blocks))
    os.close(fd)
    print(f"userdata now has {blocks} blocks")
