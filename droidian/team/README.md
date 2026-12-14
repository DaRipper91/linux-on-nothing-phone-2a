# Build team

**Legacy runner paths, unverified after the directory move.** The service and `scripts/tools/team.sh` still assume `~/nothing-2a-linux/scripts/`, `team/` and `AGENT_BRIEF.md` at the kit root. Those files now live under `droidian/`. Do not enable this automation until its service/`KIT` paths and writable kernel tree are explicitly reviewed. The timer is not evidence that current builds pass.

`scripts/tools/team.sh`, run by these two user units, builds the kernel and lets agents fix failures.
Install the units in `~/.config/systemd/user/`, then `systemctl --user enable droidian-team.timer`.
The kit goes in `~/nothing-2a-linux` and the kernel tree comes from `scripts/10-prepare-kernel.sh`.

The script expects third-party tools in `~/droidian-pacman/team-tools/`: run
`scripts/tools/fetch-third-party.sh`, then copy `third_party/` there
(commits they came from are in `third_party/VERSIONS`). They belong to their authors.
