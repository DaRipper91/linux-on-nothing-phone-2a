# Plasma Mobile: make the bottom-bar buttons and a keyboard button work

KDE asks only KWin for the list of open windows. Under Wayfire it sees none, so the three buttons do nothing. This patch sends them through Wayfire's own IPC instead.

The stock keyboard opens by itself in ordinary apps, but not in the app drawer's search bar. For places like that, the patch also adds a keyboard button at the right end of the bar, which shows or hides `wvkbd`. Stock `wvkbd` 0.15 crashes under Wayfire (it is first told its size is 0 by 0), so build the fixed copy on any arm64 Linux machine with Podman:

```sh
podman run --rm -v "$PWD":/out:Z docker.io/library/debian:trixie bash /out/build-wvkbd.sh
```

That leaves `wvkbd-mobintl` and `wvkbd-wayfire-zero-size.patch` in this folder. The patch source records the zero-size configure workaround. Copy the binary to the phone with the rest. This arm64 keyboard build is separate from the configured amd64 kernel containers.

The manually patched Plasma/Wayfire session ran on the test phone, but its window manager crashed twice. A visible lock screen does not establish general stability; see the [device record](../../docs/DEVICE_NOTES.md). Commands below install files directly and are not protected by `DRY_RUN`.

On the phone, from this folder:

```sh
sudo install -m755 wf-nav /usr/local/bin/wf-nav
sudo ./patch-navbar.py
sudo apt install wvkbd
sudo install -m755 wvkbd-mobintl /usr/local/bin/wvkbd-mobintl
sudo systemctl restart plasma-mobile-wf
```

- **Home:** minimizes open apps. **Switcher:** Wayfire's overview. **✕:** closes the app in front.
- The original file is kept next to the patched one with `.orig` on the end. To undo, copy it back.
- A package update of `plasma-mobile` overwrites the patch. Run it again.
