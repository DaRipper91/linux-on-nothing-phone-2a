#!/usr/bin/env python3
"""Self-test for extract.py against a hand-built sparse image holding an LVM PV."""
import os
import struct
import subprocess
import sys
import tempfile

HERE = os.path.dirname(os.path.abspath(__file__))
TOOL = os.path.join(HERE, "extract.py")
META = """vg {
id = "x"
extent_size = 8        # 4 KiB
physical_volumes { pv0 { pe_start = 32 } }
logical_volumes {
rootfs {
status = ["READ", "WRITE"]
segment_count = 2
segment1 { start_extent = 0 extent_count = 1 type = "striped" stripe_count = 1 stripes = ["pv0", 2] }
segment2 { start_extent = 1 extent_count = 1 type = "striped" stripe_count = 1 stripes = ["pv0", 0] }
}
}
}
"""


def build():
    pv = bytearray(32 * 512 + 3 * 4096)
    label = bytearray(512)
    label[:8] = b"LABELONE"
    struct.pack_into("<I", label, 20, 32)
    label[24:32] = b"LVM2 001"
    pos = 32 + 32 + 8
    for off, size in [(16384, 0), (0, 0), (4096, 12288), (0, 0)]:
        struct.pack_into("<QQ", label, pos, off, size)
        pos += 16
    pv[512:1024] = label
    text = META.encode() + b"\0"
    struct.pack_into("<QQ", pv, 4096 + 40, 512, len(text))
    pv[4096 + 512:4096 + 512 + len(text)] = text
    pv[16384:16384 + 4096] = b"B" * 4096          # physical extent 0
    pv[16384 + 8192:16384 + 12288] = b"A" * 4096  # physical extent 2
    return bytes(pv)


def sparse(raw):
    """One raw, one don't-care and one fill chunk, 4 KiB blocks."""
    head = struct.pack("<IHHHHIIII", 0xED26FF3A, 1, 0, 28, 12, 4096, 7, 3, 0)
    raw1 = struct.pack("<HHII", 0xCAC1, 0, 4, 12 + 16384) + raw[:16384]
    mid = raw[16384:]
    raw2 = struct.pack("<HHII", 0xCAC1, 0, 3, 12 + len(mid)) + mid
    return head + raw1 + raw2 + struct.pack("<HHII", 0xCAC3, 0, 0, 12)


with tempfile.TemporaryDirectory() as tmp:
    raw_path, out = os.path.join(tmp, "raw"), os.path.join(tmp, "lv")
    raw = build()
    run = lambda *a, **k: subprocess.run([sys.executable, "-I", TOOL, *a], check=True,
                                         capture_output=True, **k)
    run("unsparse", raw_path, input=sparse(raw))
    with open(raw_path, "rb") as f:
        assert f.read() == raw, "unsparse output differs"
    assert run("list", raw_path).stdout == b"rootfs 8192\n"
    run("extract", raw_path, "rootfs", out)
    with open(out, "rb") as f:
        assert f.read() == b"A" * 4096 + b"B" * 4096, "segments assembled wrongly"
    # an existing file is never overwritten
    assert subprocess.run([sys.executable, "-I", TOOL, "extract", raw_path, "rootfs", out],
                          capture_output=True).returncode != 0
print("all checks passed")
