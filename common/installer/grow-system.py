#!/usr/bin/env python3
"""Run on the phone as root: make the system image bigger, while it is in use.

    sudo python3 grow-system.py          as big as safely possible
    sudo python3 grow-system.py 64       64 GB

The system is the file /userdata/rootfs.img, mounted through a loop device. It only grows.
The largest size leaves some of the storage free, so that the file can always be filled.
"""
import fcntl
import os
import struct
import sys

GIB = 1 << 30
LOOP_SET_CAPACITY = 0x4C07
EXT4_IOC_RESIZE_FS = 0x40086610
KEEP_FREE = 8 * GIB          # for Android's data, on the same partition


def target_size(current, allocated, free, wanted=None):
    """The size to grow to, or None when there is nothing to do."""
    largest = (allocated + free - KEEP_FREE) // GIB * GIB
    size = largest if wanted is None else min(wanted * GIB, largest)
    return size if size > current else None


def system_image():
    """(loop device, image path) of the running system."""
    dev = os.stat("/").st_dev
    loop = os.path.basename(os.path.realpath(f"/sys/dev/block/{os.major(dev)}:{os.minor(dev)}"))
    if not loop.startswith("loop"):
        sys.exit("the system is not an image file here; nothing to grow")
    with open(f"/sys/block/{loop}/loop/backing_file") as f:
        path = f.read().strip()
    if not os.path.isfile(path):
        sys.exit(f"cannot find the system image {path}")
    return f"/dev/{loop}", path


def main():
    wanted = int(sys.argv[1]) if len(sys.argv) > 1 else None
    loop, path = system_image()
    info = os.stat(path)
    space = os.statvfs(path)
    size = target_size(info.st_size, info.st_blocks * 512, space.f_bavail * space.f_frsize, wanted)
    if size is None:
        print(f"the system is already {info.st_size // GIB} GB; nothing to do")
        return
    print(f"growing the system from {info.st_size // GIB} GB to {size // GIB} GB")
    os.sync()
    os.truncate(path, size)
    device = os.open(loop, os.O_RDONLY)
    fcntl.ioctl(device, LOOP_SET_CAPACITY)
    os.close(device)
    root = os.open("/", os.O_RDONLY)
    fcntl.ioctl(root, EXT4_IOC_RESIZE_FS, struct.pack("Q", size // os.statvfs("/").f_bsize))
    os.close(root)
    os.sync()
    after = os.statvfs("/")
    print(f"done: {after.f_blocks * after.f_frsize // GIB} GB, {after.f_bavail * after.f_frsize // GIB} GB free")


if __name__ == "__main__":
    main()
