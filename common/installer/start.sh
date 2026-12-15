#!/bin/sh
# Start the installer and keep the window open if it stops with an error.
python3 "$(dirname "$0")/tui.py" || { echo; echo "The installer stopped with an error. Press Enter to close."; read -r _; }
