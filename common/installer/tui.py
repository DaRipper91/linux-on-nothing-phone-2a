#!/usr/bin/env python3
"""Text menu for installing Linux on the Nothing Phone (2a).

This version checks, explains and builds images. It cannot write to the phone.

    python3 common/installer/tui.py            menu
    python3 common/installer/tui.py --list     list distros without the menu
"""
import curses
import subprocess
import sys
import textwrap

import core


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


def install(distro):
    if not core.ready_to_install(distro):
        return ["Installing is not available yet.", "",
                "The steps marked NOT BUILT YET in the plan must be built and",
                "reviewed before this program is allowed to write to the phone."]
    return ["Installing is not available in this version."]


ACTIONS = [
    ("Check computer and phone", lambda d: check_computer()),
    ("Check downloaded files", check_files),
    ("Show the install plan", core.plan),
    ("Build the userdata image", build),
    ("Install", install),
]


def put(win, y, x, text, attr=0):
    height, width = win.getmaxyx()
    if 0 <= y < height:
        try:
            win.addnstr(y, x, text, max(0, width - x - 1), attr)
        except curses.error:
            pass


def menu(win, title, items, footer, at=0):
    """Return the chosen index, or None to go back."""
    while True:
        win.erase()
        put(win, 0, 1, title, curses.A_BOLD)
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
        act = 0
        while True:
            act = menu(win, f"{distro['name']}: {distro['about']}",
                       [name for name, _ in ACTIONS], "enter select   q back", act or 0)
            if act is None:
                break
            name, function = ACTIONS[act]
            win.erase()
            put(win, 0, 1, "Working...")
            win.refresh()
            show(win, f"{distro['name']}: {name}", function(distro))


if __name__ == "__main__":
    if "--list" in sys.argv:
        for d in core.load_distros():
            print(f"{d['name']:<14} {d['status']}")
    else:
        curses.wrapper(app)
