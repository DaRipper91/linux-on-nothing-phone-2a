# Build team

`scripts/tools/team.sh`, run by these two user units, builds the kernel and lets agents fix failures.
Install the units in `~/.config/systemd/user/`, then `systemctl --user enable droidian-team.timer`.
The kit goes in `~/linux-on-nothing-phone-2a` and the kernel tree comes from `scripts/10-prepare-kernel.sh`.

The script expects third-party tools in `~/droidian-pacman/team-tools/`: run
`scripts/tools/fetch-third-party.sh`, then copy `third_party/` there
(commits they came from are in `third_party/VERSIONS`). They belong to their authors.
