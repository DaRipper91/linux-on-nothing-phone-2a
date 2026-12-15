"""Watch a phone's first start over USB, then check what works."""
import re
import socket
import subprocess
import time
from pathlib import Path

import core

PHONE = "10.15.19.82"
RESCUE = "192.168.2.15"   # the startup image's telnet shell, offered when it cannot boot
HERE = Path(__file__).resolve().parent


def key_path(root=None):
    return (root or core.work_root()) / "installer_key"


def ensure_key(root=None):
    """The installer's own SSH key, so it can check the phone without a password."""
    key = key_path(root)
    if not key.is_file():
        key.parent.mkdir(parents=True, exist_ok=True)
        subprocess.run(["ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-C", "n2a-installer",
                        "-f", str(key)], check=True)
    return key


def listening(host, port):
    try:
        with socket.create_connection((host, port), timeout=3):
            return True
    except OSError:
        return False


def scrub(text):
    """Remove identifiers before a report is shared."""
    text = re.sub(r"\b(?:[0-9A-Fa-f]{2}:){5}[0-9A-Fa-f]{2}\b", "<mac>", text)
    text = re.sub(r"\b\d{14,16}\b", "<number>", text)
    text = re.sub(r"(?i)(serialno[=:]\s*)\S+", r"\1<serial>", text)
    # A package version such as 0.0.53-1 looks like an address; a following -, + or ~ tells them apart.
    return re.sub(r"\b(?!10\.15\.19\.|127\.0\.)(?:\d{1,3}\.){3}\d{1,3}(?![\w+~-])", "<ip>", text)


def check_phone_system(root=None):
    """Run phone_checks.sh on the phone. Returns (ok, output)."""
    cmd = ["ssh", "-i", str(key_path(root)), "-o", "BatchMode=yes", "-o", "ConnectTimeout=8",
           "-o", "StrictHostKeyChecking=no", "-o", "UserKnownHostsFile=/dev/null",
           "-o", "LogLevel=ERROR", f"droidian@{PHONE}", "sh -s"]
    try:
        p = subprocess.run(cmd, input=(HERE / "phone_checks.sh").read_text(),
                           capture_output=True, text=True, timeout=120)
    except (OSError, subprocess.TimeoutExpired) as error:
        return False, f"The check did not finish: {error}"
    return p.returncode == 0, scrub(p.stdout + p.stderr)


def grow_system(size="", run=subprocess.run):
    """Send grow-system.py to the phone and run it there. sudo asks for the password itself."""
    ssh = ["ssh", "-i", str(key_path()), "-o", "StrictHostKeyChecking=no",
           "-o", "UserKnownHostsFile=/dev/null", "-o", "LogLevel=ERROR"]
    target = f"droidian@{PHONE}"
    sent = run(ssh + [target, "cat > .n2a-grow.py"], input=(HERE / "grow-system.py").read_bytes())
    if sent.returncode != 0:
        return False
    command = f"sudo python3 -I .n2a-grow.py {int(size)}" if size else "sudo python3 -I .n2a-grow.py"
    return run(ssh + ["-t", target, command + "; r=$?; rm -f .n2a-grow.py; exit $r"]).returncode == 0


def watch(minutes=25, say=print, listening=listening, sleep=time.sleep, clock=time.monotonic):
    """Report what answers over USB until SSH comes up. Returns True when it does."""
    last = None
    end = clock() + minutes * 60
    while clock() < end:
        if listening(PHONE, 22):
            say("SSH answers.")
            return True
        if listening(RESCUE, 23):
            state = f"The startup image could not boot. Its shell is at: telnet {RESCUE}"
        else:
            state = "Waiting (the phone restarts itself twice; SSH comes last)."
        if state != last:
            say(f"{time.strftime('%H:%M:%S')}  {state}")
            last = state
        sleep(5)
    say("Gave up waiting. Note what the screen shows.")
    return False
