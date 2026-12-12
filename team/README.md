# Build team

`scripts/tools/team.sh`, run by these two user units, builds the kernel and lets agents fix failures.
Install the units in `~/.config/systemd/user/`, then `systemctl --user enable droidian-team.timer`.
The kit goes in `~/pacman-droidian-starter` and the kernel tree comes from `scripts/10-prepare-kernel.sh`.

The script expects third-party tools in `~/droidian-pacman/team-tools/`, not stored here
(commits in `TOOL_VERSIONS`): `aosp-kernel/` (the skill folder from android-platform-skills),
`frag61/` (common_fragments, branch 6.1-android-common) and `mer-kernel-check/`.
