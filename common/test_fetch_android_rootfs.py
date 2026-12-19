#!/usr/bin/env python3
"""Self-test for fetch-android-rootfs.sh, with a small made-up release zip."""
import hashlib
import os
import shutil
import subprocess
import tempfile
import zipfile
from pathlib import Path

SCRIPT = Path(__file__).resolve().parent / "fetch-android-rootfs.sh"

if not (shutil.which("mke2fs") and shutil.which("debugfs") and shutil.which("unzip")):
    print("fetch-android-rootfs checks skipped: mke2fs, debugfs or unzip missing")
    raise SystemExit(0)


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


with tempfile.TemporaryDirectory() as tmp:
    tmp = Path(tmp)
    android = tmp / "tree/var/lib/lxc/android/android-rootfs.img"
    android.parent.mkdir(parents=True)
    android.write_bytes(b"android layer\n" * 100)
    extra = ["usr/lib/udev/rules.d/65-android.rules", "usr/lib/udev/rules.d/99-android.rules",
             "usr/lib/droid-vendor-overlay/etc/init/a.rc"]
    for name in extra:
        path = tmp / "tree" / name
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(name)
    rootfs = tmp / "rootfs.img"
    subprocess.run(["mke2fs", "-q", "-F", "-t", "ext4", "-d", str(tmp / "tree"), str(rootfs), "4M"],
                   check=True)
    archive = tmp / "release.zip"
    with zipfile.ZipFile(archive, "w") as z:
        z.write(rootfs, "data/rootfs.img")

    def fetch(name, zip_sum, img_sum):
        sums = tmp / f"{name}.sha256"
        sums.write_text(f"{zip_sum}  release.zip\n{img_sum}  android-rootfs.img\n")
        out = tmp / name
        env = dict(os.environ, ZIP=str(archive), SUMS=str(sums), NEED_MB="1")
        p = subprocess.run(["bash", str(SCRIPT), str(out)], env=env, capture_output=True, text=True)
        return p, out

    p, out = fetch("good", digest(archive), digest(android))
    assert p.returncode == 0, p.stderr
    assert (out / "android-rootfs.img").read_bytes() == android.read_bytes()
    names = sorted(x.name for x in out.iterdir())
    assert names == ["android-rootfs.img", "droid-vendor-overlay", "udev"], names
    assert (out / "udev/65-android.rules").read_text() == extra[0]
    assert (out / "udev/99-android.rules").read_text() == extra[1]
    assert (out / "droid-vendor-overlay/etc/init/a.rc").read_text() == extra[2]
    p, out = fetch("good", digest(archive), digest(android))  # a second run replaces the files
    assert p.returncode == 0, p.stderr
    assert not (out / "droid-vendor-overlay/droid-vendor-overlay").exists()

    for name, zip_sum, img_sum in (("badzip", "0" * 64, digest(android)),
                                   ("badimg", digest(archive), "0" * 64)):
        p, out = fetch(name, zip_sum, img_sum)
        assert p.returncode != 0 and "checksum" in p.stderr, (name, p.stderr)
        assert list(out.iterdir()) == [], name

    env = dict(os.environ, ZIP=str(archive), NEED_MB="999999999")
    p = subprocess.run(["bash", str(SCRIPT), str(tmp / "full")], env=env, capture_output=True, text=True)
    assert p.returncode != 0 and "free" in p.stderr, p.stderr

print("fetch-android-rootfs checks passed")
