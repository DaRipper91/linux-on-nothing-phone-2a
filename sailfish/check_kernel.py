#!/usr/bin/env python3
"""Compare a kernel .config with the option table of mer_verify_kernel_config.

Usage: check_kernel.py CHECKER_FILE KERNEL_CONFIG VERSION
The checker is only read as text (the lines after __DATA__), never executed.
In its table "!" marks an option as optional, and >=x / <=x limit kernel versions.
"""
import operator
import re
import sys

checker, config, version = sys.argv[1:]
ver = lambda s: tuple(int(x) for x in (s.split("-")[0].split(".") + ["0", "0"])[:3])
have = dict(re.findall(r"^(CONFIG_\w+)=(.*)$", open(config).read(), re.M))
table = open(checker).read().split("__DATA__\n", 1)[1]
required, optional, total = [], [], 0
for line in table.splitlines():
    m = re.match(r"(CONFIG_\w+)\s+([^#]+?)\s*(?:#\s*(.*))?$", line)
    if not m:
        continue
    name, spec, why = m.groups()
    wanted, is_optional, applies = set(), False, True
    for item in (i.strip() for i in spec.split(",")):
        limit = re.match(r"(<=|>=|<|>)([\d.]+)$", item)
        if limit:
            op = {"<=": operator.le, ">=": operator.ge, "<": operator.lt, ">": operator.gt}[limit[1]]
            applies &= op(ver(version), ver(limit[2]))
        elif item == "!":
            is_optional = True
        elif item:
            wanted.add(item.strip('"'))
    if not applies:
        continue
    total += 1
    got = have.get(name, "n").strip('"')
    if got not in wanted:
        (optional if is_optional else required).append((name, got, "/".join(sorted(wanted)), (why or "")[:70]))
print(f"{total} options checked, {len(required)} required wrong, {len(optional)} optional wrong")
for title, rows in (("REQUIRED", required), ("OPTIONAL", optional)):
    print(f"== {title}")
    for name, got, want, why in rows:
        print(f"{name[7:]:34} is {got or 'empty':6} want {want:5} {why if title == 'REQUIRED' else ''}")
