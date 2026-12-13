# Optional tweaks

Changes made on a running phone. None of them is needed to boot.

| File | What it does | How to use it |
|---|---|---|
| `fit-screen.sh` | Makes Lomiri's top bar clear the camera cutout and rounded corners | `sudo sh fit-screen.sh`, then restart the screen. A `lomiri` update undoes it |
| `writable-root.service` | Keeps the system image writable across restarts | See the comment in the file. Never run `apt upgrade` |
| `aptpick.py`, `updates.fish` | Pick apt updates one by one. It never runs `apt upgrade` and refuses removals | Put `aptpick.py` in `~/.local/share/aptpick/` and `updates.fish` in `~/.config/fish/functions/`, then run `updates` |

`aptpick.py` has been tested with sample data only (`python3 test_aptpick.py`): no real update was pending.
