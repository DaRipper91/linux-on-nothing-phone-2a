#!/usr/bin/env python3
"""Window version of the installer (PySide6). It shows the same menu text as the terminal menu
(hints.py) and runs every action through headless.py inside a pseudo-terminal, so the scripts'
own questions (YES, sudo, ssh) work exactly as they do in the text menu.

    python3 common/installer/gui.py
"""
import fcntl
import os
import pty
import re
import signal
import subprocess
import sys
import termios

from PySide6.QtCore import QSocketNotifier, QThread, QTimer, Qt, Signal
from PySide6.QtGui import QColor, QFont, QTextCursor
from PySide6.QtWidgets import (QApplication, QButtonGroup, QDialog, QFormLayout, QHBoxLayout,
                               QInputDialog, QLabel, QLineEdit, QListWidget, QListWidgetItem,
                               QMainWindow, QMessageBox, QPlainTextEdit, QPushButton,
                               QRadioButton, QCheckBox, QVBoxLayout, QWidget)

import core
import flash
import hints
import scan
import session

HERE = os.path.dirname(os.path.abspath(__file__))
ANSI = re.compile(r"\x1b\[[0-9;?]*[A-Za-z]|\x1b[()][A-Z0-9]|\x1b[=>]")
BADGE_COLOUR = {hints.SAFE: "#4ade80", hints.PC: "#38bdf8", hints.REBOOT: "#facc15",
                hints.WRITES: "#f87171", hints.NA: "#6b7280"}
STYLE = """
QMainWindow, QWidget { background: #14161c; color: #e5e7eb; }
QListWidget { background: #1b1e26; border: 1px solid #2c303b; border-radius: 6px; padding: 4px; }
QListWidget::item { padding: 5px 6px; }
QListWidget::item:selected { background: #3b2f78; color: #ffffff; border-radius: 4px; }
QPlainTextEdit, QLineEdit { background: #0e1015; border: 1px solid #2c303b; border-radius: 6px; padding: 4px; }
QPushButton { background: #2a2e3a; border: 1px solid #3a3f4e; border-radius: 6px; padding: 6px 14px; }
QPushButton:hover { background: #343947; }
QPushButton:disabled { color: #6b7280; }
QLabel#hint { background: #1b1e26; border: 1px solid #2c303b; border-radius: 6px; padding: 8px; }
QLabel#status { color: #9ca3af; }
"""


class Scanner(QThread):
    """Looks at the phone without freezing the window."""
    done = Signal(dict)

    def run(self):
        try:
            self.done.emit(scan.scan())
        except (OSError, subprocess.TimeoutExpired) as error:
            self.done.emit({"mode": "none", "system": None, "detail": str(error), "guess": [], "seen": ""})


class Terminal(QWidget):
    """Runs one command in a pseudo-terminal, shows its output and lets you type answers."""
    finished = Signal(int)

    def __init__(self):
        super().__init__()
        self.proc = self.fd = self.notifier = None
        self.view = QPlainTextEdit(readOnly=True)
        self.view.setFont(QFont("monospace", 10))
        self.view.setMaximumBlockCount(5000)
        self.entry = QLineEdit(placeholderText="Type an answer here and press Enter")
        self.entry.returnPressed.connect(self.send)
        self.stop = QPushButton("Stop")
        self.stop.clicked.connect(self.interrupt)
        row = QHBoxLayout()
        row.addWidget(self.entry)
        row.addWidget(self.stop)
        box = QVBoxLayout(self)
        box.setContentsMargins(0, 0, 0, 0)
        box.addWidget(self.view)
        box.addLayout(row)
        self.idle()

    def idle(self):
        self.entry.setEnabled(False)
        self.stop.setEnabled(False)

    def running(self):
        return self.proc is not None

    def start(self, argv, env):
        master, slave = pty.openpty()
        fcntl.ioctl(slave, termios.TIOCSWINSZ, b"\x18\x00\x78\x00\x00\x00\x00\x00")  # 24 x 120
        self.proc = subprocess.Popen(
            argv, stdin=slave, stdout=slave, stderr=slave, env=env, close_fds=True,
            start_new_session=True, preexec_fn=lambda: fcntl.ioctl(0, termios.TIOCSCTTY, 0))
        os.close(slave)
        self.fd = master
        self.notifier = QSocketNotifier(master, QSocketNotifier.Type.Read)
        self.notifier.activated.connect(self.read)
        self.entry.setEnabled(True)
        self.stop.setEnabled(True)
        self.entry.setFocus()

    def read(self):
        try:
            data = os.read(self.fd, 4096)
        except OSError:
            data = b""
        if data:
            self.write(data.decode(errors="replace"))
            tail = self.view.toPlainText()[-200:].lower()
            hidden = "password" in tail.rsplit("\n", 1)[-1]
            self.entry.setEchoMode(QLineEdit.EchoMode.Password if hidden else QLineEdit.EchoMode.Normal)
            return
        self.notifier.setEnabled(False)
        code = self.proc.wait()
        os.close(self.fd)
        self.proc = self.fd = None
        self.idle()
        self.finished.emit(code)

    def write(self, text):
        text = ANSI.sub("", text.replace("\r\n", "\n"))
        cursor = self.view.textCursor()
        cursor.movePosition(QTextCursor.MoveOperation.End)
        for piece in re.split(r"(\r)", text):
            if piece == "\r":  # a progress line rewriting itself
                cursor.movePosition(QTextCursor.MoveOperation.StartOfBlock, QTextCursor.MoveMode.KeepAnchor)
                cursor.removeSelectedText()
            else:
                cursor.insertText(piece.replace("\x00", ""))
        self.view.setTextCursor(cursor)
        self.view.ensureCursorVisible()

    def send(self):
        if self.fd is not None:
            os.write(self.fd, (self.entry.text() + "\n").encode())
            if self.entry.echoMode() == QLineEdit.EchoMode.Normal:
                self.write(self.entry.text() + "\n")
            self.entry.clear()

    def interrupt(self):
        if self.proc:
            os.killpg(self.proc.pid, signal.SIGINT)  # only the program this window started

    def clear(self):
        self.view.clear()


class PasswordDialog(QDialog):
    def __init__(self, parent):
        super().__init__(parent)
        self.setWindowTitle("Password and SSH for the next image")
        form = QFormLayout(self)
        self.first = QLineEdit(echoMode=QLineEdit.EchoMode.Password)
        self.again = QLineEdit(echoMode=QLineEdit.EchoMode.Password)
        self.ssh = QCheckBox("Run an SSH server on the phone", checked=True)
        self.key = QLineEdit(placeholderText="Optional: path of your own SSH public key")
        form.addRow(QLabel(f"Kept in memory only. A password under {session.SHORT} characters "
                           "makes SSH accept keys only."))
        form.addRow("Password", self.first)
        form.addRow("Again", self.again)
        form.addRow(self.ssh)
        form.addRow("Key file", self.key)
        buttons = QHBoxLayout()
        ok, cancel = QPushButton("Set"), QPushButton("Cancel")
        ok.clicked.connect(self.accept)
        cancel.clicked.connect(self.reject)
        buttons.addStretch()
        buttons.addWidget(cancel)
        buttons.addWidget(ok)
        form.addRow(buttons)


class InstallDialog(QDialog):
    """Pick the install mode, then dry run or the real thing. Dry run is the default."""

    def __init__(self, parent, distro, modes, fits):
        super().__init__(parent)
        self.setWindowTitle(f"{distro['name']}: what to do")
        self.setMinimumWidth(640)
        self.modes, self.fits = modes, fits
        self.list = QListWidget()
        for mode, fit in zip(modes, fits):
            item = QListWidgetItem(mode["name"] + (f"  [{fit}]" if fit else ""))
            if fit == "not suitable":
                item.setForeground(QColor(BADGE_COLOUR[hints.NA]))
            if fit == "recommended":
                item.setForeground(QColor(BADGE_COLOUR[hints.SAFE]))
            self.list.addItem(item)
        self.list.setCurrentRow(fits.index("recommended") if "recommended" in fits else 0)
        self.hint = QLabel(wordWrap=True, objectName="hint")
        self.dry = QRadioButton("Dry run: show every command, write nothing", checked=True)
        self.real = QRadioButton("Do it: write to the phone (each script still asks you to type YES)")
        group = QButtonGroup(self)
        group.addButton(self.dry)
        group.addButton(self.real)
        go, cancel = QPushButton("Start"), QPushButton("Cancel")
        go.clicked.connect(self.accept)
        cancel.clicked.connect(self.reject)
        row = QHBoxLayout()
        row.addStretch()
        row.addWidget(cancel)
        row.addWidget(go)
        box = QVBoxLayout(self)
        for widget in (self.list, self.hint, self.dry, self.real):
            box.addWidget(widget)
        box.addLayout(row)
        self.list.currentRowChanged.connect(self.explain)
        self.dry.toggled.connect(lambda *_: self.explain())
        self.explain()

    def explain(self, *_):
        row = self.list.currentRow()
        if row < 0:
            return
        lines = (hints.run_hint(self.modes[row], True) if self.dry.isChecked()
                 else hints.mode_hint(self.modes[row], self.fits[row]) + hints.run_hint(self.modes[row], False)[1:])
        self.hint.setText("\n".join(lines))

    def choice(self):
        return self.list.currentRow(), self.dry.isChecked()


class Window(QMainWindow):
    def __init__(self):
        super().__init__()
        self.setWindowTitle("Phone (2a) Linux Installer")
        self.resize(1100, 760)
        self.distros = core.load_distros()
        self.settings = {}
        self.found = {"mode": "none", "system": None, "detail": "", "guess": [], "seen": ""}
        self.scanner = None

        self.distro_list = QListWidget()
        for number, d in enumerate(self.distros, 1):
            item = QListWidgetItem(f"{number}. {d['name']}\n    {d['status']}")
            if not core.ready_to_install(d):
                item.setForeground(QColor(BADGE_COLOUR[hints.NA]))
            self.distro_list.addItem(item)
        self.action_list = QListWidget()
        self.distro_hint = QLabel(wordWrap=True, objectName="hint")
        self.action_hint = QLabel(wordWrap=True, objectName="hint")
        self.action_hint.setMinimumHeight(110)
        self.action_list.setMinimumHeight(290)
        self.phone = QLabel(objectName="status")
        self.status = QLabel(objectName="status")
        self.terminal = Terminal()
        self.terminal.finished.connect(self.ended)
        self.rescan_button = QPushButton("Rescan phone")
        self.rescan_button.clicked.connect(self.look)
        self.help_button = QPushButton("Help")
        self.help_button.clicked.connect(self.show_help)

        left = QVBoxLayout()
        left.addWidget(QLabel("Distro"))
        left.addWidget(self.distro_list)
        left.addWidget(self.distro_hint)
        right = QVBoxLayout()
        top = QHBoxLayout()
        top.addWidget(self.phone, 1)
        top.addWidget(self.rescan_button)
        top.addWidget(self.help_button)
        right.addLayout(top)
        right.addWidget(self.status)
        right.addWidget(self.action_list, 3)
        right.addWidget(self.action_hint)
        right.addWidget(self.terminal, 4)
        body = QHBoxLayout()
        body.addLayout(left, 1)
        body.addLayout(right, 3)
        root = QWidget()
        root.setLayout(body)
        self.setCentralWidget(root)

        self.distro_list.currentRowChanged.connect(self.pick_distro)
        self.action_list.currentRowChanged.connect(self.explain_action)
        self.action_list.itemActivated.connect(lambda _: self.run_action())
        self.action_list.itemDoubleClicked.connect(lambda _: self.run_action())
        self.distro_list.setCurrentRow(0)
        QTimer.singleShot(0, self.look)

    def distro(self):
        return self.distros[max(0, self.distro_list.currentRow())]

    def pick_distro(self, row):
        if row < 0:
            return
        d = self.distro()
        self.distro_hint.setText("\n".join(hints.distro_hint(d)))
        self.action_list.clear()
        for number, action in enumerate(hints.ACTIONS, 1):
            badge = hints.badge(action, d)
            item = QListWidgetItem(f"{number % 10}.  [{badge}]  {action[1]}")
            item.setForeground(QColor(BADGE_COLOUR[badge]))
            self.action_list.addItem(item)
        self.action_list.setCurrentRow(0)
        self.refresh_status()

    def refresh_status(self):
        self.status.setText(hints.status_line(self.distro(), self.settings))
        self.explain_action(self.action_list.currentRow())

    def explain_action(self, row):
        if row >= 0:
            self.action_hint.setText("\n".join(hints.action_hint(hints.ACTIONS[row], self.distro(), self.settings)))

    def show_help(self):
        QMessageBox.information(self, "Help", "\n".join(hints.CHEAT_SHEET))

    def look(self):
        if self.scanner and self.scanner.isRunning():
            return
        self.phone.setText("Looking at the phone...")
        self.scanner = Scanner()
        self.scanner.done.connect(self.scanned)
        self.scanner.start()

    def scanned(self, found):
        self.found = found
        self.phone.setText(scan.describe(found))

    # Running things ---------------------------------------------------------------------------
    def launch(self, action, extra=()):
        if self.terminal.running():
            QMessageBox.information(self, "Busy", "Something is still running. Stop it or wait for it to finish.")
            return
        self.terminal.clear()
        env = {**os.environ, **self.settings, "PYTHONUNBUFFERED": "1", "TERM": "dumb"}
        argv = [sys.executable, os.path.join(HERE, "headless.py"), action, self.distro()["name"], *extra]
        self.terminal.write(f"$ {action} {' '.join(extra)}\n")
        self.terminal.start(argv, env)

    def ended(self, code):
        self.terminal.write(f"\n[finished, exit code {code}]\n")
        self.settings_changed()
        self.look()

    def settings_changed(self):
        self.refresh_status()

    def run_action(self):
        row = self.action_list.currentRow()
        action = hints.ACTIONS[row]
        if not hints.available(action, self.distro()):
            QMessageBox.information(self, action[1], "\n".join(hints.action_hint(action, self.distro(), self.settings)))
            return
        key = action[0]
        if key == "setup":
            return self.set_password()
        if key == "install":
            return self.install()
        if key == "grow" and QMessageBox.question(
                self, "Make the system bigger", "Grow the running Droidian system on the phone now?\n"
                "The phone must be running and connected over USB.") != QMessageBox.StandardButton.Yes:
            return
        self.launch(key)

    def set_password(self):
        dialog = PasswordDialog(self)
        if dialog.exec() != QDialog.DialogCode.Accepted:
            return
        first = dialog.first.text()
        if not first or first != dialog.again.text():
            QMessageBox.warning(self, "Not set", "Empty, or the two entries differ.")
            return
        try:
            settings, notes = session.make_settings(first, dialog.ssh.isChecked(), dialog.key.text().strip() or None)
        except (OSError, subprocess.CalledProcessError) as error:
            QMessageBox.warning(self, "Not set", str(error))
            return
        self.settings.update(settings)
        self.refresh_status()
        QMessageBox.information(self, "Set", "\n".join(["Now choose 'Build the userdata image'."] + notes))

    def install(self):
        d = self.distro()
        if not core.ready_to_install(d):
            QMessageBox.information(self, "Install", "Installing is not available yet.\n"
                                    "The steps marked NOT BUILT YET in the plan must be built first.")
            return
        system = self.found.get("system")
        if not system:
            keys = self.found.get("guess") or list(scan.SYSTEMS)
            labels = [scan.SYSTEMS[k] for k in keys] + ["I don't know"]
            label, ok = QInputDialog.getItem(self, "What is on the phone right now?", scan.describe(self.found),
                                             labels, 0, False)
            if not ok:
                return
            if label != "I don't know":
                system = keys[labels.index(label)]
                scan.remember(system)
        modes = flash.modes(d)
        fits = [scan.fit(m, system) for m in modes]
        dialog = InstallDialog(self, d, modes, fits)
        if dialog.exec() != QDialog.DialogCode.Accepted:
            return
        index, dry = dialog.choice()
        if not dry:
            if fits[index] == "not suitable":
                QMessageBox.warning(self, "Not done", f"This does not fit {scan.SYSTEMS[system]}: its startup "
                                    "files are Android's, so the phone would not start.\nChoose the mode marked [recommended].")
                return
            if QMessageBox.warning(
                    self, "Write to the phone?", f"{modes[index]['name']}\n\n{modes[index]['about']}\n\n"
                    "This changes the phone. You will still be asked to type YES in the terminal below.",
                    QMessageBox.StandardButton.Cancel | QMessageBox.StandardButton.Ok,
                    QMessageBox.StandardButton.Cancel) != QMessageBox.StandardButton.Ok:
                return
        extra = ["--mode", str(index)] + (["--system", system] if system else []) + ([] if dry else ["--real"])
        self.launch("install", extra)

    def closeEvent(self, event):
        if self.terminal.running():
            self.terminal.interrupt()
        event.accept()


def main():
    app = QApplication(sys.argv)
    app.setStyleSheet(STYLE)
    window = Window()
    window.show()
    return app.exec()


if __name__ == "__main__":
    sys.exit(main())
