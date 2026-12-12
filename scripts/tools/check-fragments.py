#!/usr/bin/env python3
"""check-fragments.py — did every option we asked for survive the config merge?

Kconfig silently drops options whose dependencies are not met, so a fragment can
say CONFIG_VT=y and the final .config can still lack it. This compares each
requested option in the fragments against the merged .config, and optionally
against the stock phone's /proc/config.gz.

Usage:
  check-fragments.py --config out/KERNEL_OBJ/.config \
      --fragment droidian/common_fragments/halium.config \
      --fragment droidian/common_fragments/droidian.config \
      --fragment droidian/pacman.config \
      --fragment droidian/container.config \
      [--stock stock.config] [--stock-report missing-vs-stock.txt]

Exit code 1 if any requested option did not land as requested.
"""
import argparse
import re
import sys
from pathlib import Path

SET_RE = re.compile(r"^(CONFIG_[A-Za-z0-9_]+)=(.*)$")
UNSET_RE = re.compile(r"^# (CONFIG_[A-Za-z0-9_]+) is not set$")


def parse(path: Path) -> dict[str, str]:
    """Map CONFIG_X -> value; 'n' for '# ... is not set' and for '=n'."""
    out: dict[str, str] = {}
    for raw in path.read_text(errors="replace").splitlines():
        line = raw.strip()
        if m := SET_RE.match(line):
            out[m.group(1)] = m.group(2).split("#", 1)[0].strip()
        elif m := UNSET_RE.match(line):
            out[m.group(1)] = "n"
    return out


def norm(v: str | None) -> str:
    return "n" if v in (None, "", "n") else v


def main() -> int:
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--config", required=True, type=Path, help="merged .config")
    ap.add_argument("--fragment", action="append", default=[], type=Path, help="fragment, in merge order")
    ap.add_argument("--stock", type=Path, help="stock config from /proc/config.gz (decompressed)")
    ap.add_argument("--stock-report", type=Path, help="write stock-vs-ours differences here")
    args = ap.parse_args()

    final = parse(args.config)
    requested: dict[str, tuple[str, Path]] = {}
    for frag in args.fragment:  # later fragments win, like merge_config.sh
        for key, val in parse(frag).items():
            requested[key] = (val, frag)

    bad = []
    for key, (want, frag) in sorted(requested.items()):
        got = norm(final.get(key))
        if norm(want) != got:
            bad.append((key, want, got, frag.name))

    print(f"{len(requested)} requested options, {len(bad)} did not land as requested")
    for key, want, got, frag in bad:
        print(f"  {key:45s} want={want:10s} got={got:10s} ({frag})")

    if args.stock:
        stock = parse(args.stock)
        lost = sorted(k for k, v in stock.items() if v in ("y", "m") and norm(final.get(k)) == "n")
        lines = [f"{k}={stock[k]}" for k in lost]
        print(f"\n{len(lost)} options enabled on stock but off in ours")
        if args.stock_report:
            args.stock_report.write_text("\n".join(lines) + "\n")
            print(f"  full list -> {args.stock_report}")
        else:
            for line in lines[:60]:
                print(f"  {line}")
            if len(lines) > 60:
                print(f"  ... {len(lines) - 60} more (use --stock-report)")

    return 1 if bad else 0


if __name__ == "__main__":
    sys.exit(main())
