#!/usr/bin/env python3
"""Opens the window off screen with a faked phone and runs one safe action. Skips without PySide6."""
import os
import sys
import tempfile
from pathlib import Path

sys.dont_write_bytecode = True
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
os.environ.setdefault("QT_QPA_PLATFORM", "offscreen")
try:
    from PySide6.QtWidgets import QApplication
except ImportError:
    print("PySide6 is not installed: skipped")
    sys.exit(0)

import gui
import hints
import scan

scan.scan = lambda **k: {"mode": "bootloader", "system": "nothing-os", "detail": "", "guess": [], "seen": ""}
scan.remember = lambda *a, **k: None
app = QApplication([])
app.setStyleSheet(gui.STYLE)
window = gui.Window()
window.show()
for _ in range(50):
    app.processEvents()
    if window.found["mode"] != "none" or "bootloader" in window.phone.text():
        break
    window.scanner.wait(100)
assert "bootloader" in window.phone.text(), window.phone.text()

assert window.distro()["name"] == "Droidian"
assert window.action_list.count() == len(hints.ACTIONS)
assert "[WRITES PHONE]" in window.action_list.item(7).text()
window.action_list.setCurrentRow(6)
assert "1234" in window.action_hint.text()

window.distro_list.setCurrentRow(1)  # FuriOS has no installer yet
assert "[N/A]" in window.action_list.item(7).text()
assert "not built yet" in window.status.text()
window.distro_list.setCurrentRow(0)

# Run the read-only plan action through the pseudo-terminal and wait for it.
window.action_list.setCurrentRow(4)
window.run_action()
for _ in range(100):
    app.processEvents()
    if not window.terminal.running():
        break
    window.terminal.proc.poll()
    import time
    time.sleep(0.1)
text = window.terminal.view.toPlainText()
assert "what an install will do" in text and "exit code 0" in text, text

# A password with fewer than six characters turns SSH passwords off; the hash is never the password.
import session
with tempfile.TemporaryDirectory() as tmp:
    settings, notes = session.make_settings("0", True, root=Path(tmp))
    assert settings["SSH_PASSWORD"] == "off" and settings["PASSWORD_HASH"].startswith("$6$") and notes
    assert "0" != settings["PASSWORD_HASH"] and Path(settings["SSH_KEYS"]).read_text().startswith("ssh-")
    settings, notes = session.make_settings("123456", False, root=Path(tmp))
    assert settings["SSH_PASSWORD"] == "on" and settings["SSH"] == "off" and not notes
# Answers typed in the window reach the program, and a password prompt hides what is typed.
import time
term = gui.Terminal()
term.start([sys.executable, "-c",
            "import getpass; a=input('Type YES to continue: '); b=getpass.getpass('Password: '); print('got',a,len(b))"],
           dict(os.environ, TERM="dumb"))
def pump(until):
    for _ in range(100):
        app.processEvents()
        if until():
            return
        time.sleep(0.05)
pump(lambda: "YES to continue" in term.view.toPlainText())
term.entry.setText("YES"); term.send()
pump(lambda: "Password:" in term.view.toPlainText() and term.entry.echoMode() == gui.QLineEdit.EchoMode.Password)
assert term.entry.echoMode() == gui.QLineEdit.EchoMode.Password
term.entry.setText("secret"); term.send()
pump(lambda: not term.running())
shown = term.view.toPlainText()
assert "got YES 6" in shown and "secret" not in shown, shown

print("gui checks passed")
if len(sys.argv) > 1:
    window.grab().save(sys.argv[1])
