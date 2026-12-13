# Plasma Mobile: make the bottom-bar buttons work

KDE asks only KWin for the list of open windows. Under Wayfire it sees none, so the three buttons do nothing. This patch sends them through Wayfire's own IPC instead.

On the phone, from this folder:

```sh
sudo install -m755 wf-nav /usr/local/bin/wf-nav
sudo ./patch-navbar.py
sudo systemctl restart plasma-mobile-wf
```

- **Home:** minimizes open apps. **Switcher:** Wayfire's overview. **✕:** closes the app in front.
- The original file is kept next to the patched one with `.orig` on the end. To undo, copy it back.
- A package update of `plasma-mobile` overwrites the patch. Run it again.
