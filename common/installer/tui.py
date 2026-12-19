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

import core
import firstboot
import flash
import hints
import phone
import scan
import session

# Choices for the next image build. Kept in memory only.
SETTINGS = {}
SHORT = session.SHORT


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
    if "build" not in distro:
        return ["There is no image builder for this distro yet, so there is nothing to set."]

    def ask():
        print("These go into the next image you build, and are forgotten when you quit.")
        print(f"A password under {SHORT} characters makes SSH accept keys only.")
        now = "set" if "PASSWORD_HASH" in SETTINGS else "not set"
        print(f"Password now: {now}\n")
        choice = input("SSH server on the phone? [Y/n] ").strip().lower()
        first = getpass.getpass("New password for the phone (digits are easiest on the lock screen): ")
        if not first or first != getpass.getpass("Again: "):
            return ["Not set: empty, or the two entries differ."]
        extra = input("Path of your own SSH public key to add (Enter to skip): ").strip()
        settings, notes = session.make_settings(first, choice != "n", extra or None)
        SETTINGS.update(settings)
        return ["Set. Now choose 'Build the userdata image'."] + notes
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


def backup_gate(mode, serial=None, ask=input, root=None):
    """Before a real write: a verified identity backup of this phone. True to go on.

    Modes marked "backup": "warn" repair or undo, and must not strand a phone that cannot be
    backed up, so they only warn.
    """
    if serial is None:
        serial = core.fastboot_var("serialno", core.run(["fastboot", "getvar", "serialno"]))
    folder, messages = core.check_backup(serial, root)
    print("\n".join(messages))
    if folder and serial and not (folder / "PHONE").is_file():
        if ask("Type YES if that backup is from this phone: ").strip() == "YES":
            (folder / "PHONE").write_text(core.phone_id(serial) + "\n")
        else:
            folder = None
    if folder and serial:
        return True
    warn_only = mode.get("backup") == "warn"
    print("""
This phone's IMEI and radio calibration are not saved. If they are lost, calls and mobile
data stop working for good, and no download from Nothing brings them back.

Saving them needs a root shell (a custom recovery, or Android rooted with Magisk):
    IDENTITY_ONLY=1 DRY_RUN=0 bash droidian/scripts/05-backup-partitions.sh
""")
    if warn_only:
        print("This mode repairs or undoes an install, so it goes on without one.")
    return warn_only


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
            if not backup_gate(mode):
                return ["Nothing was written: there is no backup."]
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
    pick = menu(win, f"{distro['name']}: what to do", names, "enter select   ? help   q back",
                at=fits.index("recommended") if "recommended" in fits else 0,
                note=scan.describe({**found, "system": system}),
                hint=lambda i: hints.mode_hint(modes[i], fits[i]),
                styles=[FIT_STYLE.get(f, "") for f in fits])
    if pick is None:
        return None
    mode = modes[pick]
    how = menu(win, mode["name"], ["Dry run: show every command, write nothing",
                                   "Do it: write to the phone (each script asks for YES)"],
               "enter select   ? help   q back",
               hint=lambda i: hints.run_hint(mode, i == 0), styles=["safe", "writes"])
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


RUN = {
    "check": lambda w, d: check_computer(),
    "scan": lambda w, d: rescan(w),
    "ready": lambda w, d: phone_mode(),
    "files": lambda w, d: check_files(d),
    "plan": lambda w, d: core.plan(d),
    "setup": lambda w, d: setup(d),
    "build": lambda w, d: build(d),
    "install": lambda w, d: install(w, d),
    "watch": lambda w, d: watch(d),
    "grow": lambda w, d: grow(d),
}
# Entries after which the phone may be in a different state.
CHANGES_PHONE = ("scan", "ready", "install", "watch")

# Colour per kind of entry; empty when the terminal has no colour or NO_COLOR is set.
COLOURS = {}
BADGE_STYLE = {hints.SAFE: "safe", hints.PC: "pc", hints.REBOOT: "caution",
               hints.WRITES: "writes", hints.NA: "off"}
FIT_STYLE = {"recommended": "safe", "not suitable": "off"}


def start_colours():
    if os.environ.get("NO_COLOR") or not curses.has_colors():
        return
    try:
        curses.use_default_colors()
        for number, (name, colour) in enumerate(
                [("safe", curses.COLOR_GREEN), ("pc", curses.COLOR_CYAN),
                 ("caution", curses.COLOR_YELLOW), ("writes", curses.COLOR_RED)], 1):
            curses.init_pair(number, colour, -1)
            COLOURS[name] = curses.color_pair(number)
    except curses.error:
        COLOURS.clear()


def style(name):
    return curses.A_DIM if name == "off" else COLOURS.get(name, 0)


def put(win, y, x, text, attr=0):
    height, width = win.getmaxyx()
    if 0 <= y < height:
        try:
            win.addnstr(y, x, text, max(0, width - x - 1), attr)
        except curses.error:
            pass


def wrap(lines, width):
    out = []
    for line in lines:
        indent = " " * (len(line) - len(line.lstrip()))
        out += textwrap.wrap(line, max(20, width), subsequent_indent=indent) or [""]
    return out


def menu(win, title, items, footer, at=0, note="", status="", hint=None, styles=None):
    """Return the chosen index, or None to go back. Number keys move; enter selects."""
    while True:
        win.erase()
        height, width = win.getmaxyx()
        put(win, 0, 1, title, curses.A_BOLD)
        put(win, 1, 1, note)
        put(win, 2, 1, status, curses.A_DIM)
        panel = wrap(hint(at), width - 4) if hint else []
        panel = panel[:max(0, min(7, height - 10))]
        bottom = height - 1 - (len(panel) + 1 if panel else 0)
        room = max(1, bottom - 4)
        top = max(0, at - room + 1)
        for row, item in enumerate(items[top:top + room]):
            index = row + top
            attr = style(styles[index]) if styles else 0
            put(win, row + 4, 2, item, attr | (curses.A_REVERSE if index == at else 0))
        if panel:
            put(win, bottom, 1, "-" * (width - 3), curses.A_DIM)
            for row, line in enumerate(panel):
                put(win, bottom + 1 + row, 2, line)
        put(win, height - 1, 1, footer, curses.A_DIM)
        key = win.getch()
        number = "1234567890".find(chr(key)) if 0 <= key < 256 else -1
        if key in (curses.KEY_UP, ord("k")):
            at = (at - 1) % len(items)
        elif key in (curses.KEY_DOWN, ord("j")):
            at = (at + 1) % len(items)
        elif 0 <= number < len(items):
            at = number
        elif key == ord("?"):
            show(win, "Help", hints.CHEAT_SHEET)
        elif key in (curses.KEY_ENTER, 10, 13):
            return at
        elif key in (ord("q"), 27, curses.KEY_LEFT):
            return None


def show(win, title, lines):
    """A scrollable page. Enter moves down and leaves from the last page."""
    top = 0
    while True:
        win.erase()
        height, width = win.getmaxyx()
        wrapped = wrap(lines, width - 3)
        room = max(1, height - 3)
        last = max(0, len(wrapped) - room)
        top = min(top, last)
        put(win, 0, 1, title, curses.A_BOLD)
        for row, line in enumerate(wrapped[top:top + room]):
            put(win, row + 2, 2, line)
        where = f"lines {top + 1}-{min(top + room, len(wrapped))} of {len(wrapped)}"
        put(win, height - 1, 1, f"{where}   up/down PgUp/PgDn   q back", curses.A_DIM)
        key = win.getch()
        if key in (curses.KEY_UP, ord("k")):
            top = max(0, top - 1)
        elif key in (curses.KEY_DOWN, ord("j")):
            top = min(last, top + 1)
        elif key == curses.KEY_PPAGE:
            top = max(0, top - room)
        elif key in (curses.KEY_NPAGE, ord(" ")):
            top = min(last, top + room)
        elif key == curses.KEY_HOME:
            top = 0
        elif key == curses.KEY_END:
            top = last
        elif key in (curses.KEY_ENTER, 10, 13):
            if top == last:
                return
            top = min(last, top + room)
        elif key in (ord("q"), 27, curses.KEY_LEFT):
            return


def app(win):
    try:
        curses.curs_set(0)
    except curses.error:
        pass
    start_colours()
    distros = core.load_distros()
    pick = 0
    while True:
        rows = [f"{i}. {d['name']:<14} {d['status']}" for i, d in enumerate(distros, 1)]
        pick = menu(win, "Nothing Phone (2a): choose a distro", rows,
                    "up/down or number   enter select   ? help   q quit", pick or 0,
                    hint=lambda i: hints.distro_hint(distros[i]),
                    styles=["safe" if core.ready_to_install(d) else "off" for d in distros])
        if pick is None:
            return
        distro = distros[pick]
        act, found = 0, look(win)
        while True:
            badges = [hints.badge(a, distro) for a in hints.ACTIONS]
            rows = [f"{(i + 1) % 10}. {'[' + b + ']':<15}{a[1]}"
                    for i, (a, b) in enumerate(zip(hints.ACTIONS, badges))]
            act = menu(win, f"{distro['name']}: {distro['about']}", rows,
                       "up/down or number   enter select   ? help   q back", act or 0,
                       note=scan.describe(found), status=hints.status_line(distro, SETTINGS),
                       hint=lambda i: hints.action_hint(hints.ACTIONS[i], distro, SETTINGS),
                       styles=[BADGE_STYLE[b] for b in badges])
            if act is None:
                break
            key, name = hints.ACTIONS[act][:2]
            if not hints.available(hints.ACTIONS[act], distro):
                show(win, f"{distro['name']}: {name}", hints.action_hint(hints.ACTIONS[act], distro, SETTINGS))
                continue
            win.erase()
            put(win, 0, 1, "Working...")
            win.refresh()
            result = RUN[key](win, distro)
            if result is not None:
                show(win, f"{distro['name']}: {name}", result)
            if key in CHANGES_PHONE:
                found = look(win)


if __name__ == "__main__":
    if "--list" in sys.argv:
        for d in core.load_distros():
            print(f"{d['name']:<14} {d['status']}")
    else:
        curses.wrapper(app)
