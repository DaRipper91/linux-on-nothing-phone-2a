# Optional read-only host recording, separate from demo-dry-run.gif evidence summary.
# Run from repo root: vhs docs/assets/src/demo-dry-run.tape
Output docs/assets/preflight-recording.gif

Set Shell "bash"
Set FontFamily "JetBrains Mono"
Set FontSize 16
Set Width 1100
Set Height 560
Set Padding 22
Set Margin 14
Set MarginFill "#141814"
Set BorderRadius 10
Set WindowBar Colorful
Set TypingSpeed 42ms
Set Framerate 24
Set Theme { "name": "Signal Amber", "black": "#0B0D0A", "red": "#FF5A3D", "green": "#7CFF6B", "yellow": "#FFB020", "blue": "#51A2DA", "magenta": "#D69DFF", "cyan": "#7FE7D6", "white": "#E6EBDD", "brightBlack": "#5E6658", "brightRed": "#FF7A63", "brightGreen": "#9EFF92", "brightYellow": "#FFC857", "brightBlue": "#78BBE8", "brightMagenta": "#E4BDFF", "brightCyan": "#A6F2E6", "brightWhite": "#F6F4EC", "background": "#0B0D0A", "foreground": "#E6EBDD", "selection": "#263324", "cursor": "#FFB020" }

Hide
Type "export PS1='\[\e[38;2;255;176;32m\]pacman\[\e[0m\] \[\e[38;2;127;231;214m\]$\[\e[0m\] '"
Enter
Type "clear"
Enter
Show

Sleep 400ms
Type "# 1. Read-only preflight check (safe anytime)"
Enter
Sleep 400ms
Type "./scripts/00-preflight.sh || true"
Enter
Sleep 1800ms

Type "# 2. Guarded flash entrypoints print usage & default to DRY_RUN=1"
Enter
Sleep 400ms
Type "./scripts/40-flash.sh || true"
Enter
Sleep 1200ms
Type "./scripts/45-flash-stock.sh || true"
Enter
Sleep 1200ms

Type "# 3. Kernel fragment verification helper"
Enter
Sleep 400ms
Type "python3 scripts/tools/check-fragments.py --help"
Enter
Sleep 2600ms
