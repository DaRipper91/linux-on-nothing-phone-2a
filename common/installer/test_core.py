"""Run: python3 common/installer/test_core.py"""
import tempfile
from pathlib import Path

import core
import firstboot
import flash
import tui
import hints
import phone as modes
import scan


def fake(answers):
    return lambda cmd: answers.get(" ".join(cmd), "")


def phone(product, unlocked):
    return fake({"fastboot devices": "x\tfastboot\n",
                 "fastboot getvar product": f"product: {product}\n",
                 "fastboot getvar unlocked": f"unlocked: {unlocked}\n"})


distros = core.load_distros()
assert [d["folder"] for d in distros] == ["droidian", "furios", "sailfish", "ubuntu-touch", "arch"]
assert [d["folder"] for d in distros if core.ready_to_install(d)] == ["droidian"]

assert core.check_phone(phone(core.PRODUCT, "yes"))[0]
assert not core.check_phone(phone(core.PRODUCT, "no"))[0]
assert not core.check_phone(fake({"fastboot devices": "x\tfastboot\n",
                                  "fastboot getvar product": f"product: {core.PRODUCT}\n",
                                  "fastboot getvar unlocked": "unlocked: yes\n",
                                  "fastboot getvar is-userspace": "is-userspace: yes\n"}))[0]
assert not core.check_phone(phone("other", "yes"))[0]
assert not core.check_phone(fake({}))[0]

with tempfile.TemporaryDirectory() as tmp:
    root = Path(tmp)
    (root / "d").mkdir()
    (root / "d" / "a.img").write_bytes(b"a")
    (root / "d" / "SUMS").write_text(f"{core.sha256(root / 'd' / 'a.img')} *a.img\n")
    group = {"label": "t", "dir": "d", "sums": "SUMS"}
    assert core.verify_group(group, root=root)[0]
    (root / "d" / "a.img").write_bytes(b"changed")
    assert not core.verify_group(group, root=root)[0]
    assert not core.verify_group({**group, "names": ["gone.img"]}, root=root)[0]
    assert not core.verify_group({**group, "sums": "none"}, root=root)[0]

    # An empty checksum list with no named files must fail, not report "0 files verified".
    empty_sums = root / "d" / "EMPTY"
    empty_sums.write_text("")
    ok, msgs = core.verify_group({**group, "sums": "EMPTY"}, root=root)
    assert not ok and msgs[0].startswith("t:") and str(empty_sums) in msgs[0] and "no entries" in msgs[0]
    junk_sums = root / "d" / "JUNK"
    junk_sums.write_text("garbage\nnodata\n")
    ok, msgs = core.verify_group({**group, "sums": "JUNK"}, root=root)
    assert not ok and str(junk_sums) in msgs[0] and "no entries" in msgs[0]
    # A file of blank lines is as empty as an empty file.
    (root / "d" / "BLANK").write_text("   \n\n\t\n")
    ok, msgs = core.verify_group({**group, "sums": "BLANK"}, root=root)
    assert not ok and "no entries" in msgs[0]
    # Named files still fail on missing sums even with an empty list.
    ok, msgs = core.verify_group({**group, "sums": "EMPTY", "names": ["gone.img"]}, root=root)
    assert not ok and any("missing: gone.img" in line for line in msgs)

for d in distros:
    assert "build" not in d or (core.REPO / d["build"]).is_file(), d["build"]

pinned = core.read_sums(core.REPO / "common/installer/stock-U2.6.sha256")
assert len(pinned) == 15 and all(len(v) == 64 for v in pinned.values())
assert not {"preloader.img", "lk.img"} & set(pinned)

droidian = distros[0]
with tempfile.TemporaryDirectory() as tmp:
    root = Path(tmp)
    system = flash.modes(droidian)[0]
    for mode in flash.modes(droidian):
        for cmd in flash.commands(droidian, mode, root=root):
            assert Path(cmd[1]).is_file() and "{image}" not in " ".join(cmd)
    env = flash.script_env(True, root)
    assert env["DRY_RUN"] == "1" and env["FLASH_SLOT"] == "a" and env["RECOVERY_SLOT"] == "none"
    assert flash.script_env(False, root)["DRY_RUN"] == "0"

    def answering(slot="a", battery="yes"):
        base = {"fastboot devices": "x\tfastboot\n",
                "fastboot getvar product": f"product: {core.PRODUCT}\n",
                "fastboot getvar unlocked": "unlocked: yes\n",
                "fastboot getvar current-slot": f"current-slot: {slot}\n",
                "fastboot getvar battery-soc-ok": f"battery-soc-ok: {battery}\n"}
        return fake(base)

    assert not flash.preflight(droidian, system, root, answering())[0]      # no image
    image = flash.image_path(droidian, root)
    image.parent.mkdir(parents=True)
    image.write_bytes(b"image")
    (image.parent / "SHA256SUMS").write_text(f"{core.sha256(image)}  {image.name}\n")
    assert flash.preflight(droidian, system, root, answering())[0]
    assert not flash.preflight(droidian, system, root, answering(slot="b"))[0]
    assert not flash.preflight(droidian, system, root, answering(battery="no"))[0]
    image.write_bytes(b"tampered")
    assert not flash.preflight(droidian, system, root, answering())[0]

    log = root / "l"
    assert flash.run_steps([["true"], ["false"], ["true"]], env, log) != 0
    assert log.read_text().count("$ DRY_RUN=1") == 2                         # stopped at the failure

# The backup gate: all seven images, not zeros, matching checksums, this phone.
assert core.check_backup("S1", root)[0] is None                              # nothing there
assert not tui.backup_gate({}, "S1", lambda q: "YES", root)                  # installs: required
assert tui.backup_gate({"backup": "warn"}, "S1", lambda q: "", root)         # repair: warns
saved = root / "backup" / "20260101"
saved.mkdir(parents=True)
for part in core.IDENTITY:
    (saved / f"{part}.img").write_bytes(part.encode())
(saved / "SHA256SUMS").write_text(
    "".join(f"{core.sha256(saved / f'{p}.img')}  {p}.img\n" for p in core.IDENTITY))
assert not tui.backup_gate({}, "S1", lambda q: "no", root)                   # unnamed, not confirmed
assert not tui.backup_gate({}, "", lambda q: "YES", root)                    # serial unreadable
assert tui.backup_gate({}, "S1", lambda q: "YES", root)                      # confirmed once...
assert tui.backup_gate({}, "S1", lambda q: "", root)                         # ...then remembered
assert core.check_backup("S2", root)[0] is None                              # another phone's
(saved / "nvdata.img").write_bytes(bytes(8))
assert "nvdata" in " ".join(core.check_backup("S1", root)[1])
install_kinds = {m["name"]: m.get("backup") for d in core.load_distros() if d["folder"] == "droidian"
         for m in d["modes"]}
assert [n for n, v in install_kinds.items() if v == "warn"] == ["Repair the startup files",
                                                        "Return to stock Nothing OS"]

dirty = "aa:bb:cc:dd:ee:ff 356938035643809 serialno=ABC123 192.168.1.20 10.15.19.82"
assert firstboot.scrub(dirty) == "<mac> <number> serialno=<serial> <ip> 10.15.19.82"
said = []
times = iter(range(0, 10000, 5))
assert not firstboot.watch(1, said.append, lambda h, p: False, lambda s: None, lambda: next(times))
assert firstboot.watch(1, said.append, lambda h, p: p == 22, lambda s: None, lambda: 0, lambda: True)
logins = iter([False, False, True])
assert firstboot.watch(1, said.append, lambda h, p: p == 22, lambda s: None, lambda: 0, lambda: next(logins))

def state(fast="", adb="", userspace="no", device="", ssh=False):
    return (fake({"fastboot devices": fast, "adb devices": "List of devices attached\n" + adb,
                  "fastboot getvar is-userspace": f"is-userspace: {userspace}\n",
                  "adb shell getprop ro.product.device": device}),
            lambda host, port: ssh and port == 22)


assert modes.detect(*state(fast="x\tfastboot\n")) == "bootloader"
assert modes.detect(*state(fast="x\tfastboot\n", userspace="yes")) == "fastbootd"
assert modes.detect(*state(adb="x\tdevice\n")) == "android"
assert modes.detect(*state(adb="x\trecovery\n")) == "recovery"
assert modes.detect(*state(adb="x\tunauthorized\n")) == "unauthorized"
assert modes.detect(*state(adb="x\tdevice\ny\tdevice\n")) == "several"
assert modes.detect(*state(ssh=True)) == "linux"
assert modes.detect(*state()) == "none"

sent = []
def move(answer="y", **kw):
    sent.clear()
    return modes.to_bootloader(*state(**kw), ask=lambda q: answer, say=lambda t: None,
                               call=sent.append, wait=lambda: True)

assert move(adb="x\tdevice\n", device="Pacman\n") and sent == [["adb", "reboot", "bootloader"]]
assert not move(adb="x\tdevice\n", device="blazer\n") and not sent      # another phone
assert not move(answer="n", adb="x\tdevice\n", device="Pacman\n") and not sent
assert move(fast="x\tfastboot\n", userspace="yes") and sent == [["fastboot", "reboot", "bootloader"]]
up = iter([True, False])                       # answers, then goes down to restart
assert modes.to_bootloader(state()[0], lambda h, p: next(up), ask=lambda q: "y", say=lambda t: None,
                           call=sent.append, wait=lambda: True, sleep=lambda s: None)
assert sent[-1][0] == "ssh"
said = []                                      # still answering: the login was refused
assert not modes.to_bootloader(*state(ssh=True), ask=lambda q: "y", say=said.append,
                               call=sent.append, wait=lambda: False, sleep=lambda s: None)
assert any("refused" in line for line in said)

assert scan.from_release('ID=sailfishos\nNAME="Sailfish OS"\n') == "sailfish"
assert scan.from_release("ID=droidian\nID_LIKE=debian\n") == "droidian"
assert scan.from_release("ID=ubuntu\n") == "ubuntu-touch"
assert scan.from_release("") is None
assert scan.from_banner("SSH-2.0-OpenSSH_10.3") == ["sailfish", "arch"]

with tempfile.TemporaryDirectory() as tmp:
    root = Path(tmp)

    def look_at(seen_state, release="", banner=""):
        return scan.scan(*seen_state, release=lambda: release, banner=lambda: banner, root=root)

    assert look_at(state(fast="x\tfastboot\n"))["system"] is None              # nothing remembered
    found = look_at(state(ssh=True), release="ID=sailfishos\n")
    assert found["system"] == "sailfish" and not found["seen"]
    found = look_at(state(fast="x\tfastboot\n"))                               # remembered
    assert found["system"] == "sailfish" and found["seen"]
    assert look_at(state(ssh=True), banner="SSH-2.0-OpenSSH_9 Debian-1")["system"] is None
    droidian_modes = flash.modes(distros[0])
    assert [scan.fit(m, "nothing-os") for m in droidian_modes] == [
        "not suitable", "recommended", "not suitable", ""]
    assert scan.fit(droidian_modes[0], "sailfish") == "recommended"
    assert scan.fit(droidian_modes[0], None) == ""

import importlib.util
spec = importlib.util.spec_from_file_location("grow_system", Path(__file__).parent / "grow-system.py")
grow = importlib.util.module_from_spec(spec)
spec.loader.exec_module(grow)
G = grow.GIB
assert grow.target_size(8 * G, 5 * G, 101 * G) == 98 * G
assert grow.target_size(8 * G, 5 * G, 101 * G, 32) == 32 * G
assert grow.target_size(8 * G, 5 * G, 101 * G, 500) == 98 * G        # never past what fits
assert grow.target_size(8 * G, 5 * G, 101 * G, 4) is None            # never shrinks
assert grow.target_size(98 * G, 6 * G, 100 * G) is None
assert firstboot.scrub("libhybris 0.0.5.53-1 at 0.0.53.1+git and 192.168.1.4.") .endswith("at 0.0.53.1+git and <ip>.")

droidian = distros[0]
with tempfile.TemporaryDirectory() as tmp:
    root = Path(tmp)
    by_key = {a[0]: a for a in hints.ACTIONS}
    other = distros[1]
    assert [hints.badge(by_key[k], droidian) for k in ("check", "build", "install")] == [
        "SAFE", "PC ONLY", "WRITES PHONE"]
    assert hints.badge(by_key["install"], other) == "N/A" and hints.badge(by_key["files"], other) == "SAFE"
    assert any("1234" in line for line in hints.action_hint(by_key["build"], droidian, {}, root))
    assert not any("1234" in line for line in
                   hints.action_hint(by_key["build"], droidian, {"PASSWORD_HASH": "x"}, root))
    assert "not built" in hints.status_line(droidian, {}, root)
    assert "not built yet" in hints.status_line(other, {}, root)
    assert len(hints.ACTIONS) <= 10, "number keys cover ten entries"

print("all checks passed")
