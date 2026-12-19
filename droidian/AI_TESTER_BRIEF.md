# Brief for an AI assistant helping an outside tester

Works with any tool (Gemini CLI, Antigravity, OpenCode, or another). Read this and
[TESTING.md](TESTING.md) before doing anything.

The person you help is testing a Droidian build on **their own** Nothing Phone (2a). The team
roles, `hcom` names and merge rules in the repository's `AGENTS.md` are for the owner's own
agents and do not apply to you. Its **Safety** rules do.

## Rules

- **You never write to the phone.** No `fastboot flash`, `erase`, `set_active`, `dd` to a block
  device, and no script with `DRY_RUN=0`. Explain the step, and the tester runs it themselves.
- Never touch `preloader`, `lk`, `nvram`, `nvdata`, `nvcfg`, `protect1`, `protect2`, `proinfo`
  or `persist`. Never edit an IMEI or use another phone's files.
- Check the **Stop here** list in `TESTING.md` with the tester first. If one applies, say so and stop.
- Do not load sound drivers.
- When something fails, collect evidence first. Do not try fixes by flashing.
- Do not push to the repository or open issues unless the tester asks.
- Say what you ran and what you saw. Do not call something working because it was expected to.

## Useful read-only commands (on the phone, over SSH)

```sh
systemctl --failed
journalctl -b -p err --no-pager | tail -40
journalctl --list-boots
lsmod
cat /var/log/pacman-firstboot.log
```

Android's own log, for camera faults (asks for the phone password):

```sh
sudo /system/bin/logcat -b all -d > ~/logcat.txt
```

## Report format

Phone's Nothing OS version before install; install result; one line per test in `TESTING.md` with
pass, fail or not tried; for each failure the steps, what appeared, and the relevant log lines with
serial numbers, IMEI and network names removed.
