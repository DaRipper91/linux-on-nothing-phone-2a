# Safe dry-run demo capture (no device writes). Render later with:
#   vhs docs/assets/src/demo-dry-run.tape
Output docs/assets/demo-dry-run.gif
Set Shell "bash"
Set FontSize 18
Set Width 1200
Set Height 640
Set Theme "Catppuccin Mocha"
Set Padding 20

Type "cd ~/pacman-droidian-starter"
Enter
Sleep 500ms
Type "./scripts/00-preflight.sh || true"
Enter
Sleep 2s
Type "./scripts/40-flash.sh"
Enter
Sleep 2s
Type "# real flash requires DRY_RUN=0 and typing YES"
Enter
Sleep 2s
