"""See what state the phone is in and, when a command can do it, move it to the bootloader."""
import subprocess
import time

import core
import firstboot

# What Android and recoveries report for the Nothing Phone (2a).
ANDROID_NAMES = ("pacman", "a142")

BUTTONS = ["Power the phone off (hold Power for about 10 seconds if it is stuck).",
           "Then hold Volume Down + Power with the USB cable connected."]

MODES = {
    "bootloader": "In the bootloader (fastboot). This is what installing needs.",
    "fastbootd": "In fastbootd, the recovery-side fastboot.",
    "android": "Android is running, with USB debugging on.",
    "recovery": "In a recovery, with adb.",
    "sideload": "In a recovery, waiting for a sideload.",
    "unauthorized": "Android has not allowed this computer. Accept the prompt on the phone.",
    "offline": "adb sees a device but it is not answering. Reconnect the cable.",
    "linux": "A Linux system is answering on the USB network.",
    "rescue": "The startup image could not boot and is offering its rescue shell.",
    "several": "More than one device is connected. Unplug the others first.",
    "none": "Nothing detected. It may be off, charging, still starting, or on a charge-only cable.",
}


def listed(output):
    """(serial, state) pairs from 'adb devices' or 'fastboot devices'."""
    rows = [line.split("\t") for line in output.splitlines() if "\t" in line]
    return [(row[0].strip(), row[1].split()[0]) for row in rows if row[1].strip()]


def detect(run=core.run, listening=firstboot.listening):
    fast = listed(run(["fastboot", "devices"]))
    android = listed(run(["adb", "devices"]))
    if len(fast) + len(android) > 1:
        return "several"
    if fast:
        userspace = core.fastboot_var("is-userspace", run(["fastboot", "getvar", "is-userspace"]))
        return "fastbootd" if userspace == "yes" else "bootloader"
    if android:
        state = android[0][1]
        return {"device": "android"}.get(state, state if state in MODES else "offline")
    if listening(firstboot.PHONE, 22):
        return "linux"
    if listening(firstboot.RESCUE, 23):
        return "rescue"
    return "none"


def is_2a(run=core.run):
    """True or False from Android's own answer, None when it cannot be asked."""
    names = [run(["adb", "shell", "getprop", p]).strip().lower()
             for p in ("ro.product.device", "ro.product.model")]
    if any(name in ANDROID_NAMES for name in names):
        return True
    return False if any(name and "error" not in name for name in names) else None


def linux_command(user):
    """Restart a Linux system into the bootloader. ssh and sudo ask for passwords themselves."""
    command = ["ssh", "-t", "-o", "StrictHostKeyChecking=no", "-o", "UserKnownHostsFile=/dev/null",
               "-o", "LogLevel=ERROR"]
    if firstboot.key_path().is_file():
        command += ["-i", str(firstboot.key_path())]
    # Sailfish has devel-su; the others have sudo.
    return command + [f"{user}@{firstboot.PHONE}",
                      "if command -v devel-su >/dev/null; then devel-su reboot bootloader; "
                      "else sudo reboot bootloader; fi"]


def wait_for_bootloader(seconds=240, run=core.run, sleep=time.sleep, clock=time.monotonic):
    end = clock() + seconds
    while clock() < end:
        if listed(run(["fastboot", "devices"])):
            return True
        sleep(3)
    return False


def yes(ask, question):
    return ask(f"{question} [y/N] ").strip().lower() == "y"


def to_bootloader(run=core.run, listening=firstboot.listening, ask=input, say=print,
                  call=subprocess.run, wait=wait_for_bootloader, sleep=time.sleep,
                  default_user="droidian"):
    """Show the phone's state and restart it into the bootloader after asking. True when there."""
    mode = detect(run, listening)
    say(MODES[mode])
    if mode == "bootloader":
        return True
    if mode in ("several", "unauthorized", "offline"):
        return False

    command = None
    if mode == "fastbootd":
        command = ["fastboot", "reboot", "bootloader"]
    elif mode in ("android", "recovery", "sideload"):
        known = None if mode == "sideload" else is_2a(run)
        if known is False:
            say("That device is not a Nothing Phone (2a). Nothing was sent to it.")
            return False
        if known is None and not yes(ask, "Its model could not be read. Is it your Phone (2a)?"):
            return False
        command = ["adb", "reboot", "bootloader"]
    elif mode == "linux":
        say("User names: droidian, defaultuser (Sailfish), phablet (Ubuntu Touch).")
        user = ask(f"Linux user name on the phone [{default_user}]: ").strip() or default_user
        command = linux_command(user)

    if command:
        if not yes(ask, "Restart the phone into the bootloader now?"):
            return False
        call(command)
        # A system that is restarting stops answering; one that refused the login does not.
        if mode == "linux":
            sleep(15)
        if mode == "linux" and listening(firstboot.PHONE, 22):
            say("The phone did not restart: the login or password was refused. Use the buttons:")
        else:
            say("Waiting for the bootloader...")
            if wait():
                say("The phone is in the bootloader.")
                return True
            say("It did not appear. Use the buttons instead:")
        for line in BUTTONS:
            say("  " + line)
        ask("Press Enter once you have done that. ")
        if wait():
            say("The phone is in the bootloader.")
            return True
        say("Still not seen. Try another cable or port.")
        return False

    say("No command can move it from here. Use the buttons:")
    for line in BUTTONS:
        say("  " + line)
    ask("Press Enter once you have done that. ")
    if wait():
        say("The phone is in the bootloader.")
        return True
    say("Still not seen. Try another cable or port.")
    return False
