"""Checks behind the installer menu. Everything here only reads."""
import hashlib
import json
import os
import shutil
import subprocess
from pathlib import Path

REPO = Path(__file__).resolve().parents[2]
PRODUCT = "k6886v1_64"
TOOLS = ("adb", "fastboot", "img2simg", "mke2fs")


def work_root():
    return Path(os.environ.get("WORK_ROOT") or REPO.parent / "workshop")


def load_distros(repo=REPO):
    """Each distro that wants to appear has <folder>/installer.json."""
    found = []
    for manifest in sorted(repo.glob("*/installer.json")):
        data = json.loads(manifest.read_text())
        data["folder"] = manifest.parent.name
        found.append(data)
    return sorted(found, key=lambda d: d["order"])


def check_tools(tools=TOOLS, which=shutil.which):
    return [(t, which(t) is not None) for t in tools]


def run(cmd):
    try:
        p = subprocess.run(cmd, capture_output=True, text=True, timeout=10)
    except (OSError, subprocess.TimeoutExpired):
        return ""
    return p.stdout + p.stderr


def fastboot_var(name, output):
    for line in output.splitlines():
        if line.startswith(name + ":"):
            return line.split(":", 1)[1].strip()
    return ""


def check_phone(run=run):
    """Return (ok, messages). Uses only fastboot getvar and adb get-state."""
    if run(["fastboot", "devices"]).strip():
        product = fastboot_var("product", run(["fastboot", "getvar", "product"]))
        unlocked = fastboot_var("unlocked", run(["fastboot", "getvar", "unlocked"]))
        msgs = [f"Phone is in fastboot. Product: {product or 'unknown'}"]
        if product != PRODUCT:
            return False, msgs + [f"This is not a Nothing Phone (2a) (expected {PRODUCT}). Stop."]
        # "yes" means fastbootd, the recovery-side fastboot. The flash scripts start from the bootloader.
        if fastboot_var("is-userspace", run(["fastboot", "getvar", "is-userspace"])) == "yes":
            return False, msgs + ["The phone is in fastbootd. Run: fastboot reboot bootloader"]
        if unlocked != "yes":
            return False, msgs + ["The bootloader is locked. It must be unlocked first (this erases the phone)."]
        return True, msgs + ["Bootloader is unlocked."]
    if run(["adb", "get-state"]).strip() in ("device", "recovery"):
        return False, ["Phone is in Android or recovery. Restart it into the bootloader: adb reboot bootloader"]
    return False, ["No phone seen. Power it off, hold Volume Down + Power, then connect USB."]


def sha256(path):
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for block in iter(lambda: f.read(1 << 20), b""):
            h.update(block)
    return h.hexdigest()


def read_sums(path):
    sums = {}
    for line in Path(path).read_text().splitlines():
        parts = line.split(None, 1)
        if len(parts) == 2:
            sums[parts[1].strip().lstrip("*").removeprefix("./")] = parts[0].lower()
    return sums


def verify_group(group, repo=REPO, root=None):
    """Check one set of files. Returns (ok, messages)."""
    directory = (root or work_root()) / group["dir"]
    sums_file = repo / group["pinned"] if "pinned" in group else directory / group["sums"]
    if not sums_file.is_file():
        return False, [f"{group['label']}: no checksum list at {sums_file}"]
    sums = read_sums(sums_file)
    names = group.get("names") or sorted(sums)
    if not names:
        return False, [f"{group['label']}: checksum list {sums_file} has no entries"]
    bad = []
    for name in names:
        file = directory / name
        if not file.is_file():
            bad.append(f"  missing: {name}")
        elif sums.get(name) != sha256(file):
            bad.append(f"  checksum does not match: {name}")
    if bad:
        return False, [f"{group['label']} ({directory}):"] + bad
    note = "" if "pinned" in group else " (against the local list, not a pinned one)"
    return True, [f"{group['label']}: {len(names)} files verified{note}"]


# IMEI and radio calibration. No firmware download can replace these.
IDENTITY = ("nvram", "nvdata", "nvcfg", "protect1", "protect2", "proinfo", "persist")


def phone_id(serial):
    """What a backup records to say which phone it came from, without keeping the serial."""
    return hashlib.sha256(serial.encode()).hexdigest()


def check_backup(serial, root=None):
    """Look for a verified identity backup of this phone.

    Returns (folder, messages). folder is None when there is none. A folder without a PHONE
    file is older and does not say which phone it came from.
    """
    where = (root or work_root()) / "backup"
    problems, unnamed = [], None
    for backup in sorted(where.glob("*/"), reverse=True):    # newest first
        sums_file, owner = backup / "SHA256SUMS", backup / "PHONE"
        if not sums_file.is_file() or not (backup / "nvram.img").exists():
            continue
        if serial and owner.is_file() and owner.read_text().strip() != phone_id(serial):
            problems.append(f"  {backup.name}: from a different phone")
            continue
        sums = read_sums(sums_file)
        bad = [p for p in IDENTITY if not _good(backup / f"{p}.img", sums.get(f"{p}.img"))]
        if bad:
            problems.append(f"  {backup.name}: missing, empty or damaged: {', '.join(bad)}")
        elif serial and owner.is_file():
            return backup, [f"Identity backup of this phone verified: {backup}"]
        else:
            unnamed = unnamed or backup
    if unnamed:
        return unnamed, [f"Identity backup verified: {unnamed}",
                         "It does not record which phone it came from."]
    return None, [f"No verified identity backup of this phone in {where}"] + problems


def _good(image, expected):
    """Present, not all zeros, and matching its checksum."""
    if not image.is_file() or not any(image.read_bytes()):
        return False
    return sha256(image) == expected


def plan(distro):
    lines = [f"{distro['name']}: what an install will do", ""]
    for number, step in enumerate(distro["plan"], 1):
        mark = "built" if step["built"] else "NOT BUILT YET"
        lines.append(f"{number}. {step['text']}  [{mark}]")
    lines += ["", "Writes only to slot A, userdata and, for the stock base, the logical partitions. Never preloader or lk."]
    return lines


def ready_to_install(distro):
    return all(step["built"] for step in distro["plan"])
