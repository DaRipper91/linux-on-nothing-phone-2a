"""Run a distro's flash scripts in order, with checks first and a log of everything."""
import os
import subprocess
import time
from pathlib import Path

import core

# The installer writes slot a. "none": a stock phone has no rescue recovery on slot b.
SLOT = "a"


def modes(distro):
    return distro.get("modes", [])


def image_path(distro, root=None):
    return (root or core.work_root()) / distro["image"]


def commands(distro, mode, root=None, repo=core.REPO):
    image = str(image_path(distro, root)) if "image" in distro else ""
    return [["bash", str(repo / step[0])] + [a.replace("{image}", image) for a in step[1:]]
            for step in mode["steps"]]


def script_env(dry, root=None):
    return {**os.environ, "DRY_RUN": "1" if dry else "0", "FLASH_SLOT": SLOT,
            "RECOVERY_SLOT": "none", "WORK_ROOT": str(root or core.work_root())}


def preflight(distro, mode, root=None, run=core.run):
    """Checks before a real write. Returns (ok, messages)."""
    ok, messages = core.check_phone(run)
    if not ok:
        return False, messages
    battery = core.fastboot_var("battery-soc-ok", run(["fastboot", "getvar", "battery-soc-ok"]))
    if battery == "no":
        return False, messages + ["The battery is too low to flash safely. Charge it first."]
    if not battery:
        messages.append("The phone did not report its battery level. Make sure it is well charged.")
    if mode.get("needs_slot"):
        slot = core.fastboot_var("current-slot", run(["fastboot", "getvar", "current-slot"]))
        if slot != SLOT:
            return False, messages + [f"The active slot is '{slot or 'unknown'}', not '{SLOT}'. "
                                      "This mode expects the startup files already on slot a."]
    if any("{image}" in a for step in mode["steps"] for a in step):
        image = image_path(distro, root)
        sums = image.parent / "SHA256SUMS"
        if not image.is_file() or not sums.is_file():
            return False, messages + ["There is no built image. Choose 'Build the userdata image' first."]
        if core.read_sums(sums).get(image.name) != core.sha256(image):
            return False, messages + [f"The image does not match its checksum: {image}"]
        messages.append("The built image matches its checksum.")
    return True, messages


def new_log(name, root=None):
    logs = (root or core.work_root()) / "logs"
    logs.mkdir(parents=True, exist_ok=True)
    return logs / f"installer-{name}-{time.strftime('%Y%m%d-%H%M%S')}.log"


def run_steps(cmds, env, log):
    """Run each command in the terminal, copying output to the log. Stop at the first failure."""
    for cmd in cmds:
        with open(log, "a") as f:
            f.write(f"\n$ DRY_RUN={env['DRY_RUN']} {' '.join(cmd)}\n")
        # tee keeps the script's own questions on screen while the log is written.
        code = subprocess.run(["bash", "-c", 'set -o pipefail; "$@" 2>&1 | tee -a "$LOG"', "_", *cmd],
                              env={**env, "LOG": str(log)}).returncode
        if code != 0:
            return code
    return 0
