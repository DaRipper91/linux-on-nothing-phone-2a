"""Choices for the next image build (password, SSH). No screen code, shared by every front end."""
import subprocess
from pathlib import Path

import core
import firstboot

# Passwords shorter than this may not be used to log in over the network.
SHORT = 6


def make_settings(password, ssh_on=True, extra_key=None, root=None):
    """Return (settings, notes). Raises OSError or CalledProcessError when it cannot."""
    settings = {"SSH": "on" if ssh_on else "off",
                "SSH_PASSWORD": "off" if len(password) < SHORT else "on",
                "PASSWORD_HASH": subprocess.run(
                    ["openssl", "passwd", "-6", "-stdin"], input=password + "\n",
                    capture_output=True, text=True, check=True).stdout.strip()}
    keys = [firstboot.ensure_key(root).with_suffix(".pub").read_text()]
    if extra_key:
        keys.append(Path(extra_key).expanduser().read_text())
    keyfile = (root or core.work_root()) / "installer_authorized_keys"
    keyfile.write_text("".join(k.rstrip("\n") + "\n" for k in keys))
    settings["SSH_KEYS"] = str(keyfile)
    notes = ["That is a short password, so SSH will accept keys only."] if len(password) < SHORT else []
    return settings, notes
