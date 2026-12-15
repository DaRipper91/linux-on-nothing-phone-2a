"""Work out which system is on the phone, so the menu can flag the options that fit it."""
import json
import subprocess
import time

import core
import firstboot
import phone

SYSTEMS = {
    "nothing-os": "Nothing OS (stock Android)",
    "android": "another Android system",
    "droidian": "Droidian",
    "sailfish": "Sailfish OS",
    "ubuntu-touch": "Ubuntu Touch",
    "furios": "FuriOS",
    "arch": "Arch Linux ARM",
}
ANDROID = ("nothing-os", "android")
# The name to log in with, where it is not "droidian".
USERS = {"sailfish": "defaultuser", "ubuntu-touch": "phablet", "arch": "alarm", "furios": "furios"}
# Looked for in /etc/os-release, most specific first.
MARKS = [("furios", "furios"), ("droidian", "droidian"), ("sailfish", "sailfish"),
         ("ubuntu", "ubuntu-touch"), ("arch", "arch")]


def from_release(text):
    for line in text.lower().splitlines():
        if line.startswith(("id=", "name=", "pretty_name=")):
            for mark, system in MARKS:
                if mark in line.split("=", 1)[1]:
                    return system
    return None


def from_banner(banner):
    """What an SSH greeting allows. More than one answer means it cannot be told apart."""
    if "Ubuntu" in banner:
        return ["ubuntu-touch"]
    if "Debian" in banner:
        return ["droidian", "furios"]
    return ["sailfish", "arch"] if banner.startswith("SSH-") else []


def read_banner():
    import socket
    try:
        with socket.create_connection((firstboot.PHONE, 22), timeout=3) as s:
            return s.recv(200).decode("latin1").strip()
    except OSError:
        return ""


def read_release():
    """/etc/os-release over SSH with the installer's key. Never asks for a password."""
    key = firstboot.key_path()
    if not key.is_file():
        return ""
    for user in ("droidian", "defaultuser", "phablet"):
        p = subprocess.run(
            ["ssh", "-i", str(key), "-o", "BatchMode=yes", "-o", "ConnectTimeout=5",
             "-o", "StrictHostKeyChecking=no", "-o", "UserKnownHostsFile=/dev/null",
             "-o", "LogLevel=ERROR", f"{user}@{firstboot.PHONE}", "cat /etc/os-release"],
            capture_output=True, text=True, timeout=20)
        if p.returncode == 0:
            return p.stdout
    return ""


def android_system(run):
    """(system, detail) for a running Android."""
    prop = lambda name: run(["adb", "shell", "getprop", name]).strip()
    build, release = prop("ro.build.display.id"), prop("ro.build.version.release")
    system = "nothing-os" if build.startswith("Pacman-") else "android"
    detail = f"Android {release}, build {build}" if release else build
    if release and release != "13":
        detail += ". Coming from a version newer than Nothing OS 2.6 has not been solved yet"
    return system, detail


def memory_file(root=None):
    return (root or core.work_root()) / "phone-system.json"


def remember(system, root=None):
    path = memory_file(root)
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(json.dumps({"system": system, "when": time.strftime("%Y-%m-%d %H:%M")}))


def recall(root=None):
    try:
        data = json.loads(memory_file(root).read_text())
        return (data["system"], data["when"]) if data["system"] in SYSTEMS else (None, "")
    except (OSError, ValueError, KeyError):
        return None, ""


def scan(run=core.run, listening=firstboot.listening, release=read_release, banner=read_banner,
         root=None):
    """Look at the phone without changing anything."""
    result = {"mode": phone.detect(run, listening), "system": None, "detail": "", "guess": [],
              "seen": ""}
    mode = result["mode"]
    if mode in ("android", "recovery") and phone.is_2a(run) is False:
        result["detail"] = "That device is not a Nothing Phone (2a)"
        return result
    if mode == "android":
        result["system"], result["detail"] = android_system(run)
    elif mode == "linux":
        result["system"] = from_release(release())
        if not result["system"]:
            result["guess"] = from_banner(banner())
            if len(result["guess"]) == 1:
                result["system"] = result["guess"][0]
    if result["system"]:
        remember(result["system"], root)
    elif mode != "several":
        system, when = recall(root)
        # A guess that rules the remembered system out means something else is installed now.
        if system and (not result["guess"] or system in result["guess"]):
            result["system"], result["seen"] = system, when
    return result


def describe(result):
    system = SYSTEMS.get(result["system"])
    if system and result["seen"]:
        system += f" (last seen {result['seen']})"
    if not system:
        choices = " or ".join(SYSTEMS[g] for g in result["guess"])
        system = f"unknown ({choices})" if choices else "unknown"
    detail = f". {result['detail']}" if result["detail"] else ""
    return f"Phone: {result['mode']}. System: {system}{detail}"


def fit(mode, system):
    """'recommended', 'not suitable' or '' for an install mode on this system."""
    if system in mode.get("recommended", []):
        return "recommended"
    return "not suitable" if system in mode.get("not_for", []) else ""
