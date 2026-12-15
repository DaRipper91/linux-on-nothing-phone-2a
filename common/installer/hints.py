"""What each menu entry does and what to watch out for. No screen code, so any front end can use it."""
import core

SAFE, REBOOT, PC, WRITES, NA = "SAFE", "REBOOT", "PC ONLY", "WRITES PHONE", "N/A"

# key, label, badge, the distro entry it needs, what it does
ACTIONS = [
    ("check", "Check computer and phone", SAFE, None,
     "Looks for adb, fastboot and the other tools, and what the phone answers. Writes nothing. Start here."),
    ("scan", "Scan the phone", SAFE, None,
     "Works out which system is on the phone so the right install mode is marked. You can correct it."),
    ("ready", "Get the phone ready", REBOOT, None,
     "Finds the phone's mode and restarts it into the bootloader after asking. Unplug other phones first."),
    ("files", "Check downloaded files", SAFE, None,
     "Checks every firmware, distro and startup file against its checksum."),
    ("plan", "Show the install plan", SAFE, None,
     "Lists the steps an install takes and which are not built yet."),
    ("setup", "Set password and SSH", PC, "build",
     "Password and SSH choices for the NEXT image you build. Kept in memory only."),
    ("build", "Build the userdata image", PC, "build",
     "Makes the system image on this computer. Nothing is sent to the phone. Takes several minutes."),
    ("install", "Install", WRITES, "image",
     "Install, repair or return to stock. You pick a mode, then a dry run or the real thing."),
    ("watch", "Watch the phone and check it", SAFE, "image",
     "Waits up to 25 minutes for the first start over USB, then saves a report. Safe to repeat."),
    ("grow", "After install: make the system storage bigger", WRITES, "image",
     "Grows Droidian's system from 8 GB to as much as safely fits, while it runs."),
]

CHEAT_SHEET = [
    "Order for a first install:",
    "  check computer, check files, set password, build, get the phone ready,",
    "  install (dry run first), watch, then make the system bigger.",
    "",
    "Buttons:",
    "  Bootloader (fastboot): phone off, hold Volume Down + Power, cable connected.",
    "  Phone stuck or looping: hold Volume Down + Power until the fastboot screen stays.",
    "  Choose Fastboot, not Recovery.",
    "",
    "Over USB:",
    "  A running system answers at 10.15.19.82.",
    "  A startup image that cannot boot offers: telnet 192.168.2.15",
    "",
    "Never touched: preloader and lk. Each flash script asks you to type YES.",
    "Logs and reports are in workshop/logs.",
]


def available(action, distro):
    return action[3] is None or action[3] in distro


def badge(action, distro):
    return action[2] if available(action, distro) else NA


def image_built(distro, root=None):
    return "image" in distro and ((root or core.work_root()) / distro["image"]).is_file()


def status_line(distro, settings, root=None):
    if "build" not in distro:
        return "Installer: not built yet for this distro"
    password = "set" if "PASSWORD_HASH" in settings else "not set"
    image = "built" if image_built(distro, root) else "not built"
    return f"Password: {password}  |  Image: {image}  |  Installer: ready"


def action_hint(action, distro, settings, root=None):
    """What the entry does, followed by any warning that applies right now."""
    key, text = action[0], action[4]
    if not available(action, distro):
        return [f"Not available: {distro['name']} has no installer yet.", text]
    lines = [text]
    if key == "build" and "PASSWORD_HASH" not in settings:
        lines.append("Warning: no password set in this session, so the phone would keep 1234.")
    if key == "build" and image_built(distro, root):
        lines.append("An image already exists. Building replaces it.")
    if key == "install" and not image_built(distro, root):
        lines.append("Warning: no image is built yet, so the system cannot be installed.")
    return lines


def distro_hint(distro):
    built = sum(1 for step in distro["plan"] if step["built"])
    tip = ("Ready to use." if core.ready_to_install(distro)
           else "You can look at the plan and check files. Installing is not available yet.")
    return [distro["about"], f"{built} of {len(distro['plan'])} steps built. {tip}"]


def mode_hint(mode, fit):
    lines = [mode["about"]]
    if fit == "recommended":
        lines.append("Recommended for the system on your phone.")
    if fit == "not suitable":
        lines.append("Not suitable: this phone's startup files are Android's, so it would not start.")
    if mode.get("needs_slot"):
        lines.append("Needs slot a to be the active slot.")
    return lines


def run_hint(mode, dry):
    if dry:
        return ["Prints every command and saves a log. Nothing is written to the phone."]
    return [mode["about"],
            "Checks the model, lock state and image, then each script asks you to type YES. "
            "Keep the phone charged and the cable in."]
