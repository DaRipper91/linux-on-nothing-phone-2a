#!/usr/bin/env python3
"""Text menu for installing Linux on the Nothing Phone (2a).

It checks, builds images, and installs by running the distro's own flash scripts.

    python3 common/installer/tui.py            menu
    python3 common/installer/tui.py --list     list distros without the menu
"""
import curses
import getpass
import os
import subprocess
import sys
import textwrap
from pathlib import Path

import core
import firstboot
import flash
import phone
import scan

# Choices for the next image build. Kept in memory only.
SETTINGS = {}
# Passwords shorter than this may not be used to log in over the network.
SHORT = 6


def check_computer():
    lines = ["Computer:"]
    for tool, found in core.check_tools():
        lines.append(f"  {tool}: {'found' if found else 'MISSING'}")
    lines.append("")
    lines += core.check_phone()[1]
    return lines


def check_files(distro):
    if not distro["files"]:
        return ["No files are listed for this distro yet."]
    lines = []
    for group in distro["files"]:
        lines += core.verify_group(group)[1]
    return lines


def build(distro):
    if "build" not in distro:
        return ["There is no image builder for this distro yet."]
    curses.endwin()
    print(f"Building the {distro['name']} image. This writes nothing to the phone.\n", flush=True)
    code = subprocess.run(["bash", str(core.REPO / distro["build"])]).returncode
    input("\nPress Enter to return to the menu.")
    return ["The image was built." if code == 0 else "Building failed. The messages above say why."]


def outside_menu(work):
    """Leave the menu screen so a script can print and ask questions."""
    curses.endwin()
    try:
        return work()
    except KeyboardInterrupt:
        return ["Stopped."]
    finally:
        input("\nPress Enter to return to the menu.")


def look(win):
    """Scan the phone, saying so because it can take a few seconds."""
    win.erase()
    put(win, 0, 1, "Looking at the phone...", curses.A_BOLD)
    win.refresh()
    try:
        return scan.scan()
    except (OSError, subprocess.TimeoutExpired) as error:
        return {"mode": "none", "system": None, "detail": str(error), "guess": [], "seen": ""}


def phone_mode():
    def work():
        system = scan.recall()[0]
        ready = phone.to_bootloader(default_user=scan.USERS.get(system, "droidian"))
        return ["The phone is ready to install." if ready else "The phone is not in the bootloader."]
    return outside_menu(work)


def setup(distro):
    """Ask for the password and SSH choices used by the next image build."""
    def ask():
        print("These go into the next image you build.\n")
        choice = input("SSH server on the phone? [Y/n] ").strip().lower()
        SETTINGS["SSH"] = "off" if choice == "n" else "on"
        first = getpass.getpass("New password for the phone (digits are easiest on the lock screen): ")
        if not first or first != getpass.getpass("Again: "):
            return ["Not set: empty, or the two entries differ."]
        SETTINGS["SSH_PASSWORD"] = "off" if len(first) < SHORT else "on"
        SETTINGS["PASSWORD_HASH"] = subprocess.run(
            ["openssl", "passwd", "-6", "-stdin"], input=first + "\n",
            capture_output=True, text=True, check=True).stdout.strip()
        keys = [firstboot.ensure_key().with_suffix(".pub").read_text()]
        extra = input("Path of your own SSH public key to add (Enter to skip): ").strip()
        if extra:
            keys.append(Path(extra).expanduser().read_text())
        keyfile = core.work_root() / "installer_authorized_keys"
        keyfile.write_text("".join(k.rstrip("\n") + "\n" for k in keys))
        SETTINGS["SSH_KEYS"] = str(keyfile)
        short = ["That is a short password, so SSH will accept keys only."] if len(first) < SHORT else []
        return ["Set. Now choose 'Build the userdata image'."] + short
    try:
        return outside_menu(ask)
    except (OSError, subprocess.CalledProcessError) as error:
        return [f"Not set: {error}"]


def build(distro):
    if "build" not in distro:
        return ["There is no image builder for this distro yet."]

    def work():
        print(f"Building the {distro['name']} image. This writes nothing to the phone.\n", flush=True)
        if "PASSWORD_HASH" not in SETTINGS:
            print("No password set in this session: the phone would keep 1234.\n")
        code = subprocess.run(["bash", str(core.REPO / distro["build"])],
                              env={**os.environ, **SETTINGS}).returncode
        return ["The image was built." if code == 0 else "Building failed. The messages above say why."]
    return outside_menu(work)


def do_install(distro, mode, dry, system=None):
    def work():
        log = flash.new_log("dry-run" if dry else "install")
        print(f"{mode['name']}\n{mode['about']}\nLog: {log}\n")
        if not dry:
            if not phone.to_bootloader(default_user=scan.USERS.get(system, "droidian")):
                return ["Nothing was written: the phone is not in the bootloader."]
            ok, messages = flash.preflight(distro, mode)
            print("\n".join(messages))
            if not ok:
                return ["Nothing was written.", ""] + messages
        code = flash.run_steps(flash.commands(distro, mode), flash.script_env(dry), log)
        if code != 0:
            return [f"Stopped with an error. See {log}"]
        if dry:
            return [f"Dry run finished; nothing was written. Log: {log}"]
        if "leaves" in mode:
            scan.remember(mode["leaves"])
        if input("\nRestart the phone now and watch it start? [Y/n] ").strip().lower() != "n":
            subprocess.run(["fastboot", "reboot"])
            return follow(distro)
        return [f"Written. Restart with: fastboot reboot. Log: {log}"]
    return outside_menu(work)


def ask_grow():
    """Grow the system on a running phone. Returns the lines to show."""
    size = input("Size in GB, or Enter for as big as safely possible: ").strip()
    if size and not size.isdigit():
        return ["That is not a number. Nothing was changed."]
    print("The phone may ask for your password.")
    ok = firstboot.grow_system(size)
    return ["The system storage is done." if ok else "It did not work; the messages above say why."]


def grow(distro):
    if "image" not in distro:
        return ["This is only set up for Droidian."]
    return outside_menu(ask_grow)


def follow(distro):
    if "image" not in distro:
        return ["Watching is not set up for this distro."]
    if not firstboot.watch():
        return ["The phone did not answer. Note what the screen shows.",
                "Then choose 'Watch the phone and check it' again, or repair the startup files."]
    ok, output = firstboot.check_phone_system()
    report = flash.new_log("report")
    report.write_text(output)
    print(output)
    if ok and input("\nMake the system storage bigger now? [Y/n] ").strip().lower() != "n":
        print("\n".join(ask_grow()))
    return ["Checks finished." if ok else "SSH answered but the check could not log in.",
            f"Report, with identifiers removed: {report}"] + output.splitlines()


def watch(distro):
    return outside_menu(lambda: follow(distro))


def install(win, distro):
    if not core.ready_to_install(distro):
        return ["Installing is not available yet.", "",
                "The steps marked NOT BUILT YET in the plan must be built first."]
    found = look(win)
    system = found["system"]
    if not system:
        keys = found["guess"] or list(scan.SYSTEMS)
        pick = menu(win, "What is on the phone right now?",
                    [scan.SYSTEMS[k] for k in keys] + ["I don't know"],
                    "enter select   q back", note=scan.describe(found))
        if pick is None:
            return None
        if pick < len(keys):
            system = keys[pick]
            scan.remember(system)
    modes = flash.modes(distro)
    fits = [scan.fit(m, system) for m in modes]
    names = [m["name"] + (f"  [{f}]" if f else "") for m, f in zip(modes, fits)]
    pick = menu(win, f"{distro['name']}: what to do", names, "enter select   q back",
                at=fits.index("recommended") if "recommended" in fits else 0,
                note=scan.describe({**found, "system": system}))
    if pick is None:
        return None
    mode = modes[pick]
    how = menu(win, mode["about"], ["Dry run: show every command, write nothing",
                                    "Do it: write to the phone (each script asks for YES)"],
               "enter select   q back")
    if how is None:
        return None
    if how == 1 and fits[pick] == "not suitable":
        return [f"Not done. This does not fit {scan.SYSTEMS[system]}:",
                "its startup files are Android's, so the phone would not start.",
                "Choose the mode marked [recommended].",
                "", "If that system is wrong, choose 'Scan the phone'."]
    return do_install(distro, mode, dry=how == 0, system=system)


def rescan(win):
    """Scan, and let the person correct the answer."""
    found = look(win)
    keys = list(scan.SYSTEMS)
    pick = menu(win, "Scan result. Correct the system if it is wrong.",
                ["Keep this"] + [scan.SYSTEMS[k] for k in keys], "enter select   q back",
                note=scan.describe(found))
    if pick:
        scan.remember(keys[pick - 1])
    return None


ACTIONS = [
    ("Check computer and phone", lambda w, d: check_computer()),
    ("Scan the phone", lambda w, d: rescan(w)),
    ("Get the phone ready (find its mode)", lambda w, d: phone_mode()),
    ("Check downloaded files", lambda w, d: check_files(d)),
    ("Show the install plan", lambda w, d: core.plan(d)),
    ("Set password and SSH", lambda w, d: setup(d)),
    ("Build the userdata image", lambda w, d: build(d)),
    ("Install", install),
    ("Watch the phone and check it", lambda w, d: watch(d)),
    ("After install: make the system storage bigger", lambda w, d: grow(d)),
]


def put(win, y, x, text, attr=0):
    height, width = win.getmaxyx()
    if 0 <= y < height:
        try:
            win.addnstr(y, x, text, max(0, width - x - 1), attr)
        except curses.error:
            pass


def menu(win, title, items, footer, at=0, note=""):
    """Return the chosen index, or None to go back."""
    while True:
        win.erase()
        put(win, 0, 1, title, curses.A_BOLD)
        put(win, 1, 1, note)
        room = max(1, win.getmaxyx()[0] - 4)
        top = max(0, at - room + 1)
        for row, item in enumerate(items[top:top + room]):
            put(win, row + 2, 2, item, curses.A_REVERSE if row + top == at else 0)
        put(win, win.getmaxyx()[0] - 1, 1, footer)
        key = win.getch()
        if key in (curses.KEY_UP, ord("k")):
            at = (at - 1) % len(items)
        elif key in (curses.KEY_DOWN, ord("j")):
            at = (at + 1) % len(items)
        elif key in (curses.KEY_ENTER, 10, 13):
            return at
        elif key in (ord("q"), 27, curses.KEY_LEFT):
            return None


def show(win, title, lines):
    top = 0
    while True:
        win.erase()
        height, width = win.getmaxyx()
        wrapped = []
        for line in lines:
            indent = " " * (len(line) - len(line.lstrip()))
            wrapped += textwrap.wrap(line, max(20, width - 3), subsequent_indent=indent) or [""]
        put(win, 0, 1, title, curses.A_BOLD)
        for row, line in enumerate(wrapped[top:top + height - 3]):
            put(win, row + 2, 2, line)
        put(win, height - 1, 1, "up/down scroll   q back")
        key = win.getch()
        if key in (curses.KEY_UP, ord("k")):
            top = max(0, top - 1)
        elif key in (curses.KEY_DOWN, ord("j")):
            top = min(max(0, len(wrapped) - (height - 3)), top + 1)
        elif key in (ord("q"), 27, curses.KEY_LEFT, 10, 13):
            return


def app(win):
    try:
        curses.curs_set(0)
    except curses.error:
        pass
    distros = core.load_distros()
    pick = 0
    while True:
        rows = [f"{d['name']:<14} {d['status']}" for d in distros]
        pick = menu(win, "Nothing Phone (2a): choose a distro", rows,
                    "up/down move   enter select   q quit", pick or 0)
        if pick is None:
            return
        distro = distros[pick]
        act, found = 0, look(win)
        while True:
            act = menu(win, f"{distro['name']}: {distro['about']}",
                       [name for name, _ in ACTIONS], "enter select   q back", act or 0,
                       note=scan.describe(found))
            if act is None:
                break
            name, function = ACTIONS[act]
            win.erase()
            put(win, 0, 1, "Working...")
            win.refresh()
            result = function(win, distro)
            if result is not None:
                show(win, f"{distro['name']}: {name}", result)
            if name in ("Scan the phone", "Get the phone ready (find its mode)", "Install",
                        "Watch the phone and check it"):
                found = look(win)


if __name__ == "__main__":
    if "--list" in sys.argv:
        for d in core.load_distros():
            print(f"{d['name']:<14} {d['status']}")
    else:
        curses.wrapper(app)
