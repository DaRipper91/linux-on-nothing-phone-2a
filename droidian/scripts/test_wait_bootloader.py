#!/usr/bin/env python3
"""Self-test for wait_for_bootloader in lib.sh. Uses a fake fastboot first on PATH."""
import os
import subprocess
import tempfile
from pathlib import Path

LIB = Path(__file__).resolve().parent / "lib.sh"

FAKE_FASTBOOT = r'''#!/usr/bin/env python3
import os
import sys
import time
from pathlib import Path

args = sys.argv[1:]
log = Path(os.environ["FAKE_FB_LOG"])
with log.open("a") as f:
    f.write(" ".join(args) + "\n")

count_file = Path(os.environ["FAKE_FB_COUNT"])
count = int(count_file.read_text()) if count_file.exists() else 0

if args == ["devices"]:
    count += 1
    count_file.write_text(str(count))
    gone = os.environ.get("FAKE_FB_GONE_AFTER", "")
    if count > int(os.environ["FAKE_FB_AVAILABLE_AFTER"]) and not (gone and count > int(gone)):
        print("fake123\tfastboot")
elif args == ["getvar", "product"]:
    if os.environ.get("FAKE_FB_HANG"):
        time.sleep(30)
    print("product: fake_product\r")
elif args[:2] == ["getvar", "is-userspace"]:
    if os.environ.get("FAKE_FB_HANG"):
        time.sleep(30)
    userspace = os.environ["FAKE_FB_USERSPACE"]
    after = os.environ.get("FAKE_FB_BOOTLOADER_AFTER", "")
    if after and count > int(after):
        userspace = "no"
    print(f"is-userspace: {userspace}\r")
    print("Finished. Total time: 0.001s")
else:
    sys.exit(2)
'''


def run_wait(tmp, *, dry_run="0", available_after=0, userspace="no", bootloader_after="",
             tries=5, interval=0, gone_after="", hang=""):
    bindir = tmp / "bin"
    bindir.mkdir(exist_ok=True)
    fastboot = bindir / "fastboot"
    fastboot.write_text(FAKE_FASTBOOT)
    fastboot.chmod(0o755)
    log = tmp / "fastboot.log"
    count = tmp / "fastboot.count"
    for path in (log, count):
        if path.exists():
            path.unlink()
    env = dict(os.environ)
    env.update({
        "PATH": f"{bindir}:{env.get('PATH', '')}",
        "DRY_RUN": dry_run,
        "WORK_ROOT": str(tmp / "workshop"),
        "FAKE_FB_LOG": str(log),
        "FAKE_FB_COUNT": str(count),
        "FAKE_FB_AVAILABLE_AFTER": str(available_after),
        "FAKE_FB_USERSPACE": userspace,
        "FAKE_FB_BOOTLOADER_AFTER": bootloader_after,
        "FAKE_FB_GONE_AFTER": gone_after,
        "FAKE_FB_HANG": hang,
        "GETVAR_TIMEOUT": "1",
    })
    p = subprocess.run(
        ["bash", "-c", 'source "$1"; wait_for_bootloader "$2" "$3"', "_",
         str(LIB), str(tries), str(interval)],
        env=env, capture_output=True, text=True, timeout=10)
    calls = log.read_text().splitlines() if log.exists() else []
    return p, calls


with tempfile.TemporaryDirectory() as tmp:
    tmp = Path(tmp)

    # Device appears after one empty poll, in the bootloader.
    p, calls = run_wait(tmp, available_after=1, userspace="no", tries=5)
    assert p.returncode == 0, p.stderr
    assert "bootloader" in p.stdout
    assert calls == ["devices", "devices", "getvar is-userspace"]

    # A bootloader that does not report is-userspace (empty) counts as the bootloader.
    p, calls = run_wait(tmp, available_after=0, userspace="", tries=5)
    assert p.returncode == 0, p.stderr
    assert calls == ["devices", "getvar is-userspace", "devices"]

    # Empty answer because the device dropped off: not accepted, times out.
    p, calls = run_wait(tmp, userspace="", gone_after="1", tries=3)
    assert p.returncode != 0
    assert "timed out" in p.stderr
    assert calls == ["devices", "getvar is-userspace", "devices", "devices", "devices"]

    # getvar blocks: cut off, not accepted even though the device is still listed.
    p, calls = run_wait(tmp, hang="1", tries=2)
    assert p.returncode != 0
    assert "timed out" in p.stderr and "did not answer" in p.stderr
    assert calls == ["devices", "getvar is-userspace"] * 2

    # Device in fastbootd, then it reaches the bootloader.
    p, calls = run_wait(tmp, available_after=0, userspace="yes", bootloader_after="1", tries=5)
    assert p.returncode == 0, p.stderr
    assert calls == ["devices", "getvar is-userspace", "devices", "getvar is-userspace"]
    assert "bootloader" in p.stdout

    # Device stays in fastbootd: timeout with a clear message.
    p, calls = run_wait(tmp, available_after=0, userspace="yes", tries=3)
    assert p.returncode != 0
    assert "timed out" in p.stderr and "fastbootd" in p.stderr
    assert calls == ["devices", "getvar is-userspace"] * 3

    # No device ever appears: timeout.
    p, calls = run_wait(tmp, available_after=99, userspace="no", tries=3)
    assert p.returncode != 0
    assert "timed out" in p.stderr and "no fastboot device" in p.stderr
    assert calls == ["devices"] * 3

    # Dry run: returns at once and never calls fastboot.
    p, calls = run_wait(tmp, dry_run="1", available_after=99, tries=5)
    assert p.returncode == 0, p.stderr
    assert calls == []

# fb_getvar: prints the value, and gives up with an empty answer when getvar blocks.
with tempfile.TemporaryDirectory() as tmp:
    tmp = Path(tmp)
    run_wait(tmp, dry_run="1")  # writes the fake fastboot
    for hang, want in (("", "fake_product"), ("1", "")):
        env = dict(os.environ, PATH=f"{tmp / 'bin'}:{os.environ['PATH']}", GETVAR_TIMEOUT="1",
                   FAKE_FB_HANG=hang, FAKE_FB_LOG=str(tmp / "log"), FAKE_FB_COUNT=str(tmp / "n"))
        p = subprocess.run(["bash", "-c", 'source "$1"; v=$(fb_getvar product); echo "[$v]"',
                            "_", str(LIB)], env=env, capture_output=True, text=True, timeout=10)
        assert p.returncode == 0 and p.stdout.strip() == f"[{want}]", (hang, p.stdout, p.stderr)

print("wait_for_bootloader checks passed")
