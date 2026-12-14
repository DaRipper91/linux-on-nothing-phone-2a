#!/usr/bin/env python3
"""Unpack the system from a FuriOS userdata.img without touching any partition.

userdata.img is an Android sparse image holding an LVM physical volume.

  unsparse OUT            sparse image on stdin -> raw file OUT (with holes)
  list RAW                show the logical volumes inside RAW
  extract RAW LV OUT      copy logical volume LV out of RAW into file OUT

Only regular files are written; block and character devices are refused.
"""
import os
import re
import stat
import struct
import sys

SECTOR = 512
CHUNK_RAW, CHUNK_FILL, CHUNK_SKIP, CHUNK_CRC = 0xCAC1, 0xCAC2, 0xCAC3, 0xCAC4
BUF = 4 * 1024 * 1024


def open_out(path):
    if os.path.exists(path) and not stat.S_ISREG(os.stat(path).st_mode):
        sys.exit(f"refusing to write to non-regular file: {path}")
    return open(path, "xb")


def read_exact(src, n):
    data = src.read(n)
    if len(data) != n:
        sys.exit("input ended early")
    return data


def copy(src, dst, n):
    while n:
        data = read_exact(src, min(n, BUF))
        if data.count(0) == len(data):
            dst.seek(len(data), 1)
        else:
            dst.write(data)
        n -= len(data)


def unsparse(src, out):
    magic, major, _, hdr_sz, chunk_sz, blk, total, chunks, _ = struct.unpack(
        "<IHHHHIIII", read_exact(src, 28))
    if magic != 0xED26FF3A or major != 1:
        sys.exit("not an Android sparse image")
    read_exact(src, hdr_sz - 28)
    with open_out(out) as dst:
        for _ in range(chunks):
            kind, _, blocks, size = struct.unpack("<HHII", read_exact(src, 12))
            read_exact(src, chunk_sz - 12)
            length = blocks * blk
            if kind == CHUNK_RAW:
                copy(src, dst, length)
            elif kind == CHUNK_FILL:
                fill = read_exact(src, 4)
                if fill == b"\0\0\0\0":
                    dst.seek(length, 1)
                else:
                    block = fill * (blk // 4)
                    for _ in range(blocks):
                        dst.write(block)
            elif kind == CHUNK_SKIP:
                dst.seek(length, 1)
            elif kind == CHUNK_CRC:
                read_exact(src, size - chunk_sz)
            else:
                sys.exit(f"unknown chunk type {kind:#x}")
        dst.truncate(total * blk)


def metadata_text(raw):
    """Return the current LVM2 metadata text of the physical volume."""
    raw.seek(SECTOR)
    label = raw.read(SECTOR)
    if label[:8] != b"LABELONE" or label[24:32] != b"LVM2 001":
        sys.exit("no LVM2 label")
    pos = struct.unpack_from("<I", label, 20)[0] + 32 + 8  # uuid, device size
    areas, lists = [], 0
    while lists < 2:  # data areas, then metadata areas; each ends in zeros
        off, size = struct.unpack_from("<QQ", label, pos)
        pos += 16
        if off == 0:
            lists += 1
        elif lists == 1:
            areas.append((off, size))
    off, size = areas[0]
    raw.seek(off)
    header = raw.read(SECTOR)
    loc_off, loc_len = struct.unpack_from("<QQ", header, 40)
    raw.seek(off + loc_off)
    text = raw.read(min(loc_len, size - loc_off))
    if len(text) < loc_len:  # the circular buffer wrapped
        raw.seek(off + SECTOR)
        text += raw.read(loc_len - len(text))
    return text.rstrip(b"\0").decode()


def parse(text):
    """Parse LVM's config syntax into nested dicts."""
    tokens = re.findall(r'"[^"]*"|#[^\n]*|[{}\[\]=,]|[^\s{}\[\]=,#"]+', text)
    tokens = [t for t in tokens if not t.startswith("#")]
    i = 0

    def value():
        nonlocal i
        tok = tokens[i]
        i += 1
        if tok == "[":
            items = []
            while tokens[i] != "]":
                if tokens[i] == ",":
                    i += 1
                else:
                    items.append(value())
            i += 1
            return items
        if tok.startswith('"'):
            return tok[1:-1]
        return int(tok) if tok.lstrip("-").isdigit() else tok

    def section():
        nonlocal i
        out = {}
        while i < len(tokens) and tokens[i] != "}":
            key, sep = tokens[i], tokens[i + 1]
            i += 2
            if sep == "{":
                out[key] = section()
                i += 1
            else:
                out[key] = value()
        return out

    return section()


def volumes(raw):
    """Return {name: [(logical_offset, physical_offset, length)]} in bytes."""
    tree = parse(metadata_text(raw))
    vg = next(v for v in tree.values() if isinstance(v, dict) and "logical_volumes" in v)
    extent = vg["extent_size"] * SECTOR
    pvs = vg["physical_volumes"]
    if len(pvs) != 1:
        sys.exit("expected exactly one physical volume")
    start = next(iter(pvs.values()))["pe_start"] * SECTOR
    out = {}
    for name, lv in vg["logical_volumes"].items():
        parts = []
        for n in range(1, lv["segment_count"] + 1):
            seg = lv[f"segment{n}"]
            if seg["type"] != "striped" or seg["stripe_count"] != 1:
                sys.exit(f"{name}: only linear volumes are supported")
            parts.append((seg["start_extent"] * extent,
                          start + seg["stripes"][1] * extent,
                          seg["extent_count"] * extent))
        out[name] = parts
    return out


def main(argv):
    if len(argv) == 2 and argv[0] == "unsparse":
        unsparse(sys.stdin.buffer, argv[1])
    elif len(argv) == 2 and argv[0] == "list":
        with open(argv[1], "rb") as raw:
            for name, parts in volumes(raw).items():
                print(name, sum(p[2] for p in parts))
    elif len(argv) == 4 and argv[0] == "extract":
        with open(argv[1], "rb") as raw:
            parts = volumes(raw)[argv[2]]
            with open_out(argv[3]) as dst:
                for logical, physical, length in parts:
                    raw.seek(physical)
                    dst.seek(logical)
                    copy(raw, dst, length)
                dst.truncate(max(p[0] + p[2] for p in parts))
    else:
        sys.exit(__doc__)


if __name__ == "__main__":
    main(sys.argv[1:])
