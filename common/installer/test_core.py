"""Run: python3 common/installer/test_core.py"""
import tempfile
from pathlib import Path

import core


def fake(answers):
    return lambda cmd: answers.get(" ".join(cmd), "")


def phone(product, unlocked):
    return fake({"fastboot devices": "x\tfastboot\n",
                 "fastboot getvar product": f"product: {product}\n",
                 "fastboot getvar unlocked": f"unlocked: {unlocked}\n"})


distros = core.load_distros()
assert [d["folder"] for d in distros] == ["droidian", "sailfish", "ubuntu-touch", "furios", "arch"]
assert not any(core.ready_to_install(d) for d in distros), "nothing may claim it can install yet"

assert core.check_phone(phone(core.PRODUCT, "yes"))[0]
assert not core.check_phone(phone(core.PRODUCT, "no"))[0]
assert not core.check_phone(phone("other", "yes"))[0]
assert not core.check_phone(fake({}))[0]

with tempfile.TemporaryDirectory() as tmp:
    root = Path(tmp)
    (root / "d").mkdir()
    (root / "d" / "a.img").write_bytes(b"a")
    (root / "d" / "SUMS").write_text(f"{core.sha256(root / 'd' / 'a.img')} *a.img\n")
    group = {"label": "t", "dir": "d", "sums": "SUMS"}
    assert core.verify_group(group, root=root)[0]
    (root / "d" / "a.img").write_bytes(b"changed")
    assert not core.verify_group(group, root=root)[0]
    assert not core.verify_group({**group, "names": ["gone.img"]}, root=root)[0]
    assert not core.verify_group({**group, "sums": "none"}, root=root)[0]

for d in distros:
    assert "build" not in d or (core.REPO / d["build"]).is_file(), d["build"]

pinned = core.read_sums(core.REPO / "common/installer/stock-U2.6.sha256")
assert len(pinned) == 15 and all(len(v) == 64 for v in pinned.values())
assert not {"preloader.img", "lk.img"} & set(pinned)

print("all checks passed")
