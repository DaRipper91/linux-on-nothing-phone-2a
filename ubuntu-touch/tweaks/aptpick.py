#!/usr/bin/env python3
"""Pick which apt updates to install. Never runs `apt upgrade` or `dist-upgrade`.

usage: aptpick.py [--dry-run]
"""
import os
import re
import subprocess
import sys

# Packages that drive the hardware, the shell or the boot. Updating them can
# leave this phone unable to start, and undoes local edits to Lomiri.
RISKY = re.compile(
    r"^(lomiri|liblomiri|qtmir|qtubuntu|mir|libmir|hybris|libhybris|android|libandroid"
    r"|lxc|liblxc|halium|ubuntu-touch|systemd|libsystemd|libpam|udev|libudev"
    r"|libc6|libc-bin|dbus|libdbus|lightdm|liblightdm|ofono|network-manager"
    r"|repowerd|sensorfw|linux-|initramfs|mesa|libegl|libgl|libqt[56]|qt[56]|qml"
    r"|apt$|libapt|dpkg|sudo|openssh|click)"
)
LINE = re.compile(r"^([^/]+)/\S+ (\S+) \S+ \[upgradable from: ([^\]]+)\]")


def parse_upgradable(text):
    """Return [(name, old, new)] from `apt list --upgradable` output."""
    found = (LINE.match(line) for line in text.splitlines())
    return [(m[1], m[3], m[2]) for m in found if m]


def parse_choice(answer, packages):
    """Turn '1 3 5-8', 'a' or 'all' into a list of package names."""
    answer = answer.strip().lower()
    if answer == "all":
        return [p[0] for p in packages]
    if answer == "a":
        return [p[0] for p in packages if not RISKY.match(p[0])]
    picked = []
    for token in answer.replace(",", " ").split():
        low, _, high = token.partition("-")
        first, last = int(low), int(high or low)
        if not 1 <= first <= last <= len(packages):
            raise ValueError(f"{token}: pick between 1 and {len(packages)}")
        picked += [packages[i - 1][0] for i in range(first, last + 1)]
    return list(dict.fromkeys(picked))


def run(args, **kwargs):
    return subprocess.run(args, check=True, **kwargs)


def output(args):
    env = dict(os.environ, LC_ALL="C")
    return run(args, capture_output=True, text=True, env=env).stdout


def main():
    dry = "--dry-run" in sys.argv[1:]
    if not dry:
        print("Refreshing package lists...")
        run(["sudo", "apt-get", "update", "-qq"])

    packages = parse_upgradable(output(["apt", "list", "--upgradable"]))
    if not packages:
        print("Nothing to update.")
        return 0

    print(f"\n{len(packages)} update(s). '!' can break the phone.\n")
    for number, (name, old, new) in enumerate(packages, 1):
        flag = "!" if RISKY.match(name) else " "
        print(f"{number:3} {flag} {name}\n        {old} -> {new}")

    print("\nNumbers (1 3 5-8), a = all safe, all = everything, q = quit")
    while True:
        answer = input("> ")
        if answer.strip().lower() in ("q", ""):
            return 0
        try:
            names = parse_choice(answer, packages)
        except ValueError as error:
            print(error)
            continue
        if names:
            break
        print("No safe updates to pick.")

    install = ["apt-get", "install", "--only-upgrade", "--no-install-recommends"]
    plan = output([*install, "-s", *names]).splitlines()
    changed = [line.split()[1] for line in plan if line.startswith("Inst ")]
    removed = [line.split()[1] for line in plan if line.startswith("Remv ")]
    if removed:
        print("\nRefusing: this would REMOVE " + ", ".join(removed))
        return 1

    if not changed:
        print("apt has nothing to change for that selection.")
        return 0
    print(f"\nWill change {len(changed)}: {' '.join(changed)}")
    risky = [name for name in dict.fromkeys(names + changed) if RISKY.match(name)]
    if risky:
        print("\nWARNING, hardware or system packages: " + " ".join(risky))
        if input("Type yes to go ahead: ").strip() != "yes":
            return 0
    elif input("Go ahead? [y/N] ").strip().lower() != "y":
        return 0
    if dry:
        print("Dry run: nothing installed.")
        return 0

    # `apt-get install` can mark dependencies as manually installed; keep them auto.
    was_auto = set(output(["apt-mark", "showauto"]).split()) & set(names)
    result = subprocess.run(["sudo", *install, "-y", *names])
    if was_auto:
        run(["sudo", "apt-mark", "auto", *sorted(was_auto)], stdout=subprocess.DEVNULL)
    return result.returncode


if __name__ == "__main__":
    try:
        sys.exit(main())
    except (KeyboardInterrupt, EOFError):
        print()
        sys.exit(130)
    except subprocess.CalledProcessError as error:
        print(error.stderr or f"command failed: {' '.join(error.cmd)}")
        sys.exit(1)
